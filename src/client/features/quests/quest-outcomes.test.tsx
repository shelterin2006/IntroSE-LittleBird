import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { QuestSnapshot, QuestZoneAccess } from "./quest-state";
import { completeQuestSnapshot } from "./test/fixtures";
import { mockTransport, renderQuest, snapshot } from "./test/quest-harness";

const reward = { id: "relay-badge", title: "Relay badge" };
const zone = { id: "east-relay", title: "East relay" };
const reason = "Complete the access review first.";
const lockedZone: QuestZoneAccess = { ...zone, status: "locked", lockReason: reason, unlockPending: true };
const openZone: QuestZoneAccess = { ...zone, status: "open", nextAction: { kind: "sector", part: 2 } };

const noOutcomeEvidence: QuestSnapshot = {
  ...completeQuestSnapshot,
  revision: 10,
  grants: [],
  pendingRewards: [],
  zones: [],
  nextAction: undefined,
};

afterEach(() => vi.unstubAllGlobals());

describe("Late Quest outcomes from normalized fixture reads", () => {
  it.each(["reward", "unlock"] as const)("applies the %s first and leaves the other outcome pending", async (first) => {
    const pending: QuestSnapshot = {
      ...noOutcomeEvidence,
      revision: 11,
      pendingRewards: [reward],
      zones: [lockedZone],
      nextAction: { kind: "sector", part: 2 },
    };
    const firstOutcome: QuestSnapshot = first === "reward"
      ? { ...pending, revision: 12, grants: [reward], pendingRewards: [] }
      : { ...pending, revision: 12, zones: [openZone] };
    const bothOutcomes: QuestSnapshot = {
      ...pending,
      revision: 13,
      grants: [reward],
      pendingRewards: [],
      zones: [openZone],
    };

    mockTransport([noOutcomeEvidence, pending, firstOutcome, bothOutcomes].map(snapshot));
    const user = userEvent.setup();
    renderQuest();

    await screen.findByRole("heading", { name: "Evening dispatch" });
    expect(screen.queryByRole("complementary", { name: "Quest outcomes" })).toBeNull();

    const refresh = screen.getByRole("button", { name: "Activity returned" });
    await user.click(refresh);
    const pendingReward = await screen.findByRole("region", { name: "Pending rewards" });
    expect(within(pendingReward).getByText(reward.title)).toBeTruthy();
    const lockedArea = screen.getByRole("region", { name: "Locked areas" });
    expect(within(lockedArea).getByText(zone.title)).toBeTruthy();
    expect(within(lockedArea).getByText(reason)).toBeTruthy();
    expect(within(lockedArea).getByText("Unlock pending")).toBeTruthy();
    expect(screen.queryByRole("link", { name: /Continue to (East relay|next activity)/ })).toBeNull();

    await user.click(refresh);
    if (first === "reward") {
      const granted = await screen.findByRole("region", { name: "Granted rewards" });
      expect(within(granted).getByText(reward.title)).toBeTruthy();
      expect(screen.queryByRole("region", { name: "Pending rewards" })).toBeNull();
      expect(screen.queryByRole("region", { name: "Unlocked areas" })).toBeNull();
      expect(screen.getByText(reason)).toBeTruthy();
      expect(screen.getByText("Unlock pending")).toBeTruthy();
      expect(screen.queryByRole("link", { name: /Continue to (East relay|next activity)/ })).toBeNull();
    } else {
      const unlocked = await screen.findByRole("region", { name: "Unlocked areas" });
      expect(within(unlocked).getByRole("link", { name: "Continue to East relay" }).getAttribute("href"))
        .toBe("/learn/sectors/2");
      expect(screen.queryByText(reason)).toBeNull();
      expect(screen.queryByText("Unlock pending")).toBeNull();
      expect(screen.queryByRole("region", { name: "Granted rewards" })).toBeNull();
      expect(screen.getByRole("region", { name: "Pending rewards" })).toBeTruthy();
    }

    await user.click(refresh);
    await screen.findByRole("region", { name: first === "reward" ? "Unlocked areas" : "Granted rewards" });
    expect(screen.queryByRole("region", { name: "Pending rewards" })).toBeNull();
    expect(screen.queryByText(reason)).toBeNull();
    expect(screen.getAllByText(reward.title)).toHaveLength(1);
    expect(screen.getAllByText(zone.title)).toHaveLength(1);
    await user.click(screen.getByRole("link", { name: "Continue to East relay" }));
    expect(await screen.findByRole("heading", { name: "Next sector" })).toBeTruthy();
  });

  it("uses the map when a pending unlock becomes confirmed open without an approved destination", async () => {
    mockTransport([
      snapshot({ ...noOutcomeEvidence, zones: [{ ...zone, status: "pending" }] }),
      snapshot({ ...noOutcomeEvidence, revision: 11, zones: [{ ...zone, status: "open" }] }),
    ]);
    const user = userEvent.setup();
    renderQuest();

    const pending = await screen.findByRole("region", { name: "Pending unlocks" });
    expect(within(pending).getByText(zone.title)).toBeTruthy();
    expect(screen.queryByRole("region", { name: "Locked areas" })).toBeNull();
    expect(screen.queryByRole("region", { name: "Unlocked areas" })).toBeNull();

    await user.click(screen.getByRole("button", { name: "Activity returned" }));
    const unlocked = await screen.findByRole("region", { name: "Unlocked areas" });
    expect(within(unlocked).getByText(zone.title)).toBeTruthy();
    expect(within(unlocked).queryByRole("link")).toBeNull();
    expect(screen.queryByRole("region", { name: "Pending unlocks" })).toBeNull();
    await user.click(screen.getByRole("link", { name: "Return to District Map" }));
    expect(await screen.findByRole("heading", { name: "Learner map" })).toBeTruthy();
  });
});
