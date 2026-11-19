# Quickstart Validation Guide: FG03 - Learner Onboarding & Diagnostic Assessment
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

## Prerequisites
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

- Node.js `24.22.x` (verified with `node -v`)
- npm `11.x`

## Install & Run Locally
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

```bash
npm --prefix src/frontend install
npm --prefix src/frontend run dev
```

Open the local URL printed by Vite (default `http://localhost:5173`) in a desktop browser (`1280 x 800` viewport).

## Automated Validation Commands
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

```bash
npm --prefix src/frontend run typecheck
npm --prefix src/frontend test
npm --prefix src/frontend run build
```

Expected result:
- TypeScript strict typecheck exits with `0` errors.
- Vitest + React Testing Library passes all unit and component tests (grading bounds, Daily Study Time & Learning Motivation validation, recovery, keyboard controls, and Skip Assessment alternative flow).
- Vite production build generates `src/frontend/dist/`.

## End-to-End Verification Scenarios
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

1. **Primary Flow (US1 + US2)**:
   - Leave Display Name blank and click **Next** -> verify blocked with `x` red validation error.
   - Enter Display Name & Occupation.
   - Select **Daily Study Time** (e.g., `30 mins/day` or `45 mins/day`) and **Learning Motivation** (e.g., `Job Application`).
   - Click **Next** -> complete 4 placement test questions (2 Listening with audio fallback skip on Q2, 2 Reading; verify Birdie AI widget is strictly disabled/hidden).
   - Verify evaluated proficiency band, recommended Target Score chip, and **Study Pact Summary** card displaying selected daily minutes and motivation.
   - Click **Confirm Target & Save Profile** -> inspect `[FG03 Mock DB Save]` console output with `is_new_user: false`, `dailyStudyMinutes`, and `learningMotivation`.
2. **Recovery Flow (US3)**:
   - Fill Step 1 preferences, enter assessment, advance to Q2.
   - Verify `littlebird_fg03_assessment_progress` in LocalStorage contains question index and `profileDraft` (`dailyStudyMinutes`, `learningMotivation`).
   - Refresh browser (`F5`), confirm immediate resume at Q2 with preferences intact.
3. **Skip Assessment Alternative Flow (US4)**:
   - From Profile Setup (after entering Display Name, study time, and motivation) OR mid-test on Assessment, click secondary cyan **"Skip Assessment"** button.
   - Verify confirmation modal appears; canceling keeps learner in current view.
   - Confirming clears `littlebird_fg03_assessment_progress` from LocalStorage, bypasses remaining questions, displays `< 300` (`Assessment Skipped`) on Goal Selection with recommended target `450`, displays chosen study time and motivation, and saves `assessment_skipped: true` and `is_new_user: false`.

See `docs/test/fg03-onboarding-manual-tests.md` for full step-by-step manual QA cases.
