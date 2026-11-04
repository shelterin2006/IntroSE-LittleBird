// Draws the RPG mockups from Kenney CC0 tilesheets (16 px tiles, 12 per row) at one fixed scale.

const SCALE = 3;
const T = 16 * SCALE;
const COLS = 27, ROWS = 17;
const SHEETS = { town: "assets/tiny-town.png", dungeon: "assets/tiny-dungeon.png" };
const img = {};

// Small extra sprites the packs do not have (companion bird, heart, star), in the packs' palette.
const ART_PAL = { k: "#3e2731", y: "#f4b41b", h: "#ffe478", d: "#c28d16", o: "#e07438", r: "#c94b3c", R: "#e8806d", g: "#8a7f8f", G: "#b3aab5" };
const ART = {
  bird: ["....kkkk....", "...khhyyk...", "..khyykyyk..", "..kyyyyyyook", ".kyyyyyyyk..", "kddyyyyyyk..", "kdddyyyyk...", ".kkyyyyk....", "...kokok...."],
  heart: [".kk.kk.", "kRrkrrk", "krrrrrk", ".krrrk.", "..krk..", "...k..."],
  heartEmpty: [".kk.kk.", "kGgkggk", "kgggggk", ".kgggk.", "..kgk..", "...k..."],
  star: ["....k....", "...khk...", "...kyk...", "kkkhyykkk", "khyyyyydk", ".kyyyyydk", "..kyyydk.", ".kyydyydk", ".kk...kk."],
  lamp: ["..kkk..", ".kyhyk.", "kyhhhyk", "kyhhhyk", ".kyyyk.", "..kdk..", ".kkkkk."],
  bell: ["...kk...", "..kyyk..", ".kyhyyk.", ".kyhyyk.", "kyhyyyyk", "kyyyyydk", "kkkkkkkk", "...kk..."],
  feather: [".....kk", "....khk", "...khyk", "..khyk.", ".khyk..", ".kyk...", "kk....."],
  coin: [".kkkk.", "khhyyk", "khyydk", "khyydk", "kyyddk", ".kkkk."],
  starEmpty: ["....k....", "...kGk...", "...kgk...", "kkkGggkkk", "kGgggggGk", ".kgggggk.", "..kgggk..", ".kggkggk.", ".kk...kk."],
};

const ZONES = [
  { name: "Photo Studio", part: "P1", skill: "listen", x: 2, y: 3, w: 3, style: "red", state: "done" },
  { name: "Café", part: "P2", skill: "listen", x: 6, y: 3, w: 3, style: "red", state: "done" },
  { name: "Office", part: "P3", skill: "listen", x: 12, y: 3, w: 4, style: "blue", state: "current" },
  { name: "Airport", part: "P4", skill: "listen", x: 17, y: 3, w: 3, style: "blue", state: "open" },
  { name: "Clock Tower", part: "MOCK", skill: "boss", x: 1, y: 9, w: 3, style: "castle", state: "boss" },
  { name: "Library", part: "P5", skill: "read", x: 5, y: 9, w: 4, style: "red", state: "open" },
  { name: "Post Office", part: "P6", skill: "read", x: 13, y: 9, w: 3, style: "blue", state: "locked" },
  { name: "News Center", part: "P7", skill: "read", x: 17, y: 9, w: 3, style: "red", state: "locked" },
];

// Decorations placed by hand so the village reads as composed, not random.
const DECOR = [
  [5, 2, 5], [12, 2, 5], [18, 2, 5], [9, 2, 2], [10, 2, 2], [15, 2, 28], [4, 2, 2],
  [5, 5, 83], [16, 5, 83],
  [5, 8, 80], [6, 8, 81], [7, 8, 81], [8, 8, 82], [2, 8, 2], [3, 8, 2], [12, 8, 2], [16, 8, 5], [20, 8, 29],
  [12, 9, 104], [9, 10, 94], [20, 11, 5], [9, 11, 2],
  [3, 14, 4], [3, 15, 16], [6, 14, 4], [6, 15, 16], [15, 14, 4], [15, 15, 16], [19, 14, 3], [19, 15, 15],
  [8, 15, 5], [12, 14, 29], [13, 15, 5], [17, 15, 2], [1, 14, 28], [10, 15, 2], [20, 14, 28],
  [20, 9, 4], [20, 10, 16], [16, 11, 28],
];
const MAP_NPCS = [["dungeon", 99, 7, 7], ["dungeon", 100, 8, 12.4], ["dungeon", 112, 16.4, 7.2], ["dungeon", 87, 4, 12.2]];

function tile(ctx, sheet, n, x, y, scale = SCALE) {
  ctx.drawImage(img[sheet], (n % 12) * 16, Math.floor(n / 12) * 16, 16, 16, x, y, 16 * scale, 16 * scale);
}

function art(ctx, name, x, y, s = SCALE) {
  ART[name].forEach((row, j) => [...row].forEach((ch, i) => {
    if (!ART_PAL[ch]) return;
    ctx.fillStyle = ART_PAL[ch];
    ctx.fillRect(x + i * s, y + j * s, s, s);
  }));
}

function shadow(ctx, cx, y, w) {
  ctx.fillStyle = "rgba(30,20,40,.28)";
  ctx.beginPath();
  ctx.ellipse(cx, y, w, SCALE * 2, 0, 0, Math.PI * 2);
  ctx.fill();
}

function character(ctx, sheet, n, tx, ty) {
  const x = Math.round(tx * T), y = Math.round(ty * T);
  shadow(ctx, x + T / 2, y + T - 3, T * 0.32);
  tile(ctx, sheet, n, x, y);
}

function rng(seed) {
  return () => { seed = (seed * 1664525 + 1013904223) % 4294967296; return seed / 4294967296; };
}

function buildingTiles(z) {
  if (z.style === "castle") return [[99, 100, 101], [111, 112, 113], [123, 124, 125]];
  const [roofA, roofB, wall] = z.style === "red" ? [[52, 53, 54], [64, 65, 66], [84, 85, 84]] : [[48, 49, 50], [60, 61, 62], [88, 89, 88]];
  const widen = r => [r[0], ...Array(z.w - 2).fill(r[1]), r[2]];
  return [widen(roofA), widen(roofB), [wall[0], wall[1], ...Array(z.w - 2).fill(wall[2])]];
}

function drawWorld(cv, mode) {
  cv.width = COLS * T; cv.height = ROWS * T;
  const ctx = cv.getContext("2d"), rand = rng(11);
  ctx.imageSmoothingEnabled = false;

  const forest = (x, y) => x <= 0 || x >= 21 || y <= 1 || y >= 16 || x < 0 || y < 0
    || (x === 1 && (y === 2 || y === 15)) || (x === 20 && (y === 2 || y === 15));
  const road = (x, y) => x >= 1 && x <= 20 && ((y >= 6 && y <= 7) || (y >= 12 && y <= 13) || (x >= 10 && x <= 11 && y >= 6 && y <= 13));

  for (let y = 0; y < ROWS; y++) for (let x = 0; x < COLS; x++) {
    const r = rand();
    tile(ctx, "town", r < .06 ? 2 : r < .3 ? 1 : 0, x * T, y * T);
    if (road(x, y)) {
      const n = !road(x, y - 1), s = !road(x, y + 1), w = !road(x - 1, y), e = !road(x + 1, y);
      const id = n && w ? 12 : n && e ? 14 : s && w ? 36 : s && e ? 38 : n ? 13 : s ? 37 : w ? 24 : e ? 26 : 25;
      tile(ctx, "town", id, x * T, y * T);
    }
  }
  DECOR.forEach(([x, y, n]) => tile(ctx, "town", n, x * T, y * T));
  ZONES.forEach(z => buildingTiles(z).forEach((row, j) => row.forEach((n, i) => tile(ctx, "town", n, (z.x + i) * T, (z.y + j) * T))));

  const npcs = mode === "scene"
    ? [["dungeon", 99, 13, 6], ["dungeon", 98, 14.2, 6.3], ["dungeon", 85, 11.8, 7]]
    : [...MAP_NPCS, ["dungeon", 85, 13, 6.1]];
  npcs.forEach(([sheet, n, x, y]) => character(ctx, sheet, n, x, y));
  const bird = mode === "scene" ? [11.2, 6.75] : [13.75, 6.15];
  shadow(ctx, bird[0] * T + 18, bird[1] * T + 30, 12);
  art(ctx, "bird", Math.round(bird[0] * T), Math.round(bird[1] * T));

  // Forest last so its canopy overlaps the grass edge.
  for (let y = 0; y < ROWS; y++) for (let x = 0; x < COLS; x++) {
    if (!forest(x, y)) continue;
    const n = !forest(x, y - 1), s = !forest(x, y + 1), w = !forest(x - 1, y), e = !forest(x + 1, y);
    const id = n && w ? 6 : n && e ? 8 : s && w ? 30 : s && e ? 32 : n ? 7 : s ? 31 : w ? 18 : e ? 20 : 19;
    tile(ctx, "town", id, x * T, y * T);
  }
}

// Zone name tags, quest marker and locks are HTML so text stays crisp.
function renderZoneOverlays(layer) {
  ZONES.forEach(z => {
    const cx = (z.x + z.w / 2) * T;
    const tag = document.createElement("div");
    tag.className = "zone-tag";
    tag.style.left = `${cx}px`;
    tag.style.top = `${z.y * T + 4}px`;
    const chip = `<span class="chip ${z.skill}">${z.part}</span>`;
    const done = z.state === "done" ? `<span class="chip done">DONE</span>` : "";
    tag.innerHTML = `<div class="tag">${z.name} ${chip}${done}</div>`;
    layer.appendChild(tag);

    if (z.state === "current") {
      const m = document.createElement("img");
      m.className = "marker"; m.src = "assets/ui/tile_0077.png"; m.width = 48; m.height = 48;
      m.style.left = `${cx}px`; m.style.top = `${z.y * T - 46}px`;
      layer.appendChild(m);
    }
    if (z.state === "locked") {
      const lock = document.createElement("div");
      lock.className = "lock";
      Object.assign(lock.style, { left: `${z.x * T - 9}px`, top: `${z.y * T + 27}px`, width: `${z.w * T + 18}px`, height: `${2.5 * T}px` });
      lock.innerHTML = `<canvas data-tile="town:117" data-scale="3"></canvas><span class="outline-text">LOCKED</span>`;
      layer.appendChild(lock);
    }
  });
}

// <canvas data-tile="sheet:index" data-scale="n"> and <canvas data-art="name" data-scale="n">.
function renderIcons() {
  document.querySelectorAll("canvas[data-tile]").forEach(cv => {
    const [sheet, n] = cv.dataset.tile.split(":");
    const s = +cv.dataset.scale || SCALE;
    cv.width = cv.height = 16 * s;
    const ctx = cv.getContext("2d");
    ctx.imageSmoothingEnabled = false;
    tile(ctx, sheet, +n, 0, 0, s);
  });
  document.querySelectorAll("canvas[data-art]").forEach(cv => {
    const grid = ART[cv.dataset.art], s = +cv.dataset.scale || SCALE;
    cv.width = Math.max(...grid.map(r => r.length)) * s;
    cv.height = grid.length * s;
    art(cv.getContext("2d"), cv.dataset.art, 0, 0, s);
  });
}

function loadSheets() {
  return Promise.all(Object.entries(SHEETS).map(([k, src]) => new Promise(res => {
    img[k] = new Image(); img[k].onload = res; img[k].src = src;
  })));
}

window.addEventListener("DOMContentLoaded", () => {
  Promise.all([loadSheets(), document.fonts ? document.fonts.ready : null]).then(() => {
    document.querySelectorAll("[data-zones]").forEach(renderZoneOverlays);
    document.querySelectorAll("canvas[data-world]").forEach(cv => drawWorld(cv, cv.dataset.world));
    renderIcons();
  });
});
