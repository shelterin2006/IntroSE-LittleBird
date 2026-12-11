import { request, type RequestScope } from "../../shared/api";

export interface WorldZone {
  id: string;
  locationId: string;
  name: string;
  toeicPart: number;
  available: boolean;
}

export interface WorldMapState {
  id: string;
  name: string;
  requiredLevel: number;
  unlocked: boolean;
  zones?: WorldZone[];
}

export interface WorldState {
  level: number;
  maps: WorldMapState[];
}

export async function readWorldState(scope?: RequestScope): Promise<WorldState> {
  const state = (await request<WorldState>("GET", "/world/maps", undefined, scope)).data;
  // Lowest level first, so the map switcher and zone lists read in progression order.
  return { ...state, maps: [...state.maps].sort((a, b) => a.requiredLevel - b.requiredLevel || a.id.localeCompare(b.id)) };
}

/** A training zone together with the map that holds it. */
export interface PlacedZone extends WorldZone {
  mapId: string;
  mapName: string;
}

/** Zones of one Part across every unlocked map, lowest map level first. */
export function zonesForPart(world: WorldState, part: number): PlacedZone[] {
  return world.maps.filter((map) => map.unlocked).flatMap((map) => (map.zones ?? [])
    .filter((zone) => zone.toeicPart === part)
    .map((zone) => ({ ...zone, mapId: map.id, mapName: map.name })));
}

/** The unlocked map to show: the requested one if open, otherwise the highest open map. */
export function selectMap(world: WorldState, requested: string | null): WorldMapState | undefined {
  const open = world.maps.filter((map) => map.unlocked);
  return open.find((map) => map.id === requested) ?? open[open.length - 1];
}
