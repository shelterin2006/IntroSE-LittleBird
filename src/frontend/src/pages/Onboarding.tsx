import { useCallback, useMemo, useState } from 'react';
import { AssessmentTest } from '../components/assessment/AssessmentTest';
import { GoalSelection } from '../components/onboarding/GoalSelection';
import { WelcomeForm } from '../components/onboarding/WelcomeForm';
import {
  getMockDiagnosticAssessment,
  saveProfileToDatabase,
} from '../services/onboardingService';
import type {
  AssessmentResult,
  DailyStudyMinutes,
  LearningMotivation,
  OnboardingStep,
  OptionKey,
  ProfileDraft,
  UserProfile,
} from '../types/onboarding';
import {
  clearAssessmentProgress,
  clearCompletedProfileLocally,
  loadAssessmentProgress,
  saveAssessmentProgress,
} from '../utils/onboardingStorage';
import { createSkippedAssessmentResult } from '../utils/scoreCalculator';

interface InitialOnboardingState {
  step: OnboardingStep;
  profileDraft: ProfileDraft;
  questionIndex: number;
  answers: Partial<Record<string, OptionKey>>;
  skippedIds: string[];
  resumedFromStorage: boolean;
}

function getInitialOnboardingState(totalQuestions: number): InitialOnboardingState {
  const saved = loadAssessmentProgress();
  if (
    saved &&
    saved.inProgress &&
    saved.profileDraft.displayName.trim().length > 0 &&
    saved.currentQuestionIndex < totalQuestions
  ) {
    return {
      step: 'assessment',
      profileDraft: saved.profileDraft,
      questionIndex: saved.currentQuestionIndex,
      answers: saved.answers,
      skippedIds: saved.skippedIds,
      resumedFromStorage: true,
    };
  }

  return {
    step: 'profile',
    profileDraft: saved?.profileDraft ?? {
      displayName: '',
      occupation: '',
      dailyStudyMinutes: 30,
      learningMotivation: 'graduation',
    },
    questionIndex: 0,
    answers: {},
    skippedIds: [],
    resumedFromStorage: false,
  };
}

export function Onboarding() {
  const assessment = useMemo(() => getMockDiagnosticAssessment(), []);
  const initialState = useMemo(
    () => getInitialOnboardingState(assessment.questions.length),
    [assessment.questions.length],
  );

  const [step, setStep] = useState<OnboardingStep>(initialState.step);
  const [profileDraft, setProfileDraft] = useState<ProfileDraft>(
    initialState.profileDraft,
  );
  const [savedQuestionIndex, setSavedQuestionIndex] = useState<number>(
    initialState.questionIndex,
  );
  const [savedAnswers, setSavedAnswers] = useState<
    Partial<Record<string, OptionKey>>
  >(initialState.answers);
  const [savedSkippedIds, setSavedSkippedIds] = useState<string[]>(
    initialState.skippedIds,
  );
  const [resumedFromStorage, setResumedFromStorage] = useState<boolean>(
    initialState.resumedFromStorage,
  );
  const [assessmentResult, setAssessmentResult] =
    useState<AssessmentResult | null>(null);
  const [completedProfile, setCompletedProfile] = useState<UserProfile | null>(
    null,
  );
  const [saveStatus, setSaveStatus] = useState<'idle' | 'saving' | 'error'>('idle');
  const [saveError, setSaveError] = useState('');

  const handleProfileSubmit = useCallback(
    (draft: ProfileDraft) => {
      setProfileDraft(draft);
      setSavedQuestionIndex(0);
      setSavedAnswers({});
      setSavedSkippedIds([]);
      setResumedFromStorage(false);
      saveAssessmentProgress({
        assessmentId: assessment.assessment_id,
        currentQuestionIndex: 0,
        answers: {},
        skippedIds: [],
        inProgress: true,
        profileDraft: draft,
        updatedAt: new Date().toISOString(),
      });
      setStep('assessment');
    },
    [assessment.assessment_id],
  );

  const handleAssessmentProgressChange = useCallback(
    (progress: {
      currentQuestionIndex: number;
      answers: Partial<Record<string, OptionKey>>;
      skippedIds: string[];
    }) => {
      setSavedQuestionIndex(progress.currentQuestionIndex);
      setSavedAnswers(progress.answers);
      setSavedSkippedIds(progress.skippedIds);
      saveAssessmentProgress({
        assessmentId: assessment.assessment_id,
        currentQuestionIndex: progress.currentQuestionIndex,
        answers: progress.answers,
        skippedIds: progress.skippedIds,
        inProgress: true,
        profileDraft,
        updatedAt: new Date().toISOString(),
      });
    },
    [assessment.assessment_id, profileDraft],
  );

  const handleAssessmentComplete = useCallback((result: AssessmentResult) => {
    clearAssessmentProgress();
    setResumedFromStorage(false);
    setAssessmentResult(result);
    setStep('goal');
  }, []);

  const handleSkipAssessment = useCallback(
    (draft?: ProfileDraft) => {
      if (draft) {
        setProfileDraft(draft);
      }
      clearAssessmentProgress();
      setSavedQuestionIndex(0);
      setSavedAnswers({});
      setSavedSkippedIds([]);
      setResumedFromStorage(false);

      const skippedResult = createSkippedAssessmentResult(assessment.questions);
      setAssessmentResult(skippedResult);
      setStep('goal');
    },
    [assessment.questions],
  );

  const handleConfirmGoal = useCallback(
    (
      targetScore: number,
      dailyStudyMinutes?: DailyStudyMinutes,
      learningMotivation?: LearningMotivation,
    ) => {
      if (!assessmentResult) {
        return;
      }

      const minutes = dailyStudyMinutes ?? profileDraft.dailyStudyMinutes ?? 30;
      const motivation =
        learningMotivation ?? profileDraft.learningMotivation ?? 'graduation';

      const finalProfile: UserProfile = {
        displayName: profileDraft.displayName,
        occupation: profileDraft.occupation,
        dailyStudyMinutes: minutes,
        learningMotivation: motivation,
        currentLevel: assessmentResult.tier.startingLevel,
        evaluatedBand: assessmentResult.tier.bandLabel,
        targetScore,
        assessmentSkipped: assessmentResult.assessmentSkipped,
        assessment_skipped: assessmentResult.assessmentSkipped,
        is_new_user: false,
        assessmentResult,
      };

      setSaveStatus('saving');
      setSaveError('');
      void saveProfileToDatabase(finalProfile)
        .then((persisted) => {
          setCompletedProfile(persisted);
          setSaveStatus('idle');
          setStep('completed');
        })
        .catch((error: unknown) => {
          setSaveError(error instanceof Error ? error.message : 'Onboarding could not be saved.');
          setSaveStatus('error');
        });
    },
    [assessmentResult, profileDraft],
  );

  const handleRestartDemo = useCallback(() => {
    clearAssessmentProgress();
    clearCompletedProfileLocally();
    setProfileDraft({
      displayName: '',
      occupation: '',
      dailyStudyMinutes: 30,
      learningMotivation: 'graduation',
    });
    setSavedQuestionIndex(0);
    setSavedAnswers({});
    setSavedSkippedIds([]);
    setResumedFromStorage(false);
    setAssessmentResult(null);
    setCompletedProfile(null);
    setStep('profile');
  }, []);

  // Distraction-free full Test screen (Design System Section 4.2)
  if (step === 'assessment') {
    return (
      <AssessmentTest
        assessment={assessment}
        initialIndex={savedQuestionIndex}
        initialAnswers={savedAnswers}
        initialSkippedIds={savedSkippedIds}
        resumedFromStorage={resumedFromStorage}
        onProgressChange={handleAssessmentProgressChange}
        onComplete={handleAssessmentComplete}
        onExitToProfile={() => setStep('profile')}
        onSkipAssessment={() => handleSkipAssessment()}
      />
    );
  }

  return (
    <div className="lb-shell">
      {/* Reduced Entry Top Bar: no global hub navigation */}
      <header className="lb-topbar">
        <div className="lb-logo">
          <span className="lb-logo-badge" aria-hidden="true">
            LB
          </span>
          <span>Little Bird</span>
        </div>
        <div className="lb-spacer" />
        <nav className="lb-steps" aria-label="Onboarding steps">
          <span
            className={`lb-step-item${
              step === 'profile' ? ' active' : ' done'
            }`}
          >
            1 Profile
          </span>
          <span className="t-muted">—</span>
          <span
            className={`lb-step-item${
              step === 'goal' || step === 'completed' ? ' done' : ''
            }`}
          >
            2 Assessment
          </span>
          <span className="t-muted">—</span>
          <span
            className={`lb-step-item${
              step === 'goal'
                ? ' active'
                : step === 'completed'
                  ? ' done'
                  : ''
            }`}
          >
            3 Target Goal
          </span>
        </nav>
        <div className="lb-spacer" />
        <span className="t-muted">Prologue · New Arrival</span>
      </header>

      <main className="lb-main">
        {step === 'profile' && (
          <WelcomeForm
            initialValues={profileDraft}
            onSubmit={handleProfileSubmit}
            onSkipAssessment={handleSkipAssessment}
          />
        )}

        {step === 'goal' && assessmentResult && (
          <>
            {saveStatus === 'error' && <div className="lb-alert" role="alert">{saveError}</div>}
            <GoalSelection
              profileDraft={profileDraft}
              result={assessmentResult}
              onConfirm={handleConfirmGoal}
              isSaving={saveStatus === 'saving'}
            />
          </>
        )}

        {step === 'completed' && completedProfile && (
          <section
            className="lb-card lb-stack-lg"
            aria-labelledby="onboarding-complete-heading"
          >
            <div className="lb-row between wrap">
              <div className="lb-row">
                <span className="lb-mark ok" aria-hidden="true">
                  +
                </span>
                <span className="lb-pill done">Onboarding Complete</span>
              </div>
              <span className="lb-pill gold">is_new_user = false</span>
            </div>

            <div className="lb-stack-sm">
              <h1 id="onboarding-complete-heading" className="d-title d-lg">
                Welcome to Night City, {completedProfile.displayName}
              </h1>
              <p className="t-muted">
                Your onboarding profile and target score have been saved to your
                authenticated Little Bird account.
              </p>
            </div>

            <div className="lb-two-col">
              <div className="lb-card-raised lb-stack-sm">
                <span className="xs-label t-gold">Saved Learner Profile</span>
                <div className="lb-row between">
                  <span className="t-muted">Display Name</span>
                  <strong>{completedProfile.displayName}</strong>
                </div>
                <div className="lb-row between">
                  <span className="t-muted">Occupation</span>
                  <strong>{completedProfile.occupation || 'New Arrival'}</strong>
                </div>
                <div className="lb-row between">
                  <span className="t-muted">Daily Target</span>
                  <span className="lb-pill cyan">
                    {completedProfile.dailyStudyMinutes} mins/day
                  </span>
                </div>
                <div className="lb-row between">
                  <span className="t-muted">Motivation</span>
                  <span className="lb-pill gold">
                    {completedProfile.learningMotivation}
                  </span>
                </div>
                <div className="lb-row between">
                  <span className="t-muted">Starting Level</span>
                  <strong>{completedProfile.currentLevel}</strong>
                </div>
                <div className="lb-row between">
                  <span className="t-muted">Evaluated Band</span>
                  <strong>{completedProfile.evaluatedBand}</strong>
                </div>
                {completedProfile.assessmentSkipped && (
                  <div className="lb-row between">
                    <span className="t-muted">Assessment</span>
                    <span className="lb-pill gold">Skipped</span>
                  </div>
                )}
                <div className="lb-row between">
                  <span className="t-muted">Target Score</span>
                  <strong className="t-gold">
                    TOEIC LR {completedProfile.targetScore}
                  </strong>
                </div>
                <div className="lb-row between">
                  <span className="t-muted">New User Status</span>
                  <strong className="t-lime">
                    {String(completedProfile.is_new_user)}
                  </strong>
                </div>
              </div>

              <div className="lb-stack-sm">
                <span className="xs-label t-cyan">Persisted Onboarding Payload</span>
                <pre
                  className="lb-json-preview"
                  data-testid="saved-profile-payload"
                >
                  {JSON.stringify(
                    {
                      display_name: completedProfile.displayName,
                      occupation: completedProfile.occupation,
                      daily_study_minutes: completedProfile.dailyStudyMinutes,
                      learning_motivation: completedProfile.learningMotivation,
                      current_level: completedProfile.currentLevel,
                      evaluated_band: completedProfile.evaluatedBand,
                      target_score: completedProfile.targetScore,
                      assessment_skipped: completedProfile.assessmentSkipped,
                      is_new_user: completedProfile.is_new_user,
                      completed_at: completedProfile.completedAt,
                    },
                    null,
                    2,
                  )}
                </pre>
              </div>
            </div>

            <div className="lb-row between wrap">
              <button
                type="button"
                className="cb"
                onClick={handleRestartDemo}
              >
                Restart Onboarding Demo
              </button>
              <span className="t-muted">
                Ready to route to /map once World Map (FG06) is integrated.
              </span>
            </div>
          </section>
        )}
      </main>
    </div>
  );
}
