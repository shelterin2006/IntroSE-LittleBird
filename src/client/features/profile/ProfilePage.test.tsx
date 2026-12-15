import { render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { expect, it, vi } from "vitest";
import { ProfilePage } from "./ProfilePage";
import { readProgress } from "../world/progress-api";
import { readWorldState } from "../world/world-api";
import { listCharacters, readProfile } from "./profile-api";

vi.mock("./profile-api", () => ({ readProfile: vi.fn(), listCharacters: vi.fn(), updateProfile: vi.fn() }));
vi.mock("../world/progress-api", () => ({ readProgress: vi.fn(), readRecommendations: vi.fn().mockResolvedValue([]) }));
vi.mock("../world/world-api", async (importOriginal) => ({
  ...await importOriginal<typeof import("../world/world-api")>(),
  readWorldState: vi.fn().mockRejectedValue(new Error("world catalogue unavailable")),
}));

it.each([
  { totalExp: 200, level: 2, levelName: "Street Kid", levelMinExp: 200, nextLevelExp: 500 },
  { totalExp: 7500, level: 10, levelName: "Night City Legend", levelMinExp: 7500, nextLevelExp: null },
])("shows level $level independently of parts and placement", async (level) => {
  vi.mocked(readProfile).mockResolvedValue({
    userId: "learner", displayName: "Learner", occupation: "", profileVersion: 1, character: null, goals: null,
    diagnostic: { status: "submitted", attemptId: "legacy-sample", totalCount: 5, correctCount: 0, incorrectAnsweredCount: 5,
      unansweredCount: 0, accuracy: 0, skillResults: [], weakSkills: [] },
  });
  vi.mocked(listCharacters).mockResolvedValue([]);
  vi.mocked(readProgress).mockResolvedValue({
    ...level, lessons: [], parts: Array.from({ length: 7 }, (_, index) => ({
      toeicPart: index + 1, skill: index < 4 ? "listening" : "reading", attemptCount: Number(index === 4),
      totalCount: index === 4 ? 2 : 0, correctCount: 0, accuracy: index === 4 ? 0 : null,
    })),
    skills: [
      { skill: "listening", totalCount: 0, correctCount: 0, accuracy: null },
      { skill: "reading", totalCount: 2, correctCount: 0, accuracy: 0 },
    ],
  });
  render(<MemoryRouter><ProfilePage /></MemoryRouter>);
  expect(await screen.findByText(`Lv${level.level} · ${level.levelName}`)).toBeTruthy();
  const chips = screen.getByRole("article", { name: /cyberware chips/i });
  expect(within(chips).getAllByRole("link")).toHaveLength(7);
  expect(within(chips).getAllByText("no data yet")).toHaveLength(6);
  expect(screen.getAllByText("0% · 0/2")).toHaveLength(2);
  expect(screen.getByText("No completed diagnostic test yet.")).toBeTruthy();
  const meter = screen.queryByRole("progressbar", { name: "EXP toward next level" });
  if (level.nextLevelExp === null) {
    expect(meter).toBeNull();
    expect(screen.getByText("Maximum level reached")).toBeTruthy();
  } else {
    expect(meter?.getAttribute("aria-valuemax")).toBe("300");
    expect(meter?.getAttribute("aria-valuenow")).toBe("0");
  }
});

it("shows the learner's district and links each chip to that district's building", async () => {
  vi.mocked(readProfile).mockResolvedValue({
    userId: "learner", displayName: "Learner", occupation: "", profileVersion: 1, character: null, goals: null,
  } as Awaited<ReturnType<typeof readProfile>>);
  vi.mocked(listCharacters).mockResolvedValue([]);
  vi.mocked(readProgress).mockResolvedValue({
    totalExp: 250, level: 2, levelName: "Street Kid", levelMinExp: 200, nextLevelExp: 500, lessons: [],
    parts: Array.from({ length: 7 }, (_, index) => ({
      toeicPart: index + 1, skill: index < 4 ? "listening" : "reading", attemptCount: 0, totalCount: 0, correctCount: 0, accuracy: null,
    })),
    skills: [],
  } as Awaited<ReturnType<typeof readProgress>>);
  const zones = (prefix: string, name: string) => [1, 2, 3, 4, 5, 6, 7].map((part) => ({
    id: `${prefix}-${part}`, locationId: `${prefix}-location-${part}`, name: `${name} ${part}`, toeicPart: part, available: true,
  }));
  vi.mocked(readWorldState).mockResolvedValueOnce({ level: 2, maps: [
    { id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: zones("nc", "Night zone") },
    { id: "neon-docks", name: "Neon Docks", requiredLevel: 2, unlocked: true, zones: zones("nd", "Dock zone") },
    { id: "iron-foundry", name: "Iron Foundry", requiredLevel: 3, unlocked: false },
  ] });
  render(<MemoryRouter><ProfilePage /></MemoryRouter>);
  const card = await screen.findByRole("region", { name: "World map" });
  expect(within(card).getByText("Neon Docks · Lv2")).toBeTruthy();
  expect(within(card).getByText("2 / 3")).toBeTruthy();
  expect(within(card).getByText("Iron Foundry · Lv3")).toBeTruthy();
  expect(within(card).getByRole("link", { name: "Enter Neon Docks" }).getAttribute("href")).toBe("/learn/map/neon-docks");
  const chips = screen.getByRole("article", { name: /cyberware chips/i });
  expect(within(chips).getByRole("link", { name: /Dock zone 5/ }).getAttribute("href"))
    .toBe("/learn/sectors/5?mapId=neon-docks&locationId=nd-location-5");
});
