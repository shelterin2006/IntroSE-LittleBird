import { fireEvent, render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { readAttemptReward } from "./lesson-api";
import { AttemptFeedback } from "./AttemptFeedback";
import type { AttemptPublic } from "./types";

vi.mock("./lesson-api", async (importOriginal) => ({
  ...await importOriginal<typeof import("./lesson-api")>(),
  readAttemptReward: vi.fn(),
}));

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
  it("retries an unavailable receipt without hiding the result or inventing an award", async () => {
    vi.mocked(readAttemptReward).mockRejectedValueOnce(new Error("offline"))
      .mockResolvedValueOnce({ data: { attemptId: "attempt-1", expAwarded: 0 } });
    render(<MemoryRouter><AttemptFeedback attempt={{ ...submittedAttempt(), kind: "lesson" }} /></MemoryRouter>);
    const retry = await screen.findByRole("button", { name: "Retry reward" });
    expect(screen.getByText("A singular subject uses is.")).toBeTruthy();
    expect(screen.queryByText("+0 EXP")).toBeNull();
    fireEvent.click(retry);
    expect(await screen.findByText("+0 EXP")).toBeTruthy();
    expect(screen.getByRole("link", { name: "View profile" }).getAttribute("href")).toBe("/learn/profile");
  });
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

it("puts explanations first and keeps a lesson's score breakdown available on demand", () => {
  const attempt = submittedAttempt();
  attempt.kind = "lesson";
  const estimate = attempt.result!.practiceScoreEstimate!;
  estimate.status = "not_available";
  estimate.unavailableReason = "estimation is not configured";
  for (const skill of estimate.skills) {
    skill.status = "not_available";
    skill.estimatedScore = undefined;
    skill.unavailableReason = estimate.unavailableReason;
  }
  vi.mocked(readAttemptReward).mockResolvedValueOnce({ data: { attemptId: attempt.id, expAwarded: 10 } });
  render(<MemoryRouter><AttemptFeedback attempt={attempt} /></MemoryRouter>);

  const review = screen.getByRole("heading", { name: "Answer review" });
  const summary = screen.getByText("Score breakdown");
  expect(review.compareDocumentPosition(summary) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  const breakdown = summary.closest("details");
  expect(breakdown?.open).toBe(false);
  expect(screen.getAllByText("Unavailable: estimation is not configured")).toHaveLength(1);
  expect(screen.getByText("By TOEIC part")).toBeTruthy();
});
