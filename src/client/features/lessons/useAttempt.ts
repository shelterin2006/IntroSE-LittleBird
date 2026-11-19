import { useCallback, useEffect, useRef, useState } from "react";
import { describeError } from "../../shared/api";
import { saveAnswer as saveAnswerRequest } from "./lesson-api";
import type { AnswerState, AttemptPublic } from "./types";

function initialAnswers(attempt: AttemptPublic): Record<string, AnswerState> {
  return Object.fromEntries(attempt.answers.map((answer) => [answer.questionId, {
    selectedOptionId: answer.selectedOptionId,
    confirmedOptionId: answer.selectedOptionId,
    status: "confirmed" as const,
  }]));
}

export function useAttempt(attempt: AttemptPublic) {
  const [answers, setAnswers] = useState<Record<string, AnswerState>>(() => initialAnswers(attempt));
  const [pendingCount, setPendingCount] = useState(0);
  const revisions = useRef<Record<string, number>>({});
  const pending = useRef(new Set<Promise<void>>());
  const failed = useRef(new Set<string>());

  useEffect(() => {
    setAnswers(initialAnswers(attempt));
    revisions.current = {};
    pending.current.clear();
    failed.current.clear();
    setPendingCount(0);
  }, [attempt.id]);

  const save = useCallback((questionId: string, selectedOptionId: string) => {
    if (attempt.status !== "in_progress") return;
    const revision = (revisions.current[questionId] ?? 0) + 1;
    revisions.current[questionId] = revision;
    failed.current.delete(questionId);
    setAnswers((current) => ({ ...current, [questionId]: {
      ...current[questionId], selectedOptionId, status: "saving", message: undefined,
    } }));
    let operation: Promise<void>;
    operation = saveAnswerRequest(attempt.id, questionId, selectedOptionId)
      .then((response) => {
        if (revisions.current[questionId] !== revision) return;
        failed.current.delete(questionId);
        setAnswers((current) => ({ ...current, [questionId]: {
          selectedOptionId, confirmedOptionId: response.data.selectedOptionId, status: "confirmed",
        } }));
      })
      .catch((error: unknown) => {
        if (revisions.current[questionId] !== revision) return;
        failed.current.add(questionId);
        setAnswers((current) => ({ ...current, [questionId]: {
          ...current[questionId], selectedOptionId, status: "failed", message: describeError(error),
        } }));
      })
      .finally(() => {
        pending.current.delete(operation);
        setPendingCount(pending.current.size);
      });
    pending.current.add(operation);
    setPendingCount(pending.current.size);
  }, [attempt.id, attempt.status]);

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
