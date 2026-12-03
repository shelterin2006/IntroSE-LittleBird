import { act, renderHook, waitFor } from "@testing-library/react";
import { type ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { AuthProvider } from "../auth/auth-context";
import { ApiError, type RequestScope } from "../../shared/api";
import { completeQuestSnapshot, firstLearner, mixedQuestSnapshot } from "./test/fixtures";
import { useQuest } from "./use-quest";
import type { QuestSnapshot } from "./quest-state";

vi.mock("../auth/auth-api", () => ({
  currentUser: async () => ({ id: "learner-a", email: "learner-a@example.test", role: "learner" }),
}));

function withAuth({ children }: { children: ReactNode }) {
  return <AuthProvider>{children}</AuthProvider>;
}

function deferredSnapshot() {
  let resolve!: (value: QuestSnapshot) => void;
  const promise = new Promise<QuestSnapshot>((fulfill) => { resolve = fulfill; });
  return { promise, resolve };
}

describe("Quest read lifecycle", () => {
  it("reads after auth restoration and remount, and rereads on a return context change", async () => {
    const read = vi.fn<(scope: RequestScope) => Promise<QuestSnapshot>>()
      .mockResolvedValueOnce(mixedQuestSnapshot)
      .mockResolvedValue(completeQuestSnapshot);
    const firstView = renderHook(({ returnKey }) => useQuest(read, { refreshKey: returnKey }), {
      initialProps: { returnKey: 0 },
      wrapper: withAuth,
    });
    await waitFor(() => expect(firstView.result.current.view.snapshot).toBe(mixedQuestSnapshot));
    firstView.rerender({ returnKey: 1 });
    await waitFor(() => expect(firstView.result.current.view.snapshot).toBe(completeQuestSnapshot));
    expect(read).toHaveBeenCalledTimes(2);
    firstView.unmount();

    const reloaded = renderHook(() => useQuest(read), { wrapper: withAuth });
    expect(reloaded.result.current.view.status).toBe("loading");
    await waitFor(() => expect(reloaded.result.current.view.snapshot).toBe(completeQuestSnapshot));
    expect(read).toHaveBeenCalledTimes(3);
  });

  it("aborts superseded reads and discards a late completion even when the reader ignores the signal", async () => {
    const early = deferredSnapshot();
    const read = vi.fn<(scope: RequestScope) => Promise<QuestSnapshot>>()
      .mockReturnValueOnce(early.promise)
      .mockResolvedValueOnce(completeQuestSnapshot);
    const mounted = renderHook(({ returnKey }) => useQuest(read, { refreshKey: returnKey }), {
      initialProps: { returnKey: 0 },
      wrapper: withAuth,
    });
    await waitFor(() => expect(read).toHaveBeenCalledTimes(1));
    const oldScope = read.mock.calls[0]?.[0];
    expect(oldScope?.isCurrent()).toBe(true);
    mounted.rerender({ returnKey: 1 });
    await waitFor(() => expect(mounted.result.current.view.snapshot).toBe(completeQuestSnapshot));
    expect(oldScope?.signal?.aborted).toBe(true);

    await act(async () => early.resolve({ ...mixedQuestSnapshot, revision: 100 }));
    expect(mounted.result.current.view.snapshot).toBe(completeQuestSnapshot);
    const activeScope = read.mock.calls[1]?.[0];
    mounted.unmount();
    expect(activeScope?.isCurrent()).toBe(false);
  });

  it("keeps only last confirmed data after a recoverable read error and retries the read", async () => {
    const read = vi.fn<(scope: RequestScope) => Promise<QuestSnapshot>>()
      .mockResolvedValueOnce(mixedQuestSnapshot)
      .mockRejectedValueOnce(new ApiError(503, "UNAVAILABLE", firstLearner.email))
      .mockResolvedValueOnce(completeQuestSnapshot);
    const mounted = renderHook(({ returnKey }) => useQuest(read, { refreshKey: returnKey }), {
      initialProps: { returnKey: 0 },
      wrapper: withAuth,
    });
    await waitFor(() => expect(mounted.result.current.view.status).toBe("ready"));
    mounted.rerender({ returnKey: 1 });
    await waitFor(() => expect(mounted.result.current.view.status).toBe("unverified"));
    expect(mounted.result.current.view.snapshot).toBe(mixedQuestSnapshot);
    act(() => mounted.result.current.retry());
    await waitFor(() => expect(mounted.result.current.view.snapshot).toBe(completeQuestSnapshot));
    expect(read).toHaveBeenCalledTimes(3);
  });

  it("discards retained outcomes on a denied current read", async () => {
    const read = vi.fn<(scope: RequestScope) => Promise<QuestSnapshot>>()
      .mockResolvedValueOnce(completeQuestSnapshot)
      .mockRejectedValueOnce(new ApiError(404, "NOT_FOUND", "Private details"));
    const mounted = renderHook(({ returnKey }) => useQuest(read, { refreshKey: returnKey }), {
      initialProps: { returnKey: 0 },
      wrapper: withAuth,
    });
    await waitFor(() => expect(mounted.result.current.view.snapshot).toBe(completeQuestSnapshot));
    mounted.rerender({ returnKey: 1 });
    await waitFor(() => expect(mounted.result.current.view.status).toBe("unavailable"));
    expect(mounted.result.current.view.snapshot).toBeUndefined();
    expect(mounted.result.current.view.submission).toBeUndefined();
  });

  it("clears the unverified status on an equal-revision read in the same scope", async () => {
    const read = vi.fn<() => Promise<QuestSnapshot>>()
      .mockResolvedValueOnce(mixedQuestSnapshot)
      .mockRejectedValueOnce(new ApiError(503, "UNAVAILABLE", "Read unavailable"))
      .mockResolvedValueOnce({ ...mixedQuestSnapshot });
    const mounted = renderHook(({ returnKey }) => useQuest(read, { scopeKey: "A", refreshKey: returnKey }), {
      initialProps: { returnKey: 0 }, wrapper: withAuth,
    });
    await waitFor(() => expect(mounted.result.current.view.status).toBe("ready"));
    mounted.rerender({ returnKey: 1 });
    await waitFor(() => expect(mounted.result.current.view.status).toBe("unverified"));
    act(() => mounted.result.current.retry());
    await waitFor(() => expect(mounted.result.current.view.status).toBe("ready"));
    expect(mounted.result.current.view.snapshot).toBe(mixedQuestSnapshot);
    expect(read).toHaveBeenCalledTimes(3);
  });

  it("fences an older reference read even when both scopes use the same reader", async () => {
    const early = deferredSnapshot();
    const read = vi.fn<(scope: RequestScope) => Promise<QuestSnapshot>>()
      .mockResolvedValueOnce(completeQuestSnapshot)
      .mockReturnValueOnce(early.promise)
      .mockResolvedValueOnce(mixedQuestSnapshot);
    const mounted = renderHook(({ scopeKey, refreshKey }) => useQuest(read, { scopeKey, refreshKey }), {
      initialProps: { scopeKey: "A", refreshKey: 0 }, wrapper: withAuth,
    });
    await waitFor(() => expect(mounted.result.current.view.snapshot).toBe(completeQuestSnapshot));
    mounted.rerender({ scopeKey: "A", refreshKey: 1 });
    await waitFor(() => expect(read).toHaveBeenCalledTimes(2));
    const stale = read.mock.calls[1]?.[0];
    mounted.rerender({ scopeKey: "B", refreshKey: 1 });
    expect(stale?.isCurrent()).toBe(false);
    await waitFor(() => expect(mounted.result.current.view.snapshot).toBe(mixedQuestSnapshot));
    await act(async () => early.resolve({ ...completeQuestSnapshot, revision: 999 }));
    expect(mounted.result.current.view.snapshot).toBe(mixedQuestSnapshot);
  });
});
