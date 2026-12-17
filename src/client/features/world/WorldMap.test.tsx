import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { WorldMap } from "./WorldMap";
import { MAP_DEFINITIONS } from "./maps/registry";
import { startWorldGame, type WorldEngineApi } from "./engine/WorldGameEngine";

vi.mock("../auth/auth-context", () => {
  const isCurrentSession = (generation: number) => generation === 1;
  return { useAuth: () => ({ sessionGeneration: 1, isCurrentSession }) };
});
vi.mock("./engine/WorldGameEngine", () => ({
  startWorldGame: vi.fn(() => {
    throw new Error("No game canvas in jsdom");
  }),
  speak: () => {},
}));

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
  sessionStorage.clear();
});

function buildServerMaps(unlockedUpTo: number) {
  return MAP_DEFINITIONS.map((def) => ({
    id: def.id,
    name: def.name,
    requiredLevel: def.requiredLevel,
    unlocked: def.requiredLevel <= unlockedUpTo,
    ...(def.requiredLevel <= unlockedUpTo
      ? {
          zones: def.zones.map((z) => ({
            id: z.slug,
            locationId: `${def.id}-loc-${z.part}`,
            name: z.title,
            toeicPart: z.part,
            available: true,
          })),
        }
      : {}),
  }));
}

function LocationProbe() {
  const loc = useLocation();
  return <div data-testid="location-probe">{loc.pathname}</div>;
}

function renderWorldRoute(initialEntry = "/learn/map") {
  return render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <LocationProbe />
      <Routes>
        <Route path="/learn/map" element={<WorldMap />} />
        <Route path="/learn/map/:mapId" element={<WorldMap />} />
        <Route path="/learn/sectors/:part" element={<p>Sector destination</p>} />
        <Route path="/learn/diagnosis" element={<p>Diagnosis destination</p>} />
        <Route path="/learn/lessons/:lessonId" element={<p>Lesson destination</p>} />
      </Routes>
    </MemoryRouter>,
  );
}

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
  // Buildings are entered from their tags on the map; no sector list covers the street.
  expect(screen.queryByRole("navigation", { name: "Night City sectors" })).toBeNull();
  expect(screen.getAllByRole("link", { name: /, Part [1-7] / })).toHaveLength(7);
  // The Sim Room door (AFTERLIFE) opens the Words notebook.
  expect(screen.getByRole("link", { name: "Sim Room, Words practice" }).getAttribute("href")).toBe("/vocabulary");
  expect(screen.getByText("Your level: 1")).toBeTruthy();
  expect(screen.getByText("Locked · Requires Lv2")).toBeTruthy();
  expect(screen.getByText("Later Map")).toBeTruthy();
  expect(screen.getByRole("link", { name: "Enter NEXUS Tower" }).getAttribute("href")).toBe("/learn/tower");
  expect(screen.queryByText("Generic reading")).toBeNull();
  expect(screen.getByRole("link", { name: "Hero sheet" }).getAttribute("href")).toBe("/learn/profile");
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
    if (url === "/api/v1/world/maps/night-city/gigs") return Response.json({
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
  expect(screen.getAllByRole("link", { name: /, Part [1-7] / })).toHaveLength(6);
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
    if (url === "/api/v1/world/maps/night-city/gigs") {
      return Response.json({ data: [{ locationId: "annex-5", lessonId: "grammar", placementId: "p-5", title: "Annex grammar", toeicPart: 5, kind: "practice" }] });
    }
    throw new Error(`unexpected request ${url}`);
  }));
  render(<MemoryRouter><WorldMap /></MemoryRouter>);
  const recommendation = await screen.findByRole("link", { name: "Go to Net Café" });
  expect(recommendation.getAttribute("href")).toBe("/learn/sectors/5?locationId=annex-5");
});

it("pauses the walkable map for Birdie and resumes it after either close control", async () => {
  const world = { pause: vi.fn(), resume: vi.fn(), destroy: vi.fn() };
  let city: WorldEngineApi | undefined;
  vi.mocked(startWorldGame).mockImplementationOnce((_container, _map, api) => {
    city = api;
    return world;
  });
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/birdie/availability") return Response.json({ data: { available: true, knowledgeAvailable: true } });
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") return Response.json({ data: {
      lessons: [], parts: [], totalExp: 0, level: 1, levelName: "New Arrival", levelMinExp: 0, nextLevelExp: 200, skills: [],
    } });
    if (url === "/api/v1/world/maps") return Response.json({ data: {
      level: 1, maps: [{ id: "night-city", name: "Night City", requiredLevel: 1, unlocked: true, zones: [] }],
    } });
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
    await waitFor(() => expect(world.pause).toHaveBeenCalledTimes(1));
    const textbox = within(dialog).getByRole("textbox") as HTMLTextAreaElement;
    await waitFor(() => expect(textbox.disabled).toBe(false));
    fireEvent.change(textbox, { target: { value: "A private draft" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(world.resume).toHaveBeenCalledTimes(1);

    await act(async () => city?.birdie?.({ talk: vi.fn() }));
    dialog = screen.getByRole("dialog", { name: "Chat with Birdie" });
    expect(world.pause).toHaveBeenCalledTimes(2);
    expect((within(dialog).getByRole("textbox") as HTMLTextAreaElement).value).toBe("");
    fireEvent.keyDown(within(dialog).getByRole("textbox"), { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(world.resume).toHaveBeenCalledTimes(2);
    fireEvent.click(screen.getByRole("button", { name: /^Ask Birdie/ }));
    fireEvent.click(screen.getByRole("dialog", { name: "Chat with Birdie" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(world.resume).toHaveBeenCalledTimes(3);
    unmount();
    expect(world.destroy).toHaveBeenCalledOnce();
  } finally {
    if (showModal) Object.defineProperty(dialogPrototype, "showModal", showModal);
    else Reflect.deleteProperty(dialogPrototype, "showModal");
    if (close) Object.defineProperty(dialogPrototype, "close", close);
    else Reflect.deleteProperty(dialogPrototype, "close");
  }
});

it("scopes gigs, zone badges, Next Gig, and Rook's report to Lv 2 Neon Docks without Other lessons", async () => {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    calls.push(url);
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/neon-docks/gigs") {
      return Response.json({
        data: [
          {
            locationId: "neon-docks-loc-1",
            lessonId: "nd-p1-lesson",
            placementId: "nd-p1-place",
            title: "Pier Watch Briefing",
            toeicPart: 1,
            kind: "question",
          },
          {
            locationId: "neon-docks-loc-5",
            lessonId: "nd-p5-practice",
            placementId: "nd-p5-place",
            title: "Customs Grammar Set",
            toeicPart: 5,
            kind: "practice",
          },
        ],
      });
    }
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map/neon-docks");

  const pierWatchTag = await screen.findByRole("link", { name: /Pier Watch, Part 1/ });
  expect(pierWatchTag.textContent).toContain("0/1");
  expect(pierWatchTag.textContent).not.toContain("NO GIGS");
  expect(pierWatchTag.getAttribute("href")).toBe("/learn/sectors/1?mapId=neon-docks&locationId=neon-docks-loc-1");

  const customsDeskTag = screen.getByRole("link", { name: /Customs Desk, Part 5/ });
  expect(customsDeskTag.textContent).toContain("0/1");
  expect(customsDeskTag.textContent).not.toContain("NO GIGS");

  expect(screen.getByText("Scoped to Neon Docks")).toBeTruthy();
  const report = screen.getByText("Scoped to Neon Docks").closest(".card")!;
  expect(report.textContent).toContain("0");
  expect(report.textContent).toContain("/ 2");

  const nextGigBtn = screen.getByRole("link", { name: "Go to Pier Watch" });
  expect(nextGigBtn.getAttribute("href")).toBe("/learn/sectors/1?mapId=neon-docks&locationId=neon-docks-loc-1");
  expect(screen.getByRole("heading", { name: "Pier Watch Briefing" })).toBeTruthy();
  expect(screen.queryByRole("heading", { name: "Other lessons" })).toBeNull();
  expect(calls).toContain("/api/v1/world/maps/neon-docks/gigs");
  expect(calls.some((c) => c.startsWith("/api/v1/lessons"))).toBe(false);
});

it("drops stale Night City gigs when rapidly switching to Neon Docks (abort race)", async () => {
  let resolveNightCityGigs!: (res: Response) => void;
  let nightCitySignal: AbortSignal | null | undefined;
  const nightCityGigsPromise = new Promise<Response>((resolve) => {
    resolveNightCityGigs = resolve;
  });

  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    if (url.startsWith("/api/v1/lessons?")) {
      return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    }
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") {
      nightCitySignal = init?.signal;
      return nightCityGigsPromise;
    }
    if (url === "/api/v1/world/maps/neon-docks/gigs") {
      return Response.json({
        data: [
          {
            locationId: "neon-docks-loc-1",
            lessonId: "nd-fast-gig",
            placementId: "nd-fast-place",
            title: "Harbor Fast Gig",
            toeicPart: 1,
            kind: "practice",
          },
        ],
      });
    }
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map/night-city");
  await waitFor(() => expect(nightCitySignal).toBeDefined());
  expect(nightCitySignal?.aborted).toBe(false);

  fireEvent.click(await screen.findByRole("link", { name: /^Neon Docks/ }));

  expect(await screen.findByRole("heading", { name: "Harbor Fast Gig" })).toBeTruthy();
  expect(screen.getByText("Scoped to Neon Docks")).toBeTruthy();
  expect(nightCitySignal?.aborted).toBe(true);

  await act(async () => {
    resolveNightCityGigs(
      Response.json({
        data: [
          {
            locationId: "night-city-loc-2",
            lessonId: "stale-nc-gig",
            placementId: "stale-nc-place",
            title: "Stale Downtown Gig",
            toeicPart: 2,
            kind: "question",
          },
        ],
      }),
    );
  });

  expect(screen.getByRole("heading", { name: "Harbor Fast Gig" })).toBeTruthy();
  expect(screen.queryByRole("heading", { name: "Stale Downtown Gig" })).toBeNull();
  expect(screen.getByText("Scoped to Neon Docks")).toBeTruthy();
});

it("fails closed on locked direct map route without mounting Phaser or fetching gigs", async () => {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    calls.push(url);
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 100,
          level: 1,
          levelName: "New Arrival",
          levelMinExp: 0,
          nextLevelExp: 200,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 1, maps: buildServerMaps(1) } });
    }
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map/nexus-citadel");

  expect(await screen.findByText(/NEXUS LOCK · LV 10 REQUIRED/)).toBeTruthy();
  expect(screen.getByText(/100 \/ 7,?500/)).toBeTruthy();
  expect(screen.getByRole("progressbar")).toBeTruthy();
  expect(screen.getByRole("link", { name: /Return to Night City/i }).getAttribute("href")).toBe("/learn/map/night-city");
  expect(calls.some((c) => c.includes("/gigs"))).toBe(false);
  expect(vi.mocked(startWorldGame)).not.toHaveBeenCalled();
});

it("renders an error banner with link to /learn/map for unknown map routes", async () => {
  const calls: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    calls.push(url);
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 1, maps: buildServerMaps(1) } });
    }
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map/unknown-map");

  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toMatch(/unknown-map|not found|Unknown/i);
  expect(within(alert).getByRole("link", { name: /Night City|map/i }).getAttribute("href")).toBe("/learn/map");
  expect(calls.some((c) => c.includes("/gigs"))).toBe(false);
  expect(vi.mocked(startWorldGame)).not.toHaveBeenCalled();
});

it("opens 3D World Atlas modal listing all 10 maps, navigates on unlocked map, and shows lock toast without navigating on locked map", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") return Response.json({ data: [] });
    if (url === "/api/v1/world/maps/neon-docks/gigs") return Response.json({ data: [] });
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map");
  const atlasBtn = await screen.findByRole("button", { name: /World Atlas/i });
  fireEvent.click(atlasBtn);

  const dialog = screen.getByRole("dialog", { name: /World Atlas/i });
  for (const def of MAP_DEFINITIONS) {
    expect(within(dialog).getByRole("heading", { name: def.name })).toBeTruthy();
  }

  // Spin carousel to Lv 3 Iron Foundry (locked) via rail chip and click locked CTA -> lock toast, no navigation
  fireEvent.click(within(dialog).getByRole("button", { name: /LV 3.*Iron Foundry/i }));
  const lockedCta = within(dialog).getByRole("button", { name: /NEXUS LOCK · LV 3 REQUIRED/i });
  fireEvent.click(lockedCta);

  expect(
    await screen.findByText("NEXUS LOCK · Iron Foundry opens at Lv 3. You are Lv 2 (320 / 500 EXP)."),
  ).toBeTruthy();
  expect(screen.getByTestId("location-probe").textContent).toBe("/learn/map");

  // Spin back to Lv 2 Neon Docks and enter district -> navigates to /learn/map/neon-docks and closes modal
  fireEvent.click(within(dialog).getByRole("button", { name: /LV 2.*Neon Docks/i }));
  fireEvent.click(within(dialog).getByRole("button", { name: /ENTER DISTRICT/i }));

  await waitFor(() => expect(screen.getByTestId("location-probe").textContent).toBe("/learn/map/neon-docks"));
  expect(screen.queryByRole("dialog", { name: /World Atlas/i })).toBeNull();
});

it("triggers lock toast on locked sidebar map click, supports spin arrows & Escape in Atlas, and guards sessionStorage active map", async () => {
  sessionStorage.setItem("littlebird:active-map", "iron-foundry");
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 220,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") return Response.json({ data: [] });
    if (url === "/api/v1/world/maps/neon-docks/gigs") return Response.json({ data: [] });
    throw new Error(`unexpected request ${url}`);
  }));

  // Locked stored map in sessionStorage must fall back to night-city
  const first = renderWorldRoute("/learn/map");
  expect(await screen.findByRole("heading", { name: "Night City training map" })).toBeTruthy();
  expect(sessionStorage.getItem("littlebird:active-map")).toBe("night-city");

  // Clicking a locked map in the sidebar shows exact lock toast without navigating
  const lockedSidebarBtn = screen.getByRole("button", { name: /Iron Foundry.*Locked · Requires Lv3/i });
  fireEvent.click(lockedSidebarBtn);
  expect(
    await screen.findByText("NEXUS LOCK · Iron Foundry opens at Lv 3. You are Lv 2 (220 / 500 EXP)."),
  ).toBeTruthy();
  expect(screen.getByTestId("location-probe").textContent).toBe("/learn/map");

  // Open World Atlas, spin right with arrow button, close with Escape
  fireEvent.click(screen.getByRole("button", { name: /World Atlas/i }));
  const dialog = screen.getByRole("dialog", { name: /World Atlas/i });
  fireEvent.click(within(dialog).getByRole("button", { name: "Spin right" }));
  expect(within(dialog).getByText(/CARD 02 \/ 10 · NEON DOCKS/)).toBeTruthy();
  fireEvent.keyDown(window, { key: "Escape" });
  expect(screen.queryByRole("dialog", { name: /World Atlas/i })).toBeNull();
  first.unmount();

  // Unlocked stored map in sessionStorage is restored on /learn/map
  sessionStorage.setItem("littlebird:active-map", "neon-docks");
  renderWorldRoute("/learn/map");
  expect(await screen.findByRole("heading", { name: "Neon Docks training map" })).toBeTruthy();
});

it("mounts Phaser WorldGameEngine with active Lv 2 Neon Docks map definition, dynamic Rook, and scoped zoneAction", async () => {
  const worldInstance = { pause: vi.fn(), resume: vi.fn(), destroy: vi.fn() };
  let capturedMapId: string | undefined;
  let capturedApi: WorldEngineApi | undefined;
  vi.mocked(startWorldGame).mockImplementationOnce((_container, mapDef, api) => {
    capturedMapId = mapDef.id;
    capturedApi = api;
    return worldInstance;
  });

  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [{ toeicPart: 5, skill: "reading", attemptCount: 1, totalCount: 4, correctCount: 1, accuracy: 25 }],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/neon-docks/gigs") {
      return Response.json({
        data: [
          {
            locationId: "neon-docks-loc-1",
            lessonId: "nd-p1-lesson",
            placementId: "nd-p1-place",
            title: "Pier Watch Briefing",
            toeicPart: 1,
            kind: "question",
          },
        ],
      });
    }
    throw new Error(`unexpected request ${url}`);
  }));

  const view = renderWorldRoute("/learn/map/neon-docks");
  await waitFor(() => expect(capturedMapId).toBe("neon-docks"));
  expect(await screen.findByRole("heading", { name: "Pier Watch Briefing" })).toBeTruthy();

  const talk = vi.fn().mockResolvedValueOnce(0);
  const npcs = capturedApi?.npcs?.({ talk }) ?? [];
  const rook = npcs.find((n) => n.key === "rook");
  expect(rook).toBeDefined();
  await act(async () => {
    await rook!.act();
  });
  expect(talk).toHaveBeenCalledWith(
    "Rook",
    "rook",
    expect.arrayContaining([expect.stringContaining("Neon Docks")]),
    expect.arrayContaining(['Start "Pier Watch Briefing"', "Where should I train?"]),
  );
  expect(screen.getByTestId("location-probe").textContent).toBe("/learn/sectors/1");

  view.unmount();
  expect(worldInstance.destroy).toHaveBeenCalledOnce();
});

it("pauses Phaser while WorldAtlasModal is open, resumes on close, and does not resume while Birdie is open", async () => {
  const world = { pause: vi.fn(), resume: vi.fn(), destroy: vi.fn() };
  let engineApi: WorldEngineApi | undefined;
  vi.mocked(startWorldGame).mockImplementationOnce((_container, _map, api) => {
    engineApi = api;
    return world;
  });

  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url === "/api/birdie/availability") return Response.json({ data: { available: true } });
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") return Response.json({ data: [] });
    throw new Error(`unexpected request ${url}`);
  }));

  const dialogPrototype = HTMLDialogElement.prototype;
  const showModal = Object.getOwnPropertyDescriptor(dialogPrototype, "showModal");
  const close = Object.getOwnPropertyDescriptor(dialogPrototype, "close");
  Object.defineProperties(dialogPrototype, {
    showModal: { configurable: true, value(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value(this: HTMLDialogElement) { this.open = false; } },
  });

  try {
    const view = renderWorldRoute("/learn/map/night-city");
    await waitFor(() => expect(engineApi).toBeDefined());

    fireEvent.click(await screen.findByRole("button", { name: /World Atlas \(10 Maps\)/i }));
    const dialog = screen.getByRole("dialog", { name: /World Atlas/i });
    expect(world.pause).toHaveBeenCalledTimes(1);

    fireEvent.click(within(dialog).getByRole("button", { name: /Close \[ESC\]/i }));
    expect(screen.queryByRole("dialog", { name: /World Atlas/i })).toBeNull();
    expect(world.resume).toHaveBeenCalledTimes(1);

    // If Birdie is also open when Atlas opens and closes, closing Atlas must NOT resume Phaser.
    await act(async () => engineApi?.birdie?.({ talk: vi.fn() }));
    expect(world.pause).toHaveBeenCalledTimes(2);
    fireEvent.click(screen.getByRole("button", { name: /World Atlas \(10 Maps\)/i }));
    expect(screen.getByRole("dialog", { name: /World Atlas/i })).toBeTruthy();
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: /World Atlas/i })).toBeNull();
    expect(world.resume).toHaveBeenCalledTimes(1);

    const birdieDialog = screen.getByRole("dialog", { name: "Chat with Birdie" });
    fireEvent.click(within(birdieDialog).getByRole("button", { name: "Close" }));
    expect(world.resume).toHaveBeenCalledTimes(2);

    view.unmount();
  } finally {
    if (showModal) Object.defineProperty(dialogPrototype, "showModal", showModal);
    else Reflect.deleteProperty(dialogPrototype, "showModal");
    if (close) Object.defineProperty(dialogPrototype, "close", close);
    else Reflect.deleteProperty(dialogPrototype, "close");
  }
});

it("retries Phaser on subsequent unlocked map switch after an earlier map falls back to static mode", async () => {
  const docksWorld = { pause: vi.fn(), resume: vi.fn(), destroy: vi.fn() };
  const startedMapIds: string[] = [];
  vi.mocked(startWorldGame).mockImplementation((_container, mapDef) => {
    startedMapIds.push(mapDef.id);
    if (mapDef.id === "night-city") {
      throw new Error("Simulated Phaser failure on Night City");
    }
    return docksWorld;
  });

  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") return Response.json({ data: [] });
    if (url === "/api/v1/world/maps/neon-docks/gigs") return Response.json({ data: [] });
    throw new Error(`unexpected request ${url}`);
  }));

  const view = renderWorldRoute("/learn/map/night-city");
  // Wait for Night City to drop into static MapBackdrop fallback
  await waitFor(() => {
    expect(document.querySelector('.world-map-viewport canvas[data-map-id="night-city"]')).toBeTruthy();
  });
  expect(startedMapIds).toEqual(["night-city"]);

  // Switch to unlocked Neon Docks -> must remount .world-map-stage and retry startWorldGame for neon-docks
  fireEvent.click(screen.getByRole("link", { name: /^Neon Docks/ }));

  await waitFor(() => {
    expect(startedMapIds).toEqual(["night-city", "neon-docks"]);
  });
  await waitFor(() => {
    expect(document.querySelector(".world-map-stage")).toBeTruthy();
  });

  view.unmount();
  expect(docksWorld.destroy).toHaveBeenCalledOnce();
});

it("drops stale Night City response on full Night City -> Neon Docks -> Night City round-trip (abort race)", async () => {
  let nightCityCallCount = 0;
  let resolveFirstNightCityGigs!: (res: Response) => void;
  let firstNightCitySignal: AbortSignal | null | undefined;
  const firstNightCityPromise = new Promise<Response>((resolve) => {
    resolveFirstNightCityGigs = resolve;
  });

  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    if (url.startsWith("/api/v1/lessons?")) {
      return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    }
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") {
      nightCityCallCount += 1;
      if (nightCityCallCount === 1) {
        firstNightCitySignal = init?.signal;
        return firstNightCityPromise;
      }
      return Response.json({
        data: [
          {
            locationId: "night-city-loc-1",
            lessonId: "nc-fresh-gig",
            placementId: "nc-fresh-place",
            title: "Authoritative Return Gig",
            toeicPart: 1,
            kind: "question",
          },
        ],
      });
    }
    if (url === "/api/v1/world/maps/neon-docks/gigs") {
      return Response.json({
        data: [
          {
            locationId: "neon-docks-loc-1",
            lessonId: "nd-fast-gig",
            placementId: "nd-fast-place",
            title: "Harbor Fast Gig",
            toeicPart: 1,
            kind: "practice",
          },
        ],
      });
    }
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map/night-city");
  await waitFor(() => expect(firstNightCitySignal).toBeDefined());

  // Switch Night City -> Neon Docks
  fireEvent.click(await screen.findByRole("link", { name: /^Neon Docks/ }));
  expect(await screen.findByRole("heading", { name: "Harbor Fast Gig" })).toBeTruthy();
  expect(screen.getByText("Scoped to Neon Docks")).toBeTruthy();
  expect(firstNightCitySignal?.aborted).toBe(true);

  // Switch back Neon Docks -> Night City (3rd gigs request settles first)
  fireEvent.click(screen.getByRole("link", { name: /^Night City/ }));
  expect(await screen.findByRole("heading", { name: "Authoritative Return Gig" })).toBeTruthy();
  expect(screen.getByText("Scoped to Night City")).toBeTruthy();
  expect(nightCityCallCount).toBe(2);

  // Late response from the 1st Night City request arrives after returning to Night City: must be ignored
  await act(async () => {
    resolveFirstNightCityGigs(
      Response.json({
        data: [
          {
            locationId: "night-city-loc-2",
            lessonId: "stale-first-nc-gig",
            placementId: "stale-first-nc-place",
            title: "Stale First Night City Gig",
            toeicPart: 2,
            kind: "question",
          },
        ],
      }),
    );
  });

  expect(screen.getByRole("heading", { name: "Authoritative Return Gig" })).toBeTruthy();
  expect(screen.queryByRole("heading", { name: "Stale First Night City Gig" })).toBeNull();
});

it("supports ArrowLeft/ArrowRight and Tab/Shift+Tab focus trap with open/close focus restoration in WorldAtlasModal", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") return Response.json({ data: [] });
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map/night-city");
  const atlasBtn = await screen.findByRole("button", { name: /World Atlas \(10 Maps\)/i });
  atlasBtn.focus();
  expect(document.activeElement).toBe(atlasBtn);

  fireEvent.click(atlasBtn);
  const dialog = screen.getByRole("dialog", { name: /World Atlas/i });

  // Focus moves inside the dialog on open
  expect(dialog.contains(document.activeElement)).toBe(true);

  const closeBtn = within(dialog).getByRole("button", { name: /Close \[ESC\]/i });
  const lastChip = within(dialog).getByRole("button", { name: /LV 10.*Nexus Citadel/i });

  // Shift+Tab from first focusable wraps to last focusable inside dialog
  closeBtn.focus();
  fireEvent.keyDown(closeBtn, { key: "Tab", shiftKey: true });
  expect(document.activeElement).toBe(lastChip);

  // Tab from last focusable wraps to first focusable inside dialog
  fireEvent.keyDown(lastChip, { key: "Tab" });
  expect(document.activeElement).toBe(closeBtn);

  // ArrowRight / ArrowLeft keyboard carousel spinning (including wrap-around)
  expect(within(dialog).getByText(/CARD 01 \/ 10 · NIGHT CITY/)).toBeTruthy();
  fireEvent.keyDown(window, { key: "ArrowRight" });
  expect(within(dialog).getByText(/CARD 02 \/ 10 · NEON DOCKS/)).toBeTruthy();
  fireEvent.keyDown(window, { key: "ArrowLeft" });
  expect(within(dialog).getByText(/CARD 01 \/ 10 · NIGHT CITY/)).toBeTruthy();
  fireEvent.keyDown(window, { key: "ArrowLeft" });
  expect(within(dialog).getByText(/CARD 10 \/ 10 · NEXUS CITADEL/)).toBeTruthy();

  // Closing dialog restores focus to opener button
  fireEvent.keyDown(window, { key: "Escape" });
  expect(screen.queryByRole("dialog", { name: /World Atlas/i })).toBeNull();
  expect(document.activeElement).toBe(atlasBtn);
});

it("clears in-progress drag state on pointerCancel and pointerLeave in WorldAtlasModal", async () => {
  vi.stubGlobal("fetch", vi.fn(async (url: string) => {
    if (url.startsWith("/api/v1/lessons?")) return Response.json({ data: [], meta: { page: 1, pageSize: 100, total: 0 } });
    if (url === "/api/v1/progress/me") {
      return Response.json({
        data: {
          lessons: [],
          parts: [],
          totalExp: 320,
          level: 2,
          levelName: "Street Kid",
          levelMinExp: 200,
          nextLevelExp: 500,
          skills: [],
        },
      });
    }
    if (url === "/api/v1/world/maps") {
      return Response.json({ data: { level: 2, maps: buildServerMaps(2) } });
    }
    if (url === "/api/v1/world/maps/night-city/gigs") return Response.json({ data: [] });
    throw new Error(`unexpected request ${url}`);
  }));

  renderWorldRoute("/learn/map/night-city");
  fireEvent.click(await screen.findByRole("button", { name: /World Atlas \(10 Maps\)/i }));
  const dialog = screen.getByRole("dialog", { name: /World Atlas/i });
  const stage = dialog.querySelector(".carousel-stage") as HTMLElement;

  expect(within(dialog).getByText(/CARD 01 \/ 10 · NIGHT CITY/)).toBeTruthy();

  // Valid drag spins forward
  fireEvent.pointerDown(stage, { clientX: 300, pointerId: 1 });
  fireEvent.pointerUp(stage, { clientX: 100, pointerId: 1 });
  expect(within(dialog).getByText(/CARD 02 \/ 10 · NEON DOCKS/)).toBeTruthy();

  // Cancelled drag clears dragStartX so a subsequent pointerUp does not falsely spin
  fireEvent.pointerDown(stage, { clientX: 300, pointerId: 1 });
  fireEvent.pointerCancel(stage, { pointerId: 1 });
  fireEvent.pointerUp(stage, { clientX: 100, pointerId: 1 });
  expect(within(dialog).getByText(/CARD 02 \/ 10 · NEON DOCKS/)).toBeTruthy();

  // Pointer leaving stage without pointer capture also clears dragStartX
  fireEvent.pointerDown(stage, { clientX: 300, pointerId: 1 });
  fireEvent.pointerLeave(stage, { pointerId: 1 });
  fireEvent.pointerUp(stage, { clientX: 100, pointerId: 1 });
  expect(within(dialog).getByText(/CARD 02 \/ 10 · NEON DOCKS/)).toBeTruthy();
});
