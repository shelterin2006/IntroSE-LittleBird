import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { ApiError, AUTH_UNAUTHORIZED_EVENT, type RequestScope } from "../../shared/api";
import * as authApi from "./auth-api";
import type { AuthUser, LoginInput, RegisterInput } from "./auth-api";

export type AuthStatus = "loading" | "anonymous" | "authenticated" | "error";

interface AuthIdentity {
  status: AuthStatus;
  user: AuthUser | null;
  error: string | null;
}

interface AuthState extends AuthIdentity {
  sessionGeneration: number;
}

interface AuthContextValue extends AuthState {
  sessionSignal: AbortSignal | undefined;
  isCurrentSession(generation: number): boolean;
  register(input: RegisterInput): Promise<AuthUser>;
  login(input: LoginInput): Promise<AuthUser>;
  logout(): Promise<void>;
  refresh(): Promise<void>;
  clearError(): void;
}

interface AuthTransition extends RequestScope {
  generation: number;
}

const AuthContext = createContext<AuthContextValue | null>(null);
const anonymousIdentity: AuthIdentity = { status: "anonymous", user: null, error: null };
const initialState: AuthState = { ...anonymousIdentity, status: "loading", sessionGeneration: 0 };

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : "Authentication is temporarily unavailable.";
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(initialState);
  const settledState = useRef<AuthState>({ ...anonymousIdentity, sessionGeneration: 0 });
  const transition = useRef<{ generation: number; controller?: AbortController }>({ generation: 0 });

  const startTransition = useCallback((): AuthTransition => {
    const previous = transition.current;
    const generation = previous.generation + 1;
    const controller = new AbortController();
    transition.current = { generation, controller };
    previous.controller?.abort();
    return {
      generation,
      signal: controller.signal,
      isCurrent: () => transition.current.generation === generation && !controller.signal.aborted,
    };
  }, []);

  const isCurrentSession = useCallback((generation: number) => (
    transition.current.generation === generation &&
    !transition.current.controller?.signal.aborted &&
    settledState.current.sessionGeneration === generation &&
    settledState.current.status === "authenticated"
  ), []);

  const finishTransition = useCallback((scope: AuthTransition, identity: AuthIdentity) => {
    if (!scope.isCurrent()) return false;
    const next = { ...identity, sessionGeneration: scope.generation };
    settledState.current = next;
    setState(next);
    return true;
  }, []);

  const refresh = useCallback(async () => {
    const scope = startTransition();
    setState((current) => ({ ...current, status: "loading", error: null, sessionGeneration: scope.generation }));
    try {
      const user = await authApi.currentUser(scope);
      finishTransition(scope, { status: "authenticated", user, error: null });
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        finishTransition(scope, anonymousIdentity);
        return;
      }
      finishTransition(scope, { status: "error", user: null, error: errorMessage(error) });
    }
  }, [finishTransition, startTransition]);

  useEffect(() => {
    const clearStaleIdentity = () => finishTransition(startTransition(), anonymousIdentity);
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, clearStaleIdentity);
    void refresh();
    return () => {
      window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, clearStaleIdentity);
      transition.current.controller?.abort();
    };
  }, [finishTransition, refresh, startTransition]);

  const authenticate = useCallback(async (signIn: (scope: RequestScope) => Promise<AuthUser>) => {
    const scope = startTransition();
    try {
      const user = await signIn(scope);
      if (!finishTransition(scope, { status: "authenticated", user, error: null })) {
        throw new DOMException("Authentication was superseded", "AbortError");
      }
      return user;
    } catch (error) {
      finishTransition(scope, settledState.current);
      throw error;
    }
  }, [finishTransition, startTransition]);

  const register = useCallback((input: RegisterInput) => authenticate(async (scope) => {
    await authApi.register(input, scope);
    return authApi.login({ email: input.email, password: input.password }, scope);
  }), [authenticate]);
  const login = useCallback((input: LoginInput) => authenticate((scope) => authApi.login(input, scope)), [authenticate]);
  const logout = useCallback(async () => {
    const scope = startTransition();
    try {
      await authApi.logout(scope);
      if (!finishTransition(scope, anonymousIdentity)) {
        throw new DOMException("Sign-out was superseded", "AbortError");
      }
    } catch (error) {
      finishTransition(scope, { ...settledState.current, error: errorMessage(error) });
      throw error;
    }
  }, [finishTransition, startTransition]);
  const clearError = useCallback(() => {
    settledState.current = { ...settledState.current, error: null };
    setState((current) => ({ ...current, error: null }));
  }, []);

  const sessionSignal = isCurrentSession(state.sessionGeneration) ? transition.current.controller?.signal : undefined;
  const value = useMemo<AuthContextValue>(() => ({ ...state, sessionSignal, isCurrentSession, register, login, logout, refresh, clearError }),
    [state, sessionSignal, isCurrentSession, register, login, logout, refresh, clearError]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth must be used inside AuthProvider");
  return value;
}
