import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import type { AttemptResult, ItemFeedback, QuestionGroup } from "../lessons/types";
import * as api from "./api";
import { MockExam, MockLobby, MockResultPage } from "./pages";

vi.mock("./api", async (importOriginal) => ({ ...await importOriginal<typeof api>(), lobby: vi.fn(), start: vi.fn(), read: vi.fn(), save: vi.fn(), submit: vi.fn(), result: vi.fn(), birdie: vi.fn() }));
afterEach(() => { vi.clearAllMocks(); vi.useRealTimers(); });
const form: api.MockForm = { id: "p", title: "Training set", scope: "mock_partial", parts: [5], questionCount: 2, limitSeconds: 180 };
const groups: QuestionGroup[] = [{
  id: "group", version: 1, toeicPart: 5, format: "SENTENCE_COMPLETION", convention: "standard", position: 1, resources: [],
  questions: [1, 2].map((n) => ({ id: `q${n}`, version: 1, groupId: "group", position: n, skill: "reading", toeicPart: 5, format: "SENTENCE_COMPLETION", answerType: "SINGLE_CHOICE", level: 1, levelName: "Fixture", topic: "Grammar", skillTags: [], options: [{ id: "a", label: "A", text: "One" }, { id: "b", label: "B", text: "Two" }], resourceRefs: [], prompt: `Prompt ${n}` })),
}];
const session: api.ActiveSession = { id: "a", form, groups, status: "in_progress", deadlineAt: "2026-01-01T00:00:03Z", serverNow: "2026-01-01T00:00:00Z", answers: [{ questionId: "q1", selectedOptionId: "b" }], position: 1, playbackPolicy: "unlimited" };
const feedback = (n: number, outcome: ItemFeedback["outcome"], selectedOptionId: string | null): ItemFeedback => ({
  questionId: `q${n}`, questionVersion: 1, groupId: "group", groupVersion: 1, skill: "reading", toeicPart: 5, selectedOptionId, correctOptionId: "a", isCorrect: false, outcome, explanation: `Stored explanation ${n}`, reviewResourceRefs: [],
});
const grade: AttemptResult = { schemaVersion: 1, attemptId: "a", totalCount: 2, correctCount: 0, incorrectAnsweredCount: 1, unansweredCount: 1, accuracy: 0, skillResults: [], partResults: [{ toeicPart: 5, assessmentStatus: "assessed", totalCount: 2, correctCount: 0, incorrectAnsweredCount: 1, unansweredCount: 1, accuracy: 0 }], feedback: [feedback(1, "incorrect_answered", "b"), feedback(2, "unanswered", null)] };

function renderRoute(path: string) {
  return render(<MemoryRouter initialEntries={[path]}><Routes>
    <Route path="/learn/mock-exams" element={<MockLobby />} />
    <Route path="/learn/mock-exams/attempts/:attemptId" element={<MockExam />} />
    <Route path="/learn/mock-exams/attempts/:attemptId/result" element={<MockResultPage />} />
  </Routes></MemoryRouter>);
}

describe("FG10 screens", () => {
  it("shows scope, section coverage, count and limit in the lobby", async () => {
    vi.mocked(api.lobby).mockResolvedValue({ data: { forms: [form], active: null } });
    renderRoute(api.mockPath);
    expect(await screen.findByText("Partial Mock Test")).toBeTruthy();
    expect(screen.getByText(/Reading · Parts 5/)).toBeTruthy();
    expect(screen.getByText("2 questions · Time limit 03:00")).toBeTruthy();
  });
  it("explains the lobby lock and offers resume in the banner and on the active card", async () => {
    const other: api.MockForm = { ...form, id: "full", scope: "mock_full", title: "Full training set" };
    vi.mocked(api.lobby).mockResolvedValue({ data: { forms: [form, other], active: { id: "a", formId: form.id } } });
    renderRoute(api.mockPath);
    const notice = await screen.findByRole("region", { name: "A Mock Test is in progress" });
    expect(within(notice).getByText(/resume and submit your active test/i)).toBeTruthy();
    expect(within(notice).getByRole("link", { name: "Resume Active Test" }).getAttribute("href")).toBe(api.attemptPath("a"));
    expect(screen.getByRole("link", { name: "Resume Test" }).getAttribute("href")).toBe(api.attemptPath("a"));
    const locked = screen.getByRole<HTMLButtonElement>("button", { name: "Start Mock Test", description: "Submit your active test to unlock Start." });
    expect(locked.disabled).toBe(true);
    fireEvent.click(locked);
    expect(api.start).not.toHaveBeenCalled();
  });

  it("groups by Part, counts saved answers, and keeps original question numbers when jumping", async () => {
    const originalGroup = groups[0];
    const originalQuestion = originalGroup?.questions[0];
    if (!originalGroup || !originalQuestion) throw new Error("Missing navigator test fixture");
    const listening: QuestionGroup = { ...originalGroup, id: "listening", toeicPart: 2, questions: [
      { ...originalQuestion, id: "q3", groupId: "listening", toeicPart: 2, skill: "listening" },
    ] };
    const mixed = { ...session, form: { ...form, parts: [2, 5], questionCount: 3 }, groups: [...groups, listening] };
    vi.mocked(api.read).mockResolvedValue({ data: mixed });
    vi.mocked(api.save).mockResolvedValue({ data: { ...mixed, position: 2 } });
    renderRoute(api.attemptPath("a"));
    const nav = await screen.findByRole("navigation", { name: "Questions" });
    const legend = within(nav).getByRole("list", { name: "Question status legend" });
    expect(within(legend).getAllByRole("listitem").map((item) => item.textContent)).toEqual(["Current", "Answered", "Unanswered"]);
    expect(within(nav).getAllByRole("heading").map((heading) => heading.textContent)).toEqual(["Part 2 • 0/1", "Part 5 • 1/2"]);
    const part2 = within(nav).getByRole("region", { name: "Part 2 • 0/1" });
    const part5 = within(nav).getByRole("region", { name: "Part 5 • 1/2" });
    const unanswered = within(part2).getByRole("button", { name: "Question 3, unanswered" });
    expect(unanswered.getAttribute("data-state")).toBe("unanswered");
    expect(within(part5).getByRole("button", { name: "Question 1, answered" }).getAttribute("data-state")).toBe("answered");
    const current = within(part5).getByRole("button", { name: "Question 2, unanswered", current: "step" });
    expect(current.getAttribute("data-state")).toBe("current");
    fireEvent.click(unanswered);
    await waitFor(() => expect(api.save).toHaveBeenCalledWith("a", { position: 2 }));
    expect(unanswered.getAttribute("aria-current")).toBe("step");
  });

  it("restores saved answers, warns about unanswered numbers, and submits at expiry", async () => {
    vi.useFakeTimers({ toFake: ["setInterval", "clearInterval", "performance"] });
    const show = function(this: HTMLDialogElement) { this.open = true; };
    const close = function(this: HTMLDialogElement) { this.open = false; };
    const prototype = HTMLDialogElement.prototype;
    const originalShow = prototype.showModal;
    const originalClose = prototype.close;
    prototype.showModal = show;
    prototype.close = close;
    try {
      vi.mocked(api.read).mockResolvedValue({ data: session });
      vi.mocked(api.submit).mockResolvedValue({ data: { ...session, status: "submitted" } });
      vi.mocked(api.result).mockResolvedValue({ data: { form, groups, grade, scores: { status: "unavailable" } } });
      await act(async () => { renderRoute(api.attemptPath("a")); });
      expect(screen.getByRole("timer").textContent).toBe("00:03");
      expect(screen.getByText("1 / 2 answers saved")).toBeTruthy();
      expect(screen.getByRole("button", { name: "Question 2, unanswered" }).getAttribute("aria-current")).toBe("step");
      expect(screen.queryByText(/Birdie|Save Word/)).toBeNull();
      fireEvent.click(screen.getByRole("button", { name: "Submit Mock Test" }));
      expect(within(screen.getByRole("dialog")).getByText("Unanswered questions (1): 2")).toBeTruthy();
      await act(async () => { await vi.advanceTimersByTimeAsync(3000); });
      expect(api.submit).toHaveBeenCalledExactlyOnceWith("a", { expiry: true });
      expect(screen.getByText("Estimate unavailable for this form.")).toBeTruthy();
    } finally { prototype.showModal = originalShow; prototype.close = originalClose; }
  });
  it("shows static review without AI and requests Birdie only after a click", async () => {
    vi.mocked(api.result).mockResolvedValue({ data: { form, groups, grade, scores: { status: "available", listening: 200, reading: 300, total: 500 } } });
    vi.mocked(api.birdie).mockRejectedValue(new ApiError(503, "BIRDIE_UNAVAILABLE", "Birdie is unavailable."));
    renderRoute(`${api.attemptPath("a")}/result`);
    expect(await screen.findByText("Internal Practice Estimate")).toBeTruthy();
    expect(screen.getByText("Listening: 200 · Reading: 300 · Total: 500")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Mistakes" }));
    expect(screen.getByText("Stored explanation 1")).toBeTruthy();
    expect(screen.queryByText("Stored explanation 2")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Unanswered" }));
    expect(screen.getByText("Stored explanation 2")).toBeTruthy();
    expect(api.birdie).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Ask Birdie AI to Explain" }));
    await waitFor(() => expect(api.birdie).toHaveBeenCalledExactlyOnceWith("a", "q2"));
    expect(await screen.findByText("Birdie is unavailable.")).toBeTruthy();
    expect(screen.getByText("Stored explanation 2")).toBeTruthy();
  });
});
