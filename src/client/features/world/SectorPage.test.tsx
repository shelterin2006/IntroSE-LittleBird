import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { SectorPage } from "./SectorPage";
import type { LessonProgress, PartProgress } from "./progress-api";

vi.mock("../prototype/use-prototype-art", () => ({ usePrototypeArt: () => {} }));

afterEach(() => vi.unstubAllGlobals());

function renderSector(placements: unknown[], {
  published = true, part = 5, anotherZone = false, linkedLocation, progress = [], parts = [],
  activities = (_locationId: string) => Response.json({ data: [] }),
  practice = () => Response.json({ data: placements }),
}: { published?: boolean; part?: number; anotherZone?: boolean; linkedLocation?: string;
  activities?: (locationId: string) => Response; practice?: () => Response; progress?: LessonProgress[]; parts?: PartProgress[] } = {}) {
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
        return practice();
      case "/api/v1/map-locations/annex-location/practice-sets":
        return Response.json({ data: [] });
      case "/api/v1/progress/me":
        return Response.json({ data: { lessons: progress, parts } });
      default:
        return Response.json({ error: { message: "Unexpected request" } }, { status: 500 });
    }
  }));
  render(<MemoryRouter initialEntries={[`/learn/sectors/${part}${linkedLocation ? `?locationId=${linkedLocation}` : ""}`]}>
    <Routes>
      <Route path="/learn/sectors/:part" element={<SectorPage />} />
      <Route path="/learn/practice-sets/:locationId/:practicePlacementId" element={<p>Practice briefing</p>} />
    </Routes>
  </MemoryRouter>);
  return calls;
}

const placedLesson = { id: "lesson-5", placementId: "placement-5", title: "Scoped grammar", toeicPart: 5 };

it("opens the scoped briefing instead of creating an attempt from the sector", async () => {
  const calls = renderSector([placedLesson]);
  const start = await screen.findByRole("link", { name: "Start" });
  expect(start.getAttribute("href")).toBe("/learn/practice-sets/zone-5/placement-5");
  fireEvent.click(start);
  expect(await screen.findByText("Practice briefing")).toBeTruthy();
  expect(calls.some((call) => call.startsWith("POST"))).toBe(false);
});

it("keeps an empty practice zone empty", async () => {
  const calls = renderSector([]);
  expect(await screen.findByText("Net Café is open. No practice sets are available here right now.")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Back to sectors" }).getAttribute("href")).toBe("/learn/map?map=night-city");
  expect(screen.queryByText(/Clear every gig here/)).toBeNull();
  expect(screen.queryByText(/finish a gig here/)).toBeNull();
  expect(calls.some((call) => call.startsWith("GET /api/v1/lessons"))).toBe(false);
});

it("keeps published unplaced lessons separate from a zone's generated practice and gig count", async () => {
  renderSector([placedLesson], {
    activities: () => Response.json({ data: [
      { lessonId: "legacy-5", title: "Published sentence completion", kind: "question" },
    ] }),
  });
  const legacy = await screen.findByRole("link", { name: "Published sentence completion" });
  expect(legacy.getAttribute("href")).toBe("/learn/lessons/legacy-5");
  expect(legacy.closest("section")?.getAttribute("aria-labelledby")).toBe("other-part-lessons");
  expect(await screen.findByText("0 / 1")).toBeTruthy();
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
  expect(screen.getByRole("link", { name: "Start" }).getAttribute("href")).toBe("/learn/practice-sets/zone-5/placement-5");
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
  fireEvent.click(screen.getByRole("link", { name: "Night City · Net Café Annex" }));

  expect(await screen.findByText("Annex question")).toBeTruthy();
  expect(screen.getByRole("heading", { name: "Net Café Annex" })).toBeTruthy();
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

it("keeps ordinary published lessons reachable when the practice list fails, then retries only practice", async () => {
  const practice = vi.fn()
    .mockImplementationOnce(() => Response.json({ error: { message: "Practice temporarily unavailable." } }, { status: 503 }))
    .mockImplementationOnce(() => Response.json({ data: [placedLesson] }));
  const activities = vi.fn(() => Response.json({ data: [
    { lessonId: "legacy-5", title: "Published sentence completion", kind: "question" },
    { lessonId: "placed-5", title: "Placed grammar question", placementId: "placed-grammar", kind: "question" },
  ] }));
  const calls = renderSector([], { practice, activities });

  expect(await screen.findByRole("link", { name: "Published sentence completion" })).toBeTruthy();
  expect(screen.getByRole("link", { name: "Prepare" }).getAttribute("href")).toBe("/learn/lessons/placed-5?placementId=placed-grammar");
  expect(screen.getByRole("alert").textContent).toContain("Practice temporarily unavailable");
  expect(screen.queryByText("0 / 1")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Retry practice" }));
  expect(await screen.findByText("Scoped grammar")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Published sentence completion" })).toBeTruthy();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(practice).toHaveBeenCalledTimes(2);
  expect(activities).toHaveBeenCalledTimes(1);
  expect(calls.filter((call) => call === "GET /api/v1/progress/me")).toHaveLength(1);
});

it("shows an installed chip even without an accuracy value", async () => {
  renderSector([placedLesson], {
    parts: [{ toeicPart: 5, skill: "reading", attemptCount: 0, totalCount: 0, correctCount: 0, accuracy: null, chipInstalled: true }],
  });
  expect(await screen.findByText("Installed")).toBeTruthy();
  expect(screen.getByText("no data yet")).toBeTruthy();
  expect(await screen.findByRole("link", { name: "Start" })).toBeTruthy();
});
