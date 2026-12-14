import { describe, expect, it } from "vitest";
import { clearQuestSubmitHint, readQuestSubmitHint, storeQuestSubmitHint } from "./quest-activity-reference";
import { devBinding, devOtherAttemptId } from "./test/dev-fixtures";

describe("transient Quest submit hints", () => {
  it("keeps only the exact binding in the active authenticated session", () => {
    const active = new AbortController();
    const otherSession = new AbortController();
    const binding = devBinding();
    const otherCheckpoint = { ...binding, checkpointId: "another-checkpoint" };
    const otherAttempt = devBinding(devOtherAttemptId);
    storeQuestSubmitHint(active.signal, binding);
    storeQuestSubmitHint(active.signal, otherAttempt);

    expect(readQuestSubmitHint(active.signal, binding)).toBe(true);
    expect(readQuestSubmitHint(active.signal, otherCheckpoint)).toBe(false);
    expect(readQuestSubmitHint(otherSession.signal, binding)).toBe(false);
    expect(readQuestSubmitHint(undefined, binding)).toBe(false);

    clearQuestSubmitHint(active.signal, binding);
    expect(readQuestSubmitHint(active.signal, binding)).toBe(false);
    expect(readQuestSubmitHint(active.signal, otherAttempt)).toBe(true);
  });

  it("clears a revoked session and rejects late writes through its old signal", () => {
    const previous = new AbortController();
    const binding = devBinding();
    storeQuestSubmitHint(previous.signal, binding);
    previous.abort();
    storeQuestSubmitHint(previous.signal, binding);

    expect(readQuestSubmitHint(previous.signal, binding)).toBe(false);
    expect(readQuestSubmitHint(new AbortController().signal, binding)).toBe(false);
  });
});
