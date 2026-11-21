import { beforeEach, describe, expect, it, vi } from "vitest";
import { currentUser, login, logout, register } from "./auth-api";
import { request } from "../../shared/api";

vi.mock("../../shared/api", () => ({ request: vi.fn() }));

const user = { id: "user-1", email: "learner@example.com", role: "learner" as const };

describe("auth API", () => {
  beforeEach(() => vi.mocked(request).mockReset());

  it("maps registration and login user envelopes", async () => {
    vi.mocked(request).mockResolvedValue({ data: { user } });
    await expect(register({ email: user.email, password: "password-long", displayName: "Learner" })).resolves.toEqual(user);
    expect(request).toHaveBeenLastCalledWith("POST", "/auth/register", {
      email: user.email, password: "password-long", displayName: "Learner",
    });
    await expect(login({ email: user.email, password: "password-long" })).resolves.toEqual(user);
    expect(request).toHaveBeenLastCalledWith("POST", "/auth/login", { email: user.email, password: "password-long" });
  });

  it("reads the current identity and logs out without client tokens", async () => {
    vi.mocked(request).mockResolvedValueOnce({ data: user }).mockResolvedValueOnce({ data: undefined });
    await expect(currentUser()).resolves.toEqual(user);
    expect(request).toHaveBeenLastCalledWith("GET", "/auth/me");
    await expect(logout()).resolves.toBeUndefined();
    expect(request).toHaveBeenLastCalledWith("POST", "/auth/logout");
  });
});
