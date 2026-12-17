import type { UserRole } from "../auth/auth-api";
import type { ArtKey } from "../world/art/sprites";

export type TutorialStatus = "unseen" | "completed" | "dismissed";
export type PersistedTutorialStatus = Exclude<TutorialStatus, "unseen">;

export interface StorageLike {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

export interface TutorialStep {
  readonly id: string;
  readonly eyebrow: string;
  readonly title: string;
  readonly summary: string;
  readonly tips: readonly string[];
  readonly icon: ArtKey;
  readonly ctaLabel: string;
  readonly route: string;
  readonly targetSelector?: string;
  readonly targetLabel?: string;
  readonly interactiveKeys?: readonly string[];
}

export const TUTORIAL_STEPS: readonly TutorialStep[] = [
  {
    id: "map",
    eyebrow: "Step 1 · District Map",
    title: "Explore Night City & Unlock 10 Districts",
    summary: "Navigate the 2D cyber-district to reach TOEIC training zones, talk to NPCs, and unlock higher-level maps as you earn EXP.",
    tips: [
      "Move with WASD or Arrow keys, or click directly on a zone card in the HUD.",
      "Press E (or click) near an NPC to open dialogues and sector briefings.",
      "Use the Map Switcher bar at the top to travel between unlocked districts.",
    ],
    icon: "marker",
    ctaLabel: "Open District Map",
    route: "/learn/map",
    targetSelector: '[data-tutorial-target="map"]',
    targetLabel: "District Map tab",
    interactiveKeys: ["W", "A", "S", "D", "E"],
  },
  {
    id: "sectors",
    eyebrow: "Step 2 · Seven Sectors & Gigs",
    title: "Train Across TOEIC Parts 1–7",
    summary: "Each sector in a district corresponds to a TOEIC Listening or Reading part with teaching briefings and server-graded practice gigs.",
    tips: [
      "Read the teaching guide before launching a gig to learn key patterns and traps.",
      "Lock each answer as you go; after submitting, review full explanations and transcripts.",
      "Part 6 and Part 7 passages scroll independently on desktop for easier reading.",
    ],
    icon: "chip1",
    ctaLabel: "Browse Part 1 Sector",
    route: "/learn/sectors/1",
    targetSelector: '[data-tutorial-target="map"]',
    targetLabel: "Enter sectors from District Map",
  },
  {
    id: "nexus",
    eyebrow: "Step 3 · NEXUS Scan & Mock Tests",
    title: "Benchmark Your Score & Test Pacing",
    summary: "Use NEXUS Scan for your Placement Test, climb NEXUS Tower floors, or practice under a real countdown in Timed Mock Tests.",
    tips: [
      "Complete the Placement Test once to record your starting stage and weak skills.",
      "Timed Mock Tests save every answer to the server and auto-submit when time expires.",
      "Use the side Question Navigator to jump across parts and spot unanswered items.",
    ],
    icon: "tower",
    ctaLabel: "Open NEXUS Scan",
    route: "/learn/diagnosis",
    targetSelector: '[data-tutorial-target="nexus"]',
    targetLabel: "NEXUS Scan & Mock Tests tab",
  },
  {
    id: "words",
    eyebrow: "Step 4 · Memory Chip · Word Vault",
    title: "Save Vocabulary & Review Flashcards",
    summary: "Collect unfamiliar words from practice lessons or answer reviews and reinforce them with spaced-repetition flashcards.",
    tips: [
      "Click Save Word inside practice lessons or answer debriefs to store a word with context.",
      "Filter your Word Vault by English word, Vietnamese meaning, or personal notes.",
      "Open Start Review to rate due flashcards (Again, Hard, Good, Easy).",
    ],
    icon: "memory",
    ctaLabel: "Open Word Vault",
    route: "/vocabulary",
    targetSelector: '[data-tutorial-target="words"]',
    targetLabel: "Words Vault tab",
  },
  {
    id: "birdie-hero",
    eyebrow: "Step 5 · Birdie AI & Hero Sheet",
    title: "Ask Birdie & Track Your Cyberware",
    summary: "Birdie is your Scout Drone TOEIC tutor for grounded explanations, while your Hero Sheet tracks level, EXP, and part accuracy.",
    tips: [
      "Ask Birdie on the District Map, in lesson briefings, or during submitted answer reviews.",
      "Birdie pauses automatically during active exams to keep assessments fair.",
      "Check your Hero Sheet for Cyberware Chip accuracy and Next Suggested Gigs.",
    ],
    icon: "bird",
    ctaLabel: "Open Hero Sheet",
    route: "/learn/profile",
    targetSelector: '[data-tutorial-target="hero"]',
    targetLabel: "Hero Sheet tab",
  },
] as const;

const STORAGE_PREFIX = "littlebird.tutorial.v1.";

export function tutorialStorageKey(userId: string): string {
  return `${STORAGE_PREFIX}${userId}`;
}

export function clampStepIndex(index: number, total = TUTORIAL_STEPS.length): number {
  if (!Number.isFinite(index) || total <= 0) return 0;
  return Math.min(Math.max(Math.trunc(index), 0), total - 1);
}

export function nextStepIndex(current: number, total = TUTORIAL_STEPS.length): number {
  return clampStepIndex(current + 1, total);
}

export function prevStepIndex(current: number, total = TUTORIAL_STEPS.length): number {
  return clampStepIndex(current - 1, total);
}

export function isLastStep(current: number, total = TUTORIAL_STEPS.length): boolean {
  return total > 0 && clampStepIndex(current, total) === total - 1;
}

export function recordKeyTested(
  tested: ReadonlySet<string>,
  rawKey: string,
  allowed: readonly string[],
): Set<string> {
  const normalized = rawKey.trim().toUpperCase();
  if (!allowed.includes(normalized) || tested.has(normalized)) return new Set(tested);
  const next = new Set(tested);
  next.add(normalized);
  return next;
}

export function shouldAutoOpenTutorial(
  role: UserRole | undefined,
  pathname: string,
  status: TutorialStatus,
): boolean {
  if (role !== "learner" || status !== "unseen") return false;
  if (pathname === "/learn/onboarding" || pathname.startsWith("/learn/onboarding/")) return false;
  if (pathname.includes("/attempts/")) return false;
  return true;
}

function defaultStorage(): StorageLike | null {
  try {
    return typeof window !== "undefined" ? window.localStorage : null;
  } catch {
    return null;
  }
}

export function readTutorialStatus(userId: string, storage: StorageLike | null = defaultStorage()): TutorialStatus {
  if (!userId.trim() || !storage) return "unseen";
  try {
    const raw = storage.getItem(tutorialStorageKey(userId));
    return raw === "completed" || raw === "dismissed" ? raw : "unseen";
  } catch {
    return "unseen";
  }
}

export function writeTutorialStatus(
  userId: string,
  status: PersistedTutorialStatus,
  storage: StorageLike | null = defaultStorage(),
): void {
  if (!userId.trim() || !storage) return;
  try {
    storage.setItem(tutorialStorageKey(userId), status);
  } catch {
    // Ignore storage quota or private-mode errors so tutorial dismissal still works in memory.
  }
}
