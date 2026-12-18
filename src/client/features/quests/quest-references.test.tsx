import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useCallback } from "react";
import { Link, MemoryRouter, Route, Routes, useParams } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { request } from "../../shared/api";
import { RequireRole } from "../../shared/route-guards";
import { AuthProvider } from "../auth/auth-context";
import { AttemptStudy } from "../lessons/AttemptStudy";
import { QuestPage } from "./quest-page";
import type { QuestSnapshot } from "./quest-state";
import { activeSubmission, firstLearner, mixedQuestSnapshot } from "./test/fixtures";
import { deferredResponse, fixturePath, mockTransport, readQuest, snapshot } from "./test/quest-harness";
import type { ReadQuest } from "./use-quest";

// The saved-link format and its scoped read here belong to the test harness.
const savedCheckpointPath = `${fixturePath}/checkpoints`;

function SavedCheckpointFixture() {
  const { checkpointId = "" } = useParams();
  const readSavedCheckpoint = useCallback<ReadQuest>(async (scope) => (
    await request<QuestSnapshot>("GET", `${savedCheckpointPath}/${encodeURIComponent(checkpointId)}`, undefined, scope)
  ).data, [checkpointId]);
  return <>
    {checkpointId === "reference-a" && <Link to={`${savedCheckpointPath}/reference-b`}>Open reference B</Link>}
    <QuestPage readQuest={readSavedCheckpoint} />
  </>;
}

function renderReferenceFixture(initialEntry: string) {
  return render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <AuthProvider>
        <Routes>
          <Route element={<RequireRole role="learner" />}>
            <Route path={fixturePath} element={<QuestPage readQuest={readQuest} />} />
            <Route path={`${savedCheckpointPath}/:checkpointId`} element={<SavedCheckpointFixture />} />
            <Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} />
            <Route path="/learn/map" element={<Link to={fixturePath}>Open Quest fixture</Link>} />
          </Route>
        </Routes>
      </AuthProvider>
    </MemoryRouter>,
  );
}

function requestDetails(requests: readonly Parameters<typeof fetch>[]) {
  return requests.map(([path, init]) => [path, init?.method, init?.body]);
}

afterEach(() => vi.unstubAllGlobals());

describe("Quest reference recovery with authenticated fixture reads", () => {
  it("clears the previous reference in place, then accepts and retries the new reference at a lower revision", async () => {
    const profile = (title: string, revision: number): QuestSnapshot => ({
      revision,
      quests: [{ id: "dispatch", title, status: "available", checkpoints: [{
        id: "signal", title: `Signal ${title}`, status: "available",
        actions: [{ kind: "start", target: { kind: "lesson", id: "signal-lesson" } }],
      }] }],
      grants: [], zones: [],
    });
    const aPath = `/api/v1${savedCheckpointPath}/reference-a`;
    const bPath = `/api/v1${savedCheckpointPath}/reference-b`;
    const firstB = deferredResponse();
    const secondB = deferredResponse();
    const loadB = vi.fn().mockReturnValueOnce(firstB.promise).mockReturnValueOnce(secondB.promise);
    const { requests } = mockTransport([], firstLearner, async (path) => {
      if (path === aPath) return snapshot(profile("Dispatch A", 99));
      if (path === bPath) return loadB();
      throw new Error(`Unexpected reference request: ${String(path)}`);
    });
    const user = userEvent.setup();
    renderReferenceFixture(`${savedCheckpointPath}/reference-a`);

    expect(await screen.findByRole("link", { name: "Start Signal Dispatch A" })).toBeTruthy();
    const pageHeading = screen.getByRole("heading", { name: "Quests" });
    await user.click(screen.getByRole("link", { name: "Open reference B" }));
    expect(screen.getByRole("heading", { name: "Quests" })).toBe(pageHeading);
    expect(screen.queryByText("Dispatch A")).toBeNull();
    expect(screen.queryByRole("link", { name: "Start Signal Dispatch A" })).toBeNull();

    await act(async () => firstB.resolve(Response.json({}, { status: 503 })));
    expect(await screen.findByText("Could not verify quest status.")).toBeTruthy();
    expect(screen.queryByText("Dispatch A")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Retry" }));
    await act(async () => secondB.resolve(snapshot(profile("Dispatch B", 1))));
    expect(await screen.findByRole("link", { name: "Start Signal Dispatch B" })).toBeTruthy();
    expect(requestDetails(requests())).toEqual([
      ["/api/v1/auth/me", "GET", undefined], [aPath, "GET", undefined],
      [bPath, "GET", undefined], [bPath, "GET", undefined],
    ]);
  });

  it("does not sign out the active learner when the obsolete reference returns 401", async () => {
    const old = deferredResponse();
    const { requests } = mockTransport([], firstLearner, async (path) => {
      if (path === `/api/v1${savedCheckpointPath}/reference-a`) return old.promise;
      if (path === `/api/v1${savedCheckpointPath}/reference-b`) return snapshot(mixedQuestSnapshot);
      throw new Error(`Unexpected reference request: ${String(path)}`);
    });
    const user = userEvent.setup();
    renderReferenceFixture(`${savedCheckpointPath}/reference-a`);
    await waitFor(() => expect(requests()).toHaveLength(2));
    await user.click(screen.getByRole("link", { name: "Open reference B" }));
    const quest = await screen.findByRole("heading", { name: "Evening dispatch" });
    await act(async () => old.resolve(Response.json({ error: { code: "UNAUTHENTICATED" } }, { status: 401 })));
    expect(screen.getByRole("heading", { name: "Evening dispatch" })).toBe(quest);
    expect(requests()).toHaveLength(3);
  });

  it("rereads a saved checkpoint link and withholds its previous launch when the checkpoint is locked", async () => {
    const checkpoint = {
      id: "saved-relay",
      title: "Open the relay",
      actions: [{ kind: "start", target: { kind: "lesson", id: "relay-lesson" } }],
    } as const;
    const quest = { id: "evening-dispatch", title: "Evening dispatch", status: "in_progress" } as const;
    const availableSnapshot: QuestSnapshot = {
      ...mixedQuestSnapshot,
      quests: [{ ...quest, checkpoints: [{ ...checkpoint, status: "available" }] }],
    };
    const lockedSnapshot: QuestSnapshot = {
      ...availableSnapshot,
      revision: 2,
      quests: [{
        ...quest,
        checkpoints: [{ ...checkpoint, status: "locked", lockReason: "Complete the signal checkpoint first." }],
      }],
    };
    const savedLink = `${savedCheckpointPath}/${checkpoint.id}`;
    const read = deferredResponse();
    const { requests } = mockTransport([snapshot(availableSnapshot)], firstLearner, async (path) => {
      if (path === `/api/v1${savedLink}`) return read.promise;
      throw new Error(`Unexpected saved-checkpoint request: ${String(path)}`);
    });

    const previousView = renderReferenceFixture(fixturePath);
    expect(await screen.findByRole("link", { name: "Start Open the relay" })).toBeTruthy();
    previousView.unmount();
    renderReferenceFixture(savedLink);

    await screen.findByText("Loading quests…");
    await waitFor(() => expect(requests()).toHaveLength(4));
    expect(screen.queryByRole("link", { name: "Start Open the relay" })).toBeNull();
    await act(async () => read.resolve(snapshot(lockedSnapshot)));

    const list = await screen.findByRole("list", { name: "Checkpoints for Evening dispatch" });
    expect(within(list).getByRole("heading", { name: checkpoint.title })).toBeTruthy();
    expect(within(list).getByText("Locked")).toBeTruthy();
    expect(within(list).getByText("Complete the signal checkpoint first.")).toBeTruthy();
    expect(within(list).queryByRole("link")).toBeNull();
    expect(requestDetails(requests())).toEqual([
      ["/api/v1/auth/me", "GET", undefined],
      [`/api/v1${fixturePath}`, "GET", undefined],
      ["/api/v1/auth/me", "GET", undefined],
      [`/api/v1${savedLink}`, "GET", undefined],
    ]);
  });

  it.each([
    { reference: "invalid reference", status: 400 },
    { reference: "invalid-checkpoint", status: 422 },
    { reference: "foreign-checkpoint", status: 403 },
    { reference: "absent-checkpoint", status: 404 },
  ])("shows the same safe unavailable state for a saved private reference returning $status", async ({ reference, status }) => {
    const savedLink = `${savedCheckpointPath}/${encodeURIComponent(reference)}`;
    const privateDetail = `Private record details for ${reference}`;
    const { requests } = mockTransport([], firstLearner, async (path) => {
      if (path === `/api/v1${savedLink}`) {
        return Response.json({ error: { code: `PRIVATE_${status}`, message: privateDetail, requestId: "private-request" } }, { status });
      }
      throw new Error(`Unexpected private-reference request: ${String(path)}`);
    });
    const user = userEvent.setup();
    renderReferenceFixture(savedLink);

    expect((await screen.findByRole("alert")).textContent).toBe("Quest information is unavailable.");
    expect(screen.queryByText(privateDetail)).toBeNull();
    expect(screen.queryByText(/private-request|PRIVATE_/)).toBeNull();
    expect(screen.getAllByRole("link").map((link) => link.textContent)).toEqual(["Return to District Map"]);
    expect(screen.queryByRole("button")).toBeNull();
    await user.click(screen.getByRole("link", { name: "Return to District Map" }));
    expect(await screen.findByRole("link", { name: "Open Quest fixture" })).toBeTruthy();
    expect(requestDetails(requests())).toEqual([
      ["/api/v1/auth/me", "GET", undefined],
      [`/api/v1${savedLink}`, "GET", undefined],
    ]);
  });

  it("recovers to the map when an offered Continue target becomes unavailable before activation", async () => {
    const attemptPath = `/api/v1/attempts/${activeSubmission.attemptId}`;
    const { requests } = mockTransport([snapshot(mixedQuestSnapshot), snapshot(mixedQuestSnapshot)], firstLearner, async (path) => {
      if (path === attemptPath) return Response.json({ error: { code: "NOT_FOUND", message: "Private attempt details" } }, { status: 404 });
      throw new Error(`Unexpected activity request: ${String(path)}`);
    });
    const user = userEvent.setup();
    renderReferenceFixture(fixturePath);

    await user.click(await screen.findByRole("link", { name: "Continue Decode the signal" }));

    expect((await screen.findByRole("alert")).textContent).toContain("This attempt does not exist or belongs to another learner.");
    expect(screen.queryByText("Private attempt details")).toBeNull();
    expect(screen.queryByRole("button", { name: "Replay gig" })).toBeNull();
    expect(screen.queryByRole("status")).toBeNull();
    expect(screen.queryByRole("heading", { name: /Granted rewards|Unlocked areas/ })).toBeNull();
    await user.click(screen.getByRole("link", { name: "Return to the map" }));
    await user.click(await screen.findByRole("link", { name: "Open Quest fixture" }));

    const list = await screen.findByRole("list", { name: "Checkpoints for Evening dispatch" });
    expect(within(list).getByText("In progress")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: /Granted rewards|Unlocked areas/ })).toBeNull();
    expect(requestDetails(requests())).toEqual([
      ["/api/v1/auth/me", "GET", undefined],
      [`/api/v1${fixturePath}`, "GET", undefined],
      [attemptPath, "GET", undefined],
      [`/api/v1${fixturePath}`, "GET", undefined],
    ]);
  });
});
