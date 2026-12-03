import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { WorldMap } from "./WorldMap";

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
            id: `zone-${part}`, name: `Zone ${part}`, toeicPart: part, available: false,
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
  expect(screen.getByText("Later Map")).toBeTruthy();
  expect(screen.getByText("Generic reading").closest("a")?.getAttribute("href")).toBe("/learn/lessons/generic-part-7");
  expect(calls).toContain("/api/v1/world/maps");
});
