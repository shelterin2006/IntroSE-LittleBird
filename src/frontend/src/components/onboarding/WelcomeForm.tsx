import { useEffect, useRef, useState, type FormEvent } from 'react';
import type {
  DailyStudyMinutes,
  LearningMotivation,
  ProfileDraft,
} from '../../types/onboarding';
import { getOnboardingOptions } from '../../services/onboardingService';

const OCCUPATION_PRESETS = [
  'University Student',
  'Software Engineer',
  'Office Professional',
  'Job Seeker',
] as const;

interface WelcomeFormProps {
  initialValues: ProfileDraft;
  onSubmit: (draft: ProfileDraft) => void;
  onSkipAssessment: (draft: ProfileDraft) => void;
}

export function WelcomeForm({
  initialValues,
  onSubmit,
  onSkipAssessment,
}: WelcomeFormProps) {
  const [displayName, setDisplayName] = useState(initialValues.displayName);
  const [occupation, setOccupation] = useState(initialValues.occupation);
  const [dailyStudyMinutes, setDailyStudyMinutes] = useState<DailyStudyMinutes>(
    initialValues.dailyStudyMinutes ?? 30,
  );
  const [learningMotivation, setLearningMotivation] =
    useState<LearningMotivation>(initialValues.learningMotivation ?? 'graduation');

  const [nameError, setNameError] = useState<string | null>(null);
  const [preferenceError, setPreferenceError] = useState<string | null>(null);
  const [showSkipModal, setShowSkipModal] = useState(false);
  const nameInputRef = useRef<HTMLInputElement>(null);

  const { dailyStudyOptions, learningMotivationOptions } =
    getOnboardingOptions();

  useEffect(() => {
    if (!showSkipModal) {
      return;
    }
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        setShowSkipModal(false);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [showSkipModal]);

  const validateForm = (trimmedName: string): boolean => {
    if (!trimmedName) {
      setNameError('Display Name is required to begin your onboarding.');
      nameInputRef.current?.focus();
      return false;
    }

    if (!dailyStudyMinutes) {
      setPreferenceError('Please select your daily study commitment.');
      return false;
    }

    if (!learningMotivation) {
      setPreferenceError('Please select your primary learning motivation.');
      return false;
    }

    setNameError(null);
    setPreferenceError(null);
    return true;
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmedName = displayName.trim();
    const trimmedOccupation = occupation.trim();

    if (!validateForm(trimmedName)) {
      return;
    }

    onSubmit({
      displayName: trimmedName,
      occupation: trimmedOccupation,
      dailyStudyMinutes,
      learningMotivation,
    });
  };

  const handleInitiateSkip = () => {
    const trimmedName = displayName.trim();
    if (!trimmedName) {
      setNameError('Display Name is required to begin your onboarding.');
      nameInputRef.current?.focus();
      return;
    }

    setNameError(null);
    setShowSkipModal(true);
  };

  const handleConfirmSkip = () => {
    setShowSkipModal(false);
    onSkipAssessment({
      displayName: displayName.trim(),
      occupation: occupation.trim(),
      dailyStudyMinutes,
      learningMotivation,
    });
  };

  const selectedMotivationOption = learningMotivationOptions.find(
    (opt) => opt.id === learningMotivation,
  );
  const selectedStudyOption = dailyStudyOptions.find(
    (opt) => opt.minutes === dailyStudyMinutes,
  );

  return (
    <div className="lb-two-col">
      <section className="lb-card lb-stack-lg" aria-labelledby="welcome-heading">
        <div className="lb-stack-sm">
          <span className="xs-label t-cyan">Step 1 of 3 · Profile Setup</span>
          <h1 id="welcome-heading" className="d-title d-lg">
            Create your New Arrival
          </h1>
          <p className="t-muted">
            Tell us who you are so Little Bird can personalize your Operation 650 journey.
          </p>
        </div>

        <form onSubmit={handleSubmit} noValidate className="lb-stack-lg">
          <div className="lb-field-group">
            <label htmlFor="display-name" className="lb-field-label">
              Display Name <span className="t-gold">*</span>
            </label>
            <input
              ref={nameInputRef}
              id="display-name"
              name="displayName"
              type="text"
              className={`lb-field-input${nameError ? ' error' : ''}`}
              placeholder="e.g. Nguyễn Minh Anh"
              value={displayName}
              onChange={(event) => {
                setDisplayName(event.target.value);
                if (nameError && event.target.value.trim()) {
                  setNameError(null);
                }
              }}
              aria-required="true"
              aria-invalid={nameError ? 'true' : 'false'}
              aria-describedby={nameError ? 'display-name-error' : undefined}
              autoComplete="nickname"
            />
            {nameError && (
              <div
                id="display-name-error"
                role="alert"
                className="lb-field-error"
              >
                <span className="lb-mark bad" aria-hidden="true">
                  x
                </span>
                <span>{nameError}</span>
              </div>
            )}
          </div>

          <div className="lb-field-group">
            <label htmlFor="occupation" className="lb-field-label">
              Occupation
            </label>
            <input
              id="occupation"
              name="occupation"
              type="text"
              className="lb-field-input"
              placeholder="e.g. University Student, Marketing Analyst"
              value={occupation}
              onChange={(event) => setOccupation(event.target.value)}
              autoComplete="organization-title"
            />
            <div className="lb-chip-row" aria-label="Quick occupation choices">
              {OCCUPATION_PRESETS.map((preset) => {
                const isSelected = occupation.trim() === preset;
                return (
                  <button
                    key={preset}
                    type="button"
                    className={`choice-chip body-chip${isSelected ? ' on' : ''}`}
                    onClick={() => setOccupation(preset)}
                    aria-pressed={isSelected}
                  >
                    {preset}
                  </button>
                );
              })}
            </div>
          </div>

          {/* Daily Study Commitment */}
          <div className="lb-field-group">
            <div className="lb-stack-xs">
              <label className="lb-field-label" id="daily-study-label">
                Daily Study Commitment <span className="t-gold">*</span>
              </label>
              <span className="xs-label t-muted">
                Available daily study time to calibrate your pacing and milestone schedule.
              </span>
            </div>
            <div
              className="lb-chip-row"
              role="radiogroup"
              aria-labelledby="daily-study-label"
            >
              {dailyStudyOptions.map((opt) => {
                const isSelected = dailyStudyMinutes === opt.minutes;
                return (
                  <button
                    key={opt.minutes}
                    type="button"
                    role="radio"
                    aria-checked={isSelected}
                    className={`choice-chip body-chip${isSelected ? ' on' : ''}`}
                    onClick={() => {
                      setDailyStudyMinutes(opt.minutes);
                      setPreferenceError(null);
                    }}
                  >
                    <span>{opt.cadenceLabel}</span>
                    {opt.recommended && (
                      <span className="lb-pill gold sm" style={{ marginLeft: 4 }}>
                        ★ Recommended
                      </span>
                    )}
                  </button>
                );
              })}
            </div>
          </div>

          {/* Learning Motivation */}
          <div className="lb-field-group">
            <div className="lb-stack-xs">
              <label className="lb-field-label" id="learning-motivation-label">
                Learning Motivation <span className="t-gold">*</span>
              </label>
              <span className="xs-label t-muted">
                Primary goal for taking TOEIC. Provides context for future Birdie AI encouragement.
              </span>
            </div>
            <div
              className="lb-choice-grid"
              role="radiogroup"
              aria-labelledby="learning-motivation-label"
            >
              {learningMotivationOptions.map((opt) => {
                const isSelected = learningMotivation === opt.id;
                return (
                  <button
                    key={opt.id}
                    type="button"
                    role="radio"
                    aria-checked={isSelected}
                    className={`choice-card${isSelected ? ' on' : ''}`}
                    onClick={() => {
                      setLearningMotivation(opt.id);
                      setPreferenceError(null);
                    }}
                  >
                    <div className="choice-card-header">
                      <span className="choice-card-icon" aria-hidden="true">
                        {opt.icon}
                      </span>
                      <span className="choice-card-title">{opt.label}</span>
                    </div>
                    <span className="choice-card-desc">{opt.description}</span>
                  </button>
                );
              })}
            </div>
            {preferenceError && (
              <div role="alert" className="lb-field-error">
                <span className="lb-mark bad" aria-hidden="true">
                  x
                </span>
                <span>{preferenceError}</span>
              </div>
            )}
          </div>

          <div className="lb-row between wrap">
            <button
              type="button"
              className="cb"
              onClick={handleInitiateSkip}
            >
              Skip Assessment
            </button>
            <button type="submit" className="cb gold">
              Next
            </button>
          </div>
        </form>
      </section>

      <aside className="lb-card lb-stack-md" aria-label="Onboarding overview">
        <div>
          <span className="lb-ribbon">OPERATION 650 · BRIEFING</span>
        </div>

        <h2 className="d-title d-md">Welcome to Night City</h2>
        <p className="t-muted">
          Before entering the seven training sectors, every New Arrival completes a short
          City Gate intake scan to find their starting TOEIC band.
        </p>

        <div className="lb-card-raised lb-stack-sm">
          <span className="xs-label t-gold">New Arrival Preview</span>
          <div className="lb-row between">
            <span className="t-muted">Display Name</span>
            <strong>{displayName.trim() || 'Not entered yet'}</strong>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Occupation</span>
            <strong>{occupation.trim() || 'Not specified'}</strong>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Daily Target</span>
            <span className="lb-pill cyan">
              {selectedStudyOption?.cadenceLabel || `${dailyStudyMinutes} mins/day`}
            </span>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Motivation</span>
            <span className="lb-pill gold">
              {selectedMotivationOption?.label || learningMotivation}
            </span>
          </div>
          <div className="lb-row between">
            <span className="t-muted">Starting Level</span>
            <span className="lb-pill gold">Lv 1 · New Arrival</span>
          </div>
          <div className="lb-row between">
            <span className="t-muted">NEXUS Rating</span>
            <span className="t-muted">Pending placement scan</span>
          </div>
        </div>

        <div className="lb-stack-sm">
          <div className="lb-row between">
            <span className="lb-pill listen">Listening</span>
            <span className="t-muted">2 questions · Parts 2–3</span>
          </div>
          <div className="lb-row between">
            <span className="lb-pill read">Reading</span>
            <span className="t-muted">2 questions · Parts 5–6</span>
          </div>
        </div>

        <div className="lb-banner">
          <span>
            To keep your evaluation accurate, <strong>Birdie AI</strong> will be
            disabled during the placement test.
          </span>
        </div>
      </aside>

      {showSkipModal && (
        <div
          className="lb-overlay"
          role="dialog"
          aria-modal="true"
          aria-labelledby="skip-profile-modal-title"
        >
          <div className="lb-card lb-modal lb-stack-md">
            <div>
              <span className="lb-ribbon">SKIP ASSESSMENT?</span>
            </div>
            <h2 id="skip-profile-modal-title" className="d-title d-md">
              Start at beginner tier (&lt; 300)?
            </h2>
            <p className="t-muted">
              Bypassing the diagnostic test places you directly in the foundation tier
              (&lt; 300) with entry-level lessons. Your selected study time (
              <strong>{dailyStudyMinutes} mins/day</strong>) and motivation (
              <strong>{selectedMotivationOption?.label}</strong>) will be preserved.
            </p>
            <div className="lb-row between">
              <button
                type="button"
                className="cb sm"
                onClick={() => setShowSkipModal(false)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="cb gold sm"
                onClick={handleConfirmSkip}
              >
                Confirm Skip
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
