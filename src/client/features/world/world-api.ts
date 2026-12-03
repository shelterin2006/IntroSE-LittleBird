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
  return (await request<WorldState>("GET", "/world/maps", undefined, scope)).data;
}
