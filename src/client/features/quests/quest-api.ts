import { request, type RequestScope } from "../../shared/api";
import { QuestAttemptVerificationError } from "./quest-attempt-route";
import {
  decodeQuestLaunch, decodeQuestSnapshot, decodeQuestSubmit, questReferenceSearch,
  type QuestAttemptContext, type QuestReadReference,
} from "./quest-contract-v0";
import type { QuestActionKind } from "./quest-state";

const path = "/dev/fg07/v0";

export async function readDevQuest(reference: QuestReadReference, scope: RequestScope) {
  const query = questReferenceSearch(reference).toString();
  const { data } = await request<unknown>("GET", `${path}/quests${query ? `?${query}` : ""}`, undefined, scope);
  return decodeQuestSnapshot(data, reference);
}

export async function launchDevQuest(
  questId: string, checkpointId: string, action: QuestActionKind, operationId: string | undefined, scope: RequestScope,
) {
  const { data } = await request<unknown>("POST",
    `${path}/quests/${encodeURIComponent(questId)}/checkpoints/${encodeURIComponent(checkpointId)}/launch`,
    { action, operationId }, scope);
  return decodeQuestLaunch(data, { questId, checkpointId });
}

export async function submitDevQuest(binding: QuestAttemptContext, scope: RequestScope) {
  const { data } = await request<unknown>("POST", `${path}/attempts/${encodeURIComponent(binding.attemptId)}/submit`, undefined, scope);
  try {
    return decodeQuestSubmit(data, binding);
  } catch {
    throw new QuestAttemptVerificationError();
  }
}
