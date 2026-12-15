/**
 * Adapter for the walkable Night City from the prototype (public/prototype/game.js, Phaser 4).
 * city.js is already loaded by index.html; Phaser and game.js load on the first map visit.
 * Story NPCs are replaced by ones that only talk about real gigs and progress: the backend has no
 * XP, credits or vocabulary deck, so the prototype's economy (vending machines, data shards) is off.
 */

export type Talk = (name: string, who: string | null, lines: string[], choices?: string[]) => Promise<number>;

export interface WorldNpc {
  key: string;
  name: string;
  at: [number, number];
  act: () => Promise<void>;
}

/** A building slot from city.js: training buildings carry a TOEIC Part; the tower and Sim Room a kind. */
export interface CityDoor {
  name: string;
  kind: string;
  part?: number;
}

/** Saved building or art-pixel position used to respawn the player outside the building they exited. */
export interface WorldSpawn {
  kind?: string;
  part?: number;
  at?: [number, number];
}

export interface NightCityApi {
  tagLayer: HTMLElement;
  width: number;
  height: number;
  extras: false;
  spawnAt?: WorldSpawn;
  /** Called once Phaser finishes drawing the map scene and spawning the player. */
  onReady?: () => void;
  npcs: (tools: { talk: Talk }) => WorldNpc[];
  birdie: (tools: { talk: Talk }) => Promise<void>;
  sectorAction: (name: string, door: CityDoor, at?: [number, number]) => void;
  /** Prompt text for a door on the current map. */
  doorLabel: (door: CityDoor) => string;
  show: (screen: string) => void;
  toast: (text: string, kind?: string) => void;
  say: (lines: [string, number?][]) => void;
}

export interface NightCityWorld {
  pause(): void;
  resume(): void;
  destroy(): void;
}

declare global {
  interface Window {
    startNightCity?: (container: HTMLElement, api: NightCityApi) => NightCityWorld;
    Phaser?: unknown;
  }
}

let loading: Promise<void> | null = null;

// The client's TypeScript lib predates ES2024, so Promise.withResolvers is unavailable here.
function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const tag = document.createElement("script");
    tag.src = src;
    tag.onload = () => resolve();
    tag.onerror = () => reject(new Error(`${src} could not load`));
    document.head.appendChild(tag);
  });
}

/** Loads Phaser (served from npm by vite.config.ts) and game.js once per page. */
export function loadNightCity(): Promise<void> {
  loading ??= (window.Phaser ? Promise.resolve() : loadScript("/prototype/vendor/phaser.min.js"))
    .then(() => (window.startNightCity ? undefined : loadScript("/prototype/game.js")))
    .catch((error: unknown) => {
      loading = null;
      throw error;
    });
  return loading;
}

/** Reads lines aloud like the prototype's say(); silently skipped when the browser has no speech. */
export function speak(lines: [string, number?][]) {
  if (!("speechSynthesis" in window)) return;
  window.speechSynthesis.cancel();
  for (const [text, rate = 1] of lines) {
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.lang = "en-US";
    utterance.rate = rate;
    window.speechSynthesis.speak(utterance);
  }
}
