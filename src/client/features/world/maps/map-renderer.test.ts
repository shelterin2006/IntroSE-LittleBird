import { describe, expect, it, vi } from "vitest";
import { ART_H, ART_W, SCALE } from "../art/palette";
import { buildLayoutGeometry } from "./layout-archetypes";
import { drawMapCanvas, type MapRenderMode } from "./map-renderer";
import { MAP_DEFINITIONS } from "./registry";
import type { MapDefinition } from "./types";

interface RecordedFill {
  x: number;
  y: number;
  w: number;
  h: number;
  fillStyle: unknown;
  alpha: number;
}

interface CanvasRecorder {
  canvas: HTMLCanvasElement;
  ctx: CanvasRenderingContext2D;
  fills: RecordedFill[];
  colors: Set<string>;
  gradientStops: Set<string>;
  compositeOps: Set<string>;
  ellipses: number;
}

function createMockCanvasRecorder(): CanvasRecorder {
  const fills: RecordedFill[] = [];
  const colors = new Set<string>();
  const gradientStops = new Set<string>();
  const compositeOps = new Set<string>();
  let ellipses = 0;
  let currentFillStyle: unknown = "#000000";
  let currentAlpha = 1;
  let currentComposite = "source-over";

  const makeGradient = () => ({
    addColorStop: (_offset: number, color: string) => {
      gradientStops.add(color.toLowerCase());
    },
  });

  const ctx = {
    imageSmoothingEnabled: true,
    get fillStyle() {
      return currentFillStyle;
    },
    set fillStyle(value: unknown) {
      currentFillStyle = value;
      if (typeof value === "string") {
        colors.add(value.toLowerCase());
      }
    },
    get globalAlpha() {
      return currentAlpha;
    },
    set globalAlpha(value: number) {
      currentAlpha = value;
    },
    get globalCompositeOperation() {
      return currentComposite;
    },
    set globalCompositeOperation(value: string) {
      currentComposite = value;
      compositeOps.add(value);
    },
    fillRect(x: number, y: number, w: number, h: number) {
      fills.push({ x, y, w, h, fillStyle: currentFillStyle, alpha: currentAlpha });
      if (typeof currentFillStyle === "string") {
        colors.add(currentFillStyle.toLowerCase());
      }
    },
    clearRect: vi.fn(),
    save: vi.fn(),
    restore: vi.fn(),
    translate: vi.fn(),
    scale: vi.fn(),
    beginPath: vi.fn(),
    ellipse: vi.fn(() => {
      ellipses += 1;
    }),
    arc: vi.fn(),
    fill: vi.fn(),
    createRadialGradient: vi.fn(makeGradient),
    createLinearGradient: vi.fn(makeGradient),
  } as unknown as CanvasRenderingContext2D;

  const canvas = {
    width: 0,
    height: 0,
    getContext: vi.fn((type: string) => (type === "2d" ? ctx : null)),
  } as unknown as HTMLCanvasElement;

  return {
    canvas,
    ctx,
    fills,
    colors,
    gradientStops,
    compositeOps,
    get ellipses() {
      return ellipses;
    },
  };
}

describe("drawMapCanvas multi-map procedural pixel-art renderer", () => {
  it.each(MAP_DEFINITIONS.map((m): [string, MapDefinition] => [m.id, m]))(
    "renders %s in game mode at 1296x816 with signs, lit windows, and matching traffic lanes",
    (_mapId, mapDef) => {
      const recorder = createMockCanvasRecorder();
      const features = drawMapCanvas(recorder.canvas, mapDef, "game");

      expect(recorder.canvas.width).toBe(27 * 48);
      expect(recorder.canvas.height).toBe(17 * 48);
      expect(recorder.canvas.width).toBe(ART_W * SCALE);
      expect(recorder.canvas.height).toBe(ART_H * SCALE);
      expect(recorder.ctx.imageSmoothingEnabled).toBe(false);

      // Base full-canvas backdrop fill must occur first so void/chasm tiles never leave blank gaps.
      expect(recorder.fills.length).toBeGreaterThan(200);
      expect(recorder.fills[0]).toMatchObject({
        x: 0,
        y: 0,
        w: ART_W * SCALE,
        h: ART_H * SCALE,
      });

      // All 7 zones + NEXUS landmark (+ Night City's Sim Room) produce neon signs, and buildings have lit windows.
      expect(features.signs).toHaveLength(mapDef.simRoom ? 9 : 8);
      if (mapDef.simRoom) {
        expect(features.signs.map((s) => s[3].toLowerCase())).toContain(mapDef.simRoom.neon.toLowerCase());
      }
      expect(features.signs.map((s) => s[3].toLowerCase())).toContain(
        mapDef.nexusLandmark.neon.toLowerCase(),
      );
      for (const zone of mapDef.zones) {
        expect(features.signs.map((s) => s[3].toLowerCase())).toContain(zone.neon.toLowerCase());
      }
      for (const [cx, cy, w, color] of features.signs) {
        expect(cx).toBeGreaterThan(0);
        expect(cx).toBeLessThan(ART_W);
        expect(cy).toBeGreaterThan(0);
        expect(cy).toBeLessThan(ART_H);
        expect(w).toBeGreaterThan(0);
        expect(color).toMatch(/^#[0-9a-f]{6}$/i);
      }

      expect(features.windows.length).toBeGreaterThan(0);
      for (const [wx, wy, color] of features.windows) {
        expect(wx).toBeGreaterThanOrEqual(0);
        expect(wx).toBeLessThan(ART_W);
        expect(wy).toBeGreaterThanOrEqual(0);
        expect(wy).toBeLessThan(ART_H);
        expect(color).toMatch(/^#[0-9a-f]{6}$/i);
      }

      const expectedGeometry = buildLayoutGeometry(mapDef);
      expect(features.trafficLanes).toEqual(expectedGeometry.trafficLanes);

      // Palette colors from this map definition are actually applied on the canvas.
      expect(recorder.colors.has(mapDef.palette.surface.toLowerCase())).toBe(true);
      expect(recorder.colors.has(mapDef.palette.accent1.toLowerCase())).toBe(true);
    },
  );

  it("produces distinct fill color signatures across all 10 maps instead of recoloring one template", () => {
    const colorSignatures = new Map<string, string>();
    const fillCounts = new Set<number>();

    for (const mapDef of MAP_DEFINITIONS) {
      const recorder = createMockCanvasRecorder();
      drawMapCanvas(recorder.canvas, mapDef, "game");

      const sortedPalette = [...recorder.colors].sort().join(",");
      colorSignatures.set(mapDef.id, sortedPalette);
      fillCounts.add(recorder.fills.length);
    }

    // Every map produces a unique color set and varied surface/building draw counts.
    expect(new Set(colorSignatures.values()).size).toBe(10);
    expect(fillCounts.size).toBeGreaterThan(5);
  });

  it("renders map and scene modes cleanly for all 10 maps with static actors and ambient cues", () => {
    const modes: MapRenderMode[] = ["map", "scene"];

    for (const mapDef of MAP_DEFINITIONS) {
      const gameRec = createMockCanvasRecorder();
      drawMapCanvas(gameRec.canvas, mapDef, "game");

      for (const mode of modes) {
        const rec = createMockCanvasRecorder();
        const features = drawMapCanvas(rec.canvas, mapDef, mode);

        expect(rec.canvas.width).toBe(1296);
        expect(rec.canvas.height).toBe(816);
        expect(features.signs.length).toBeGreaterThanOrEqual(7);
        expect(features.windows.length).toBeGreaterThan(0);
        // Static actors (shadow ellipses) + ambient particles + static traffic add draw ops beyond game mode.
        expect(rec.fills.length).toBeGreaterThan(gameRec.fills.length);
        expect(rec.ellipses).toBeGreaterThan(0);
        expect(rec.compositeOps.has("lighter")).toBe(true);
      }
    }
  });

  it("handles a missing 2D context gracefully while preserving canvas dimensions and traffic lanes", () => {
    const mapDef = MAP_DEFINITIONS[0]!;
    const nullCanvas = {
      width: 0,
      height: 0,
      getContext: vi.fn(() => null),
    } as unknown as HTMLCanvasElement;

    const features = drawMapCanvas(nullCanvas, mapDef, "map");

    expect(nullCanvas.width).toBe(1296);
    expect(nullCanvas.height).toBe(816);
    expect(features.signs).toEqual([]);
    expect(features.windows).toEqual([]);
    expect(features.trafficLanes).toEqual(buildLayoutGeometry(mapDef).trafficLanes);
  });
});
