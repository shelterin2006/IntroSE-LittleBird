import { fireEvent, render, screen, within } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";
import { ApiError } from "../../shared/api";
import { AdminUsersPage } from "./AdminUsersPage";
import * as api from "./admin-users-api";

vi.mock("./admin-users-api");

// jsdom does not implement the browser's modal dialog behavior.
if (!HTMLDialogElement.prototype.showModal) {
  Object.defineProperty(HTMLDialogElement.prototype, "showModal", {
    value(this: HTMLDialogElement) { this.open = true; }, configurable: true,
  });
}

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(api.listAccounts).mockResolvedValue({ data: [{ id: "1", email: "learner@example.test", role: "learner", status: "active" }], meta: { page: 1, pageSize: 20, total: 21 } });
});

it("lists accounts and opens the next server page", async () => {
  render(<AdminUsersPage />);
  await screen.findByText("learner@example.test");
  fireEvent.click(screen.getByRole("button", { name: "Next" }));
  expect(api.listAccounts).toHaveBeenLastCalledWith(2);
});

it("keeps deletion restricted and presents the alternatives", async () => {
  vi.mocked(api.deleteAccount).mockRejectedValue(new ApiError(409, "DELETION_RESTRICTED", "Retention is unknown."));
  render(<AdminUsersPage />);
  fireEvent.click(await screen.findByRole("button", { name: "Delete learner@example.test" }));
  const dialog = screen.getByRole("dialog");
  fireEvent.click(within(dialog).getByRole("button", { name: "Delete account" }));
  fireEvent.click(dialog);
  expect(screen.getByRole("dialog")).toBe(dialog);
  await within(dialog).findByText(/disable the account or revoke its sessions/);
  expect((within(dialog).getByRole("button", { name: "Delete account" }) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(dialog);
  expect(screen.queryByRole("dialog")).toBeNull();
});

it("clears the password when creation fails", async () => {
  vi.mocked(api.createAccount).mockRejectedValue(new ApiError(409, "DUPLICATE_EMAIL", "Email is already used."));
  render(<AdminUsersPage />);
  fireEvent.click(await screen.findByRole("button", { name: "Create account" }));
  const form = within(screen.getByRole("dialog"));
  fireEvent.change(form.getByLabelText("Email"), { target: { value: "new@example.test" } });
  const password = form.getByLabelText("Password") as HTMLInputElement;
  fireEvent.change(password, { target: { value: "test fixture password" } });
  fireEvent.submit(password.form!);
  await form.findByText("Email is already used.");
  expect(password.value).toBe("");
});

it("shows denied access instead of offering mutations", async () => {
  vi.mocked(api.listAccounts).mockRejectedValue(new ApiError(403, "FORBIDDEN", "Administrator access is required."));
  render(<AdminUsersPage />);
  await screen.findByText("Administrator access is required.");
  expect(screen.queryByRole("button", { name: "Create account" })).toBeNull();
});
