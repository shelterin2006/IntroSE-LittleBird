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
  toeicPart: number;
  skill: Skill;
  attemptCount: number;
  totalCount: number;
  correctCount: number;
  accuracy: number | null;
}

export interface LearnerProgress {
  lessons: LessonProgress[];
  /** Always parts 1–7 in order; accuracy is null when nothing was graded for that part. */
  parts: PartProgress[];
}

export async function readProgress(scope?: RequestScope): Promise<LearnerProgress> {
  return (await request<LearnerProgress>("GET", "/progress/me", undefined, scope)).data;
}
