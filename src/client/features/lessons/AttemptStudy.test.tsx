import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import * as lessonApi from "./lesson-api";
import { AttemptStudy } from "./AttemptStudy";
import type { AttemptPublic, SavedAnswer } from "./types";
import { useAttempt } from "./useAttempt";

vi.mock("./lesson-api", async () => {
  const actual = await vi.importActual<typeof import("./lesson-api")>("./lesson-api");
  return { ...actual, saveAnswer: vi.fn() };
});

const attempt: AttemptPublic = {
  id: "attempt-1", kind: "lesson", targetId: "lesson-1", contentVersion: 1, playbackPolicy: "unlimited", status: "in_progress",
  groups: [], answers: [], startedAt: "2026-11-19T00:00:00Z", submittedAt: null,
};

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
});
