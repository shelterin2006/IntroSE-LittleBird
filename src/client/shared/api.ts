// Thin fetch wrapper for the Little Bird JSON API envelope:
// success {data, meta?}; error {error: {code, message, fields?, requestId}}.
import { getActiveContentLanguage } from "./content-language";

export interface PageMeta {
  page: number;
  pageSize: number;
  total: number;
}

export interface ApiResult<T> {
  data: T;
  meta?: PageMeta;
}

export interface RequestScope {
  signal?: AbortSignal;
  isCurrent(): boolean;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: Record<string, string>;
  readonly requestId?: string;

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}, requestId?: string) {
    super(message);
    this.status = status;
    this.code = code;
    this.fields = fields;
    this.requestId = requestId;
  }

  get isNetwork(): boolean {
    return this.status === 0;
  }
}

const NETWORK_MESSAGE = "Cannot reach the server. Check your connection and try again. Your input has been kept.";

interface ErrorBody {
  error?: { code?: string; message?: string; fields?: Record<string, string>; requestId?: string };
}

/** Emitted after a protected API answers 401 so the app can discard stale identity state. */
export const AUTH_UNAUTHORIZED_EVENT = "littlebird:auth-unauthorized";

function announceUnauthorized() {
  if (typeof window !== "undefined") window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT));
}

interface RequestOptions {
  api?: "birdie";
  signal?: AbortSignal;
  isCurrent?: RequestScope["isCurrent"];
}

function assertCurrent(options: RequestOptions) {
  options.signal?.throwIfAborted();
  if (options.isCurrent && !options.isCurrent()) {
    throw new DOMException("Request was superseded", "AbortError");
  }
}

export async function request<T>(
  method: string, path: string, body?: unknown, options: RequestOptions = {},
): Promise<ApiResult<T>> {
  assertCurrent(options);
  const base = options.api === "birdie" ? "/api/birdie" : "/api/v1";
  let response: Response;
  const headers: Record<string, string> = body === undefined
    ? { Accept: "application/json" }
    : { Accept: "application/json", "Content-Type": "application/json" };
  const contentLang = getActiveContentLanguage();
  if (contentLang) {
    headers["X-Content-Lang"] = contentLang;
  }
  try {
    response = await fetch(`${base}${path}`, {
      method,
      credentials: "include",
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      ...(options.signal ? { signal: options.signal } : {}),
    });
  } catch {
    assertCurrent(options);
    throw new ApiError(0, "NETWORK_ERROR", NETWORK_MESSAGE);
  }
  assertCurrent(options);

  if (response.status === 204) {
    return { data: undefined as T };
  }

  let json: unknown;
  try {
    json = await response.json();
  } catch {
    assertCurrent(options);
    if ((options.isCurrent || options.api === "birdie") && response.status === 401) announceUnauthorized();
    // A proxy error page (API down) or another non-JSON reply.
    throw new ApiError(response.status >= 500 ? 0 : response.status, "NETWORK_ERROR", NETWORK_MESSAGE);
  }
  assertCurrent(options);

  if (!response.ok) {
    const err = (json as ErrorBody | null)?.error;
    if (response.status === 401 && err?.code !== "invalid_credentials") announceUnauthorized();
    throw new ApiError(
      response.status,
      err?.code ?? `HTTP_${response.status}`,
      err?.message ?? "The request failed.",
      err?.fields ?? {},
      err?.requestId,
    );
  }
  return json as ApiResult<T>;
}

/** Human-readable message for any thrown value, including permission states. */
export function describeError(err: unknown): string {
  if (err instanceof ApiError) {
    if (err.status === 401) {
      if (err.code === "invalid_credentials") return err.message || "Invalid email or password.";
      return "Your session has ended. Please sign in again.";
    }
    if (err.status === 403) return "You do not have permission to manage learning content.";
    return err.requestId ? `${err.message} (request ${err.requestId})` : err.message;
  }
  return "Something unexpected happened. Please try again.";
}
