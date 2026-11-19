import { describe, expect, it } from 'vitest';
import { getMockDiagnosticAssessment } from '../../src/services/onboardingService';
import {
  calculateAssessmentResult,
  createSkippedAssessmentResult,
  TARGET_SCORE_OPTIONS,
} from '../../src/utils/scoreCalculator';

describe('scoreCalculator', () => {
  const { questions } = getMockDiagnosticAssessment();

  it('defaults 0% score safely to the lowest < 300 tier and valid target score', () => {
    const result = calculateAssessmentResult(questions, {
      q1: 'A',
      q2: 'A',
      q3: 'B',
      q4: 'B',
    });

    expect(result.correctCount).toBe(0);
    expect(result.percentage).toBe(0);
    expect(result.assessmentSkipped).toBe(false);
    expect(result.tier.id).toBe('below-300');
    expect(result.tier.bandLabel).toBe('< 300');
    expect(TARGET_SCORE_OPTIONS).toContain(result.recommendedTargetScore);
  });

  it('evaluates 25% (1/4) as 300-400 band', () => {
    const result = calculateAssessmentResult(questions, {
      q1: 'B',
      q2: 'A',
      q3: 'B',
      q4: 'B',
    });

    expect(result.correctCount).toBe(1);
    expect(result.percentage).toBe(25);
    expect(result.tier.id).toBe('300-400');
    expect(result.listeningCorrect).toBe(1);
    expect(result.readingCorrect).toBe(0);
  });

  it('evaluates 50% (2/4) as 400-500 band and recommends TOEIC 650', () => {
    const result = calculateAssessmentResult(questions, {
      q1: 'B',
      q2: 'A',
      q3: 'A',
      q4: 'D',
    });

    expect(result.correctCount).toBe(2);
    expect(result.percentage).toBe(50);
    expect(result.tier.id).toBe('400-500');
    expect(result.recommendedTargetScore).toBe(650);
  });

  it('evaluates 75% (3/4) as 500-650 band', () => {
    const result = calculateAssessmentResult(questions, {
      q1: 'B',
      q2: 'C',
      q3: 'A',
      q4: 'B',
    });

    expect(result.correctCount).toBe(3);
    expect(result.percentage).toBe(75);
    expect(result.tier.id).toBe('500-650');
    expect(result.recommendedTargetScore).toBe(750);
  });

  it('defaults 100% score safely to the highest 650+ tier without breaking target selection', () => {
    const result = calculateAssessmentResult(questions, {
      q1: 'B',
      q2: 'C',
      q3: 'A',
      q4: 'A',
    });

    expect(result.correctCount).toBe(4);
    expect(result.percentage).toBe(100);
    expect(result.tier.id).toBe('650-plus');
    expect(result.tier.bandLabel).toBe('650+');
    expect(result.recommendedTargetScore).toBe(850);
    expect(TARGET_SCORE_OPTIONS).toContain(result.recommendedTargetScore);
  });

  it('tracks skipped listening questions without crashing or counting them as correct', () => {
    const result = calculateAssessmentResult(
      questions,
      { q1: 'B', q3: 'A', q4: 'A' },
      ['q2'],
    );

    expect(result.skippedCount).toBe(1);
    expect(result.correctCount).toBe(3);
    expect(result.listeningTotal).toBe(2);
    expect(result.listeningCorrect).toBe(1);
    expect(result.readingTotal).toBe(2);
    expect(result.readingCorrect).toBe(2);
  });

  it('creates skipped assessment result for beginners at below-300 (< 300) tier with recommended target 450 (US4, T019, T024)', () => {
    const result = createSkippedAssessmentResult(questions);

    expect(result.assessmentSkipped).toBe(true);
    expect(result.tier.id).toBe('below-300');
    expect(result.tier.bandLabel).toBe('< 300');
    expect(result.tier.startingLevel).toBe('Lv 1 · New Arrival');
    expect(result.recommendedTargetScore).toBe(450);
    expect(TARGET_SCORE_OPTIONS).toContain(result.recommendedTargetScore);
    expect(result.correctCount).toBe(0);
    expect(result.percentage).toBe(0);
    expect(result.skippedCount).toBe(0);
    expect(result.totalQuestions).toBe(questions.length);
    expect(result.listeningCorrect).toBe(0);
    expect(result.listeningTotal).toBe(2);
    expect(result.readingCorrect).toBe(0);
    expect(result.readingTotal).toBe(2);
  });
});

