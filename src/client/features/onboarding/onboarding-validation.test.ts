import { describe, expect, it } from "vitest";
import { validateOnboarding } from "./onboarding-validation";

describe("onboarding pact validation", () => {
  it("matches backend score, time and motivation boundaries", () => {
    expect(validateOnboarding({ targetScore: 651, dailyStudyMinutes: 4, learningMotivation: "unknown", assessmentSkipped: false })).toEqual({
      targetScore: "Choose a TOEIC target from 10 to 990 in steps of 5.",
      dailyStudyMinutes: "Choose 5 to 180 minutes per day.",
      learningMotivation: "Choose one mission motivation.",
    });
    expect(validateOnboarding({ targetScore: 650, dailyStudyMinutes: 30, learningMotivation: "job_application", assessmentSkipped: false })).toEqual({});
  });
});
