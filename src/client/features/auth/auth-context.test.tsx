import { render, screen, waitFor } from "@testing-library/react";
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
    window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT));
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
    expect(authApi.login).toHaveBeenCalledWith({ email: learner.email, password: "password-long" });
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
});
