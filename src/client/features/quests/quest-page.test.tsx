import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AUTH_UNAUTHORIZED_EVENT } from "../../shared/api";
import type { QuestSnapshot } from "./quest-state";
import {
  activeSubmission,
  completeQuestSnapshot,
  emptyQuestSnapshot,
  finishedQuestSnapshot,
  firstLearner,
  incompleteQuestSnapshot,
  mixedQuestSnapshot,
  pendingQuestSnapshot,
  secondLearnerQuestSnapshot,
} from "./test/fixtures";
import { deferredResponse, denied, fixturePath, mockTransport, renderQuest, snapshot } from "./test/quest-harness";

afterEach(() => vi.unstubAllGlobals());

describe("QuestPage with an authenticated test-only read", () => {
  it("lists available quests before quests completed earlier", async () => {
    const completed = finishedQuestSnapshot.quests[0]!;
    const available = secondLearnerQuestSnapshot.quests[0]!;
    mockTransport([snapshot({
      ...finishedQuestSnapshot,
      quests: [completed, available],
    })]);
    renderQuest();

    const completedSection = await screen.findByRole("region", { name: "Completed quests" });
    const availableCard = screen.getByRole("article", { name: available.title });
    expect(within(completedSection).getByRole("article", { name: completed.title })).toBeTruthy();
    expect(availableCard.compareDocumentPosition(completedSection) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("keeps the confirmed checkpoint order, explains locks, and follows an eligible keyboard action", async () => {
    const { reads } = mockTransport([snapshot(mixedQuestSnapshot)]);
    const user = userEvent.setup();
    renderQuest();

    const checkpoints = await screen.findByRole("list", { name: "Checkpoints for Evening dispatch" });
    expect(within(checkpoints).getAllByRole("heading").map((heading) => heading.textContent)).toEqual([
      "Dispatch briefing",
      "Decode the signal",
      "Open the relay",
      "Practice the call",
      "Read the handoff",
    ]);
    expect(within(checkpoints).getByText("Available")).toBeTruthy();
    expect(within(checkpoints).getByText("In progress")).toBeTruthy();
    expect(within(checkpoints).getByText("Locked")).toBeTruthy();
    expect(within(checkpoints).getAllByText("Completed")).toHaveLength(2);
    expect(within(checkpoints).getByText("Complete the signal checkpoint first.")).toBeTruthy();
    expect(screen.getByText("Finish Evening dispatch first.")).toBeTruthy();
    expect(screen.queryByRole("link", { name: /Open the relay|Next shift/ })).toBeNull();
    expect(within(checkpoints).getByRole("link", { name: "Continue Decode the signal" }).getAttribute("href"))
      .toBe("/learn/attempts/example-attempt");

    const start = within(checkpoints).getByRole("link", { name: "Start Dispatch briefing" });
    expect(start.getAttribute("href")).toBe("/learn/lessons/dispatch-briefing");
    for (let step = 0; step < 8 && document.activeElement !== start; step++) await user.tab();
    expect(document.activeElement).toBe(start);
    await user.keyboard("{Enter}");
    expect(await screen.findByRole("heading", { name: "Linked lesson" })).toBeTruthy();
    expect(reads()).toHaveLength(1);
  });

  it("only shows the empty list after a successful Retry and offers a return to the map", async () => {
    const { reads, requests } = mockTransport([new Error("network unavailable"), snapshot(emptyQuestSnapshot)]);
    const user = userEvent.setup();
    renderQuest();

    expect((await screen.findByRole("alert")).textContent).toContain("Could not verify quest status.");
    expect(screen.queryByText("No quests are currently available.")).toBeNull();
    const requestCount = requests().length;
    await user.click(screen.getByRole("button", { name: "Retry" }));

    expect(await screen.findByText("No quests are currently available.")).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
    expect(reads().map((read) => [read?.method, read?.body])).toEqual([
      ["GET", undefined],
      ["GET", undefined],
    ]);
    expect(requests().slice(requestCount).map(([path, init]) => [path, init?.method, init?.body]))
      .toEqual([[`/api/v1${fixturePath}`, "GET", undefined]]);
    await user.click(screen.getByRole("link", { name: "Return to District Map" }));
    expect(await screen.findByRole("heading", { name: "Learner map" })).toBeTruthy();
  });

  it("keeps a failed post-submit read pending until the current submission is confirmed incomplete", async () => {
    const unrelated: QuestSnapshot = {
      ...incompleteQuestSnapshot,
      revision: 3,
      submission: { ...activeSubmission, attemptId: "previous-attempt", status: "confirmed_incomplete" },
    };
    const { reads, requests } = mockTransport([
      snapshot(pendingQuestSnapshot),
      new Error("post-submit read unavailable"),
      snapshot(unrelated),
      snapshot(incompleteQuestSnapshot),
    ]);
    const user = userEvent.setup();
    renderQuest(activeSubmission);

    expect(await screen.findByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Continue Decode the signal" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Activity returned" }));
    expect(await screen.findByText("Could not verify quest status.")).toBeTruthy();
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Start Dispatch briefing" })).toBeNull();
    expect(screen.queryByText("Checkpoint confirmed incomplete.")).toBeNull();
    expect(screen.queryByRole("heading", { name: /Granted rewards|Unlocked areas/ })).toBeNull();

    await user.click(screen.getByRole("button", { name: "Retry" }));
    const checkStatus = await screen.findByRole("button", { name: "Check status" });
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.queryByText("Checkpoint confirmed incomplete.")).toBeNull();
    await user.click(checkStatus);

    expect(await screen.findByText("Checkpoint confirmed incomplete.")).toBeTruthy();
    expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();
    expect(screen.queryByRole("heading", { name: /Granted rewards|Unlocked areas/ })).toBeNull();
    expect(reads().map((read) => [read?.method, read?.body])).toEqual([
      ["GET", undefined],
      ["GET", undefined],
      ["GET", undefined],
      ["GET", undefined],
    ]);
    expect(requests().every(([, init]) => init?.method === "GET" && init.body === undefined)).toBe(true);
    const recovery = screen.getByRole("link", { name: "Continue Decode the signal" });
    expect(recovery.getAttribute("href")).toBe("/learn/attempts/example-attempt");
    await user.click(recovery);
    expect(await screen.findByRole("heading", { name: "Linked attempt" })).toBeTruthy();
  });

  it("recovers a saved completion after a failed post-submit read with one read-only Retry", async () => {
    const { requests } = mockTransport([
      snapshot(pendingQuestSnapshot),
      new Error("post-submit read unavailable"),
      snapshot(completeQuestSnapshot),
    ]);
    const user = userEvent.setup();
    renderQuest(activeSubmission);

    await screen.findByRole("button", { name: "Check status" });
    await user.click(screen.getByRole("button", { name: "Activity returned" }));
    await screen.findByText("Could not verify quest status.");
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.queryByText("Station badge")).toBeNull();
    expect(screen.queryByText("Side station")).toBeNull();

    const requestCount = requests().length;
    await user.click(screen.getByRole("button", { name: "Retry" }));
    await screen.findByText("Station badge");
    const checkpoint = screen.getByRole("heading", { name: "Decode the signal" }).closest("li");
    if (!checkpoint) throw new Error("Expected a checkpoint list item.");
    expect(within(checkpoint).getByText("Completed")).toBeTruthy();
    expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();
    expect(screen.getAllByText("Station badge")).toHaveLength(1);
    expect(screen.getAllByText("Side station")).toHaveLength(1);
    const next = screen.getByRole("link", { name: "Continue to Side station" });
    expect(next.getAttribute("href")).toBe("/learn/sectors/2");
    await user.click(next);
    expect(await screen.findByRole("heading", { name: "Next sector" })).toBeTruthy();
    expect(requests().slice(requestCount).map(([path, init]) => [path, init?.method, init?.body]))
      .toEqual([[`/api/v1${fixturePath}`, "GET", undefined]]);
  });

  it("shows the same confirmed quest, ordered checkpoints and outcomes on activity return and reload", async () => {
    const returned = deferredResponse();
    const reload = deferredResponse();
    const { reads } = mockTransport([returned.promise, reload.promise]);
    const user = userEvent.setup();
    const attemptView = renderQuest(activeSubmission, "/learn/attempts/example-attempt");
    const checkpointTitles = [
      "Dispatch briefing",
      "Decode the signal",
      "Open the relay",
      "Practice the call",
      "Read the handoff",
    ];

    async function expectCompletedQuest() {
      const quest = await screen.findByRole("article", { name: "Evening dispatch" });
      const checkpoints = within(quest).getByRole("list", { name: "Checkpoints for Evening dispatch" });
      expect(within(quest).getAllByText("Completed")).toHaveLength(checkpointTitles.length + 1);
      expect(within(checkpoints).getAllByRole("heading").map((heading) => heading.textContent)).toEqual(checkpointTitles);
      for (const checkpoint of within(checkpoints).getAllByRole("listitem")) {
        expect(within(checkpoint).getByText("Completed")).toBeTruthy();
      }
      expect(screen.getByText("Station badge")).toBeTruthy();
      expect(screen.getByText("Side station")).toBeTruthy();
      expect(screen.queryByText("Submission confirmation is pending.")).toBeNull();
    }

    await user.click(await screen.findByRole("link", { name: "Return to Quest" }));
    expect(await screen.findByText("Loading quests…")).toBeTruthy();
    expect(screen.queryByText("Station badge")).toBeNull();
    await act(async () => returned.resolve(snapshot(finishedQuestSnapshot)));
    await expectCompletedQuest();
    attemptView.unmount();

    renderQuest();
    expect(await screen.findByText("Loading quests…")).toBeTruthy();
    expect(screen.queryByText("Station badge")).toBeNull();
    await act(async () => reload.resolve(snapshot(finishedQuestSnapshot)));
    await expectCompletedQuest();
    expect(reads().map((read) => [read?.method, read?.body])).toEqual([
      ["GET", undefined], ["GET", undefined],
    ]);
  });

  it("keeps the unresolved attempt pending after reload and a read-only check of unrelated evidence", async () => {
    const priorResult: QuestSnapshot = {
      ...mixedQuestSnapshot,
      submission: { ...activeSubmission, attemptId: "prior-attempt", status: "confirmed_complete" },
    };
    const unrelatedResult: QuestSnapshot = {
      ...incompleteQuestSnapshot,
      submission: { ...activeSubmission, checkpointId: "another-checkpoint", status: "confirmed_incomplete" },
    };
    const refresh = deferredResponse();
    const { requests } = mockTransport([
      snapshot(pendingQuestSnapshot), snapshot(priorResult), refresh.promise,
    ]);
    const user = userEvent.setup();
    const firstView = renderQuest(activeSubmission);
    expect(await screen.findByRole("button", { name: "Check status" })).toBeTruthy();
    firstView.unmount();

    // The harness provides the attempt reference on remount. D1 must supply it in the live flow.
    renderQuest(activeSubmission);
    const checkStatus = await screen.findByRole("button", { name: "Check status" });
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    const requestCount = requests().length;
    await user.click(checkStatus);
    expect(await screen.findByText("Loading quests…")).toBeTruthy();
    await act(async () => refresh.resolve(snapshot(unrelatedResult)));

    expect(await screen.findByRole("button", { name: "Check status" })).toBeTruthy();
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.queryByText("Checkpoint confirmed incomplete.")).toBeNull();
    expect(screen.queryByRole("link", { name: "Continue Decode the signal" })).toBeNull();
    expect(screen.queryByRole("heading", { name: /Granted rewards|Unlocked areas/ })).toBeNull();
    expect(requests().slice(requestCount).map(([path, init]) => [path, init?.method, init?.body]))
      .toEqual([["/api/v1" + fixturePath, "GET", undefined]]);
  });

  it("offers Replay only when permitted and keeps it distinct from Review", async () => {
    const { reads } = mockTransport([snapshot(completeQuestSnapshot)]);
    const user = userEvent.setup();
    renderQuest();

    const replay = await screen.findByRole("link", { name: "Replay Practice the call" });
    expect(replay.getAttribute("href")).toBe("/learn/lessons/practice-call");
    expect(screen.getByRole("link", { name: "Review Practice the call" }).getAttribute("href"))
      .toBe("/learn/attempts/previous-call");
    expect(screen.getByRole("link", { name: "Review Read the handoff" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Replay Read the handoff" })).toBeNull();

    await user.click(screen.getByRole("link", { name: "Replay Practice the call" }));
    expect(await screen.findByRole("heading", { name: "Linked lesson" })).toBeTruthy();
    expect(reads().every((read) => read?.method === "GET" && read.body === undefined)).toBe(true);
  });

  it.each([
    { result: "reward only", grant: true, zone: false, action: "Continue to next activity", path: "/learn/lessons/bonus-exercise", destination: "Linked lesson" },
    { result: "unlock only", grant: false, zone: true, action: "Continue to Side station", path: "/learn/sectors/2", destination: "Next sector" },
    { result: "both outcomes", grant: true, zone: true, action: "Return to District Map", path: "/learn/map", destination: "Learner map" },
  ])("shows the confirmed $result and follows its allowed next step", async ({ grant, zone, action, path, destination }) => {
    const result: QuestSnapshot = {
      ...completeQuestSnapshot,
      grants: grant ? completeQuestSnapshot.grants : [],
      zones: zone ? completeQuestSnapshot.zones.map(({ id, title }) => ({
        id,
        title,
        status: "open",
        nextAction: grant ? undefined : { kind: "sector", part: 2 },
      })) : [],
      nextAction: grant && !zone ? { kind: "lesson", id: "bonus-exercise" } : undefined,
    };
    mockTransport([snapshot(result)]);
    const user = userEvent.setup();
    renderQuest();
    await screen.findByRole("article", { name: "Evening dispatch" });

    expect(screen.queryAllByText("Station badge")).toHaveLength(grant ? 1 : 0);
    expect(screen.queryAllByText("Side station")).toHaveLength(zone ? 1 : 0);
    if (action === "Return to District Map") {
      expect(screen.queryByRole("link", { name: /Continue to (Side station|next activity)/ })).toBeNull();
    }
    const next = screen.getByRole("link", { name: action });
    expect(next.getAttribute("href")).toBe(path);
    await user.click(next);
    expect(await screen.findByRole("heading", { name: destination })).toBeTruthy();
  });

  it("keeps settled repeated and older confirmations silent and visible only once", async () => {
    const duplicate = deferredResponse();
    const older = deferredResponse();
    mockTransport([snapshot(completeQuestSnapshot), duplicate.promise, older.promise]);
    const user = userEvent.setup();
    const { container } = renderQuest();
    await screen.findByText("Station badge");

    const announcements: string[] = [];
    const observer = new MutationObserver(() => {
      const liveRegions = container.querySelectorAll("[role='alert'], [role='status'], [role='log'], [aria-live]:not([aria-live='off'])");
      for (const region of liveRegions) announcements.push(region.textContent ?? "");
    });
    observer.observe(container, {
      childList: true,
      characterData: true,
      subtree: true,
      attributeFilter: ["aria-live", "role"],
    });

    try {
      const returned = screen.getByRole("button", { name: "Activity returned" });
      for (const [reply, evidence] of [
        [duplicate, completeQuestSnapshot], [older, mixedQuestSnapshot],
      ] as const) {
        await user.click(returned);
        expect(await screen.findByText("Loading quests…")).toBeTruthy();
        await act(async () => reply.resolve(snapshot(evidence)));
        await waitFor(() => expect(screen.queryByText("Loading quests…")).toBeNull());

        const checkpoint = screen.getByRole("heading", { name: "Decode the signal" }).closest("li");
        if (!checkpoint) throw new Error("Expected a checkpoint list item.");
        expect(within(checkpoint).getAllByText("Completed")).toHaveLength(1);
        expect(screen.getAllByText("Station badge")).toHaveLength(1);
        expect(screen.getAllByText("Side station")).toHaveLength(1);
      }
      expect(announcements.join(" ")).toContain("Loading quests");
      expect(announcements.join(" ")).not.toMatch(/Station badge|Side station|grant|reward|unlock/i);
    } finally {
      observer.disconnect();
    }
  });

  it("keeps prior completion and confirmed outcomes while a distinct replay is pending", async () => {
    const priorResult: QuestSnapshot = {
      ...completeQuestSnapshot,
      submission: { checkpointId: "a-replay", attemptId: "previous-call", status: "confirmed_complete" },
    };
    const replaySubmission = { checkpointId: "a-replay", attemptId: "new-call" };
    const pendingReplay: QuestSnapshot = {
      ...priorResult,
      revision: priorResult.revision + 1,
      submission: { ...replaySubmission, status: "pending" },
    };
    const { reads } = mockTransport([snapshot(priorResult), snapshot(pendingReplay)]);
    const user = userEvent.setup();
    renderQuest(replaySubmission);

    await user.click(await screen.findByRole("button", { name: "Check status" }));
    await screen.findByRole("button", { name: "Check status" });
    expect(reads()).toHaveLength(2);
    const checkpoint = screen.getByRole("heading", { name: "Practice the call" }).closest("li");
    if (!checkpoint) throw new Error("Expected a checkpoint list item.");
    expect(within(checkpoint).getByText("Completed")).toBeTruthy();
    expect(screen.getByText("Submission confirmation is pending.")).toBeTruthy();
    expect(screen.getByText("Last confirmed quest progress")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Replay Practice the call" })).toBeNull();
    expect(screen.getAllByText("Station badge")).toHaveLength(1);
    expect(screen.getAllByText("Side station")).toHaveLength(1);
  });

  it.each([403, 404])("uses non-disclosing feedback for a private read returning %i", async (status) => {
    mockTransport([snapshot(completeQuestSnapshot), denied(status)]);
    const user = userEvent.setup();
    renderQuest();

    await screen.findByText("Station badge");
    await user.click(screen.getByRole("button", { name: "Activity returned" }));
    expect(await screen.findByText("Quest information is unavailable.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Return to District Map" })).toBeTruthy();
    expect(screen.queryByText("Private transport details")).toBeNull();
    expect(screen.queryByText("Station badge")).toBeNull();
    expect(screen.queryByRole("link", { name: "Replay Practice the call" })).toBeNull();
  });

  it("does not read Quest data for a signed-in non-learner", async () => {
    const { reads } = mockTransport([], { ...firstLearner, role: "admin" });
    renderQuest();

    expect(await screen.findByRole("heading", { name: "Admin lessons" })).toBeTruthy();
    expect(reads()).toHaveLength(0);
  });

  it("does not read Quest data before authentication", async () => {
    const { reads } = mockTransport([], null);
    renderQuest();

    expect(await screen.findByRole("heading", { name: "Sign in" })).toBeTruthy();
    expect(reads()).toHaveLength(0);
  });

  it("clears private UI and returns to sign-in for a current 401", async () => {
    mockTransport([snapshot(completeQuestSnapshot), denied(401)]);
    const user = userEvent.setup();
    renderQuest();

    await screen.findByText("Station badge");
    await user.click(screen.getByRole("button", { name: "Activity returned" }));
    expect(await screen.findByRole("heading", { name: "Sign in" })).toBeTruthy();
    expect(screen.queryByText("Station badge")).toBeNull();
    expect(screen.queryByRole("link", { name: "Replay Practice the call" })).toBeNull();
  });

  it.each([200, 401])("discards learner A's late %i after changing to learner B", async (status) => {
    const lateRead = deferredResponse();
    const { reads } = mockTransport([
      snapshot(mixedQuestSnapshot),
      lateRead.promise,
      snapshot(secondLearnerQuestSnapshot),
    ]);
    const unauthorized = vi.fn();
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, unauthorized);
    try {
      const user = userEvent.setup();
      renderQuest();

      await screen.findByRole("heading", { name: "Evening dispatch" });
      await user.click(screen.getByRole("button", { name: "Activity returned" }));
      await waitFor(() => expect(reads()).toHaveLength(2));
      await user.click(screen.getByRole("button", { name: "Switch test learner" }));
      expect(await screen.findByRole("heading", { name: "Day shift" })).toBeTruthy();
      expect(screen.queryByRole("heading", { name: "Evening dispatch" })).toBeNull();

      await act(async () => lateRead.resolve(status === 401 ? denied(401) : snapshot(completeQuestSnapshot)));
      expect(screen.getByRole("heading", { name: "Day shift" })).toBeTruthy();
      expect(screen.queryByRole("heading", { name: "Sign in" })).toBeNull();
      expect(screen.queryByText("Station badge")).toBeNull();
      expect(unauthorized).not.toHaveBeenCalled();
    } finally {
      window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, unauthorized);
    }
  });
});
