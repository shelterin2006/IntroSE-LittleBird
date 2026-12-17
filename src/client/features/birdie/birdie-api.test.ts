import { afterEach, describe, expect, it, vi } from "vitest";
import { AUTH_UNAUTHORIZED_EVENT, request } from "../../shared/api";
import { askBirdie, readBirdieAvailability } from "./birdie-api";

afterEach(() => vi.unstubAllGlobals());

describe("Birdie API", () => {
  it("keeps both endpoints same-origin and preserves existing API prefixes", async () => {
    const fetchMock = vi.fn(async () => Response.json({ data: { available: true } }));
    vi.stubGlobal("fetch", fetchMock);
    const signal = new AbortController().signal;
    expect(await readBirdieAvailability(signal)).toBe(true);
    const requestBody = { action: "EXPLAIN_WITH_SOURCES", context: { type: "WORLD_MAP" }, message: "Hello" } as const;
    await askBirdie(requestBody, signal);
    await request("GET", "/health");
    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/birdie/availability", expect.objectContaining({ signal, credentials: "include" }));
    expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/birdie/chat", expect.objectContaining({ signal, method: "POST", body: JSON.stringify(requestBody) }));
    expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/v1/health", expect.objectContaining({ method: "GET" }));
  });

  it("preserves cancellation", async () => {
    const ctrl = new AbortController();
    ctrl.abort();
    vi.stubGlobal("fetch", vi.fn(async () => { throw ctrl.signal.reason; }));
    await expect(readBirdieAvailability(ctrl.signal)).rejects.toBe(ctrl.signal.reason);
  });

  it("reports policy errors and expired sessions using the existing envelope", async () => {
    const expired = vi.fn();
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, expired);
    try {
      const fetchMock = vi.fn()
        .mockResolvedValueOnce(Response.json({ error: { code: "ASSESSMENT_ACTIVE" } }, { status: 403 }))
        .mockResolvedValueOnce(Response.json({ error: { code: "UNAUTHENTICATED" } }, { status: 401 }));
      vi.stubGlobal("fetch", fetchMock);
      await expect(readBirdieAvailability()).rejects.toMatchObject({ status: 403, code: "ASSESSMENT_ACTIVE" });
      await expect(readBirdieAvailability()).rejects.toMatchObject({ status: 401, code: "UNAUTHENTICATED" });
      expect(expired).toHaveBeenCalledOnce();
    } finally {
      window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, expired);
    }
  });
});
