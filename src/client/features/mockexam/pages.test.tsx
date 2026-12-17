import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import type { AttemptResult, ItemFeedback, QuestionGroup } from "../lessons/types";
import * as api from "./api";
import { MockExam, MockLobby, MockResultPage } from "./pages";

vi.mock("./api", async (importOriginal) => ({ ...await importOriginal<typeof api>(), lobby: vi.fn(), start: vi.fn(), read: vi.fn(), save: vi.fn(), submit: vi.fn(), result: vi.fn(), birdie: vi.fn() }));
afterEach(() => { vi.clearAllMocks(); vi.unstubAllGlobals(); vi.useRealTimers(); sessionStorage.clear(); });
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

  it("locks Start Mock Test and explains the Level 10 requirement when below Level 10", async () => {
    vi.mocked(api.lobby).mockResolvedValue({
      data: { forms: [form], active: null, level: 9, requiredLevel: 10, exp: 7499, requiredExp: 7500, unlocked: false },
    });
    renderRoute(api.mockPath);
    const notice = await screen.findByRole("region", { name: "Timed Mock Tests unlock at Level 10" });
    expect(within(notice).getByText(/Lv 9 \(7499 \/ 7500 EXP\)/)).toBeTruthy();
    expect(within(notice).getByRole("link", { name: "Train in District Map" }).getAttribute("href")).toBe("/learn/map");
    const locked = screen.getByRole<HTMLButtonElement>("button", { name: "Start Mock Test", description: "Reach Level 10 to unlock Start." });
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

  it("keeps one single-play stream mounted while answering and navigating within a listening group", async () => {
    const base = groups[0];
    const source = base?.questions[0];
    if (!base || !source) throw new Error("Missing listening test fixture");
    const listening: QuestionGroup = { ...base, id: "listening", toeicPart: 3, format: "CONVERSATION",
      resources: [{ id: "track", version: 1, kind: "audio", role: "conversation", order: 1, accessRef: "/track", description: "Shared recording" }],
      questions: [1, 2, 3].map((n) => ({ ...source, id: `listen-${n}`, groupId: "listening", toeicPart: 3, skill: "listening", position: n, prompt: `Listening prompt ${n}` })),
    };
    let attempt: api.ActiveSession = { ...session, groups: [listening, base], position: 0, answers: [],
      deadlineAt: "2026-01-01T00:03:00Z", form: { ...form, parts: [3, 5], questionCount: 5 } };
    vi.mocked(api.read).mockImplementation(async () => ({ data: structuredClone(attempt) }));
    vi.mocked(api.save).mockImplementation(async (_, { answer, position }) => {
      attempt = { ...attempt, position: position ?? attempt.position,
        answers: answer ? [...attempt.answers.filter((old) => old.questionId !== answer.questionId), answer] : attempt.answers };
      return { data: structuredClone(attempt) };
    });
    const fetchTrack = vi.fn(async () => ({ ok: true, json: async () => ({ data: { content: "/conversation.mp3" } }) }));
    vi.stubGlobal("fetch", fetchTrack);
    const play = vi.spyOn(HTMLMediaElement.prototype, "play").mockResolvedValue(undefined);
    const pause = vi.spyOn(HTMLMediaElement.prototype, "pause").mockImplementation(() => undefined);
    const { container, unmount } = renderRoute(api.attemptPath("a"));
    const playButton = await screen.findByRole("button", { name: "Play audio" });
    const audio = container.querySelector("audio");
    if (!audio) throw new Error("Missing shared audio element");
    expect(container.querySelectorAll("audio")).toHaveLength(1);
    expect(screen.getByRole("heading", { name: "Part 3 · Questions 1–3" })).toBeTruthy();
    expect(screen.getByRole("group", { name: "Shared stimulus: questions 1, 2, 3" })).toBeTruthy();
    expect(audio.controls).toBe(false);
    fireEvent.click(playButton);
    await screen.findByText("Playback used");
    audio.currentTime = 12;
    fireEvent.timeUpdate(audio);
    audio.currentTime = 2;
    fireEvent.seeking(audio);
    expect(audio.currentTime).toBe(12);
    const assertPlayingUninterrupted = () => {
      expect(container.querySelector("audio")).toBe(audio);
      expect(audio.currentTime).toBe(12);
      expect(pause).not.toHaveBeenCalled();
      expect(fetchTrack).toHaveBeenCalledTimes(1);
    };
    for (const n of [1, 2, 3]) {
      const question = screen.getByRole("radiogroup", { name: new RegExp(`Listening prompt ${n}`) });
      fireEvent.click(within(question).getByRole("radio", { name: /As*One/ }));
      await screen.findByText(`${n} / 5 answers saved`);
      assertPlayingUninterrupted();
    }
    const second = screen.getByRole("radiogroup", { name: /Listening prompt 2/ });
    const changedChoice = within(second).getByRole<HTMLInputElement>("radio", { name: /Bs*Two/ });
    fireEvent.click(changedChoice);
    await waitFor(() => expect(changedChoice.checked && !changedChoice.disabled && !changedChoice.closest("fieldset")?.disabled).toBe(true));
    fireEvent.click(screen.getByRole("heading", { name: "Part 3 · Questions 1–3" }));
    fireEvent.click(screen.getByRole("button", { name: "Question 2, answered" }));
    await waitFor(() => expect(second.closest(".mock-exam-question")).toBe(document.activeElement));
    assertPlayingUninterrupted();
    fireEvent.ended(audio);
    expect(screen.getByText("Playback finished. Replay is unavailable.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Play audio|Replay/ })).toBeNull();
    await waitFor(() => expect(screen.getByRole<HTMLButtonElement>("button", { name: "Next" }).disabled).toBe(false));
    fireEvent.click(screen.getByRole("button", { name: "Next" }));
    await screen.findByRole("heading", { name: "Part 5 · Questions 4–5" });
    await waitFor(() => expect(screen.getByRole<HTMLButtonElement>("button", { name: "Previous" }).disabled).toBe(false));
    expect(container.querySelector("audio")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Previous" }));
    await screen.findByText("Playback used");
    expect(screen.queryByRole("button", { name: "Play audio" })).toBeNull();
    expect(play).toHaveBeenCalledTimes(1);
    unmount();
    renderRoute(api.attemptPath("a"));
    await screen.findByText("Playback used");
    expect(screen.queryByRole("button", { name: "Play audio" })).toBeNull();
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
      fireEvent.click(screen.getByRole("dialog"));
      expect(screen.queryByRole("dialog")).toBeNull();
      fireEvent.click(screen.getByRole("button", { name: "Submit Mock Test" }));
      await act(async () => { await vi.advanceTimersByTimeAsync(3000); });
      expect(api.submit).toHaveBeenCalledExactlyOnceWith("a", { expiry: true });
      expect(screen.getByText("Estimate unavailable for this form.")).toBeTruthy();
    } finally { prototype.showModal = originalShow; prototype.close = originalClose; }
  });
  it("keeps the submit dialog open on Escape while submission is in flight", async () => {
    const prototype = HTMLDialogElement.prototype;
    const originalShow = prototype.showModal;
    const originalClose = prototype.close;
    prototype.showModal = function(this: HTMLDialogElement) { this.open = true; };
    prototype.close = function(this: HTMLDialogElement) { this.open = false; };
    try {
      let finishSubmit!: (value: Awaited<ReturnType<typeof api.submit>>) => void;
      vi.mocked(api.read).mockResolvedValue({ data: session });
      vi.mocked(api.submit).mockImplementation(() => new Promise((resolve) => { finishSubmit = resolve; }));
      vi.mocked(api.result).mockResolvedValue({ data: { form, groups, grade, scores: { status: "unavailable" } } });
      await act(async () => { renderRoute(api.attemptPath("a")); });
      fireEvent.click(screen.getByRole("button", { name: "Submit Mock Test" }));
      const dialog = screen.getByRole("dialog");
      fireEvent.click(within(dialog).getByRole("button", { name: "Confirm submission" }));
      const cancel = new Event("cancel", { cancelable: true });
      fireEvent(dialog, cancel);
      expect(cancel.defaultPrevented).toBe(true);
      expect(screen.getByRole("dialog")).toBe(dialog);
      await act(async () => { finishSubmit({ data: { ...session, status: "submitted" } }); });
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
