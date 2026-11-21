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

  it("formats authoritative ratios without inventing missing scores", () => {
    expect(formatAccuracy(0.755)).toBe("76%");
    expect(formatAccuracy(null)).toBe("Not assessed");
  });
});
