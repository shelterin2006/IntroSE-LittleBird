import type {
  AssessmentResult,
  MockQuestion,
  OptionKey,
  ProficiencyTier,
} from '../types/onboarding';

export const TARGET_SCORE_OPTIONS: readonly number[] = [450, 550, 650, 750, 850, 900];

const PROFICIENCY_TIERS: Record<ProficiencyTier['id'], ProficiencyTier> = {
  'below-300': {
    id: 'below-300',
    bandLabel: '< 300',
    startingLevel: 'Lv 1 · New Arrival',
    recommendedTargetScore: 450,
    summary:
      'Foundation track unlocked. Start with core Night City vocabulary and short listening drills.',
  },
  '300-400': {
    id: '300-400',
    bandLabel: '300–400',
    startingLevel: 'Lv 1 · Street Runner',
    recommendedTargetScore: 550,
    summary:
      'Solid starter signal. Build speed on everyday questions and core grammar structures.',
  },
  '400-500': {
    id: '400-500',
    bandLabel: '400–500',
    startingLevel: 'Lv 2 · Signal Scout',
    recommendedTargetScore: 650,
    summary:
      'Balanced baseline. Ready to push toward Operation 650 across Listening and Reading sectors.',
  },
  '500-650': {
    id: '500-650',
    bandLabel: '500–650',
    startingLevel: 'Lv 3 · Net Specialist',
    recommendedTargetScore: 750,
    summary:
      'Strong intake reading. Focus on multi-turn conversations and Part 6–7 passages.',
  },
  '650-plus': {
    id: '650-plus',
    bandLabel: '650+',
    startingLevel: 'Lv 4 · Sector Ace',
    recommendedTargetScore: 850,
    summary:
      'Top intake tier reached. Aim for high-precision speed runs and NEXUS Tower mastery.',
  },
};

export function resolveProficiencyTier(percentage: number): ProficiencyTier {
  if (percentage <= 0) {
    return PROFICIENCY_TIERS['below-300'];
  }
  if (percentage < 40) {
    return PROFICIENCY_TIERS['300-400'];
  }
  if (percentage < 70) {
    return PROFICIENCY_TIERS['400-500'];
  }
  if (percentage < 100) {
    return PROFICIENCY_TIERS['500-650'];
  }
  return PROFICIENCY_TIERS['650-plus'];
}

export function calculateAssessmentResult(
  questions: readonly MockQuestion[],
  answers: Partial<Record<string, OptionKey>>,
  skippedIds: readonly string[] = [],
): AssessmentResult {
  const skippedSet = new Set(skippedIds);
  let correctCount = 0;
  let listeningCorrect = 0;
  let listeningTotal = 0;
  let readingCorrect = 0;
  let readingTotal = 0;

  for (const question of questions) {
    const selectedAnswer = answers[question.id];
    const isCorrect =
      !skippedSet.has(question.id) &&
      selectedAnswer !== undefined &&
      selectedAnswer === question.correct_answer;

    if (question.skill === 'listening') {
      listeningTotal += 1;
      if (isCorrect) {
        listeningCorrect += 1;
      }
    } else {
      readingTotal += 1;
      if (isCorrect) {
        readingCorrect += 1;
      }
    }

    if (isCorrect) {
      correctCount += 1;
    }
  }

  const totalQuestions = questions.length;
  const percentage =
    totalQuestions === 0 ? 0 : Math.round((correctCount / totalQuestions) * 100);
  const tier = resolveProficiencyTier(percentage);

  return {
    correctCount,
    totalQuestions,
    skippedCount: skippedSet.size,
    assessmentSkipped: false,
    percentage,
    listeningCorrect,
    listeningTotal,
    readingCorrect,
    readingTotal,
    tier,
    recommendedTargetScore: tier.recommendedTargetScore,
  };
}

export function createSkippedAssessmentResult(
  questions: readonly MockQuestion[] = [],
): AssessmentResult {
  let listeningTotal = 0;
  let readingTotal = 0;

  for (const question of questions) {
    if (question.skill === 'listening') {
      listeningTotal += 1;
    } else {
      readingTotal += 1;
    }
  }

  const tier = PROFICIENCY_TIERS['below-300'];

  return {
    correctCount: 0,
    totalQuestions: questions.length,
    skippedCount: 0,
    assessmentSkipped: true,
    percentage: 0,
    listeningCorrect: 0,
    listeningTotal,
    readingCorrect: 0,
    readingTotal,
    tier,
    recommendedTargetScore: tier.recommendedTargetScore,
  };
}

