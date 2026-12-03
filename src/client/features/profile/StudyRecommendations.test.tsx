import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { expect, it, vi } from "vitest";
import { readRecommendations } from "../world/progress-api";
import { StudyRecommendations } from "./StudyRecommendations";

vi.mock("../world/progress-api", () => ({ readRecommendations: vi.fn() }));

it("keeps the profile usable, retries errors and links a resumed lesson to its attempt", async () => {
  vi.mocked(readRecommendations).mockRejectedValueOnce(new Error("Unavailable")).mockResolvedValueOnce([
    { lessonId: "l1", title: "Photo practice", toeicPart: 1, skill: "listening", action: "resume",
      attemptId: "a1", reason: "weak_practice_part" },
    { lessonId: "l2", title: "Sentence practice", toeicPart: 5, skill: "reading", action: "review",
      attemptId: null, reason: "placement_weak_skill" },
  ]);
  render(<MemoryRouter><button>Save profile</button><StudyRecommendations goalsUpdatedAt={null} /></MemoryRouter>);
  const retry = await screen.findByRole("button", { name: "Retry recommendations" });
  expect(screen.getByRole("button", { name: "Save profile" }).hasAttribute("disabled")).toBe(false);
  fireEvent.click(retry);
  const resume = await screen.findByRole("link", { name: "Resume: Photo practice" });
  expect(resume.getAttribute("href")).toBe("/learn/attempts/a1");
  expect(screen.getByRole("link", { name: "Review: Sentence practice" }).getAttribute("href")).toBe("/learn/lessons/l2");
  expect(screen.getByText(/fewer than 60% correct/)).toBeTruthy();
});

it("presents an empty catalog separately and reloads on a confirmed goal change", async () => {
  vi.mocked(readRecommendations).mockResolvedValueOnce([]).mockResolvedValueOnce([
    { lessonId: "l3", title: "Short talks", toeicPart: 4, skill: "listening", action: "start",
      attemptId: null, reason: "explore_unassessed_part" },
  ]);
  const view = render(<MemoryRouter><StudyRecommendations goalsUpdatedAt={null} /></MemoryRouter>);
  expect(await screen.findByText("No study activities are available yet.")).toBeTruthy();
  view.rerender(<MemoryRouter><StudyRecommendations goalsUpdatedAt="2026-11-28T00:00:00Z" /></MemoryRouter>);
  expect((await screen.findByRole("link", { name: "Start: Short talks" })).getAttribute("href")).toBe("/learn/lessons/l3");
});
