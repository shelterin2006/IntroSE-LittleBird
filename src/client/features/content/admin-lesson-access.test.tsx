import { render, screen } from "@testing-library/react";
import { MemoryRouter, useLocation } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { AppRoutes } from "../../app";
import { AuthProvider } from "../auth/auth-context";
import type { UserRole } from "../auth/auth-api";

function CurrentPath() {
  return <output aria-label="Current path">{useLocation().pathname}</output>;
}

function openAdminRoute(path: string, role?: UserRole) {
  const fetchMock = vi.fn(async (url: string) => {
    if (url === "/api/v1/auth/me") {
      return role
        ? Response.json({ data: { id: role, email: `${role}@example.test`, role } })
        : Response.json({ error: { code: "UNAUTHENTICATED" } }, { status: 401 });
    }
    if (url === "/api/v1/admin/lessons?page=1&pageSize=20" && role === "admin") {
      return Response.json({ data: [] });
    }
    throw new Error(`Unexpected request: ${url}`);
  });
  vi.stubGlobal("fetch", fetchMock);
  render(
    <MemoryRouter initialEntries={[path]}>
      <AuthProvider><AppRoutes /></AuthProvider>
      <CurrentPath />
    </MemoryRouter>,
  );
  return fetchMock;
}

afterEach(() => vi.unstubAllGlobals());

it.each(["/admin/lessons", "/admin/lessons/new", "/admin/lessons/draft-id"])(
  "shows an administrator permission message for a learner opening %s",
  async (path) => {
    const fetchMock = openAdminRoute(path, "learner");

    expect((await screen.findByRole("alert")).textContent).toMatch(/requires an administrator account/i);
    expect(screen.getByLabelText("Current path").textContent).toBe(path);
    expect(screen.getByRole("link", { name: "Return to learning" }).getAttribute("href")).toBe("/learn/diagnosis");
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual(["/api/v1/auth/me"]);
  },
);

it("takes a signed-out visitor to login", async () => {
  openAdminRoute("/admin/lessons");

  expect(await screen.findByRole("heading", { name: "Log in" })).toBeTruthy();
  expect(screen.getByLabelText("Current path").textContent).toBe("/login");
});

it("allows an administrator to open the lesson list", async () => {
  openAdminRoute("/admin/lessons", "admin");

  expect(await screen.findByText("No lessons yet. Create the first draft lesson to get started.")).toBeTruthy();
  expect(screen.queryByRole("alert")).toBeNull();
});
