import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { AudioPlayer } from "./AudioPlayer";
import { listeningKey } from "./listening-state";

afterEach(() => {
  vi.restoreAllMocks();
  sessionStorage.clear();
});

it.each(["unlimited", "restricted"] as const)("pauses %s playback on unmount", (policy) => {
  const { container, unmount } = render(<AudioPlayer src="/track.mp3" label="Group audio" policy={policy} />);
  const audio = container.querySelector("audio")!;
  vi.spyOn(audio, "paused", "get").mockReturnValue(false);
  const pause = vi.spyOn(audio, "pause").mockImplementation(() => {});

  unmount();

  expect(pause).toHaveBeenCalledOnce();
});

it("permits a retry before start and restores the consumed state after remount", async () => {
  const key = listeningKey("attempt", "group", "track", 1);
  const play = vi.spyOn(HTMLMediaElement.prototype, "play")
    .mockRejectedValueOnce(new Error("not started")).mockResolvedValueOnce(undefined);
  vi.spyOn(HTMLMediaElement.prototype, "load").mockImplementation(() => undefined);
  const player = <AudioPlayer src="/track.mp3" label="Group audio" policy="restricted" playbackKey={key} />;
  const mounted = render(player);
  await userEvent.click(screen.getByRole("button", { name: "Play audio" }));
  const retry = await screen.findByRole("button", { name: "Retry audio" });
  expect(sessionStorage.getItem(key)).toBeNull();
  await userEvent.click(retry);
  await waitFor(() => expect(screen.getByText("Playback used")).toBeTruthy());
  expect(play).toHaveBeenCalledTimes(2);
  expect(screen.queryByRole("button")).toBeNull();
  fireEvent.error(mounted.container.querySelector("audio")!);
  expect(screen.getByRole("status").textContent).toContain("Playback was interrupted");
  expect(screen.queryByRole("button")).toBeNull();
  mounted.unmount();
  render(player);
  expect(screen.queryByRole("button")).toBeNull();
});
