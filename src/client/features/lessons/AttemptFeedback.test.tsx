import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { AttemptFeedback } from "./AttemptFeedback";
import type { AttemptPublic } from "./types";

function submittedAttempt(): AttemptPublic {
  return {
    id: "attempt-1", kind: "diagnostic", targetId: "diagnostic-1", contentVersion: 1,
    playbackPolicy: "restricted", status: "submitted", answers: [],
    startedAt: "2026-11-19T00:00:00Z", submittedAt: "2026-11-19T00:05:00Z",
    groups: [{
      id: "group-1", version: 1, toeicPart: 5, format: "SENTENCE_COMPLETION", convention: "standard", position: 1,
      resources: [], questions: [{
        id: "question-1", version: 1, groupId: "group-1", position: 1, skill: "reading", toeicPart: 5,
        format: "SENTENCE_COMPLETION", answerType: "SINGLE_CHOICE", level: 4, levelName: "Afterlife Regular",
        topic: "grammar", skillTags: ["grammar"], prompt: "The report ___ ready.", blankRef: "blank-1", resourceRefs: [],
        options: [{ id: "option-a", label: "A", text: "is" }, { id: "option-b", label: "B", text: "are" }, { id: "option-c", label: "C", text: "be" }, { id: "option-d", label: "D", text: "been" }],
      }],
    }],
    result: {
      schemaVersion: 1, attemptId: "attempt-1", totalCount: 1, correctCount: 1,
      incorrectAnsweredCount: 0, unansweredCount: 0, accuracy: 100,
      skillResults: [
        { skill: "listening", assessmentStatus: "not_assessed", totalCount: 0, correctCount: 0, incorrectAnsweredCount: 0, unansweredCount: 0, accuracy: null },
        { skill: "reading", assessmentStatus: "assessed", totalCount: 1, correctCount: 1, incorrectAnsweredCount: 0, unansweredCount: 0, accuracy: 100 },
      ],
      partResults: [{ toeicPart: 5, assessmentStatus: "assessed", totalCount: 1, correctCount: 1, incorrectAnsweredCount: 0, unansweredCount: 0, accuracy: 100 }],
      feedback: [{
        questionId: "question-1", questionVersion: 1, groupId: "group-1", groupVersion: 1,
        skill: "reading", toeicPart: 5, selectedOptionId: "option-a", correctOptionId: "option-a", isCorrect: true,
        outcome: "correct", explanation: "A singular subject uses is.", reviewResourceRefs: [], evidence: "The report is singular.",
      }],
      startingStage: "practice_ready", weakSkills: [], scoringVersion: "foundation-v1",
      practiceScoreEstimate: {
        status: "partially_available", methodVersion: "form-lookup-v1", testFormId: "synthetic-test-form",
        conversionTableVersion: "synthetic-table-v1", policyVersion: "short-sample-v1", unavailableReason: "listening not assessed",
        skills: [
          { skill: "reading", status: "available", sampleCount: 10, correctCount: 8, raw100: 80, estimatedScore: 405, extrapolated: true },
          { skill: "listening", status: "not_available", sampleCount: 0, correctCount: 0, extrapolated: false, unavailableReason: "skill is not assessed" },
        ],
      },
    },
  };
}

describe("submitted attempt feedback", () => {
  it("renders immutable counts, not-assessed categories and diagnostic placement", () => {
    render(<AttemptFeedback attempt={submittedAttempt()} />);
    expect(screen.getByText("1", { selector: ".feedback-score strong" })).toBeTruthy();
    const listeningRow = screen.getByRole("row", { name: /listening not assessed/i });
    expect(within(listeningRow).getByText("Not assessed")).toBeTruthy();
    expect(screen.getByText("practice ready")).toBeTruthy();
    expect(screen.getByText("No weak skill was identified.")).toBeTruthy();
  });

  it("shows answer review evidence and prevents editing", () => {
    render(<AttemptFeedback attempt={submittedAttempt()} />);
    expect(screen.getByText("A singular subject uses is.")).toBeTruthy();
    expect(screen.getByText("The report is singular.")).toBeTruthy();
    expect(screen.queryAllByRole("radio")).toHaveLength(0);
    fireEvent.click(screen.getByRole("button", { name: "Show materials" }));
    expect((screen.getByRole("radio", { name: /AisCorrect/i }).closest("fieldset") as HTMLFieldSetElement).disabled).toBe(true);
  });

  it("labels estimates as reference-only and explains short or unavailable samples", () => {
    render(<AttemptFeedback attempt={submittedAttempt()} />);
    expect(screen.getByText(/Reference only · not an official TOEIC score/i)).toBeTruthy();
    expect(screen.getByText(/8\/10 correct · short-sample extrapolation/i)).toBeTruthy();
    expect(screen.getByText(/Unavailable: skill is not assessed/i)).toBeTruthy();
    expect(screen.queryByText(/points per question/i)).toBeNull();
  });
});

it.each(["lesson", "diagnostic"] as const)("opens Birdie for an owned submitted %s item", async (kind) => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({ data: { available: true } })));
  try {
    render(<AttemptFeedback attempt={{...submittedAttempt(), kind}} />);
    fireEvent.click(screen.getByRole("button", {name:"Ask Birdie about question 1"}));
    const panel = screen.getByRole("region", {name:"Birdie"});
    await waitFor(() => expect((within(panel).getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    expect(within(panel).getByRole("button", {name:"Explain answer"})).toBeTruthy();
    expect(within(panel).getByRole("button", {name:"Suggest practice"})).toBeTruthy();
    expect(screen.getByText("A singular subject uses is.")).toBeTruthy();
    fireEvent.click(within(panel).getByRole("button",{name:"Close"}));
    expect(screen.queryByRole("region",{name:"Birdie"})).toBeNull();
  } finally {
    vi.unstubAllGlobals();
  }
});

it("does not offer Birdie before submission", () => {
  render(<AttemptFeedback attempt={{...submittedAttempt(), status:"in_progress"}} />);
  expect(screen.queryByRole("button",{name:/Ask Birdie/})).toBeNull();
});
