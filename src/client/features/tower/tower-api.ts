import { request } from "../../shared/api";

export type TowerFloorStatus = "locked" | "available" | "in_progress" | "cleared";

export interface TowerFloor {
  floor: number;
  title: string;
  description: string;
  requiredLevel: number;
  unlocked: boolean;
  status: TowerFloorStatus;
  lessonId?: string;
  lessonTitle?: string;
  activeAttemptId?: string;
  lastSubmittedAttemptId?: string;
  bestCorrectCount?: number;
  bestTotalCount?: number;
}

export interface TowerState {
  level: number;
  exp: number;
  scanComplete: boolean;
  floors: TowerFloor[];
}

export interface TowerStartResult {
  floor: number;
  attemptId: string;
  resumed: boolean;
}

export async function readTower(signal?: AbortSignal): Promise<TowerState> {
  const { data } = await request<TowerState>("GET", "/world/tower", undefined, { signal });
  return data;
}

export async function startTowerFloor(floor: number): Promise<TowerStartResult> {
  const { data } = await request<TowerStartResult>("POST", `/world/tower/floors/${floor}/start`);
  return data;
}
