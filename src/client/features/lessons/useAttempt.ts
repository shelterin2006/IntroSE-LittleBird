import { useCallback, useEffect, useRef, useState } from "react";
import { describeError, type RequestScope } from "../../shared/api";
import { saveAnswer as saveAnswerRequest } from "./lesson-api";
import type { AnswerState, AttemptPublic } from "./types";

function initialAnswers(attempt: AttemptPublic): Record<string, AnswerState> {
  return Object.fromEntries(attempt.answers.map((answer) => [answer.questionId, {
    selectedOptionId: answer.selectedOptionId,
    confirmedOptionId: answer.selectedOptionId,
    status: "confirmed" as const,
  }]));
}

export function useAttempt(attempt: AttemptPublic, createScope?: () => RequestScope) {
  const [answers, setAnswers] = useState<Record<string, AnswerState>>(() => initialAnswers(attempt));
  const [pendingCount, setPendingCount] = useState(0);
  const revisions = useRef<Record<string, number>>({});
  const pending = useRef(new Set<Promise<void>>());
  const failed = useRef(new Set<string>());
  const tails = useRef(new Map<string, Promise<void>>());
  const generation = useRef(0);

  useEffect(() => {
    generation.current++;
    tails.current.clear();
    setAnswers(initialAnswers(attempt));
    revisions.current = {};
    pending.current.clear();
    failed.current.clear();
    setPendingCount(0);
  }, [attempt.id]);

  const save = useCallback((questionId: string, selectedOptionId: string) => {
    if (attempt.status !== "in_progress") return;
    const scope = createScope?.();
    if (scope && !scope.isCurrent()) return;
    const revision = (revisions.current[questionId] ?? 0) + 1;
    revisions.current[questionId] = revision;
    failed.current.delete(questionId);
    setAnswers((current) => ({ ...current, [questionId]: {
      ...current[questionId], selectedOptionId, status: "saving", message: undefined,
    } }));
    const currentGeneration = generation.current;
    const previous = tails.current.get(questionId);
    const send = () => {
      if (currentGeneration !== generation.current || (scope && !scope.isCurrent())) return;
      return scope
        ? saveAnswerRequest(attempt.id, questionId, selectedOptionId, scope)
        : saveAnswerRequest(attempt.id, questionId, selectedOptionId);
    };
    const response = previous ? previous.then(send) : Promise.resolve(send());
    const operation = response
      .then((response) => {
        if (!response || currentGeneration !== generation.current || (scope && !scope.isCurrent())) return;
        if (revisions.current[questionId] !== revision) {
          setAnswers((current) => ({ ...current, [questionId]: {
            ...current[questionId]!, confirmedOptionId: response.data.selectedOptionId,
          } }));
          return;
        }
        failed.current.delete(questionId);
        setAnswers((current) => ({ ...current, [questionId]: {
          selectedOptionId, confirmedOptionId: response.data.selectedOptionId, status: "confirmed",
        } }));
      })
      .catch((error: unknown) => {
        if (currentGeneration !== generation.current || (scope && !scope.isCurrent()) || revisions.current[questionId] !== revision) return;
        failed.current.add(questionId);
        setAnswers((current) => ({ ...current, [questionId]: {
          ...current[questionId], selectedOptionId, status: "failed", message: describeError(error),
        } }));
      })
      .finally(() => {
        if (currentGeneration !== generation.current) return;
        if (tails.current.get(questionId) === operation) tails.current.delete(questionId);
        pending.current.delete(operation);
        if (!scope || scope.isCurrent()) setPendingCount(pending.current.size);
      });
    tails.current.set(questionId, operation);
    pending.current.add(operation);
    setPendingCount(pending.current.size);
  }, [attempt.id, attempt.status, createScope]);

  const retry = useCallback((questionId: string) => {
    const optionId = answers[questionId]?.selectedOptionId;
    if (optionId) save(questionId, optionId);
  }, [answers, save]);

  const flush = useCallback(async () => {
    while (pending.current.size > 0) await Promise.all([...pending.current]);
    return failed.current.size === 0;
  }, []);

  return { answers, pendingCount, save, retry, flush };
}
