import type { QuestionFormat, Skill } from "../lessons/types";
import { ART_H, ART_W, SCALE, TILE as PALETTE_TILE } from "./art/palette";
import type { ChipKey, PersonKey } from "./art/sprites";
import { CANONICAL_PARTS, getMapDefinition, type CanonicalPartMeta } from "./maps/registry";

export { CANONICAL_PARTS, type CanonicalPartMeta };

/**
 * Night City training sectors derived from canonical TOEIC Part metadata and lv01-night-city.
 */
export interface Sector {
  part: number;
  skill: Skill;
  name: string;
  neon: string;
  /** Host portrait key for CharacterPortrait (`PersonKey`). */
  host: PersonKey;
  chip: string;
  chipArt: ChipKey;
  focus: string;
  x: number;
  y: number;
  w: number;
}

export const TILE = PALETTE_TILE;
export const MAP_WIDTH = ART_W * SCALE;
export const MAP_HEIGHT = ART_H * SCALE;

const nightCity = getMapDefinition("night-city")!;

export const SECTORS: Sector[] = CANONICAL_PARTS.map((meta) => {
  const zone = nightCity.zones.find((item) => item.part === meta.part)!;
  return {
    part: meta.part,
    skill: meta.skill,
    name: zone.title,
    neon: zone.neon,
    host: meta.host,
    chip: meta.chip,
    chipArt: meta.chipArt,
    focus: meta.focus,
    x: zone.x,
    y: zone.y,
    w: zone.w,
  };
});

/** The NEXUS Tower hosts the diagnostic scan rather than a TOEIC part. */
export const NEXUS_TOWER = {
  name: nightCity.nexusLandmark.name,
  neon: nightCity.nexusLandmark.neon,
  x: nightCity.nexusLandmark.x,
  y: nightCity.nexusLandmark.y,
  w: nightCity.nexusLandmark.w,
};

export function sectorForPart(part: number): Sector | undefined {
  return SECTORS.find((sector) => sector.part === part);
}

export function canonicalPartMeta(part: number): CanonicalPartMeta | undefined {
  return CANONICAL_PARTS.find((meta) => meta.part === part);
}

export function sectorPath(part: number, locationId?: string, mapId?: string): string {
  const path = `/learn/sectors/${part}`;
  const params = new URLSearchParams();
  if (mapId) params.set("mapId", mapId);
  if (locationId) params.set("locationId", locationId);
  const query = params.toString();
  return query ? `${path}?${query}` : path;
}

export function findServerZone<T extends { id: string; toeicPart: number }>(
  serverZones: readonly T[],
  zoneSlug: string,
  part: number,
): T | undefined {
  return serverZones.find((sz) => sz.id === zoneSlug) ?? serverZones.find((sz) => sz.toeicPart === part);
}

export function formatNexusLockMessage(
  mapName: string,
  requiredLevel: number,
  requiredExp: number | null | undefined,
  learnerLevel: number,
  totalExp: number,
): string {
  if (learnerLevel >= 10 || requiredExp === null || requiredExp === undefined || requiredExp <= 0) {
    return `NEXUS LOCK · ${mapName} opens at Lv ${requiredLevel}. You are Lv ${learnerLevel}.`;
  }
  return `NEXUS LOCK · ${mapName} opens at Lv ${requiredLevel}. You are Lv ${learnerLevel} (${totalExp} / ${requiredExp} EXP).`;
}

/** Standard TOEIC directions, used when a question group has no authored instructions. */
export const DIRECTIONS: Record<QuestionFormat, string> = {
  PHOTO_DESCRIPTION: "Look at the photo and listen. Choose the statement that best describes it.",
  QUESTION_RESPONSE: "Listen to the question or statement, then choose the best response.",
  CONVERSATION: "Listen to the conversation, then answer the questions.",
  SHORT_TALK: "Listen to the talk, then answer the questions.",
  SENTENCE_COMPLETION: "Choose the word or phrase that best completes the sentence.",
  TEXT_COMPLETION: "Read the text and choose the best answer for each gap.",
  SINGLE_PASSAGE: "Read the document, then answer the questions.",
  DOUBLE_PASSAGE: "Read both documents, then answer the questions.",
  TRIPLE_PASSAGE: "Read the three documents, then answer the questions.",
};

/** "PHOTO_DESCRIPTION" → "Photo description". */
export function formatLabel(format: QuestionFormat): string {
  return format.charAt(0) + format.slice(1).toLowerCase().replaceAll("_", " ");
}
