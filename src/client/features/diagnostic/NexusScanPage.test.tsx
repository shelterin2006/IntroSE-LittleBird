import { fireEvent, render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { expect, it, vi } from "vitest";
import { attemptPath, lobby, mockLobbyPath } from "../mockexam/api";
import { NexusScanPage } from "./NexusScanPage";

vi.mock("./DiagnosisPage", () => ({ DiagnosisPage: () => <h1>NEXUS placement flow</h1> }));
vi.mock("../mockexam/api", async (load) => ({ ...await load<typeof import("../mockexam/api")>(), lobby: vi.fn() }));

it("defaults to Placement and loads the actual mock lobby only when selected", async () => {
  vi.mocked(lobby).mockResolvedValue({ data: { forms: [], active: { id: "active", formId: "form" } } });
  render(<MemoryRouter initialEntries={["/learn/diagnosis"]}><NexusScanPage /></MemoryRouter>);
  const nav = screen.getByRole("navigation", { name: "NEXUS Scan assessments" });
  expect(within(nav).getByRole("link", { name: "Placement Test", current: "page" })).toBeTruthy();
  expect(screen.getByRole("heading", { name: "NEXUS placement flow" })).toBeTruthy();
  expect(lobby).not.toHaveBeenCalled();

  fireEvent.click(within(nav).getByRole("link", { name: "Timed Mock Tests" }));
  expect(within(nav).getByRole("link", { name: "Timed Mock Tests", current: "page" })).toBeTruthy();
  expect(screen.queryByRole("heading", { name: "NEXUS placement flow" })).toBeNull();
  expect((await screen.findByRole("link", { name: "Resume Active Test" })).getAttribute("href")).toBe(attemptPath("active"));

  fireEvent.click(within(nav).getByRole("link", { name: "Placement Test" }));
  expect(screen.getByRole("heading", { name: "NEXUS placement flow" })).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Resume Active Test" })).toBeNull();
});

it("opens the mock lobby directly from its NEXUS link", async () => {
  vi.mocked(lobby).mockResolvedValue({ data: { forms: [], active: null } });
  render(<MemoryRouter initialEntries={[mockLobbyPath]}><NexusScanPage /></MemoryRouter>);
  expect(await screen.findByText("No published Mock Tests are available.")).toBeTruthy();
  expect(screen.queryByRole("heading", { name: "NEXUS placement flow" })).toBeNull();
});
