import { describe, expect, it } from "vitest";
import { defaultPathForRole, returnPathForRole, safeReturnPath, validateLogin, validateRegistration } from "./auth-validation";

describe("auth form validation", () => {
  it("accepts valid login and registration values", () => {
    expect(validateLogin({ email: "learner@example.com", password: "anything" })).toEqual({});
    expect(validateRegistration({
      email: "learner@example.com",
      password: "correct horse battery staple",
      displayName: "Learner",
    })).toEqual({});
  });

  it("enforces email, password, and display-name boundaries", () => {
    expect(validateLogin({ email: "invalid email", password: "" })).toEqual({
      email: "Enter a valid email address.",
      password: "Enter your password.",
    });
    expect(validateRegistration({ email: "a@example.com", password: "short", displayName: " " })).toEqual({
      password: "Password must contain 12 to 128 characters.",
      displayName: "Display name must contain 1 to 80 characters.",
    });
    expect(validateRegistration({
      email: "a@example.com",
      password: "x".repeat(129),
      displayName: "x".repeat(81),
    })).toEqual({
      password: "Password must contain 12 to 128 characters.",
      displayName: "Display name must contain 1 to 80 characters.",
    });
  });
});

describe("auth navigation", () => {
  it("maps roles to their own workspaces", () => {
    expect(defaultPathForRole("learner")).toBe("/learn/diagnosis");
    expect(defaultPathForRole("admin")).toBe("/admin/lessons");
  });

  it("accepts only same-app absolute return paths", () => {
    expect(safeReturnPath("/learn/attempts/123?review=1")).toBe("/learn/attempts/123?review=1");
    expect(safeReturnPath("https://evil.example/path")).toBeUndefined();
    expect(safeReturnPath("//evil.example/path")).toBeUndefined();
    expect(safeReturnPath("/\\evil.example")).toBeUndefined();
    expect(safeReturnPath(null)).toBeUndefined();
  });

  it("restricts post-login return paths to the authenticated user's role workspace", () => {
    expect(returnPathForRole("/learn/map", "learner")).toBe("/learn/map");
    expect(returnPathForRole("/vocabulary/review", "learner")).toBe("/vocabulary/review");
    expect(returnPathForRole("/admin/lessons", "learner")).toBe("/learn/diagnosis");
    expect(returnPathForRole("/admin/lessons", "admin")).toBe("/admin/lessons");
    expect(returnPathForRole("/learn/map", "admin")).toBe("/admin/lessons");
  });
});
