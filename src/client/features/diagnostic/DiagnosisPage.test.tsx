import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { readProfile, type ProfileOverview } from "../profile/profile-api";
import { DiagnosisPage } from "./DiagnosisPage";

vi.mock("../profile/profile-api", async (load) => {
  const actual = await load<typeof import("../profile/profile-api")>();
  return { ...actual, readProfile: vi.fn() };
});

const base: ProfileOverview = {
  userId: "learner", displayName: "V", occupation: "", profileVersion: 1,
  character: null, goals: null,
  diagnostic: { status: "not_started", totalCount: 0, correctCount: 0, incorrectAnsweredCount: 0, unansweredCount: 0, accuracy: 0, skillResults: [], weakSkills: [] },
};

describe("DiagnosisPage", () => {
  beforeEach(() => vi.mocked(readProfile).mockReset());

  it("does not invent a diagnosis when no server result exists", async () => {
    vi.mocked(readProfile).mockResolvedValue(base);
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    expect(await screen.findByText("SCAN REQUIRED")).toBeTruthy();
    expect(screen.getByText(/No completed diagnostic attempt/)).toBeTruthy();
  });

  it("renders exact persisted FG03 placement evidence", async () => {
    vi.mocked(readProfile).mockResolvedValue({ ...base, diagnostic: {
      status: "submitted", attemptId: "attempt-1", submittedAt: "2026-11-20T00:00:00Z",
      totalCount: 20, correctCount: 14, incorrectAnsweredCount: 4, unansweredCount: 2,
      accuracy: 0.7, skillResults: [], startingStage: "developing", weakSkills: ["reading"], scoringVersion: "foundation-v1",
    }});
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    expect(await screen.findByText("70%")).toBeTruthy();
    expect(screen.getByText("14 / 20 correct")).toBeTruthy();
    expect(screen.getByText(/foundation-v1/)).toBeTruthy();
  });
});
