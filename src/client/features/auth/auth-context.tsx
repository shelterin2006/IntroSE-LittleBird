import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { ApiError, AUTH_UNAUTHORIZED_EVENT } from "../../shared/api";
import * as authApi from "./auth-api";
import type { AuthUser, LoginInput, RegisterInput } from "./auth-api";

export type AuthStatus = "loading" | "anonymous" | "authenticated" | "error";

interface AuthState {
  status: AuthStatus;
  user: AuthUser | null;
  error: string | null;
}

interface AuthContextValue extends AuthState {
  register(input: RegisterInput): Promise<AuthUser>;
  login(input: LoginInput): Promise<AuthUser>;
  logout(): Promise<void>;
  refresh(): Promise<void>;
  clearError(): void;
}

const AuthContext = createContext<AuthContextValue | null>(null);
const initialState: AuthState = { status: "loading", user: null, error: null };

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : "Authentication is temporarily unavailable.";
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(initialState);

  const refresh = useCallback(async () => {
    setState((current) => ({ ...current, status: "loading", error: null }));
    try {
      const user = await authApi.currentUser();
      setState({ status: "authenticated", user, error: null });
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        setState({ status: "anonymous", user: null, error: null });
        return;
      }
      setState({ status: "error", user: null, error: errorMessage(error) });
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  useEffect(() => {
    const clearStaleIdentity = () => setState({ status: "anonymous", user: null, error: null });
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, clearStaleIdentity);
    return () => window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, clearStaleIdentity);
  }, []);

  const register = useCallback(async (input: RegisterInput) => {
    await authApi.register(input);
    const user = await authApi.login({ email: input.email, password: input.password });
    setState({ status: "authenticated", user, error: null });
    return user;
  }, []);
  const login = useCallback(async (input: LoginInput) => {
    const user = await authApi.login(input);
    setState({ status: "authenticated", user, error: null });
    return user;
  }, []);
  const logout = useCallback(async () => {
    try {
      await authApi.logout();
      setState({ status: "anonymous", user: null, error: null });
    } catch (error) {
      setState((current) => ({ ...current, error: errorMessage(error) }));
      throw error;
    }
  }, []);
  const clearError = useCallback(() => setState((current) => ({ ...current, error: null })), []);

  const value = useMemo<AuthContextValue>(() => ({ ...state, register, login, logout, refresh, clearError }),
    [state, register, login, logout, refresh, clearError]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth must be used inside AuthProvider");
  return value;
}
