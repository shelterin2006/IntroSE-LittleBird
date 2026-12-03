import { describe, expect, it, vi } from "vitest";
import { handOffMedia, mediaKey, releaseAttemptMedia, takeMedia } from "./prepared-attempt-media";
import type { ReadyMedia } from "./media-readiness";
import { render, screen } from "@testing-library/react";
import { ResourceView } from "./QuestionGroup";

describe("prepared attempt media ownership", () => {
  it("keeps verified object URLs through route handoff and revokes them on exit", async () => {
    const revoke = vi.spyOn(URL, "revokeObjectURL").mockImplementation(() => {});
    const media = new Map<string, ReadyMedia>([[mediaKey("audio-1", 2), {
      objectURL: "blob:verified-audio", bytes: 4,
      descriptor: { id: "audio-1", version: 2, kind: "audio", role: "conversation", url: "https://example.test/audio", mimeType: "audio/mpeg" },
    }]]);
    try {
      handOffMedia("attempt-1", media);
      expect(takeMedia("attempt-1")).toBe(media);
      expect(media.get(mediaKey("audio-1", 2))?.objectURL).toBe("blob:verified-audio");
      expect(revoke).not.toHaveBeenCalled();
      releaseAttemptMedia("attempt-1");
      takeMedia("attempt-1"); // StrictMode remount cancels cleanup.
      expect(revoke).not.toHaveBeenCalled();
      releaseAttemptMedia("attempt-1");
      await new Promise((resolve) => setTimeout(resolve, 1));
      expect(revoke).toHaveBeenCalledWith("blob:verified-audio");
    } finally { revoke.mockRestore(); }
  });

  it("plays prepared bytes without fetching the original resource again", async () => {
    const fetchResource = vi.spyOn(globalThis, "fetch");
    const { container } = render(<ResourceView resource={{ id: "audio-1", version: 2, kind: "audio", role: "conversation", order: 1, accessRef: "/api/resources/audio-1" }} attemptId="attempt-1" groupId="group-1" playbackPolicy="restricted" preparedURL="blob:verified-audio" />);
    expect(await screen.findByRole("button", { name: "Play audio" })).toBeTruthy();
    expect(container.querySelector("audio")?.getAttribute("src")).toBe("blob:verified-audio");
    expect(fetchResource).not.toHaveBeenCalled();
    fetchResource.mockRestore();
  });
});
