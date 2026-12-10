export const SCALE = 3;
export const TILE = 16 * SCALE;
export const MAP_COLS = 27;
export const MAP_ROWS = 17;
export const ART_W = MAP_COLS * 16;
export const ART_H = MAP_ROWS * 16;

export const BASE_PAL = {
  ink: "#07060d",
  far: "#0d0c1c",
  farWin: "#24365a",
  walk: "#17152c",
  walkLine: "#1f1c39",
  curb: "#3a3562",
  road: "#0b0a16",
  lane: "#3d3868",
  zebra: "#2a2750",
  roof: "#131128",
  roofEdge: "#2b2850",
  metal: "#2f2b4c",
  metalHi: "#4a4570",
  winOff: "#0e0d1f",
  shop: "#0a0916",
  cyan: "#00f0ff",
  magenta: "#ff2a6d",
  yellow: "#fcee0a",
  purple: "#c04dff",
  lime: "#39ff9f",
  orange: "#ff8a1f",
  red: "#ff3b5c",
  blue: "#4d7cff",
  white: "#e9f6ff",
} as const;

export function rgb(hex: string): [number, number, number] {
  const n = Number.parseInt(hex.slice(1), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

export function rgba(hex: string, a: number): string {
  const [r, g, b] = rgb(hex);
  return `rgba(${r},${g},${b},${a})`;
}

export function mix(hex: string, other: string, t: number): string {
  const [r1, g1, b1] = rgb(hex);
  const [r2, g2, b2] = rgb(other);
  const parts = [
    Math.round(r1 + (r2 - r1) * t),
    Math.round(g1 + (g2 - g1) * t),
    Math.round(b1 + (b2 - b1) * t),
  ];
  return "#" + parts.map((v) => v.toString(16).padStart(2, "0")).join("");
}

export function createRng(seed: number): () => number {
  let state = seed;
  return () => {
    state = (state * 1664525 + 1013904223) % 4294967296;
    return state / 4294967296;
  };
}
