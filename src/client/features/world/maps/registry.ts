import { LV01_NIGHT_CITY } from "./districts/lv01-night-city";
import { LV02_NEON_DOCKS } from "./districts/lv02-neon-docks";
import { LV03_IRON_FOUNDRY } from "./districts/lv03-iron-foundry";
import { LV04_SUBWAY_UNDERCITY } from "./districts/lv04-subway-undercity";
import { LV05_HOLO_BAZAAR } from "./districts/lv05-holo-bazaar";
import { LV06_DATA_VAULTS } from "./districts/lv06-data-vaults";
import { LV07_SKYWAY_DISTRICT } from "./districts/lv07-skyway-district";
import { LV08_CORPO_SPIRE } from "./districts/lv08-corpo-spire";
import { LV09_ORBITAL_ELEVATOR } from "./districts/lv09-orbital-elevator";
import { LV10_NEXUS_CITADEL } from "./districts/lv10-nexus-citadel";
import type { MapDefinition, MapZoneDef, ToeicPart } from "./types";

export { CANONICAL_PARTS, type CanonicalPartMeta } from "./types";
export { buildLayoutGeometry } from "./layout-archetypes";
export { isBlocked, isReachable } from "./collision";

export const MAP_DEFINITIONS: readonly MapDefinition[] = [
  LV01_NIGHT_CITY,
  LV02_NEON_DOCKS,
  LV03_IRON_FOUNDRY,
  LV04_SUBWAY_UNDERCITY,
  LV05_HOLO_BAZAAR,
  LV06_DATA_VAULTS,
  LV07_SKYWAY_DISTRICT,
  LV08_CORPO_SPIRE,
  LV09_ORBITAL_ELEVATOR,
  LV10_NEXUS_CITADEL,
] as const;

const MAPS_BY_ID = new Map<string, MapDefinition>(
  MAP_DEFINITIONS.map((map) => [map.id, map]),
);

export function getMapDefinition(id: string): MapDefinition | undefined {
  return MAPS_BY_ID.get(id);
}

export function getMapZoneForPart(mapId: string, part: number): MapZoneDef | undefined {
  const map = getMapDefinition(mapId);
  return map?.zones.find((zone) => zone.part === (part as ToeicPart));
}
