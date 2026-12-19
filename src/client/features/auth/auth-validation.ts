import type { LoginInput, RegisterInput, UserRole } from "./auth-api";

export type AuthFieldErrors = Partial<Record<keyof RegisterInput, string>>;

function validEmail(value: string) {
  const email = value.trim();
  const at = email.indexOf("@");
  return email.length > 2 && email.length <= 254 && at > 0 && at < email.length - 1 && !/\s/.test(email);
}

export function validateLogin(input: LoginInput): AuthFieldErrors {
  const errors: AuthFieldErrors = {};
  if (!validEmail(input.email)) errors.email = "Enter a valid email address.";
  if (input.password.length === 0) errors.password = "Enter your password.";
  return errors;
}

export function validateRegistration(input: RegisterInput): AuthFieldErrors {
  const errors = validateLogin(input);
  const passwordLength = Array.from(input.password).length;
  const displayNameLength = Array.from(input.displayName.trim()).length;
  if (passwordLength < 12 || passwordLength > 128) errors.password = "Password must contain 12 to 128 characters.";
  if (displayNameLength < 1 || displayNameLength > 80) errors.displayName = "Display name must contain 1 to 80 characters.";
  return errors;
}

export function defaultPathForRole(role: UserRole) {
  return role === "admin" ? "/admin/lessons" : "/learn/diagnosis";
}

/** Only same-app absolute paths are accepted after login. */
export function safeReturnPath(value: unknown): string | undefined {
  if (typeof value !== "string" || !value.startsWith("/") || value.startsWith("//") || value.includes("\\")) return undefined;
  return value;
}

/** Returns a safe post-login path only when it belongs to the user's own role workspace. */
export function returnPathForRole(value: unknown, role: UserRole): string {
  const path = safeReturnPath(value);
  if (!path) return defaultPathForRole(role);
  const allowed = role === "admin"
    ? path.startsWith("/admin/")
    : path.startsWith("/learn/") || path === "/vocabulary" || path.startsWith("/vocabulary/");
  return allowed ? path : defaultPathForRole(role);
}
