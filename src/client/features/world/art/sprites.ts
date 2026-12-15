import { BASE_PAL, SCALE, mix, rgba } from "./palette";

export type ChipKey = "chip1" | "chip2" | "chip3" | "chip4" | "chip5" | "chip6" | "chip7";

export type BaseArtKey =
  | "bird"
  | "heart"
  | "heartEmpty"
  | "star"
  | "starEmpty"
  | "credit"
  | "neon"
  | "tower"
  | "shard"
  | "memory"
  | "marker"
  | "padlock";

export type ArtKey = BaseArtKey | ChipKey;

export type HairStyle = "short" | "slick" | "long" | "bun" | "mohawk" | "cap";
export type FaceAddon = "visor" | "glasses" | "implant";

export type PersonKey =
  | "dung"
  | "p2"
  | "p3"
  | "p4"
  | "p5"
  | "p6"
  | "ben"
  | "leo"
  | "nina"
  | "ava"
  | "arthur"
  | "rosa"
  | "grace"
  | "max"
  | "rook"
  | "examiner"
  | "visitor";

export interface PersonSpec {
  skin: string;
  hair: string;
  style: HairStyle;
  top: string;
  accent: string;
  pants: string;
  face?: FaceAddon;
  glow?: string;
}

export interface BuiltPerson {
  grid: string[];
  pal: Record<string, string>;
}

export function drawGrid(
  ctx: CanvasRenderingContext2D,
  grid: readonly string[],
  pal: Record<string, string | undefined>,
  x: number,
  y: number,
  s: number,
): void {
  grid.forEach((row, j) => {
    [...row].forEach((ch, i) => {
      const color = pal[ch];
      if (!color) return;
      ctx.fillStyle = color;
      ctx.fillRect(x + i * s, y + j * s, s, s);
    });
  });
}

export const ART_PAL: Record<string, string> = {
  k: BASE_PAL.ink,
  y: BASE_PAL.yellow,
  h: "#fff7a8",
  d: "#b3a400",
  c: BASE_PAL.cyan,
  C: "#b8fdff",
  b: "#06707d",
  m: BASE_PAL.magenta,
  M: "#ff9cc0",
  n: "#7a0f33",
  g: "#4a4570",
  G: "#8f8ab8",
  e: "#2a2745",
  E: "#46426a",
  r: BASE_PAL.red,
  R: "#ffa0b0",
};

const BASE_ART: Record<BaseArtKey, readonly string[]> = {
  // Birdie: a bird-shaped scout drone (antenna, cyan eye and beak light, metal wing, thrusters).
  bird: [
    "......c.....",
    "......k.....",
    "....kkkk....",
    "...khhyyk...",
    "..khyycyyk..",
    "..kyyyyyyCck",
    ".kyyyyyyyk..",
    "kGGgyyyyyk..",
    "kgggyyyyk...",
    ".kkyyyyk....",
    "...kckck....",
  ],
  heart: [".kk.kk.", "kMmkmmk", "kmmmmmk", ".kmmmk.", "..kmk..", "...k..."],
  heartEmpty: [".kk.kk.", "kEekeek", "keeeeek", ".keeek.", "..kek..", "...k..."],
  star: [
    "....k....",
    "...khk...",
    "...kyk...",
    "kkkhyykkk",
    "khyyyyydk",
    ".kyyyyydk",
    "..kyyydk.",
    ".kyydyydk",
    ".kk...kk.",
  ],
  starEmpty: [
    "....k....",
    "...kGk...",
    "...kgk...",
    "kkkGggkkk",
    "kGgggggGk",
    ".kgggggk.",
    "..kgggk..",
    ".kggkggk.",
    ".kk...kk.",
  ],
  credit: ["kkkkkkkk", "kyyyyyyk", "kyccyyyk", "kyccyddk", "kddddddk", "kkkkkkkk"],
  neon: ["kkkkkkk", "kmmmmmk", "kmnMnmk", "kmMnMmk", "kmnMnmk", "kmmmmmk", "kkkkkkk"],
  tower: [
    "...rr...",
    "...kk...",
    "..kGgk..",
    "..kgrk..",
    "..kGgk..",
    ".kGggrk.",
    ".kgrGgk.",
    "kGgggggk",
    "kkkkkkkk",
  ],
  shard: ["....kk.", "...kCck", "..kCcck", ".kCccbk", "kCccbk.", "kcbbk..", ".kkk..."],
  memory: [
    ".k.k.k.k.",
    "kkkkkkkkk",
    "kbbbbbbbk",
    "kbcccccbk",
    "kbcCCCcbk",
    "kbcccccbk",
    "kbbbbbbbk",
    "kkkkkkkkk",
    ".k.k.k.k.",
  ],
  marker: [".kk.", "kyyk", "kyyk", "kyyk", "kyyk", ".kk.", "....", ".kk.", "kyyk", ".kk."],
  padlock: [
    "..kkkkk..",
    ".kr...rk.",
    ".kr...rk.",
    "kkkkkkkkk",
    "krRRRRRrk",
    "krrrkrrrk",
    "krrrkrrrk",
    "krrrrrrrk",
    "kkkkkkkkk",
  ],
};

// Cyberware chips = TOEIC Parts 1-7. Listening chips are cyan, Reading chips purple.
const CHIP_FRAME = [
  "...k.k.k...",
  ".kkkkkkkkk.",
  ".kXXXXXXXk.",
  "kkX.....Xkk",
  ".kX.....Xk.",
  "kkX.....Xkk",
  ".kX.....Xk.",
  "kkX.....Xkk",
  ".kXXXXXXXk.",
  ".kkkkkkkkk.",
  "...k.k.k...",
];

const CHIP_GLYPHS: readonly (readonly string[])[] = [
  [".###.", "#...#", "#.#.#", "#...#", ".###."], // P1 photographs: an eye
  ["#####", "#...#", "#####", ".#...", "#...."], // P2 question-response: speech bubble
  ["##.##", "##.##", ".....", "##.##", "##.##"], // P3 conversations: speakers
  ["....#", "..#.#", "#.#.#", "..#.#", "....#"], // P4 talks: a signal
  ["##.##", "#...#", "#.#.#", "#...#", "##.##"], // P5 incomplete sentences: brackets
  ["#####", "#...#", "#.#.#", "#...#", "#####"], // P6 text completion: gap in a box
  ["#####", ".....", "####.", ".....", "###.."], // P7 reading: lines of text
];

const chipArt = {} as Record<ChipKey, readonly string[]>;
export const CHIP_PAL: Partial<Record<ArtKey, Record<string, string>>> = {};

CHIP_GLYPHS.forEach((glyph, i) => {
  const name = `chip${i + 1}` as ChipKey;
  const color = i < 4 ? BASE_PAL.cyan : BASE_PAL.purple;
  chipArt[name] = CHIP_FRAME.map((row, j) =>
    [...row]
      .map((ch, k) => {
        if (ch === "." && j >= 3 && j <= 7 && k >= 3 && k <= 7) {
          const glyphRow = glyph[j - 3];
          return glyphRow?.[k - 3] === "#" ? "#" : "q";
        }
        return ch;
      })
      .join(""),
  );
  CHIP_PAL[name] = {
    ...ART_PAL,
    X: mix(color, BASE_PAL.ink, 0.55),
    q: "#0b0a16",
    "#": color,
  };
});

export const ART: Record<ArtKey, readonly string[]> = {
  ...BASE_ART,
  ...chipArt,
};

// People: one 16 x 16 body, hair and face overlays, and a palette per character.
const BODY = [
  "................",
  "................",
  ".....OOOOOO.....",
  "....OSSSSSSO....",
  "...OSSSSSSSSO...",
  "...OSSSSSSSSO...",
  "...OSEESSEESO...",
  "...OSSSSSSSSO...",
  "....OSSssSSO....",
  ".....OOSSOO.....",
  "...OTTTAATTTO...",
  "..OTTTTAATTTTO..",
  "..OSOTTAATTOSO..",
  "...OOPPPPPPOO...",
  "....OPPOOPPO....",
  "....OBBO.OBBO...",
] as const;

type RowOverlay = readonly [number, string];

const SHORT: readonly RowOverlay[] = [
  [2, ".....OOOOOO....."],
  [3, "....OHHHHHHO...."],
  [4, "...OHHHHHHHHO..."],
  [5, "...OHSSSSSSHO..."],
];

const HAIR: Record<HairStyle, readonly RowOverlay[]> = {
  short: SHORT,
  slick: [
    [2, ".....OOOOOO....."],
    [3, "....OhHHHHHO...."],
    [4, "...OHhHHHHHHO..."],
    [5, "...OHSSSSSSSO..."],
  ],
  long: [
    ...SHORT,
    [5, "..OHHSSSSSSHHO.."],
    [6, "..OH........HO.."],
    [7, "..OH........HO.."],
    [8, "..OHH......HHO.."],
    [9, "..OHHH....HHHO.."],
    [10, "..OHH......HHO.."],
  ],
  bun: [
    ...SHORT,
    [0, "......OOOO......"],
    [1, "......OHHO......"],
  ],
  mohawk: [
    [0, ".......OO......."],
    [1, "......OHHO......"],
    [2, ".....OOHHOO....."],
    [3, "....OSSHHSSO...."],
  ],
  cap: [
    [2, ".....OOOOOO....."],
    [3, "....OHHHHHHO...."],
    [4, "...OHHHAHHHHO..."],
    [5, "..OAAAAAAAAAAO.."],
  ],
};

const FACE: Record<FaceAddon, readonly RowOverlay[]> = {
  visor: [[6, "...OGGGGGGGGO..."]],
  glasses: [[6, "...OSGGSSGGSO..."]],
  implant: [[6, "...OSEESSGGSO..."]],
};

export const PEOPLE: Record<PersonKey, PersonSpec> = {
  dung: { skin: "#f0c09a", hair: "#2a2342", style: "short", top: "#2f63d6", accent: BASE_PAL.yellow, pants: "#1b1a30" },
  p2: { skin: "#c98b62", hair: "#ff2a6d", style: "long", top: "#2b2944", accent: BASE_PAL.cyan, pants: "#141322" },
  p3: { skin: "#8d5a3b", hair: "#39ff9f", style: "mohawk", top: "#4a2a6b", accent: BASE_PAL.magenta, pants: "#1b1a30", face: "implant", glow: BASE_PAL.cyan },
  p4: { skin: "#f5d2b5", hair: "#d9dcef", style: "bun", top: "#0f6f73", accent: BASE_PAL.yellow, pants: "#1b1a30", face: "glasses", glow: BASE_PAL.cyan },
  p5: { skin: "#e0a77c", hair: "#ff8a1f", style: "cap", top: "#34334a", accent: BASE_PAL.orange, pants: "#1b1a30" },
  p6: { skin: "#6b4330", hair: "#3fa9ff", style: "slick", top: "#7a2fc0", accent: BASE_PAL.cyan, pants: "#141322", face: "implant", glow: BASE_PAL.magenta },
  ben: { skin: "#d9a47e", hair: "#1c2a4f", style: "cap", top: "#1f2d52", accent: BASE_PAL.yellow, pants: "#121a33", face: "visor", glow: BASE_PAL.cyan },
  leo: { skin: "#e0a77c", hair: "#2d1e18", style: "short", top: "#3b2824", accent: BASE_PAL.orange, pants: "#1b1a30" },
  nina: { skin: "#f3cdb0", hair: "#ff2a6d", style: "long", top: "#24193a", accent: BASE_PAL.magenta, pants: "#141322" },
  ava: { skin: "#c98b62", hair: "#1d2638", style: "cap", top: "#152b26", accent: BASE_PAL.lime, pants: "#161b24", face: "implant", glow: BASE_PAL.lime },
  arthur: { skin: "#e8c4a6", hair: "#b6bac8", style: "short", top: "#2a2736", accent: BASE_PAL.yellow, pants: "#1b1a30", face: "glasses", glow: BASE_PAL.yellow },
  rosa: { skin: "#c98b62", hair: "#00f0ff", style: "bun", top: "#162040", accent: BASE_PAL.blue, pants: "#141322", face: "visor", glow: BASE_PAL.cyan },
  grace: { skin: "#f3cdb0", hair: "#1a1420", style: "long", top: "#e4e8f4", accent: BASE_PAL.cyan, pants: "#23233a", face: "glasses", glow: BASE_PAL.cyan },
  max: { skin: "#6b4330", hair: "#1b1826", style: "slick", top: "#241b3d", accent: BASE_PAL.purple, pants: "#141322" },
  rook: { skin: "#c7926b", hair: "#9a9aae", style: "slick", top: "#3b1d24", accent: BASE_PAL.orange, pants: "#16141f", face: "implant", glow: BASE_PAL.red },
  examiner: { skin: "#26283d", hair: "#141422", style: "slick", top: "#151324", accent: BASE_PAL.red, pants: "#0f0e1a", face: "visor", glow: BASE_PAL.red },
  visitor: { skin: "#e8b48f", hair: "#4a3020", style: "short", top: "#5d6276", accent: "#c9ccd8", pants: "#2a2c3a" },
};

const personCache: Partial<Record<PersonKey, BuiltPerson>> = {};

function applyOverlays(rows: string[][], overlays: readonly RowOverlay[]): void {
  for (const [j, over] of overlays) {
    const target = rows[j];
    if (!target) continue;
    [...over].forEach((ch, i) => {
      if (ch !== "." && i < target.length) target[i] = ch;
    });
  }
}

export function buildPerson(key: PersonKey): BuiltPerson {
  const cached = personCache[key];
  if (cached) return cached;

  const p = PEOPLE[key];
  const rows = BODY.map((r) => [...r]);
  applyOverlays(rows, [...HAIR[p.style], ...(p.face ? FACE[p.face] : [])]);

  const pal: Record<string, string> = {
    O: BASE_PAL.ink,
    E: BASE_PAL.ink,
    S: p.skin,
    s: mix(p.skin, BASE_PAL.ink, 0.25),
    H: p.hair,
    h: mix(p.hair, "#ffffff", 0.4),
    T: p.top,
    A: p.accent,
    P: p.pants,
    B: "#0d0c16",
    G: p.glow ?? BASE_PAL.cyan,
  };

  const built: BuiltPerson = { grid: rows.map((r) => r.join("")), pal };
  personCache[key] = built;
  return built;
}

export function drawPerson(
  ctx: CanvasRenderingContext2D,
  key: PersonKey,
  x: number,
  y: number,
  s: number,
): void {
  const { grid, pal } = buildPerson(key);
  drawGrid(ctx, grid, pal, x, y, s);
}

export function createIconCanvas(name: ArtKey, scale = SCALE): HTMLCanvasElement {
  const grid = ART[name];
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(...grid.map((r) => r.length)) * scale;
  canvas.height = grid.length * scale;
  const ctx = canvas.getContext("2d");
  if (ctx) {
    ctx.imageSmoothingEnabled = false;
    drawGrid(ctx, grid, CHIP_PAL[name] ?? ART_PAL, 0, 0, scale);
  }
  return canvas;
}

export function createPersonFrameCanvas(
  key: PersonKey,
  overlays: readonly RowOverlay[] = [],
  scale = SCALE,
): HTMLCanvasElement {
  const { grid, pal } = buildPerson(key);
  const rows = grid.map((r) => [...r]);
  applyOverlays(rows, overlays);
  const canvas = document.createElement("canvas");
  canvas.width = 16 * scale;
  canvas.height = 16 * scale;
  const ctx = canvas.getContext("2d");
  if (ctx) {
    ctx.imageSmoothingEnabled = false;
    drawGrid(ctx, rows.map((r) => r.join("")), pal, 0, 0, scale);
  }
  return canvas;
}

export function createCarCanvas(color: string, dir: number, scale = SCALE): HTMLCanvasElement {
  const canvas = document.createElement("canvas");
  canvas.width = 16 * scale;
  canvas.height = 8 * scale;
  const ctx = canvas.getContext("2d");
  if (!ctx) return canvas;

  ctx.imageSmoothingEnabled = false;
  const px = (x: number, y: number, w: number, h: number, col: string, a = 1) => {
    ctx.globalAlpha = a;
    ctx.fillStyle = col;
    ctx.fillRect(x * scale, y * scale, w * scale, h * scale);
    ctx.globalAlpha = 1;
  };

  const front = dir > 0 ? 15 : 0;
  const back = dir > 0 ? 0 : 15;
  px(0, 1, 16, 6, "#22203a");
  px(1, 1, 14, 1, "#3a3660");
  px(4, 2, 8, 3, mix(color, BASE_PAL.ink, 0.5));
  px(dir > 0 ? 11 : 4, 2, 1, 3, "#7fe9ff", 0.7);
  px(front, 2, 1, 1, BASE_PAL.white);
  px(front, 5, 1, 1, BASE_PAL.white);
  px(back, 2, 1, 1, BASE_PAL.red);
  px(back, 5, 1, 1, BASE_PAL.red);
  px(1, 7, 14, 1, color);
  return canvas;
}

export function createGlowCanvas(color: string, radius = 32): HTMLCanvasElement {
  const canvas = document.createElement("canvas");
  canvas.width = radius * 2;
  canvas.height = radius * 2;
  const ctx = canvas.getContext("2d");
  if (!ctx) return canvas;

  const g = ctx.createRadialGradient(radius, radius, 0, radius, radius, radius);
  g.addColorStop(0, rgba(color, 0.9));
  g.addColorStop(1, rgba(color, 0));
  ctx.fillStyle = g;
  ctx.fillRect(0, 0, radius * 2, radius * 2);
  return canvas;
}
