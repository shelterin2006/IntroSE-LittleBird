import { request } from "../../shared/api";
import type { StudyGoals } from "../profile/profile-api";

export interface OnboardingInput {
  dailyStudyMinutes: number;
  learningMotivation: string;
  targetScore: number;
  assessmentSkipped: boolean;
  examDate?: string;
}

export async function saveOnboarding(input: OnboardingInput): Promise<StudyGoals> {
  return (await request<StudyGoals>("PUT", "/onboarding/me", input)).data;
}
