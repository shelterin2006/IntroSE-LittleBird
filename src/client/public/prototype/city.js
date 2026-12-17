// Little Bird – Night City renderer for the story prototype (v0.6, "Operation 650").
// The world is drawn in code at one fixed scale: 1 art pixel = 3 screen pixels, 1 tile = 16 art pixels.
// No image files: the city, people, Birdie and all icons share one neon palette (PAL), so the style stays consistent.

const SCALE = 3;
const T = 16 * SCALE;
const COLS = 27, ROWS = 17;
const W = COLS * 16, H = ROWS * 16;   // map size in art pixels

const PAL = {
  ink: "#07060d",
  far: "#0d0c1c", farWin: "#24365a",
  walk: "#17152c", walkLine: "#1f1c39", curb: "#3a3562",
  road: "#0b0a16", lane: "#3d3868", zebra: "#2a2750",
  roof: "#131128", roofEdge: "#2b2850",
  metal: "#2f2b4c", metalHi: "#4a4570",
  winOff: "#0e0d1f", shop: "#0a0916",
  cyan: "#00f0ff", magenta: "#ff2a6d", yellow: "#fcee0a", purple: "#c04dff",
  lime: "#39ff9f", orange: "#ff8a1f", red: "#ff3b5c", blue: "#4d7cff", white: "#e9f6ff",
};

// Street layout in art pixels: top block | sidewalk | road | bottom block | sidewalk | road | rooftops.
const STREET = { topBot: 96, road1: [112, 134], blockTop: 140, blockRoof: 150, blockBot: 192, road2: [206, 226], roofs: 234 };
const AVENUE = { x: 162, w: 28 };   // north–south road

// One training sector per TOEIC Part (part 1-7) plus the NEXUS Tower. x, y, w in tiles; y = 3 is the top block, y = 9 the bottom block.
const SECTORS = [
  { name: "Night Market", part: 1, lv: "LV1", x: 2, y: 3, w: 3, kind: "market", sign: "RAMEN", neon: PAL.orange, state: "done" },
  { name: "Pixel Alley", part: 2, lv: "LV2", x: 6, y: 3, w: 3, kind: "alley", sign: "PIXEL", neon: PAL.magenta, state: "done" },
  { name: "Corpo Plaza", part: 6, lv: "LV6", x: 12, y: 3, w: 4, kind: "corp", sign: "SKYLINE", neon: PAL.cyan, state: "current" },
  { name: "Media Tower", part: 7, lv: "LV7", x: 17, y: 3, w: 3, kind: "media", sign: "FEED", neon: PAL.purple, state: "locked" },
  { name: "NEXUS Tower", lv: "LV8+", x: 1, y: 9, w: 3, kind: "tower", sign: "NEXUS", neon: PAL.red, state: "boss" },
  { name: "Dispatch Hub", part: 3, lv: "LV3", x: 5, y: 9, w: 4, kind: "hub", sign: "DISPATCH", neon: PAL.lime, state: "done" },
  { name: "Data Archive", part: 4, lv: "LV4", x: 13, y: 9, w: 3, kind: "archive", sign: "ARCHIVE", neon: PAL.yellow, state: "done" },
  { name: "Net Café", part: 5, lv: "LV5", x: 17, y: 9, w: 3, kind: "cafe", sign: "NET CAFE", neon: PAL.blue, state: "done" },
  // Practice area (not a level): Rook's sim room in the back of the Afterlife bar – word repair and old mistakes.
  { name: "Sim Room", lv: "PRACTICE", x: 20, y: 3, w: 3, kind: "simroom", sign: "AFTERLIFE", neon: "#ff6fae", state: "open" },
];

// People stand on the sidewalks: y 5.9 = in front of the top block, y 11.75 = in front of the bottom block.
const MAP_PEOPLE = [["p2", 7, 5.9], ["p3", 8, 11.75], ["rook", 16.4, 5.9], ["p5", 4.2, 11.75], ["dung", 13, 5.95]];
const SCENE_PEOPLE = [["grace", 13, 5.9], ["visitor", 14.2, 5.95], ["dung", 11.9, 6]];
const DRONE = { map: [13.75, 5.35], scene: [11.2, 5.45] };

// ---------- Colour helpers ----------
function rgb(hex) { const n = parseInt(hex.slice(1), 16); return [n >> 16, (n >> 8) & 255, n & 255]; }
function rgba(hex, a) { const [r, g, b] = rgb(hex); return `rgba(${r},${g},${b},${a})`; }
function mix(hex, other, t) {
  const a = rgb(hex), b = rgb(other);
  return "#" + a.map((v, i) => Math.round(v + (b[i] - v) * t).toString(16).padStart(2, "0")).join("");
}
function rng(seed) {
  return () => { seed = (seed * 1664525 + 1013904223) % 4294967296; return seed / 4294967296; };
}

// ---------- Pixel grids (icons and people) ----------
function drawGrid(ctx, grid, pal, x, y, s) {
  grid.forEach((row, j) => [...row].forEach((ch, i) => {
    if (!pal[ch]) return;
    ctx.fillStyle = pal[ch];
    ctx.fillRect(x + i * s, y + j * s, s, s);
  }));
}

const ART_PAL = {
  k: PAL.ink, y: PAL.yellow, h: "#fff7a8", d: "#b3a400",
  c: PAL.cyan, C: "#b8fdff", b: "#06707d",
  m: PAL.magenta, M: "#ff9cc0", n: "#7a0f33",
  g: "#4a4570", G: "#8f8ab8", e: "#2a2745", E: "#46426a",
  r: PAL.red, R: "#ffa0b0",
};

const ART = {
  // Birdie: a bird-shaped scout drone (antenna, cyan eye and beak light, metal wing, thrusters).
  bird: ["......c.....", "......k.....", "....kkkk....", "...khhyyk...", "..khyycyyk..", "..kyyyyyyCck",
    ".kyyyyyyyk..", "kGGgyyyyyk..", "kgggyyyyk...", ".kkyyyyk....", "...kckck...."],
  heart: [".kk.kk.", "kMmkmmk", "kmmmmmk", ".kmmmk.", "..kmk..", "...k..."],
  heartEmpty: [".kk.kk.", "kEekeek", "keeeeek", ".keeek.", "..kek..", "...k..."],
  star: ["....k....", "...khk...", "...kyk...", "kkkhyykkk", "khyyyyydk", ".kyyyyydk", "..kyyydk.", ".kyydyydk", ".kk...kk."],
  starEmpty: ["....k....", "...kGk...", "...kgk...", "kkkGggkkk", "kGgggggGk", ".kgggggk.", "..kgggk..", ".kggkggk.", ".kk...kk."],
  credit: ["kkkkkkkk", "kyyyyyyk", "kyccyyyk", "kyccyddk", "kddddddk", "kkkkkkkk"],
  neon: ["kkkkkkk", "kmmmmmk", "kmnMnmk", "kmMnMmk", "kmnMnmk", "kmmmmmk", "kkkkkkk"],
  tower: ["...rr...", "...kk...", "..kGgk..", "..kgrk..", "..kGgk..", ".kGggrk.", ".kgrGgk.", "kGgggggk", "kkkkkkkk"],
  shard: ["....kk.", "...kCck", "..kCcck", ".kCccbk", "kCccbk.", "kcbbk..", ".kkk..."],
  memory: [".k.k.k.k.", "kkkkkkkkk", "kbbbbbbbk", "kbcccccbk", "kbcCCCcbk", "kbcccccbk", "kbbbbbbbk", "kkkkkkkkk", ".k.k.k.k."],
  marker: [".kk.", "kyyk", "kyyk", "kyyk", "kyyk", ".kk.", "....", ".kk.", "kyyk", ".kk."],
  padlock: ["..kkkkk..", ".kr...rk.", ".kr...rk.", "kkkkkkkkk", "krRRRRRrk", "krrrkrrrk", "krrrkrrrk", "krrrrrrrk", "kkkkkkkkk"],
};

// Cyberware chips = TOEIC Parts 1–7. Listening chips are cyan, Reading chips purple; the glyph tells them apart.
const CHIP_FRAME = ["...k.k.k...", ".kkkkkkkkk.", ".kXXXXXXXk.", "kkX.....Xkk", ".kX.....Xk.", "kkX.....Xkk",
  ".kX.....Xk.", "kkX.....Xkk", ".kXXXXXXXk.", ".kkkkkkkkk.", "...k.k.k..."];
const CHIP_GLYPHS = [
  [".###.", "#...#", "#.#.#", "#...#", ".###."],   // P1 photographs: an eye
  ["#####", "#...#", "#####", ".#...", "#...."],   // P2 question–response: a speech bubble
  ["##.##", "##.##", ".....", "##.##", "##.##"],   // P3 conversations: several speakers
  ["....#", "..#.#", "#.#.#", "..#.#", "....#"],   // P4 talks: a signal
  ["##.##", "#...#", "#.#.#", "#...#", "##.##"],   // P5 incomplete sentences: brackets
  ["#####", "#...#", "#.#.#", "#...#", "#####"],   // P6 text completion: a gap in a box
  ["#####", ".....", "####.", ".....", "###.."],   // P7 reading: lines of text
];
const CHIP_PAL = {};
CHIP_GLYPHS.forEach((glyph, i) => {
  const name = `chip${i + 1}`, color = i < 4 ? PAL.cyan : PAL.purple;
  ART[name] = CHIP_FRAME.map((row, j) => [...row].map((ch, k) =>
    ch === "." && j >= 3 && j <= 7 && k >= 3 && k <= 7 ? (glyph[j - 3][k - 3] === "#" ? "#" : "q") : ch).join(""));
  CHIP_PAL[name] = { ...ART_PAL, X: mix(color, PAL.ink, .55), q: "#0b0a16", "#": color };
});

// People: one 16 × 16 body, hair and face overlays, and a palette per character.
const BODY = [
  "................", "................", ".....OOOOOO.....", "....OSSSSSSO....", "...OSSSSSSSSO...", "...OSSSSSSSSO...",
  "...OSEESSEESO...", "...OSSSSSSSSO...", "....OSSssSSO....", ".....OOSSOO.....", "...OTTTAATTTO...", "..OTTTTAATTTTO..",
  "..OSOTTAATTOSO..", "...OOPPPPPPOO...", "....OPPOOPPO....", "....OBBO.OBBO...",
];
const SHORT = [[2, ".....OOOOOO....."], [3, "....OHHHHHHO...."], [4, "...OHHHHHHHHO..."], [5, "...OHSSSSSSHO..."]];
const HAIR = {
  short: SHORT,
  slick: [[2, ".....OOOOOO....."], [3, "....OhHHHHHO...."], [4, "...OHhHHHHHHO..."], [5, "...OHSSSSSSSO..."]],
  long: [...SHORT, [5, "..OHHSSSSSSHHO.."], [6, "..OH........HO.."], [7, "..OH........HO.."], [8, "..OHH......HHO.."],
    [9, "..OHHH....HHHO.."], [10, "..OHH......HHO.."]],
  bun: [...SHORT, [0, "......OOOO......"], [1, "......OHHO......"]],
  mohawk: [[0, ".......OO......."], [1, "......OHHO......"], [2, ".....OOHHOO....."], [3, "....OSSHHSSO...."]],
  cap: [[2, ".....OOOOOO....."], [3, "....OHHHHHHO...."], [4, "...OHHHAHHHHO..."], [5, "..OAAAAAAAAAAO.."]],
};
const FACE = {
  visor: [[6, "...OGGGGGGGGO..."]],
  glasses: [[6, "...OSGGSSGGSO..."]],
  implant: [[6, "...OSEESSGGSO..."]],
};
const PEOPLE = {
  dung: { skin: "#f0c09a", hair: "#2a2342", style: "short", top: "#2f63d6", accent: PAL.yellow, pants: "#1b1a30" },
  p2: { skin: "#c98b62", hair: "#ff2a6d", style: "long", top: "#2b2944", accent: PAL.cyan, pants: "#141322" },
  p3: { skin: "#8d5a3b", hair: "#39ff9f", style: "mohawk", top: "#4a2a6b", accent: PAL.magenta, pants: "#1b1a30", face: "implant", glow: PAL.cyan },
  p4: { skin: "#f5d2b5", hair: "#d9dcef", style: "bun", top: "#0f6f73", accent: PAL.yellow, pants: "#1b1a30", face: "glasses", glow: PAL.cyan },
  p5: { skin: "#e0a77c", hair: "#ff8a1f", style: "cap", top: "#34334a", accent: PAL.orange, pants: "#1b1a30" },
  p6: { skin: "#6b4330", hair: "#3fa9ff", style: "slick", top: "#7a2fc0", accent: PAL.cyan, pants: "#141322", face: "implant", glow: PAL.magenta },
  ben: { skin: "#d9a47e", hair: "#1c2a4f", style: "cap", top: "#1f2d52", accent: PAL.yellow, pants: "#121a33", face: "visor", glow: PAL.cyan },
  grace: { skin: "#f3cdb0", hair: "#1a1420", style: "long", top: "#e4e8f4", accent: PAL.cyan, pants: "#23233a", face: "glasses", glow: PAL.cyan },
  rook: { skin: "#c7926b", hair: "#9a9aae", style: "slick", top: "#3b1d24", accent: PAL.orange, pants: "#16141f", face: "implant", glow: PAL.red },
  visitor: { skin: "#e8b48f", hair: "#4a3020", style: "short", top: "#5d6276", accent: "#c9ccd8", pants: "#2a2c3a" },
};
const personCache = {};
function person(key) {
  if (personCache[key]) return personCache[key];
  const p = PEOPLE[key], rows = BODY.map(r => [...r]);
  [...HAIR[p.style], ...(FACE[p.face] || [])].forEach(([j, over]) => [...over].forEach((ch, i) => { if (ch !== ".") rows[j][i] = ch; }));
  const pal = {
    O: PAL.ink, E: PAL.ink, S: p.skin, s: mix(p.skin, PAL.ink, .25), H: p.hair, h: mix(p.hair, "#ffffff", .4),
    T: p.top, A: p.accent, P: p.pants, B: "#0d0c16", G: p.glow || PAL.cyan,
  };
  return (personCache[key] = { grid: rows.map(r => r.join("")), pal });
}
function drawPerson(ctx, key, x, y, s) {
  const { grid, pal } = person(key);
  drawGrid(ctx, grid, pal, x, y, s);
}

// Tiny 3 × 5 font for neon signs.
const FONT = {
  A: "010101111101101", C: "011100100100011", D: "110101101101110", E: "111100110100111", F: "111100110100100",
  H: "101101111101101", I: "111010010010111", K: "101101110101101", L: "100100100100111", M: "101111111101101",
  N: "110101101101101", P: "110101110100100", R: "110101110101101", S: "011100010001110", T: "111010010010010",
  U: "101101101101111", V: "101101101101010", W: "101101111111101", X: "101101010101101", Y: "101101010010010", " ": "000000000000000",
};

// ---------- City ----------
function drawCity(cv, mode) {
  cv.width = W * SCALE; cv.height = H * SCALE;
  const ctx = cv.getContext("2d"), rand = rng(7), S = SCALE;
  ctx.imageSmoothingEnabled = false;
  const px = (x, y, w, h, c, a = 1) => {
    ctx.globalAlpha = a; ctx.fillStyle = c;
    ctx.fillRect(Math.round(x) * S, Math.round(y) * S, Math.round(w) * S, Math.round(h) * S);
    ctx.globalAlpha = 1;
  };
  const pick = list => list[Math.floor(rand() * list.length)];
  const lights = [];
  // Lit windows and neon signs, returned so the Phaser world can make them flicker.
  const live = { windows: [], signs: [] };
  const light = (x, y, r, c, a = .35, sy = 1) => lights.push({ x, y, r, c, a, sy });
  const text = (str, cx, y, c) => {
    let x = Math.round(cx - (str.length * 4 - 1) / 2);
    [...str].forEach(ch => { [...(FONT[ch] || FONT[" "])].forEach((bit, i) => { if (bit === "1") px(x + (i % 3), y + Math.floor(i / 3), 1, 1, c); }); x += 4; });
  };

  // Ground and sidewalk slabs.
  px(0, 0, W, H, PAL.walk);
  for (let x = 0; x < W; x += 12) px(x, 0, 1, H, PAL.walkLine);
  for (let y = 4; y < H; y += 10) px(0, y, W, 1, PAL.walkLine);

  // Roads: two east–west streets and one avenue, with lanes, crossings and neon reflections on wet asphalt.
  const roads = [STREET.road1, STREET.road2];
  roads.forEach(([a, b]) => {
    px(0, a, W, b - a, PAL.road); px(0, a, W, 1, PAL.curb); px(0, b - 1, W, 1, PAL.curb);
    const mid = Math.round((a + b) / 2) - 1;
    for (let x = 2; x < W; x += 10) if (x + 6 < AVENUE.x - 14 || x > AVENUE.x + AVENUE.w + 12) px(x, mid, 6, 1, PAL.lane);
  });
  px(AVENUE.x, 0, AVENUE.w, H, PAL.road);
  px(AVENUE.x, 0, 1, H, PAL.curb); px(AVENUE.x + AVENUE.w - 1, 0, 1, H, PAL.curb);
  roads.forEach(([a, b]) => px(AVENUE.x, a + 1, AVENUE.w, b - a - 2, PAL.road));
  for (let y = 0; y < H; y += 10) if (!roads.some(([a, b]) => y + 6 > a - 12 && y < b + 12)) px(AVENUE.x + 13, y, 1, 6, PAL.lane);
  roads.forEach(([a, b]) => {
    for (let y = a + 3; y < b - 3; y += 3) { px(AVENUE.x - 11, y, 9, 1, PAL.zebra); px(AVENUE.x + AVENUE.w + 2, y, 9, 1, PAL.zebra); }
    for (let x = AVENUE.x + 3; x < AVENUE.x + AVENUE.w - 3; x += 3) { px(x, a - 11, 1, 9, PAL.zebra); px(x, b + 2, 1, 9, PAL.zebra); }
  });
  for (let i = 0; i < 70; i++) {
    const [a, b] = roads[i % 2];
    px(rand() * W, a + 2 + rand() * (b - a - 4), 3 + rand() * 7, 1, pick([PAL.cyan, PAL.magenta, PAL.yellow, PAL.purple]), .22);
  }

  // Distant towers, seen above the shorter buildings of the top block.
  for (let x = 0; x < W;) {
    const w = 8 + Math.floor(rand() * 14), h = 30 + Math.floor(rand() * 50);
    px(x, 0, w, h, PAL.far);
    for (let wy = 3; wy < h - 3; wy += 5) for (let wx = x + 2; wx < x + w - 2; wx += 4) if (rand() < .18) px(wx, wy, 2, 2, PAL.farWin);
    x += w + 1;
  }

  const WALLS = ["#1a1830", "#1e1a35", "#161b30", "#211a2d", "#18202f"];
  const WINS = [PAL.cyan, "#ffd36b", "#ff6fae", "#8a9bff", "#ffd36b"];
  const SIGNS = [PAL.magenta, PAL.cyan, PAL.yellow, PAL.purple];

  function holo(x, y, w, h, c1, c2) {
    px(x - 1, y - 1, w + 2, h + 2, PAL.ink);
    for (let j = 0; j < h; j++) px(x, y + j, w, 1, j % 2 ? c1 : c2, .25 + .5 * (j / h));
    px(x, y, w, 1, c1); px(x, y + h - 1, w, 1, c2);
    light(x + w / 2, y + h / 2, w * .9, c1, .3);
  }

  function storefront(x, w, bot, c, door = true) {
    px(x + 1, bot - 13, w - 2, 13, PAL.shop);
    px(x + 1, bot - 13, w - 2, 1, c);
    px(x + 2, bot - 10, w - 4, 8, c, .28);
    if (door) { px(x + w / 2 - 3, bot - 10, 6, 10, c, .6); px(x + w / 2 - 3, bot - 10, 6, 1, PAL.white, .7); }
    light(x + w / 2, bot + 2, w * .65, c, .3, .35);
  }

  function building(x, w, top, bot, o = {}) {
    const wall = o.wall || pick(WALLS), lit = o.lit ?? .16 + rand() * .24, wins = [pick(WINS), pick(WINS)];
    px(x, top, w, bot - top, wall);
    px(x, top, 1, bot - top, mix(wall, "#ffffff", .08)); px(x + w - 1, top, 1, bot - top, PAL.ink);
    px(x, top, w, 2, mix(wall, "#ffffff", .15)); px(x, top + 2, w, 1, PAL.ink);
    const bands = rand() < .35;
    for (let wy = top + 5; wy <= bot - 19; wy += 6) {
      if (bands) {
        px(x + 2, wy, w - 4, 3, "#0f1428");
        for (let wx = x + 2; wx + 3 <= x + w - 2; wx += 3) if (rand() < lit) px(wx, wy, 3, 3, pick(wins));
      } else for (let wx = x + 3; wx + 3 <= x + w - 2; wx += 5) {
        const on = rand() < lit, c = on ? pick(wins) : PAL.winOff;
        px(wx, wy, 3, 4, c);
        if (on) live.windows.push([wx, wy, c]);
      }
    }
    storefront(x, w, bot, pick(WINS), rand() < .6);
    if (top > 8) {
      const ax = x + 3 + Math.floor(rand() * (w - 6));
      px(ax, top - 7, 1, 7, PAL.metalHi); px(ax, top - 8, 1, 1, PAL.red); light(ax, top - 8, 4, PAL.red, .55);
    }
    if (w >= 14 && rand() < .5) {
      const c = pick(SIGNS), sx = x + w - 6;
      px(sx, top + 7, 4, 22, PAL.ink);
      for (let sy = top + 8; sy < top + 28; sy += 4) px(sx + 1, sy, 2, 2 + (rand() < .5 ? 1 : 0), c);
      light(sx + 2, top + 18, 12, c, .35);
    } else if (w >= 28 && rand() < .5) holo(x + 4, top + 8, w - 12, 10, pick(SIGNS), pick(SIGNS));
  }

  function rooftop(x, w, y0, y1) {
    px(x, y0, w, y1 - y0, PAL.roof);
    px(x, y0, w, 1, PAL.roofEdge); px(x, y0, 1, y1 - y0, PAL.roofEdge); px(x + w - 1, y0, 1, y1 - y0, PAL.ink);
    for (let i = 0; i < w / 12; i++) {
      const gx = x + 3 + Math.floor(rand() * Math.max(1, w - 11)), gy = y0 + 3 + Math.floor(rand() * Math.max(1, y1 - y0 - 10)), k = rand();
      if (k < .4) { px(gx, gy, 7, 5, PAL.metal); px(gx + 1, gy + 1, 3, 3, PAL.ink); px(gx + 2, gy + 2, 1, 1, PAL.metalHi); }
      else if (k < .6) { const c = pick([PAL.cyan, PAL.yellow]); px(gx, gy, 3, 2, c, .8); light(gx + 1, gy + 1, 6, c, .3); }
      else if (k < .8) { px(gx, gy, 5, 6, "#24203f"); px(gx, gy, 5, 1, PAL.metalHi); }
      else { px(gx, gy, 1, 1, PAL.red); light(gx, gy, 4, PAL.red, .55); }
    }
  }

  function helipad(cx, cy) {
    for (let j = -7; j <= 7; j++) for (let i = -7; i <= 7; i++) { const d = Math.hypot(i, j); if (d > 5.5 && d < 7) px(cx + i, cy + j, 1, 1, PAL.yellow, .7); }
    text("H", cx + .5, cy - 2, PAL.yellow);
    light(cx, cy, 10, PAL.yellow, .2);
  }

  function sector(z) {
    const x = z.x * 16, w = z.w * 16, c = z.neon, top = z.kind === "tower" ? 84 : z.y === 3 ? 18 : STREET.blockTop;
    const bot = z.y === 3 ? STREET.topBot : STREET.blockBot, wall = { market: "#241923", alley: "#1d1630", corp: "#0f1f36",
      media: "#1a1430", tower: "#0a0912", hub: "#15201d", archive: "#1b1a22", cafe: "#151a33", simroom: "#1c1226" }[z.kind];
    px(x, top, w, bot - top, wall);
    px(x, top, 1, bot - top, mix(wall, "#ffffff", .1)); px(x + w - 1, top, 1, bot - top, PAL.ink);
    px(x, top, w, 2, c); px(x, top + 2, w, 1, PAL.ink);
    light(x + w / 2, top, w * .6, c, .3);
    const body = [top + 16, bot - 18];

    if (z.kind === "tower") {
      for (let gy = top + 4; gy < bot - 16; gy += 4) px(x + 1, gy, w - 2, 1, "#14121f");
      [x + 5, x + w - 6].forEach(sx => { px(sx, top + 4, 1, bot - top - 20, c); for (let gy = top + 8; gy < bot - 16; gy += 12) light(sx, gy, 6, c, .35); });
      const ex = x + w / 2, ey = top + 20;
      for (let j = -8; j <= 8; j++) for (let i = -8; i <= 8; i++) { const d = Math.hypot(i, j); if (d > 5.5 && d < 7.5) px(ex + i, ey + j, 1, 1, c); }
      px(ex - 1, ey - 1, 3, 3, "#ffd0d8"); light(ex, ey, 22, c, .55);
      lights.push({ beam: true, x: ex, y: top, c });
      text(z.sign, ex, bot - 24, c); light(ex, bot - 22, 14, c, .35); live.signs.push([ex, bot - 22, z.sign.length * 4 + 8, c]);
    } else {
      px(x + 3, top + 4, w - 6, 9, PAL.ink);
      text(z.sign, x + w / 2, top + 6, c); live.signs.push([x + w / 2, top + 8, z.sign.length * 4 + 8, c]);
      light(x + w / 2, top + 8, w * .7, c, .45);
    }

    if (z.kind === "market") {
      for (let wy = body[0]; wy <= body[1]; wy += 6) for (let wx = x + 3; wx + 3 <= x + w - 2; wx += 5) px(wx, wy, 3, 4, rand() < .55 ? pick(["#ffb347", PAL.orange, "#ffd36b"]) : PAL.winOff);
      px(x + 1, bot - 18, w - 2, 1, PAL.ink);
      for (let lx = x + 3, i = 0; lx < x + w - 3; lx += 5, i++) { const lc = i % 2 ? PAL.orange : PAL.red; px(lx, bot - 17, 2, 3, lc); light(lx + 1, bot - 16, 5, lc, .5); }
      [x + 3, x + w - 19].forEach(sx => { px(sx, bot + 3, 16, 5, "#3a2430"); px(sx, bot + 2, 16, 1, PAL.orange); px(sx + 4, bot - 3, 2, 3, "#ffffff", .12); px(sx + 9, bot - 5, 2, 4, "#ffffff", .1); light(sx + 8, bot + 4, 12, PAL.orange, .35); });
    }
    if (z.kind === "alley") {
      holo(x + 4, body[0], 18, 14, PAL.magenta, PAL.cyan); holo(x + w - 22, body[0], 18, 14, PAL.cyan, PAL.magenta);
      for (let wx = x + 3; wx + 3 <= x + w - 2; wx += 5) px(wx, body[0] + 20, 3, 4, rand() < .6 ? "#ff6fae" : PAL.winOff);
    }
    if (z.kind === "corp") {
      for (let wy = body[0]; wy < bot - 16; wy += 4) {
        px(x + 2, wy, w - 4, 3, "#132a48");
        for (let wx = x + 2; wx + 3 <= x + w - 2; wx += 4) if (rand() < .5) px(wx, wy, 3, 3, pick([PAL.cyan, PAL.white, "#7fe9ff"]), .85);
      }
      for (let mx = x + 2; mx < x + w - 2; mx += 8) px(mx, body[0], 1, bot - 16 - body[0], PAL.ink);
    }
    if (z.kind === "media") {
      holo(x + 4, body[0], w - 8, 22, PAL.purple, PAL.magenta);
      text("NEWS", x + w / 2, body[0] + 9, PAL.white);
      px(x + w / 2, top - 14, 1, 14, PAL.metalHi); px(x + w / 2, top - 15, 1, 1, PAL.red); light(x + w / 2, top - 15, 5, PAL.red, .6);
    }
    if (z.kind === "hub") {
      for (let wx = x + 3; wx + 3 <= x + w - 2; wx += 5) px(wx, top + 16, 3, 4, rand() < .5 ? pick([PAL.lime, PAL.cyan]) : PAL.winOff);
      const dish = [[2, 0, 5], [1, 1, 7], [0, 2, 9], [3, 3, 3], [4, 4, 1]];
      dish.forEach(([dx, dy, dw]) => px(x + w - 16 + dx, top - 7 + dy, dw, 1, PAL.metalHi));
      px(x + w - 12, top - 3, 1, 3, PAL.metalHi); px(x + w - 12, top - 8, 1, 1, PAL.lime); light(x + w - 12, top - 8, 5, PAL.lime, .6);
    }
    if (z.kind === "archive") {
      for (let wx = x + 3; wx < x + w - 3; wx += 4) {
        px(wx, body[0], 1, bot - 18 - body[0], rand() < .6 ? PAL.yellow : "#3a3520", .8);
        for (let wy = body[0] + 1; wy < bot - 18; wy += 3) if (rand() < .35) px(wx + 2, wy, 1, 1, pick([PAL.lime, PAL.yellow]));
      }
    }
    if (z.kind === "cafe") {
      for (let wx = x + 3; wx + 3 <= x + w - 2; wx += 5) px(wx, body[0], 3, 4, rand() < .5 ? pick([PAL.blue, PAL.cyan]) : PAL.winOff);
    }
    if (z.kind === "simroom") {
      for (let wy = body[0]; wy <= body[1]; wy += 6) for (let wx = x + 3; wx + 3 <= x + w - 8; wx += 5) px(wx, wy, 3, 4, rand() < .45 ? pick(["#ff6fae", PAL.purple, "#ffd36b"]) : PAL.winOff);
      const sx = x + w - 6;
      px(sx, body[0] - 2, 4, 30, PAL.ink);
      for (let sy = body[0]; sy < body[0] + 26; sy += 4) px(sx + 1, sy, 2, 2, sy % 8 ? "#ff6fae" : PAL.cyan);
      light(sx + 2, body[0] + 12, 14, "#ff6fae", .45);
    }

    if (z.kind === "hub") {
      px(x + 1, bot - 13, w - 2, 13, PAL.shop); px(x + 1, bot - 13, w - 2, 1, c);
      for (let i = 0; i < 3; i++) {
        const bx = x + 3 + i * 20;
        for (let sy = bot - 11; sy < bot; sy += 2) px(bx, sy, 18, 1, i === 1 ? c : PAL.metal, i === 1 ? .55 : 1);
      }
      light(x + 33, bot + 2, 30, c, .3, .35);
    } else if (z.kind === "cafe") {
      storefront(x, w, bot, c);
      [x + 4, x + 10, x + w - 14, x + w - 8].forEach(mx => { px(mx, bot - 9, 4, 3, PAL.cyan, .9); px(mx + 1, bot - 6, 2, 1, PAL.metalHi); });
    } else if (z.kind === "corp") {
      px(x + 1, bot - 13, w - 2, 13, PAL.shop); px(x + 1, bot - 13, w - 2, 1, c);
      px(x + w / 2 - 10, bot - 11, 20, 11, c, .45);
      for (let dx = x + w / 2 - 10; dx <= x + w / 2 + 10; dx += 5) px(dx, bot - 11, 1, 11, PAL.ink);
      light(x + w / 2, bot + 2, w * .8, c, .4, .35);
    } else storefront(x, w, bot, c);
  }

  function car(x, y, c, dir) {
    const front = dir > 0 ? x + 15 : x, back = dir > 0 ? x : x + 15;
    light(x + 8, y + 8, 12, c, .35, .35);
    px(x, y + 1, 16, 6, "#22203a"); px(x + 1, y + 1, 14, 1, "#3a3660");
    px(x + 4, y + 2, 8, 3, mix(c, PAL.ink, .5)); px(dir > 0 ? x + 11 : x + 4, y + 2, 1, 3, "#7fe9ff", .7);
    px(front, y + 2, 1, 1, PAL.white); px(front, y + 5, 1, 1, PAL.white);
    px(back, y + 2, 1, 1, PAL.red); px(back, y + 5, 1, 1, PAL.red);
    px(x + 1, y + 7, 14, 1, c);
    light(front + dir * 10, y + 4, 11, "#fff2c0", .22, .5); light(back, y + 4, 4, PAL.red, .5);
  }
  function lamp(x, base, h = 22) {
    px(x, base - h, 1, h, PAL.metalHi); px(x, base - h, 4, 1, PAL.metalHi); px(x + 3, base - h + 1, 2, 1, PAL.white);
    light(x + 4, base - h + 2, 9, PAL.cyan, .5); light(x + 4, base, 14, PAL.cyan, .2, .35);
  }
  function vending(x, base, c) {
    px(x, base - 12, 7, 12, "#1d1b33"); px(x + 1, base - 11, 5, 6, c, .85); px(x + 1, base - 4, 5, 2, PAL.ink);
    light(x + 3, base - 6, 10, c, .35);
  }
  function steam(x, y) { [[0, 0, 3], [1, -4, 4], [-1, -9, 5], [1, -15, 5]].forEach(([dx, dy, r]) => px(x + dx - r / 2, y + dy, r, 3, "#c8d4ff", .1)); }

  // Blocks: fillers fill every gap that is not a sector or the avenue.
  function gaps(row) {
    const used = SECTORS.filter(z => z.y === row).map(z => [z.x * 16, (z.x + z.w) * 16])
      .concat([[AVENUE.x - 2, AVENUE.x + AVENUE.w + 2]]).sort((a, b) => a[0] - b[0]);
    const out = []; let x = 0;
    used.forEach(([a, b]) => { if (a > x) out.push([x, a]); x = Math.max(x, b); });
    if (x < W) out.push([x, W]);
    return out;
  }
  function split(from, to, min, max) {
    const out = []; let x = from;
    while (x < to) { let w = Math.min(to - x, min + Math.floor(rand() * (max - min + 1))); if (to - x - w < min) w = to - x; out.push([x, w]); x += w; }
    return out;
  }

  gaps(3).forEach(([a, b]) => split(a, b, 14, 30).forEach(([x, w]) => building(x, w, Math.floor(rand() * 34), STREET.topBot)));
  [[0, AVENUE.x - 2], [AVENUE.x + AVENUE.w + 2, W]].forEach(([a, b]) => split(a, b, 30, 60).forEach(([x, w]) => rooftop(x, w, STREET.roofs, H)));
  helipad(AVENUE.x + AVENUE.w + 40, STREET.roofs + 18);
  gaps(9).forEach(([a, b]) => split(a, b, 14, 30).forEach(([x, w]) => { rooftop(x, w, STREET.blockTop, STREET.blockRoof); building(x, w, STREET.blockRoof, STREET.blockBot); }));

  SECTORS.filter(z => z.kind !== "tower").forEach(sector);
  [26, 90, 150, 196, 262, 330, 384].forEach(x => lamp(x, 110));
  [70, 148, 198, 262, 330, 390].forEach(x => lamp(x, 204));
  vending(146, 108, PAL.cyan); vending(64, 204, PAL.magenta); vending(258, 108, PAL.yellow);
  steam(120, 220); steam(300, 128);
  if (mode !== "game") {   // the walkable world drives its own cars
    car(92, 124, PAL.magenta, 1); car(232, 113, PAL.cyan, -1); car(338, 124, PAL.yellow, 1);
    car(66, 207, PAL.lime, -1); car(252, 216, PAL.orange, 1);
  }
  sector(SECTORS.find(z => z.kind === "tower"));   // last: the tower stands in front of the street behind it

  // Light pass: neon glow is added, never painted, so dark surfaces stay readable.
  // "game" mode draws the empty city: Phaser (game.js) adds the walking people and Birdie on top.
  const people = { scene: SCENE_PEOPLE, map: MAP_PEOPLE, game: [] }[mode], drone = DRONE[mode];
  if (drone) light(drone[0] * 16 + 6, drone[1] * 16 + 6, 10, PAL.cyan, .4);
  ctx.globalCompositeOperation = "lighter";
  lights.forEach(l => {
    if (l.beam) {
      const g = ctx.createLinearGradient(0, l.y * S, 0, 0);
      g.addColorStop(0, rgba(l.c, .35)); g.addColorStop(1, rgba(l.c, 0));
      ctx.fillStyle = g; ctx.fillRect((l.x - 3) * S, 0, 6 * S, l.y * S);
      return;
    }
    ctx.save();
    ctx.translate(l.x * S, l.y * S); ctx.scale(1, l.sy);
    const g = ctx.createRadialGradient(0, 0, 0, 0, 0, l.r * S);
    g.addColorStop(0, rgba(l.c, l.a)); g.addColorStop(1, rgba(l.c, 0));
    ctx.fillStyle = g; ctx.fillRect(-l.r * S, -l.r * S, l.r * 2 * S, l.r * 2 * S);
    ctx.restore();
  });
  ctx.globalCompositeOperation = "source-over";

  // People and Birdie, then rain over everything.
  people.forEach(([key, tx, ty]) => {
    const x = Math.round(tx * 16), y = Math.round(ty * 16);
    ctx.fillStyle = "rgba(0,0,0,.45)";
    ctx.beginPath(); ctx.ellipse((x + 8) * S, (y + 15.5) * S, 5 * S, 1.5 * S, 0, 0, Math.PI * 2); ctx.fill();
    drawPerson(ctx, key, x * S, y * S, S);
  });
  if (drone) {
    const [dx, dy] = drone;
    ctx.fillStyle = "rgba(0,0,0,.35)";
    ctx.beginPath(); ctx.ellipse((dx * 16 + 6) * S, (dy * 16 + 20) * S, 4 * S, 1.2 * S, 0, 0, Math.PI * 2); ctx.fill();
    drawGrid(ctx, ART.bird, ART_PAL, Math.round(dx * 16) * S, Math.round(dy * 16) * S, S);
  }
  if (mode !== "game") for (let i = 0; i < 220; i++) px(rand() * W, rand() * H, 1, 3 + Math.floor(rand() * 3), "#9fb8ff", .14);
  return live;
}

// A hover car for the walkable world (same look as the cars baked into the static map).
function carCanvas(c, dir) {
  const cv = document.createElement("canvas"), S = SCALE, ctx = cv.getContext("2d");
  cv.width = 16 * S; cv.height = 8 * S;
  const px = (x, y, w, h, col, a = 1) => { ctx.globalAlpha = a; ctx.fillStyle = col; ctx.fillRect(x * S, y * S, w * S, h * S); ctx.globalAlpha = 1; };
  const front = dir > 0 ? 15 : 0, back = dir > 0 ? 0 : 15;
  px(0, 1, 16, 6, "#22203a"); px(1, 1, 14, 1, "#3a3660");
  px(4, 2, 8, 3, mix(c, PAL.ink, .5)); px(dir > 0 ? 11 : 4, 2, 1, 3, "#7fe9ff", .7);
  px(front, 2, 1, 1, PAL.white); px(front, 5, 1, 1, PAL.white);
  px(back, 2, 1, 1, PAL.red); px(back, 5, 1, 1, PAL.red);
  px(1, 7, 14, 1, c);
  return cv;
}
// Soft round light in one colour, used with additive blending for neon flicker, lamps and car lights.
function glowCanvas(c, r = 32) {
  const cv = document.createElement("canvas"), ctx = cv.getContext("2d");
  cv.width = cv.height = r * 2;
  const g = ctx.createRadialGradient(r, r, 0, r, r, r);
  g.addColorStop(0, rgba(c, .9)); g.addColorStop(1, rgba(c, 0));
  ctx.fillStyle = g; ctx.fillRect(0, 0, r * 2, r * 2);
  return cv;
}

function uiNode(tag, className, ...children) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  node.append(...children);
  return node;
}

function actorCanvas(art, person, scale) {
  const canvas = document.createElement("canvas");
  if (person) canvas.dataset.person = person;
  else canvas.dataset.art = art;
  if (scale) canvas.dataset.scale = scale;
  return canvas;
}

// Prototype copy supports bold and muted text without parsing arbitrary HTML.
function renderFormattedText(container, line) {
  const content = document.createDocumentFragment();
  let offset = 0;
  for (const match of line.matchAll(/<b>([^<>]*)<\/b>|<span class="mute">([^<>]*)<\/span>/g)) {
    const [token, bold, muted] = match;
    content.append(line.slice(offset, match.index),
      bold === undefined ? uiNode("span", "mute", muted) : uiNode("b", "", bold));
    offset = match.index + token.length;
  }
  content.append(line.slice(offset));
  container.replaceChildren(content);
}

// Sector name tags, the quest marker and NEXUS locks are HTML so text stays crisp.
function renderSectorOverlays(layer) {
  SECTORS.forEach(z => {
    const cx = (z.x + z.w / 2) * T;
    const tag = document.createElement("div");
    tag.className = "zone-tag";
    tag.style.left = `${cx}px`;
    tag.style.top = `${z.y * T + 4}px`;
    const title = uiNode("div", "sector-tag", z.name, uiNode("span", "chip lv", z.lv));
    title.style.setProperty("--neon", z.neon);
    if (z.state === "done") title.append(uiNode("span", "chip done", "DONE"));
    tag.append(title);
    layer.appendChild(tag);

    if (z.state === "current") {
      const m = document.createElement("canvas");
      m.className = "marker"; m.dataset.art = "marker";
      m.style.left = `${cx}px`; m.style.top = `${z.y * T - 40}px`;
      layer.appendChild(m);
    }
    if (z.state === "locked") {
      const lock = document.createElement("div");
      lock.className = "lock";
      Object.assign(lock.style, { left: `${z.x * T - 9}px`, top: `${z.y * T + 27}px`, width: `${z.w * T + 18}px`, height: `${2.5 * T}px` });
      lock.append(actorCanvas("padlock"), uiNode("span", "", "NEXUS LOCK"),
        uiNode("span", "", `${z.lv.replace("LV", "LV ")} REQUIRED`));
      layer.appendChild(lock);
    }
  });
}

// <canvas data-art="name" data-scale="n"> and <canvas data-person="key" data-scale="n">.
function renderIcons() {
  document.querySelectorAll("canvas[data-art]").forEach(cv => {
    const name = cv.dataset.art, grid = ART[name], s = +cv.dataset.scale || SCALE;
    cv.width = Math.max(...grid.map(r => r.length)) * s;
    cv.height = grid.length * s;
    drawGrid(cv.getContext("2d"), grid, CHIP_PAL[name] || ART_PAL, 0, 0, s);
  });
  document.querySelectorAll("canvas[data-person]").forEach(cv => {
    const s = +cv.dataset.scale || SCALE;
    cv.width = cv.height = 16 * s;
    drawPerson(cv.getContext("2d"), cv.dataset.person, 0, 0, s);
  });
}

window.addEventListener("DOMContentLoaded", () => {
  // Ask for the world font explicitly: fonts.ready alone resolves before any VT323 text exists, so the sector tags could fall back to a system font.
  const fonts = document.fonts ? Promise.all([document.fonts.load("21px VT323"), document.fonts.load("24px 'Jersey 10'")]).then(() => document.fonts.ready) : null;
  Promise.resolve(fonts).catch(() => {}).then(() => {
    document.querySelectorAll("[data-sectors]").forEach(renderSectorOverlays);
    document.querySelectorAll("canvas[data-world]").forEach(cv => drawCity(cv, cv.dataset.world));
    renderIcons();
  });
});

// React mounts new prototype-derived screens after DOMContentLoaded. Re-render only the
// code-owned canvases when those screens announce that they are ready.
window.addEventListener("littlebird:render-prototype", () => {
  renderIcons();
  document.querySelectorAll("[data-sectors]").forEach(renderSectorOverlays);
  document.querySelectorAll("canvas[data-world]").forEach(cv => drawCity(cv, cv.dataset.world));
});
