import { afterEach, expect, it, vi } from "vitest";
import { createAccount, listAccounts, revokeAccountSessions } from "./admin-users-api";

afterEach(() => vi.unstubAllGlobals());

it("uses the real FG01 paths, credentials and write shapes", async () => {
  const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({ data: [] }) });
  vi.stubGlobal("fetch", fetchMock);
  await listAccounts(2);
  await createAccount("learner@example.test", "test fixture password", "learner");
  await revokeAccountSessions("account");
  expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/v1/admin/users?page=2&pageSize=20", expect.objectContaining({ method: "GET", credentials: "include" }));
  expect(fetchMock).toHaveBeenNthCalledWith(2, "/api/v1/admin/users", expect.objectContaining({ method: "POST", body: JSON.stringify({ email: "learner@example.test", password: "test fixture password", role: "learner" }) }));
  expect(fetchMock).toHaveBeenNthCalledWith(3, "/api/v1/admin/users/account/revoke-sessions", expect.objectContaining({ method: "POST" }));
});
