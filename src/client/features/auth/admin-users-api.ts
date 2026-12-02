import { request } from "../../shared/api";

export type AccountRole = "learner" | "admin";
export type AccountStatus = "active" | "disabled";
export interface Account {
  id: string;
  email: string;
  role: AccountRole;
  status: AccountStatus;
}

const accountPath = (id: string) => "/admin/users/" + encodeURIComponent(id);

export const listAccounts = (page: number) => request<Account[]>("GET", "/admin/users?" + new URLSearchParams({ page: String(page), pageSize: "20" }));
export const createAccount = (email: string, password: string, role: AccountRole) =>
  request<Account>("POST", "/admin/users", { email, password, role });
export const updateAccount = (id: string, role: AccountRole, status: AccountStatus) =>
  request<Account>("PATCH", accountPath(id), { role, status });
export const revokeAccountSessions = (id: string) => request<void>("POST", accountPath(id) + "/revoke-sessions");
export const deleteAccount = (id: string) => request<void>("DELETE", accountPath(id));
