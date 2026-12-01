import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { readProfile, type ProfileOverview } from "../profile/profile-api";
import { listLessons, prepareNexus, startPreparedNexus, startSampleDiagnostic } from "../lessons/lesson-api";
import { DiagnosisPage } from "./DiagnosisPage";

vi.mock("../profile/profile-api", async (load) => {
  const actual = await load<typeof import("../profile/profile-api")>();
  return { ...actual, readProfile: vi.fn() };
});

vi.mock("../lessons/lesson-api", () => ({ listLessons: vi.fn(), prepareNexus: vi.fn(), startPreparedNexus: vi.fn(), startSampleDiagnostic: vi.fn() }));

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
  it("skips Teaching-only lesson cards when preparing a graded diagnostic", async () => {
    vi.mocked(readProfile).mockResolvedValue(base);
    const details = { title: "Lesson", description: "", version: 1 };
    vi.mocked(listLessons).mockResolvedValue({ data: [
      { ...details, id: "teaching", teachingOnly: true, toeicPart: 3, skill: "listening" },
      { ...details, id: "listening", toeicPart: 3, skill: "listening" },
      { ...details, id: "reading", toeicPart: 5, skill: "reading" },
    ] });
    vi.mocked(startSampleDiagnostic).mockRejectedValue(new Error("Fixture stops at Start"));
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    fireEvent.click(await screen.findByRole("button", { name: "Enter the training sectors" }));
    await waitFor(() => expect(startSampleDiagnostic).toHaveBeenCalledWith("listening", "reading"));
  });

  it("starts the exact prepared NEXUS revision after readiness", async () => {
    vi.mocked(readProfile).mockResolvedValue(base);
    vi.mocked(prepareNexus).mockResolvedValue({ data: {
      target: { id: "form", version: 3, kind: "diagnostic" }, activityKind: "diagnostic", resources: [],
      limits: { maxAssetBytes: 1024, maxTotalBytes: 1024, concurrency: 1, perRequestTimeoutMs: 50, totalTimeoutMs: 100 },
    } });
    vi.mocked(startPreparedNexus).mockRejectedValue(new Error("Fixture stops at Start"));
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    const prepare = await screen.findByRole("button", { name: "Prepare NEXUS" });
    const start = screen.getByRole("button", { name: "Start NEXUS" }) as HTMLButtonElement;
    expect(start.disabled).toBe(true);
    fireEvent.click(prepare);
    await waitFor(() => expect(start.disabled).toBe(false));
    fireEvent.click(start);
    await waitFor(() => expect(startPreparedNexus).toHaveBeenCalledWith("form", 3));
  });

});
