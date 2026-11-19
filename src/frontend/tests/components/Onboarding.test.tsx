import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Onboarding } from '../../src/pages/Onboarding';
import {
  ASSESSMENT_PROGRESS_STORAGE_KEY,
  COMPLETED_PROFILE_STORAGE_KEY,
} from '../../src/utils/onboardingStorage';

describe('Onboarding flow (FG03)', () => {
  beforeEach(() => {
    window.localStorage.clear();
    vi.stubGlobal('fetch', vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      const request = JSON.parse(String(init?.body ?? '{}')) as Record<string, unknown>;
      return {
        ok: true,
        status: 200,
        json: async () => ({
          data: {
            ...request,
            isNewUser: false,
            completedAt: '2026-11-19T00:00:00Z',
          },
        }),
      } as Response;
    }));
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('blocks progression when Display Name is empty and shows a validation alert (US1)', async () => {
    const user = userEvent.setup();
    render(<Onboarding />);

    await user.click(screen.getByRole('button', { name: /^next$/i }));

    expect(screen.getByRole('alert')).toHaveTextContent(
      /display name is required/i,
    );
    expect(
      screen.queryByTestId('assessment-test-screen'),
    ).not.toBeInTheDocument();
  });

  it('allows selecting Daily Study Commitment and Learning Motivation with active styles and preview (FR-002, FR-003, US1)', async () => {
    const user = userEvent.setup();
    render(<Onboarding />);

    // Default study commitment is 30 mins/day (Recommended)
    const chip30 = screen.getByRole('radio', { name: /30 mins\/day/i });
    expect(chip30).toHaveAttribute('aria-checked', 'true');

    // Default learning motivation is University Graduation
    const cardGrad = screen.getByRole('radio', { name: /university graduation/i });
    expect(cardGrad).toHaveAttribute('aria-checked', 'true');

    // Select 45 mins/day
    const chip45 = screen.getByRole('radio', { name: /45 mins\/day/i });
    await user.click(chip45);
    expect(chip45).toHaveAttribute('aria-checked', 'true');
    expect(chip30).toHaveAttribute('aria-checked', 'false');

    // Select Job Application
    const cardJob = screen.getByRole('radio', { name: /job application/i });
    await user.click(cardJob);
    expect(cardJob).toHaveAttribute('aria-checked', 'true');
    expect(cardGrad).toHaveAttribute('aria-checked', 'false');

    // New Arrival Preview card reflects selections
    expect(screen.getAllByText('45 mins/day').length).toBeGreaterThanOrEqual(2);
    expect(screen.getAllByText('Job Application').length).toBeGreaterThanOrEqual(2);
  });

  it('completes Profile -> Assessment -> Goal -> Simulated DB Save with is_new_user=false (US1, US2, FR-004, FR-006, FR-008, FR-009)', async () => {
    const user = userEvent.setup();
    const consoleInfoSpy = vi
      .spyOn(console, 'info')
      .mockImplementation(() => undefined);

    render(<Onboarding />);

    // Step 1: Profile Setup with custom Study Commitment and Motivation
    await user.type(screen.getByLabelText(/display name/i), 'Nguyễn Minh Anh');
    await user.type(screen.getByLabelText(/^occupation$/i), 'University Student');
    await user.click(screen.getByRole('radio', { name: /45 mins\/day/i }));
    await user.click(screen.getByRole('radio', { name: /job application/i }));
    await user.click(screen.getByRole('button', { name: /^next$/i }));

    // Step 2: Distraction-free Assessment Test (4 mock questions)
    expect(screen.getByTestId('assessment-test-screen')).toBeInTheDocument();
    // FR-006: Birdie AI widget must not be offered during the test
    expect(
      screen.queryByRole('button', { name: /ask birdie/i }),
    ).not.toBeInTheDocument();

    // Q1 (Listening) -> select B (correct)
    expect(
      screen.getByRole('heading', { name: /^question 1$/i }),
    ).toBeInTheDocument();
    await user.click(
      screen.getByRole('radio', { name: /at ten thirty tomorrow morning/i }),
    );
    await user.click(screen.getByRole('button', { name: /^next$/i }));

    // Q2 (Listening with missing audio_url) -> verify fallback & skip without blocking
    expect(
      screen.getByTestId('audio-unavailable-fallback'),
    ).toHaveTextContent(/audio unavailable/i);
    await user.click(screen.getByRole('button', { name: /skip question/i }));

    // Q3 (Reading) -> select A (correct)
    expect(
      screen.getByRole('heading', { name: /^question 3$/i }),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('radio', { name: /^a\s*by$/i }));
    await user.click(screen.getByRole('button', { name: /^next$/i }));

    // Q4 (Reading) -> select B (incorrect) -> 2/4 = 50% -> 400-500 band, recommends 650
    expect(
      screen.getByRole('heading', { name: /^question 4$/i }),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('radio', { name: /completely/i }));
    await user.click(
      screen.getByRole('button', { name: /finish assessment/i }),
    );

    // Step 3: Goal Selection
    expect(
      screen.getByRole('heading', { name: /confirm target score/i }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: '400–500' }),
    ).toBeInTheDocument();

    // Study Pact Summary displays chosen commitment and motivation
    expect(screen.getByLabelText(/study pact summary/i)).toHaveTextContent('45 mins/day');
    expect(screen.getByLabelText(/study pact summary/i)).toHaveTextContent('Job Application');

    const recommendedChip = screen.getByRole('radio', { name: /650/i });
    expect(recommendedChip).toHaveAttribute('aria-checked', 'true');

    // Change target score to 750 and confirm
    await user.click(screen.getByRole('radio', { name: /750/i }));
    await user.click(
      screen.getByRole('button', { name: /confirm target & save profile/i }),
    );

    // Completed state & simulated DB save verification
    expect(
      await screen.findByRole('heading', { name: /welcome to night city, nguyễn minh anh/i }),
    ).toBeInTheDocument();
    expect(screen.getByTestId('saved-profile-payload')).toHaveTextContent(
      '"is_new_user": false',
    );
    expect(screen.getByTestId('saved-profile-payload')).toHaveTextContent(
      '"target_score": 750',
    );
    expect(screen.getByTestId('saved-profile-payload')).toHaveTextContent(
      '"daily_study_minutes": 45',
    );
    expect(screen.getByTestId('saved-profile-payload')).toHaveTextContent(
      '"learning_motivation": "job_application"',
    );
    expect(consoleInfoSpy).toHaveBeenCalledWith(
      expect.stringContaining('[FG03 Backend Save]'),
      expect.objectContaining({
        displayName: 'Nguyễn Minh Anh',
        occupation: 'University Student',
        dailyStudyMinutes: 45,
        learningMotivation: 'job_application',
        targetScore: 750,
        is_new_user: false,
      }),
    );

    const savedProfile = window.localStorage.getItem(
      COMPLETED_PROFILE_STORAGE_KEY,
    );
    expect(savedProfile).not.toBeNull();
    const parsed = JSON.parse(savedProfile ?? '{}');
    expect(parsed.is_new_user).toBe(false);
    expect(parsed.dailyStudyMinutes).toBe(45);
    expect(parsed.learningMotivation).toBe('job_application');
    expect(
      window.localStorage.getItem(ASSESSMENT_PROGRESS_STORAGE_KEY),
    ).toBeNull();
  });

  it('saves current question index and preferences to LocalStorage and resumes on reload (US3)', async () => {
    const user = userEvent.setup();
    const { unmount } = render(<Onboarding />);

    await user.type(screen.getByLabelText(/display name/i), 'Dung');
    await user.click(screen.getByRole('radio', { name: /60\+ mins\/day/i }));
    await user.click(screen.getByRole('radio', { name: /career promotion/i }));
    await user.click(screen.getByRole('button', { name: /^next$/i }));

    // Answer Q1 and advance to Q2 (index 1)
    await user.click(
      screen.getByRole('radio', { name: /at ten thirty tomorrow morning/i }),
    );
    await user.click(screen.getByRole('button', { name: /^next$/i }));
    expect(
      screen.getByRole('heading', { name: /^question 2$/i }),
    ).toBeInTheDocument();

    const storedRaw = window.localStorage.getItem(
      ASSESSMENT_PROGRESS_STORAGE_KEY,
    );
    expect(storedRaw).not.toBeNull();
    const parsedStored = JSON.parse(storedRaw ?? '{}');
    expect(parsedStored.currentQuestionIndex).toBe(1);
    expect(parsedStored.profileDraft.dailyStudyMinutes).toBe(60);
    expect(parsedStored.profileDraft.learningMotivation).toBe('career_promotion');

    // Simulate closing/reloading browser
    unmount();
    render(<Onboarding />);

    // Must immediately resume at Question 2 without returning to Profile Setup
    expect(screen.getByTestId('assessment-test-screen')).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: /^question 2$/i }),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/resumed at/i),
    ).toBeInTheDocument();
  });

  it('supports keyboard selection (A-D) and Esc quit confirmation during the assessment', async () => {
    const user = userEvent.setup();
    render(<Onboarding />);

    await user.type(screen.getByLabelText(/display name/i), 'Lê Ngọc');
    await user.click(screen.getByRole('button', { name: /^next$/i }));

    await user.keyboard('b');
    expect(
      screen.getByRole('radio', { name: /at ten thirty tomorrow morning/i }),
    ).toHaveAttribute('aria-checked', 'true');

    await user.keyboard('{Escape}');
    expect(
      screen.getByRole('dialog', { name: /pause your placement test/i }),
    ).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /stay in test/i }));
    expect(
      screen.queryByRole('dialog', { name: /pause your placement test/i }),
    ).not.toBeInTheDocument();
  });

  it('blocks Skip Assessment when Display Name is empty with a validation alert (US4)', async () => {
    const user = userEvent.setup();
    render(<Onboarding />);

    await user.click(
      screen.getByRole('button', { name: /skip assessment/i }),
    );

    expect(screen.getByRole('alert')).toHaveTextContent(
      /display name is required/i,
    );
    expect(
      screen.queryByRole('dialog'),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: /confirm target score/i }),
    ).not.toBeInTheDocument();
  });

  it('handles cancel vs confirm Skip Assessment from Profile Setup and preserves study preferences (US4, FR-007, SC-004)', async () => {
    const user = userEvent.setup();
    const consoleInfoSpy = vi
      .spyOn(console, 'info')
      .mockImplementation(() => undefined);

    render(<Onboarding />);

    await user.type(screen.getByLabelText(/display name/i), 'Trần Bình');
    await user.type(screen.getByLabelText(/^occupation$/i), 'Job Seeker');
    await user.click(screen.getByRole('radio', { name: /15 mins\/day/i }));
    await user.click(screen.getByRole('radio', { name: /self-improvement/i }));

    // Click Skip Assessment -> opens confirmation modal
    await user.click(
      screen.getByRole('button', { name: /skip assessment/i }),
    );

    expect(
      screen.getByRole('dialog', { name: /start at beginner tier/i }),
    ).toBeInTheDocument();

    // Cancel skip -> modal closes and stays on Profile Setup
    await user.click(screen.getByRole('button', { name: /^cancel$/i }));
    expect(
      screen.queryByRole('dialog', { name: /start at beginner tier/i }),
    ).not.toBeInTheDocument();
    expect(screen.getByLabelText(/display name/i)).toHaveValue('Trần Bình');

    // Re-click Skip Assessment and Confirm
    await user.click(
      screen.getByRole('button', { name: /skip assessment/i }),
    );
    await user.click(
      screen.getByRole('button', { name: /confirm skip/i }),
    );

    // Bypasses test and enters Goal Selection directly at < 300 tier
    expect(
      screen.queryByTestId('assessment-test-screen'),
    ).not.toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: /confirm target score/i }),
    ).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: '< 300' })).toBeInTheDocument();
    expect(screen.getByText(/assessment skipped/i)).toBeInTheDocument();

    // Verify Pact Summary displays 15 mins/day and Self-Improvement
    expect(screen.getByLabelText(/study pact summary/i)).toHaveTextContent('15 mins/day');
    expect(screen.getByLabelText(/study pact summary/i)).toHaveTextContent('Self-Improvement');

    // Recommended entry-level target is 450
    const chip450 = screen.getByRole('radio', { name: /450/i });
    expect(chip450).toHaveAttribute('aria-checked', 'true');

    // Confirm Goal and complete onboarding
    await user.click(
      screen.getByRole('button', { name: /confirm target & save profile/i }),
    );

    expect(
      await screen.findByRole('heading', { name: /welcome to night city, trần bình/i }),
    ).toBeInTheDocument();

    const payload = screen.getByTestId('saved-profile-payload');
    expect(payload).toHaveTextContent('"is_new_user": false');
    expect(payload).toHaveTextContent('"assessment_skipped": true');
    expect(payload).toHaveTextContent('"target_score": 450');
    expect(payload).toHaveTextContent('"daily_study_minutes": 15');
    expect(payload).toHaveTextContent('"learning_motivation": "self_improvement"');

    expect(consoleInfoSpy).toHaveBeenCalledWith(
      expect.stringContaining('[FG03 Backend Save]'),
      expect.objectContaining({
        displayName: 'Trần Bình',
        occupation: 'Job Seeker',
        dailyStudyMinutes: 15,
        learningMotivation: 'self_improvement',
        targetScore: 450,
        assessmentSkipped: true,
        is_new_user: false,
      }),
    );

    const savedProfile = window.localStorage.getItem(
      COMPLETED_PROFILE_STORAGE_KEY,
    );
    expect(savedProfile).not.toBeNull();
    const parsed = JSON.parse(savedProfile ?? '{}');
    expect(parsed.is_new_user).toBe(false);
    expect(parsed.assessmentSkipped).toBe(true);
    expect(parsed.dailyStudyMinutes).toBe(15);
    expect(parsed.learningMotivation).toBe('self_improvement');
    expect(
      window.localStorage.getItem(ASSESSMENT_PROGRESS_STORAGE_KEY),
    ).toBeNull();
  });

  it('allows mid-test Skip Assessment and clears LocalStorage progress so reload does not re-open test (US4, FR-007)', async () => {
    const user = userEvent.setup();
    const { unmount } = render(<Onboarding />);

    await user.type(screen.getByLabelText(/display name/i), 'Hoàng Long');
    await user.click(screen.getByRole('button', { name: /^next$/i }));

    // Answer Q1 to establish in-progress state and advance to Q2
    await user.click(
      screen.getByRole('radio', { name: /at ten thirty tomorrow morning/i }),
    );
    await user.click(screen.getByRole('button', { name: /^next$/i }));
    expect(
      screen.getByRole('heading', { name: /^question 2$/i }),
    ).toBeInTheDocument();

    const storedProgress = window.localStorage.getItem(
      ASSESSMENT_PROGRESS_STORAGE_KEY,
    );
    expect(storedProgress).not.toBeNull();
    expect(JSON.parse(storedProgress ?? '{}').currentQuestionIndex).toBe(1);

    // Click secondary Skip Assessment from within the active test
    await user.click(
      screen.getByRole('button', { name: /skip assessment/i }),
    );

    expect(
      screen.getByRole('dialog', { name: /bypass diagnostic test/i }),
    ).toBeInTheDocument();

    // Verify accidental click cancel
    await user.click(screen.getByRole('button', { name: /stay in test/i }));
    expect(
      screen.queryByRole('dialog', { name: /bypass diagnostic test/i }),
    ).not.toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: /^question 2$/i }),
    ).toBeInTheDocument();

    // Open again and confirm skip
    await user.click(
      screen.getByRole('button', { name: /skip assessment/i }),
    );
    await user.click(
      screen.getByRole('button', { name: /confirm skip/i }),
    );

    // Transited directly to Goal Selection with < 300 tier
    expect(
      screen.getByRole('heading', { name: /confirm target score/i }),
    ).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: '< 300' })).toBeInTheDocument();
    expect(screen.getByText(/assessment skipped/i)).toBeInTheDocument();

    // Confirm LocalStorage in-progress recovery is wiped
    expect(
      window.localStorage.getItem(ASSESSMENT_PROGRESS_STORAGE_KEY),
    ).toBeNull();

    // Simulate closing/reloading the browser
    unmount();
    render(<Onboarding />);

    // Since in-progress test was cleared, learner is NOT trapped in Question 2 of the diagnostic test
    expect(
      screen.queryByTestId('assessment-test-screen'),
    ).not.toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: /create your new arrival/i }),
    ).toBeInTheDocument();
  });
});
