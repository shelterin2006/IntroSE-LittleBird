import { describe, expect, it } from "vitest";
import {
  decodeQuestLaunch, decodeQuestReadReference, decodeQuestSnapshot, decodeQuestSubmit, questReferenceSearch,
} from "./quest-contract-v0";
import { devAttemptId, devBinding, devOtherAttemptId, devSnapshot } from "./test/dev-fixtures";

describe("proposed FG07 development decoder", () => {
  it("normalizes the selector and preserves checkpoint order and explicit action choices", () => {
    const reference = decodeQuestReadReference(new URLSearchParams(`attemptId=${devAttemptId}&checkpointId=dev-first-briefing&questId=dev-starter`));
    const binding = devBinding();
    expect(questReferenceSearch(reference).toString()).toBe(`questId=dev-starter&checkpointId=dev-first-briefing&attemptId=${devAttemptId}`);
    const snapshot = decodeQuestSnapshot({
      ...devSnapshot(["review", "replay"], 4, "completed"), submission: { ...binding, status: "confirmed_incomplete" },
    }, reference);
    expect(snapshot.quests[0]?.checkpoints.map((item) => item.id)).toEqual(["dev-first-briefing", "dev-field-practice"]);
    expect(snapshot.quests[0]?.checkpoints[0]?.allowedActions).toEqual(["review", "replay"]);
    expect(snapshot.submission).toEqual({ questId: binding.questId, checkpointId: binding.checkpointId, attemptId: binding.attemptId, status: "confirmed_incomplete" });
  });

  it("accepts the empty projection and rejects an invalid version, revision, nested field or protected scope", () => {
    const payload = devSnapshot();
    expect(decodeQuestSnapshot({ ...payload, quests: [] }, {}).quests).toEqual([]);
    expect(() => decodeQuestSnapshot({ ...payload, contractVersion: "fg07/v1" }, {})).toThrow();
    expect(() => decodeQuestSnapshot({ ...payload, revision: Number.MAX_SAFE_INTEGER + 1 }, {})).toThrow();
    expect(() => decodeQuestSnapshot({ ...payload, grants: [{ id: "award-1", title: null }] }, {})).toThrow();
    expect(() => decodeQuestSnapshot({ ...payload, submission: { ...devBinding(devOtherAttemptId), status: "confirmed_complete" } }, devBinding())).toThrow();
    expect(() => decodeQuestReadReference(new URLSearchParams("questId=a&questId=b"))).toThrow();
    expect(() => decodeQuestReadReference(new URLSearchParams("checkpointId=a"))).toThrow();
    expect(() => decodeQuestReadReference(new URLSearchParams("attemptId=../replay"))).toThrow();
    expect(() => decodeQuestReadReference(new URLSearchParams("owner=x"))).toThrow();
  });

  it("accepts authored checkpoint score boundaries and rejects invalid scores", () => {
    const payload = devSnapshot();
    const firstQuest = payload.quests[0]!;
    const first = firstQuest.checkpoints[0]!;
    const withScore = (score: unknown) => ({
      ...payload, quests: [{ ...firstQuest, checkpoints: [{ ...first, minimumCorrectPercent: score }] }],
    });
    for (const score of [1, 100]) {
      expect(decodeQuestSnapshot(withScore(score), {}).quests[0]?.checkpoints[0]?.minimumCorrectPercent).toBe(score);
    }
    for (const score of [0, -1, 101, 3.5, "50", null]) {
      expect(() => decodeQuestSnapshot(withScore(score), {})).toThrow();
    }
  });

  it("allows multiple quests in the collection and requires exactly the selected quest in a protected read", () => {
    const payload = devSnapshot();
    const selectedQuest = payload.quests[0]!;
    const otherQuest = { ...selectedQuest, id: "another-quest", title: "Another quest" };
    const collection = { ...payload, quests: [otherQuest, selectedQuest] };
    const { questId, checkpointId } = devBinding();

    expect(decodeQuestSnapshot(collection, {}).quests.map((row) => row.id)).toEqual([otherQuest.id, questId]);
    expect(decodeQuestSnapshot(payload, { questId }).quests.map((row) => row.id)).toEqual([questId]);
    expect(decodeQuestSnapshot(payload, { questId, checkpointId }).quests[0]?.checkpoints).toHaveLength(2);
    expect(() => decodeQuestSnapshot(collection, { questId })).toThrow();
    expect(() => decodeQuestSnapshot({ ...payload, quests: [] }, { questId })).toThrow();
    expect(() => decodeQuestSnapshot(payload, { checkpointId })).toThrow();
    expect(() => decodeQuestSnapshot(payload, { questId, checkpointId: "other-checkpoint" })).toThrow();
  });

  it("requires explicit attempt evidence and matches each supplied selector while allowing pending", () => {
    const { questId, checkpointId, attemptId } = devBinding();
    const payload = devSnapshot(["continue"], 2, "in_progress");
    const submission = { questId, checkpointId, attemptId, status: "pending" };
    const matching = { ...payload, submission };
    const selectedQuest = payload.quests[0]!;
    const extraQuest = { ...selectedQuest, id: "extra-quest" };

    expect(decodeQuestSnapshot(matching, { attemptId }).submission).toEqual(submission);
    expect(decodeQuestSnapshot(matching, { questId, checkpointId, attemptId }).submission).toEqual(submission);
    expect(() => decodeQuestSnapshot(payload, { attemptId })).toThrow();
    expect(() => decodeQuestSnapshot({ ...matching, quests: [...payload.quests, extraQuest] }, { attemptId })).toThrow();
    expect(() => decodeQuestSnapshot(matching, { attemptId: devOtherAttemptId })).toThrow();
    expect(() => decodeQuestSnapshot(matching, { attemptId, questId: extraQuest.id })).toThrow();
    expect(() => decodeQuestSnapshot(matching, { attemptId, checkpointId: "dev-field-practice" })).toThrow();
    expect(() => decodeQuestSnapshot({ ...matching, submission: { ...submission, checkpointId: "absent-checkpoint" } }, { attemptId })).toThrow();
  });

  it("rejects unknown actions and a locked action leak", () => {
    const rejectActions = ["export", "start"];
    for (const action of rejectActions) {
      const payload = devSnapshot();
      const firstQuest = payload.quests[0]!;
      const locked = { ...firstQuest.checkpoints[1], allowedActions: [action] };
      expect(() => decodeQuestSnapshot({
        ...payload, quests: [{ ...firstQuest, checkpoints: [firstQuest.checkpoints[0], locked] }],
      }, {})).toThrow();
    }
  });

  it("accepts only the returned attempt as launch target and correlates submit by the exact binding", () => {
    const binding = devBinding();
    expect(decodeQuestLaunch({ ...binding, target: { kind: "attempt", id: binding.attemptId } }, binding)).toEqual(binding);
    expect(() => decodeQuestLaunch({ ...binding, target: { kind: "lesson", id: binding.attemptId } }, binding)).toThrow();
    expect(() => decodeQuestLaunch({ ...binding, target: { kind: "attempt", id: "//other.invalid" } }, binding)).toThrow();
    expect(() => decodeQuestLaunch({ ...binding, target: { kind: "attempt", id: devOtherAttemptId } }, binding)).toThrow();
    expect(decodeQuestSubmit({ ...binding, status: "pending" }, binding)).toBe("pending");
    expect(() => decodeQuestSubmit({ ...binding, status: "pending", result: { attemptId: binding.attemptId } }, binding)).toThrow();
    expect(() => decodeQuestSubmit({ ...devBinding(devOtherAttemptId), status: "pending" }, binding)).toThrow();
    expect(() => decodeQuestSubmit({ ...binding, status: "submitted", result: { attemptId: devOtherAttemptId } }, binding)).toThrow();
  });
});
