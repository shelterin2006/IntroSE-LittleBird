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

/**
 * Simulates the backend PostgreSQL profile persistence until the Go API endpoint
 * (POST /api/v1/user/onboarding) is integrated in the next sprint.
 */
export function simulateSaveProfileToDatabase(profile: UserProfile): UserProfile {
  const persistedProfile: UserProfile = {
    ...profile,
    dailyStudyMinutes: profile.dailyStudyMinutes ?? 30,
    learningMotivation: profile.learningMotivation ?? 'graduation',
    assessmentSkipped: Boolean(profile.assessmentSkipped),
    assessment_skipped: Boolean(profile.assessmentSkipped),
    is_new_user: false,
    completedAt: new Date().toISOString(),
  };

  clearAssessmentProgress();
  saveCompletedProfileLocally(persistedProfile);

  console.info(
    '[FG03 Mock DB Save] Onboarding profile persisted (is_new_user = false):',
    persistedProfile,
  );

  return persistedProfile;
}
