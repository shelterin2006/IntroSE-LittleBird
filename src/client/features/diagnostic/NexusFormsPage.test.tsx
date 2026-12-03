import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { request } from "../../shared/api";
import { NexusFormsPage } from "./NexusFormsPage";

vi.mock("../../shared/api", async (load) => ({
  ...await load<typeof import("../../shared/api")>(),
  request: vi.fn(),
}));

it("adds a full group, saves its revision token and rebases only after review", async () => {
  const route = "/admin/assessments/nexus/forms";
  const current = { id: "published", version: 2 };
  const expectedCurrent = { id: "older", version: 1 };
  const draft = { id: "draft", version: 3, title: "Draft", status: "draft", draftRevision: 4, current, expectedCurrent, groups: [] };
  const group = { id: "group", version: 5, toeicPart: 3, format: "CONVERSATION", questionIds: ["q1", "q2", "q3"], resources: [] };
  vi.mocked(request).mockImplementation(async (method, url, body) => {
    if (method === "GET" && url === route) return { data: [draft] };
    if (method === "GET" && url === route + "/draft") return { data: draft };
    if (method === "GET" && url === route + "/published") return { data: { ...current, title: "Current form", groups: [group] } };
    if (method === "GET" && url.startsWith(route + "/candidates?")) return { data: { groups: [{ ...group, lessonTitle: "Approved lesson" }] } };
    if (method === "PUT" && url === route + "/draft") return { data: { ...draft, ...(body as object), draftRevision: 5 } };
    throw new Error("Unexpected request");
  });
  render(<NexusFormsPage />);
  fireEvent.click(await screen.findByRole("button", { name: "Draft · v3 · draft" }));
  expect((await screen.findByRole("button", { name: "Publish revision" }) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.change(screen.getByRole("combobox", { name: "Candidate Part" }), { target: { value: "3" } });
  fireEvent.click(screen.getByRole("button", { name: "Find published groups" }));
  fireEvent.click(await screen.findByRole("button", { name: "Add group from Approved lesson" }));
  fireEvent.click(screen.getByRole("button", { name: "Review current revision" }));
  expect(await screen.findByText(/Current version 2/)).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Rebase draft" }));
  await waitFor(() => expect(request).toHaveBeenCalledWith("PUT", route + "/draft", {
    title: "Draft", groups: [group], draftRevision: 4, expectedCurrent: current,
  }));
  await waitFor(() => expect((screen.getByRole("button", { name: "Publish revision" }) as HTMLButtonElement).disabled).toBe(false));
});
