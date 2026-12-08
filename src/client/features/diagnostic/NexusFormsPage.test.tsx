import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { request } from "../../shared/api";
import { NexusFormsPage } from "./NexusFormsPage";

vi.mock("../../shared/api", async (load) => ({
  ...await load<typeof import("../../shared/api")>(),
  request: vi.fn(),
}));

const route = "/admin/assessments/nexus/forms";
const parts = [1, 1, 2, 2, 3, 4, 5, 5, 6, 7];
const levels = [2, 2, 3, 3, 6, 6, 4, 4, 4, 5];
const groups = parts.map((toeicPart, index) => ({
  id: `group-${index}`, version: 5, toeicPart, format: "SINGLE_CHOICE",
  questionIds: [`question-${index}`], questionVersion: 2, resources: [],
}));
const candidate = (index: number) => ({
  ...groups[index], lessonTitle: `Lesson ${index + 1}`, level: levels[index], questionPosition: 1,
});

it("creates the first draft with ten versioned questions in slot order", async () => {
  vi.mocked(request).mockImplementation(async (method, url, body) => {
    if (method === "GET" && url === route) return { data: [] };
    if (method === "GET" && url.startsWith(route + "/candidates?")) {
      const part = Number(new URLSearchParams(url.split("?")[1]).get("part"));
      return { data: { groups: parts.flatMap((value, index) => value === part ? [candidate(index)] : []) } };
    }
    if (method === "POST" && url === route) return {
      data: { ...(body as object), id: "draft", version: 1, status: "draft", draftRevision: 1, current: null },
    };
    throw new Error("Unexpected request");
  });
  render(<NexusFormsPage />);
  await screen.findByText("No revisions are available.");
  fireEvent.click(screen.getByRole("button", { name: "New NEXUS draft" }));
  fireEvent.change(screen.getByRole("textbox", { name: "Title" }), { target: { value: "First NEXUS" } });
  expect((screen.getByRole("button", { name: "Save draft" }) as HTMLButtonElement).disabled).toBe(true);
  for (let index = 0; index < parts.length; index++) {
    fireEvent.click(screen.getByRole("button", { name: `Choose question for slot ${index + 1}` }));
    fireEvent.click(await screen.findByRole("button", { name: `Lesson ${index + 1} · Question 1 · Level ${levels[index]}` }));
  }
  fireEvent.click(screen.getByRole("button", { name: "Save draft" }));
  await waitFor(() => expect(request).toHaveBeenCalledWith("POST", route, { title: "First NEXUS", groups, expectedCurrent: null }));
});

it("saves a replacement question and rebases only after current publication review", async () => {
  const current = { id: "published", version: 2 };
  const expectedCurrent = { id: "older", version: 1 };
  const draft = { id: "draft", version: 3, title: "Draft", status: "draft", draftRevision: 4, current, expectedCurrent, groups };
  const replacement = { ...groups[9], questionIds: ["replacement"], questionVersion: 7 };
  vi.mocked(request).mockImplementation(async (method, url, body) => {
    if (method === "GET" && url === route) return { data: [draft] };
    if (method === "GET" && url === route + "/draft") return { data: draft };
    if (method === "GET" && url === route + "/published") return { data: { ...current, title: "Current form", groups } };
    if (method === "GET" && url.startsWith(route + "/candidates?")) {
      return { data: { groups: [{ ...replacement, level: 5, questionPosition: 2, lessonTitle: "Approved lesson" }] } };
    }
    if (method === "PUT" && url === route + "/draft") return { data: { ...draft, ...(body as object), draftRevision: 5 } };
    throw new Error("Unexpected request");
  });
  render(<NexusFormsPage />);
  fireEvent.click(await screen.findByRole("button", { name: "Draft · v3 · draft" }));
  expect((await screen.findByRole("button", { name: "Publish revision" }) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(screen.getByRole("button", { name: "Choose question for slot 10" }));
  fireEvent.click(await screen.findByRole("button", { name: "Approved lesson · Question 2 · Level 5" }));
  fireEvent.click(screen.getByRole("button", { name: "Review current revision" }));
  expect(await screen.findByText(/Current version 2/)).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Rebase draft" }));
  await waitFor(() => expect(request).toHaveBeenCalledWith("PUT", route + "/draft", {
    title: "Draft", groups: [...groups.slice(0, 9), replacement], draftRevision: 4, expectedCurrent: current,
  }));
  await waitFor(() => expect((screen.getByRole("button", { name: "Publish revision" }) as HTMLButtonElement).disabled).toBe(false));
});
