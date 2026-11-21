import { useState } from 'react';
import type {
  AssessmentResult,
  DailyStudyMinutes,
  LearningMotivation,
  ProfileDraft,
} from '../../types/onboarding';
import { TARGET_SCORE_OPTIONS } from '../../utils/scoreCalculator';
import { getOnboardingOptions } from '../../services/onboardingService';

interface GoalSelectionProps {
  profileDraft: ProfileDraft;
  result: AssessmentResult;
  onConfirm: (
    targetScore: number,
    dailyStudyMinutes?: DailyStudyMinutes,
    learningMotivation?: LearningMotivation,
  ) => void | Promise<void>;
  isSaving?: boolean;
}

export function GoalSelection({
  profileDraft,
  result,
  onConfirm,
  isSaving = false,
}: GoalSelectionProps) {
  const [selectedTarget, setSelectedTarget] = useState<number>(
    result.recommendedTargetScore,
  );
  const [selectedMinutes, setSelectedMinutes] = useState<DailyStudyMinutes>(
    profileDraft.dailyStudyMinutes ?? 30,
  );
  const selectedMotivation =
    profileDraft.learningMotivation ?? 'graduation';

  const { dailyStudyOptions, learningMotivationOptions } =
    getOnboardingOptions();

  const listeningPercent =
    result.listeningTotal === 0
      ? 0
      : Math.round((result.listeningCorrect / result.listeningTotal) * 100);
  const readingPercent =
    result.readingTotal === 0
      ? 0
      : Math.round((result.readingCorrect / result.readingTotal) * 100);

  const motivationOption = learningMotivationOptions.find(
    (opt) => opt.id === selectedMotivation,
  );

  return (
    <div className="lb-two-col">
      <section className="lb-card lb-stack-lg" aria-labelledby="result-heading">
        <div>
          <span className="lb-ribbon">NEXUS INTAKE RESULT</span>
        </div>

        <div className="lb-stack-sm">
          <span className="xs-label t-muted">Evaluated TOEIC Proficiency Band</span>
          <div className="lb-row wrap">
            <h1 id="result-heading" className="d-title d-lg t-gold">
              {result.tier.bandLabel}
            </h1>
            <span className="lb-pill gold">{result.tier.startingLevel}</span>
            {result.assessmentSkipped ? (
              <span className="lb-pill gold">Assessment Skipped</span>
            ) : (
              <span className="lb-pill done">
                {result.correctCount} / {result.totalQuestions} Correct ({result.percentage}%)
              </span>
            )}
          </div>
          <p className="t-muted">
            {result.assessmentSkipped
              ? 'Diagnostic scan bypassed for absolute beginner entry. You are placed in the foundation tier (< 300) with core vocabulary and introductory drills.'
              : result.tier.summary}
          </p>
        </div>

        <div className="lb-card-raised lb-stack-md">
          <span className="xs-label t-muted">
            {result.assessmentSkipped ? 'Starting Pathway' : 'Skill Breakdown'}
          </span>

          {result.assessmentSkipped ? (
            <p className="t-muted">
              Diagnostic assessment was skipped. Your journey begins with foundational
              Listening &amp; Reading training before unlocking higher sectors.
            </p>
          ) : (
            <>
              <div className="lb-stack-sm">
                <div className="lb-row between">
                  <span className="lb-pill listen">Listening · Parts 2–3</span>
                  <strong>
                    {result.listeningCorrect} / {result.listeningTotal} ({listeningPercent}%)
                  </strong>
                </div>
                <div className="lb-meter cyan">
                  <span style={{ width: `${listeningPercent}%` }} />
                </div>
              </div>

              <div className="lb-stack-sm">
                <div className="lb-row between">
                  <span className="lb-pill read">Reading · Parts 5–6</span>
                  <strong>
                    {result.readingCorrect} / {result.readingTotal} ({readingPercent}%)
                  </strong>
                </div>
                <div className="lb-meter purple">
                  <span style={{ width: `${readingPercent}%` }} />
                </div>
              </div>

              {result.skippedCount > 0 && (
                <p className="t-muted">
                  Skipped due to unavailable audio: <strong>{result.skippedCount}</strong>{' '}
                  question(s).
                </p>
              )}
            </>
          )}
        </div>

        <div className="lb-banner lime">
          <span className="lb-mark ok" aria-hidden="true">
            +
          </span>
          <span>
            {result.assessmentSkipped
              ? 'Starting tier set to foundation level (< 300). Recommended target: '
              : 'Score calculated locally with zero penalties. Recommended target: '}
            <strong>TOEIC LR {result.recommendedTargetScore}</strong>.
          </span>
        </div>
      </section>

      <section className="lb-card lb-stack-lg" aria-labelledby="goal-heading">
        <div className="lb-stack-sm">
          <span className="xs-label t-cyan">Step 3 of 3 · Operation 650 Pact</span>
          <h2 id="goal-heading" className="d-title d-lg">
            Confirm Target Score &amp; Study Pact
          </h2>
          <p className="t-muted">
            Choose your TOEIC Listening &amp; Reading target score and review your daily
            study commitment before finalizing onboarding.
          </p>
        </div>

        <div className="lb-stack-sm">
          <span className="lb-field-label">Target TOEIC LR Score</span>
          <div
            className="lb-chip-row"
            role="radiogroup"
            aria-label="Target TOEIC score options"
          >
            {TARGET_SCORE_OPTIONS.map((score) => {
              const isSelected = selectedTarget === score;
              const isRecommended = score === result.recommendedTargetScore;
              return (
                <button
                  key={score}
                  type="button"
                  role="radio"
                  aria-checked={isSelected}
                  className={`choice-chip${isSelected ? ' on' : ''}`}
                  onClick={() => setSelectedTarget(score)}
                >
                  <span>{score}</span>
                  {isRecommended && <span aria-label="Recommended">★</span>}
                </button>
              );
            })}
          </div>
          <span className="t-muted">
            {result.assessmentSkipped
              ? `★ Recommended for beginner entry level (${result.tier.bandLabel})`
              : `★ Recommended based on your placement scan (${result.tier.bandLabel})`}
          </span>
        </div>

        <div className="lb-stack-sm">
          <span className="lb-field-label">Daily Study Commitment</span>
          <div
            className="lb-chip-row"
            role="radiogroup"
            aria-label="Daily study commitment"
          >
            {dailyStudyOptions.map((opt) => {
              const isSelected = selectedMinutes === opt.minutes;
              return (
                <button
                  key={opt.minutes}
                  type="button"
                  role="radio"
                  aria-checked={isSelected}
                  className={`choice-chip body-chip${isSelected ? ' on' : ''}`}
                  onClick={() => setSelectedMinutes(opt.minutes)}
                >
                  <span>{opt.cadenceLabel}</span>
                </button>
              );
            })}
          </div>
        </div>

        <div className="lb-card-raised lb-stack-sm" aria-label="Study Pact Summary">
          <span className="xs-label t-gold">Study Pact Summary</span>
          <div className="lb-row between">
            <span className="t-muted">Learner</span>
            <strong>{profileDraft.displayName}</strong>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Occupation</span>
            <strong>{profileDraft.occupation || 'New Arrival'}</strong>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Evaluated Band</span>
            <strong>{result.tier.bandLabel}</strong>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Daily Commitment</span>
            <span className="lb-pill cyan">{selectedMinutes} mins/day</span>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Motivation</span>
            <span className="lb-pill gold">
              {motivationOption?.label || selectedMotivation}
            </span>
          </div>
          {result.assessmentSkipped && (
            <div className="lb-row between">
              <span className="t-muted">Assessment</span>
              <span className="lb-pill gold">Skipped</span>
            </div>
          )}
          <div className="lb-row between">
            <span className="t-muted">Target Score</span>
            <strong className="t-gold">TOEIC LR {selectedTarget}</strong>
          </div>
        </div>

        <button
          type="button"
          className="cb gold wide"
          disabled={isSaving}
          onClick={() =>
            onConfirm(selectedTarget, selectedMinutes, selectedMotivation)
          }
        >
          {isSaving ? 'Saving Profile…' : 'Confirm Target & Save Profile'}
        </button>
      </section>
    </div>
  );
}
