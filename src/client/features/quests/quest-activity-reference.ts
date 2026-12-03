import { questReferenceSearch, type QuestAttemptContext } from "./quest-contract-v0";

// These hints are meaningful only in the active auth session in this document.
const submitHints = new WeakMap<AbortSignal, Set<string>>();

function referenceValue(binding: QuestAttemptContext) {
  return `${binding.contractVersion}?${questReferenceSearch(binding)}`;
}

export function readQuestSubmitHint(session: AbortSignal | undefined, binding: QuestAttemptContext) {
  return session !== undefined && !session.aborted && submitHints.get(session)?.has(referenceValue(binding)) === true;
}

export function storeQuestSubmitHint(session: AbortSignal | undefined, binding: QuestAttemptContext) {
  if (!session || session.aborted) return;
  let hints = submitHints.get(session);
  if (!hints) {
    hints = new Set();
    submitHints.set(session, hints);
    session.addEventListener("abort", () => submitHints.delete(session), { once: true });
  }
  hints.add(referenceValue(binding));
}

export function clearQuestSubmitHint(session: AbortSignal | undefined, binding: QuestAttemptContext) {
  if (session) submitHints.get(session)?.delete(referenceValue(binding));
}

export function questReturnPath(binding: QuestAttemptContext, confirmAttempt: boolean) {
  const { questId, checkpointId, attemptId } = binding;
  return `/learn/quests?${questReferenceSearch({ questId, checkpointId, attemptId: confirmAttempt ? attemptId : undefined })}`;
}
