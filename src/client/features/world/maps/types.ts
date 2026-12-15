import type { Skill } from "../../lessons/types";
import { mix } from "../art/palette";
import type { ChipKey, PersonKey } from "../art/sprites";

export type ToeicPart = 1 | 2 | 3 | 4 | 5 | 6 | 7;

export type ArchetypeId =
  | "avenue-grid"
  | "waterfront-piers"
  | "industrial-yard"
  | "metro-concourse"
  | "plaza-courtyard"
  | "server-canyon"
  | "elevated-skyway"
  | "terraced-courtyard"
  | "launch-deck"
  | "citadel-sanctum";

export type SurfaceKind =
  | "road"
  | "sidewalk"
  | "water"
  | "pier"
  | "rail"
  | "catwalk"
  | "track"
  | "bridge"
  | "plaza"
  | "conduit"
  | "glass-deck"
  | "cloud-void"
  | "pool"
  | "terrace"
  | "launch-ring"
  | "star-void"
  | "sanctum"
  | "rooftop"
  | "obstacle"
  | "monolith"
  | "pit";

export type AmbientKind =
  | "rain"
  | "harbor-mist"
  | "sparks"
  | "subway-dust"
  | "holo-petals"
  | "data-streams"
  | "clouds"
  | "laser-grid"
  | "starfield"
  | "golden-embers";

export type TrafficKind =
  | "hover-car"
  | "barge"
  | "rail-cart"
  | "metro-train"
  | "delivery-drone"
  | "data-pulse"
  | "monorail"
  | "patrol-drone"
  | "shuttle-pod"
  | "nexus-ring";

export interface CanonicalPartMeta {
  part: ToeicPart;
  skill: Skill;
  host: PersonKey;
  hostName: string;
  chip: string;
  chipArt: ChipKey;
  focus: string;
}

export const CANONICAL_PARTS: readonly [
  CanonicalPartMeta,
  CanonicalPartMeta,
  CanonicalPartMeta,
  CanonicalPartMeta,
  CanonicalPartMeta,
  CanonicalPartMeta,
  CanonicalPartMeta,
] = [
  {
    part: 1,
    skill: "listening",
    host: "leo",
    hostName: "Leo Martins",
    chip: "Optic Scan",
    chipArt: "chip1",
    focus: "Photographs",
  },
  {
    part: 2,
    skill: "listening",
    host: "nina",
    hostName: "Nina Park",
    chip: "Reflex Reply",
    chipArt: "chip2",
    focus: "Question and response",
  },
  {
    part: 3,
    skill: "listening",
    host: "ava",
    hostName: "Ava Reyes",
    chip: "Crosstalk Decoder",
    chipArt: "chip3",
    focus: "Conversations",
  },
  {
    part: 4,
    skill: "listening",
    host: "arthur",
    hostName: "Arthur Hale",
    chip: "Signal Filter",
    chipArt: "chip4",
    focus: "Short talks",
  },
  {
    part: 5,
    skill: "reading",
    host: "rosa",
    hostName: "Rosa Duarte",
    chip: "Syntax Patch",
    chipArt: "chip5",
    focus: "Incomplete sentences",
  },
  {
    part: 6,
    skill: "reading",
    host: "grace",
    hostName: "Grace Lee",
    chip: "Gap Filler",
    chipArt: "chip6",
    focus: "Text completion",
  },
  {
    part: 7,
    skill: "reading",
    host: "max",
    hostName: "Max Okafor",
    chip: "Deep Read",
    chipArt: "chip7",
    focus: "Reading comprehension",
  },
] as const;

export interface MapPalette {
  bg: string;
  surface: string;
  accent1: string;
  accent2: string;
  accent3: string;
  sky: string;
  ground: string;
  groundLine: string;
  wall: string;
  curb: string;
  hazard: string;
}

export function createDistrictPalette(
  swatches: readonly [bg: string, surface: string, accent1: string, accent2: string, accent3: string],
  overrides: Partial<Pick<MapPalette, "sky" | "ground" | "groundLine" | "wall" | "curb" | "hazard">> = {},
): MapPalette {
  const [bg, surface, accent1, accent2, accent3] = swatches;
  return {
    bg,
    surface,
    accent1,
    accent2,
    accent3,
    sky: overrides.sky ?? mix(bg, surface, 0.3),
    ground: overrides.ground ?? surface,
    groundLine: overrides.groundLine ?? mix(surface, accent1, 0.14),
    wall: overrides.wall ?? mix(bg, surface, 0.65),
    curb: overrides.curb ?? mix(surface, accent1, 0.32),
    hazard: overrides.hazard ?? mix(bg, accent2, 0.25),
  };
}

export interface MapZoneDef {
  part: ToeicPart;
  slug: string;
  title: string;
  skill: Skill;
  x: number;
  y: number;
  w: number;
  neon: string;
  sign: string;
  archStyle: string;
  host: PersonKey;
  chip: string;
  chipArt: ChipKey;
  focus: string;
}

export function defineZone(input: {
  part: ToeicPart;
  slug: string;
  title: string;
  x: number;
  y: number;
  w?: number;
  neon: string;
  sign: string;
  archStyle: string;
}): MapZoneDef {
  const meta = CANONICAL_PARTS[input.part - 1]!;
  return {
    part: input.part,
    slug: input.slug,
    title: input.title,
    skill: meta.skill,
    x: input.x,
    y: input.y,
    w: input.w ?? 3,
    neon: input.neon,
    sign: input.sign,
    archStyle: input.archStyle,
    host: meta.host,
    chip: meta.chip,
    chipArt: meta.chipArt,
    focus: meta.focus,
  };
}

export interface NexusLandmarkDef {
  id: string;
  name: string;
  sign: string;
  neon: string;
  x: number;
  y: number;
  w: number;
}

/** Rook's Sim Room behind the Afterlife bar: word repair in the Words notebook, not a TOEIC Part. */
export interface SimRoomDef {
  id: string;
  name: string;
  sign: string;
  neon: string;
  archStyle: string;
  x: number;
  y: number;
  w: number;
}

export interface NpcMiniQuiz {
  speak?: readonly [string, number?][];
  prompt: string;
  choices: readonly string[];
  correctIndex: number;
  correctReply: string;
  wrongReply: string;
  toastMessage: string;
}

export interface MapNpcDef {
  id: string;
  key: PersonKey;
  name: string;
  at: readonly [number, number];
  role: "rook" | "guide" | "host";
  lines: readonly string[];
  choices?: readonly string[];
  reply?: string;
  linkedPart?: ToeicPart;
  miniQuiz?: NpcMiniQuiz;
}

export interface MapWalkerDef {
  id: string;
  key: PersonKey;
  name: string;
  path: readonly [readonly [number, number], readonly [number, number]];
  lines: readonly string[];
}

export interface AmbientConfig {
  kind: AmbientKind;
  trafficKind: TrafficKind;
  summary: string;
  particleColor: string;
  particleCount: number;
  trafficCount: number;
}

export interface MapDefinition {
  id: string;
  requiredLevel: number;
  rankName: string;
  minExp: number;
  name: string;
  subtitle: string;
  accentColor: string;
  archetype: ArchetypeId;
  archetypeLabel: string;
  palette: MapPalette;
  spawn: readonly [number, number];
  zones: readonly [
    MapZoneDef,
    MapZoneDef,
    MapZoneDef,
    MapZoneDef,
    MapZoneDef,
    MapZoneDef,
    MapZoneDef,
  ];
  nexusLandmark: NexusLandmarkDef;
  simRoom?: SimRoomDef;
  ambient: AmbientConfig;
  npcs: readonly MapNpcDef[];
  walkers: readonly MapWalkerDef[];
}

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface SurfaceSpec extends Rect {
  kind: SurfaceKind;
  walkable: boolean;
  direction?: "h" | "v";
  label?: string;
}

export interface BuildingSlot {
  id: string;
  kind: "zone" | "nexus" | "simroom";
  part?: ToeicPart;
  name: string;
  sign: string;
  neon: string;
  archStyle: string;
  x: number;
  top: number;
  bot: number;
  w: number;
  doorX: number;
  doorY: number;
  approachPoint: [number, number];
  occludesBehind?: boolean;
}

export interface DoorPoint {
  id: string;
  kind: "zone" | "nexus" | "simroom";
  part?: ToeicPart;
  name: string;
  at: [number, number];
  approachPoint: [number, number];
  radius: number;
}

export interface TrafficLane {
  y: number;
  xMin: number;
  xMax: number;
  dir: 1 | -1;
  speed: number;
  color: string;
  kind: TrafficKind;
}

export interface LayoutGeometry {
  archetype: ArchetypeId;
  walkableRects: Rect[];
  blockedRects: Rect[];
  surfaces: SurfaceSpec[];
  buildingSlots: BuildingSlot[];
  doors: DoorPoint[];
  trafficLanes: TrafficLane[];
}
