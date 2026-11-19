import type {
  DailyStudyMinutes,
  LearningMotivation,
  SavedAssessmentProgress,
  UserProfile,
} from '../types/onboarding';

export const ASSESSMENT_PROGRESS_STORAGE_KEY = 'littlebird_fg03_assessment_progress';
export const COMPLETED_PROFILE_STORAGE_KEY = 'littlebird_fg03_completed_profile';

export function saveAssessmentProgress(progress: SavedAssessmentProgress): void {
  try {
    window.localStorage.setItem(
      ASSESSMENT_PROGRESS_STORAGE_KEY,
      JSON.stringify(progress),
    );
  } catch {
    // Storage may be unavailable in restricted browser contexts; fail silently for local draft recovery.
  }
}

export function loadAssessmentProgress(): SavedAssessmentProgress | null {
  try {
    const raw = window.localStorage.getItem(ASSESSMENT_PROGRESS_STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed: unknown = JSON.parse(raw);
    if (
      typeof parsed !== 'object' ||
      parsed === null ||
      !('currentQuestionIndex' in parsed) ||
      !('inProgress' in parsed) ||
      !('profileDraft' in parsed)
    ) {
      return null;
    }

    const candidate = parsed as SavedAssessmentProgress;
    if (
      typeof candidate.currentQuestionIndex !== 'number' ||
      !Number.isInteger(candidate.currentQuestionIndex) ||
      candidate.currentQuestionIndex < 0 ||
      typeof candidate.inProgress !== 'boolean'
    ) {
      return null;
    }

    return {
      assessmentId:
        typeof candidate.assessmentId === 'string'
          ? candidate.assessmentId
          : 'fg03-mock-diagnostic-v1',
      currentQuestionIndex: candidate.currentQuestionIndex,
      answers:
        typeof candidate.answers === 'object' && candidate.answers !== null
          ? candidate.answers
          : {},
      skippedIds: Array.isArray(candidate.skippedIds) ? candidate.skippedIds : [],
      inProgress: candidate.inProgress,
      profileDraft: {
        displayName:
          typeof candidate.profileDraft?.displayName === 'string'
            ? candidate.profileDraft.displayName
            : '',
        occupation:
          typeof candidate.profileDraft?.occupation === 'string'
            ? candidate.profileDraft.occupation
            : '',
        dailyStudyMinutes:
          typeof candidate.profileDraft?.dailyStudyMinutes === 'number' &&
          [15, 30, 45, 60].includes(candidate.profileDraft.dailyStudyMinutes)
            ? (candidate.profileDraft.dailyStudyMinutes as DailyStudyMinutes)
            : 30,
        learningMotivation:
          typeof candidate.profileDraft?.learningMotivation === 'string' &&
          [
            'graduation',
            'job_application',
            'career_promotion',
            'self_improvement',
          ].includes(candidate.profileDraft.learningMotivation)
            ? (candidate.profileDraft.learningMotivation as LearningMotivation)
            : 'graduation',
      },
      updatedAt:
        typeof candidate.updatedAt === 'string'
          ? candidate.updatedAt
          : new Date().toISOString(),
    };
  } catch {
    return null;
  }
}

export function clearAssessmentProgress(): void {
  try {
    window.localStorage.removeItem(ASSESSMENT_PROGRESS_STORAGE_KEY);
  } catch {
    // Ignore storage removal errors in restricted environments.
  }
}

export function saveCompletedProfileLocally(profile: UserProfile): void {
  try {
    window.localStorage.setItem(
      COMPLETED_PROFILE_STORAGE_KEY,
      JSON.stringify(profile),
    );
  } catch {
    // Ignore storage write errors in restricted environments.
  }
}

export function loadCompletedProfileLocally(): UserProfile | null {
  try {
    const raw = window.localStorage.getItem(COMPLETED_PROFILE_STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed = JSON.parse(raw) as UserProfile;
    if (!parsed || typeof parsed.displayName !== 'string') {
      return null;
    }
    return {
      ...parsed,
      dailyStudyMinutes:
        typeof parsed.dailyStudyMinutes === 'number' &&
        [15, 30, 45, 60].includes(parsed.dailyStudyMinutes)
          ? parsed.dailyStudyMinutes
          : 30,
      learningMotivation:
        typeof parsed.learningMotivation === 'string' &&
        [
          'graduation',
          'job_application',
          'career_promotion',
          'self_improvement',
        ].includes(parsed.learningMotivation)
          ? parsed.learningMotivation
          : 'graduation',
    };
  } catch {
    return null;
  }
}

export function clearCompletedProfileLocally(): void {
  try {
    window.localStorage.removeItem(COMPLETED_PROFILE_STORAGE_KEY);
  } catch {
    // Ignore storage removal errors in restricted environments.
  }
}
