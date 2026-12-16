import { describe, expect, test, vi } from "vitest";
import {
  ART_H,
  ART_W,
  BASE_PAL,
  MAP_COLS,
  MAP_ROWS,
  SCALE,
  TILE,
  createRng,
  mix,
  rgb,
  rgba,
} from "./palette";
import {
  ART,
  ART_PAL,
  CHIP_PAL,
  PEOPLE,
  type ArtKey,
  type PersonKey,
  buildPerson,
  createCarCanvas,
  createGlowCanvas,
  createIconCanvas,
  createPersonFrameCanvas,
} from "./sprites";

const STORY_CHARACTERS: PersonKey[] = [
  "ben",
  "leo",
  "nina",
  "ava",
  "arthur",
  "rosa",
  "grace",
  "max",
  "rook",
  "examiner",
];

const PLAYER_AVATARS: PersonKey[] = ["dung", "p2", "p3", "p4", "p5", "p6"];

const CORE_ICONS: ArtKey[] = [
  "bird",
  "heart",
  "heartEmpty",
  "star",
  "starEmpty",
  "credit",
  "neon",
  "tower",
  "marker",
  "padlock",
  "shard",
  "memory",
];

const CHIPS: ArtKey[] = [
  "chip1",
  "chip2",
  "chip3",
  "chip4",
  "chip5",
  "chip6",
  "chip7",
];

describe("palette", () => {
  test("exports world grid constants", () => {
    expect(SCALE).toBe(3);
    expect(TILE).toBe(48);
    expect(MAP_COLS).toBe(27);
    expect(MAP_ROWS).toBe(17);
    expect(ART_W).toBe(432);
    expect(ART_H).toBe(272);
  });

  test("color helpers convert and mix hex colors", () => {
    expect(rgb("#00f0ff")).toEqual([0, 240, 255]);
    expect(rgba("#00f0ff", 0.5)).toBe("rgba(0,240,255,0.5)");
    expect(mix("#000000", "#ffffff", 0)).toBe("#000000");
    expect(mix("#000000", "#ffffff", 1)).toBe("#ffffff");
    expect(mix("#000000", "#ffffff", 0.5)).toBe("#808080");
  });

  test("createRng(seed) is deterministic across calls", () => {
    const a = createRng(7);
    const b = createRng(7);
    const c = createRng(42);

    const seqA = Array.from({ length: 10 }, () => a());
    const seqB = Array.from({ length: 10 }, () => b());
    const seqC = Array.from({ length: 10 }, () => c());

    expect(seqA).toEqual(seqB);
    expect(seqA).not.toEqual(seqC);
    for (const value of seqA) {
      expect(value).toBeGreaterThanOrEqual(0);
      expect(value).toBeLessThan(1);
    }
  });
});

describe("sprites", () => {
  test("all 10 story characters, 6 player avatars, and visitor build valid 16x16 grids with non-empty palettes", () => {
    const allPeople: PersonKey[] = [...STORY_CHARACTERS, ...PLAYER_AVATARS, "visitor"];

    for (const key of allPeople) {
      expect(PEOPLE[key]).toBeDefined();
      const { grid, pal } = buildPerson(key);
      expect(grid).toHaveLength(16);
      expect(Object.keys(pal).length).toBeGreaterThan(0);

      for (const row of grid) {
        expect(row).toHaveLength(16);
        for (const ch of row) {
          if (ch !== ".") {
            expect(pal[ch]).toBeTruthy();
          }
        }
      }
    }
  });

  test("missing story hosts and examiner match graphic-assets §4.2 accents and gear", () => {
    expect(PEOPLE.leo.accent).toBe(BASE_PAL.orange);
    expect(PEOPLE.nina.accent).toBe(BASE_PAL.magenta);
    expect(PEOPLE.ava.accent).toBe(BASE_PAL.lime);
    expect(PEOPLE.arthur.face).toBe("glasses");
    expect(PEOPLE.arthur.accent).toBe(BASE_PAL.yellow);
    expect(PEOPLE.rosa.face).toBe("visor");
    expect(PEOPLE.rosa.accent).toBe(BASE_PAL.blue);
    expect(PEOPLE.max.accent).toBe(BASE_PAL.purple);
    expect(PEOPLE.examiner.face).toBe("visor");
    expect(PEOPLE.examiner.accent).toBe(BASE_PAL.red);
  });

  test("all 7 cyberware chips and core icons exist with valid grids and palettes", () => {
    for (const key of CORE_ICONS) {
      const grid = ART[key];
      expect(grid.length).toBeGreaterThan(0);
      const width = grid[0]?.length ?? 0;
      expect(width).toBeGreaterThan(0);
      for (const row of grid) {
        expect(row).toHaveLength(width);
        for (const ch of row) {
          if (ch !== ".") {
            expect(ART_PAL[ch]).toBeTruthy();
          }
        }
      }
    }

    for (const chipKey of CHIPS) {
      const grid = ART[chipKey];
      const pal = CHIP_PAL[chipKey];
      expect(grid).toHaveLength(11);
      expect(pal).toBeDefined();
      for (const row of grid) {
        expect(row).toHaveLength(11);
        for (const ch of row) {
          if (ch !== ".") {
            expect(pal?.[ch]).toBeTruthy();
          }
        }
      }
    }
  });

  test("canvas factories size canvases accurately and handle null or 2D contexts", () => {
    const nullSpy = vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);

    const bird = createIconCanvas("bird");
    expect(bird.width).toBe(36);
    expect(bird.height).toBe(33);

    const leoPortrait = createPersonFrameCanvas("leo", [], 6);
    expect(leoPortrait.width).toBe(96);
    expect(leoPortrait.height).toBe(96);

    const car = createCarCanvas(BASE_PAL.cyan, 1);
    expect(car.width).toBe(48);
    expect(car.height).toBe(24);

    const glow = createGlowCanvas(BASE_PAL.cyan, 32);
    expect(glow.width).toBe(64);
    expect(glow.height).toBe(64);

    nullSpy.mockRestore();

    const fillRect = vi.fn();
    const addColorStop = vi.fn();
    const createRadialGradient = vi.fn(() => ({ addColorStop }));
    const mockCtx = {
      fillStyle: "",
      globalAlpha: 1,
      imageSmoothingEnabled: true,
      fillRect,
      createRadialGradient,
    } as unknown as CanvasRenderingContext2D;
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(mockCtx);

    const drawnGlow = createGlowCanvas(BASE_PAL.cyan, 16);
    expect(drawnGlow.width).toBe(32);
    expect(createRadialGradient).toHaveBeenCalledWith(16, 16, 0, 16, 16, 16);
    expect(addColorStop).toHaveBeenCalledTimes(2);
    expect(fillRect).toHaveBeenCalledWith(0, 0, 32, 32);
  });
});
