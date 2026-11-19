export type OptionKey = 'A' | 'B' | 'C' | 'D';

export type QuestionSkill = 'listening' | 'reading';

export type OnboardingStep = 'profile' | 'assessment' | 'goal' | 'completed';

export type DailyStudyMinutes = 15 | 30 | 45 | 60;

export type LearningMotivation =
  | 'graduation'
  | 'job_application'
  | 'career_promotion'
  | 'self_improvement';

export interface DailyStudyOption {
  minutes: DailyStudyMinutes;
  label: string;
  cadenceLabel: string;
  description: string;
  recommended?: boolean;
}

export interface MotivationOption {
  id: LearningMotivation;
  label: string;
  icon: string;
  description: string;
  birdieEncouragementContext: string;
}

export interface MockQuestion {
  id: string;
  skill: QuestionSkill;
  part: number;
  part_label: string;
  audio_url: string | null;
  text: string;
  options: Record<OptionKey, string>;
  correct_answer: OptionKey;
}

export interface MockAssessment {
  assessment_id: string;
  title: string;
  total_questions: number;
  questions: MockQuestion[];
}

export interface ProficiencyTier {
  id: 'below-300' | '300-400' | '400-500' | '500-650' | '650-plus';
  bandLabel: string;
  startingLevel: string;
  recommendedTargetScore: number;
  summary: string;
}

export interface AssessmentResult {
  correctCount: number;
  totalQuestions: number;
  skippedCount: number;
  assessmentSkipped: boolean;
  percentage: number;
  listeningCorrect: number;
  listeningTotal: number;
  readingCorrect: number;
  readingTotal: number;
  tier: ProficiencyTier;
  recommendedTargetScore: number;
}

export interface ProfileDraft {
  displayName: string;
  occupation: string;
  dailyStudyMinutes: DailyStudyMinutes;
  learningMotivation: LearningMotivation;
}

export interface UserProfile {
  displayName: string;
  occupation: string;
  dailyStudyMinutes: DailyStudyMinutes;
  learningMotivation: LearningMotivation;
  currentLevel: string;
  evaluatedBand: string;
  targetScore: number;
  assessmentSkipped: boolean;
  assessment_skipped?: boolean;
  is_new_user: boolean;
  assessmentResult?: AssessmentResult;
  completedAt?: string;
}

export interface SavedAssessmentProgress {
  assessmentId: string;
  currentQuestionIndex: number;
  answers: Partial<Record<string, OptionKey>>;
  skippedIds: string[];
  inProgress: boolean;
  profileDraft: ProfileDraft;
  updatedAt: string;
}
