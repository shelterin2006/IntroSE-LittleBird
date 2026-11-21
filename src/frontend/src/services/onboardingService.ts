import assessmentData from './mockData/assessment_mock.json';
import optionsData from './mockData/onboardingOptions.json';
import type {
  DailyStudyOption,
  MockAssessment,
  MotivationOption,
  UserProfile,
} from '../types/onboarding';
import {
  clearAssessmentProgress,
  saveCompletedProfileLocally,
} from '../utils/onboardingStorage';

export function getMockDiagnosticAssessment(): MockAssessment {
  return assessmentData as MockAssessment;
}

export function getOnboardingOptions(): {
  dailyStudyOptions: DailyStudyOption[];
  learningMotivationOptions: MotivationOption[];
} {
  return optionsData as {
    dailyStudyOptions: DailyStudyOption[];
    learningMotivationOptions: MotivationOption[];
  };
}

interface OnboardingEnvelope {
  data: {
    displayName: string;
    occupation: string;
    dailyStudyMinutes: number;
    learningMotivation: string;
    currentLevel: string;
    evaluatedBand: string;
    targetScore: number;
    assessmentSkipped: boolean;
    isNewUser: boolean;
    completedAt: string;
  };
}

interface ErrorEnvelope {
  error?: { message?: string };
}

/** Persists the completed FG03 profile through the authenticated Go API. */
export async function saveProfileToDatabase(profile: UserProfile): Promise<UserProfile> {
  const result = profile.assessmentResult;
  if (!result) throw new Error('The diagnostic result is required before onboarding can be saved.');
  const response = await fetch('/api/v1/onboarding/me', {
    method: 'PUT',
    credentials: 'include',
    headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
    body: JSON.stringify({
      displayName: profile.displayName,
      occupation: profile.occupation,
      dailyStudyMinutes: profile.dailyStudyMinutes,
      learningMotivation: profile.learningMotivation,
      currentLevel: profile.currentLevel,
      evaluatedBand: profile.evaluatedBand,
      targetScore: profile.targetScore,
      assessmentSkipped: profile.assessmentSkipped,
      assessmentResult: {
        correctCount: result.correctCount,
        totalQuestions: result.totalQuestions,
        skippedCount: result.skippedCount,
        listeningCorrect: result.listeningCorrect,
        listeningTotal: result.listeningTotal,
        readingCorrect: result.readingCorrect,
        readingTotal: result.readingTotal,
      },
    }),
  });
  let body: OnboardingEnvelope | ErrorEnvelope;
  try {
    body = await response.json() as OnboardingEnvelope | ErrorEnvelope;
  } catch {
    throw new Error('The onboarding server returned an invalid response.');
  }
  if (!response.ok) {
    throw new Error((body as ErrorEnvelope).error?.message ?? 'Onboarding could not be saved.');
  }
  const saved = (body as OnboardingEnvelope).data;
  const persistedProfile: UserProfile = {
    ...profile,
    displayName: saved.displayName,
    occupation: saved.occupation,
    dailyStudyMinutes: saved.dailyStudyMinutes as UserProfile['dailyStudyMinutes'],
    learningMotivation: saved.learningMotivation as UserProfile['learningMotivation'],
    currentLevel: saved.currentLevel,
    evaluatedBand: saved.evaluatedBand,
    targetScore: saved.targetScore,
    assessmentSkipped: saved.assessmentSkipped,
    assessment_skipped: saved.assessmentSkipped,
    is_new_user: saved.isNewUser,
    completedAt: saved.completedAt,
  };

  clearAssessmentProgress();
  saveCompletedProfileLocally(persistedProfile);

  console.info(
    '[FG03 Backend Save] Onboarding profile persisted (is_new_user = false):',
    persistedProfile,
  );

  return persistedProfile;
}
