import { describe, expect, it } from "vitest";
import {
  QuestAttemptVerificationError, questAttemptPath, readQuestAttemptReference, verifyQuestAttempt,
} from "./quest-attempt-route";
import { devAttempt, devBinding, devOtherAttemptId, devResult } from "./test/dev-fixtures";

const { attemptId, checkpointId, questId } = devBinding();
const expected = { attemptId, checkpointId, questId };

describe("FG07 activity handoff", () => {
  it("retains the exact route reference for reload and leaves other standalone query parameters alone", () => {
    const url = new URL(questAttemptPath(devBinding()), "http://localhost");
    expect(url.pathname).toBe(`/learn/attempts/${attemptId}`);
    expect(readQuestAttemptReference(attemptId, url.search)).toEqual(expected);
    expect(readQuestAttemptReference(attemptId, "?review=1")).toBeUndefined();
  });

  it.each([
    `?questId=${questId}`,
    `?questId=${questId}&checkpointId=${checkpointId}&checkpointId=another`,
    `?questId=${questId}&checkpointId=${checkpointId}&attemptId=${devOtherAttemptId}`,
  ])("rejects ambiguous or incomplete launch references %s", (search) => {
    expect(() => readQuestAttemptReference(attemptId, search)).toThrow(QuestAttemptVerificationError);
  });

  it("accepts an owner-verified pending activity and the stored result for the same binding", () => {
    const pending = { ...devBinding(), submitPending: true };
    expect(verifyQuestAttempt({ ...devAttempt(), questContext: pending }, expected)).toEqual(pending);
    expect(verifyQuestAttempt(devAttempt(attemptId, devResult()), expected)).toEqual(devBinding());
  });

  it.each([
    { ...devAttempt(), questContext: undefined },
    { ...devAttempt(), questContext: { ...devBinding(), checkpointId: "another-checkpoint" } },
    { ...devAttempt(), questContext: { ...devBinding(), questId: "another-quest" } },
    { ...devAttempt(), id: devOtherAttemptId },
    { ...devAttempt(), kind: "diagnostic" } as const,
    devAttempt(attemptId, devResult(devOtherAttemptId)),
    { ...devAttempt(attemptId, devResult()), result: undefined },
    { ...devAttempt(attemptId, devResult()), questContext: { ...devBinding(), submitPending: true } },
  ])("withholds unverified activity data or result %#", (attempt) => {
    expect(() => verifyQuestAttempt(attempt, expected)).toThrow(QuestAttemptVerificationError);
  });
});
