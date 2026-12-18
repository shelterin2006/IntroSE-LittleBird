import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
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
    expect(screen.getByRole("link", { name: "Open Hero Sheet" }).getAttribute("href")).toBe("/learn/profile");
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

it("opens grounded Birdie for an owned submitted lesson item", async () => {
  let sourceRequest: unknown;
  vi.stubGlobal("fetch", vi.fn(async (url: string, options?: RequestInit) => {
    if (url === "/api/birdie/chat") {
      sourceRequest = JSON.parse(String(options?.body));
      return Response.json({data: {answer: "Use a time marker.", examples: [], evidenceRefs: [], sources: []}});
    }
    return Response.json({ data: { available: true, knowledgeAvailable: true } });
  }));
  try {
    vi.mocked(readAttemptReward).mockResolvedValue({ data: { attemptId: "attempt-1", expAwarded: 0 } });
    render(<MemoryRouter><AttemptFeedback attempt={{ ...submittedAttempt(), kind: "lesson" }} /></MemoryRouter>);
    fireEvent.click(screen.getByText("Q1.").closest("summary")!);
    const opener = screen.getByRole("button", { name: "Ask Birdie about question 1" });
    fireEvent.click(opener);
    const panel = screen.getByRole("region", {name:"Birdie"});
    await waitFor(() => expect((within(panel).getByRole("textbox") as HTMLTextAreaElement).disabled).toBe(false));
    expect(within(panel).getByRole("button", {name:"Ask Birdie"})).toBeTruthy();
    expect(within(panel).queryByRole("button", {name:"Ask with sources"})).toBeNull();
    fireEvent.change(within(panel).getByRole("textbox"), {target: {value: "When do I use since and for?"}});
    fireEvent.click(within(panel).getByRole("button", {name:"Ask Birdie"}));
    expect(sourceRequest).toMatchObject({action:"EXPLAIN_WITH_SOURCES", context:{type:"QUESTION_REVIEW", attemptId:"attempt-1"}});
    await within(panel).findByText("Use a time marker.");
    expect(screen.getByText("A singular subject uses is.")).toBeTruthy();
    fireEvent.click(within(panel).getByRole("button",{name:"Close"}));
    expect(screen.queryByRole("region",{name:"Birdie"})).toBeNull();
    expect(document.activeElement).toBe(opener);
  } finally {
    vi.unstubAllGlobals();
  }
});

it("offers Birdie on submitted Placement and Mock reviews", () => {
  const { rerender } = render(<MemoryRouter><AttemptFeedback attempt={{ ...submittedAttempt(), kind: "diagnostic" }} /></MemoryRouter>);
  fireEvent.click(screen.getByText("Q1.").closest("summary")!);
  expect(screen.getByRole("button", { name: "Ask Birdie about question 1" })).toBeTruthy();

  rerender(<MemoryRouter><AttemptFeedback attempt={{ ...submittedAttempt(), kind: "test" }} /></MemoryRouter>);
  expect(screen.getByRole("button", { name: "Ask Birdie about question 1" })).toBeTruthy();
});

it("returns keyboard focus to the exact review question that opened Birdie", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({ data: { available: true, knowledgeAvailable: true } })));
  try {
    const attempt = { ...submittedAttempt(), kind: "lesson" as const };
    const group = attempt.groups[0]!;
    const result = attempt.result!;
    group.questions.push({ ...group.questions[0]!, id: "question-2", position: 2 });
    result.feedback.push({ ...result.feedback[0]!, questionId: "question-2" });
    render(<MemoryRouter><AttemptFeedback attempt={attempt} /></MemoryRouter>);
    fireEvent.click(screen.getByText("Q1.").closest("summary")!);
    const secondSummary = screen.getByText("Q2.").closest("summary")!;
    fireEvent.click(secondSummary);
    const first = screen.getByRole("button", { name: "Ask Birdie about question 1" });
    const second = screen.getByRole("button", { name: "Ask Birdie about question 2" });
    fireEvent.click(second);
    const textbox = screen.getByRole("textbox") as HTMLTextAreaElement;
    await waitFor(() => expect(textbox.disabled).toBe(false));
    fireEvent.click(secondSummary);
    textbox.focus();
    fireEvent.keyDown(textbox, { key: "Escape" });
    expect(screen.queryByRole("region", { name: "Birdie" })).toBeNull();
    expect(document.activeElement).toBe(second);
    expect(document.activeElement).not.toBe(first);
  } finally {
    vi.unstubAllGlobals();
  }
});

it("does not offer Birdie before submission", () => {
  render(<AttemptFeedback attempt={{...submittedAttempt(), status:"in_progress"}} />);
  expect(screen.queryByRole("button",{name:/Ask Birdie/})).toBeNull();
});


it("keeps ordinary review visible when Birdie is unavailable and clears a previous review context", async () => {
  const fetchMock = vi.fn().mockResolvedValueOnce(Response.json({ data: { available: true, knowledgeAvailable: true } }))
    .mockResolvedValueOnce(Response.json({ error: { code: "AI_UNAVAILABLE" } }, { status: 503 }));
  vi.stubGlobal("fetch", fetchMock);
  try {
    const attempt = { ...submittedAttempt(), kind: "lesson" as const };
    const { rerender } = render(<MemoryRouter><AttemptFeedback attempt={attempt} /></MemoryRouter>);
    fireEvent.click(screen.getByText("Q1.").closest("summary")!);
    fireEvent.click(screen.getByRole("button", { name: "Ask Birdie about question 1" }));
    const textbox = screen.getByRole("textbox") as HTMLTextAreaElement;
    await waitFor(() => expect(textbox.disabled).toBe(false));
    fireEvent.change(textbox, { target: { value: "Old review draft" } });
    rerender(<MemoryRouter><AttemptFeedback attempt={{ ...attempt, id: "attempt-2" }} /></MemoryRouter>);
    expect(screen.queryByRole("region", { name: "Birdie" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Ask Birdie about question 1" }));
    expect(await screen.findByText(/Birdie is unavailable right now/)).toBeTruthy();
    expect((screen.getByRole("textbox") as HTMLTextAreaElement).value).toBe("");
    expect(screen.getByText("A singular subject uses is.")).toBeTruthy();
  } finally {
    vi.unstubAllGlobals();
  }
});

it("does not expose Birdie for a Quest-bound review or a missing result", () => {
  const attempt = submittedAttempt();
  const { rerender } = render(<AttemptFeedback attempt={{ ...attempt, questContext: {} }} />);
  expect(screen.queryByRole("button", { name: /Ask Birdie/ })).toBeNull();
  rerender(<AttemptFeedback attempt={{ ...attempt, result: undefined }} />);
  expect(screen.getByText(/stored result is unavailable/)).toBeTruthy();
  expect(screen.queryByRole("button", { name: /Ask Birdie/ })).toBeNull();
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

  const review = screen.getByRole("heading", { name: "Debrief · Answer Review" });
  const summary = screen.getByText("Score breakdown");
  expect(review.compareDocumentPosition(summary) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  const breakdown = summary.closest("details");
  expect(breakdown?.open).toBe(false);
  expect(screen.getAllByText("Unavailable: estimation is not configured")).toHaveLength(1);
  expect(screen.getByText("By TOEIC part")).toBeTruthy();
});

it("supports both RAG lesson-grounded review and Direct LLM mode on the submitted results page", async () => {
  const requests: unknown[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, options?: RequestInit) => {
    if (url === "/api/birdie/chat") {
      const payload = JSON.parse(String(options?.body)) as { message: string };
      requests.push(payload);
      if (payload.message.includes("Why is this answer correct")) {
        return Response.json({
          data: {
            answer: "Chủ ngữ 'The report' là số ít nên dùng động từ 'is'.",
            examples: [{ english: "The report is ready.", vietnamese: "Báo cáo đã sẵn sàng." }],
            keyTakeaway: "Chủ ngữ số ít đi với is.",
            relatedConcepts: ["Subject-verb agreement"],
            evidenceRefs: ["question:question-1@1:explanation:1"],
            sources: [{ id: "question:question-1@1:explanation:1", title: "Question explanation" }],
            mode: "rag",
            followUpQuestions: [],
          },
        });
      }
      return Response.json({
        data: {
          answer: "\"Horse\" nghĩa là con ngựa.",
          examples: [{ english: "The horse ran fast.", vietnamese: "Con ngựa chạy nhanh." }],
          keyTakeaway: "Từ vựng tiếng Anh cơ bản.",
          relatedConcepts: [],
          evidenceRefs: [],
          sources: [],
          mode: "llm",
          followUpQuestions: [],
        },
      });
    }
    return Response.json({ data: { available: true, knowledgeAvailable: true } });
  }));
  try {
    vi.mocked(readAttemptReward).mockResolvedValue({ data: { attemptId: "attempt-1", expAwarded: 15 } });
    render(<MemoryRouter><AttemptFeedback attempt={{ ...submittedAttempt(), kind: "lesson" }} /></MemoryRouter>);
    fireEvent.click(screen.getByText("Q1.").closest("summary")!);
    fireEvent.click(screen.getByRole("button", { name: "Ask Birdie about question 1" }));
    const panel = screen.getByRole("region", { name: "Birdie" });
    const textbox = within(panel).getByRole("textbox") as HTMLTextAreaElement;
    await waitFor(() => expect(textbox.disabled).toBe(false));

    // 1. Ask about the submitted question -> RAG mode with source citations.
    fireEvent.change(textbox, { target: { value: "Why is this answer correct?" } });
    fireEvent.click(within(panel).getByRole("button", { name: "Ask Birdie" }));
    expect(await within(panel).findByText("RAG · Từ nguồn bài học")).toBeTruthy();
    expect(within(panel).getByText("Chủ ngữ 'The report' là số ít nên dùng động từ 'is'.")).toBeTruthy();
    expect(within(panel).getByRole("list", { name: "Sources" }).textContent).toContain("Question explanation");

    // 2. Ask an out-of-source vocabulary question in the same results-page review -> Direct LLM mode.
    await waitFor(() => expect(textbox.disabled).toBe(false));
    fireEvent.change(textbox, { target: { value: "Horse là gì?" } });
    fireEvent.click(within(panel).getByRole("button", { name: "Ask Birdie" }));
    expect(await within(panel).findByText("LLM mode · Ngoài nguồn bài học")).toBeTruthy();
    expect(within(panel).getByText("\"Horse\" nghĩa là con ngựa.")).toBeTruthy();

    expect(requests).toHaveLength(2);
    expect(requests[0]).toMatchObject({ action: "EXPLAIN_WITH_SOURCES", context: { type: "QUESTION_REVIEW", attemptId: "attempt-1", id: "question-1" } });
    expect(requests[1]).toMatchObject({ action: "EXPLAIN_WITH_SOURCES", context: { type: "QUESTION_REVIEW", attemptId: "attempt-1", id: "question-1" } });
  } finally {
    vi.unstubAllGlobals();
  }
});
