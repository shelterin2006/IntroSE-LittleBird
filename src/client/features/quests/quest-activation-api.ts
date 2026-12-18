import { request, type RequestScope } from "../../shared/api";

interface PrerequisiteLesson {
  id: string;
  title: string;
}

export interface QuestActivationRule {
  lessonId: string;
  minimumCorrectPercent: number;
}

export interface QuestCheckpointInput extends QuestActivationRule {
  title: string;
  replayAllowed: boolean;
}

export interface QuestDefinition {
  title: string;
  rule: QuestActivationRule;
  checkpoints: QuestCheckpointInput[];
  rewardTitle: string;
}

export interface AdminQuestCheckpoint extends QuestCheckpointInput {
  lesson?: { title: string; slug: string; part: number; version: number; status: "draft" | "published" | "archived" };
}

export interface AdminQuest {
  questId: string;
  questTitle: string;
  rule: QuestActivationRule | null;
  checkpointLessonIds: string[];
  checkpoints: AdminQuestCheckpoint[];
  rewardTitle: string;
  version: number;
  status: "draft" | "published" | "archived";
}

export interface QuestActivationEditor {
  quests: AdminQuest[];
  lessons: Array<PrerequisiteLesson & { slug: string; part: number }>;
}

export interface QuestRequirement {
  questId: string;
  questTitle: string;
  minimumCorrectPercent: number;
  lesson?: PrerequisiteLesson;
  bestScore?: { correctCount: number; totalCount: number };
  qualified: boolean;
}

const adminPath = "/admin/quests";

export async function readQuestActivation(scope: RequestScope) {
  const { data } = await request<QuestActivationEditor>("GET", `${adminPath}/activation`, undefined, scope);
  return data;
}

export async function updateQuestActivation(quest: AdminQuest, rule: QuestActivationRule, scope: RequestScope) {
  const { data } = await request<QuestActivationRule>("PUT", `${adminPath}/activation`,
    { questId: quest.questId, rule, expected: quest.rule, expectedVersion: quest.version }, scope);
  return data;
}

export async function saveQuestDraft(questId: string, definition: QuestDefinition, current: AdminQuest | undefined, scope: RequestScope) {
  if (current) {
    await request("PUT", `${adminPath}/${encodeURIComponent(questId)}`, { ...definition, version: current.version }, scope);
  } else {
    await request("POST", adminPath, { ...definition, questId }, scope);
  }
}

export async function changeQuestStatus(quest: AdminQuest, action: "publish" | "archive", scope: RequestScope) {
  await request("POST", `${adminPath}/${encodeURIComponent(quest.questId)}/${action}`, { version: quest.version }, scope);
}

export interface QuestRequirementList {
  assignedQuestIds: string[];
  requirements: QuestRequirement[];
}

export async function readQuestRequirements(scope: RequestScope) {
  const { data } = await request<QuestRequirementList>("GET", "/quests/requirements", undefined, scope);
  return data;
}

export async function isQuestCheckpointLesson(lessonId: string, scope: RequestScope) {
  const { data } = await request<{ checkpoint: boolean }>("GET", `/quests/checkpoint-lessons/${encodeURIComponent(lessonId)}`, undefined, scope);
  return data.checkpoint;
}
