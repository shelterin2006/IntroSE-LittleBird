import { describe, expect, it } from "vitest";
import type { ItemFeedback } from "../lessons/types";
import { countdown, filterItems, numbersUnanswered, secondsLeft } from "./state";

const item = (outcome: ItemFeedback["outcome"]) => ({ outcome }) as ItemFeedback;

describe("mock test state", () => {
  it("rounds remaining partial seconds up and never shows negative time", () => {
    expect(countdown(secondsLeft(60_001, 0))).toBe("01:01");
    expect(secondsLeft(2000, 1999)).toBe(1);
    expect(countdown(secondsLeft(2000, 2000))).toBe("00:00");
    expect(secondsLeft(2000, 3000)).toBe(0);
  });
  it("uses the saved answers and the original numbering for the warning", () => {
    expect(numbersUnanswered(["a", "b", "c"], new Map([["b", "choice"]]))).toEqual([1, 3]);
  });
  it("separates incorrect answers from unanswered questions", () => {
    const entries = [item("correct"), item("incorrect_answered"), item("unanswered")];
    expect(filterItems(entries, "All")).toEqual(entries);
    expect(filterItems(entries, "Mistakes")).toEqual([entries[1]]);
    expect(filterItems(entries, "Unanswered")).toEqual([entries[2]]);
  });
});
