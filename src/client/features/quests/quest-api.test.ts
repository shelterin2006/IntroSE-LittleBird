import { afterEach, describe, expect, it, vi } from "vitest";
import { launchDevQuest, readDevQuest, readQuestCatalogAvailability, submitDevQuest } from "./quest-api";
import { devAttemptId, devBinding, devSnapshot } from "./test/dev-fixtures";

const scope = { isCurrent: () => true };
const reply = (data: unknown, status = 200) => Response.json({ data }, { status });

describe("proposed FG07 development transport", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("enables the packaged Quest route only for the advertised contract", async () => {
    const fetch = vi.fn().mockResolvedValueOnce(reply({ status: "ok", questContract: "fg07-dev/v0" }))
      .mockResolvedValueOnce(reply({ status: "ok" }))
      .mockResolvedValueOnce(reply({ questContract: "future" }))
      .mockResolvedValueOnce(reply({}, 503));
    vi.stubGlobal("fetch", fetch);
    const signal = new AbortController().signal;
    await expect(readQuestCatalogAvailability(signal)).resolves.toBe(true);
    for (let index = 0; index < 2; index++) {
      await expect(readQuestCatalogAvailability(signal)).resolves.toBe(false);
    }
    await expect(readQuestCatalogAvailability(signal)).rejects.toMatchObject({ status: 503 });
    expect(fetch).toHaveBeenCalledWith("/api/v1/health", expect.objectContaining({ method: "GET", signal }));
  });

  it("repeats the exact bodyless GET for a selected read and Retry", async () => {
    const binding = devBinding();
    const { questId, checkpointId, attemptId } = binding;
    const fetch = vi.fn().mockImplementation(() => reply({
      ...devSnapshot(), submission: { questId, checkpointId, attemptId, status: "pending" },
    }));
    vi.stubGlobal("fetch", fetch);
    await readDevQuest(binding, scope);
    await readDevQuest(binding, scope);
    expect(fetch.mock.calls).toEqual(Array(2).fill([
      `/api/v1/dev/fg07/v0/quests?questId=dev-starter&checkpointId=dev-first-briefing&attemptId=${devAttemptId}`,
      { method: "GET", body: undefined, credentials: "include", headers: { Accept: "application/json" } },
    ]));
  });

  it("uses explicit scoped POSTs for Replay and the bound submit", async () => {
    const binding = devBinding();
    const fetch = vi.fn().mockResolvedValueOnce(reply({ ...binding, target: { kind: "attempt", id: binding.attemptId } }))
      .mockResolvedValueOnce(reply({ ...binding, status: "pending" }, 202));
    vi.stubGlobal("fetch", fetch);
    expect(await launchDevQuest(binding.questId, binding.checkpointId, "replay", "launch-id", scope)).toEqual(binding);
    expect(await submitDevQuest(binding, scope)).toBe("pending");
    expect(fetch.mock.calls[0]).toEqual([
      "/api/v1/dev/fg07/v0/quests/dev-starter/checkpoints/dev-first-briefing/launch",
      expect.objectContaining({ method: "POST", body: JSON.stringify({ action: "replay", operationId: "launch-id" }) }),
    ]);
    expect(fetch.mock.calls[1]).toEqual([
      `/api/v1/dev/fg07/v0/attempts/${devAttemptId}/submit`, expect.objectContaining({ method: "POST", body: undefined }),
    ]);
  });
});
