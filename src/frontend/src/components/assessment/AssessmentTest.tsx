import { useCallback, useEffect, useRef, useState } from 'react';
import type {
  AssessmentResult,
  MockAssessment,
  OptionKey,
} from '../../types/onboarding';
import { calculateAssessmentResult } from '../../utils/scoreCalculator';

const OPTION_KEYS: readonly OptionKey[] = ['A', 'B', 'C', 'D'];
const WAVE_HEIGHTS: readonly number[] = [
  10, 18, 26, 14, 22, 28, 16, 12, 24, 20, 27, 15, 19, 25, 13, 21, 17, 11,
];

interface AssessmentTestProps {
  assessment: MockAssessment;
  initialIndex: number;
  initialAnswers: Partial<Record<string, OptionKey>>;
  initialSkippedIds: string[];
  resumedFromStorage: boolean;
  onProgressChange: (progress: {
    currentQuestionIndex: number;
    answers: Partial<Record<string, OptionKey>>;
    skippedIds: string[];
  }) => void;
  onComplete: (result: AssessmentResult) => void;
  onExitToProfile: () => void;
  onSkipAssessment: () => void;
}

export function AssessmentTest({
  assessment,
  initialIndex,
  initialAnswers,
  initialSkippedIds,
  resumedFromStorage,
  onProgressChange,
  onComplete,
  onExitToProfile,
  onSkipAssessment,
}: AssessmentTestProps) {
  const safeInitialIndex = Math.min(
    Math.max(initialIndex, 0),
    Math.max(assessment.questions.length - 1, 0),
  );

  const [currentIndex, setCurrentIndex] = useState<number>(safeInitialIndex);
  const [answers, setAnswers] =
    useState<Partial<Record<string, OptionKey>>>(initialAnswers);
  const [skippedIds, setSkippedIds] = useState<string[]>(initialSkippedIds);
  const [audioStatus, setAudioStatus] = useState<
    'idle' | 'playing' | 'played' | 'unavailable'
  >('idle');
  const [showQuitModal, setShowQuitModal] = useState(false);
  const [showSkipModal, setShowSkipModal] = useState(false);

  const audioRef = useRef<HTMLAudioElement | null>(null);

  const totalQuestions = assessment.questions.length;
  const currentQuestion = assessment.questions[currentIndex];
  const selectedOption = currentQuestion
    ? answers[currentQuestion.id]
    : undefined;
  const isLastQuestion = currentIndex === totalQuestions - 1;
  const isListening = currentQuestion?.skill === 'listening';
  const hasMissingAudio =
    isListening && (!currentQuestion.audio_url || audioStatus === 'unavailable');

  // Persist current question index and selections to LocalStorage via parent callback
  useEffect(() => {
    onProgressChange({
      currentQuestionIndex: currentIndex,
      answers,
      skippedIds,
    });
  }, [answers, currentIndex, onProgressChange, skippedIds]);

  // Reset per-question audio state whenever question changes
  useEffect(() => {
    if (!currentQuestion || currentQuestion.skill !== 'listening') {
      setAudioStatus('idle');
      return;
    }
    if (!currentQuestion.audio_url) {
      setAudioStatus('unavailable');
    } else {
      setAudioStatus('idle');
    }
  }, [currentQuestion]);

  const handleSelectOption = useCallback(
    (option: OptionKey) => {
      if (!currentQuestion) {
        return;
      }
      setAnswers((prev) => ({
        ...prev,
        [currentQuestion.id]: option,
      }));
      setSkippedIds((prev) => prev.filter((id) => id !== currentQuestion.id));
    },
    [currentQuestion],
  );

  const advanceOrFinish = useCallback(
    (
      nextAnswers: Partial<Record<string, OptionKey>>,
      nextSkipped: string[],
    ) => {
      if (isLastQuestion) {
        const result = calculateAssessmentResult(
          assessment.questions,
          nextAnswers,
          nextSkipped,
        );
        onComplete(result);
        return;
      }
      setCurrentIndex((prev) => prev + 1);
    },
    [assessment.questions, isLastQuestion, onComplete],
  );

  const handleNext = useCallback(() => {
    if (!selectedOption) {
      return;
    }
    advanceOrFinish(answers, skippedIds);
  }, [advanceOrFinish, answers, selectedOption, skippedIds]);

  const handleSkipUnavailableAudio = useCallback(() => {
    if (!currentQuestion) {
      return;
    }
    const updatedSkipped = skippedIds.includes(currentQuestion.id)
      ? skippedIds
      : [...skippedIds, currentQuestion.id];
    const updatedAnswers = { ...answers };
    delete updatedAnswers[currentQuestion.id];

    setSkippedIds(updatedSkipped);
    setAnswers(updatedAnswers);
    advanceOrFinish(updatedAnswers, updatedSkipped);
  }, [advanceOrFinish, answers, currentQuestion, skippedIds]);

  const handlePlayAudio = () => {
    if (!audioRef.current || audioStatus !== 'idle') {
      return;
    }
    setAudioStatus('playing');
    const playPromise = audioRef.current.play();
    if (playPromise && typeof playPromise.catch === 'function') {
      playPromise.catch(() => {
        setAudioStatus('unavailable');
      });
    }
  };

  // Keyboard navigation matching Design System Section 4.4 (A-D, ArrowUp/Down, Enter, Esc)
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        if (showSkipModal) {
          setShowSkipModal(false);
          return;
        }
        setShowQuitModal((prev) => !prev);
        return;
      }

      if (showQuitModal || showSkipModal) {
        return;
      }

      const upper = event.key.toUpperCase();
      if (
        upper === 'A' ||
        upper === 'B' ||
        upper === 'C' ||
        upper === 'D'
      ) {
        event.preventDefault();
        handleSelectOption(upper);
        return;
      }

      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        event.preventDefault();
        const currentOptionIndex = selectedOption
          ? OPTION_KEYS.indexOf(selectedOption)
          : -1;
        const delta = event.key === 'ArrowDown' ? 1 : -1;
        const nextIdx =
          currentOptionIndex === -1
            ? delta === 1
              ? 0
              : OPTION_KEYS.length - 1
            : (currentOptionIndex + delta + OPTION_KEYS.length) %
              OPTION_KEYS.length;
        handleSelectOption(OPTION_KEYS[nextIdx]);
        return;
      }

      if (event.key === 'Enter' && selectedOption) {
        const target = event.target as HTMLElement | null;
        if (target?.tagName === 'BUTTON') {
          return;
        }
        event.preventDefault();
        handleNext();
      }
    };

    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [handleNext, handleSelectOption, selectedOption, showQuitModal, showSkipModal]);

  if (!currentQuestion) {
    return null;
  }

  const progressPercent = Math.round(
    ((currentIndex + 1) / totalQuestions) * 100,
  );

  return (
    <div className="lb-shell" data-testid="assessment-test-screen">
      {/* Reduced Test Top Bar: no hub navigation, no Birdie AI, no gamification HUD */}
      <header className="lb-topbar">
        <div className="lb-logo">
          <span className="lb-logo-badge" aria-hidden="true">
            LB
          </span>
          <span>Little Bird</span>
        </div>
        <div className="lb-crumb">
          City Gate / <strong>{assessment.title}</strong>
        </div>
        <div className="lb-spacer" />
        <span className={`lb-pill ${isListening ? 'listen' : 'read'}`}>
          {isListening ? 'Listening' : 'Reading'} · {currentQuestion.part_label}
        </span>
        <span className="d-title d-sm" aria-live="polite">
          Q {currentIndex + 1} / {totalQuestions}
        </span>
        <button
          type="button"
          className="cb sm"
          onClick={() => setShowQuitModal(true)}
        >
          Esc · Exit
        </button>
      </header>

      <main className="lb-main test-main">
        <div className="lb-stack-md">
          {resumedFromStorage && (
            <div className="lb-banner gold" role="status">
              <span>
                Progress restored: resumed at{' '}
                <strong>
                  Question {currentIndex + 1} of {totalQuestions}
                </strong>
                .
              </span>
            </div>
          )}

          <div className="lb-test-grid">
            {/* Minimal distraction-free status rail */}
            <aside className="lb-card lb-stack-md" aria-label="Assessment status">
              <div className="lb-stack-sm">
                <span className="xs-label t-muted">Diagnostic Progress</span>
                <div className="lb-row between">
                  <strong>
                    Question {currentIndex + 1} of {totalQuestions}
                  </strong>
                  <span className="t-muted">{progressPercent}%</span>
                </div>
                <div className={`lb-meter ${isListening ? 'cyan' : 'purple'}`}>
                  <span style={{ width: `${progressPercent}%` }} />
                </div>
              </div>

              <div className="lb-card-raised lb-stack-sm">
                <span className="xs-label t-muted">Sections</span>
                <div className="lb-row between">
                  <span className="lb-pill listen">Listening</span>
                  <span className={isListening ? 't-gold' : 't-lime'}>
                    {isListening ? 'In progress' : 'Done'}
                  </span>
                </div>
                <div className="lb-row between">
                  <span className="lb-pill read">Reading</span>
                  <span className={!isListening ? 't-gold' : 't-muted'}>
                    {!isListening ? 'In progress' : 'Next'}
                  </span>
                </div>
              </div>

              <div className="lb-card-raised lb-stack-sm">
                <span className="xs-label t-red">Test Mode Rules</span>
                <p className="t-muted">
                  NEXUS scan active. Birdie AI Assistant and hints are disabled during
                  placement.
                </p>
                <p className="t-muted">
                  Keys: <strong>A–D</strong> or <strong>↑/↓</strong> to select,{' '}
                  <strong>Enter</strong> for next, <strong>Esc</strong> to exit.
                </p>
              </div>
            </aside>

            {/* Primary Question Workspace */}
            <section
              className="lb-card lb-stack-lg"
              aria-labelledby="assessment-question-heading"
            >
              <div className="lb-row between wrap">
                <h1 id="assessment-question-heading" className="d-title d-md">
                  Question {currentIndex + 1}
                </h1>
                <span className={`lb-pill ${isListening ? 'listen' : 'read'}`}>
                  {currentQuestion.part_label}
                </span>
              </div>

              {isListening && (
                <div className="lb-stack-sm">
                  {currentQuestion.audio_url && audioStatus !== 'unavailable' && (
                    <audio
                      ref={audioRef}
                      src={currentQuestion.audio_url}
                      preload="metadata"
                      onError={() => setAudioStatus('unavailable')}
                      onEnded={() => setAudioStatus('played')}
                    />
                  )}

                  {hasMissingAudio ? (
                    <div
                      className="lb-audio-box unavailable"
                      role="status"
                      data-testid="audio-unavailable-fallback"
                    >
                      <span className="lb-mark bad" aria-hidden="true">
                        x
                      </span>
                      <div className="lb-stack-sm" style={{ flex: 1, gap: '2px' }}>
                        <strong>Audio unavailable</strong>
                        <span className="t-muted">
                          The audio clip for this Listening item could not be loaded.
                          You may still answer below or skip without blocking your test.
                        </span>
                      </div>
                      <button
                        type="button"
                        className="cb sm"
                        onClick={handleSkipUnavailableAudio}
                      >
                        Skip question
                      </button>
                    </div>
                  ) : (
                    <div className="lb-audio-box">
                      <button
                        type="button"
                        className="lb-play-btn"
                        onClick={handlePlayAudio}
                        disabled={audioStatus !== 'idle'}
                        aria-label={
                          audioStatus === 'idle'
                            ? 'Play question audio once'
                            : audioStatus === 'playing'
                              ? 'Audio playing'
                              : 'Audio already played'
                        }
                      >
                        {audioStatus === 'playing'
                          ? '||'
                          : audioStatus === 'played'
                            ? 'OK'
                            : '▶'}
                      </button>
                      <div className="lb-wave" aria-hidden="true">
                        {WAVE_HEIGHTS.map((height, idx) => (
                          <span
                            key={idx}
                            className={`lb-wave-bar${
                              audioStatus === 'playing' ||
                              audioStatus === 'played'
                                ? ' on'
                                : ''
                            }`}
                            style={{ height: `${height}px` }}
                          />
                        ))}
                      </div>
                      <span className="t-muted">
                        {audioStatus === 'idle' && 'Plays once · real test rule'}
                        {audioStatus === 'playing' && 'Playing audio...'}
                        {audioStatus === 'played' && 'Played once'}
                      </span>
                    </div>
                  )}
                </div>
              )}

              <p className="lb-question-text">{currentQuestion.text}</p>

              <div
                className="lb-options-list"
                role="radiogroup"
                aria-label={`Answer choices for Question ${currentIndex + 1}`}
              >
                {OPTION_KEYS.map((key) => {
                  const isSelected = selectedOption === key;
                  return (
                    <button
                      key={key}
                      type="button"
                      role="radio"
                      aria-checked={isSelected}
                      className={`opt${isSelected ? ' sel' : ''}`}
                      onClick={() => handleSelectOption(key)}
                    >
                      <span className="opt-cursor" aria-hidden="true">
                        {isSelected ? '▶' : ''}
                      </span>
                      <span className="opt-key">{key}</span>
                      <span className="opt-text">
                        {currentQuestion.options[key]}
                      </span>
                    </button>
                  );
                })}
              </div>
            </section>
          </div>
        </div>
      </main>

      <footer className="lb-bottombar">
        <div className="lb-segments" aria-label="Question progress segments">
          {assessment.questions.map((question, idx) => {
            const isAnswered =
              answers[question.id] !== undefined ||
              skippedIds.includes(question.id);
            const isCurrent = idx === currentIndex;
            const segmentClass = isCurrent
              ? 'lb-segment current'
              : isAnswered
                ? 'lb-segment done'
                : 'lb-segment';
            return <span key={question.id} className={segmentClass} />;
          })}
        </div>
        <span className="t-muted">
          {currentIndex + 1} of {totalQuestions}
        </span>
        <div className="lb-spacer" />
        <button
          type="button"
          className="cb sm"
          onClick={() => setShowSkipModal(true)}
        >
          Skip Assessment
        </button>
        <button
          type="button"
          className="cb gold"
          disabled={!selectedOption}
          onClick={handleNext}
        >
          {isLastQuestion ? 'Finish Assessment' : 'Next'}
        </button>
      </footer>

      {showQuitModal && (
        <div
          className="lb-overlay"
          role="dialog"
          aria-modal="true"
          aria-labelledby="quit-modal-title"
        >
          <div className="lb-card lb-modal lb-stack-md">
            <div>
              <span className="lb-ribbon">QUIT PLACEMENT SCAN?</span>
            </div>
            <h2 id="quit-modal-title" className="d-title d-md">
              Pause your placement test?
            </h2>
            <p className="t-muted">
              Your progress at Question {currentIndex + 1} of {totalQuestions} is saved
              locally in your browser. When you return, you will resume right here.
            </p>
            <div className="lb-row between wrap" style={{ gap: '8px' }}>
              <button
                type="button"
                className="cb sm"
                onClick={() => {
                  setShowQuitModal(false);
                  onExitToProfile();
                }}
              >
                Leave for now
              </button>
              <button
                type="button"
                className="cb sm"
                onClick={() => {
                  setShowQuitModal(false);
                  setShowSkipModal(true);
                }}
              >
                Skip Assessment
              </button>
              <button
                type="button"
                className="cb gold sm"
                onClick={() => setShowQuitModal(false)}
              >
                Stay in test
              </button>
            </div>
          </div>
        </div>
      )}

      {showSkipModal && (
        <div
          className="lb-overlay"
          role="dialog"
          aria-modal="true"
          aria-labelledby="skip-test-modal-title"
        >
          <div className="lb-card lb-modal lb-stack-md">
            <div>
              <span className="lb-ribbon">SKIP TO BEGINNER TIER?</span>
            </div>
            <h2 id="skip-test-modal-title" className="d-title d-md">
              Bypass diagnostic test?
            </h2>
            <p className="t-muted">
              Skipping will discard any partial answers and start your journey directly at
              the foundation tier (&lt; 300).
            </p>
            <div className="lb-row between">
              <button
                type="button"
                className="cb sm"
                onClick={() => setShowSkipModal(false)}
              >
                Stay in test
              </button>
              <button
                type="button"
                className="cb gold sm"
                onClick={() => {
                  setShowSkipModal(false);
                  onSkipAssessment();
                }}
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

