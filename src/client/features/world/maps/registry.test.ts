import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { ART_H, ART_W } from "../art/palette";
import { ART, PEOPLE } from "../art/sprites";
import { SECTORS } from "../sectors";
import { isBlocked, isReachable } from "./collision";
import { buildLayoutGeometry } from "./layout-archetypes";
import { CANONICAL_PARTS, getMapDefinition, MAP_DEFINITIONS } from "./registry";
import type { MapDefinition, SurfaceKind } from "./types";

interface SeededMapRow {
  slug: string;
  title: string;
  requiredLevel: number;
}

interface SeededZoneRow {
  mapSlug: string;
  slug: string;
  title: string;
  part: number;
  x: number;
  y: number;
}

const THIS_DIR = dirname(fileURLToPath(import.meta.url));
const MIGRATIONS_DIR = resolve(THIS_DIR, "../../../../database/migrations");

function loadMigrationSql(filename: string): string {
  return readFileSync(resolve(MIGRATIONS_DIR, filename), "utf8");
}

function parseSeededData(): { maps: SeededMapRow[]; zones: SeededZoneRow[] } {
  const sql0021 = loadMigrationSql("0021_world_map_unlocks.up.sql");
  const sql0023 = loadMigrationSql("0023_world_ten_maps.up.sql");

  const maps: SeededMapRow[] = [];
  const mapPattern = /\('72000000-0000-4000-8000-0000000000(?:0\d|10)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'[^']+'\s*,\s*'published'\s*,\s*(\d+)\)/g;
  for (const sql of [sql0021, sql0023]) {
    for (const match of sql.matchAll(mapPattern)) {
      maps.push({
        slug: match[1]!,
        title: match[2]!,
        requiredLevel: Number(match[3]),
      });
    }
  }

  const zones: SeededZoneRow[] = [];
  const zone0021Pattern = /\('72000000-0000-4000-8000-00000000001\d'::uuid\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(\d+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)\)/g;
  for (const match of sql0021.matchAll(zone0021Pattern)) {
    zones.push({
      mapSlug: "night-city",
      slug: match[1]!,
      title: match[2]!,
      part: Number(match[3]),
      x: Number(match[4]),
      y: Number(match[5]),
    });
  }

  const zone0023Pattern = /\('([^']+)'\s*,\s*'72000000-0000-4000-8000-0000000000[2-9a]\d'::uuid\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(\d+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)\)/g;
  for (const match of sql0023.matchAll(zone0023Pattern)) {
    zones.push({
      mapSlug: match[1]!,
      slug: match[2]!,
      title: match[3]!,
      part: Number(match[4]),
      x: Number(match[5]),
      y: Number(match[6]),
    });
  }

  return { maps, zones };
}

const EXPECTED_SURFACES: Record<string, SurfaceKind> = {
  "night-city": "road",
  "neon-docks": "water",
  "iron-foundry": "rail",
  "subway-undercity": "track",
  "holo-bazaar": "plaza",
  "data-vaults": "conduit",
  "skyway-district": "glass-deck",
  "corpo-spire": "pool",
  "orbital-elevator": "launch-ring",
  "nexus-citadel": "sanctum",
};

function rectKey(r: { x: number; y: number; w: number; h: number }): string {
  return `${r.x},${r.y},${r.w},${r.h}`;
}

const NON_WALKABLE_PROBES: Record<string, [number, number]> = {
  "night-city": [40, 140], // Inside NEXUS Tower
  "neon-docks": [144, 180], // Harbor water canal between piers
  "iron-foundry": [200, 140], // Central cargo rail corridor between catwalks
  "subway-undercity": [212, 140], // Central sunken train track trench
  "holo-bazaar": [204, 130], // Central holo-fountain pedestal
  "data-vaults": [200, 125], // Central server-rack monolith
  "skyway-district": [216, 144], // Open cloud abyss between skybridges
  "corpo-spire": [200, 134], // Symmetrical reflection pool
  "orbital-elevator": [216, 136], // Hollow central tether shaft pit
  "nexus-citadel": [216, 128], // Central NEXUS Core dais
};

describe("10-map registry and migration parity", () => {
  it("contains 10 maps ordered Lv 1..10 with unique slugs, archetypes, and ambient kinds matching SQL migrations", () => {
    const { maps: seededMaps } = parseSeededData();
    expect(seededMaps).toHaveLength(10);
    expect(MAP_DEFINITIONS).toHaveLength(10);

    const expectedExp = [0, 200, 500, 1000, 1700, 2500, 3500, 4700, 6000, 7500];
    const expectedRanks = [
      "New Arrival",
      "Street Kid",
      "Mercenary",
      "Afterlife Regular",
      "Netrunner",
      "Solo",
      "Elite Merc",
      "Legend",
      "Corpo Elite",
      "Night City Legend",
    ];
    const expectedPalettes: Record<string, [string, string, string, string, string]> = {
      "night-city": ["#07060f", "#17152c", "#00f0ff", "#ff2a6d", "#fcee0a"],
      "neon-docks": ["#071626", "#132a42", "#00e5cc", "#ff9f1c", "#ff6b6b"],
      "iron-foundry": ["#141218", "#2a2835", "#ff6b1a", "#3b82f6", "#ffb703"],
      "subway-undercity": ["#100d1c", "#25203b", "#a3ff12", "#ff2a85", "#7c3aed"],
      "holo-bazaar": ["#160a1c", "#2c1438", "#ff2a85", "#00f0ff", "#fcee0a"],
      "data-vaults": ["#050b0e", "#0c2026", "#39ff9f", "#38bdf8", "#94a3b8"],
      "skyway-district": ["#08142b", "#162d54", "#38e8ff", "#ffd166", "#e2e8f0"],
      "corpo-spire": ["#111015", "#24232d", "#ff3b5c", "#f8fafc", "#fcee0a"],
      "orbital-elevator": ["#060718", "#19183b", "#a855f7", "#00f0ff", "#e0e7ff"],
      "nexus-citadel": ["#0c0905", "#241c0c", "#fcee0a", "#ff3b5c", "#ffffff"],
    };
    expect(MAP_DEFINITIONS.map((m) => m.requiredLevel)).toEqual([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);
    expect(MAP_DEFINITIONS.map((m) => m.minExp)).toEqual(expectedExp);
    expect(MAP_DEFINITIONS.map((m) => m.rankName)).toEqual(expectedRanks);
    for (const m of MAP_DEFINITIONS) {
      expect([
        m.palette.bg,
        m.palette.surface,
        m.palette.accent1,
        m.palette.accent2,
        m.palette.accent3,
      ]).toEqual(expectedPalettes[m.id]);
    }

    const slugs = new Set(MAP_DEFINITIONS.map((m) => m.id));
    const archetypes = new Set(MAP_DEFINITIONS.map((m) => m.archetype));
    const ambients = new Set(MAP_DEFINITIONS.map((m) => m.ambient.kind));
    expect(slugs.size).toBe(10);
    expect(archetypes.size).toBe(10);
    expect(ambients.size).toBe(10);

    for (const seeded of seededMaps) {
      const def = getMapDefinition(seeded.slug);
      expect(def).toBeDefined();
      expect(def?.requiredLevel).toBe(seeded.requiredLevel);
      expect(def?.name).toBe(seeded.title);
    }

    expect(getMapDefinition("does-not-exist")).toBeUndefined();
  });

  it("defines canonical Part 1..7 metadata matching sectors.ts chips/focus and production hosts", () => {
    expect(CANONICAL_PARTS).toHaveLength(7);
    const expectedHosts = ["leo", "nina", "ava", "arthur", "rosa", "grace", "max"];
    for (let i = 0; i < 7; i++) {
      const partNum = i + 1;
      const partMeta = CANONICAL_PARTS[i]!;
      const legacySector = SECTORS.find((s) => s.part === partNum)!;
      expect(partMeta.part).toBe(partNum);
      expect(partMeta.skill).toBe(partNum <= 4 ? "listening" : "reading");
      expect(partMeta.host).toBe(expectedHosts[i]);
      expect(PEOPLE[partMeta.host]).toBeDefined();
      expect(partMeta.chip).toBe(legacySector.chip);
      expect(partMeta.chipArt).toBe(legacySector.chipArt);
      expect(ART[partMeta.chipArt]).toBeDefined();
      expect(partMeta.focus).toBe(legacySector.focus);
    }
  });

  it("matches every zone slug, title, toeic_part, and (x, y) tile coordinate in migrations 0021 and 0023", () => {
    const { zones: seededZones } = parseSeededData();
    expect(seededZones).toHaveLength(70);

    for (const map of MAP_DEFINITIONS) {
      expect(map.zones).toHaveLength(7);
      const mapSeedZones = seededZones.filter((z) => z.mapSlug === map.id);
      expect(mapSeedZones).toHaveLength(7);

      for (let p = 1; p <= 7; p++) {
        const zone = map.zones.find((z) => z.part === p);
        const seed = mapSeedZones.find((z) => z.part === p);
        const canonical = CANONICAL_PARTS[p - 1]!;
        expect(zone).toBeDefined();
        expect(seed).toBeDefined();
        expect(zone!.slug).toBe(seed!.slug);
        expect(zone!.title).toBe(seed!.title);
        expect(zone!.x).toBe(seed!.x);
        expect(zone!.y).toBe(seed!.y);
        expect(zone!.skill).toBe(p <= 4 ? "listening" : "reading");
        expect(zone!.host).toBe(canonical.host);
        expect(zone!.chip).toBe(canonical.chip);
        expect(zone!.chipArt).toBe(canonical.chipArt);
        expect(zone!.focus).toBe(canonical.focus);
      }
    }
  });

  it("preserves Night City coordinates/actors and populates Rook + district NPCs/walkers on Lv 2..10", () => {
    const nightCity = getMapDefinition("night-city")!;
    expect(nightCity.spawn).toEqual([200, 112]);
    expect(nightCity.npcs.map((n) => n.key)).toEqual(["grace", "rook", "p2", "p3", "p5"]);
    expect(nightCity.walkers.map((w) => w.key)).toEqual(["p4", "p6", "visitor", "ben"]);

    for (const map of MAP_DEFINITIONS.slice(1)) {
      expect(map.npcs.some((n) => n.key === "rook")).toBe(true);
      expect(map.npcs.length).toBeGreaterThanOrEqual(3);
      expect(map.npcs.length).toBeLessThanOrEqual(4);
      expect(map.walkers.length).toBeGreaterThanOrEqual(2);
      expect(map.walkers.length).toBeLessThanOrEqual(3);
      for (const npc of map.npcs) {
        expect(PEOPLE[npc.key]).toBeDefined();
      }
      for (const walker of map.walkers) {
        expect(PEOPLE[walker.key]).toBeDefined();
      }
    }
  });
});

describe("LayoutGeometry single-source collision and BFS reachability (Review Focus #1)", () => {
  it.each(MAP_DEFINITIONS.map((m): [string, MapDefinition] => [m.id, m]))(
    "guarantees spawn, all 7 zone doors, NEXUS landmark, and all NPCs are BFS-reachable on %s",
    (mapId, map) => {
      const geom = buildLayoutGeometry(map);

      // Rich surface metadata for map-renderer
      expect(geom.surfaces.some((s) => s.kind === EXPECTED_SURFACES[mapId])).toBe(true);
      // 7 zones + 1 NEXUS landmark, plus Night City's Sim Room.
      const landmarks = map.simRoom ? 9 : 8;
      expect(geom.buildingSlots).toHaveLength(landmarks);
      expect(geom.doors).toHaveLength(landmarks);
      expect(geom.trafficLanes.length).toBeGreaterThan(0);

      // Single-source invariant: walkableRects derive 1:1 from walkable surfaces,
      // and blockedRects derive 1:1 from non-walkable surfaces + buildingSlot footprints.
      const walkableSurfaceKeys = geom.surfaces.filter((s) => s.walkable).map(rectKey);
      const walkableRectKeys = geom.walkableRects.map(rectKey);
      expect(walkableRectKeys).toEqual(walkableSurfaceKeys);

      const nonWalkableSurfaceKeys = new Set(
        geom.surfaces.filter((s) => !s.walkable).map(rectKey),
      );
      const slotKeys = new Set(
        geom.buildingSlots.map((slot) =>
          rectKey({ x: slot.x, y: slot.top, w: slot.w, h: slot.bot - slot.top }),
        ),
      );
      for (const rect of geom.blockedRects) {
        const key = rectKey(rect);
        expect(nonWalkableSurfaceKeys.has(key) || slotKeys.has(key)).toBe(true);
      }
      const blockedRectKeySet = new Set(geom.blockedRects.map(rectKey));
      for (const key of nonWalkableSurfaceKeys) {
        expect(blockedRectKeySet.has(key)).toBe(true);
      }
      for (const key of slotKeys) {
        expect(blockedRectKeySet.has(key)).toBe(true);
      }

      // Spawn is unblocked
      expect(isBlocked(geom, map.spawn[0], map.spawn[1])).toBe(false);

      // All 7 zone doors + NEXUS landmark are unblocked at approachPoint and reachable from spawn
      for (const door of geom.doors) {
        expect(isBlocked(geom, door.approachPoint[0], door.approachPoint[1])).toBe(false);
        expect(isReachable(geom, map.spawn, door.approachPoint, 10)).toBe(true);
      }

      // All NPCs are reachable from spawn
      for (const npc of map.npcs) {
        expect(isReachable(geom, map.spawn, npc.at, 10)).toBe(true);
      }

      // District walkers on Lv 2..10 stay on walkable surfaces along their full patrol paths
      if (map.requiredLevel > 1) {
        for (const walker of map.walkers) {
          const [start, end] = walker.path;
          const mid: [number, number] = [(start[0] + end[0]) / 2, (start[1] + end[1]) / 2];
          for (const pt of [start, mid, end]) {
            expect(isBlocked(geom, pt[0], pt[1])).toBe(false);
            expect(isReachable(geom, map.spawn, pt, 4)).toBe(true);
          }
        }
      }

      // Map bounds are clamped and blocked
      expect(isBlocked(geom, 2, 100)).toBe(true);
      expect(isBlocked(geom, ART_W - 2, 100)).toBe(true);
      expect(isBlocked(geom, 100, 4)).toBe(true);
      expect(isBlocked(geom, 100, ART_H - 4)).toBe(true);

      // Building interiors are blocked
      for (const slot of geom.buildingSlots) {
        const cx = slot.x + slot.w / 2;
        const cy = (slot.top + slot.bot) / 2;
        expect(isBlocked(geom, cx, cy)).toBe(true);
      }

      // Archetype-specific non-walkable hazard/void/water/track is blocked and unreachable
      const probe = NON_WALKABLE_PROBES[mapId]!;
      expect(isBlocked(geom, probe[0], probe[1])).toBe(true);
      expect(isReachable(geom, map.spawn, probe, 2)).toBe(false);
      expect(isReachable(geom, probe, map.spawn, 10)).toBe(false);

      if (mapId === "neon-docks") {
        const gangway = geom.surfaces.find((s) => s.label === "beacon-gangway")!;
        expect(gangway).toBeDefined();
        expect(gangway.walkable).toBe(true);
        const waterSurfaces = geom.surfaces.filter((s) => s.kind === "water");
        for (const w of waterSurfaces) {
          const overlaps =
            gangway.x < w.x + w.w &&
            gangway.x + gangway.w > w.x &&
            gangway.y < w.y + w.h &&
            gangway.y + gangway.h > w.y;
          expect(overlaps).toBe(false);
        }
      }
    },
  );
});
