import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { SCALE } from "../art/palette";
import { buildLayoutGeometry } from "../maps/layout-archetypes";
import type { LiveMapFeatures } from "../maps/map-renderer";
import { MAP_DEFINITIONS } from "../maps/registry";
import type { MapDefinition } from "../maps/types";

vi.mock("phaser", () => {
  const PhaserMock = { BlendModes: { ADD: 1 } };
  return { default: PhaserMock, ...PhaserMock };
});

import { createAmbientEffects } from "./ambient-effects";

interface MockDisplayObject {
  kind: "image" | "rectangle";
  x: number;
  y: number;
  width: number;
  height: number;
  depth: number;
  alpha: number;
  visible: boolean;
  blendMode: number;
  scaleX: number;
  scaleY: number;
  destroyed: boolean;
  setOrigin: ReturnType<typeof vi.fn>;
  setBlendMode: ReturnType<typeof vi.fn>;
  setDisplaySize: ReturnType<typeof vi.fn>;
  setDepth: ReturnType<typeof vi.fn>;
  setAlpha: ReturnType<typeof vi.fn>;
  setVisible: ReturnType<typeof vi.fn>;
  setPosition: ReturnType<typeof vi.fn>;
  setScale: ReturnType<typeof vi.fn>;
  destroy: ReturnType<typeof vi.fn>;
}

function createMockScene() {
  const objects: MockDisplayObject[] = [];
  const textures = new Map<string, HTMLCanvasElement>();
  const removedTextures: string[] = [];

  const makeObj = (
    kind: "image" | "rectangle",
    x: number,
    y: number,
    width = 0,
    height = 0,
    alpha = 1,
  ): MockDisplayObject => {
    const obj: MockDisplayObject = {
      kind,
      x,
      y,
      width,
      height,
      depth: 0,
      alpha,
      visible: true,
      blendMode: 0,
      scaleX: 1,
      scaleY: 1,
      destroyed: false,
      setOrigin: vi.fn(() => obj),
      setBlendMode: vi.fn((mode: number) => {
        obj.blendMode = mode;
        return obj;
      }),
      setDisplaySize: vi.fn((w: number, h: number) => {
        obj.width = w;
        obj.height = h;
        return obj;
      }),
      setDepth: vi.fn((d: number) => {
        obj.depth = d;
        return obj;
      }),
      setAlpha: vi.fn((a: number) => {
        obj.alpha = a;
        return obj;
      }),
      setVisible: vi.fn((v: boolean) => {
        obj.visible = v;
        return obj;
      }),
      setPosition: vi.fn((nx: number, ny: number) => {
        obj.x = nx;
        obj.y = ny;
        return obj;
      }),
      setScale: vi.fn((sx: number, sy = sx) => {
        obj.scaleX = sx;
        obj.scaleY = sy;
        return obj;
      }),
      destroy: vi.fn(() => {
        obj.destroyed = true;
      }),
    };
    objects.push(obj);
    return obj;
  };

  const scene = {
    add: {
      image: vi.fn((x: number, y: number) => makeObj("image", x, y)),
      rectangle: vi.fn((x: number, y: number, w: number, h: number, _c: number, a = 1) =>
        makeObj("rectangle", x, y, w, h, a),
      ),
    },
    textures: {
      exists: vi.fn((key: string) => textures.has(key)),
      addCanvas: vi.fn((key: string, canvas: HTMLCanvasElement) => {
        textures.set(key, canvas);
        return canvas;
      }),
      remove: vi.fn((key: string) => {
        textures.delete(key);
        removedTextures.push(key);
      }),
    },
  };

  return { scene, objects, textures, removedTextures };
}

describe("createAmbientEffects across all 10 maps", () => {
  beforeEach(() => {
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it.each(MAP_DEFINITIONS.map((m): [string, MapDefinition] => [m.id, m]))(
    "spawns %s ambient particles, traffic movers, signs/windows, updates cleanly, and destroys all objects & textures",
    (_mapId, map) => {
      const geometry = buildLayoutGeometry(map);
      const live: LiveMapFeatures = {
        signs: [
          [map.nexusLandmark.x * 16 + 24, 170, 28, map.nexusLandmark.neon],
          [map.zones[0].x * 16 + 24, 26, 28, map.zones[0].neon],
        ],
        windows: Array.from({ length: 20 }, (_, i) => [20 + i * 10, 40, map.palette.accent1] as [number, number, string]),
        trafficLanes: geometry.trafficLanes,
      };
      const mock = createMockScene();

      const controller = createAmbientEffects({
        scene: mock.scene as unknown as Parameters<typeof createAmbientEffects>[0]["scene"],
        map,
        geometry,
        live,
        texturePrefix: `world-map-${map.id}`,
      });

      expect(mock.objects.length).toBeGreaterThan(map.ambient.particleCount * 0.5);
      expect(mock.textures.size).toBeGreaterThan(0);

      // Update across several frames to exercise wrapping, sign flicker, window blinking, and particle motion.
      expect(() => {
        controller.update(100, 16);
        controller.update(1200, 1100);
        controller.update(5500, 4300);
      }).not.toThrow();

      const particleNodes = mock.objects.filter((o) => o.depth === 100000);
      expect(particleNodes.length).toBeGreaterThan(0);

      controller.destroy();
      expect(mock.objects.every((o) => o.destroyed)).toBe(true);
      expect(mock.textures.size).toBe(0);
      expect(mock.removedTextures.length).toBeGreaterThan(0);

      // Double destroy is safe
      expect(() => controller.destroy()).not.toThrow();
    },
  );

  it("moves traffic respecting lane.dir, lane.speed, lane.xMin/xMax wrapping, and occludesBehind building depth", () => {
    const nightCity = MAP_DEFINITIONS.find((m) => m.id === "night-city")!;
    const geometry = buildLayoutGeometry(nightCity);
    const nexusSlot = geometry.buildingSlots.find((s) => s.occludesBehind)!;
    expect(nexusSlot).toBeDefined();

    const live: LiveMapFeatures = {
      signs: [[nexusSlot.x + 24, 170, 28, nexusSlot.neon]],
      windows: [],
      trafficLanes: geometry.trafficLanes,
    };
    const mock = createMockScene();

    const controller = createAmbientEffects({
      scene: mock.scene as unknown as Parameters<typeof createAmbientEffects>[0]["scene"],
      map: nightCity,
      geometry,
      live,
      texturePrefix: "world-map-night-city",
    });

    // Traffic sprites are non-particle images without depth 100000 and with y matching lane.y * SCALE
    const laneYSet = new Set(geometry.trafficLanes.map((l) => l.y * SCALE));
    const trafficSprites = mock.objects.filter(
      (o) => o.kind === "image" && laneYSet.has(o.y) && o.blendMode === 0,
    );
    expect(trafficSprites).toHaveLength(geometry.trafficLanes.length);

    // Road 1 lanes (y=113, 124) have depth strictly less than occludesBehind front depth (bot - 0.5) * SCALE;
    // Road 2 lanes (y=207, 216) have depth strictly greater than nexusSlot.bot * SCALE.
    const occluderDepth = (nexusSlot.bot - 0.5) * SCALE;
    const road1Sprites = trafficSprites.filter((s) => s.y < nexusSlot.bot * SCALE);
    const road2Sprites = trafficSprites.filter((s) => s.y > nexusSlot.bot * SCALE);
    expect(road1Sprites.length).toBeGreaterThan(0);
    expect(road2Sprites.length).toBeGreaterThan(0);
    for (const s of road1Sprites) {
      expect(s.depth).toBeLessThan(occluderDepth);
    }
    for (const s of road2Sprites) {
      expect(s.depth).toBeGreaterThan(nexusSlot.bot * SCALE);
    }

    // NEXUS Tower sign glow inside occludesBehind sits above occluderDepth and below front walkers (>= bot * SCALE)
    const signObjs = mock.objects.filter((o) => o.depth > occluderDepth && o.depth < nexusSlot.bot * SCALE);
    expect(signObjs).toHaveLength(1);
    expect(signObjs[0]!.kind).toBe("image");

    // Verify movement direction and wrapping within [xMin * SCALE, xMax * SCALE]
    const initialPositions = trafficSprites.map((s) => s.x);
    controller.update(500, 500); // 0.5s
    trafficSprites.forEach((sprite, idx) => {
      const lane = geometry.trafficLanes[idx]!;
      expect(sprite.x).not.toBe(initialPositions[idx]);
      expect(sprite.x).toBeGreaterThanOrEqual(lane.xMin * SCALE);
      expect(sprite.x).toBeLessThanOrEqual(lane.xMax * SCALE);
    });

    // Huge delta wraps cleanly within lane bounds
    controller.update(20000, 15000);
    trafficSprites.forEach((sprite, idx) => {
      const lane = geometry.trafficLanes[idx]!;
      expect(sprite.x).toBeGreaterThanOrEqual(lane.xMin * SCALE);
      expect(sprite.x).toBeLessThanOrEqual(lane.xMax * SCALE);
    });

    controller.destroy();
  });

  it("keeps building signs smoothly glowing without blacking them out with cover rectangles", () => {
    const nightCity = MAP_DEFINITIONS.find((m) => m.id === "night-city")!;
    const geometry = buildLayoutGeometry(nightCity);
    const live: LiveMapFeatures = {
      signs: [
        [nightCity.nexusLandmark.x * 16 + 24, 170, 28, nightCity.nexusLandmark.neon],
        [nightCity.zones[0].x * 16 + 24, 26, 28, nightCity.zones[0].neon],
      ],
      windows: [],
      trafficLanes: [],
    };
    const mock = createMockScene();

    const controller = createAmbientEffects({
      scene: mock.scene as unknown as Parameters<typeof createAmbientEffects>[0]["scene"],
      map: nightCity,
      geometry: { ...geometry, trafficLanes: [] },
      live,
      texturePrefix: "world-map-night-city-sign-stability",
    });

    // No non-particle cover rectangles should be spawned over building signs
    const nonParticleRects = mock.objects.filter((o) => o.kind === "rectangle" && o.depth !== 100000);
    expect(nonParticleRects).toHaveLength(0);

    const signGlows = mock.objects.filter((o) => o.kind === "image" && o.blendMode === 1);
    expect(signGlows).toHaveLength(2);

    for (let t = 0; t <= 15000; t += 100) {
      controller.update(t, 100);
      for (const glow of signGlows) {
        expect(glow.alpha).toBeGreaterThanOrEqual(0.3);
        expect(glow.alpha).toBeLessThanOrEqual(0.5);
      }
    }

    controller.destroy();
  });

  it.each(["iron-foundry", "subway-undercity", "skyway-district"] as const)(
    "renders %s underpass traffic strictly below bridge overpass depth (30) and above background (0)",
    (mapId) => {
      const map = MAP_DEFINITIONS.find((m) => m.id === mapId)!;
      const geometry = buildLayoutGeometry(map);
      const live: LiveMapFeatures = {
        signs: [],
        windows: [],
        trafficLanes: geometry.trafficLanes,
      };
      const mock = createMockScene();

      const controller = createAmbientEffects({
        scene: mock.scene as unknown as Parameters<typeof createAmbientEffects>[0]["scene"],
        map,
        geometry,
        live,
        texturePrefix: `world-map-${mapId}-underpass`,
      });

      const trafficObjs = mock.objects.filter((o) => o.kind === "image");
      expect(trafficObjs.length).toBe(geometry.trafficLanes.length * 3);
      for (const obj of trafficObjs) {
        expect(obj.depth).toBeGreaterThan(0);
        expect(obj.depth).toBeLessThan(30);
      }

      controller.destroy();
    },
  );
});
