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

  it("does not announce a scoped 401 when the session changes during decoding", async () => {
    let current = true;
    let resolveBody!: (body: unknown) => void;
    const body = new Promise<unknown>((resolve) => { resolveBody = resolve; });
    const json = vi.fn(() => body);
    const dispatch = vi.spyOn(window, "dispatchEvent");
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: false, status: 401, json }));

    const result = expect(request("GET", "/sample", undefined, { isCurrent: () => current }))
      .rejects.toMatchObject({ name: "AbortError" });
    await Promise.resolve();
    expect(json).toHaveBeenCalledOnce();
    current = false;
    resolveBody({ error: { code: "unauthorized" } });

    await result;
    expect(dispatch).not.toHaveBeenCalled();
  });

  it.each([200, 503])("discards a superseded scoped %i response", async (status) => {
    const controller = new AbortController();
    let resolveResponse!: (response: Response) => void;
    const response = new Promise<Response>((resolve) => { resolveResponse = resolve; });
    const fetchMock = vi.fn(() => response);
    vi.stubGlobal("fetch", fetchMock);

    const result = expect(request("GET", "/sample", undefined, {
      signal: controller.signal,
      isCurrent: () => true,
    })).rejects.toMatchObject({ name: "AbortError" });
    expect(fetchMock).toHaveBeenCalledWith("/api/v1/sample", expect.objectContaining({
      credentials: "include",
      signal: controller.signal,
    }));
    controller.abort();
    resolveResponse(new Response(JSON.stringify({ data: "old data" }), { status }));
    await result;
  });

  it("still announces a current scoped 401", async () => {
    const dispatch = vi.spyOn(window, "dispatchEvent");
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(
      JSON.stringify({ error: { code: "unauthorized" } }), { status: 401 },
    )));
    await expect(request("GET", "/sample", undefined, { isCurrent: () => true }))
      .rejects.toMatchObject({ status: 401 });
    expect(dispatch).toHaveBeenCalledOnce();
    expect(dispatch.mock.calls[0]?.[0].type).toBe(AUTH_UNAUTHORIZED_EVENT);
  });
});
