import { ART_H, ART_W, BASE_PAL, SCALE, createRng, mix, rgba } from "../art/palette";
import { ART, ART_PAL, drawGrid, drawPerson, type PersonKey } from "../art/sprites";
import { buildLayoutGeometry } from "./layout-archetypes";
import type {
  AmbientKind,
  ArchetypeId,
  BuildingSlot,
  LayoutGeometry,
  MapDefinition,
  SurfaceKind,
  SurfaceSpec,
  TrafficKind,
  TrafficLane,
} from "./types";

export type MapRenderMode = "map" | "scene" | "game";

export interface LiveMapFeatures {
  signs: [number, number, number, string][];
  windows: [number, number, string][];
  trafficLanes: TrafficLane[];
}

interface LightSpec {
  x: number;
  y: number;
  r: number;
  c: string;
  a: number;
  sy: number;
  beam?: boolean;
}

const FONT_3X5: Record<string, string> = {
  A: "010101111101101",
  B: "110101110101110",
  C: "011100100100011",
  D: "110101101101110",
  E: "111100110100111",
  F: "111100110100100",
  G: "011100101101011",
  H: "101101111101101",
  I: "111010010010111",
  J: "001001001101010",
  K: "101101110101101",
  L: "100100100100111",
  M: "101111111101101",
  N: "110101101101101",
  O: "010101101101010",
  P: "110101110100100",
  Q: "010101101111011",
  R: "110101110101101",
  S: "011100010001110",
  T: "111010010010010",
  U: "101101101101111",
  V: "101101101101010",
  W: "101101111111101",
  X: "101101010101101",
  Y: "101101010010010",
  Z: "111001010100111",
  "0": "111101101101111",
  "1": "010110010010111",
  "2": "110001010100111",
  "3": "110001010001110",
  "4": "101101111001001",
  "5": "111100110001110",
  "6": "011100111101111",
  "7": "111001010010010",
  "8": "111101111101111",
  "9": "111101111001110",
  "-": "000000111000000",
  " ": "000000000000000",
};

interface DrawContext {
  ctx: CanvasRenderingContext2D;
  map: MapDefinition;
  geometry: LayoutGeometry;
  rand: () => number;
  lights: LightSpec[];
  live: LiveMapFeatures;
  px: (x: number, y: number, w: number, h: number, color: string, alpha?: number) => void;
  pick: <T>(items: readonly T[]) => T;
  light: (x: number, y: number, r: number, c: string, a?: number, sy?: number) => void;
  beam: (x: number, y: number, c: string) => void;
  text: (str: string, cx: number, y: number, color: string) => void;
  addWindow: (x: number, y: number, color: string) => void;
  addSign: (cx: number, cy: number, width: number, color: string) => void;
}

function createDrawContext(
  ctx: CanvasRenderingContext2D,
  map: MapDefinition,
  geometry: LayoutGeometry,
): DrawContext {
  const seed = map.id === "night-city" ? 7 : map.requiredLevel * 131 + 17;
  const rand = createRng(seed);
  const lights: LightSpec[] = [];
  const live: LiveMapFeatures = {
    signs: [],
    windows: [],
    trafficLanes: geometry.trafficLanes,
  };

  const px = (x: number, y: number, w: number, h: number, color: string, alpha = 1) => {
    ctx.globalAlpha = alpha;
    ctx.fillStyle = color;
    ctx.fillRect(
      Math.round(x) * SCALE,
      Math.round(y) * SCALE,
      Math.round(w) * SCALE,
      Math.round(h) * SCALE,
    );
    ctx.globalAlpha = 1;
  };

  const pick = <T,>(items: readonly T[]): T => {
    const idx = Math.floor(rand() * items.length);
    return items[idx] ?? items[0]!;
  };

  const light = (x: number, y: number, r: number, c: string, a = 0.35, sy = 1) => {
    lights.push({ x, y, r, c, a, sy });
  };

  const beam = (x: number, y: number, c: string) => {
    lights.push({ x, y, r: 0, c, a: 0.35, sy: 1, beam: true });
  };

  const text = (str: string, cx: number, y: number, color: string) => {
    const upper = str.toUpperCase();
    let x = Math.round(cx - (upper.length * 4 - 1) / 2);
    for (const ch of upper) {
      const glyph = FONT_3X5[ch] ?? FONT_3X5[" "]!;
      for (let i = 0; i < glyph.length; i += 1) {
        if (glyph[i] === "1") {
          px(x + (i % 3), y + Math.floor(i / 3), 1, 1, color);
        }
      }
      x += 4;
    }
  };

  const addWindow = (x: number, y: number, color: string) => {
    live.windows.push([Math.round(x), Math.round(y), color]);
  };

  const addSign = (cx: number, cy: number, width: number, color: string) => {
    live.signs.push([Math.round(cx), Math.round(cy), Math.round(width), color]);
  };

  return {
    ctx,
    map,
    geometry,
    rand,
    lights,
    live,
    px,
    pick,
    light,
    beam,
    text,
    addWindow,
    addSign,
  };
}

// ---------- Full-canvas biome backdrops (painted before surfaces so voids never leave gaps) ----------

function drawSkylineTowers(dc: DrawContext, maxY: number, winChance = 0.18): void {
  const { px, rand, map } = dc;
  const towerColor = mix(map.palette.sky, map.palette.bg, 0.35);
  const winColor = mix(map.palette.accent1, map.palette.surface, 0.55);
  let x = 0;
  while (x < ART_W) {
    const w = 8 + Math.floor(rand() * 14);
    const h = Math.min(maxY, 26 + Math.floor(rand() * (maxY - 22)));
    px(x, 0, w, h, towerColor);
    for (let wy = 3; wy < h - 3; wy += 5) {
      for (let wx = x + 2; wx < x + w - 2; wx += 4) {
        if (rand() < winChance) px(wx, wy, 2, 2, winColor);
      }
    }
    x += w + 1;
  }
}

const BACKDROP_PAINTERS: Record<ArchetypeId, (dc: DrawContext) => void> = {
  "avenue-grid": (dc) => {
    const { px, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.ground);
    for (let x = 0; x < ART_W; x += 12) px(x, 0, 1, ART_H, map.palette.groundLine);
    for (let y = 4; y < ART_H; y += 10) px(0, y, ART_W, 1, map.palette.groundLine);
    px(0, 0, ART_W, 96, map.palette.sky);
    drawSkylineTowers(dc, 82, 0.2);
  },

  "waterfront-piers": (dc) => {
    const { px, rand, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.hazard);
    // Distant sea horizon & harbor skyline
    px(0, 0, ART_W, 24, map.palette.sky);
    px(0, 22, ART_W, 2, mix(map.palette.accent1, map.palette.sky, 0.5));
    // Distant container cranes and tanker silhouettes on horizon
    for (let x = 14; x < ART_W; x += 58) {
      px(x, 4, 2, 18, map.palette.wall);
      px(x + 8, 4, 2, 18, map.palette.wall);
      px(x - 6, 6, 22, 2, map.palette.curb);
      px(x + 4, 8, 1, 8, map.palette.accent2, 0.7);
    }
    for (let i = 0; i < 65; i += 1) {
      px(rand() * ART_W, 26 + rand() * (ART_H - 28), 4 + rand() * 8, 1, map.palette.accent1, 0.16);
    }
  },

  "industrial-yard": (dc) => {
    const { px, rand, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.bg);
    px(0, 0, ART_W, 80, map.palette.sky);
    // Factory smokestacks & furnace glow along top horizon
    for (let x = 10; x < ART_W; x += 34) {
      const h = 16 + Math.floor(rand() * 24);
      px(x, 0, 8, h, map.palette.wall);
      px(x + 2, 2, 4, 2, map.palette.accent1, 0.8);
      px(x - 2, h, 12, 3, map.palette.curb);
      dc.light(x + 4, 4, 12, map.palette.accent1, 0.22);
    }
    // Steel grid base
    for (let x = 0; x < ART_W; x += 16) px(x, 80, 1, ART_H - 80, map.palette.groundLine, 0.5);
  },

  "metro-concourse": (dc) => {
    const { px, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.bg);
    px(0, 0, ART_W, 78, map.palette.sky);
    // Vaulted subway ceiling ribs & hanging fluorescent strips
    for (let x = 0; x < ART_W; x += 24) {
      px(x, 0, 4, 78, mix(map.palette.surface, map.palette.bg, 0.45));
      px(x + 1, 0, 2, 78, map.palette.curb, 0.4);
    }
    for (let x = 8; x < ART_W; x += 48) {
      px(x, 6, 16, 2, map.palette.accent1, 0.75);
      dc.light(x + 8, 8, 14, map.palette.accent1, 0.2);
    }
  },

  "plaza-courtyard": (dc) => {
    const { px, rand, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.bg);
    px(0, 0, ART_W, 74, map.palette.sky);
    drawSkylineTowers(dc, 62, 0.25);
    // Overhead festooned bazaar lantern wires
    for (let x = 6; x < ART_W; x += 14) {
      const c = rand() < 0.5 ? map.palette.accent1 : map.palette.accent3;
      px(x, 8 + (x % 3), 2, 2, c, 0.85);
    }
  },

  "server-canyon": (dc) => {
    const { px, rand, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.bg);
    px(0, 0, ART_W, 74, map.palette.sky);
    // Towering background server blades with data-stream flecks
    for (let x = 0; x < ART_W; x += 10) {
      px(x, 0, 8, 72, mix(map.palette.bg, map.palette.surface, 0.45));
      for (let y = 4; y < 68; y += 6) {
        if (rand() < 0.35) {
          px(x + 2, y, 2, 2, rand() < 0.6 ? map.palette.accent1 : map.palette.accent2, 0.7);
        }
      }
    }
  },

  "elevated-skyway": (dc) => {
    const { px, rand, map } = dc;
    // Stratified high-altitude sky gradient across entire canvas so cloud-void chasms feel bottomless
    px(0, 0, ART_W, ART_H, map.palette.bg);
    px(0, 0, ART_W, 90, map.palette.sky);
    px(0, 90, ART_W, 90, mix(map.palette.sky, map.palette.surface, 0.35));
    px(0, 180, ART_W, ART_H - 180, mix(map.palette.bg, map.palette.sky, 0.6));
    // Distant spire tips poking above cloud deck
    for (let x = 24; x < ART_W - 20; x += 48) {
      const top = 6 + Math.floor(rand() * 20);
      px(x, top, 12, 74 - top, mix(map.palette.surface, map.palette.bg, 0.4));
      px(x + 5, top - 6, 1, 6, map.palette.accent2);
    }
    // Layered drifting cloud banks across entire canvas (visible in all cloud-void chasms)
    for (let i = 0; i < 42; i += 1) {
      const cx = rand() * (ART_W - 32);
      const cy = 12 + rand() * (ART_H - 24);
      const cw = 22 + Math.floor(rand() * 38);
      px(cx, cy, cw, 6, map.palette.accent3, 0.14);
      px(cx + 4, cy - 2, cw - 8, 3, map.palette.accent1, 0.12);
    }
  },

  "terraced-courtyard": (dc) => {
    const { px, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.bg);
    px(0, 0, ART_W, 74, map.palette.sky);
    // Sleek dark megacorp towers + vertical glass curtain fins
    for (let x = 0; x < ART_W; x += 28) {
      px(x, 0, 24, 72, mix(map.palette.surface, map.palette.bg, 0.5));
      px(x + 2, 0, 1, 72, map.palette.accent2, 0.18);
      px(x + 21, 0, 1, 72, map.palette.accent1, 0.25);
    }
  },

  "launch-deck": (dc) => {
    const { px, rand, map } = dc;
    // Stratosphere space backdrop across entire canvas so star-void borders look into open orbit
    px(0, 0, ART_W, ART_H, map.palette.sky);
    // Aurora borealis bands
    for (let y = 14; y < ART_H - 20; y += 44) {
      px(0, y, ART_W, 12, map.palette.accent1, 0.08);
      px(0, y + 6, ART_W, 6, map.palette.accent2, 0.07);
    }
    // Twinkling pixel starfield across full canvas
    for (let i = 0; i < 160; i += 1) {
      const sx = rand() * ART_W;
      const sy = rand() * ART_H;
      const col = i % 5 === 0 ? map.palette.accent2 : i % 3 === 0 ? map.palette.accent1 : map.palette.accent3;
      px(sx, sy, i % 9 === 0 ? 2 : 1, i % 9 === 0 ? 2 : 1, col, 0.45 + rand() * 0.5);
    }
  },

  "citadel-sanctum": (dc) => {
    const { px, rand, map } = dc;
    px(0, 0, ART_W, ART_H, map.palette.bg);
    px(0, 0, ART_W, 74, map.palette.sky);
    // Golden citadel light rays fanning upward from central axis (x = 216)
    for (let offset = -140; offset <= 140; offset += 28) {
      const rx = 216 + offset;
      px(rx, 0, 6, 74, map.palette.accent1, 0.09);
      px(rx + 2, 0, 2, 74, map.palette.accent3, 0.12);
    }
    // Floating obsidian-gold monoliths & ember motes
    for (let i = 0; i < 45; i += 1) {
      px(rand() * ART_W, rand() * ART_H, 1, 2, i % 3 === 0 ? map.palette.accent2 : map.palette.accent1, 0.3);
    }
  },
};

// ---------- Surface painters for every SurfaceKind in LayoutGeometry ----------

function drawWaterSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, rand, map } = dc;
  px(s.x, s.y, s.w, s.h, map.palette.hazard);
  // Shore pilings / seawall border
  px(s.x, s.y, s.w, 1, map.palette.curb);
  // Shimmering water ripples and neon reflections
  const count = Math.max(4, Math.floor((s.w * s.h) / 140));
  for (let i = 0; i < count; i += 1) {
    const rx = s.x + 2 + rand() * Math.max(1, s.w - 8);
    const ry = s.y + 3 + rand() * Math.max(1, s.h - 6);
    const rw = 3 + Math.floor(rand() * 7);
    const col = i % 3 === 0 ? map.palette.accent2 : map.palette.accent1;
    px(rx, ry, Math.min(rw, s.x + s.w - rx), 1, col, 0.25 + rand() * 0.25);
  }
}

function drawPierSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  const timber = mix(map.palette.surface, "#5c3d24", 0.35);
  const seam = mix(timber, BASE_PAL.ink, 0.45);
  px(s.x, s.y, s.w, s.h, timber);
  for (let py = s.y + 3; py < s.y + s.h; py += 4) {
    px(s.x + 1, py, s.w - 2, 1, seam);
  }
  // Wooden border beams & mooring bollards
  px(s.x, s.y, 2, s.h, map.palette.curb);
  px(s.x + s.w - 2, s.y, 2, s.h, map.palette.curb);
  px(s.x, s.y + s.h - 2, s.w, 2, map.palette.curb);
  for (let py = s.y + 8; py < s.y + s.h - 6; py += 20) {
    px(s.x + 2, py, 2, 2, map.palette.accent2);
    px(s.x + s.w - 4, py, 2, 2, map.palette.accent2);
  }
}

function drawRoadSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, rand, pick, map } = dc;
  const laneColor = mix(map.palette.curb, map.palette.accent1, 0.18);
  const zebraColor = mix(map.palette.surface, map.palette.curb, 0.5);
  px(s.x, s.y, s.w, s.h, map.palette.hazard);
  if (s.direction === "v") {
    px(s.x, s.y, 1, s.h, map.palette.curb);
    px(s.x + s.w - 1, s.y, 1, s.h, map.palette.curb);
    const midX = s.x + Math.floor(s.w / 2) - 1;
    for (let y = s.y + 4; y < s.y + s.h - 6; y += 10) {
      px(midX, y, 1, 6, laneColor);
    }
  } else {
    px(s.x, s.y, s.w, 1, map.palette.curb);
    px(s.x, s.y + s.h - 1, s.w, 1, map.palette.curb);
    const midY = s.y + Math.floor(s.h / 2) - 1;
    for (let x = s.x + 2; x < s.x + s.w - 6; x += 10) {
      px(x, midY, 6, 1, laneColor);
    }
    // Crosswalk zebra stripes around avenue x=162..190 when avenue-grid
    if (map.archetype === "avenue-grid") {
      for (let zy = s.y + 3; zy < s.y + s.h - 3; zy += 3) {
        px(151, zy, 9, 1, zebraColor);
        px(192, zy, 9, 1, zebraColor);
      }
      for (let zx = 165; zx < 187; zx += 3) {
        px(zx, s.y - 11, 1, 9, zebraColor);
        px(zx, s.y + s.h + 2, 1, 9, zebraColor);
      }
    }
    // Wet asphalt neon puddle glints
    const glints = Math.max(8, Math.floor(s.w / 14));
    const paletteAccents = [map.palette.accent1, map.palette.accent2, map.palette.accent3];
    for (let i = 0; i < glints; i += 1) {
      px(
        s.x + rand() * Math.max(1, s.w - 8),
        s.y + 2 + rand() * Math.max(1, s.h - 4),
        3 + rand() * 6,
        1,
        pick(paletteAccents),
        0.22,
      );
    }
  }
}

function drawSidewalkSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  px(s.x, s.y, s.w, s.h, map.palette.ground);
  for (let x = s.x; x < s.x + s.w; x += 12) {
    px(x, s.y, 1, s.h, map.palette.groundLine);
  }
  for (let y = s.y + 4; y < s.y + s.h; y += 10) {
    px(s.x, y, s.w, 1, map.palette.groundLine);
  }
  // Archetype-specific sidewalk trim
  if (map.archetype === "metro-concourse") {
    const edgeY = s.y < 120 ? s.y + s.h - 2 : s.y;
    px(s.x, edgeY, s.w, 2, map.palette.accent1, 0.75);
  } else if (map.archetype === "industrial-yard") {
    for (let x = s.x + 2; x < s.x + s.w - 4; x += 8) {
      px(x, s.y + 1, 4, 1, map.palette.accent1, 0.45);
    }
  } else if (map.archetype === "waterfront-piers") {
    px(s.x, s.y + s.h - 2, s.w, 2, map.palette.curb);
  }
}

function drawRailOrTrackSurface(dc: DrawContext, s: SurfaceSpec, isMetro: boolean): void {
  const { px, map } = dc;
  px(s.x, s.y, s.w, s.h, mix(map.palette.hazard, BASE_PAL.ink, 0.4));
  // Cross-ties
  const tieColor = isMetro ? mix(map.palette.surface, BASE_PAL.ink, 0.3) : "#3d2f28";
  for (let x = s.x + 2; x < s.x + s.w - 2; x += 6) {
    px(x, s.y + 3, 2, s.h - 6, tieColor);
  }
  // Dual rail tracks
  const railColor = isMetro ? map.palette.accent1 : map.palette.accent3;
  const r1 = s.y + 7;
  const r2 = s.y + 15;
  const r3 = s.y + s.h - 16;
  const r4 = s.y + s.h - 8;
  for (const ry of [r1, r2, r3, r4]) {
    if (ry > s.y + 2 && ry < s.y + s.h - 2) {
      px(s.x, ry, s.w, 1, railColor, isMetro ? 0.85 : 0.7);
    }
  }
  // Trench rim
  px(s.x, s.y, s.w, 1, map.palette.curb);
  px(s.x, s.y + s.h - 1, s.w, 1, map.palette.curb);
}

function drawCatwalkOrBridgeSurface(dc: DrawContext, s: SurfaceSpec, isBridge: boolean): void {
  const { px, map } = dc;
  const deck = isBridge
    ? mix(map.palette.surface, map.palette.accent1, 0.16)
    : mix(map.palette.surface, map.palette.accent3, 0.12);
  px(s.x, s.y, s.w, s.h, deck);

  if (s.direction === "v") {
    // Grate planks / steps
    for (let y = s.y + 2; y < s.y + s.h - 2; y += 4) {
      px(s.x + 2, y, s.w - 4, 1, map.palette.groundLine);
    }
    // Left and right safety rails
    px(s.x, s.y, 2, s.h, map.palette.accent1);
    px(s.x + s.w - 2, s.y, 2, s.h, map.palette.accent1);
  } else {
    for (let x = s.x + 2; x < s.x + s.w - 2; x += 4) {
      px(x, s.y + 2, 1, s.h - 4, map.palette.groundLine);
    }
    px(s.x, s.y, s.w, 2, map.palette.accent1);
    px(s.x, s.y + s.h - 2, s.w, 2, map.palette.accent1);
  }
}

function drawPlazaSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  px(s.x, s.y, s.w, s.h, mix(map.palette.surface, map.palette.accent1, 0.08));
  // Concentric octagonal / rectangular inlaid plaza rings
  px(s.x + 4, s.y + 4, s.w - 8, 1, map.palette.accent2, 0.65);
  px(s.x + 4, s.y + s.h - 5, s.w - 8, 1, map.palette.accent2, 0.65);
  px(s.x + 4, s.y + 4, 1, s.h - 8, map.palette.accent2, 0.65);
  px(s.x + s.w - 5, s.y + 4, 1, s.h - 8, map.palette.accent2, 0.65);
  if (s.w > 80 && s.h > 40) {
    px(s.x + 14, s.y + 12, s.w - 28, 1, map.palette.accent1, 0.55);
    px(s.x + 14, s.y + s.h - 13, s.w - 28, 1, map.palette.accent1, 0.55);
    px(s.x + 14, s.y + 12, 1, s.h - 24, map.palette.accent1, 0.55);
    px(s.x + s.w - 15, s.y + 12, 1, s.h - 24, map.palette.accent1, 0.55);
  }
}

function drawConduitSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  px(s.x, s.y, s.w, s.h, map.palette.surface);
  px(s.x, s.y, s.w, 1, map.palette.curb);
  if (s.direction === "v") {
    const mid = s.x + Math.floor(s.w / 2);
    px(mid - 3, s.y, 1, s.h, map.palette.accent1, 0.6);
    px(mid + 2, s.y, 1, s.h, map.palette.accent2, 0.6);
  } else {
    const mid = s.y + Math.floor(s.h / 2);
    px(s.x, mid - 2, s.w, 1, map.palette.accent1, 0.65);
    px(s.x, mid + 2, s.w, 1, map.palette.accent2, 0.65);
    for (let x = s.x + 8; x < s.x + s.w - 8; x += 24) {
      px(x, mid - 1, 6, 2, map.palette.accent1, 0.35);
    }
  }
}

function drawGlassDeckSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  const glass = mix(map.palette.surface, map.palette.accent1, 0.2);
  px(s.x, s.y, s.w, s.h, glass, 0.85);
  for (let x = s.x + 4; x < s.x + s.w - 4; x += 14) {
    px(x, s.y + 1, 1, s.h - 2, map.palette.accent3, 0.2);
    px(x + 2, s.y + 3, 4, 1, map.palette.accent1, 0.35);
  }
  px(s.x, s.y, s.w, 1, map.palette.accent1);
  px(s.x, s.y + s.h - 1, s.w, 1, map.palette.accent1);
}

function drawCloudOrStarVoidSurface(dc: DrawContext, s: SurfaceSpec, isStar: boolean): void {
  const { px, rand, map } = dc;
  // Recessed edge drop shadow over already-painted biome backdrop so voids connect seamlessly
  px(s.x, s.y, s.w, 2, BASE_PAL.ink, 0.45);
  px(s.x, s.y, 2, s.h, BASE_PAL.ink, 0.35);
  if (isStar) {
    const stars = Math.max(4, Math.floor((s.w * s.h) / 180));
    for (let i = 0; i < stars; i += 1) {
      px(
        s.x + 2 + rand() * Math.max(1, s.w - 4),
        s.y + 2 + rand() * Math.max(1, s.h - 4),
        1,
        1,
        i % 2 === 0 ? map.palette.accent3 : map.palette.accent2,
        0.75,
      );
    }
  } else {
    const puffs = Math.max(2, Math.floor((s.w * s.h) / 550));
    for (let i = 0; i < puffs; i += 1) {
      const cx = s.x + 2 + rand() * Math.max(1, s.w - 16);
      const cy = s.y + 4 + rand() * Math.max(1, s.h - 10);
      px(cx, cy, Math.min(14, s.x + s.w - cx), 4, map.palette.accent3, 0.2);
    }
  }
}

function drawPoolSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, rand, map } = dc;
  // Sleek corporate reflection pool
  px(s.x, s.y, s.w, s.h, mix(map.palette.hazard, map.palette.accent1, 0.08));
  // White granite coping rim
  px(s.x, s.y, s.w, 2, map.palette.accent2);
  px(s.x, s.y + s.h - 2, s.w, 2, map.palette.accent2);
  px(s.x, s.y, 2, s.h, map.palette.accent2);
  px(s.x + s.w - 2, s.y, 2, s.h, map.palette.accent2);
  // Crisp horizontal light reflections
  for (let i = 0; i < 16; i += 1) {
    const col = i % 3 === 0 ? map.palette.accent1 : i % 2 === 0 ? map.palette.accent3 : map.palette.accent2;
    px(s.x + 6 + rand() * (s.w - 20), s.y + 4 + rand() * (s.h - 10), 8 + rand() * 14, 1, col, 0.25);
  }
}

function drawTerraceSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  px(s.x, s.y, s.w, s.h, map.palette.surface);
  for (let x = s.x; x < s.x + s.w; x += 16) {
    px(x, s.y, 1, s.h, map.palette.groundLine);
  }
  if (s.label?.includes("steps")) {
    for (let y = s.y + 4; y < s.y + s.h - 2; y += 5) {
      px(s.x + 2, y, s.w - 4, 1, map.palette.accent2, 0.6);
      px(s.x + 2, y + 1, s.w - 4, 1, BASE_PAL.ink, 0.5);
    }
  } else {
    px(s.x, s.y, s.w, 1, map.palette.accent2, 0.55);
    px(s.x + 2, s.y + 2, s.w - 4, 1, map.palette.accent1, 0.35);
  }
}

function drawLaunchRingSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  px(s.x, s.y, s.w, s.h, map.palette.surface);
  for (let x = s.x; x < s.x + s.w; x += 16) {
    px(x, s.y, 1, s.h, map.palette.groundLine);
  }
  px(s.x, s.y, s.w, 1, map.palette.curb);
  px(s.x, s.y + s.h - 1, s.w, 1, map.palette.curb);
  if (s.label === "central-tether-ring") {
    // Draw glowing concentric orbital ring markers around central shaft (216, 136)
    const cx = 216;
    const cy = 136;
    for (let angle = 0; angle < 64; angle += 1) {
      const theta = (angle / 64) * Math.PI * 2;
      const rx = Math.round(cx + Math.cos(theta) * 44);
      const ry = Math.round(cy + Math.sin(theta) * 26);
      if (rx >= s.x && rx < s.x + s.w && ry >= s.y && ry < s.y + s.h) {
        px(rx, ry, 2, 2, angle % 4 === 0 ? map.palette.accent2 : map.palette.accent1, 0.75);
      }
    }
  }
}

function drawSanctumSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map } = dc;
  px(s.x, s.y, s.w, s.h, map.palette.surface);
  if (s.label === "grand-axial-causeway") {
    // Crimson axial runner flanked by radiant golden borders
    px(s.x + 4, s.y, 2, s.h, map.palette.accent1);
    px(s.x + s.w - 6, s.y, 2, s.h, map.palette.accent1);
    px(s.x + 12, s.y, s.w - 24, s.h, mix(map.palette.surface, map.palette.accent2, 0.35));
    for (let y = s.y + 6; y < s.y + s.h; y += 12) {
      px(s.x + 16, y, s.w - 32, 2, map.palette.accent1, 0.7);
    }
  } else if (s.label?.includes("steps")) {
    for (let y = s.y + 4; y < s.y + s.h - 2; y += 5) {
      px(s.x + 1, y, s.w - 2, 1, map.palette.accent1, 0.7);
      px(s.x + 1, y + 1, s.w - 2, 1, BASE_PAL.ink, 0.6);
    }
  } else {
    px(s.x, s.y, s.w, 1, map.palette.accent1, 0.65);
    px(s.x, s.y + s.h - 1, s.w, 1, map.palette.accent1, 0.65);
  }
}

function drawObstacleSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map, light } = dc;
  const label = s.label ?? "";
  if (label.includes("slag-grate")) {
    px(s.x, s.y, s.w, s.h, "#22100c");
    px(s.x + 2, s.y + 2, s.w - 4, s.h - 4, map.palette.accent1, 0.55);
    for (let gx = s.x + 3; gx < s.x + s.w - 2; gx += 4) {
      px(gx, s.y, 2, s.h, "#2c2b38");
    }
    light(s.x + s.w / 2, s.y + s.h / 2, s.w * 0.7, map.palette.accent1, 0.35);
    return;
  }
  if (label.includes("holo-fountain")) {
    px(s.x, s.y, s.w, s.h, map.palette.curb);
    px(s.x + 2, s.y + 2, s.w - 4, s.h - 4, map.palette.accent2, 0.55);
    px(s.x + 6, s.y + 5, s.w - 12, s.h - 10, map.palette.accent1, 0.85);
    light(s.x + s.w / 2, s.y + s.h / 2, 18, map.palette.accent2, 0.45);
    return;
  }
  if (label.includes("tents")) {
    // Striped market bazaar tents
    px(s.x, s.y, s.w, s.h, mix(map.palette.wall, BASE_PAL.ink, 0.25));
    for (let tx = s.x; tx < s.x + s.w; tx += 8) {
      px(tx, s.y + 2, 4, s.h - 4, map.palette.accent1, 0.7);
      px(tx + 4, s.y + 2, 4, s.h - 4, map.palette.accent3, 0.5);
    }
    px(s.x, s.y, s.w, 2, map.palette.accent2);
    return;
  }
  px(s.x, s.y, s.w, s.h, map.palette.wall);
  px(s.x + 1, s.y + 1, s.w - 2, 2, map.palette.accent1);
}

function drawMonolithSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, rand, map } = dc;
  px(s.x, s.y, s.w, s.h, mix(map.palette.bg, map.palette.surface, 0.5));
  px(s.x, s.y, s.w, 2, map.palette.curb);
  for (let rx = s.x + 4; rx < s.x + s.w - 4; rx += 8) {
    px(rx, s.y + 4, 5, s.h - 8, BASE_PAL.ink);
    for (let ry = s.y + 6; ry < s.y + s.h - 6; ry += 4) {
      if (rand() < 0.65) {
        px(rx + 1, ry, 3, 1, rand() < 0.55 ? map.palette.accent1 : map.palette.accent2);
      }
    }
  }
}

function drawPitSurface(dc: DrawContext, s: SurfaceSpec): void {
  const { px, map, light } = dc;
  px(s.x, s.y, s.w, s.h, BASE_PAL.ink);
  px(s.x, s.y, s.w, 2, map.palette.accent1);
  px(s.x, s.y + s.h - 2, s.w, 2, map.palette.accent1);
  px(s.x, s.y, 2, s.h, map.palette.accent2);
  px(s.x + s.w - 2, s.y, 2, s.h, map.palette.accent2);
  px(s.x + 6, s.y + 6, s.w - 12, s.h - 12, map.palette.accent2, 0.22);
  light(s.x + s.w / 2, s.y + s.h / 2, Math.max(s.w, s.h) * 0.6, map.palette.accent1, 0.35);
}

function drawRooftopBlock(dc: DrawContext, x: number, y: number, w: number, h: number): void {
  const { px, rand, pick, map, light } = dc;
  const roof = mix(map.palette.bg, map.palette.surface, 0.72);
  const edge = map.palette.curb;
  px(x, y, w, h, roof);
  px(x, y, w, 1, edge);
  px(x, y, 1, h, edge);
  px(x + w - 1, y, 1, h, BASE_PAL.ink);
  const vents = Math.max(1, Math.floor(w / 14));
  for (let i = 0; i < vents; i += 1) {
    const gx = x + 3 + Math.floor(rand() * Math.max(1, w - 11));
    const gy = y + 3 + Math.floor(rand() * Math.max(1, h - 10));
    const k = rand();
    if (k < 0.4) {
      px(gx, gy, 7, 5, BASE_PAL.metal);
      px(gx + 1, gy + 1, 3, 3, BASE_PAL.ink);
      px(gx + 2, gy + 2, 1, 1, BASE_PAL.metalHi);
    } else if (k < 0.65) {
      const c = pick([map.palette.accent1, map.palette.accent3]);
      px(gx, gy, 3, 2, c, 0.8);
      light(gx + 1, gy + 1, 6, c, 0.3);
    } else if (k < 0.85) {
      px(gx, gy, 5, 6, mix(roof, map.palette.wall, 0.6));
      px(gx, gy, 5, 1, BASE_PAL.metalHi);
    } else {
      px(gx, gy, 1, 1, BASE_PAL.red);
      light(gx, gy, 4, BASE_PAL.red, 0.55);
    }
  }
}

function drawRooftopSurface(dc: DrawContext, s: SurfaceSpec): void {
  // North boundary walls (y === 0) are represented by the sky/horizon + north filler buildings
  // so distant skyline/cranes/clouds/stars remain crisp above building roofs.
  if (s.y === 0) {
    dc.px(s.x, Math.max(0, s.h - 4), s.w, 4, dc.map.palette.curb, 0.55);
    return;
  }
  // Avenue-grid mid-block and south-rooftops are drawn as detailed city blocks/rooftops below.
  if (dc.map.archetype === "avenue-grid" && s.label?.startsWith("mid-block")) {
    return;
  }
  drawRooftopBlock(dc, s.x, s.y, s.w, s.h);
  if (dc.map.archetype === "metro-concourse" && s.label === "south-tunnel-wall") {
    for (let x = s.x + 12; x < s.x + s.w - 12; x += 48) {
      dc.px(x, s.y + 4, 10, 2, dc.map.palette.accent2, 0.7);
    }
  }
}

const SURFACE_PAINTERS: Record<SurfaceKind, (dc: DrawContext, s: SurfaceSpec) => void> = {
  road: drawRoadSurface,
  sidewalk: drawSidewalkSurface,
  water: drawWaterSurface,
  pier: drawPierSurface,
  rail: (dc, s) => drawRailOrTrackSurface(dc, s, false),
  catwalk: (dc, s) => drawCatwalkOrBridgeSurface(dc, s, false),
  track: (dc, s) => drawRailOrTrackSurface(dc, s, true),
  bridge: (dc, s) => drawCatwalkOrBridgeSurface(dc, s, true),
  plaza: drawPlazaSurface,
  conduit: drawConduitSurface,
  "glass-deck": drawGlassDeckSurface,
  "cloud-void": (dc, s) => drawCloudOrStarVoidSurface(dc, s, false),
  pool: drawPoolSurface,
  terrace: drawTerraceSurface,
  "launch-ring": drawLaunchRingSurface,
  "star-void": (dc, s) => drawCloudOrStarVoidSurface(dc, s, true),
  sanctum: drawSanctumSurface,
  rooftop: drawRooftopSurface,
  obstacle: drawObstacleSurface,
  monolith: drawMonolithSurface,
  pit: drawPitSurface,
};

// ---------- Building primitives & filler buildings ----------

function drawHelipad(dc: DrawContext, cx: number, cy: number): void {
  const { px, text, light, map } = dc;
  for (let j = -7; j <= 7; j += 1) {
    for (let i = -7; i <= 7; i += 1) {
      const d = Math.hypot(i, j);
      if (d > 5.5 && d < 7) px(cx + i, cy + j, 1, 1, map.palette.accent3, 0.75);
    }
  }
  text("H", cx + 0.5, cy - 2, map.palette.accent3);
  light(cx, cy, 10, map.palette.accent3, 0.25);
}

function drawHoloPanel(
  dc: DrawContext,
  x: number,
  y: number,
  w: number,
  h: number,
  c1: string,
  c2: string,
): void {
  const { px, light } = dc;
  px(x - 1, y - 1, w + 2, h + 2, BASE_PAL.ink);
  for (let j = 0; j < h; j += 1) {
    px(x, y + j, w, 1, j % 2 ? c1 : c2, 0.25 + 0.5 * (j / Math.max(1, h)));
  }
  px(x, y, w, 1, c1);
  px(x, y + h - 1, w, 1, c2);
  light(x + w / 2, y + h / 2, w * 0.9, c1, 0.3);
}

function drawStorefront(
  dc: DrawContext,
  x: number,
  w: number,
  bot: number,
  c: string,
  door = true,
): void {
  const { px, light } = dc;
  px(x + 1, bot - 13, w - 2, 13, BASE_PAL.shop);
  px(x + 1, bot - 13, w - 2, 1, c);
  px(x + 2, bot - 10, w - 4, 8, c, 0.28);
  if (door) {
    px(x + w / 2 - 3, bot - 10, 6, 10, c, 0.6);
    px(x + w / 2 - 3, bot - 10, 6, 1, BASE_PAL.white, 0.75);
  }
  light(x + w / 2, bot + 2, w * 0.65, c, 0.3, 0.35);
}

function drawWindowGrid(
  dc: DrawContext,
  x: number,
  w: number,
  y0: number,
  y1: number,
  palette: readonly string[],
  litChance = 0.52,
  guaranteeOne = true,
): void {
  const { px, rand, pick, addWindow } = dc;
  let placedLit = false;
  for (let wy = y0; wy <= y1; wy += 6) {
    for (let wx = x + 3; wx + 3 <= x + w - 2; wx += 5) {
      const on = rand() < litChance || (guaranteeOne && !placedLit);
      const col = on ? pick(palette) : BASE_PAL.winOff;
      px(wx, wy, 3, 4, col);
      if (on) {
        placedLit = true;
        addWindow(wx, wy, col);
      }
    }
  }
}

function drawFillerBuilding(dc: DrawContext, x: number, w: number, top: number, bot: number): void {
  const { px, rand, pick, map, light, addWindow } = dc;
  const walls = [
    mix(map.palette.wall, BASE_PAL.ink, 0.15),
    mix(map.palette.wall, map.palette.surface, 0.25),
    mix(map.palette.bg, map.palette.surface, 0.6),
  ];
  const wall = pick(walls);
  const wins = [map.palette.accent1, map.palette.accent2, map.palette.accent3];
  const lit = 0.22 + rand() * 0.26;
  px(x, top, w, bot - top, wall);
  px(x, top, 1, bot - top, mix(wall, "#ffffff", 0.08));
  px(x + w - 1, top, 1, bot - top, BASE_PAL.ink);
  px(x, top, w, 2, mix(wall, "#ffffff", 0.15));
  px(x, top + 2, w, 1, BASE_PAL.ink);

  for (let wy = top + 5; wy <= bot - 19; wy += 6) {
    for (let wx = x + 3; wx + 3 <= x + w - 2; wx += 5) {
      const on = rand() < lit;
      const c = on ? pick(wins) : BASE_PAL.winOff;
      px(wx, wy, 3, 4, c);
      if (on) addWindow(wx, wy, c);
    }
  }
  drawStorefront(dc, x, w, bot, pick(wins), rand() < 0.6);

  if (top > 8) {
    const ax = x + 3 + Math.floor(rand() * Math.max(1, w - 6));
    px(ax, top - 7, 1, 7, BASE_PAL.metalHi);
    px(ax, top - 8, 1, 1, BASE_PAL.red);
    light(ax, top - 8, 4, BASE_PAL.red, 0.55);
  }
  if (w >= 14 && rand() < 0.48) {
    const c = pick(wins);
    const sx = x + w - 6;
    px(sx, top + 7, 4, Math.min(22, Math.max(8, bot - top - 20)), BASE_PAL.ink);
    for (let sy = top + 8; sy < Math.min(top + 28, bot - 16); sy += 4) {
      px(sx + 1, sy, 2, 2, c);
    }
    light(sx + 2, top + 16, 10, c, 0.3);
  } else if (w >= 26 && bot - top >= 36 && rand() < 0.5) {
    drawHoloPanel(dc, x + 4, top + 8, w - 12, 10, pick(wins), pick(wins));
  }
}

function splitInterval(
  rand: () => number,
  from: number,
  to: number,
  min: number,
  max: number,
): [number, number][] {
  const out: [number, number][] = [];
  let x = from;
  while (x < to) {
    let w = Math.min(to - x, min + Math.floor(rand() * (max - min + 1)));
    if (to - x - w < min) w = to - x;
    out.push([x, w]);
    x += w;
  }
  return out;
}

function computeHorizontalGaps(
  slots: readonly BuildingSlot[],
  spanStart: number,
  spanEnd: number,
  yMin: number,
  yMax: number,
  blockedSpans: readonly [number, number][] = [],
): [number, number][] {
  const used: [number, number][] = slots
    .filter((s) => s.top < yMax && s.bot > yMin)
    .map((s) => [s.x, s.x + s.w]);
  for (const b of blockedSpans) used.push(b);
  used.sort((a, b) => a[0] - b[0]);

  const out: [number, number][] = [];
  let cur = spanStart;
  for (const [a, b] of used) {
    if (a > cur) out.push([cur, Math.min(a, spanEnd)]);
    cur = Math.max(cur, b);
    if (cur >= spanEnd) break;
  }
  if (cur < spanEnd) out.push([cur, spanEnd]);
  return out.filter(([a, b]) => b - a >= 10);
}

function drawHarborCargoGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, rand, pick, map, addWindow } = dc;
  const top = 36 + Math.floor(rand() * 14);
  px(x + 1, top, w - 2, bot - top, mix(map.palette.wall, "#2b394a", 0.35));
  px(x + 1, top, w - 2, 2, map.palette.curb);
  // Stacked shipping containers
  const colors = [map.palette.accent1, map.palette.accent2, map.palette.accent3];
  for (let cy = bot - 12; cy >= top + 6; cy -= 11) {
    const c = pick(colors);
    px(x + 3, cy, w - 6, 9, mix(c, BASE_PAL.ink, 0.45));
    px(x + 3, cy, w - 6, 1, c);
    px(x + 5, cy + 3, 2, 3, c);
    addWindow(x + 5, cy + 3, c);
  }
}

function drawFoundryGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, map, light } = dc;
  const top = 20 + Math.floor(dc.rand() * 16);
  px(x + 1, top, w - 2, bot - top, mix(map.palette.wall, BASE_PAL.ink, 0.25));
  // Vertical furnace pipes and glowing pressure gauge
  for (let pxX = x + 4; pxX < x + w - 4; pxX += 6) {
    px(pxX, top + 2, 2, bot - top - 4, BASE_PAL.metal);
  }
  px(x + 3, bot - 12, w - 6, 4, map.palette.accent1, 0.7);
  light(x + w / 2, bot - 10, 10, map.palette.accent1, 0.28);
}

function drawTunnelAlcoveGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, map } = dc;
  const top = 16;
  px(x, top, w, bot - top, mix(map.palette.surface, BASE_PAL.ink, 0.35));
  px(x, top, w, 2, map.palette.curb);
  for (let ty = top + 8; ty < bot - 6; ty += 12) {
    px(x + 2, ty, w - 4, 1, map.palette.groundLine);
  }
  if (w >= 18) {
    px(x + 4, top + 16, w - 8, 12, BASE_PAL.ink);
    px(x + 6, top + 20, w - 12, 2, map.palette.accent1, 0.8);
    px(x + 6, top + 24, w - 12, 2, map.palette.accent2, 0.8);
  }
}

function drawServerWallGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, rand, map, addWindow } = dc;
  const top = 18;
  px(x + 1, top, w - 2, bot - top, mix(map.palette.bg, map.palette.surface, 0.6));
  for (let rx = x + 3; rx < x + w - 3; rx += 6) {
    px(rx, top + 4, 4, bot - top - 8, BASE_PAL.ink);
    for (let ry = top + 6; ry < bot - 6; ry += 5) {
      if (rand() < 0.6) {
        const col = rand() < 0.65 ? map.palette.accent1 : map.palette.accent2;
        px(rx + 1, ry, 2, 2, col);
        addWindow(rx + 1, ry, col);
      }
    }
  }
}

function drawSkywayParapetGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, map } = dc;
  // Open sky view above a low illuminated glass balustrade
  px(x, bot - 12, w, 12, mix(map.palette.surface, map.palette.accent1, 0.25), 0.75);
  px(x, bot - 12, w, 1, map.palette.accent1);
  px(x, bot - 2, w, 2, map.palette.curb);
}

function drawCorpoColonnadeGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, map } = dc;
  const top = 20;
  px(x + 1, top, w - 2, bot - top, mix(map.palette.wall, BASE_PAL.ink, 0.3));
  px(x + 1, top, w - 2, 2, map.palette.accent2, 0.8);
  for (let cx = x + 4; cx < x + w - 3; cx += 8) {
    px(cx, top + 4, 2, bot - top - 8, map.palette.curb);
  }
  px(x + 2, bot - 8, w - 4, 2, map.palette.accent1, 0.7);
}

function drawGantryFuelGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, map } = dc;
  const top = 26;
  px(x + 2, top, w - 4, bot - top, mix(map.palette.surface, BASE_PAL.ink, 0.4));
  px(x + 2, top, w - 4, 2, map.palette.accent2);
  if (w >= 18) {
    px(x + 5, top + 8, w - 10, 14, BASE_PAL.metal);
    px(x + 7, top + 12, w - 14, 3, map.palette.accent1, 0.8);
  }
}

function drawCitadelArcadeGap(dc: DrawContext, x: number, w: number, bot: number): void {
  const { px, map } = dc;
  const top = 22;
  px(x + 1, top, w - 2, bot - top, mix(map.palette.wall, "#2b2009", 0.35));
  px(x + 1, top, w - 2, 2, map.palette.accent1);
  for (let pxX = x + 4; pxX < x + w - 4; pxX += 8) {
    px(pxX, top + 4, 2, bot - top - 6, map.palette.accent1, 0.75);
  }
}

const NORTH_GAP_PAINTERS: Record<
  ArchetypeId,
  (dc: DrawContext, x: number, w: number, bot: number) => void
> = {
  "avenue-grid": (dc, x, w, bot) => drawFillerBuilding(dc, x, w, Math.floor(dc.rand() * 34), bot),
  "waterfront-piers": drawHarborCargoGap,
  "industrial-yard": drawFoundryGap,
  "metro-concourse": drawTunnelAlcoveGap,
  "plaza-courtyard": (dc, x, w, bot) =>
    drawFillerBuilding(dc, x, w, 16 + Math.floor(dc.rand() * 16), bot),
  "server-canyon": drawServerWallGap,
  "elevated-skyway": drawSkywayParapetGap,
  "terraced-courtyard": drawCorpoColonnadeGap,
  "launch-deck": drawGantryFuelGap,
  "citadel-sanctum": drawCitadelArcadeGap,
};

function drawNorthDistrictFillers(dc: DrawContext): void {
  const { geometry, map, rand } = dc;
  const northZones = geometry.buildingSlots.filter((s) => s.top < 40);
  if (northZones.length === 0) return;

  const bot = northZones[0]!.bot;
  let spanStart = 0;
  let spanEnd = ART_W;
  const blocked: [number, number][] = [];

  if (map.archetype === "avenue-grid") {
    blocked.push([160, 192]);
  } else if (map.archetype === "waterfront-piers") {
    spanEnd = 364;
  } else if (map.archetype === "elevated-skyway") {
    spanStart = 20;
    spanEnd = 400;
  }

  const gapPainter = NORTH_GAP_PAINTERS[map.archetype];
  const gaps = computeHorizontalGaps(northZones, spanStart, spanEnd, 0, bot, blocked);
  for (const [a, b] of gaps) {
    for (const [x, w] of splitInterval(rand, a, b, 14, 30)) {
      gapPainter(dc, x, w, bot);
    }
  }

  // Avenue-grid mid-block and helipad match Night City layout
  if (map.archetype === "avenue-grid") {
    for (const [a, b] of [
      [0, 160],
      [192, ART_W],
    ] as const) {
      for (const [x, w] of splitInterval(rand, a, b, 30, 60)) {
        drawRooftopBlock(dc, x, 234, w, ART_H - 234);
      }
    }
    drawHelipad(dc, 190 + 40, 234 + 18);

    const midGaps = computeHorizontalGaps(
      geometry.buildingSlots,
      0,
      ART_W,
      140,
      192,
      [[160, 192]],
    );
    for (const [a, b] of midGaps) {
      for (const [x, w] of splitInterval(rand, a, b, 14, 30)) {
        drawRooftopBlock(dc, x, 140, w, 10);
        drawFillerBuilding(dc, x, w, 150, 192);
      }
    }
  }
}

// ---------- Zone building architecture painters (all 51 archStyles + 10 NEXUS landmarks) ----------

function drawBuildingBase(
  dc: DrawContext,
  slot: BuildingSlot,
  wallColor: string,
): { bodyTop: number; bodyBot: number } {
  const { px, text, light, addSign } = dc;
  const { x, w, top, bot, neon, sign } = slot;
  px(x, top, w, bot - top, wallColor);
  px(x, top, 1, bot - top, mix(wallColor, "#ffffff", 0.1));
  px(x + w - 1, top, 1, bot - top, BASE_PAL.ink);
  px(x, top, w, 2, neon);
  px(x, top + 2, w, 1, BASE_PAL.ink);
  light(x + w / 2, top, w * 0.6, neon, 0.3);

  const plateW = Math.min(w - 2, Math.max(w - 6, sign.length * 4 + 2));
  const plateX = Math.round(x + w / 2 - plateW / 2);
  px(plateX, top + 4, plateW, 9, BASE_PAL.ink);
  text(sign, x + w / 2, top + 6, neon);
  addSign(x + w / 2, top + 8, sign.length * 4 + 8, neon);
  light(x + w / 2, top + 8, w * 0.7, neon, 0.42);

  return { bodyTop: top + 15, bodyBot: bot - 14 };
}

function drawAntenna(dc: DrawContext, ax: number, top: number, color: string, h = 10): void {
  dc.px(ax, top - h, 1, h, BASE_PAL.metalHi);
  dc.px(ax, top - h - 1, 1, 1, color);
  dc.light(ax, top - h - 1, 5, color, 0.55);
}

function drawDish(dc: DrawContext, dx: number, top: number, color: string): void {
  const dish: readonly (readonly [number, number, number])[] = [
    [2, 0, 5],
    [1, 1, 7],
    [0, 2, 9],
    [3, 3, 3],
    [4, 4, 1],
  ];
  for (const [ox, oy, dw] of dish) {
    dc.px(dx + ox, top - 7 + oy, dw, 1, BASE_PAL.metalHi);
  }
  dc.px(dx + 4, top - 3, 1, 3, BASE_PAL.metalHi);
  dc.px(dx + 4, top - 8, 1, 1, color);
  dc.light(dx + 4, top - 8, 5, color, 0.6);
}

function drawNexusMonument(dc: DrawContext, slot: BuildingSlot): void {
  const { px, map, text, light, beam, addSign, addWindow } = dc;
  const { x, w, top, bot, neon, sign } = slot;
  const wall = mix(map.palette.bg, "#1a0a14", 0.35);

  px(x, top, w, bot - top, wall);
  px(x, top, 1, bot - top, mix(wall, "#ffffff", 0.14));
  px(x + w - 1, top, 1, bot - top, BASE_PAL.ink);
  px(x, top, w, 2, neon);
  px(x, top + 2, w, 1, BASE_PAL.ink);

  for (let gy = top + 4; gy < bot - 16; gy += 4) {
    px(x + 1, gy, w - 2, 1, mix(wall, BASE_PAL.ink, 0.45));
  }

  for (const sx of [x + 4, x + w - 5]) {
    px(sx, top + 4, 1, bot - top - 20, neon);
    for (let gy = top + 8; gy < bot - 16; gy += 14) {
      light(sx, gy, 6, neon, 0.3);
      addWindow(sx, gy, neon);
    }
  }

  // Glowing NEXUS Eye emblem + skybeam + sign (compact vs tall tower proportions)
  const ex = x + w / 2;
  const height = bot - top;
  if (height < 70) {
    const signY = top + 6;
    px(x + 2, signY - 2, w - 4, 9, BASE_PAL.ink);
    text(sign, ex, signY, neon);
    light(ex, signY + 2, 14, neon, 0.38);
    addSign(ex, signY + 2, sign.length * 4 + 8, neon);

    const ey = Math.round((top + 13 + (bot - 13)) / 2);
    const rOuter = 4.5;
    for (let j = -5; j <= 5; j += 1) {
      for (let i = -5; i <= 5; i += 1) {
        const d = Math.hypot(i, j);
        if (d > rOuter - 1.6 && d < rOuter) {
          px(ex + i, ey + j, 1, 1, neon);
        }
      }
    }
    px(ex - 1, ey - 1, 2, 2, "#ffd0d8");
    light(ex, ey, 16, neon, 0.55);
    beam(ex, top, neon);
  } else {
    const ey = top + 20;
    const rOuter = w >= 40 ? 7.5 : 5.5;
    for (let j = -8; j <= 8; j += 1) {
      for (let i = -8; i <= 8; i += 1) {
        const d = Math.hypot(i, j);
        if (d > rOuter - 2 && d < rOuter) {
          px(ex + i, ey + j, 1, 1, neon);
        }
      }
    }
    px(ex - 1, ey - 1, 3, 3, "#ffd0d8");
    light(ex, ey, 20, neon, 0.55);
    beam(ex, top, neon);

    const signY = bot - 23;
    px(x + 2, signY - 2, w - 4, 9, BASE_PAL.ink);
    text(sign, ex, signY, neon);
    light(ex, signY + 2, 14, neon, 0.38);
    addSign(ex, signY + 2, sign.length * 4 + 8, neon);
  }

  // Archetype flair: lighthouse/citadel/beacon wing accents
  if (map.archetype === "citadel-sanctum") {
    px(x + 2, top - 4, w - 4, 4, map.palette.accent1, 0.85);
    light(ex, top - 2, 26, map.palette.accent1, 0.55);
  } else if (map.archetype === "launch-deck") {
    px(ex - 2, 0, 4, top, map.palette.accent2, 0.25);
  }

  drawStorefront(dc, x, w, bot, neon);
}

type ArchPainter = (dc: DrawContext, slot: BuildingSlot) => void;

function buildWallColor(map: MapDefinition, neon: string, tint = 0.2): string {
  return mix(map.palette.wall, neon, tint);
}

interface StandardFacadeOptions {
  wallColor?: string;
  tint?: number;
  windows?: (dc: DrawContext, slot: BuildingSlot) => readonly string[];
  litChance?: number;
}

function drawStandardFacade(
  dc: DrawContext,
  slot: BuildingSlot,
  opts: StandardFacadeOptions = {},
): void {
  const wall =
    opts.wallColor ?? buildWallColor(dc.map, slot.neon, opts.tint ?? 0.16);
  const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, wall);
  const winPalette = opts.windows
    ? opts.windows(dc, slot)
    : [slot.neon, dc.map.palette.accent1, dc.map.palette.accent2];
  drawWindowGrid(dc, slot.x, slot.w, bodyTop, bodyBot - 2, winPalette, opts.litChance ?? 0.6);
  drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
}

const ARCH_PAINTERS: Record<string, ArchPainter> = {
  market: (dc, slot) => {
    const { px, map, light } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(map, slot.neon, 0.16));
    drawWindowGrid(dc, slot.x, slot.w, bodyTop, bodyBot - 6, ["#ffb347", slot.neon, "#ffd36b"], 0.6);
    px(slot.x + 1, slot.bot - 18, slot.w - 2, 1, BASE_PAL.ink);
    for (let lx = slot.x + 3, i = 0; lx < slot.x + slot.w - 3; lx += 5, i += 1) {
      const lc = i % 2 ? slot.neon : BASE_PAL.red;
      px(lx, slot.bot - 17, 2, 3, lc);
      light(lx + 1, slot.bot - 16, 5, lc, 0.45);
    }
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  alley: (dc, slot) => {
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.14));
    drawHoloPanel(dc, slot.x + 4, bodyTop, 16, 12, slot.neon, dc.map.palette.accent1);
    drawHoloPanel(dc, slot.x + slot.w - 20, bodyTop, 16, 12, dc.map.palette.accent1, slot.neon);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 16, bodyBot - 4, [slot.neon, "#ff6fae"], 0.65);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  corp: (dc, slot) => {
    const { px, rand, pick, addWindow } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.18));
    for (let wy = bodyTop; wy < bodyBot - 2; wy += 4) {
      px(slot.x + 2, wy, slot.w - 4, 3, mix(dc.map.palette.sky, slot.neon, 0.14));
      for (let wx = slot.x + 2; wx + 3 <= slot.x + slot.w - 2; wx += 4) {
        if (rand() < 0.55) {
          const col = pick([slot.neon, BASE_PAL.white, "#7fe9ff"]);
          px(wx, wy, 3, 3, col, 0.85);
          addWindow(wx, wy, col);
        }
      }
    }
    for (let mx = slot.x + 2; mx < slot.x + slot.w - 2; mx += 8) {
      px(mx, bodyTop, 1, bodyBot - bodyTop, BASE_PAL.ink);
    }
    px(slot.x + 1, slot.bot - 13, slot.w - 2, 13, BASE_PAL.shop);
    px(slot.x + 1, slot.bot - 13, slot.w - 2, 1, slot.neon);
    px(slot.x + slot.w / 2 - 10, slot.bot - 11, 20, 11, slot.neon, 0.45);
  },

  media: (dc, slot) => {
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.14));
    const holoH = Math.min(20, Math.max(10, bodyBot - bodyTop - 4));
    drawHoloPanel(dc, slot.x + 4, bodyTop, slot.w - 8, holoH, slot.neon, dc.map.palette.accent2);
    dc.text("NEWS", slot.x + slot.w / 2, bodyTop + Math.floor(holoH / 2) - 2, BASE_PAL.white);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop, bodyBot - 4, [slot.neon, dc.map.palette.accent1], 0.35);
    drawAntenna(dc, slot.x + slot.w / 2, slot.top, BASE_PAL.red, 12);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  hub: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.12));
    drawWindowGrid(dc, slot.x, slot.w, bodyTop, bodyBot - 4, [slot.neon, dc.map.palette.accent1], 0.55);
    drawDish(dc, slot.x + slot.w - 14, slot.top, slot.neon);
    px(slot.x + 1, slot.bot - 13, slot.w - 2, 13, BASE_PAL.shop);
    px(slot.x + 1, slot.bot - 13, slot.w - 2, 1, slot.neon);
    const bays = slot.w >= 56 ? 3 : 2;
    const bw = Math.floor((slot.w - 6) / bays) - 2;
    for (let i = 0; i < bays; i += 1) {
      const bx = slot.x + 3 + i * (bw + 2);
      for (let sy = slot.bot - 11; sy < slot.bot; sy += 2) {
        px(bx, sy, bw, 1, i === 1 ? slot.neon : BASE_PAL.metal, i === 1 ? 0.65 : 1);
      }
    }
  },

  archive: (dc, slot) => {
    const { px, rand, addWindow } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.1));
    for (let wx = slot.x + 3; wx < slot.x + slot.w - 3; wx += 4) {
      px(wx, bodyTop, 1, Math.max(4, bodyBot - bodyTop), slot.neon, 0.75);
      for (let wy = bodyTop + 1; wy < bodyBot - 2; wy += 4) {
        if (rand() < 0.45) {
          px(wx + 2, wy, 1, 2, dc.map.palette.accent1);
          addWindow(wx + 2, wy, dc.map.palette.accent1);
        }
      }
    }
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  cafe: (dc, slot) => {
    const { px } = dc;
    drawStandardFacade(dc, slot, { tint: 0.15, windows: (d, s) => [s.neon, d.map.palette.accent1] });
    for (const mx of [slot.x + 4, slot.x + 10, slot.x + slot.w - 14, slot.x + slot.w - 8]) {
      px(mx, slot.bot - 9, 4, 3, dc.map.palette.accent1, 0.9);
      px(mx + 1, slot.bot - 6, 2, 1, BASE_PAL.metalHi);
    }
  },

  warehouse: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, mix(dc.map.palette.wall, "#2a3540", 0.4));
    for (let cx = slot.x + 3; cx < slot.x + slot.w - 3; cx += 4) {
      px(cx, bodyTop, 1, Math.max(4, bodyBot - bodyTop), BASE_PAL.ink, 0.45);
    }
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 2, bodyTop + 10, [slot.neon, "#ffd36b"], 0.6);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon, false);
    px(slot.x + 6, slot.bot - 10, slot.w - 12, 10, BASE_PAL.metal, 0.9);
    for (let sy = slot.bot - 9; sy < slot.bot; sy += 2) {
      px(slot.x + 7, sy, slot.w - 14, 1, BASE_PAL.metalHi, 0.5);
    }
  },

  radio: (dc, slot) => {
    drawStandardFacade(dc, slot, { windows: (d, s) => [s.neon, d.map.palette.accent3] });
    drawAntenna(dc, slot.x + 10, slot.top, slot.neon, 12);
    drawAntenna(dc, slot.x + slot.w - 10, slot.top, dc.map.palette.accent1, 9);
  },

  crane: (dc, slot) => {
    const { px } = dc;
    drawStandardFacade(dc, slot, { windows: (_d, s) => [s.neon, "#ffb703"] });
    px(slot.x + 4, slot.top - 10, 3, 10, BASE_PAL.metalHi);
    px(slot.x + 4, slot.top - 10, slot.w - 6, 2, slot.neon);
    px(slot.x + slot.w - 6, slot.top - 8, 1, 6, BASE_PAL.white);
  },

  kiosk: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.2));
    px(slot.x + 4, bodyTop, slot.w - 8, Math.max(4, bodyBot - bodyTop - 2), slot.neon, 0.25);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 1, bodyBot - 2, [slot.neon, BASE_PAL.white], 0.7);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  office: (dc, slot) => drawStandardFacade(dc, slot, { windows: (d, s) => [s.neon, d.map.palette.accent1, BASE_PAL.white] }),

  tower: (dc, slot) => {
    const { px } = dc;
    drawStandardFacade(dc, slot, { tint: 0.18, windows: (_d, s) => [s.neon, BASE_PAL.white], litChance: 0.65 });
    px(slot.x + 8, slot.top - 8, slot.w - 16, 8, dc.map.palette.wall);
    px(slot.x + 10, slot.top - 6, slot.w - 20, 3, slot.neon, 0.8);
    drawAntenna(dc, slot.x + slot.w / 2, slot.top - 8, slot.neon, 8);
  },

  gate: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.12));
    for (let sx = slot.x + 2; sx < slot.x + slot.w - 2; sx += 6) {
      px(sx, bodyTop, 3, 2, slot.neon);
    }
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 4, bodyBot - 2, [slot.neon, dc.map.palette.accent3], 0.55);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  gantry: (dc, slot) => {
    const { px } = dc;
    drawStandardFacade(dc, slot, { tint: 0.14, windows: (_d, s) => [s.neon, BASE_PAL.white] });
    px(slot.x + 2, slot.top - 6, 2, 6, BASE_PAL.metalHi);
    px(slot.x + slot.w - 4, slot.top - 6, 2, 6, BASE_PAL.metalHi);
    px(slot.x + 2, slot.top - 6, slot.w - 4, 2, slot.neon);
  },

  foundry: (dc, slot) => {
    const { px, light } = dc;
    drawStandardFacade(dc, slot, {
      wallColor: buildWallColor(dc.map, "#ff6b1a", 0.18),
      windows: (_d, s) => [s.neon, "#ffb703"],
      litChance: 0.65,
    });
    for (const sx of [slot.x + 8, slot.x + slot.w - 12]) {
      px(sx, slot.top - 10, 4, 10, BASE_PAL.metal);
      px(sx + 1, slot.top - 12, 2, 2, slot.neon, 0.75);
      light(sx + 2, slot.top - 11, 6, slot.neon, 0.35);
    }
  },

  workshop: (dc, slot) => drawStandardFacade(dc, slot, { tint: 0.14, windows: (_d, s) => [s.neon, "#ffb703"] }),

  lab: (dc, slot) => {
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.18));
    drawHoloPanel(dc, slot.x + 6, bodyTop, slot.w - 12, Math.max(8, bodyBot - bodyTop - 4), slot.neon, dc.map.palette.accent2);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 1, bodyBot - 2, [slot.neon, BASE_PAL.white], 0.55);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  vault: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, mix(dc.map.palette.bg, dc.map.palette.wall, 0.7));
    for (let vx = slot.x + 3; vx < slot.x + slot.w - 3; vx += 6) {
      px(vx, bodyTop, 2, Math.max(4, bodyBot - bodyTop), BASE_PAL.metalHi);
    }
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 2, bodyBot - 2, [slot.neon], 0.5);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  turnstile: (dc, slot) => {
    const { px } = dc;
    drawStandardFacade(dc, slot, { windows: (d, s) => [s.neon, d.map.palette.accent2] });
    for (let tx = slot.x + 6; tx < slot.x + slot.w - 6; tx += 10) {
      px(tx, slot.bot - 4, 2, 4, slot.neon);
    }
  },

  comms: (dc, slot) => {
    drawStandardFacade(dc, slot, { windows: (d, s) => [s.neon, d.map.palette.accent1] });
    drawAntenna(dc, slot.x + slot.w / 2, slot.top, slot.neon, 10);
  },

  speaker: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.18));
    px(slot.x + 5, bodyTop + 1, slot.w - 10, 6, BASE_PAL.ink);
    px(slot.x + 6, bodyTop + 2, slot.w - 12, 2, slot.neon, 0.85);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 8, bodyBot - 2, [slot.neon, dc.map.palette.accent1], 0.55);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  board: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.15));
    px(slot.x + 4, bodyTop, slot.w - 8, Math.max(8, bodyBot - bodyTop - 2), BASE_PAL.ink);
    for (let ry = bodyTop + 2; ry < bodyBot - 3; ry += 3) {
      px(slot.x + 6, ry, slot.w - 12, 1, ry % 6 === 0 ? slot.neon : dc.map.palette.accent2, 0.85);
    }
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 1, bodyBot - 2, [slot.neon], 0.5);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  stall: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.18));
    for (let sx = slot.x + 2; sx < slot.x + slot.w - 2; sx += 6) {
      px(sx, bodyTop, 3, 4, slot.neon, 0.9);
      px(sx + 3, bodyTop, 3, 4, dc.map.palette.accent3, 0.8);
    }
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 6, bodyBot - 2, [slot.neon, dc.map.palette.accent3], 0.65);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  arcade: (dc, slot) => {
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.22));
    drawHoloPanel(dc, slot.x + 4, bodyTop, slot.w - 8, Math.max(8, bodyBot - bodyTop - 4), slot.neon, dc.map.palette.accent2);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 2, bodyBot - 2, [slot.neon, dc.map.palette.accent1], 0.7);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  shop: (dc, slot) => drawStandardFacade(dc, slot, { litChance: 0.65 }),

  tent: (dc, slot) => {
    const { px } = dc;
    drawStandardFacade(dc, slot, {
      wallColor: mix(dc.map.palette.wall, slot.neon, 0.24),
      windows: (d, s) => [s.neon, d.map.palette.accent3],
    });
    px(slot.x + 6, slot.top - 4, slot.w - 12, 4, slot.neon, 0.75);
    px(slot.x + 12, slot.top - 7, slot.w - 24, 3, dc.map.palette.accent2, 0.85);
  },

  hall: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.14));
    for (let cx = slot.x + 4; cx < slot.x + slot.w - 4; cx += 10) {
      px(cx, bodyTop, 2, Math.max(4, bodyBot - bodyTop), dc.map.palette.accent2, 0.75);
    }
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 1, bodyBot - 2, [slot.neon, BASE_PAL.white], 0.6);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  rack: (dc, slot) => {
    const { px, rand, addWindow } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, mix(dc.map.palette.bg, dc.map.palette.surface, 0.75));
    for (let rx = slot.x + 4; rx < slot.x + slot.w - 4; rx += 7) {
      px(rx, bodyTop, 5, Math.max(4, bodyBot - bodyTop), BASE_PAL.ink);
      for (let ry = bodyTop + 1; ry < bodyBot - 1; ry += 3) {
        if (rand() < 0.7) {
          px(rx + 1, ry, 3, 1, slot.neon);
          addWindow(rx + 1, ry, slot.neon);
        }
      }
    }
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  node: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.16));
    const cx = slot.x + slot.w / 2;
    const cy = Math.floor((bodyTop + bodyBot) / 2);
    px(cx - 5, cy - 4, 10, 8, slot.neon, 0.45);
    px(cx - 2, cy - 2, 4, 4, BASE_PAL.white);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop, bodyBot - 2, [slot.neon, dc.map.palette.accent1], 0.5);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  monolith: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, mix(dc.map.palette.bg, "#0a161a", 0.6));
    px(slot.x + 6, bodyTop, slot.w - 12, Math.max(4, bodyBot - bodyTop), BASE_PAL.ink);
    px(slot.x + slot.w / 2 - 1, bodyTop, 2, Math.max(4, bodyBot - bodyTop), slot.neon, 0.85);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 2, bodyBot - 2, [slot.neon, dc.map.palette.accent2], 0.55);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  deck: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.16));
    px(slot.x + 2, bodyTop, slot.w - 4, 3, slot.neon, 0.45);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 4, bodyBot - 2, [slot.neon, BASE_PAL.white], 0.68);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  terminal: (dc, slot) => {
    const { px } = dc;
    drawStandardFacade(dc, slot, { windows: (d, s) => [s.neon, d.map.palette.accent1], litChance: 0.65 });
    px(slot.x + 4, slot.top - 5, slot.w - 8, 5, dc.map.palette.surface);
    px(slot.x + 6, slot.top - 4, slot.w - 12, 2, slot.neon);
  },

  lounge: (dc, slot) => drawStandardFacade(dc, slot, { tint: 0.18, windows: (_d, s) => [s.neon, "#ffd166", BASE_PAL.white], litChance: 0.72 }),

  beacon: (dc, slot) => {
    drawStandardFacade(dc, slot, { tint: 0.2, windows: (_d, s) => [s.neon, BASE_PAL.white] });
    drawAntenna(dc, slot.x + slot.w / 2, slot.top, slot.neon, 14);
    dc.beam(slot.x + slot.w / 2, slot.top, slot.neon);
  },

  gallery: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, mix(dc.map.palette.surface, slot.neon, 0.24));
    px(slot.x + 3, bodyTop, slot.w - 6, Math.max(4, bodyBot - bodyTop), slot.neon, 0.22);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 1, bodyBot - 2, [slot.neon, BASE_PAL.white], 0.7);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  press: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.16));
    px(slot.x + 2, bodyTop, slot.w - 4, 4, BASE_PAL.ink);
    px(slot.x + 4, bodyTop + 1, slot.w - 8, 2, slot.neon);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 5, bodyBot - 2, [slot.neon, dc.map.palette.accent2], 0.6);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  penthouse: (dc, slot) => {
    dc.px(slot.x + 2, slot.top - 3, slot.w - 4, 3, dc.map.palette.accent2);
    drawStandardFacade(dc, slot, { tint: 0.2, windows: (_d, s) => [s.neon, "#ffd166", BASE_PAL.white], litChance: 0.75 });
  },

  lobby: (dc, slot) => drawStandardFacade(dc, slot, { tint: 0.14, litChance: 0.65 }),

  spire: (dc, slot) => {
    dc.px(slot.x + slot.w / 2 - 3, slot.top - 10, 6, 10, dc.map.palette.wall);
    drawAntenna(dc, slot.x + slot.w / 2, slot.top - 10, slot.neon, 8);
    drawStandardFacade(dc, slot, { tint: 0.14, windows: (_d, s) => [s.neon, BASE_PAL.white], litChance: 0.65 });
  },

  annex: (dc, slot) => drawStandardFacade(dc, slot, { tint: 0.14 }),
  wing: (dc, slot) => drawStandardFacade(dc, slot, { tint: 0.14 }),

  dish: (dc, slot) => {
    drawDish(dc, slot.x + slot.w / 2 - 4, slot.top, slot.neon);
    drawStandardFacade(dc, slot);
  },

  airlock: (dc, slot) => {
    drawStandardFacade(dc, slot, { windows: (d, s) => [s.neon, d.map.palette.accent3] });
    dc.px(slot.x + slot.w / 2 - 5, slot.bot - 12, 10, 12, BASE_PAL.metalHi, 0.45);
  },

  radar: (dc, slot) => {
    dc.px(slot.x + slot.w / 2 - 5, slot.top - 5, 10, 5, BASE_PAL.metalHi);
    drawAntenna(dc, slot.x + slot.w / 2, slot.top - 5, slot.neon, 6);
    drawStandardFacade(dc, slot);
  },

  bay: (dc, slot) => drawStandardFacade(dc, slot, { windows: (d, s) => [s.neon, d.map.palette.accent3] }),

  command: (dc, slot) => {
    const { px } = dc;
    const { bodyTop, bodyBot } = drawBuildingBase(dc, slot, buildWallColor(dc.map, slot.neon, 0.2));
    px(slot.x + 3, bodyTop, slot.w - 6, 6, slot.neon, 0.35);
    drawWindowGrid(dc, slot.x, slot.w, bodyTop + 7, bodyBot - 2, [slot.neon, BASE_PAL.white], 0.68);
    drawStorefront(dc, slot.x, slot.w, slot.bot, slot.neon);
  },

  citadel: (dc, slot) => {
    for (let cx = slot.x + 2; cx < slot.x + slot.w - 3; cx += 6) {
      dc.px(cx, slot.top - 4, 3, 4, dc.map.palette.accent1);
    }
    drawStandardFacade(dc, slot, {
      wallColor: mix(dc.map.palette.wall, "#3d2c0a", 0.35),
      windows: (d, s) => [s.neon, d.map.palette.accent3],
      litChance: 0.65,
    });
  },

  sanctum: (dc, slot) => {
    dc.px(slot.x + 8, slot.top - 6, slot.w - 16, 6, dc.map.palette.accent1, 0.75);
    drawStandardFacade(dc, slot, {
      wallColor: mix(dc.map.palette.wall, "#2b2009", 0.3),
      windows: (d, s) => [s.neon, d.map.palette.accent1],
      litChance: 0.65,
    });
  },

  forge: (dc, slot) =>
    drawStandardFacade(dc, slot, {
      wallColor: mix(dc.map.palette.wall, "#3b1414", 0.35),
      windows: (d, s) => [s.neon, d.map.palette.accent1],
      litChance: 0.65,
    }),

  rotunda: (dc, slot) => {
    dc.px(slot.x + 6, slot.top - 5, slot.w - 12, 5, dc.map.palette.accent1, 0.65);
    dc.px(slot.x + 12, slot.top - 8, slot.w - 24, 3, BASE_PAL.white, 0.8);
    drawStandardFacade(dc, slot, {
      wallColor: mix(dc.map.palette.wall, "#2b2416", 0.3),
      windows: (d, s) => [s.neon, d.map.palette.accent1],
      litChance: 0.65,
    });
  },
};

function drawBuildingSlot(dc: DrawContext, slot: BuildingSlot): void {
  if (slot.kind === "nexus" || slot.archStyle === "nexus-terminal") {
    drawNexusMonument(dc, slot);
    return;
  }
  const painter = ARCH_PAINTERS[slot.archStyle] ?? ARCH_PAINTERS["office"]!;
  painter(dc, slot);
}

// ---------- Biome props & static non-game traffic/actors/ambient ----------

function drawStreetLamp(dc: DrawContext, x: number, base: number, color: string, h = 22): void {
  const { px, light } = dc;
  px(x, base - h, 1, h, BASE_PAL.metalHi);
  px(x, base - h, 4, 1, BASE_PAL.metalHi);
  px(x + 3, base - h + 1, 2, 1, BASE_PAL.white);
  light(x + 4, base - h + 2, 9, color, 0.5);
  light(x + 4, base, 14, color, 0.2, 0.35);
}

function drawVending(dc: DrawContext, x: number, base: number, color: string): void {
  const { px, light } = dc;
  px(x, base - 12, 7, 12, "#1d1b33");
  px(x + 1, base - 11, 5, 6, color, 0.85);
  px(x + 1, base - 4, 5, 2, BASE_PAL.ink);
  light(x + 3, base - 6, 10, color, 0.35);
}

function drawDistrictProps(dc: DrawContext): void {
  const { map, px, light } = dc;
  if (map.archetype === "avenue-grid") {
    for (const x of [26, 90, 150, 196, 262, 330, 384]) {
      drawStreetLamp(dc, x, 110, map.palette.accent1);
    }
    for (const x of [70, 148, 198, 262, 330, 390]) {
      drawStreetLamp(dc, x, 204, map.palette.accent1);
    }
    drawVending(dc, 146, 108, map.palette.accent1);
    drawVending(dc, 64, 204, map.palette.accent2);
    drawVending(dc, 258, 108, map.palette.accent3);
    for (const [sx, sy] of [
      [120, 220],
      [300, 128],
    ] as const) {
      for (const [dx, dy, r] of [
        [0, 0, 3],
        [1, -4, 4],
        [-1, -9, 5],
        [1, -15, 5],
      ] as const) {
        px(sx + dx - r / 2, sy + dy, r, 3, "#c8d4ff", 0.1);
      }
    }
    return;
  }

  // Place subtle accent bollards along each zone's curb edge so every map has grounded street detail
  for (const slot of dc.geometry.buildingSlots) {
    const bx = slot.x + 2;
    const by = slot.bot - 1;
    px(bx, by - 4, 2, 4, map.palette.curb);
    px(bx, by - 5, 2, 1, slot.neon);
    light(bx + 1, by - 4, 6, slot.neon, 0.3);
  }
}

function drawStaticTrafficEntity(
  dc: DrawContext,
  x: number,
  y: number,
  dir: 1 | -1,
  color: string,
  kind: TrafficKind,
): void {
  const { px, light, map } = dc;
  if (kind === "hover-car" || kind === "shuttle-pod") {
    const front = dir > 0 ? x + 15 : x;
    const back = dir > 0 ? x : x + 15;
    light(x + 8, y + 8, 12, color, 0.35, 0.35);
    px(x, y + 1, 16, 6, "#22203a");
    px(x + 1, y + 1, 14, 1, "#3a3660");
    px(x + 4, y + 2, 8, 3, mix(color, BASE_PAL.ink, 0.5));
    px(dir > 0 ? x + 11 : x + 4, y + 2, 1, 3, "#7fe9ff", 0.7);
    px(front, y + 2, 1, 1, BASE_PAL.white);
    px(front, y + 5, 1, 1, BASE_PAL.white);
    px(back, y + 2, 1, 1, BASE_PAL.red);
    px(back, y + 5, 1, 1, BASE_PAL.red);
    px(x + 1, y + 7, 14, 1, color);
    return;
  }
  if (kind === "barge") {
    px(x, y, 28, 9, "#1c2836");
    px(x + 2, y + 2, 10, 5, map.palette.accent2, 0.8);
    px(x + 14, y + 2, 9, 5, color, 0.8);
    light(x + 14, y + 5, 14, color, 0.3);
    return;
  }
  if (kind === "metro-train" || kind === "monorail") {
    px(x, y, 42, 8, "#20243a");
    px(x + 2, y + 2, 38, 2, color, 0.85);
    px(dir > 0 ? x + 40 : x, y + 2, 2, 4, BASE_PAL.white);
    light(x + 21, y + 4, 18, color, 0.35);
    return;
  }
  if (kind === "rail-cart") {
    px(x, y, 16, 7, "#2c2934");
    px(x + 2, y + 1, 12, 4, color, 0.75);
    light(x + 8, y + 4, 10, color, 0.35);
    return;
  }
  if (kind === "nexus-ring") {
    px(x + 2, y, 8, 2, color, 0.8);
    px(x, y + 2, 12, 2, map.palette.accent3, 0.7);
    light(x + 6, y + 2, 10, color, 0.4);
    return;
  }
  // delivery-drone, data-pulse, patrol-drone
  px(x, y, 8, 4, color, 0.85);
  px(x + 2, y + 1, 4, 2, BASE_PAL.white);
  light(x + 4, y + 2, 8, color, 0.4);
}

function drawStaticAmbientParticles(dc: DrawContext, kind: AmbientKind): void {
  const { px, rand, map } = dc;
  const col = map.ambient.particleColor;
  const count = Math.min(220, Math.max(40, map.ambient.particleCount));

  for (let i = 0; i < count; i += 1) {
    const x = rand() * ART_W;
    const y = rand() * ART_H;
    if (kind === "rain" || kind === "data-streams") {
      px(x, y, 1, 3 + Math.floor(rand() * 3), col, 0.18);
    } else if (kind === "clouds" || kind === "harbor-mist") {
      px(x, y, 8 + Math.floor(rand() * 14), 2, col, 0.1);
    } else if (kind === "laser-grid") {
      px(x, y, 12 + Math.floor(rand() * 18), 1, col, 0.18);
    } else {
      px(x, y, i % 4 === 0 ? 2 : 1, i % 4 === 0 ? 2 : 1, col, 0.32);
    }
  }
}

function drawShadowEllipse(
  ctx: CanvasRenderingContext2D,
  cx: number,
  cy: number,
  rx: number,
  ry: number,
  alpha: number,
): void {
  if (typeof ctx.beginPath === "function" && typeof ctx.ellipse === "function" && typeof ctx.fill === "function") {
    ctx.fillStyle = `rgba(0,0,0,${alpha})`;
    ctx.beginPath();
    ctx.ellipse(cx * SCALE, cy * SCALE, rx * SCALE, ry * SCALE, 0, 0, Math.PI * 2);
    ctx.fill();
  }
}

function applyLightPass(dc: DrawContext): void {
  const { ctx, lights } = dc;
  if (typeof ctx.createRadialGradient !== "function" || typeof ctx.createLinearGradient !== "function") {
    return;
  }

  ctx.globalCompositeOperation = "lighter";
  for (const l of lights) {
    if (l.beam) {
      const g = ctx.createLinearGradient(0, l.y * SCALE, 0, 0);
      g.addColorStop(0, rgba(l.c, 0.35));
      g.addColorStop(1, rgba(l.c, 0));
      ctx.fillStyle = g;
      ctx.fillRect((l.x - 3) * SCALE, 0, 6 * SCALE, l.y * SCALE);
      continue;
    }
    ctx.save();
    ctx.translate(l.x * SCALE, l.y * SCALE);
    ctx.scale(1, l.sy);
    const g = ctx.createRadialGradient(0, 0, 0, 0, 0, l.r * SCALE);
    g.addColorStop(0, rgba(l.c, l.a));
    g.addColorStop(1, rgba(l.c, 0));
    ctx.fillStyle = g;
    ctx.fillRect(-l.r * SCALE, -l.r * SCALE, l.r * 2 * SCALE, l.r * 2 * SCALE);
    ctx.restore();
  }
  ctx.globalCompositeOperation = "source-over";
}

function drawStaticActors(dc: DrawContext, mode: "map" | "scene"): void {
  const { ctx, map } = dc;
  const actors: { key: PersonKey; at: readonly [number, number] }[] = [];

  if (mode === "scene") {
    for (const npc of map.npcs.slice(0, 2)) {
      actors.push({ key: npc.key, at: npc.at });
    }
    actors.push({ key: "dung", at: [map.spawn[0] - 10, map.spawn[1]] });
  } else {
    for (const npc of map.npcs) {
      actors.push({ key: npc.key, at: npc.at });
    }
    actors.push({ key: "dung", at: map.spawn });
  }

  for (const actor of actors) {
    const ax = Math.round(actor.at[0]);
    const ay = Math.round(actor.at[1]);
    drawShadowEllipse(ctx, ax, ay - 0.5, 5, 1.5, 0.45);
    drawPerson(ctx, actor.key, (ax - 8) * SCALE, (ay - 16) * SCALE, SCALE);
  }

  // Birdie scout drone hovering near player
  const bx = Math.round(map.spawn[0] + 10);
  const by = Math.round(map.spawn[1] - 20);
  drawShadowEllipse(ctx, bx + 6, by + 18, 4, 1.2, 0.35);
  drawGrid(ctx, ART.bird, ART_PAL, bx * SCALE, by * SCALE, SCALE);
}

export function drawMapCanvas(
  canvas: HTMLCanvasElement,
  map: MapDefinition,
  mode: MapRenderMode,
): LiveMapFeatures {
  canvas.width = ART_W * SCALE;
  canvas.height = ART_H * SCALE;

  const geometry = buildLayoutGeometry(map);
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    return {
      signs: [],
      windows: [],
      trafficLanes: geometry.trafficLanes,
    };
  }

  ctx.imageSmoothingEnabled = false;
  const dc = createDrawContext(ctx, map, geometry);

  // 1. Full-canvas biome backdrop so partitioned void/chasm areas have zero blank gaps
  BACKDROP_PAINTERS[map.archetype](dc);

  // 2. All archetype surfaces derived from LayoutGeometry
  for (const surface of geometry.surfaces) {
    SURFACE_PAINTERS[surface.kind](dc, surface);
  }

  // 3. North block fillers & rooftops around building slots
  drawNorthDistrictFillers(dc);

  // 4. All non-occluding zone/nexus buildings sorted back-to-front by base Y
  const orderedSlots = [...geometry.buildingSlots].sort((a, b) => {
    if (Boolean(a.occludesBehind) !== Boolean(b.occludesBehind)) {
      return a.occludesBehind ? 1 : -1;
    }
    return a.bot - b.bot;
  });

  for (const slot of orderedSlots) {
    if (!slot.occludesBehind) {
      drawBuildingSlot(dc, slot);
    }
  }

  // 5. District props and static non-game traffic behind occluding landmarks
  drawDistrictProps(dc);
  if (mode !== "game") {
    geometry.trafficLanes.forEach((lane, idx) => {
      const tx = Math.round(((idx * 97 + 48) % (ART_W - 40)) + 16);
      drawStaticTrafficEntity(dc, tx, lane.y, lane.dir, lane.color, lane.kind);
    });
  }

  // 6. Occluding foreground landmarks (e.g. Night City NEXUS Tower standing over the north road)
  for (const slot of orderedSlots) {
    if (slot.occludesBehind) {
      drawBuildingSlot(dc, slot);
    }
  }

  // 7. Additive light pass
  applyLightPass(dc);

  // 8. Static NPCs, player, Birdie, and ambient weather overlay in map/scene previews
  if (mode !== "game") {
    drawStaticActors(dc, mode);
    drawStaticAmbientParticles(dc, map.ambient.kind);
  }

  return dc.live;
}
