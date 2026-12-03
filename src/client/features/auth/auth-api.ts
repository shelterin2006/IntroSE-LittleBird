import { request, type RequestScope } from "../../shared/api";

export type UserRole = "learner" | "admin";

export interface AuthUser {
  id: string;
  email: string;
  role: UserRole;
}

export interface RegisterInput {
  email: string;
  password: string;
  displayName: string;
}

export interface LoginInput {
  email: string;
  password: string;
}

interface UserEnvelope {
  user: AuthUser;
}

export async function register(input: RegisterInput, scope?: RequestScope): Promise<AuthUser> {
  const response = await request<UserEnvelope>("POST", "/auth/register", input, scope);
  return response.data.user;
}

export async function login(input: LoginInput, scope?: RequestScope): Promise<AuthUser> {
  const response = await request<UserEnvelope>("POST", "/auth/login", input, scope);
  return response.data.user;
}

export async function currentUser(scope?: RequestScope): Promise<AuthUser> {
  const response = await request<AuthUser>("GET", "/auth/me", undefined, scope);
  return response.data;
}

export async function logout(scope?: RequestScope): Promise<void> {
  await request<void>("POST", "/auth/logout", undefined, scope);
}
