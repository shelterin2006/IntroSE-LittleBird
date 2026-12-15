import Phaser from "phaser";
import { ART_H, ART_W, BASE_PAL, SCALE, mix } from "../art/palette";
import { createCarCanvas, createGlowCanvas } from "../art/sprites";
import type { LiveMapFeatures } from "../maps/map-renderer";
import type {
  AmbientKind,
  BuildingSlot,
  LayoutGeometry,
  MapDefinition,
  TrafficKind,
  TrafficLane,
} from "../maps/types";

export interface AmbientEffectsOptions {
  scene: Phaser.Scene;
  map: MapDefinition;
  geometry: LayoutGeometry;
  live: LiveMapFeatures;
  texturePrefix: string;
}

export interface AmbientEffectsController {
  update(time: number, delta: number): void;
  destroy(): void;
}

interface SignState {
  glow: Phaser.GameObjects.Image;
  cover: Phaser.GameObjects.Rectangle;
  next: number;
  flicks: number;
  phase: number;
}

interface WindowState {
  off: Phaser.GameObjects.Rectangle;
  on: Phaser.GameObjects.Image;
  next: number;
}

interface TrafficMover {
  lane: TrafficLane;
  x: number;
  widthArt: number;
  heightArt: number;
  bobAmp: number;
  spinPulse: boolean;
  phase: number;
  sprite: Phaser.GameObjects.Image;
  lamp: Phaser.GameObjects.Image;
  under: Phaser.GameObjects.Image;
}

interface ParticleState {
  node: Phaser.GameObjects.Rectangle;
  vx: number;
  vy: number;
  baseAlpha: number;
  swayAmp: number;
  swayFreq: number;
  pulseSpeed: number;
  phase: number;
  verticalPrimary: boolean;
}

interface AmbientPreset {
  wRange: readonly [number, number];
  hRange: readonly [number, number];
  vxRange: readonly [number, number];
  vyRange: readonly [number, number];
  alphaRange: readonly [number, number];
  swayAmp: number;
  swayFreq: number;
  pulseSpeed: number;
  verticalPrimary: boolean;
  useAccentColors?: boolean;
}

interface TrafficDesign {
  w: number;
  h: number;
  bobAmp: number;
  spinPulse: boolean;
  paint: (
    px: (x: number, y: number, w: number, h: number, col: string, alpha?: number) => void,
    w: number,
    h: number,
    color: string,
    dir: 1 | -1,
  ) => void;
}

const PARTICLE_DEPTH = 100000;
const WORLD_W = ART_W * SCALE;
const WORLD_H = ART_H * SCALE;

function randRange(min: number, max: number): number {
  return min + Math.random() * (max - min);
}

function hexColor(hex: string): number {
  const parsed = Number.parseInt(hex.replace("#", ""), 16);
  return Number.isNaN(parsed) ? 0xffffff : parsed;
}

function wrapModulo(value: number, min: number, max: number): number {
  const span = Math.max(1, max - min);
  if (value > max) return min + ((value - min) % span);
  if (value < min) return max - ((min - value) % span);
  return value;
}

const AMBIENT_PRESETS: Record<AmbientKind, AmbientPreset> = {
  rain: {
    wRange: [1, 1],
    hRange: [4, 4.5],
    vxRange: [-20, -20],
    vyRange: [186, 188],
    alphaRange: [0.22, 0.22],
    swayAmp: 0,
    swayFreq: 0,
    pulseSpeed: 0,
    verticalPrimary: true,
  },
  "harbor-mist": {
    wRange: [10, 24],
    hRange: [2, 3.5],
    vxRange: [12, 24],
    vyRange: [-1.5, 1.5],
    alphaRange: [0.08, 0.14],
    swayAmp: 4,
    swayFreq: 1.1,
    pulseSpeed: 0.9,
    verticalPrimary: false,
  },
  sparks: {
    wRange: [1, 2],
    hRange: [1, 2],
    vxRange: [-10, 10],
    vyRange: [-42, -22],
    alphaRange: [0.55, 0.88],
    swayAmp: 12,
    swayFreq: 4.2,
    pulseSpeed: 6,
    verticalPrimary: true,
    useAccentColors: true,
  },
  "subway-dust": {
    wRange: [1, 2],
    hRange: [1, 2],
    vxRange: [6, 16],
    vyRange: [-4, 4],
    alphaRange: [0.22, 0.45],
    swayAmp: 5,
    swayFreq: 1.6,
    pulseSpeed: 2.2,
    verticalPrimary: false,
  },
  "holo-petals": {
    wRange: [2, 2.5],
    hRange: [1.5, 2],
    vxRange: [-8, 10],
    vyRange: [14, 28],
    alphaRange: [0.42, 0.72],
    swayAmp: 14,
    swayFreq: 2.4,
    pulseSpeed: 2.8,
    verticalPrimary: true,
    useAccentColors: true,
  },
  "data-streams": {
    wRange: [1, 1],
    hRange: [3, 6],
    vxRange: [0, 0],
    vyRange: [65, 130],
    alphaRange: [0.2, 0.45],
    swayAmp: 0,
    swayFreq: 0,
    pulseSpeed: 4,
    verticalPrimary: true,
    useAccentColors: true,
  },
  clouds: {
    wRange: [16, 34],
    hRange: [3, 5],
    vxRange: [12, 26],
    vyRange: [0, 0],
    alphaRange: [0.08, 0.14],
    swayAmp: 2,
    swayFreq: 0.6,
    pulseSpeed: 0.6,
    verticalPrimary: false,
  },
  "laser-grid": {
    wRange: [18, 36],
    hRange: [1, 1],
    vxRange: [45, 95],
    vyRange: [0, 0],
    alphaRange: [0.16, 0.28],
    swayAmp: 0,
    swayFreq: 0,
    pulseSpeed: 5,
    verticalPrimary: false,
  },
  starfield: {
    wRange: [1, 2],
    hRange: [1, 2],
    vxRange: [-18, -6],
    vyRange: [0, 0],
    alphaRange: [0.35, 0.85],
    swayAmp: 0,
    swayFreq: 0,
    pulseSpeed: 3.4,
    verticalPrimary: false,
    useAccentColors: true,
  },
  "golden-embers": {
    wRange: [1, 2],
    hRange: [2, 3],
    vxRange: [-6, 6],
    vyRange: [-28, -14],
    alphaRange: [0.35, 0.75],
    swayAmp: 9,
    swayFreq: 2,
    pulseSpeed: 3.2,
    verticalPrimary: true,
    useAccentColors: true,
  },
};

const TRAFFIC_DESIGNS: Record<TrafficKind, TrafficDesign> = {
  "hover-car": {
    w: 16,
    h: 8,
    bobAmp: 0,
    spinPulse: false,
    paint: () => {},
  },
  barge: {
    w: 28,
    h: 9,
    bobAmp: 1.5,
    spinPulse: false,
    paint: (px, w, h, color, dir) => {
      const bow = dir > 0 ? w - 2 : 0;
      const stern = dir > 0 ? 0 : w - 2;
      px(0, 1, w, h - 1, "#1c2836");
      px(1, 0, w - 2, 1, "#33475e");
      px(3, 2, 10, 5, mix(color, BASE_PAL.ink, 0.25));
      px(15, 2, 9, 5, color, 0.85);
      px(bow, 3, 2, 2, BASE_PAL.white);
      px(stern, 3, 2, 3, "#6be8e0", 0.55);
    },
  },
  "rail-cart": {
    w: 16,
    h: 7,
    bobAmp: 0,
    spinPulse: false,
    paint: (px, w, _h, color, dir) => {
      const front = dir > 0 ? w - 1 : 0;
      px(0, 1, w, 5, "#2c2934");
      px(2, 0, w - 4, 4, color, 0.85);
      px(4, 1, w - 8, 2, BASE_PAL.white, 0.45);
      px(front, 2, 1, 2, BASE_PAL.yellow);
      px(2, 6, 3, 1, "#555264");
      px(w - 5, 6, 3, 1, "#555264");
    },
  },
  "metro-train": {
    w: 42,
    h: 8,
    bobAmp: 0,
    spinPulse: false,
    paint: (px, w, _h, color, dir) => {
      const front = dir > 0 ? w - 2 : 0;
      px(0, 0, w, 8, "#20243a");
      px(1, 0, w - 2, 1, "#3c4366");
      px(2, 2, w - 4, 2, color, 0.9);
      for (let wx = 4; wx < w - 5; wx += 5) {
        px(wx, 4, 3, 2, "#89e8ff", 0.75);
      }
      px(front, 2, 2, 4, BASE_PAL.white);
    },
  },
  "delivery-drone": {
    w: 10,
    h: 5,
    bobAmp: 3,
    spinPulse: false,
    paint: (px, w, _h, color) => {
      px(0, 1, 3, 1, BASE_PAL.metalHi);
      px(w - 3, 1, 3, 1, BASE_PAL.metalHi);
      px(2, 1, 6, 3, "#1d1b33");
      px(3, 2, 4, 2, color);
      px(4, 0, 2, 1, BASE_PAL.white);
    },
  },
  "data-pulse": {
    w: 14,
    h: 3,
    bobAmp: 0,
    spinPulse: false,
    paint: (px, w, _h, color, dir) => {
      px(0, 1, w, 1, color, 0.45);
      px(dir > 0 ? 4 : 0, 0, w - 4, 3, color, 0.85);
      px(dir > 0 ? w - 4 : 0, 0, 4, 3, BASE_PAL.white);
    },
  },
  monorail: {
    w: 44,
    h: 8,
    bobAmp: 1,
    spinPulse: false,
    paint: (px, w, _h, color, dir) => {
      const front = dir > 0 ? w - 3 : 0;
      px(1, 0, w - 2, 7, "#26334d");
      px(2, 1, w - 4, 2, color, 0.9);
      for (let wx = 4; wx < w - 6; wx += 4) {
        px(wx, 3, 3, 2, "#e2f5ff", 0.8);
      }
      px(0, 7, w, 1, color, 0.7);
      px(front, 2, 3, 3, BASE_PAL.white);
    },
  },
  "patrol-drone": {
    w: 10,
    h: 5,
    bobAmp: 2.5,
    spinPulse: false,
    paint: (px, w, _h, color, dir) => {
      px(1, 0, w - 2, 4, "#1d1c26");
      px(0, 1, 2, 2, "#39374a");
      px(w - 2, 1, 2, 2, "#39374a");
      px(dir > 0 ? w - 4 : 2, 2, 2, 2, color);
      px(4, 4, 2, 1, BASE_PAL.white, 0.75);
    },
  },
  "shuttle-pod": {
    w: 18,
    h: 7,
    bobAmp: 2,
    spinPulse: false,
    paint: (px, w, _h, color, dir) => {
      const front = dir > 0 ? w - 2 : 0;
      const back = dir > 0 ? 0 : w - 2;
      px(1, 1, w - 2, 5, "#1f2242");
      px(3, 0, w - 6, 1, color);
      px(dir > 0 ? 11 : 4, 2, 3, 2, "#8be9ff", 0.85);
      px(front, 2, 2, 2, BASE_PAL.white);
      px(back, 2, 2, 3, color, 0.9);
    },
  },
  "nexus-ring": {
    w: 14,
    h: 6,
    bobAmp: 2.5,
    spinPulse: true,
    paint: (px, w, h, color) => {
      px(2, 0, w - 4, 1, color, 0.9);
      px(0, 2, 2, 2, color, 0.85);
      px(w - 2, 2, 2, 2, color, 0.85);
      px(2, h - 1, w - 4, 1, color, 0.9);
      px(5, 2, 4, 2, BASE_PAL.white, 0.9);
    },
  },
};

function createTrafficCanvas(kind: TrafficKind, color: string, dir: 1 | -1): HTMLCanvasElement {
  if (kind === "hover-car") {
    return createCarCanvas(color, dir, SCALE);
  }
  const design = TRAFFIC_DESIGNS[kind];
  const canvas = document.createElement("canvas");
  canvas.width = design.w * SCALE;
  canvas.height = design.h * SCALE;
  const ctx = canvas.getContext("2d");
  if (!ctx) return canvas;

  ctx.imageSmoothingEnabled = false;
  const px = (x: number, y: number, w: number, h: number, col: string, alpha = 1) => {
    ctx.globalAlpha = alpha;
    ctx.fillStyle = col;
    ctx.fillRect(x * SCALE, y * SCALE, w * SCALE, h * SCALE);
    ctx.globalAlpha = 1;
  };
  design.paint(px, design.w, design.h, color, dir);
  return canvas;
}

function depthInsideOccluder(
  xArt: number,
  yArt: number,
  occludingSlots: readonly BuildingSlot[],
  defaultDepth: number,
): number {
  for (const slot of occludingSlots) {
    if (xArt >= slot.x && xArt <= slot.x + slot.w && yArt >= slot.top && yArt <= slot.bot) {
      return (slot.bot - 0.25) * SCALE;
    }
  }
  return defaultDepth;
}

/**
 * Spawns and animates district-specific neon signs, blinking windows, traffic lanes,
 * and all 10 ambient weather/atmospheric particle presets for a loaded MapDefinition.
 */
export function createAmbientEffects(options: AmbientEffectsOptions): AmbientEffectsController {
  const { scene, map, geometry, live, texturePrefix } = options;
  const occludingSlots = geometry.buildingSlots.filter((s) => s.occludesBehind);
  const createdTextures = new Set<string>();
  let destroyed = false;

  const ensureGlowTexture = (color: string): string => {
    const key = `${texturePrefix}-glow-${color.toLowerCase()}`;
    if (!scene.textures.exists(key)) {
      scene.textures.addCanvas(key, createGlowCanvas(color));
      createdTextures.add(key);
    }
    return key;
  };

  const ensureTrafficTexture = (lane: TrafficLane): { key: string; w: number; h: number } => {
    const design = TRAFFIC_DESIGNS[lane.kind];
    const key = `${texturePrefix}-traffic-${lane.kind}-${lane.color.toLowerCase()}-${lane.dir}`;
    if (!scene.textures.exists(key)) {
      scene.textures.addCanvas(key, createTrafficCanvas(lane.kind, lane.color, lane.dir));
      createdTextures.add(key);
    }
    return { key, w: design.w, h: design.h };
  };

  const signs: SignState[] = live.signs.map(([x, y, w, c]) => ({
    glow: scene.add
      .image(x * SCALE, y * SCALE, ensureGlowTexture(c))
      .setBlendMode(Phaser.BlendModes.ADD)
      .setDisplaySize(w * SCALE * 1.5, 22 * SCALE)
      .setAlpha(0.45)
      .setDepth(depthInsideOccluder(x, y, occludingSlots, 5)),
    cover: scene.add
      .rectangle((x - w / 2) * SCALE, (y - 5) * SCALE, w * SCALE, 10 * SCALE, 0x07060d, 0.82)
      .setOrigin(0, 0)
      .setVisible(false)
      .setDepth(depthInsideOccluder(x, y, occludingSlots, 4)),
    next: randRange(800, 6000),
    flicks: 0,
    phase: Math.random() * 6,
  }));

  const windows: WindowState[] = live.windows
    .filter(() => Math.random() < 0.22)
    .map(([x, y, c]) => ({
      off: scene.add
        .rectangle(x * SCALE, y * SCALE, 3 * SCALE, 4 * SCALE, hexColor(BASE_PAL.winOff))
        .setOrigin(0, 0)
        .setVisible(false)
        .setDepth(depthInsideOccluder(x, y, occludingSlots, 3)),
      on: scene.add
        .image((x + 1.5) * SCALE, (y + 2) * SCALE, ensureGlowTexture(c))
        .setBlendMode(Phaser.BlendModes.ADD)
        .setDisplaySize(12 * SCALE, 12 * SCALE)
        .setAlpha(0.25)
        .setDepth(depthInsideOccluder(x, y, occludingSlots, 3)),
      next: randRange(1000, 9000),
    }));

  const movers: TrafficMover[] = geometry.trafficLanes.map((lane, index) => {
    const tex = ensureTrafficTexture(lane);
    const design = TRAFFIC_DESIGNS[lane.kind];
    const span = Math.max(1, lane.xMax - lane.xMin);
    const initialX = lane.xMin + ((index * 97 + 30) % span);
    const baseDepth = (lane.y + Math.max(8, tex.h)) * SCALE;

    const sprite = scene.add
      .image(initialX * SCALE, lane.y * SCALE, tex.key)
      .setOrigin(0, 0)
      .setDepth(baseDepth);
    const lamp = scene.add
      .image(initialX * SCALE, lane.y * SCALE, ensureGlowTexture("#fff2c0"))
      .setBlendMode(Phaser.BlendModes.ADD)
      .setDisplaySize(Math.min(30, tex.w + 14) * SCALE, 12 * SCALE)
      .setAlpha(0.32)
      .setDepth(baseDepth);
    const under = scene.add
      .image(initialX * SCALE, lane.y * SCALE, ensureGlowTexture(lane.color))
      .setBlendMode(Phaser.BlendModes.ADD)
      .setDisplaySize((tex.w + 10) * SCALE, 8 * SCALE)
      .setAlpha(0.42)
      .setDepth(baseDepth - SCALE);

    return {
      lane,
      x: initialX,
      widthArt: tex.w,
      heightArt: tex.h,
      bobAmp: design.bobAmp,
      spinPulse: design.spinPulse,
      phase: index * 1.4,
      sprite,
      lamp,
      under,
    };
  });

  const preset = AMBIENT_PRESETS[map.ambient.kind];
  const particleCount = Math.max(12, Math.min(240, map.ambient.particleCount));
  const accentChoices = [
    hexColor(map.ambient.particleColor),
    hexColor(map.palette.accent1),
    hexColor(map.palette.accent2),
  ];

  const particles: ParticleState[] = Array.from({ length: particleCount }, (_, i) => {
    const w = randRange(preset.wRange[0], preset.wRange[1]) * SCALE;
    const h = randRange(preset.hRange[0], preset.hRange[1]) * SCALE;
    const baseAlpha = randRange(preset.alphaRange[0], preset.alphaRange[1]);
    const color = preset.useAccentColors ? accentChoices[i % accentChoices.length]! : accentChoices[0]!;
    const vx = randRange(preset.vxRange[0], preset.vxRange[1]) * SCALE;
    const vy = randRange(preset.vyRange[0], preset.vyRange[1]) * SCALE;
    const dirFlip = map.ambient.kind === "laser-grid" && i % 2 === 1 ? -1 : 1;

    const node = scene.add
      .rectangle(randRange(0, WORLD_W), randRange(0, WORLD_H), w, h, color, baseAlpha)
      .setDepth(PARTICLE_DEPTH);

    return {
      node,
      vx: vx * dirFlip,
      vy,
      baseAlpha,
      swayAmp: preset.swayAmp * SCALE,
      swayFreq: preset.swayFreq,
      pulseSpeed: preset.pulseSpeed,
      phase: randRange(0, Math.PI * 2),
      verticalPrimary: preset.verticalPrimary,
    };
  });

  return {
    update(time, delta) {
      if (destroyed) return;
      const dt = Math.min(delta, 250) / 1000;
      const timeSec = time / 1000;

      for (const s of signs) {
        s.next -= delta;
        if (s.next <= 0) {
          if (!s.flicks) s.flicks = 2 + Math.floor(Math.random() * 5);
          const off = s.flicks % 2 === 1;
          s.cover.setVisible(off);
          s.glow.setAlpha(off ? 0.05 : 0.45);
          s.flicks -= 1;
          s.next = s.flicks ? randRange(50, 140) : randRange(2500, 9000);
          if (!s.flicks) {
            s.cover.setVisible(false);
            s.glow.setAlpha(0.45);
          }
        } else if (!s.cover.visible) {
          s.glow.setAlpha(0.4 + Math.sin(time / 400 + s.phase) * 0.06);
        }
      }

      for (const w of windows) {
        w.next -= delta;
        if (w.next <= 0) {
          const dark = !w.off.visible;
          w.off.setVisible(dark);
          w.on.setVisible(!dark);
          w.next = dark ? randRange(2000, 7000) : randRange(4000, 14000);
        }
      }

      for (const mover of movers) {
        const { lane } = mover;
        mover.x = wrapModulo(mover.x + lane.dir * lane.speed * dt, lane.xMin, lane.xMax);
        const bob = mover.bobAmp ? Math.sin(time / 240 + mover.phase) * mover.bobAmp : 0;
        const yPos = (lane.y + bob) * SCALE;
        const front = mover.x + (lane.dir > 0 ? mover.widthArt + 6 : -6);

        mover.sprite.setPosition(mover.x * SCALE, yPos);
        if (mover.spinPulse) {
          mover.sprite.setScale(0.8 + 0.25 * Math.abs(Math.cos(time / 320 + mover.phase)), 1);
        }
        mover.lamp.setPosition(front * SCALE, (lane.y + mover.heightArt / 2 + bob) * SCALE);
        mover.under.setPosition(
          (mover.x + mover.widthArt / 2) * SCALE,
          (lane.y + mover.heightArt + bob) * SCALE,
        );
      }

      for (const p of particles) {
        const swayX =
          p.swayAmp && p.verticalPrimary
            ? Math.sin(timeSec * p.swayFreq + p.phase) * p.swayAmp * dt
            : 0;
        const swayY =
          p.swayAmp && !p.verticalPrimary
            ? Math.sin(timeSec * p.swayFreq + p.phase) * p.swayAmp * dt
            : 0;

        let nx = p.node.x + p.vx * dt + swayX;
        let ny = p.node.y + p.vy * dt + swayY;

        if (ny > WORLD_H) {
          ny = wrapModulo(ny, 0, WORLD_H);
          if (p.verticalPrimary) nx = randRange(0, WORLD_W);
        } else if (ny < 0) {
          ny = wrapModulo(ny, 0, WORLD_H);
          if (p.verticalPrimary) nx = randRange(0, WORLD_W);
        }
        nx = wrapModulo(nx, 0, WORLD_W);

        p.node.setPosition(nx, ny);
        if (p.pulseSpeed > 0) {
          const factor = 0.72 + 0.28 * Math.sin(timeSec * p.pulseSpeed + p.phase);
          p.node.setAlpha(p.baseAlpha * factor);
        }
      }
    },

    destroy() {
      if (destroyed) return;
      destroyed = true;

      for (const s of signs) {
        s.glow.destroy();
        s.cover.destroy();
      }
      signs.length = 0;

      for (const w of windows) {
        w.off.destroy();
        w.on.destroy();
      }
      windows.length = 0;

      for (const m of movers) {
        m.sprite.destroy();
        m.lamp.destroy();
        m.under.destroy();
      }
      movers.length = 0;

      for (const p of particles) {
        p.node.destroy();
      }
      particles.length = 0;

      for (const key of createdTextures) {
        if (scene.textures?.exists(key)) {
          scene.textures.remove(key);
        }
      }
      createdTextures.clear();
    },
  };
}
