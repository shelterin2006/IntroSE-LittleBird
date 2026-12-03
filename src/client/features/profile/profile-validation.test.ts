import { describe, expect, it } from "vitest";
import { formatAccuracy, validateEditableProfile } from "./profile-validation";

describe("profile validation", () => {
  it("rejects blank names and oversized occupations", () => {
    expect(validateEditableProfile({ displayName: "  ", occupation: "x".repeat(101) })).toEqual({
      displayName: "Enter a display name of 1 to 80 characters.",
      occupation: "Occupation must be at most 100 characters.",
    });
  });

  it("counts Unicode characters and accepts valid values", () => {
    expect(validateEditableProfile({ displayName: "Chim Nhỏ", occupation: "Sinh viên" })).toEqual({});
  });

  it("displays server percentages without scaling them again", () => {
    expect(formatAccuracy(50)).toBe("50%");
    expect(formatAccuracy(100)).toBe("100%");
    expect(formatAccuracy(33.33)).toBe("33.33%");
    expect(formatAccuracy(0.75)).toBe("0.75%");
    expect(formatAccuracy(0)).toBe("0%");
    expect(formatAccuracy(null)).toBe("Not assessed");
  });
});
