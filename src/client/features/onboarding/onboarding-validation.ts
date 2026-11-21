import type { OnboardingInput } from "./onboarding-api";

export function validateOnboarding(input: OnboardingInput): Record<string, string> {
  const fields: Record<string, string> = {};
  if (input.targetScore < 10 || input.targetScore > 990 || input.targetScore % 5 !== 0) fields.targetScore = "Choose a TOEIC target from 10 to 990 in steps of 5.";
  if (input.dailyStudyMinutes < 5 || input.dailyStudyMinutes > 180) fields.dailyStudyMinutes = "Choose 5 to 180 minutes per day.";
  if (!["graduation", "job_application", "career_promotion", "self_improvement"].includes(input.learningMotivation)) fields.learningMotivation = "Choose one mission motivation.";
  if (input.examDate && Number.isNaN(Date.parse(`${input.examDate}T00:00:00Z`))) fields.examDate = "Enter a valid exam date.";
  return fields;
}
