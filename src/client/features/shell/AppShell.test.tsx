import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AuthUser } from "../auth/auth-api";
import { useAuth } from "../auth/auth-context";
import { readTutorialStatus, writeTutorialStatus } from "../tutorial/tutorial-state";
import { AppShell } from "./AppShell";

vi.mock("../auth/auth-context", () => ({ useAuth: vi.fn() }));

function mockAuth(user: AuthUser) {
  vi.mocked(useAuth).mockReturnValue({
    status: "authenticated",
    user,
    error: null,
    sessionSignal: new AbortController().signal,
    isCurrentSession: () => true,
    sessionGeneration: 1,
    clearError: vi.fn(),
    refresh: vi.fn(),
    login: vi.fn(),
    register: vi.fn(),
    logout: vi.fn(),
  });
}

function renderShell(initialPath: string) {
  return render(
    <MemoryRouter initialEntries={[initialPath]}>
      <Routes>
        <Route element={<AppShell />}>
          <Route path="/learn/map" element={<h1>District Map Page</h1>} />
          <Route path="/learn/diagnosis" element={<h1>NEXUS Scan Page</h1>} />
          <Route path="/learn/onboarding" element={<h1>Onboarding Page</h1>} />
          <Route path="/admin/lessons" element={<h1>Admin Lessons Page</h1>} />
        </Route>
      </Routes>
    </MemoryRouter>,
  );
}

beforeEach(() => {
  localStorage.clear();
  vi.clearAllMocks();
});
afterEach(() => cleanup());

describe("AppShell tutorial integration", () => {
  it("auto-opens once for a first-time learner, persists dismissal, and replays via Tutorial button", () => {
    mockAuth({ id: "learner-1", email: "learner@example.test", role: "learner" });
    renderShell("/learn/map");

    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(screen.getByText("Step 1 of 5")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Skip tutorial" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(readTutorialStatus("learner-1")).toBe("dismissed");

    // Reopen anytime from header
    fireEvent.click(screen.getByRole("button", { name: "Tutorial" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(screen.getByText("Step 1 of 5")).toBeTruthy();
  });

  it("does not auto-open when already completed, on onboarding, or for admin users", () => {
    writeTutorialStatus("learner-done", "completed");
    mockAuth({ id: "learner-done", email: "done@example.test", role: "learner" });
    const first = renderShell("/learn/map");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("button", { name: "Tutorial" })).toBeTruthy();
    first.unmount();

    mockAuth({ id: "learner-new", email: "new@example.test", role: "learner" });
    const onboarding = renderShell("/learn/onboarding");
    expect(screen.queryByRole("dialog")).toBeNull();
    onboarding.unmount();

    mockAuth({ id: "admin-1", email: "admin@example.test", role: "admin" });
    renderShell("/admin/lessons");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByRole("button", { name: "Tutorial" })).toBeNull();
  });

  it("closes the tutorial and navigates when a quick-jump CTA is clicked", () => {
    mockAuth({ id: "learner-jump", email: "jump@example.test", role: "learner" });
    renderShell("/learn/map");

    fireEvent.click(screen.getByRole("button", { name: /Go to step 3/ }));
    fireEvent.click(screen.getByRole("button", { name: "Open NEXUS Scan" }));

    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("heading", { name: "NEXUS Scan Page" })).toBeTruthy();
    expect(readTutorialStatus("learner-jump")).toBe("dismissed");
  });
});
