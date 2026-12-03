import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { ApiError, type RequestScope } from "../../shared/api";
import { useAuth } from "../auth/auth-context";
import {
  latestQuestSnapshot,
  resolveQuestSubmission,
  type QuestSnapshot,
  type QuestSubmission,
  type QuestSubmissionRef,
} from "./quest-state";

export type ReadQuest = (scope: RequestScope) => Promise<QuestSnapshot>;

interface QuestReadOptions {
  submission?: QuestSubmissionRef;
  refreshKey?: string | number;
  scopeKey?: string;
}

interface QuestView {
  status: "loading" | "ready" | "unverified" | "unavailable";
  snapshot?: QuestSnapshot;
  submission?: QuestSubmission;
}

interface ReadOperation {
  generation: number;
  reader: ReadQuest;
  key: string | ReadQuest;
}

interface SettledRead {
  operation: ReadOperation;
  status: Exclude<QuestView["status"], "loading">;
  snapshot?: QuestSnapshot;
}

function privateReferenceUnavailable(error: unknown): boolean {
  return error instanceof ApiError && [400, 401, 403, 404, 422].includes(error.status);
}

function sameScope(previous: ReadOperation | undefined, next: ReadOperation): boolean {
  return previous?.generation === next.generation && previous.key === next.key;
}

export function useQuest(readQuest: ReadQuest, { submission, refreshKey, scopeKey }: QuestReadOptions = {}) {
  const { status, user, sessionGeneration, isCurrentSession } = useAuth();
  const [readCount, setReadCount] = useState(0);
  const [settled, setSettled] = useState<SettledRead>();
  const learner = status === "authenticated" && user?.role === "learner";
  const key = scopeKey ?? (submission
    ? JSON.stringify([submission.questId, submission.checkpointId, submission.attemptId])
    : readQuest);
  const operation = useMemo<ReadOperation>(
    () => ({ generation: sessionGeneration, reader: readQuest, key, readCount, refreshKey }),
    [sessionGeneration, readQuest, key, readCount, refreshKey],
  );
  const activeOperation = useRef<ReadOperation | null>(null);

  // Fence the request during commit, before its passive effect is cleaned up.
  useLayoutEffect(() => {
    activeOperation.current = learner ? operation : null;
    return () => { activeOperation.current = null; };
  }, [learner, operation]);

  useEffect(() => {
    if (!learner || !isCurrentSession(operation.generation)) return;
    const controller = new AbortController();
    const scope: RequestScope = {
      signal: controller.signal,
      isCurrent: () => activeOperation.current === operation && !controller.signal.aborted && isCurrentSession(operation.generation),
    };

    async function load() {
      try {
        const incoming = await operation.reader(scope);
        if (!scope.isCurrent()) return;
        setSettled((previous) => ({
          operation,
          status: "ready",
          snapshot: latestQuestSnapshot(sameScope(previous?.operation, operation) ? previous?.snapshot : undefined, incoming),
        }));
      } catch (error) {
        if (!scope.isCurrent()) return;
        if (privateReferenceUnavailable(error)) {
          setSettled({ operation, status: "unavailable" });
          return;
        }
        setSettled((previous) => ({
          operation,
          status: "unverified",
          snapshot: sameScope(previous?.operation, operation) ? previous?.snapshot : undefined,
        }));
      }
    }

    void load();
    return () => controller.abort();
  }, [isCurrentSession, learner, operation]);

  const currentSession = isCurrentSession(sessionGeneration);
  const viewStatus = !learner || !currentSession
    ? status === "loading" || learner ? "loading" : "unavailable"
    : settled?.operation === operation ? settled.status : "loading";
  const snapshot = learner && currentSession && viewStatus !== "unavailable" && sameScope(settled?.operation, operation)
    ? settled?.snapshot
    : undefined;
  const view: QuestView = {
    status: viewStatus,
    snapshot,
    submission: learner && currentSession && viewStatus !== "unavailable" ? resolveQuestSubmission(snapshot, submission) : undefined,
  };
  const retry = useCallback(() => {
    if (activeOperation.current === operation && isCurrentSession(operation.generation) && (viewStatus === "unverified" || viewStatus === "ready")) {
      setReadCount((current) => current + 1);
    }
  }, [isCurrentSession, operation, viewStatus]);

  return { view, retry };
}
