import type { AttemptPublic } from "../lessons/types";
import {
  decodeQuestAttemptContext, decodeQuestReadReference, questReferenceSearch,
  type QuestAttemptContext, type QuestReadReference,
} from "./quest-contract-v0";

export const QUEST_ATTEMPT_UNAVAILABLE = "Could not verify this Quest attempt.";

export class QuestAttemptVerificationError extends Error {
  constructor() {
    super(QUEST_ATTEMPT_UNAVAILABLE);
  }
}

export function questAttemptPath({ attemptId, questId, checkpointId }: QuestAttemptContext) {
  return `/learn/attempts/${encodeURIComponent(attemptId)}?${questReferenceSearch({ questId, checkpointId })}`;
}

// The URL selects the expected binding. Only the authorized Attempt read can establish it.
export function readQuestAttemptReference(attemptId: string, search: string): QuestReadReference | undefined {
  const query = new URLSearchParams(search);
  if (!query.has("questId") && !query.has("checkpointId") && !query.has("attemptId")) return;
  try {
    if (!query.has("attemptId")) query.set("attemptId", attemptId);
    const reference = decodeQuestReadReference(query);
    if (reference.questId && reference.checkpointId && reference.attemptId === attemptId) return reference;
  } catch {
    throw new QuestAttemptVerificationError();
  }
  throw new QuestAttemptVerificationError();
}

export function verifyQuestAttempt(attempt: AttemptPublic, expected: QuestReadReference): QuestAttemptContext {
  try {
    const binding = decodeQuestAttemptContext(attempt?.questContext, expected);
    const resultMatches = attempt.status === "submitted"
      ? binding.submitPending !== true && attempt.result?.attemptId === binding.attemptId
      : attempt.status === "in_progress" && attempt.result === undefined;
    if (attempt.id === binding.attemptId && attempt.kind === "lesson" && resultMatches) return binding;
  } catch {
    throw new QuestAttemptVerificationError();
  }
  throw new QuestAttemptVerificationError();
}
