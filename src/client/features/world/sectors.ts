import type { QuestionFormat, Skill } from "../lessons/types";

/**
 * Night City training sectors, one per TOEIC part. Positions mirror the buildings that
 * public/prototype/city.js draws (tile units, 1 tile = 48 screen pixels), so the React tags sit on
 * the matching storefronts. Names and chips come from the Operation 650 prototype.
 */
export interface Sector {
  part: number;
  skill: Skill;
  name: string;
  neon: string;
  /** Host portrait key understood by city.js (`<canvas data-person>`). */
  host: string;
  chip: string;
  chipArt: string;
  focus: string;
  x: number;
  y: number;
  w: number;
}

export const TILE = 48;
export const MAP_WIDTH = 27 * TILE;
export const MAP_HEIGHT = 17 * TILE;

export const SECTORS: Sector[] = [
  { part: 1, skill: "listening", name: "Night Market", neon: "#ff8a1f", host: "p5", chip: "Optic Scan", chipArt: "chip1", focus: "Photographs", x: 2, y: 3, w: 3 },
  { part: 2, skill: "listening", name: "Pixel Alley", neon: "#ff2a6d", host: "p2", chip: "Reflex Reply", chipArt: "chip2", focus: "Question and response", x: 6, y: 3, w: 3 },
  { part: 3, skill: "listening", name: "Dispatch Hub", neon: "#39ff9f", host: "p3", chip: "Crosstalk Decoder", chipArt: "chip3", focus: "Conversations", x: 5, y: 9, w: 4 },
  { part: 4, skill: "listening", name: "Data Archive", neon: "#fcee0a", host: "p4", chip: "Signal Filter", chipArt: "chip4", focus: "Short talks", x: 13, y: 9, w: 3 },
  { part: 5, skill: "reading", name: "Net Café", neon: "#4d7cff", host: "p6", chip: "Syntax Patch", chipArt: "chip5", focus: "Incomplete sentences", x: 17, y: 9, w: 3 },
  { part: 6, skill: "reading", name: "Corpo Plaza", neon: "#00f0ff", host: "grace", chip: "Gap Filler", chipArt: "chip6", focus: "Text completion", x: 12, y: 3, w: 4 },
  { part: 7, skill: "reading", name: "Media Tower", neon: "#c04dff", host: "rook", chip: "Deep Read", chipArt: "chip7", focus: "Reading comprehension", x: 17, y: 3, w: 3 },
];

/** The NEXUS Tower hosts the diagnostic scan rather than a TOEIC part. */
export const NEXUS_TOWER = { name: "NEXUS Tower", neon: "#ff3b5c", x: 1, y: 9, w: 3 };

export function sectorForPart(part: number): Sector | undefined {
  return SECTORS.find((sector) => sector.part === part);
}

export function sectorPath(part: number, locationId?: string): string {
  const path = `/learn/sectors/${part}`;
  return locationId ? `${path}?${new URLSearchParams({ locationId })}` : path;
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
