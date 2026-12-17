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
    title: "Explore Night City & Controls",
    summary: "Walk through the 2D cyber-district to reach TOEIC training zones, talk to NPCs, and unlock higher-level maps as you earn EXP.",
    tips: [
      "Move with WASD or Arrow keys, or click directly on a zone on the map.",
      "Press E (or click) near an NPC to open dialogues and sector briefings.",
      "Use the Map Switcher bar at the top to jump between unlocked districts.",
    ],
    icon: "marker",
    ctaLabel: "Open District Map",
    route: "/learn/map",
    targetSelector: '[data-tutorial-target="map"]',
    targetLabel: "District Map tab",
    interactiveKeys: ["W", "A", "S", "D", "E"],
  },
  {
    id: "hud-gig",
    eyebrow: "Step 2 · Right Panel · Gig Board",
    title: "Jump Straight Into Your Next Gig",
    summary: "The top card on the right panel always highlights your current in-progress attempt or the next recommended TOEIC gig in this district.",
    tips: [
      "Check the Part badge (Listening or Reading) to see which TOEIC skill the gig trains.",
      "Click Continue to resume a saved attempt, or Go to <Zone> to open its sector briefing.",
      "Every completed gig awards EXP and updates your sector accuracy automatically.",
    ],
    icon: "chip1",
    ctaLabel: "Browse Part 1 Sector",
    route: "/learn/sectors/1",
    targetSelector: '[data-tutorial-target="hud-gig"]',
    targetLabel: "Gig Board (Right Panel)",
  },
  {
    id: "hud-maps",
    eyebrow: "Step 3 · Right Panel · World Maps & Atlas",
    title: "Track All 10 Districts & Level Unlocks",
    summary: "The World Maps card lists every cyberpunk district, your current level, and which zones are open or locked by level requirements.",
    tips: [
      "Click any Open district row to travel there immediately.",
      "Click Atlas to open the full 10-map overview with EXP requirements and progress.",
      "Click a Locked district to see exactly how much more EXP you need to unlock it.",
    ],
    icon: "neon",
    ctaLabel: "Open District Map",
    route: "/learn/map",
    targetSelector: '[data-tutorial-target="hud-maps"]',
    targetLabel: "World Maps & Atlas (Right Panel)",
  },
  {
    id: "hud-rook",
    eyebrow: "Step 4 · Right Panel · Rook's Report",
    title: "Monitor Clearance & Weakest Part",
    summary: "Rook's Report tracks how many gigs you have cleared in the active district and pinpoints your lowest-accuracy TOEIC part.",
    tips: [
      "Watch the green Gigs cleared meter fill as you complete sets in the current map.",
      "Follow Rook's Weakest part link to jump directly to the sector that needs practice most.",
      "Stats automatically scope to whichever district you are currently exploring.",
    ],
    icon: "shard",
    ctaLabel: "Open Hero Sheet",
    route: "/learn/profile",
    targetSelector: '[data-tutorial-target="hud-rook"]',
    targetLabel: "Rook's Report (Right Panel)",
  },
  {
    id: "hud-nexus",
    eyebrow: "Step 5 · Right Panel · NEXUS Landmark",
    title: "Enter NEXUS Tower & Diagnostic Scan",
    summary: "The bottom right card connects directly to the district's NEXUS landmark for both the Placement Scan and level-gated Tower climbs.",
    tips: [
      "Click Enter NEXUS Tower to challenge progressive level-gated TOEIC floors.",
      "Click Open NEXUS Scan to take your initial Placement Test or review your rating.",
      "Tower floors unlock automatically as your learner level increases.",
    ],
    icon: "tower",
    ctaLabel: "Enter NEXUS Tower",
    route: "/learn/tower",
    targetSelector: '[data-tutorial-target="hud-nexus"]',
    targetLabel: "NEXUS Landmark (Right Panel)",
  },
  {
    id: "nexus",
    eyebrow: "Step 6 · NEXUS Scan & Mock Tests",
    title: "Placement Test, Tower & Timed Mock Tests",
    summary: "NEXUS Scan is your assessment deck: record your official starting stage with the Placement Test, or simulate real TOEIC pacing in Timed Mock Tests.",
    tips: [
      "Placement Test: click Prepare NEXUS to preload audio/images, then Start NEXUS (each listening group plays once) to unlock your starting stage and weak-skill focus.",
      "Timed Mock Tests: switch tabs in NEXUS Scan for timed full/partial exams — answers save automatically and submit at 00:00 without overwriting your Placement rating.",
      "After submitting a mock test, filter feedback by All, Mistakes, or Unanswered and ask Birdie AI to explain any question.",
    ],
    icon: "tower",
    ctaLabel: "Open NEXUS Scan",
    route: "/learn/diagnosis",
    targetSelector: '[data-tutorial-target="nexus"]',
    targetLabel: "NEXUS Scan & Mock Tests tab",
  },
  {
    id: "words",
    eyebrow: "Step 7 · Memory Chip · Word Vault",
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
    eyebrow: "Step 8 · Hero Sheet & Birdie AI",
    title: "Cyberware Chips, Dossier & Birdie Tutor",
    summary: "Your Hero Sheet is your personal dashboard for TOEIC part mastery, study recommendations, and profile settings — paired with Birdie AI for grounded explanations.",
    tips: [
      "Cyberware Chips (Parts 1–7) track cumulative Listening & Reading accuracy across all graded gigs and let you jump straight to any sector.",
      "Check Next Suggested Gigs and your NEXUS Rating on the right column, or update your Display Name, Occupation, and avatar via Hero Dossier (Sync Dossier).",
      "Open Birdie on the District Map, lesson briefings, or submitted answer reviews for sourced TOEIC help (Birdie pauses automatically during active exams).",
    ],
    icon: "bird",
    ctaLabel: "Open Hero Sheet",
    route: "/learn/profile",
    targetSelector: '[data-tutorial-target="hero"]',
    targetLabel: "Hero Sheet tab",
  },
  {
    id: "leveling",
    eyebrow: "Step 9 · Level & EXP Mechanics",
    title: "How EXP, 10 Ranks & Unlocks Work",
    summary: "Little Bird uses one unified EXP & Level system across all 10 cyberpunk districts and NEXUS Tower floors.",
    tips: [
      "Complete server-graded gigs and scans to earn EXP — your progress bar on the Map Switcher and Hero Sheet updates automatically.",
      "Climb 10 ranks from Lv1 New Arrival (0 EXP) → Lv2 Street Kid (200) → Lv3 Mercenary (500) → Lv5 Netrunner (1,700) up to Lv10 Night City Legend (7,500 EXP).",
      "Reaching each level automatically unlocks the matching World Map district and opens higher level-gated floors inside NEXUS Tower.",
    ],
    icon: "star",
    ctaLabel: "View EXP & Level",
    route: "/learn/profile",
    targetSelector: '[data-tutorial-target="hero"]',
    targetLabel: "Track EXP & Level in Hero",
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
