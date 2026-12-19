import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, AUTH_UNAUTHORIZED_EVENT } from "../shared/api";
import { PublicOnly, RequireRole } from "../shared/route-guards";
import { AuthProvider, useAuth } from "./auth/auth-context";
import * as authApi from "./auth/auth-api";
import { LoginPage } from "./auth/LoginPage";
import { ProfilePage } from "./profile/ProfilePage";
import * as profileApi from "./profile/profile-api";
import * as progressApi from "./world/progress-api";
import * as worldApi from "./world/world-api";

vi.mock("./auth/auth-api", () => ({
  currentUser: vi.fn(),
  login: vi.fn(),
  logout: vi.fn(),
  register: vi.fn(),
}));
vi.mock("./profile/profile-api", () => ({
  readProfile: vi.fn(),
  listCharacters: vi.fn(),
  updateProfile: vi.fn(),
}));
vi.mock("./world/progress-api", () => ({
  readProgress: vi.fn(),
  readRecommendations: vi.fn().mockResolvedValue([]),
}));
vi.mock("./world/world-api", async (importOriginal) => ({
  ...await importOriginal<typeof import("./world/world-api")>(),
  readWorldState: vi.fn().mockRejectedValue(new Error("world catalogue unavailable")),
}));

function LearnerMapProbe() {
  const auth = useAuth();
  return (
    <div>
      <h1>World Map</h1>
      <button type="button" onClick={() => void auth.logout()}>Log out</button>
    </div>
  );
}

function renderAuthApp(initialEntries: Array<string | { pathname: string; state?: unknown }>) {
  return render(
    <MemoryRouter initialEntries={initialEntries}>
      <AuthProvider>
        <Routes>
          <Route element={<PublicOnly />}>
            <Route path="/login" element={<LoginPage />} />
          </Route>
          <Route element={<RequireRole role="learner" />}>
            <Route path="/learn/map" element={<LearnerMapProbe />} />
            <Route path="/learn/diagnosis" element={<h1>Diagnosis</h1>} />
          </Route>
          <Route element={<RequireRole role="admin" />}>
            <Route path="/admin/lessons" element={<h1>Gig Editor</h1>} />
          </Route>
        </Routes>
      </AuthProvider>
    </MemoryRouter>,
  );
}

afterEach(() => {
  vi.clearAllMocks();
});

describe("QA FG01 — Authentication, logout, role guards, and expired sessions", () => {
  it("FG01-01: valid login opens learner workspace, logout revokes access, and wrong password is rejected", async () => {
    vi.mocked(authApi.currentUser).mockRejectedValue(new ApiError(401, "unauthorized", "Sign in is required"));
    vi.mocked(authApi.login)
      .mockResolvedValueOnce({ id: "u-map3", email: "map3.demo@littlebird.local", role: "learner" })
      .mockRejectedValueOnce(new ApiError(401, "invalid_credentials", "Invalid email or password."));
    vi.mocked(authApi.logout).mockResolvedValue(undefined);

    renderAuthApp([{ pathname: "/login", state: { from: "/learn/map" } }]);

    fireEvent.change(await screen.findByLabelText("Email"), { target: { value: "map3.demo@littlebird.local" } });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "LittleBird123!" } });
    fireEvent.click(screen.getByRole("button", { name: "Log in" }));

    expect(await screen.findByRole("heading", { name: "World Map" })).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Log out" }));
    expect(await screen.findByRole("heading", { name: "Log in" })).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Email"), { target: { value: "map3.demo@littlebird.local" } });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "WrongPass!" } });
    fireEvent.click(screen.getByRole("button", { name: "Log in" }));

    expect(await screen.findByText("Invalid email or password.")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "World Map" })).toBeNull();
  });

  it("FG01-02: enforces learner/admin/guest/expired boundaries and prevents cross-role post-login redirect", async () => {
    // 1. Learner visiting /admin/lessons directly sees Access denied.
    vi.mocked(authApi.currentUser).mockResolvedValue({
      id: "u-map3", email: "map3.demo@littlebird.local", role: "learner",
    });
    const learnerView = renderAuthApp(["/admin/lessons"]);
    expect(await screen.findByRole("heading", { name: "Access denied" })).toBeTruthy();
    expect(screen.getByText("This page requires an administrator account.")).toBeTruthy();
    learnerView.unmount();

    // 2. Admin visiting /learn/map is redirected to /admin/lessons.
    vi.mocked(authApi.currentUser).mockResolvedValue({
      id: "u-admin", email: "admin.demo@littlebird.local", role: "admin",
    });
    const adminView = renderAuthApp(["/learn/map"]);
    expect(await screen.findByRole("heading", { name: "Gig Editor" })).toBeTruthy();
    adminView.unmount();

    // 3. Guest visiting /admin/lessons is redirected to /login; logging in as learner does NOT land on Access denied.
    vi.mocked(authApi.currentUser).mockRejectedValue(new ApiError(401, "unauthorized", "Sign in is required"));
    vi.mocked(authApi.login).mockResolvedValue({
      id: "u-map3", email: "map3.demo@littlebird.local", role: "learner",
    });
    const guestView = renderAuthApp(["/admin/lessons"]);
    expect(await screen.findByRole("heading", { name: "Log in" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Email"), { target: { value: "map3.demo@littlebird.local" } });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "LittleBird123!" } });
    fireEvent.click(screen.getByRole("button", { name: "Log in" }));
    expect(await screen.findByRole("heading", { name: "Diagnosis" })).toBeTruthy();

    // 4. Mid-session expiry (401 event) clears stale identity and redirects back to /login.
    window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT));
    await waitFor(() => {
      expect(screen.getByRole("heading", { name: "Log in" })).toBeTruthy();
    });
    guestView.unmount();
  });
});

describe("QA FG05 — EXP persistence, learner isolation, and 0% vs unassessed display", () => {
  const baseProfile = {
    userId: "learner-a",
    displayName: "Learner A",
    occupation: "Student",
    profileVersion: 1,
    character: null,
    goals: null,
  } as Awaited<ReturnType<typeof profileApi.readProfile>>;

  it("FG05-01 & FG05-02: displays persisted EXP and distinguishes 0% (0/2) from Not assessed", async () => {
    vi.mocked(profileApi.readProfile).mockResolvedValue(baseProfile);
    vi.mocked(profileApi.listCharacters).mockResolvedValue([]);
    vi.mocked(worldApi.readWorldState).mockRejectedValue(new Error("unavailable"));
    vi.mocked(progressApi.readProgress).mockResolvedValue({
      totalExp: 10,
      level: 1,
      levelName: "New Arrival",
      levelMinExp: 0,
      nextLevelExp: 200,
      lessons: [{
        lessonId: "lesson-qa",
        submittedCount: 1,
        bestCorrectCount: 0,
        bestTotalCount: 2,
        lastSubmittedAttemptId: "att-1",
        activeAttemptId: null,
      }],
      parts: Array.from({ length: 7 }, (_, i) => ({
        toeicPart: i + 1,
        skill: i < 4 ? "listening" : "reading",
        attemptCount: i === 5 ? 1 : 0,
        totalCount: i === 5 ? 2 : 0,
        correctCount: 0,
        accuracy: i === 5 ? 0 : null,
      })),
      skills: [
        { skill: "listening", totalCount: 0, correctCount: 0, accuracy: null },
        { skill: "reading", totalCount: 2, correctCount: 0, accuracy: 0 },
      ],
    });

    render(<MemoryRouter><ProfilePage /></MemoryRouter>);

    expect(await screen.findByText("10 EXP")).toBeTruthy();
    const skillStats = screen.getByLabelText("Cumulative skill accuracy");
    expect(within(skillStats).getByText("Not assessed")).toBeTruthy();
    expect(within(skillStats).getByText("0% · 0/2")).toBeTruthy();

    const chips = screen.getByRole("article", { name: /cyberware chips/i });
    expect(within(chips).getAllByText("no data yet")).toHaveLength(6);
    expect(within(chips).getAllByText("0% · 0/2")).toHaveLength(2);
  });
});
