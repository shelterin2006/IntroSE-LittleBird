import type { AttemptPublic, AttemptResult } from "../../lessons/types";
import { QUEST_DEV_VERSION, type QuestAttemptContext } from "../quest-contract-v0";
import type { QuestActionKind } from "../quest-state";

export const devQuestId = "dev-starter";
export const devCheckpointId = "dev-first-briefing";
export const devAttemptId = "00000000-0000-4000-8000-000000000043";
export const devReplayAttemptId = "00000000-0000-4000-8000-000000000044";
export const devOtherAttemptId = "00000000-0000-4000-8000-000000000045";
const lessonId = "00000000-0000-4000-8000-000000000042";
const secondLessonId = "00000000-0000-4000-8000-000000000046";

export function devBinding(attemptId = devAttemptId): QuestAttemptContext {
  return { contractVersion: QUEST_DEV_VERSION, questId: devQuestId, checkpointId: devCheckpointId, attemptId };
}

export function devSnapshot(
  actions: QuestActionKind[] = ["start"],
  revision = 1,
  status: "available" | "in_progress" | "completed" = "available",
) {
  const fieldPractice = { id: "dev-field-practice", title: "Field practice", lessonId: secondLessonId };
  return {
    contractVersion: QUEST_DEV_VERSION, revision,
    quests: [{ id: devQuestId, title: "Evening dispatch", status: status === "completed" ? "in_progress" : status, allowedActions: [], checkpoints: [
      { id: devCheckpointId, title: "First briefing", lessonId, status, allowedActions: actions },
      status === "completed"
        ? { ...fieldPractice, status: "available", allowedActions: ["start"] }
        : { ...fieldPractice, status: "locked", lockReason: "Complete First briefing first.", allowedActions: [] },
    ] }],
    grants: [], pendingRewards: [], zones: [],
  };
}

export function devAttempt(attemptId = devAttemptId, result?: AttemptResult): AttemptPublic {
  return {
    id: attemptId, kind: "lesson", targetId: lessonId, contentVersion: 1, playbackPolicy: "unlimited",
    status: result ? "submitted" : "in_progress", startedAt: "2026-12-02T01:00:00Z",
    submittedAt: result ? "2026-12-02T01:10:00Z" : null, result, answers: [],
    questContext: devBinding(attemptId),
    groups: [{
      id: "group-1", version: 1, toeicPart: 5, format: "SENTENCE_COMPLETION",
      convention: "standard", position: 1, resources: [],
      questions: [{
        id: "question-1", version: 1, groupId: "group-1", position: 1, skill: "reading", toeicPart: 5,
        format: "SENTENCE_COMPLETION", answerType: "SINGLE_CHOICE", level: 1, levelName: "Street Kid",
        topic: "grammar", skillTags: [], resourceRefs: [], prompt: "The train ___ on time.",
        options: [{ id: "option-a", label: "A", text: "is" }, { id: "option-b", label: "B", text: "are" }],
      }],
    }],
  };
}

export function devResult(attemptId = devAttemptId): AttemptResult {
  return {
    schemaVersion: 1, attemptId, totalCount: 1, correctCount: 1, incorrectAnsweredCount: 0,
    unansweredCount: 0, accuracy: 100, skillResults: [], partResults: [], feedback: [],
  };
}
