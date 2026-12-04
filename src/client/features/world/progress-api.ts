import { request, type RequestScope } from "../../shared/api";
import type { Skill } from "../lessons/types";

export interface LessonProgress {
  lessonId: string;
  submittedCount: number;
  bestCorrectCount: number | null;
  bestTotalCount: number | null;
  lastSubmittedAttemptId: string | null;
  activeAttemptId: string | null;
}

export interface PartProgress {
  chipInstalled?: boolean;
  toeicPart: number;
  skill: Skill;
  attemptCount: number;
  totalCount: number;
  correctCount: number;
  accuracy: number | null;
}

export interface LearnerProgress {
  nexusCompleted?: boolean;
  lessons: LessonProgress[];
  /** Always parts 1–7 in order; accuracy is null when nothing was graded for that part. */
  parts: PartProgress[];
  totalExp: number;
  level: number;
  levelName: string;
  levelMinExp: number;
  nextLevelExp: number | null;
  skills: { skill: Skill; correctCount: number; totalCount: number; accuracy: number | null }[];
}

export async function readProgress(scope?: RequestScope): Promise<LearnerProgress> {
  return (await request<LearnerProgress>("GET", "/progress/me", undefined, scope)).data;
}

export interface StudyRecommendation {
  lessonId: string;
  title: string;
  toeicPart: number;
  skill: Skill;
  reason: "weak_practice_part" | "placement_weak_skill" | "explore_unassessed_part" | "maintain_practice";
  action: "resume" | "start" | "review";
  attemptId: string | null;
}

export async function readRecommendations(): Promise<StudyRecommendation[]> {
  return (await request<{ policyVersion: "study-v1"; items: StudyRecommendation[] }>("GET", "/progress/me/recommendations")).data.items;
}
