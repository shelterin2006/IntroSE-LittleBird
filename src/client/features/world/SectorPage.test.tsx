import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { SectorPage } from "./SectorPage";

vi.mock("../prototype/use-prototype-art", () => ({ usePrototypeArt: () => {} }));

afterEach(() => vi.unstubAllGlobals());

function renderSector(placements: unknown[], startStatus = 201, published = true) {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, options: RequestInit) => {
    calls.push(`${options.method} ${url}`);
    switch (url) {
      case "/api/v1/world/maps":
        return Response.json({ data: { level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1,
          unlocked: true, zones: published ? [{ id: "net-cafe", name: "Net Café", toeicPart: 5, available: true }] : [] }] } });
      case "/api/v1/maps/night-city/training-zones/5":
        return Response.json({ data: { locationId: "zone-5" } });
      case "/api/v1/map-locations/zone-5/practice-sets":
        return Response.json({ data: placements });
      case "/api/v1/progress/me":
        return Response.json({ data: { lessons: [], parts: [] } });
      case "/api/v1/map-locations/zone-5/practice-sets/placement-5/attempts":
        return startStatus === 201
          ? Response.json({ data: { id: "new-attempt" } }, { status: 201 })
          : Response.json({ error: { code: "NOT_FOUND", message: "Practice is no longer available." } }, { status: startStatus });
      default:
        return Response.json({ error: { message: "Unexpected request" } }, { status: 500 });
    }
  }));
  render(<MemoryRouter initialEntries={["/learn/sectors/5"]}>
    <Routes>
      <Route path="/learn/sectors/:part" element={<SectorPage />} />
      <Route path="/learn/attempts/:attemptId" element={<p>Attempt opened</p>} />
    </Routes>
  </MemoryRouter>);
  return calls;
}

const placedLesson = { id: "lesson-5", placementId: "placement-5", title: "Scoped grammar", toeicPart: 5 };

it("starts the lesson through the server's placement", async () => {
  const calls = renderSector([placedLesson]);
  fireEvent.click(await screen.findByRole("button", { name: "Start" }));
  expect(await screen.findByText("Attempt opened")).toBeTruthy();
  expect(calls).toContain("POST /api/v1/map-locations/zone-5/practice-sets/placement-5/attempts");
});

it("keeps an empty practice zone empty", async () => {
  const calls = renderSector([]);
  expect(await screen.findByText("Net Café is open. No practice sets are available here right now.")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Back to sectors" }).getAttribute("href")).toBe("/learn/map");
  expect(screen.queryByText(/Clear every gig here/)).toBeNull();
  expect(screen.queryByText(/finish a gig here/)).toBeNull();
  expect(calls.some((call) => call.startsWith("GET /api/v1/lessons"))).toBe(false);
});

it("shows a failed placement start and does not retry on the unscoped route", async () => {
  const calls = renderSector([placedLesson], 404);
  fireEvent.click(await screen.findByRole("button", { name: "Start" }));
  expect(await screen.findByText("Practice is no longer available.")).toBeTruthy();
  expect(calls.some((call) => call.startsWith("POST /api/v1/lessons"))).toBe(false);
});

it("refuses a withdrawn zone instead of falling back to generic lessons", async () => {
  const calls = renderSector([], 201, false);
  expect(await screen.findByText(/This sector is not available/)).toBeTruthy();
  expect(calls.some((call) => call.startsWith("GET /api/v1/lessons"))).toBe(false);
  expect(calls.some((call) => call.includes("/practice-sets"))).toBe(false);
});
