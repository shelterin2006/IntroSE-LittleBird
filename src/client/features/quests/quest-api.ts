import { request, type RequestScope } from "../../shared/api";
import { QuestAttemptVerificationError } from "./quest-attempt-route";
import {
  decodeQuestLaunch, decodeQuestSnapshot, decodeQuestSubmit, questReferenceSearch, QUEST_DEV_VERSION,
  type QuestAttemptContext, type QuestReadReference,
} from "./quest-contract-v0";
import type { QuestActionKind } from "./quest-state";

const questPath = import.meta.env.DEV ? "/dev/fg07/v0/quests" : "/quests";
const attemptPath = import.meta.env.DEV ? "/dev/fg07/v0/attempts" : "/quests/attempts";

export async function readQuestCatalogAvailability(signal: AbortSignal): Promise<boolean> {
  const { data } = await request<{ questContract?: string }>("GET", "/health", undefined, { signal });
  return data?.questContract === QUEST_DEV_VERSION;
}

export async function readDevQuest(reference: QuestReadReference, scope: RequestScope) {
  const query = questReferenceSearch(reference).toString();
  const { data } = await request<unknown>("GET", `${questPath}${query ? `?${query}` : ""}`, undefined, scope);
  return decodeQuestSnapshot(data, reference);
}

export async function launchDevQuest(
  questId: string, checkpointId: string, action: QuestActionKind, operationId: string | undefined, scope: RequestScope,
) {
  const { data } = await request<unknown>("POST",
    `${questPath}/${encodeURIComponent(questId)}/checkpoints/${encodeURIComponent(checkpointId)}/launch`,
    { action, operationId }, scope);
  return decodeQuestLaunch(data, { questId, checkpointId });
}

export async function abandonQuestAttempt(attemptId: string, scope: RequestScope) {
  await request("POST", `${attemptPath}/${encodeURIComponent(attemptId)}/abandon`, undefined, scope);
}

export async function submitDevQuest(binding: QuestAttemptContext, scope: RequestScope) {
  const { data } = await request<unknown>("POST", `${attemptPath}/${encodeURIComponent(binding.attemptId)}/submit`, undefined, scope);
  try {
    return decodeQuestSubmit(data, binding);
  } catch {
    throw new QuestAttemptVerificationError();
  }
}
