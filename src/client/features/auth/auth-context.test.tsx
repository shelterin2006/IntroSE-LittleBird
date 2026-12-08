import { act, render, renderHook, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError, AUTH_UNAUTHORIZED_EVENT } from "../../shared/api";
import * as authApi from "./auth-api";
import { AuthProvider, useAuth } from "./auth-context";

vi.mock("./auth-api", () => ({ currentUser: vi.fn(), register: vi.fn(), login: vi.fn(), logout: vi.fn() }));

const learner = { id: "learner-1", email: "learner@example.com", role: "learner" as const };

function Harness() {
  const auth = useAuth();
  return (
    <div>
      <span>{auth.status}</span><span>{auth.user?.email ?? "no-user"}</span><span>{auth.error ?? "no-error"}</span>
      <button onClick={() => void auth.login({ email: learner.email, password: "password-long" })}>login</button>
      <button onClick={() => void auth.register({ email: learner.email, password: "password-long", displayName: "Learner" })}>register</button>
      <button onClick={() => void auth.logout().catch(() => undefined)}>logout</button>
    </div>
  );
}

describe("AuthProvider", () => {
  beforeEach(() => {
    vi.mocked(authApi.currentUser).mockReset();
    vi.mocked(authApi.login).mockReset();
    vi.mocked(authApi.register).mockReset();
    vi.mocked(authApi.logout).mockReset();
  });

  it("restores a valid server identity", async () => {
    vi.mocked(authApi.currentUser).mockResolvedValue(learner);
    render(<AuthProvider><Harness /></AuthProvider>);
    await screen.findByText(learner.email);
    expect(screen.getByText("authenticated")).toBeTruthy();
  });

  it("treats a missing session as anonymous", async () => {
    vi.mocked(authApi.currentUser).mockRejectedValue(new ApiError(401, "unauthorized", "Sign in is required"));
    render(<AuthProvider><Harness /></AuthProvider>);
    await screen.findByText("anonymous");
    expect(screen.getByText("no-user")).toBeTruthy();
  });

  it("updates after login and clears stale identity after any API 401", async () => {
    vi.mocked(authApi.currentUser).mockRejectedValue(new ApiError(401, "unauthorized", "Sign in is required"));
    vi.mocked(authApi.login).mockResolvedValue(learner);
    render(<AuthProvider><Harness /></AuthProvider>);
    await screen.findByText("anonymous");
    await userEvent.click(screen.getByRole("button", { name: "login" }));
    await screen.findByText(learner.email);
    act(() => { window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT)); });
    await screen.findByText("anonymous");
    expect(screen.getByText("no-user")).toBeTruthy();
  });

  it("creates a learner session immediately after registration", async () => {
    vi.mocked(authApi.currentUser).mockRejectedValue(new ApiError(401, "unauthorized", "Sign in is required"));
    vi.mocked(authApi.register).mockResolvedValue(learner);
    vi.mocked(authApi.login).mockResolvedValue(learner);
    render(<AuthProvider><Harness /></AuthProvider>);
    await screen.findByText("anonymous");
    await userEvent.click(screen.getByRole("button", { name: "register" }));
    await screen.findByText(learner.email);
    expect(authApi.login).toHaveBeenCalledWith(
      { email: learner.email, password: "password-long" },
      expect.objectContaining({ isCurrent: expect.any(Function) }),
    );
    expect(screen.getByText("authenticated")).toBeTruthy();
  });

  it("does not claim logout succeeded when server revocation fails", async () => {
    vi.mocked(authApi.currentUser).mockResolvedValue(learner);
    vi.mocked(authApi.logout).mockRejectedValue(new Error("revocation unavailable"));
    render(<AuthProvider><Harness /></AuthProvider>);
    await screen.findByText(learner.email);
    await userEvent.click(screen.getByRole("button", { name: "logout" }));
    await waitFor(() => expect(screen.getByText("revocation unavailable")).toBeTruthy());
    expect(screen.getByText("authenticated")).toBeTruthy();
    expect(screen.getByText(learner.email)).toBeTruthy();
  });

  it("retires the old scope at logout and uses a new generation after the same account signs in", async () => {
    vi.mocked(authApi.currentUser).mockResolvedValue(learner);
    vi.mocked(authApi.login).mockResolvedValue(learner);
    let finishLogout!: () => void;
    vi.mocked(authApi.logout).mockReturnValue(new Promise<void>((resolve) => { finishLogout = resolve; }));
    const { result } = renderHook(useAuth, { wrapper: AuthProvider });
    await waitFor(() => expect(result.current.status).toBe("authenticated"));
    const generation = result.current.sessionGeneration;
    const isCurrentSession = result.current.isCurrentSession;
    expect(isCurrentSession(generation)).toBe(true);

    let loggingOut!: Promise<void>;
    act(() => {
      loggingOut = result.current.logout();
      expect(isCurrentSession(generation)).toBe(false);
    });
    await act(async () => {
      finishLogout();
      await loggingOut;
    });
    expect(result.current.status).toBe("anonymous");
    await act(async () => {
      await result.current.login({ email: learner.email, password: "password-long" });
    });
    expect(result.current.user).toEqual(learner);
    expect(result.current.sessionGeneration).not.toBe(generation);
    expect(isCurrentSession(generation)).toBe(false);
    expect(isCurrentSession(result.current.sessionGeneration)).toBe(true);
  });

  it("a delayed identity refresh cannot replace the next learner", async () => {
    const nextLearner = { ...learner, id: "learner-2", email: "next-learner@example.com" };
    let resolveRefresh!: (user: typeof learner) => void;
    vi.mocked(authApi.currentUser)
      .mockResolvedValueOnce(learner)
      .mockReturnValueOnce(new Promise<typeof learner>((resolve) => { resolveRefresh = resolve; }));
    vi.mocked(authApi.login).mockResolvedValue(nextLearner);
    const { result } = renderHook(useAuth, { wrapper: AuthProvider });
    await waitFor(() => expect(result.current.status).toBe("authenticated"));
    const previousGeneration = result.current.sessionGeneration;

    let refreshing!: Promise<void>;
    act(() => { refreshing = result.current.refresh(); });
    expect(result.current.status).toBe("loading");
    expect(result.current.isCurrentSession(previousGeneration)).toBe(false);
    await act(async () => {
      await result.current.login({ email: nextLearner.email, password: "password-long" });
    });
    const nextGeneration = result.current.sessionGeneration;
    await act(async () => {
      resolveRefresh(learner);
      await refreshing;
    });

    expect(result.current.user).toEqual(nextLearner);
    expect(result.current.sessionGeneration).toBe(nextGeneration);
    expect(result.current.isCurrentSession(nextGeneration)).toBe(true);
    act(() => {
      window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT));
      expect(result.current.isCurrentSession(nextGeneration)).toBe(false);
    });
    expect(result.current.status).toBe("anonymous");
  });
});
