import { request, type RequestScope } from "../../shared/api";

interface PrerequisiteLesson {
  id: string;
  title: string;
}

export interface QuestActivationRule {
  lessonId: string;
  minimumCorrectPercent: number;
}

export interface QuestActivationEditor {
  quests: Array<{
    questId: string;
    questTitle: string;
    rule: QuestActivationRule;
    checkpointLessonIds: string[];
  }>;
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

const adminPath = "/admin/quests/activation";

export async function readQuestActivation(scope: RequestScope) {
  const { data } = await request<QuestActivationEditor>("GET", adminPath, undefined, scope);
  return data;
}

export async function updateQuestActivation(questId: string, rule: QuestActivationRule, expected: QuestActivationRule, scope: RequestScope) {
  const { data } = await request<QuestActivationRule>("PUT", adminPath, { questId, rule, expected }, scope);
  return data;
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
