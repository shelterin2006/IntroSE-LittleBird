import { afterEach, expect, it, vi } from "vitest";
import { defaultMediaLimits, prepareMedia, releaseMedia, type PreparedMedia, type ReadyMedia } from "./media-readiness";

const image: PreparedMedia = { id: "photo", version: 1, kind: "image", role: "page", url: "/api/v1/lessons/lesson/preflight/media/photo?targetId=lesson&version=1&resourceVersion=1", mimeType: "image/png", expectedBytes: 3 };

afterEach(() => vi.unstubAllGlobals());

it("counts unique playable assets and releases the owned object URL", async () => {
  const fetchMock = vi.fn().mockResolvedValue(new Response(new Uint8Array([1, 2, 3]), { headers: { "Content-Type": "image/png" } }));
  vi.stubGlobal("fetch", fetchMock);
  const revoke = vi.fn();
  vi.stubGlobal("URL", Object.assign(class extends URL {}, { createObjectURL: () => "blob:test", revokeObjectURL: revoke }));
  const cache = new Map<string, ReadyMedia>();
  const progress = vi.fn();
  await prepareMedia([image, image], defaultMediaLimits, cache, new AbortController().signal, progress, async () => {});
  expect(fetchMock).toHaveBeenCalledTimes(1);
  expect(fetchMock).toHaveBeenCalledWith(new URL(image.url, window.location.href), expect.objectContaining({
    credentials: "same-origin", redirect: "error", method: "GET",
  }));
  expect(cache.size).toBe(1);
  expect(progress).toHaveBeenLastCalledWith(1, 1);
  releaseMedia(cache);
  expect(revoke).toHaveBeenCalledWith("blob:test");
  expect(cache.size).toBe(0);
});

it("rejects partial responses and handles zero-resource preparation without fetching", async () => {
  const fetchMock = vi.fn().mockResolvedValue(new Response(new Uint8Array([1, 2, 3]), { status: 206, headers: { "Content-Type": "image/png" } }));
  vi.stubGlobal("fetch", fetchMock);
  const cache = new Map<string, ReadyMedia>();
  const signal = new AbortController().signal;
  await prepareMedia([], defaultMediaLimits, cache, signal, () => {});
  expect(fetchMock).not.toHaveBeenCalled();
  await expect(prepareMedia([image], defaultMediaLimits, cache, signal, () => {})).rejects.toThrow("usable complete response");
  expect(cache.size).toBe(0);
});
