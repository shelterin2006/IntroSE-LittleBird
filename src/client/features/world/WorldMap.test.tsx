import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { WorldMap } from "./WorldMap";
import { loadNightCity, type NightCityApi } from "./night-city";

vi.mock("../auth/auth-context", () => {
  const isCurrentSession = (generation: number) => generation === 1;
  return { useAuth: () => ({ sessionGeneration: 1, isCurrentSession }) };
});
vi.mock("../prototype/use-prototype-art", () => ({ usePrototypeArt: () => {} }));
vi.mock("./night-city", () => ({
  loadNightCity: vi.fn(() => Promise.reject(new Error("No game canvas in jsdom"))),
  speak: () => {},
}));

afterEach(() => {
  vi.unstubAllGlobals();
  sessionStorage.clear();
});

function CurrentPath() {
  const location = useLocation();
  return <output aria-label="current path">{location.pathname}{location.search}</output>;
}

function renderMap(path = "/learn/map") {
  return render(<MemoryRouter initialEntries={[path]}><Routes><Route path="*" element={<><WorldMap /><CurrentPath /></>} /></Routes></MemoryRouter>);
}

const emptyProgress = { lessons: [], parts: [], totalExp: 0, level: 1, levelName: "Rookie", levelMinExp: 0, nextLevelExp: 200, skills: [] };
const zonesOf = (prefix: string) => [1, 2, 3, 4, 5, 6, 7].map((part) => ({
  id: `${prefix}-${part}`, locationId: `${prefix}-location-${part}`, name: `${prefix} zone ${part}`, toeicPart: part, available: false,
}));

it("labels and links each building by the shown map's zone and lists locked maps without entry", async () => {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    calls.push(url);
    if (url === "/api/v1/progress/me") return Response.json({ data: emptyProgress });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [
        { id: "later-map", name: "Later Map", requiredLevel: 4, unlocked: false },
        { id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: zonesOf("nc") },
      ],
    } });
    throw new Error(`unexpected request ${url}`);
  }));

  renderMap();
  const part7 = await screen.findByRole("link", { name: /nc zone 7, Part 7/ });
  expect(part7.getAttribute("href")).toBe("/learn/sectors/7?locationId=nc-location-7");
  expect(part7.textContent).toContain("NO GIGS");
  expect(screen.getAllByRole("link", { name: /, Part \d / })).toHaveLength(7);
  const maps = screen.getByRole("navigation", { name: "World maps" });
  expect(within(maps).getByText("Your level: 1")).toBeTruthy();
  expect(within(maps).getByText("Requires Lv4")).toBeTruthy();
  expect(within(maps).queryByRole("button", { name: "Later Map" })).toBeNull();
  expect(within(maps).getByRole("button", { name: "Night City" }).getAttribute("aria-pressed")).toBe("true");
  expect(calls.some((url) => url.startsWith("/api/v1/lessons"))).toBe(false);
});

it("switches between unlocked maps without losing the learner's progress", async () => {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    calls.push(url);
    if (url === "/api/v1/progress/me") return Response.json({ data: { ...emptyProgress, level: 4, totalExp: 640 } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 4, maps: [
        { id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: zonesOf("nc") },
        { id: "subway-undercity", name: "Subway Undercity", requiredLevel: 4, unlocked: true, zones: zonesOf("su") },
        { id: "data-vaults", name: "Data Vaults", requiredLevel: 6, unlocked: false },
      ],
    } });
    throw new Error(`unexpected request ${url}`);
  }));

  renderMap();
  // The highest unlocked map is shown first.
  expect((await screen.findByRole("link", { name: /su zone 5, Part 5/ })).getAttribute("href")).toBe("/learn/sectors/5?locationId=su-location-5");
  fireEvent.click(screen.getByRole("button", { name: "Night City" }));
  expect((await screen.findByRole("link", { name: /nc zone 5, Part 5/ })).getAttribute("href")).toBe("/learn/sectors/5?locationId=nc-location-5");
  expect(screen.queryByRole("link", { name: /su zone/ })).toBeNull();
  expect(screen.getByRole("status", { name: "current path" }).textContent).toBe("/learn/map?map=night-city");
  expect(screen.getByText("Your level: 4")).toBeTruthy();
  // Progress and the world catalogue are read once; switching maps only changes what is shown.
  expect(calls.filter((url) => url === "/api/v1/progress/me")).toHaveLength(1);
  expect(calls.filter((url) => url === "/api/v1/world/maps")).toHaveLength(1);
});

it("sends the Sim Room door to Words and training doors to the shown map's zone of that Part", async () => {
  let city: NightCityApi | undefined;
  vi.mocked(loadNightCity).mockReturnValueOnce(Promise.resolve());
  vi.stubGlobal("startNightCity", vi.fn((_container: HTMLElement, api: NightCityApi) => {
    city = api;
    return { pause: vi.fn(), resume: vi.fn(), destroy: vi.fn() };
  }));
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/v1/progress/me") return Response.json({ data: emptyProgress });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: zonesOf("nc").filter((zone) => zone.toeicPart !== 7) }],
    } });
    throw new Error(`unexpected request ${url}`);
  }));

  renderMap();
  await screen.findByRole("link", { name: /nc zone 6, Part 6/ });
  await waitFor(() => expect(city).toBeDefined());
  const path = () => screen.getByRole("status", { name: "current path" }).textContent;
  expect(city!.doorLabel({ name: "Corpo Plaza", kind: "corp", part: 6 })).toBe("Enter nc zone 6");
  expect(city!.doorLabel({ name: "Media Tower", kind: "media", part: 7 })).toBe("Part 7 is unavailable");
  act(() => city!.sectorAction("Media Tower", { name: "Media Tower", kind: "media", part: 7 }));
  expect(path()).toBe("/learn/map");
  expect(await screen.findByText("Part 7 training is not available on this map.")).toBeTruthy();
  act(() => city!.sectorAction("Corpo Plaza", { name: "Corpo Plaza", kind: "corp", part: 6 }));
  expect(path()).toBe("/learn/sectors/6?locationId=nc-location-6");
  act(() => city!.sectorAction("Sim Room", { name: "Sim Room", kind: "simroom" }));
  expect(path()).toBe("/vocabulary");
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
  expect(await screen.findByRole("link", { name: /Zone 7, Part 7/ })).toBeTruthy();
  expect(screen.getByRole("button", { name: "Night City" })).toBeTruthy();
  expect(await screen.findByText(/Some gig lists could not be loaded/)).toBeTruthy();
  expect(screen.queryByText("No gigs published")).toBeNull();
  expect(screen.queryByText("Ask a content operator to publish lessons.")).toBeNull();
  expect(screen.getByRole("link", { name: /Zone 1, Part 1/ }).textContent).toContain("GIGS ?");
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
  expect(await screen.findByRole("button", { name: "Night City" })).toBeTruthy();
  expect(screen.queryByRole("link", { name: /, Part 7/ })).toBeNull();
  expect(screen.getAllByRole("link", { name: /Zone \d, Part \d/ })).toHaveLength(6);
});

it("opens the exact training zone for a recommended gig when the Part has several zones", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/v1/progress/me") return Response.json({ data: { lessons: [], parts: [] } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: [
        { id: "main", locationId: "main-5", name: "Net Café", toeicPart: 5, available: true },
        { id: "annex", locationId: "annex-5", name: "Net Café Annex", toeicPart: 5, available: true },
      ] }],
    } });
    if (url.startsWith("/api/v1/world/sectors/5/activities?")) return Response.json({ data: [] });
    if (url === "/api/v1/map-locations/main-5/practice-sets") return Response.json({ data: [] });
    if (url === "/api/v1/map-locations/annex-5/practice-sets") {
      return Response.json({ data: [{ id: "grammar", title: "Annex grammar", toeicPart: 5 }] });
    }
    throw new Error(`unexpected request ${url}`);
  }));
  render(<MemoryRouter><WorldMap /></MemoryRouter>);
  const recommendation = await screen.findByRole("link", { name: "Go to Net Café Annex" });
  expect(recommendation.getAttribute("href")).toBe("/learn/sectors/5?locationId=annex-5");
});

it("counts lessons placed in a zone as its gigs", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/v1/progress/me") return Response.json({ data: {
      ...emptyProgress, lessons: [{ lessonId: "ets-p1", submittedCount: 1, activeAttemptId: null }],
    } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true,
        zones: zonesOf("nc").map((zone) => ({ ...zone, available: zone.toeicPart === 1 })) }],
    } });
    if (url === "/api/v1/world/sectors/1/activities?locationId=nc-location-1") return Response.json({ data: [
      { lessonId: "ets-p1", placementId: "placement-1", title: "ETS Part 1", kind: "question" },
      { lessonId: "ets-p1b", placementId: "placement-2", title: "ETS Part 1 B", kind: "question" },
      { lessonId: "unplaced", title: "Unplaced", kind: "question" },
    ] });
    if (url === "/api/v1/map-locations/nc-location-1/practice-sets") return Response.json({ data: [] });
    throw new Error(`unexpected request ${url}`);
  }));
  render(<MemoryRouter><WorldMap /></MemoryRouter>);
  await waitFor(() => expect(screen.getByRole("link", { name: /nc zone 1, Part 1/ }).textContent).toContain("1/2"));
  expect(screen.getByRole("link", { name: "Go to nc zone 1" }).getAttribute("href")).toBe("/learn/sectors/1?locationId=nc-location-1");
});

it("pauses the walkable map for Birdie and resumes it after either close control", async () => {
  const world = { pause: vi.fn(), resume: vi.fn(), destroy: vi.fn() };
  let city: NightCityApi | undefined;
  let resolveCity!: () => void;
  vi.mocked(loadNightCity).mockReturnValueOnce(new Promise<void>((resolve) => { resolveCity = resolve; }));
  vi.stubGlobal("startNightCity", vi.fn((_container: HTMLElement, api: NightCityApi) => {
    city = api;
    return world;
  }));
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/birdie/availability") return Response.json({ data: { available: true } });
    throw new Error(`unexpected request ${url}`);
  }));
  // jsdom does not implement the two native dialog methods.
  const dialogPrototype = HTMLDialogElement.prototype;
  const showModal = Object.getOwnPropertyDescriptor(dialogPrototype, "showModal");
  const close = Object.getOwnPropertyDescriptor(dialogPrototype, "close");
  Object.defineProperties(dialogPrototype, {
    showModal: { configurable: true, value(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value(this: HTMLDialogElement) { this.open = false; } },
  });
  try {
    const { unmount } = render(<MemoryRouter><WorldMap /></MemoryRouter>);
    fireEvent.click(screen.getByRole("button", { name: "Ask Birdie" }));
    let dialog = screen.getByRole("dialog", { name: "Chat with Birdie" });
    await act(async () => resolveCity());
    expect(world.pause).toHaveBeenCalledTimes(1);
    const textbox = within(dialog).getByRole("textbox") as HTMLTextAreaElement;
    await waitFor(() => expect(textbox.disabled).toBe(false));
    fireEvent.change(textbox, { target: { value: "A private draft" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(world.resume).toHaveBeenCalledTimes(1);

    await act(async () => city?.birdie({ talk: vi.fn() }));
    dialog = screen.getByRole("dialog", { name: "Chat with Birdie" });
    expect(world.pause).toHaveBeenCalledTimes(2);
    expect((within(dialog).getByRole("textbox") as HTMLTextAreaElement).value).toBe("");
    fireEvent.keyDown(within(dialog).getByRole("textbox"), { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(world.resume).toHaveBeenCalledTimes(2);
    unmount();
    expect(world.destroy).toHaveBeenCalledOnce();
  } finally {
    if (showModal) Object.defineProperty(dialogPrototype, "showModal", showModal);
    else Reflect.deleteProperty(dialogPrototype, "showModal");
    if (close) Object.defineProperty(dialogPrototype, "close", close);
    else Reflect.deleteProperty(dialogPrototype, "close");
  }
});

it("restores the entered building position when returning to the map", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/v1/progress/me") return Response.json({ data: emptyProgress });
    if (url === "/api/v1/world/maps") return Response.json({ data: { level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: zonesOf("nc") }] } });
    if (url.startsWith("/api/v1/zones/")) return Response.json({ data: [] });
    if (url.startsWith("/api/v1/practice-sets?")) return Response.json({ data: [] });
    throw new Error(`unexpected ${url}`);
  }));
  let city: NightCityApi | undefined;
  vi.stubGlobal("startNightCity", vi.fn((_container: HTMLElement, api: NightCityApi) => {
    city = api;
    return { pause: vi.fn(), resume: vi.fn(), destroy: vi.fn() };
  }));

  vi.mocked(loadNightCity).mockResolvedValueOnce(undefined);
  const first = renderMap();
  await waitFor(() => expect(city).toBeDefined());
  await waitFor(() => expect(screen.getByRole("link", { name: /nc zone 3/i })).toBeTruthy());
  expect(city!.spawnAt).toBeUndefined();

  // Enter Dispatch Hub via Phaser door with exact player position
  act(() => city!.sectorAction("Dispatch Hub", { name: "Dispatch Hub", kind: "hub", part: 3 }, [112, 194]));
  first.unmount();

  // Returning to the map passes the saved building + position to startNightCity
  city = undefined;
  vi.mocked(loadNightCity).mockResolvedValueOnce(undefined);
  const second = renderMap();
  await waitFor(() => expect(city).toBeDefined());
  expect(city!.spawnAt).toEqual({ kind: "hub", part: 3, at: [112, 194] });

  // Clicking NEXUS Tower tag saves the tower door for the next return
  fireEvent.click(screen.getByRole("link", { name: "NEXUS Tower, diagnostic scan" }));
  second.unmount();

  city = undefined;
  vi.mocked(loadNightCity).mockResolvedValueOnce(undefined);
  const third = renderMap();
  await waitFor(() => expect(city).toBeDefined());
  expect(city!.spawnAt).toEqual({ kind: "tower" });

  // Loading screen stays visible until Phaser invokes onReady()
  expect(screen.getByText("Loading Night City…")).toBeTruthy();
  act(() => city!.onReady?.());
  await waitFor(() => expect(screen.queryByText("Loading Night City…")).toBeNull());
  third.unmount();
});
