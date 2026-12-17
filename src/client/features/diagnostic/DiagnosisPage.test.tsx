import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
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

  it("offers the default pretest after a legacy diagnostic", async () => {
    vi.mocked(readProfile).mockResolvedValue({ ...base, diagnostic: { ...base.diagnostic, status: "submitted" } });
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    expect(await screen.findByRole("button", { name: "Prepare NEXUS" })).toBeTruthy();
  });

  it("does not invent a diagnosis when no server result exists", async () => {
    vi.mocked(readProfile).mockResolvedValue(base);
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    expect(await screen.findByText("SCAN REQUIRED")).toBeTruthy();
    expect(screen.getByText(/No completed diagnostic attempt/)).toBeTruthy();
    expect(screen.getByRole("link", { name: "Return to District Map" }).getAttribute("href")).toBe("/learn/map");
  });

  it("renders the archived NEXUS result even when a legacy sample was submitted later", async () => {
    vi.mocked(readProfile).mockResolvedValue({ ...base,
      diagnostic: { ...base.diagnostic, status: "submitted", attemptId: "recent-sample", totalCount: 5 },
      nexusDiagnostic: {
      status: "submitted", attemptId: "attempt-1", submittedAt: "2026-11-20T00:00:00Z",
      totalCount: 10, correctCount: 0, incorrectAnsweredCount: 10, unansweredCount: 0,
      accuracy: 0, skillResults: [], startingStage: "developing", weakSkills: ["reading"], scoringVersion: "foundation-v1",
    }});
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    expect(await screen.findByText("0%")).toBeTruthy();
    expect(screen.getByText("0 / 10 correct")).toBeTruthy();
    expect(screen.queryByText("0 / 5 correct")).toBeNull();
    expect(screen.getByText(/foundation-v1/)).toBeTruthy();
    expect(screen.getByRole("link", { name: "Enter NEXUS Tower" }).getAttribute("href")).toBe("/learn/tower");
    expect(screen.getByRole("link", { name: "Open District Map" }).getAttribute("href")).toBe("/learn/map");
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
    fireEvent.click(await screen.findByRole("button", { name: "Open legacy sample" }));
    await waitFor(() => expect(startSampleDiagnostic).toHaveBeenCalledWith("listening", "reading"));
  });

  it("starts the exact prepared NEXUS revision after readiness", async () => {
    vi.mocked(readProfile).mockResolvedValue(base);
    vi.mocked(prepareNexus).mockResolvedValue({ data: {
      target: { id: "form", version: 3, kind: "diagnostic" }, activityKind: "diagnostic", resources: [], questionCount: 19,
      limits: { maxAssetBytes: 1024, maxTotalBytes: 1024, concurrency: 1, perRequestTimeoutMs: 50, totalTimeoutMs: 100 },
    } });
    vi.mocked(startPreparedNexus).mockRejectedValue(new Error("Fixture stops at Start"));
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    const prepare = await screen.findByRole("button", { name: "Prepare NEXUS" });
    const start = screen.getByRole("button", { name: "Start NEXUS" }) as HTMLButtonElement;
    expect(start.disabled).toBe(true);
    fireEvent.click(prepare);
    await waitFor(() => expect(start.disabled).toBe(false));
    expect(screen.getByText(/19 questions/)).toBeTruthy();
    fireEvent.click(start);
    await waitFor(() => expect(startPreparedNexus).toHaveBeenCalledWith("form", 3));
  });

  it("discards stale preparation and starts the replacement revision", async () => {
    vi.mocked(readProfile).mockResolvedValue(base);
    const prepared = {
      activityKind: "diagnostic" as const, resources: [],
      limits: { maxAssetBytes: 1024, maxTotalBytes: 1024, concurrency: 1, perRequestTimeoutMs: 50, totalTimeoutMs: 100 },
    };
    vi.mocked(prepareNexus)
      .mockResolvedValueOnce({ data: { ...prepared, target: { id: "old", version: 1, kind: "diagnostic" }, questionCount: 17 } })
      .mockResolvedValueOnce({ data: { ...prepared, target: { id: "new", version: 2, kind: "diagnostic" }, questionCount: 20 } });
    vi.mocked(startPreparedNexus)
      .mockRejectedValueOnce(new ApiError(409, "STALE_VERSION", "Stale version"))
      .mockRejectedValueOnce(new Error("Fixture stops at Start"));
    render(<MemoryRouter><DiagnosisPage /></MemoryRouter>);
    fireEvent.click(await screen.findByRole("button", { name: "Prepare NEXUS" }));
    expect(await screen.findByText(/17 questions/)).toBeTruthy();
    const start = screen.getByRole("button", { name: "Start NEXUS" }) as HTMLButtonElement;
    fireEvent.click(start);
    expect(await screen.findByText(/Prepare the current version/)).toBeTruthy();
    expect(start.disabled).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: "Prepare NEXUS" }));
    expect(await screen.findByText(/20 questions/)).toBeTruthy();
    fireEvent.click(start);
    await waitFor(() => expect(startPreparedNexus).toHaveBeenLastCalledWith("new", 2));
  });

});
