import { describe, expect, it } from "vitest";
import {
  TUTORIAL_STEPS,
  clampStepIndex,
  isLastStep,
  nextStepIndex,
  prevStepIndex,
  readTutorialStatus,
  recordKeyTested,
  shouldAutoOpenTutorial,
  tutorialStorageKey,
  writeTutorialStatus,
  type StorageLike,
} from "./tutorial-state";

function memoryStorage(initial: Record<string, string> = {}): StorageLike {
  const map = new Map(Object.entries(initial));
  return {
    getItem: (key) => map.get(key) ?? null,
    setItem: (key, value) => { map.set(key, value); },
  };
}

describe("tutorial-state", () => {
  it("defines nine ordered walkthrough steps covering HUD, NEXUS Scan, Hero, and leveling mechanics", () => {
    expect(TUTORIAL_STEPS).toHaveLength(9);
    const ids = TUTORIAL_STEPS.map((step) => step.id);
    expect(new Set(ids).size).toBe(TUTORIAL_STEPS.length);
    expect(ids).toEqual(expect.arrayContaining(["hud-gig", "hud-maps", "hud-rook", "hud-nexus", "nexus", "birdie-hero", "leveling"]));
    for (const step of TUTORIAL_STEPS) {
      expect(step.title.trim().length).toBeGreaterThan(0);
      expect(step.tips.length).toBeGreaterThanOrEqual(2);
      expect(step.route.startsWith("/")).toBe(true);
    }
  });

  it("clamps step navigation safely at boundaries", () => {
    const last = TUTORIAL_STEPS.length - 1;
    expect(clampStepIndex(-5)).toBe(0);
    expect(clampStepIndex(99)).toBe(last);
    expect(clampStepIndex(Number.NaN)).toBe(0);
    expect(prevStepIndex(0)).toBe(0);
    expect(prevStepIndex(2)).toBe(1);
    expect(nextStepIndex(0)).toBe(1);
    expect(nextStepIndex(last)).toBe(last);
    expect(isLastStep(last - 1)).toBe(false);
    expect(isLastStep(last)).toBe(true);
  });

  it("auto-opens only for unseen learners on eligible workspace routes", () => {
    expect(shouldAutoOpenTutorial("learner", "/learn/map", "unseen")).toBe(true);
    expect(shouldAutoOpenTutorial("learner", "/learn/map/neon-docks", "unseen")).toBe(true);
    expect(shouldAutoOpenTutorial("learner", "/learn/profile", "unseen")).toBe(true);

    // Already completed or dismissed
    expect(shouldAutoOpenTutorial("learner", "/learn/map", "completed")).toBe(false);
    expect(shouldAutoOpenTutorial("learner", "/learn/map", "dismissed")).toBe(false);

    // Excluded roles
    expect(shouldAutoOpenTutorial("admin", "/admin/lessons", "unseen")).toBe(false);
    expect(shouldAutoOpenTutorial(undefined, "/learn/map", "unseen")).toBe(false);

    // Excluded routes (onboarding and active exam attempts)
    expect(shouldAutoOpenTutorial("learner", "/learn/onboarding", "unseen")).toBe(false);
    expect(shouldAutoOpenTutorial("learner", "/learn/attempts/abc", "unseen")).toBe(false);
    expect(shouldAutoOpenTutorial("learner", "/learn/mock-exams/attempts/xyz", "unseen")).toBe(false);
  });

  it("isolates tutorial status per user id and handles corrupt or throwing storage safely", () => {
    const storage = memoryStorage();
    expect(readTutorialStatus("user-a", storage)).toBe("unseen");
    expect(readTutorialStatus("", storage)).toBe("unseen");

    writeTutorialStatus("user-a", "completed", storage);
    expect(readTutorialStatus("user-a", storage)).toBe("completed");
    expect(readTutorialStatus("user-b", storage)).toBe("unseen");

    writeTutorialStatus("user-b", "dismissed", storage);
    expect(readTutorialStatus("user-b", storage)).toBe("dismissed");

    // Corrupt value falls back to unseen
    const corrupt = memoryStorage({ [tutorialStorageKey("user-c")]: "invalid-token" });
    expect(readTutorialStatus("user-c", corrupt)).toBe("unseen");

    // Throwing storage never throws
    const broken: StorageLike = {
      getItem: () => { throw new Error("SecurityError"); },
      setItem: () => { throw new Error("QuotaExceededError"); },
    };
    expect(readTutorialStatus("user-a", broken)).toBe("unseen");
    expect(() => writeTutorialStatus("user-a", "completed", broken)).not.toThrow();
  });

  it("tracks interactive tutorial keys case-insensitively and ignores unrelated keys", () => {
    const allowed = ["W", "A", "S", "D", "E"] as const;
    let tested = new Set<string>();
    tested = recordKeyTested(tested, "w", allowed);
    tested = recordKeyTested(tested, "e", allowed);
    tested = recordKeyTested(tested, "x", allowed);
    expect([...tested]).toEqual(["W", "E"]);
  });
});
