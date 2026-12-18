import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { Link, MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import * as lessonApi from "./lesson-api";
import { AttemptStudy } from "./AttemptStudy";
import { handOffMedia, mediaKey, releaseAttemptMedia } from "./prepared-attempt-media";
import type { AttemptPublic, QuestionPublic, SavedAnswer } from "./types";
import { useAttempt } from "./useAttempt";

vi.mock("./lesson-api", async () => {
  const actual = await vi.importActual<typeof import("./lesson-api")>("./lesson-api");
  return { ...actual, saveAnswer: vi.fn(), getAttempt: vi.fn(), getLesson: vi.fn(), readAttemptReward: vi.fn().mockResolvedValue({ data: { expAwarded: 0 } }), submitAttempt: vi.fn() };
});

const attempt: AttemptPublic = {
  id: "attempt-1", kind: "lesson", targetId: "lesson-1", contentVersion: 1, playbackPolicy: "unlimited", status: "in_progress",
  groups: [], answers: [], startedAt: "2026-11-19T00:00:00Z", submittedAt: null,
};

afterEach(() => {
  vi.unstubAllGlobals();
  sessionStorage.clear();
});

it("keeps shared media across questions and switches to prepared media on attempt navigation", async () => {
  const media = { audio: "/media/fixtures/full-conversation-v1.mp3", graphic: "/media/fixtures/conversation-map-v1.png" };
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    const content = url.includes("/audio?") ? media.audio : media.graphic;
    return { ok: true, json: async () => ({ data: { content } }) };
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
  await act(async () => {
    render(<MemoryRouter initialEntries={["/learn/attempts/attempt-1"]}>
      <Link to="/learn/attempts/attempt-2">Open another attempt</Link>
      <Routes><Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} /></Routes>
    </MemoryRouter>);
  });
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

  const preparedURL = "blob:second-attempt-audio";
  handOffMedia("attempt-2", new Map([[mediaKey("audio", 1), {
    objectURL: preparedURL, bytes: 4,
    descriptor: { id: "audio", version: 1, kind: "audio", role: "Full recording", url: media.audio, mimeType: "audio/mpeg" },
  }]]));
  try {
    vi.mocked(lessonApi.getAttempt).mockResolvedValueOnce({ data: { ...practice, id: "attempt-2" } });
    fireEvent.click(screen.getByRole("link", { name: "Open another attempt" }));
    const nextRecording = await screen.findByRole("group", { name: "Full recording" });
    expect(nextRecording.querySelector("audio")?.getAttribute("src")).toBe(preparedURL);
    expect(nextRecording.querySelector("audio")).not.toBe(audio);
  } finally {
    releaseAttemptMedia("attempt-2");
  }
});

it("returns a generated practice replay to its original placement briefing", async () => {
  const placement = { locationId: "annex-zone", placementId: "practice-placement", title: "Annex practice" };
  vi.mocked(lessonApi.getAttempt).mockResolvedValueOnce({ data: {
    ...attempt,
    status: "submitted",
    submittedAt: "2026-11-19T00:10:00Z",
    practicePlacement: placement,
    result: { schemaVersion: 1, attemptId: attempt.id, correctCount: 0, totalCount: 0, incorrectAnsweredCount: 0,
      unansweredCount: 0, accuracy: 0, skillResults: [], partResults: [], feedback: [] },
  } });
  render(<MemoryRouter initialEntries={["/learn/attempts/attempt-1"]}>
    <Routes>
      <Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} />
      <Route path="/learn/practice-sets/:locationId/:practicePlacementId" element={<p>Practice briefing</p>} />
    </Routes>
  </MemoryRouter>);

  const replay = await screen.findByRole("link", { name: "Replay gig" });
  expect(replay.getAttribute("href")).toBe("/learn/practice-sets/annex-zone/practice-placement");
  fireEvent.click(replay);
  await screen.findByText("Practice briefing");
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

  it("serializes saves for the same question so reload retains the latest choice", async () => {
    const first = deferred<{ data: SavedAnswer }>();
    const second = deferred<{ data: SavedAnswer }>();
    vi.mocked(lessonApi.saveAnswer).mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    render(<Harness />);
    fireEvent.click(screen.getByText("Choose A"));
    fireEvent.click(screen.getByText("Choose B"));
    expect(lessonApi.saveAnswer).toHaveBeenCalledTimes(1);
    await act(async () => first.resolve({ data: { questionId: "q1", selectedOptionId: "a" } }));
    expect(lessonApi.saveAnswer).toHaveBeenCalledTimes(2);
    await act(async () => second.resolve({ data: { questionId: "q1", selectedOptionId: "b" } }));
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

  it("sends replay through lesson preparation instead of the legacy start endpoint", async () => {
    vi.mocked(lessonApi.getAttempt).mockResolvedValue({ data: { ...attempt, status: "submitted", submittedAt: "2026-11-19T01:00:00Z", result: {
      schemaVersion: 1, attemptId: "attempt-1", totalCount: 0, correctCount: 0, incorrectAnsweredCount: 0,
      unansweredCount: 0, accuracy: 0, skillResults: [], partResults: [], feedback: [],
    } } });
    vi.mocked(lessonApi.getLesson).mockRejectedValue(new ApiError(404, "NOT_FOUND", "archived"));
    render(<MemoryRouter initialEntries={["/learn/attempts/attempt-1"]}><Routes><Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} /></Routes></MemoryRouter>);
    expect((await screen.findByRole("link", { name: "Replay gig" })).getAttribute("href")).toBe("/learn/lessons/lesson-1");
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
    expect(lock.disabled).toBe(false);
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

  it("renders a listening group together and saves the selected member by original ID", async () => {
    const questions = ["original-1", "original-2", "original-3"].map((id, index) => ({
      id, version: 1, groupId: "g1", position: index + 1, skill: "listening" as const, toeicPart: 3,
      format: "CONVERSATION" as const, answerType: "SINGLE_CHOICE" as const, level: 1, levelName: "Street Kid",
      topic: "conversation", skillTags: [], resourceRefs: [], prompt: `Prompt ${index + 1}`,
      options: [{ id: `${id}-a`, label: "A" as const, text: `Choice for ${index + 1}` }],
    }));
    vi.mocked(lessonApi.getAttempt).mockResolvedValue({ data: {
      ...attempt, kind: "diagnostic", groups: [{ id: "g1", version: 1, toeicPart: 3, format: "CONVERSATION",
        convention: "standard", position: 1, resources: [], questions: questions.reverse() }],
    } });
    vi.mocked(lessonApi.saveAnswer).mockImplementation(async (_, questionId, selectedOptionId) => ({ data: { questionId, selectedOptionId } }));
    vi.mocked(lessonApi.submitAttempt)
      .mockRejectedValueOnce(new ApiError(0, "NETWORK_ERROR", "offline"))
      .mockResolvedValueOnce({ data: {
        schemaVersion: 1, attemptId: "attempt-1", totalCount: 3, correctCount: 1, incorrectAnsweredCount: 0,
        unansweredCount: 1, accuracy: 33, skillResults: [], partResults: [], feedback: [],
      } });
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(false);
    try {
      render(<MemoryRouter initialEntries={["/learn/attempts/attempt-1"]}><Routes><Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} /></Routes></MemoryRouter>);
      expect(await screen.findByText("Prompt 1")).toBeTruthy();
      expect(screen.getByText("Prompt 3")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "Leave" }));
      expect(confirm).toHaveBeenCalledOnce();
      fireEvent.click(screen.getByRole("radio", { name: /Choice for 1/ }));
      fireEvent.click(screen.getByRole("radio", { name: /Choice for 2/ }));
      fireEvent.click(screen.getByRole("button", { name: "Lock answer" }));
      expect(lessonApi.saveAnswer).toHaveBeenCalledWith("attempt-1", "original-1", "original-1-a");
      expect(lessonApi.saveAnswer).toHaveBeenCalledWith("attempt-1", "original-2", "original-2-a");
      expect((await screen.findAllByText("Saved")).length).toBe(2);
      expect(lessonApi.saveAnswer).toHaveBeenCalledTimes(2);
      confirm.mockReturnValue(true);
      const finish = screen.getByRole("button", { name: /Submit gig \(1 unanswered\)/ }) as HTMLButtonElement;
      fireEvent.click(finish);
      fireEvent.click(await screen.findByRole("button", { name: "Check server status" }));
      expect(await screen.findByText(/The attempt is still open/)).toBeTruthy();
      expect(screen.getAllByText("Saved").length).toBe(2);
      fireEvent.click(finish);
      expect(await screen.findByRole("heading", { name: "Scan complete!" })).toBeTruthy();
      expect(screen.getByText(/1 unanswered/)).toBeTruthy();
    } finally {
      confirm.mockRestore();
    }
  });

  it("persists question index across reload (Q2 and deeper), clamps invalid values, and clears on submit", async () => {
    const questions = [1, 2, 3, 4].map((position) => ({
      id: `nq-${position}`, version: 1, groupId: "ng1", position, skill: "reading" as const, toeicPart: 5,
      format: "SENTENCE_COMPLETION" as const, answerType: "SINGLE_CHOICE" as const, level: 1, levelName: "Street Kid",
      topic: "grammar", skillTags: [], resourceRefs: [], prompt: `NEXUS Prompt ${position}`,
      options: [{ id: `nq-${position}-a`, label: "A" as const, text: `Option ${position}` }],
    }));
    const nexusAttempt: AttemptPublic = {
      ...attempt, id: "nexus-reload-1", kind: "diagnostic", playbackPolicy: "restricted",
      groups: [{ id: "ng1", version: 1, toeicPart: 5, format: "SENTENCE_COMPLETION", convention: "standard", position: 1, resources: [], questions }],
    };
    vi.mocked(lessonApi.getAttempt).mockResolvedValue({ data: nexusAttempt });
    vi.mocked(lessonApi.saveAnswer).mockImplementation(async (_, questionId, selectedOptionId) => ({ data: { questionId, selectedOptionId } }));
    vi.mocked(lessonApi.submitAttempt).mockResolvedValue({ data: {
      schemaVersion: 1, attemptId: nexusAttempt.id, totalCount: 4, correctCount: 1, incorrectAnsweredCount: 0, unansweredCount: 3, accuracy: 25,
      skillResults: [], partResults: [], feedback: [],
    } });

    const renderAttempt = () => render(
      <MemoryRouter initialEntries={[`/learn/attempts/${nexusAttempt.id}`]}>
        <Routes><Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} /></Routes>
      </MemoryRouter>,
    );

    const firstMount = renderAttempt();
    expect(await screen.findByText("NEXUS Prompt 1")).toBeTruthy();
    // Advance to Q2 (index 1) and simulate reload.
    fireEvent.click(screen.getByRole("button", { name: "Question 2" }));
    expect(screen.getByText("NEXUS Prompt 2")).toBeTruthy();
    expect(sessionStorage.getItem(`littlebird:attempt-index:${nexusAttempt.id}`)).toBe("1");
    firstMount.unmount();

    const secondMount = renderAttempt();
    expect(await screen.findByText("NEXUS Prompt 2")).toBeTruthy();
    expect(screen.getByText("Q 2 / 4")).toBeTruthy();
    // Advance deeper to Q3 (index 2) and simulate reload again.
    fireEvent.click(screen.getByRole("button", { name: "Question 3" }));
    expect(screen.getByText("NEXUS Prompt 3")).toBeTruthy();
    expect(sessionStorage.getItem(`littlebird:attempt-index:${nexusAttempt.id}`)).toBe("2");
    secondMount.unmount();

    const thirdMount = renderAttempt();
    expect(await screen.findByText("NEXUS Prompt 3")).toBeTruthy();
    expect(screen.getByText("Q 3 / 4")).toBeTruthy();
    thirdMount.unmount();

    // Out-of-range stored index clamps safely to the last question (Q4).
    sessionStorage.setItem(`littlebird:attempt-index:${nexusAttempt.id}`, "99");
    const clampedMount = renderAttempt();
    expect(await screen.findByText("NEXUS Prompt 4")).toBeTruthy();
    expect(screen.getByText("Q 4 / 4")).toBeTruthy();
    // Lock Q4 and submit — stored index key must be cleared.
    fireEvent.click(screen.getByRole("radio", { name: /Option 4/ }));
    fireEvent.click(screen.getByRole("button", { name: "Lock answer" }));
    fireEvent.click(await screen.findByRole("button", { name: /Submit gig/ }));
    expect(await screen.findByRole("heading", { name: "Scan complete!" })).toBeTruthy();
    expect(sessionStorage.getItem(`littlebird:attempt-index:${nexusAttempt.id}`)).toBeNull();
    clampedMount.unmount();

    // Corrupt stored index falls back safely to Q1.
    sessionStorage.setItem(`littlebird:attempt-index:${nexusAttempt.id}`, "not-a-number");
    const fallbackMount = renderAttempt();
    expect(await screen.findByText("NEXUS Prompt 1")).toBeTruthy();
    expect(screen.getByText("Q 1 / 4")).toBeTruthy();
    fallbackMount.unmount();
  });
});
