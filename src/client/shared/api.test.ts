import { afterEach, describe, expect, it, vi } from "vitest";
import { AUTH_UNAUTHORIZED_EVENT, request } from "./api";

afterEach(() => vi.unstubAllGlobals());

describe("request auth integration", () => {
  it("always includes browser credentials", async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({ data: { ok: true } }) });
    vi.stubGlobal("fetch", fetchMock);
    await request("POST", "/sample", { value: 1 });
    expect(fetchMock).toHaveBeenCalledWith("/api/v1/sample", expect.objectContaining({ credentials: "include" }));
  });

  it("announces 401 so stale application identity is cleared", async () => {
    const listener = vi.fn();
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, listener);
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({
      ok: false, status: 401, json: async () => ({ error: { code: "unauthorized", message: "Sign in is required" } }),
    }));
    await expect(request("GET", "/profile/me")).rejects.toMatchObject({ status: 401 });
    expect(listener).toHaveBeenCalledOnce();
    window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, listener);
  });
});
