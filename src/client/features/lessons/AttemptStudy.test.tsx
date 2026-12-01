import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import * as lessonApi from "./lesson-api";
import { AttemptStudy } from "./AttemptStudy";
import type { AttemptPublic, QuestionPublic, SavedAnswer } from "./types";
import { useAttempt } from "./useAttempt";

vi.mock("./lesson-api", async () => {
  const actual = await vi.importActual<typeof import("./lesson-api")>("./lesson-api");
  return { ...actual, saveAnswer: vi.fn(), getAttempt: vi.fn(), getLesson: vi.fn(), submitAttempt: vi.fn() };
});

const attempt: AttemptPublic = {
  id: "attempt-1", kind: "lesson", targetId: "lesson-1", contentVersion: 1, playbackPolicy: "unlimited", status: "in_progress",
  groups: [], answers: [], startedAt: "2026-11-19T00:00:00Z", submittedAt: null,
};

afterEach(() => vi.unstubAllGlobals());

it("keeps the same full audio player and required visual across all three questions", async () => {
  const media = { audio: "/media/fixtures/full-conversation-v1.mp3", graphic: "/media/fixtures/conversation-map-v1.png" };
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    const content = url.includes("/audio?") ? media.audio : media.graphic;
    return Response.json({ data: { content } });
  }));
  const questions: QuestionPublic[] = [1, 2, 3].map((position) => ({
    id: `q-${position}`, version: 1, groupId: "g", position, skill: "listening", toeicPart: 3,
    format: "CONVERSATION", answerType: "SINGLE_CHOICE", level: 2, levelName: "Street Kid", topic: "directions",
    skillTags: ["main-idea"], resourceRefs: [{ id: "audio", version: 1 }, { id: "graphic", version: 1 }],
    prompt: `Conversation question ${position}`, options: [{ id: `a-${position}`, label: "A", text: "Platform three" }],
  }));
  const practice: AttemptPublic = {
    ...attempt,
    practicePlacement: { locationId: "conversation-zone", placementId: "placement", title: "Full conversation" },
    groups: [{
      id: "g", version: 1, position: 1, toeicPart: 3, format: "CONVERSATION", convention: "standard", questions,
      resources: [
        { id: "audio", version: 1, kind: "audio", role: "Full recording", order: 1, accessRef: "/api/v1/attempts/{attemptId}/resources/audio" },
        { id: "graphic", version: 1, kind: "graphic", role: "Station map", order: 2, accessRef: "/api/v1/attempts/{attemptId}/resources/graphic" },
      ],
    }],
  };
  vi.mocked(lessonApi.getAttempt).mockResolvedValueOnce({ data: practice });
  render(<MemoryRouter initialEntries={["/learn/attempts/attempt-1"]}>
    <Routes><Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} /></Routes>
  </MemoryRouter>);
  const recording = await screen.findByRole("group", { name: "Full recording" });
  const audio = recording.querySelector("audio");
  expect(audio?.getAttribute("src")).toBe(media.audio);
  expect((await screen.findByRole("img", { name: "Station map" })).getAttribute("src")).toBe(media.graphic);
  for (const position of [2, 3]) {
    fireEvent.click(screen.getByRole("button", { name: `Question ${position}` }));
    expect(screen.getByText(`Conversation question ${position}`)).toBeTruthy();
    expect(recording.querySelector("audio")).toBe(audio);
    expect(screen.getByRole("img", { name: "Station map" })).toBeTruthy();
  }
});

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((yes, no) => { resolve = yes; reject = no; });
  return { promise, resolve, reject };
}

function Harness({ value = attempt }: { value?: AttemptPublic }) {
  const { answers, pendingCount, save, retry } = useAttempt(value);
  const state = answers.q1;
  return <div>
    <button onClick={() => save("q1", "a")}>Choose A</button>
    <button onClick={() => save("q1", "b")}>Choose B</button>
    <button onClick={() => retry("q1")}>Retry</button>
    <output>{state?.selectedOptionId ?? "none"}|{state?.confirmedOptionId ?? "none"}|{state?.status ?? "idle"}|{pendingCount}</output>
  </div>;
}

describe("attempt save state", () => {
  beforeEach(() => vi.mocked(lessonApi.saveAnswer).mockReset());

  it("restores the confirmed server answer on reload", () => {
    render(<Harness value={{ ...attempt, answers: [{ questionId: "q1", selectedOptionId: "b" }] }} />);
    expect(screen.getByText("b|b|confirmed|0")).toBeTruthy();
  });

  it("ignores an older response that arrives after the newer choice", async () => {
    const first = deferred<{ data: SavedAnswer }>();
    const second = deferred<{ data: SavedAnswer }>();
    vi.mocked(lessonApi.saveAnswer).mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    render(<Harness />);
    fireEvent.click(screen.getByText("Choose A"));
    fireEvent.click(screen.getByText("Choose B"));
    await act(async () => second.resolve({ data: { questionId: "q1", selectedOptionId: "b" } }));
    await act(async () => first.resolve({ data: { questionId: "q1", selectedOptionId: "a" } }));
    await waitFor(() => expect(screen.getByText("b|b|confirmed|0")).toBeTruthy());
  });

  it("keeps a failed selection and confirms it only after retry", async () => {
    vi.mocked(lessonApi.saveAnswer)
      .mockRejectedValueOnce(new ApiError(0, "NETWORK_ERROR", "offline"))
      .mockResolvedValueOnce({ data: { questionId: "q1", selectedOptionId: "a" } });
    render(<Harness />);
    fireEvent.click(screen.getByText("Choose A"));
    await waitFor(() => expect(screen.getByText("a|none|failed|0")).toBeTruthy());
    fireEvent.click(screen.getByText("Retry"));
    await waitFor(() => expect(screen.getByText("a|a|confirmed|0")).toBeTruthy());
  });

  it("does not send post-submit edits", () => {
    render(<Harness value={{ ...attempt, status: "submitted", submittedAt: "2026-11-19T01:00:00Z" }} />);
    fireEvent.click(screen.getByText("Choose A"));
    expect(lessonApi.saveAnswer).not.toHaveBeenCalled();
  });

  it("renders a private not-found state for a foreign attempt", async () => {
    vi.spyOn(lessonApi, "getAttempt").mockRejectedValueOnce(new ApiError(404, "NOT_FOUND", "not found"));
    render(<MemoryRouter initialEntries={["/learn/attempts/foreign"]}><Routes><Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} /></Routes></MemoryRouter>);
    expect(await screen.findByText("This attempt does not exist or belongs to another learner.", { exact: false })).toBeTruthy();
  });

  it("locks one question at a time and submits after the last answer", async () => {
    const question = (id: string, position: number) => ({
      id, version: 1, groupId: "g1", position, skill: "reading" as const, toeicPart: 5, format: "SENTENCE_COMPLETION" as const,
      answerType: "SINGLE_CHOICE" as const, level: 1, levelName: "Street Kid", topic: "grammar", skillTags: [], resourceRefs: [],
      prompt: `Prompt ${position} ___.`, options: [{ id: `${id}-a`, label: "A" as const, text: "is" }, { id: `${id}-b`, label: "B" as const, text: "are" }],
    });
    const gig: AttemptPublic = { ...attempt, groups: [{ id: "g1", version: 1, toeicPart: 5, format: "SENTENCE_COMPLETION", convention: "standard", position: 1, resources: [], questions: [question("q2", 2), question("q1", 1)] }] };
    vi.mocked(lessonApi.getAttempt).mockResolvedValue({ data: gig });
    vi.mocked(lessonApi.getLesson).mockRejectedValue(new ApiError(404, "NOT_FOUND", "archived"));
    vi.mocked(lessonApi.saveAnswer).mockImplementation(async (_, questionId, selectedOptionId) => ({ data: { questionId, selectedOptionId } }));
    vi.mocked(lessonApi.submitAttempt).mockResolvedValue({ data: {
      schemaVersion: 1, attemptId: "attempt-1", totalCount: 2, correctCount: 1, incorrectAnsweredCount: 1, unansweredCount: 0, accuracy: 50,
      skillResults: [], partResults: [], feedback: [],
    } });
    render(<MemoryRouter initialEntries={["/learn/attempts/attempt-1"]}><Routes><Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} /></Routes></MemoryRouter>);

    expect(await screen.findByText("Prompt 1 ___.")).toBeTruthy();
    const lock = screen.getByRole("button", { name: "Lock answer" }) as HTMLButtonElement;
    expect(lock.disabled).toBe(true);
    fireEvent.click(screen.getByRole("radio", { name: /are/ }));
    expect(lessonApi.saveAnswer).not.toHaveBeenCalled();
    fireEvent.click(lock);
    expect(lessonApi.saveAnswer).toHaveBeenCalledWith("attempt-1", "q1", "q1-b");
    expect(await screen.findByText("Prompt 2 ___.")).toBeTruthy();
    await waitFor(() => expect(screen.getByRole("progressbar", { name: "Answers saved" }).getAttribute("aria-valuenow")).toBe("1"));
    expect(screen.queryByRole("button", { name: /Submit gig/ })).toBeNull();
    const secondSave = deferred<{ data: SavedAnswer }>();
    vi.mocked(lessonApi.saveAnswer).mockReturnValueOnce(secondSave.promise);
    fireEvent.click(screen.getByRole("radio", { name: /is/ }));
    fireEvent.click(screen.getByRole("button", { name: "Lock answer" }));
    expect(screen.getByRole("progressbar", { name: "Answers saved" }).getAttribute("aria-valuenow")).toBe("1");
    await act(async () => secondSave.reject(new ApiError(0, "NETWORK_ERROR", "offline")));
    expect(screen.getByRole("progressbar", { name: "Answers saved" }).getAttribute("aria-valuenow")).toBe("1");
    expect(screen.queryByText(/EXP/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Retry save" }));
    await waitFor(() => expect(screen.getByRole("progressbar", { name: "Answers saved" }).getAttribute("aria-valuenow")).toBe("2"));
    fireEvent.click(await screen.findByRole("button", { name: "Submit gig" }));
    expect(await screen.findByRole("heading", { name: "Gig complete!" })).toBeTruthy();
    expect(lessonApi.saveAnswer).toHaveBeenLastCalledWith("attempt-1", "q2", "q2-a");
  });
});
