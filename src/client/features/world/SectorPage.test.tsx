import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { SectorPage } from "./SectorPage";

vi.mock("../prototype/use-prototype-art", () => ({ usePrototypeArt: () => {} }));

afterEach(() => vi.unstubAllGlobals());

function renderSector(placements: unknown[], startStatus = 201, activities: unknown[] = []) {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, options: RequestInit) => {
    calls.push(`${options.method} ${url}`);
    switch (url) {
      case "/api/v1/maps/night-city/training-zones/5":
        return Response.json({ data: { locationId: "zone-5" } });
      case "/api/v1/map-locations/zone-5/practice-sets":
        return Response.json({ data: placements });
      case "/api/v1/world/sectors/5/activities":
        return Response.json({ data: activities });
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
  expect(await screen.findByText("No practice sets are available at your level in this zone.")).toBeTruthy();
  expect(calls.some((call) => call.startsWith("GET /api/v1/lessons"))).toBe(false);
});

it("shows a failed placement start and does not retry on the unscoped route", async () => {
  const calls = renderSector([placedLesson], 404);
  fireEvent.click(await screen.findByRole("button", { name: "Start" }));
  expect(await screen.findByText("Practice is no longer available.")).toBeTruthy();
  expect(calls.some((call) => call.startsWith("POST /api/v1/lessons"))).toBe(false);
});

it("keeps teaching activities visible beside level-scoped practice sets", async () => {
  renderSector([placedLesson], 201, [
    { lessonId: "teaching-5", placementId: "teaching-placement", title: "Grammar guide", kind: "teaching" },
  ]);
  expect(await screen.findByText("Grammar guide")).toBeTruthy();
  expect(screen.getByText("Scoped grammar")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Read" }).getAttribute("href")).toContain("placementId=teaching-placement");
});
