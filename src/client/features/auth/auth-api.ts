import { request } from "../../shared/api";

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

export async function register(input: RegisterInput): Promise<AuthUser> {
  const response = await request<UserEnvelope>("POST", "/auth/register", input);
  return response.data.user;
}

export async function login(input: LoginInput): Promise<AuthUser> {
  const response = await request<UserEnvelope>("POST", "/auth/login", input);
  return response.data.user;
}

export async function currentUser(): Promise<AuthUser> {
  const response = await request<AuthUser>("GET", "/auth/me");
  return response.data;
}

export async function logout(): Promise<void> {
  await request<void>("POST", "/auth/logout");
}
