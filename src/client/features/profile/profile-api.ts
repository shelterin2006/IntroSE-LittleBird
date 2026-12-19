import { request } from "../../shared/api";

export interface CharacterAsset {
  id: string;
  key: string;
  version: number;
  displayName: string;
  altText: string;
  width: number;
  height: number;
  imageUrl: string;
  etag: string;
}

export interface ProfileCharacter extends Omit<CharacterAsset, "width" | "height" | "etag"> {}

export interface StudyGoals {
  dailyStudyMinutes: number;
  learningMotivation: string;
  targetScore: number;
  assessmentSkipped: boolean;
  examDate: string | null;
  completedAt: string;
  updatedAt: string;
}

export interface SkillResult {
  skill: string;
  assessmentStatus: string;
  totalCount: number;
  correctCount: number;
  incorrectAnsweredCount: number;
  unansweredCount: number;
  accuracy: number | null;
}

export interface ActiveDiagnosticAttempt {
  id: string;
  startedAt: string;
}

export interface DiagnosticOverview {
  status: "not_started" | "submitted";
  attemptId?: string;
  submittedAt?: string;
  totalCount: number;
  correctCount: number;
  incorrectAnsweredCount: number;
  unansweredCount: number;
  accuracy: number;
  skillResults: SkillResult[];
  startingStage?: string;
  weakSkills: string[];
  scoringVersion?: string;
  activeAttempt?: ActiveDiagnosticAttempt;
}

export interface ProfileOverview {
  userId: string;
  displayName: string;
  occupation: string;
  profileVersion: number;
  character: ProfileCharacter | null;
  goals: StudyGoals | null;
  diagnostic: DiagnosticOverview;
  nexusDiagnostic?: DiagnosticOverview;
}

export interface ProfilePatch {
  displayName?: string;
  occupation?: string;
  characterAssetId?: string | null;
  expectedVersion: number;
}

export async function readProfile(): Promise<ProfileOverview> {
  return (await request<ProfileOverview>("GET", "/profile/me")).data;
}

export async function updateProfile(input: ProfilePatch): Promise<ProfileOverview> {
  // PATCH currently returns the core profile. Reloading gives an authoritative
  // aggregate with goals and diagnostic data from their owning modules.
  await request("PATCH", "/profile/me", input);
  return readProfile();
}

export async function listCharacters(): Promise<CharacterAsset[]> {
  return (await request<CharacterAsset[]>("GET", "/character-assets")).data;
}
