import { afterEach, expect, it } from "vitest";
import { listeningKey, rememberPlay, wasPlayed } from "./listening-state";

afterEach(() => sessionStorage.clear());

it("keeps playback separate by attempt, group, audio identity and version", () => {
  const key = listeningKey("a", "g", "audio", 1);
  rememberPlay(key);
  expect(wasPlayed(key)).toBe(true);
  expect(wasPlayed(listeningKey("b", "g", "audio", 1))).toBe(false);
  expect(wasPlayed(listeningKey("a", "other", "audio", 1))).toBe(false);
  expect(wasPlayed(listeningKey("a", "g", "other", 1))).toBe(false);
  expect(wasPlayed(listeningKey("a", "g", "audio", 2))).toBe(false);
});
