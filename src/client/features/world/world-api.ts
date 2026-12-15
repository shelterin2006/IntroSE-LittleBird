import { request, type RequestScope } from "../../shared/api";

export interface WorldZone {
  mapId?: string;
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

export interface MapGig {
  locationId: string;
  lessonId: string;
  placementId: string;
  title: string;
  toeicPart: number;
  kind: "practice" | "question" | "teaching";
}

export async function readWorldState(scope?: RequestScope): Promise<WorldState> {
  const state = (await request<WorldState>("GET", "/world/maps", undefined, scope)).data;
  // Lowest level first, so the map switcher and zone lists read in progression order.
  return { ...state, maps: [...state.maps].sort((a, b) => a.requiredLevel - b.requiredLevel || a.id.localeCompare(b.id)) };
}

/** The learner's place in the world: the highest open district, the next locked one and the count. */
export function districtProgress(world: WorldState): {
  current: WorldMapState | undefined;
  next: WorldMapState | undefined;
  unlocked: number;
} {
  const open = world.maps.filter((map) => map.unlocked);
  return { current: open[open.length - 1], next: world.maps.find((map) => !map.unlocked), unlocked: open.length };
}

export async function readMapGigs(mapId: string, scope?: RequestScope): Promise<MapGig[]> {
  return (await request<MapGig[]>("GET", `/world/maps/${encodeURIComponent(mapId)}/gigs`, undefined, scope)).data;
}
