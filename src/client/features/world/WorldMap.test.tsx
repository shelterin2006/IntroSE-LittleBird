import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { WorldMap } from "./WorldMap";

vi.mock("../auth/auth-context", () => {
  const isCurrentSession = (generation: number) => generation === 1;
  return { useAuth: () => ({ sessionGeneration: 1, isCurrentSession }) };
});
vi.mock("../prototype/use-prototype-art", () => ({ usePrototypeArt: () => {} }));
vi.mock("./night-city", () => ({
  loadNightCity: () => Promise.reject(new Error("No game canvas in jsdom")),
  speak: () => {},
}));

afterEach(() => vi.unstubAllGlobals());

it("shows server-authorized maps and does not advertise an unplaced generic lesson as a zone gig", async () => {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    calls.push(url);
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [{
      id: "generic-part-7", title: "Generic reading", description: "", toeicPart: 7,
      skill: "reading", version: 1,
    }], meta: { page: 1, pageSize: 100, total: 1 } });
    if (url === "/api/v1/progress/me") return Response.json({ data: {
      lessons: [], parts: [], totalExp: 0, level: 1, levelName: "Rookie",
      levelMinExp: 0, nextLevelExp: 200, skills: [],
    } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [
        { id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true,
          zones: [1, 2, 3, 4, 5, 6, 7].map((part) => ({
            id: `zone-${part}`, locationId: `location-${part}`, name: `Zone ${part}`, toeicPart: part, available: false,
          })) },
        { id: "later-map", name: "Later Map", requiredLevel: 2, unlocked: false },
      ],
    } });
    throw new Error(`unexpected request ${url}`);
  }));

  render(<MemoryRouter><WorldMap /></MemoryRouter>);
  const mediaTower = await screen.findByRole("link", { name: /Media Tower, Part 7/ });
  expect(mediaTower.getAttribute("href")).toBe("/learn/sectors/7");
  expect(mediaTower.textContent).toContain("NO GIGS");
  const sectorList = screen.getByRole("navigation", { name: "Night City sectors" });
  expect(sectorList.querySelectorAll("a")).toHaveLength(7);
  expect(sectorList.querySelector('a[href="/learn/sectors/7"]')).toBeTruthy();
  expect(screen.getByText("Your level: 1")).toBeTruthy();
  expect(screen.getByText("Locked · Requires Lv2")).toBeTruthy();
  expect(screen.getByText("Later Map")).toBeTruthy();
  expect(screen.getByText("Generic reading").closest("a")?.getAttribute("href")).toBe("/learn/lessons/generic-part-7");
  expect(calls).toContain("/api/v1/world/maps");
});

it("keeps every published sector enterable when one optional gig list fails", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") return Response.json({ data: {
      lessons: [], parts: [], totalExp: 0, level: 1, levelName: "Rookie", levelMinExp: 0, nextLevelExp: 200, skills: [],
    } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true,
        zones: [1, 2, 3, 4, 5, 6, 7].map((part) => ({
          id: `zone-${part}`, locationId: `location-${part}`, name: `Zone ${part}`, toeicPart: part, available: part === 1,
        })) }],
    } });
    if (url === "/api/v1/map-locations/location-1/practice-sets") return Response.json({
      error: { code: "WORLD_UNAVAILABLE", message: "Practice is temporarily unavailable." },
    }, { status: 503 });
    throw new Error(`unexpected request ${url}`);
  }));
  render(<MemoryRouter><WorldMap /></MemoryRouter>);
  expect(await screen.findByRole("link", { name: /Media Tower, Part 7/ })).toBeTruthy();
  expect(screen.getByText("Night City")).toBeTruthy();
  expect(await screen.findByText(/Some gig lists could not be loaded/)).toBeTruthy();
  expect(screen.queryByText("No gigs published")).toBeNull();
  expect(screen.queryByText("Ask a content operator to publish lessons.")).toBeNull();
  expect(screen.getByRole("link", { name: /Night Market, Part 1/ }).textContent).toContain("GIGS ?");
});

it("does not link to a zone absent from the published world catalogue", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") return Response.json({ data: {
      lessons: [], parts: [], totalExp: 0, level: 1, levelName: "Rookie", levelMinExp: 0, nextLevelExp: 200, skills: [],
    } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true,
        zones: [1, 2, 3, 4, 5, 6].map((part) => ({
          id: `zone-${part}`, locationId: `location-${part}`, name: `Zone ${part}`, toeicPart: part, available: false,
        })) }],
    } });
    throw new Error(`unexpected request ${url}`);
  }));
  render(<MemoryRouter><WorldMap /></MemoryRouter>);
  expect(await screen.findByText("Night City")).toBeTruthy();
  expect(screen.queryByRole("link", { name: /Media Tower, Part 7/ })).toBeNull();
  expect(screen.getByRole("navigation", { name: "Night City sectors" }).querySelectorAll("a")).toHaveLength(6);
});

it("opens the exact training zone for a recommended gig when the Part has several zones", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [] });
    if (url === "/api/v1/progress/me") return Response.json({ data: { lessons: [], parts: [] } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: [
        { id: "main", locationId: "main-5", name: "Net Café", toeicPart: 5, available: true },
        { id: "annex", locationId: "annex-5", name: "Net Café Annex", toeicPart: 5, available: true },
      ] }],
    } });
    if (url === "/api/v1/map-locations/main-5/practice-sets") return Response.json({ data: [] });
    if (url === "/api/v1/map-locations/annex-5/practice-sets") {
      return Response.json({ data: [{ id: "grammar", title: "Annex grammar", toeicPart: 5 }] });
    }
    throw new Error(`unexpected request ${url}`);
  }));
  render(<MemoryRouter><WorldMap /></MemoryRouter>);
  const recommendation = await screen.findByRole("link", { name: "Go to Net Café" });
  expect(recommendation.getAttribute("href")).toBe("/learn/sectors/5?locationId=annex-5");
});
