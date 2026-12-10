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
  return (await request<WorldState>("GET", "/world/maps", undefined, scope)).data;
}

export async function readMapGigs(mapId: string, scope?: RequestScope): Promise<MapGig[]> {
  return (await request<MapGig[]>("GET", `/world/maps/${encodeURIComponent(mapId)}/gigs`, undefined, scope)).data;
}
