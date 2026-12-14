import { render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { expect, it, vi } from "vitest";
import { ProfilePage } from "./ProfilePage";
import { readProgress } from "../world/progress-api";
import { listCharacters, readProfile } from "./profile-api";

vi.mock("./profile-api", () => ({ readProfile: vi.fn(), listCharacters: vi.fn(), updateProfile: vi.fn() }));
vi.mock("../world/progress-api", () => ({ readProgress: vi.fn(), readRecommendations: vi.fn().mockResolvedValue([]) }));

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
