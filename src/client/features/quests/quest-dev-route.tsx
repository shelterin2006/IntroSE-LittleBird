import { useCallback, useLayoutEffect, useMemo, useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { ApiError } from "../../shared/api";
import { readQuestSubmitHint } from "./quest-activity-reference";
import { abandonQuestAttempt, launchDevQuest, readDevQuest } from "./quest-api";
import { questAttemptPath } from "./quest-attempt-route";
import { decodeQuestReadReference, questReferenceSearch, QUEST_DEV_VERSION, type QuestAttemptContext } from "./quest-contract-v0";
import { QuestPage } from "./quest-page";
import type { QuestActionKind } from "./quest-state";
import type { ReadQuest } from "./use-quest";
import { useQuestRequestScope } from "./use-quest-request-scope";

export const questDevelopmentEnabled = import.meta.env.DEV && import.meta.env.VITE_FG07_DEV_ENABLED === "true";

function readScope(search: string) {
  try {
    const reference = decodeQuestReadReference(new URLSearchParams(search));
    return { reference, key: `${QUEST_DEV_VERSION}?${questReferenceSearch(reference)}` };
  } catch (error) {
    return { error, key: `${QUEST_DEV_VERSION}?invalid=${search}` };
  }
}

export function QuestDevRoute() {
  const { search, key: locationKey } = useLocation();
  const navigate = useNavigate();
  const selection = useMemo(() => readScope(search), [search]);
  const locationScope = JSON.stringify([selection.key, locationKey]);
  const { createScope, sessionGeneration, sessionSignal } = useQuestRequestScope(locationScope);
  const operationKey = JSON.stringify([sessionGeneration, locationScope]);
  const operations = useRef<{ key: string; ids: Map<string, string>; running: boolean }>(null);
  const [launchState, setLaunchState] = useState<{ key: string; busy: boolean; error?: string }>();
  const actionState = launchState?.key === operationKey ? launchState : undefined;
  useLayoutEffect(() => {
    operations.current = null;
    setLaunchState(undefined);
  }, [operationKey]);
  const readQuest = useCallback<ReadQuest>(async (scope) => {
    if (!selection.reference) throw selection.error;
    const snapshot = await readDevQuest(selection.reference, scope);
    if (scope.isCurrent()) {
      setLaunchState((previous) => (previous?.key === operationKey && previous.error ? undefined : previous));
    }
    return snapshot;
  }, [operationKey, selection]);
  const reference = selection.reference;
  const submissionHint: QuestAttemptContext | undefined = reference?.questId && reference.checkpointId && reference.attemptId
    ? { contractVersion: QUEST_DEV_VERSION, questId: reference.questId, checkpointId: reference.checkpointId, attemptId: reference.attemptId }
    : undefined;
  const submission = submissionHint && readQuestSubmitHint(sessionSignal, submissionHint) ? submissionHint : undefined;

  function startAction() {
    const scope = createScope();
    if (!scope.isCurrent()) return;
    if (operations.current?.key !== operationKey) {
      operations.current = { key: operationKey, ids: new Map(), running: false };
    }
    const current = operations.current;
    if (current.running) return;
    current.running = true;
    setLaunchState({ key: operationKey, busy: true });
    return { scope, current };
  }

  async function onLaunch(questId: string, checkpointId: string, action: QuestActionKind) {
    const operation = startAction();
    if (!operation) return;
    const { scope, current } = operation;
    const actionKey = JSON.stringify([questId, checkpointId, action]);
    try {
      let operationId = current.ids.get(actionKey);
      if ((action === "start" || action === "replay") && !operationId) {
        operationId = crypto.randomUUID();
        current.ids.set(actionKey, operationId);
      }
      const binding = await launchDevQuest(questId, checkpointId, action, operationId, scope);
      if (!scope.isCurrent()) return;
      current.ids.delete(actionKey);
      navigate(questAttemptPath(binding));
    } catch (error) {
      if (!scope.isCurrent()) return;
      if (error instanceof ApiError && error.status >= 400 && error.status < 500) current.ids.delete(actionKey);
      const denied = error instanceof ApiError && [403, 404, 409].includes(error.status);
      const message = denied ? "This checkpoint activity is unavailable." : "Could not open this checkpoint. Try again or check its current status.";
      setLaunchState({ key: operationKey, busy: false, error: message });
    } finally {
      current.running = false;
    }
  }

  async function onAbandon(attemptId: string) {
    const operation = startAction();
    if (!operation) return;
    const { scope, current } = operation;
    try {
      await abandonQuestAttempt(attemptId, scope);
      if (scope.isCurrent()) navigate("/learn/quests", { replace: true });
    } catch (error) {
      if (!scope.isCurrent()) return;
      if (error instanceof ApiError && error.status === 404) {
        navigate("/learn/quests", { replace: true });
        return;
      }
      setLaunchState({ key: operationKey, busy: false, error: "Could not abandon this attempt. Check its current status." });
    } finally {
      current.running = false;
    }
  }

  return <QuestPage readQuest={readQuest} scopeKey={selection.key} submission={submission} refreshKey={locationKey}
    showPrerequisite={!import.meta.env.DEV && reference !== undefined && !reference.questId && !reference.checkpointId && !reference.attemptId}
    showAllQuestsLink={Boolean(reference?.questId || reference?.attemptId)}
    onLaunch={onLaunch} onAbandon={onAbandon} launchBusy={actionState?.busy} launchError={actionState?.error} />;
}
