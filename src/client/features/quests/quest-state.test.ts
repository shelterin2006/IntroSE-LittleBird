import { describe, expect, it } from "vitest";
import {
  availableQuestActions,
  latestQuestSnapshot,
  pendingQuestRewards,
  questResultNextPath,
  questTargetPath,
  resolveQuestSubmission,
  uniqueQuestOutcomes,
  type QuestCheckpoint,
  type QuestSnapshot,
  type QuestSubmissionRef,
} from "./quest-state";

const attempt: QuestSubmissionRef = { checkpointId: "checkpoint-b", attemptId: "attempt-42" };
const lastConfirmed: QuestSnapshot = {
  revision: 2,
  quests: [{
    id: "quest-1", title: "Read the city", status: "in_progress",
    checkpoints: [
      { id: "checkpoint-b", title: "First step", status: "in_progress" },
      { id: "checkpoint-a", title: "Second step", status: "locked", lockReason: "Complete the first step." },
    ],
  }],
  submission: { ...attempt, status: "pending" },
  grants: [],
  zones: [],
};

describe("confirmed Quest state", () => {
  it("preserves supplied order and ignores older and repeated reads", () => {
    expect(lastConfirmed.quests[0]?.checkpoints.map(({ id }) => id)).toEqual(["checkpoint-b", "checkpoint-a"]);
    expect(latestQuestSnapshot(lastConfirmed, { ...lastConfirmed, revision: 1, quests: [] })).toBe(lastConfirmed);
    expect(latestQuestSnapshot(lastConfirmed, { ...lastConfirmed, quests: [] })).toBe(lastConfirmed);
  });

  it("accepts a newer confirmed snapshot and displays repeated outcome IDs once", () => {
    const grant = { id: "grant-1", title: "First grant" };
    const secondGrant = { id: "grant-2", title: "Second grant" };
    const unlock = { id: "zone-1", title: "Opened zone", status: "open" as const };
    const newer = { ...lastConfirmed, revision: 3, grants: [grant, secondGrant, grant], zones: [unlock, unlock] };
    expect(latestQuestSnapshot(lastConfirmed, newer)).toBe(newer);
    expect(uniqueQuestOutcomes(newer.grants)).toEqual([grant, secondGrant]);
    expect(uniqueQuestOutcomes(newer.zones)).toEqual([unlock]);
  });

  it("accepts a newer verified empty Quest list", () => {
    const empty = { ...lastConfirmed, revision: 3, quests: [], submission: undefined };
    expect(latestQuestSnapshot(lastConfirmed, empty).quests).toEqual([]);
  });

  it("keeps a submission pending until evidence matches both checkpoint and attempt", () => {
    const otherAttempt = { ...attempt, attemptId: "previous-attempt", status: "confirmed_incomplete" as const };
    const otherCheckpoint = { ...attempt, checkpointId: "checkpoint-a", status: "confirmed_incomplete" as const };
    for (const submission of [otherAttempt, otherCheckpoint, undefined]) {
      expect(resolveQuestSubmission({ ...lastConfirmed, submission }, attempt)).toEqual({ ...attempt, status: "pending" });
    }
    const incomplete = { ...attempt, status: "confirmed_incomplete" as const };
    expect(resolveQuestSubmission({ ...lastConfirmed, submission: incomplete }, attempt)).toEqual(incomplete);
    expect(resolveQuestSubmission({ ...lastConfirmed, submission: incomplete })).toEqual(incomplete);
    expect(resolveQuestSubmission(lastConfirmed)).toEqual({ ...attempt, status: "pending" });
  });

  it("does not infer a submission result from checkpoint completion or a newer read", () => {
    const priorCompleted = { ...lastConfirmed, submission: undefined };
    expect(resolveQuestSubmission(priorCompleted, attempt)).toEqual({ ...attempt, status: "pending" });
    const complete = { ...attempt, status: "confirmed_complete" as const };
    expect(resolveQuestSubmission({ ...lastConfirmed, submission: complete }, attempt)).toEqual(complete);
  });

  it("requires the quest ID to match when the activity carries a quest binding", () => {
    const submitted = { ...attempt, questId: "quest-1" };
    const completion = { ...submitted, status: "confirmed_complete" as const };
    expect(resolveQuestSubmission({ ...lastConfirmed, submission: { ...completion, questId: "quest-2" } }, submitted))
      .toEqual({ ...submitted, status: "pending" });
    expect(resolveQuestSubmission({ ...lastConfirmed, submission: completion }, submitted)).toEqual(completion);
  });
});

describe("Quest outcome evidence", () => {
  it("shows only explicit pending reward evidence and gives a matching grant precedence", () => {
    const reward = { id: "reward-1", title: "First reward" };
    const other = { id: "reward-2", title: "Second reward" };
    expect(pendingQuestRewards(lastConfirmed)).toEqual([]);
    expect(pendingQuestRewards({ ...lastConfirmed, pendingRewards: [reward, reward] })).toEqual([reward]);
    expect(pendingQuestRewards({ ...lastConfirmed, pendingRewards: [reward, other], grants: [reward] })).toEqual([other]);
  });

  it("does not use a general result destination as evidence of zone access", () => {
    expect(questResultNextPath({ ...lastConfirmed, nextAction: { kind: "sector", part: 5 } })).toBeUndefined();
    expect(questResultNextPath({ ...lastConfirmed, nextAction: { kind: "lesson", id: "lesson-1" } }))
      .toBe("/learn/lessons/lesson-1");
    expect(questResultNextPath({ ...lastConfirmed, nextAction: { kind: "lesson", id: "../profile" } })).toBeUndefined();
  });
});

describe("authorized Quest actions", () => {
  const checkpoint: QuestCheckpoint = {
    id: "checkpoint-1", title: "Read the city", status: "completed",
    actions: [
      { kind: "review", target: { kind: "attempt", id: "attempt-42" } },
      { kind: "replay", target: { kind: "lesson", id: "lesson-1" } },
    ],
  };

  it("distinguishes Review and explicitly granted Replay, and withholds both when locked", () => {
    expect(availableQuestActions(checkpoint).map(({ kind }) => kind)).toEqual(["review", "replay"]);
    expect(availableQuestActions({ ...checkpoint, actions: checkpoint.actions?.slice(0, 1) }).map(({ kind }) => kind)).toEqual(["review"]);
    expect(availableQuestActions({ ...checkpoint, status: "locked", lockReason: "Finish the prerequisite." })).toEqual([]);
  });

  it("accepts supported next actions and drops malformed or mismatched activity targets", () => {
    expect(questTargetPath({ kind: "lesson", id: "lesson-1" })).toBe("/learn/lessons/lesson-1");
    expect(questTargetPath({ kind: "attempt", id: "attempt-42" })).toBe("/learn/attempts/attempt-42");
    expect(questTargetPath({ kind: "sector", part: 5 })).toBe("/learn/sectors/5");
    for (const id of ["", "../profile", "..", "//external.test", "attempt%2f1"]) {
      expect(questTargetPath({ kind: "attempt", id })).toBeUndefined();
    }
    expect(questTargetPath({ kind: "sector", part: 9 })).toBeUndefined();
    expect(availableQuestActions({ ...checkpoint, actions: [
      { kind: "start", target: { kind: "attempt", id: "attempt-42" } },
      { kind: "continue", target: { kind: "lesson", id: "lesson-1" } },
      { kind: "replay", target: { kind: "sector", part: 5 } },
    ] })).toEqual([]);
  });
});
