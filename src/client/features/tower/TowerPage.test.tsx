import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import { TowerPage } from "./TowerPage";
import { readTower, startTowerFloor, type TowerState } from "./tower-api";

vi.mock("./tower-api", () => ({
  readTower: vi.fn(),
  startTowerFloor: vi.fn(),
}));

const mockedReadTower = vi.mocked(readTower);
const mockedStartFloor = vi.mocked(startTowerFloor);

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function renderTower() {
  return render(
    <MemoryRouter initialEntries={["/learn/tower"]}>
      <Routes>
        <Route path="/learn/tower" element={<TowerPage />} />
        <Route path="/learn/attempts/:attemptId" element={<h1>Attempt Active</h1>} />
        <Route path="/learn/diagnosis" element={<h1>Diagnosis Page</h1>} />
      </Routes>
    </MemoryRouter>,
  );
}

describe("TowerPage", () => {
  it("renders 3 floors with Level 1 lock boundaries and starts an unlocked floor", async () => {
    const tower: TowerState = {
      level: 1,
      exp: 50,
      scanComplete: false,
      floors: [
        { floor: 1, title: "Floor 1 · Entry Drill", description: "Opening drill.", requiredLevel: 1, unlocked: true, status: "available", lessonId: "l1", lessonTitle: "Part 5 Grammar" },
        { floor: 2, title: "Floor 2 · Mid-Tier Mock", description: "Mid mock.", requiredLevel: 3, unlocked: false, status: "locked", lessonId: "l2", lessonTitle: "Part 6 Vocab" },
        { floor: 3, title: "Floor 3 · Tower Trial", description: "Final trial.", requiredLevel: 5, unlocked: false, status: "locked", lessonId: "l3", lessonTitle: "Part 7 Reading" },
      ],
    };
    mockedReadTower.mockResolvedValueOnce(tower);
    mockedStartFloor.mockResolvedValueOnce({ floor: 1, attemptId: "att-floor-1", resumed: false });

    renderTower();

    expect(await screen.findByText("Your Level: Lv 1 (50 EXP)")).toBeTruthy();
    expect(screen.getByRole("link", { name: "← District Map" }).getAttribute("href")).toBe("/learn/map");
    expect(screen.getByRole("link", { name: "Complete NEXUS Diagnosis Scan" }).getAttribute("href")).toBe("/learn/diagnosis");
    expect((screen.getByRole("button", { name: "Locked (Lv 3)" }) as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByRole("button", { name: "Locked (Lv 5)" }) as HTMLButtonElement).disabled).toBe(true);

    fireEvent.click(screen.getByRole("button", { name: "Start Floor" }));
    await waitFor(() => expect(mockedStartFloor).toHaveBeenCalledWith(1));
    expect(await screen.findByRole("heading", { name: "Attempt Active" })).toBeTruthy();
  });

  it("displays persistent Active Run and Floor Cleared states with best score and handles start errors", async () => {
    const tower: TowerState = {
      level: 3,
      exp: 600,
      scanComplete: true,
      floors: [
        {
          floor: 1,
          title: "Floor 1 · Entry Drill",
          description: "Opening drill.",
          requiredLevel: 1,
          unlocked: true,
          status: "cleared",
          lessonId: "l1",
          lastSubmittedAttemptId: "att-done-1",
          bestCorrectCount: 4,
          bestTotalCount: 5,
        },
        {
          floor: 2,
          title: "Floor 2 · Mid-Tier Mock",
          description: "Mid mock.",
          requiredLevel: 3,
          unlocked: true,
          status: "in_progress",
          lessonId: "l2",
          activeAttemptId: "att-active-2",
        },
        {
          floor: 3,
          title: "Floor 3 · Tower Trial",
          description: "Final trial.",
          requiredLevel: 5,
          unlocked: false,
          status: "locked",
        },
      ],
    };
    mockedReadTower.mockResolvedValueOnce(tower);
    mockedStartFloor.mockRejectedValueOnce(new ApiError(403, "FLOOR_LOCKED", "Floor 2 requires Level 3."));

    renderTower();

    expect(await screen.findByText("Best internal score: 4/5")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Review" }).getAttribute("href")).toBe("/learn/attempts/att-done-1");
    expect(screen.getByRole("link", { name: "Continue Floor" }).getAttribute("href")).toBe("/learn/attempts/att-active-2");

    fireEvent.click(screen.getByRole("button", { name: "Replay" }));
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(screen.getByText("Floor 2 requires Level 3.")).toBeTruthy();
  });

  it("FG06-19: locks Floor 2 below Lv 3, unlocks Floor 2 after EXP threshold and preserves best score after reload", async () => {
    const beforeUnlock: TowerState = {
      level: 2,
      exp: 490,
      scanComplete: true,
      floors: [
        { floor: 1, title: "Floor 1 · Entry Drill", description: "Opening drill.", requiredLevel: 1, unlocked: true, status: "available", lessonId: "l1", lessonTitle: "Part 5 Grammar" },
        { floor: 2, title: "Floor 2 · Mid-Tier Mock", description: "Mid mock.", requiredLevel: 3, unlocked: false, status: "locked", lessonId: "l2", lessonTitle: "Part 6 Vocab" },
        { floor: 3, title: "Floor 3 · Tower Trial", description: "Final trial.", requiredLevel: 5, unlocked: false, status: "locked", lessonId: "l3", lessonTitle: "Part 7 Reading" },
      ],
    };
    const afterUnlock: TowerState = {
      level: 3,
      exp: 500,
      scanComplete: true,
      floors: [
        { floor: 1, title: "Floor 1 · Entry Drill", description: "Opening drill.", requiredLevel: 1, unlocked: true, status: "cleared", lessonId: "l1", lessonTitle: "Part 5 Grammar", lastSubmittedAttemptId: "att-f1", bestCorrectCount: 4, bestTotalCount: 5 },
        { floor: 2, title: "Floor 2 · Mid-Tier Mock", description: "Mid mock.", requiredLevel: 3, unlocked: true, status: "available", lessonId: "l2", lessonTitle: "Part 6 Vocab" },
        { floor: 3, title: "Floor 3 · Tower Trial", description: "Final trial.", requiredLevel: 5, unlocked: false, status: "locked", lessonId: "l3", lessonTitle: "Part 7 Reading" },
      ],
    };
    mockedReadTower.mockResolvedValueOnce(beforeUnlock).mockResolvedValueOnce(afterUnlock);
    mockedStartFloor.mockResolvedValueOnce({ floor: 2, attemptId: "att-f2", resumed: false });

    const first = renderTower();
    expect(await screen.findByText("Your Level: Lv 2 (490 EXP)")).toBeTruthy();
    expect((screen.getByRole("button", { name: "Locked (Lv 3)" }) as HTMLButtonElement).disabled).toBe(true);
    first.unmount();

    // Reload Tower after Floor 1 submission pushes EXP from 490 -> 500 (Lv 3).
    renderTower();
    expect(await screen.findByText("Your Level: Lv 3 (500 EXP)")).toBeTruthy();
    expect(screen.getByText("Best internal score: 4/5")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Locked (Lv 3)" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Start Floor" }));
    await waitFor(() => expect(mockedStartFloor).toHaveBeenCalledWith(2));
    expect(await screen.findByRole("heading", { name: "Attempt Active" })).toBeTruthy();
  });
});
