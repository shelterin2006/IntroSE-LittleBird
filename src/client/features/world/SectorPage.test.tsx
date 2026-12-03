import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { SectorPage } from "./SectorPage";
import type { LessonProgress } from "./progress-api";

vi.mock("../prototype/use-prototype-art", () => ({ usePrototypeArt: () => {} }));

afterEach(() => vi.unstubAllGlobals());

function renderSector(placements: unknown[], {
  startStatus = 201, published = true, part = 5, anotherZone = false, linkedLocation, progress = [],
  activities = (_locationId: string) => Response.json({ data: [] }),
}: { startStatus?: number; published?: boolean; part?: number; anotherZone?: boolean; linkedLocation?: string;
  activities?: (locationId: string) => Response; progress?: LessonProgress[] } = {}) {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, options: RequestInit) => {
    calls.push(`${options.method} ${url}`);
    const activityPath = `/api/v1/world/sectors/${part}/activities?`;
    if (url.startsWith(activityPath)) {
      return activities(new URLSearchParams(url.slice(activityPath.length)).get("locationId") ?? "");
    }
    switch (url) {
      case "/api/v1/world/maps":
        return Response.json({ data: { level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1,
          unlocked: true, zones: published ? [
            { id: "main", locationId: `zone-${part}`, name: "Main zone", toeicPart: part, available: true },
            ...(anotherZone ? [{ id: "annex", locationId: "annex-location", name: "Net Café Annex", toeicPart: part, available: true }] : []),
          ] : [] }] } });
      case `/api/v1/map-locations/zone-${part}/practice-sets`:
        return Response.json({ data: placements });
      case "/api/v1/map-locations/annex-location/practice-sets":
        return Response.json({ data: [] });
      case "/api/v1/progress/me":
        return Response.json({ data: { lessons: progress, parts: [] } });
      case "/api/v1/map-locations/zone-5/practice-sets/placement-5/attempts":
        return startStatus === 201
          ? Response.json({ data: { id: "new-attempt" } }, { status: 201 })
          : Response.json({ error: { code: "NOT_FOUND", message: "Practice is no longer available." } }, { status: startStatus });
      default:
        return Response.json({ error: { message: "Unexpected request" } }, { status: 500 });
    }
  }));
  render(<MemoryRouter initialEntries={[`/learn/sectors/${part}${linkedLocation ? `?locationId=${linkedLocation}` : ""}`]}>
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
  const calls = renderSector([placedLesson], { startStatus: 404 });
  fireEvent.click(await screen.findByRole("button", { name: "Start" }));
  expect(await screen.findByText("Practice is no longer available.")).toBeTruthy();
  expect(calls.some((call) => call.startsWith("POST /api/v1/lessons"))).toBe(false);
});

it("refuses a withdrawn zone instead of falling back to generic lessons", async () => {
  const calls = renderSector([], { published: false });
  expect(await screen.findByText(/This sector is not available/)).toBeTruthy();
  expect(calls.some((call) => call.startsWith("GET /api/v1/lessons"))).toBe(false);
  expect(calls.some((call) => call.includes("/practice-sets"))).toBe(false);
});


it("shows the published Part 7 lesson with its prepared placement route", async () => {
  renderSector([], {
    part: 7,
    activities: () => Response.json({ data: [
      { lessonId: "lesson-7", placementId: "placement-7", title: "Part 7 single passage", kind: "question" },
    ] }),
  });

  expect(await screen.findByText("Part 7 single passage")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Prepare" }).getAttribute("href")).toBe("/learn/lessons/lesson-7?placementId=placement-7");
  expect(screen.queryByRole("button", { name: "Start" })).toBeNull();
});

it("keeps scoped practice visible and retries only activities after HTTP 503", async () => {
  const activities = vi.fn()
    .mockImplementationOnce(() => Response.json({
      error: { code: "PLACEMENT_UNAVAILABLE", message: "Training activities are temporarily unavailable." },
    }, { status: 503 }))
    .mockImplementationOnce(() => Response.json({ data: [
      { lessonId: "training-5", placementId: "training-placement", title: "Grammar lesson", kind: "teaching" },
      { lessonId: "lesson-5", placementId: "fallback-placement", title: "Duplicate practice", kind: "question" },
    ] }));
  const calls = renderSector([placedLesson], { activities });

  expect((await screen.findByRole("alert")).textContent).toContain("Training activities are temporarily unavailable.");
  expect(screen.getByText("Scoped grammar")).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Retry" }));

  expect(await screen.findByText("Grammar lesson")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Read" }).getAttribute("href")).toBe("/learn/lessons/training-5?placementId=training-placement");
  expect(screen.queryByRole("alert")).toBeNull();
  expect(screen.queryByText("Duplicate practice")).toBeNull();
  expect(activities).toHaveBeenCalledTimes(2);
  expect(calls.filter((call) => call === "GET /api/v1/map-locations/zone-5/practice-sets")).toHaveLength(1);
  fireEvent.click(screen.getByRole("button", { name: "Start" }));
  expect(await screen.findByText("Attempt opened")).toBeTruthy();
  expect(calls).toContain("POST /api/v1/map-locations/zone-5/practice-sets/placement-5/attempts");
});

it("distinguishes an activity outage from an empty sector", async () => {
  renderSector([], {
    activities: () => Response.json({
      error: { code: "PLACEMENT_UNAVAILABLE", message: "Training activities are temporarily unavailable." },
    }, { status: 503 }),
  });

  expect(await screen.findByRole("alert")).toBeTruthy();
  expect(screen.queryByText(/No practice sets are available/)).toBeNull();
  expect(screen.getByRole("button", { name: "Retry" })).toBeTruthy();
});


it("opens a Part with two published zones and scopes both requests when switching zones", async () => {
  const calls = renderSector([placedLesson], {
    anotherZone: true,
    activities: (locationId) => Response.json({ data: [
      { lessonId: locationId, placementId: `${locationId}-placement`,
        title: locationId === "zone-5" ? "Main zone question" : "Annex question", kind: "question" },
    ] }),
  });

  expect(await screen.findByText("Main zone question")).toBeTruthy();
  expect(screen.getByText("Scoped grammar")).toBeTruthy();
  fireEvent.click(screen.getByRole("link", { name: "Net Café Annex" }));

  expect(await screen.findByText("Annex question")).toBeTruthy();
  expect(screen.queryByText("Scoped grammar")).toBeNull();
  expect(screen.queryByText("Main zone question")).toBeNull();
  expect(calls).toContain("GET /api/v1/map-locations/annex-location/practice-sets");
  expect(calls).toContain("GET /api/v1/world/sectors/5/activities?locationId=annex-location");
  expect(calls.some((call) => call.includes("/training-zones/"))).toBe(false);
});

it("rejects a location outside the selected Part catalog", async () => {
  const calls = renderSector([placedLesson], { linkedLocation: "another-maps-zone" });

  expect(await screen.findByText(/This sector is not available/)).toBeTruthy();
  expect(calls.some((call) => call.includes("/practice-sets") || call.includes("/activities"))).toBe(false);
});


it("shows the sector total only when all activities are known", async () => {
  const activities = vi.fn()
    .mockImplementationOnce(() => Response.json({ error: { message: "Activities unavailable." } }, { status: 503 }))
    .mockImplementationOnce(() => Response.json({ data: [
      { lessonId: "question-5", placementId: "question-placement", title: "Placed Part 5 question", kind: "question" },
    ] }));
  renderSector([placedLesson], {
    activities, progress: [{ lessonId: placedLesson.id, submittedCount: 1, bestCorrectCount: 1, bestTotalCount: 1,
      lastSubmittedAttemptId: "submitted-5", activeAttemptId: null }],
  });

  expect(await screen.findByRole("alert")).toBeTruthy();
  expect(screen.getByText("Scoped grammar")).toBeTruthy();
  expect(screen.queryByText("1 / 1")).toBeNull();
  expect(screen.getByText("Unavailable", { exact: true })).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Retry" }));

  expect(await screen.findByText("1 / 2")).toBeTruthy();
  expect(screen.queryByText("Unavailable", { exact: true })).toBeNull();
});
