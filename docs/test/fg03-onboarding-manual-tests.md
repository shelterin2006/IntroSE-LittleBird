# Manual Test Cases: FG03 — Learner Onboarding & Diagnostic Assessment

## 1. Overview

Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

This document provides step-by-step manual verification procedures for **FG03 (Learner Onboarding and Diagnostic Assessment)** before backend API integration, including validation of Daily Study Commitment (`dailyStudyMinutes`), Learning Motivation (`learningMotivation`), distraction-free diagnostic test, LocalStorage recovery, and the Skip Assessment flow.

### Environment Setup

1. Ensure Node.js `24.22.x` is installed.
2. Start the frontend development server:

   ```bash
   cd src/frontend
   npm install
   npm run dev
   ```

3. Open the local URL shown by Vite (default `http://localhost:5173`) in Chrome, Edge, Firefox, or Safari at `1280 x 800` viewport.
4. Open Browser DevTools (`Console` and `Application -> Local Storage`).

---

## 2. Test Cases

Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

| Case ID | Scenario | Steps | Expected Result |
| --- | --- | --- | --- |
| TC-FG03-01 | Profile validation blocks empty Display Name & verifies defaults (US1, FR-001) | 1. Load `/`. 2. Verify Daily Study Commitment defaults to `30 mins/day` and Learning Motivation defaults to `University Graduation`. 3. Leave Display Name empty. 4. Click **Next**. | Red error message with `x` mark appears below Display Name; focus returns to input; user stays on Step 1; study preference selections remain intact. |
| TC-FG03-02 | Valid Profile Setup with Study Commitment & Motivation (US1, FR-001, FR-002, FR-003) | 1. Enter Vietnamese Display Name (e.g., `Nguyễn Minh Anh`) and select/type Occupation. 2. Select Daily Study Commitment chip `45 mins/day`. 3. Select Learning Motivation card `Job Application`. 4. Verify preview card in right-side aside reflects both choices. 5. Inspect UI tokens (`#07060f` background, `#fcee0a` primary button with `10px` cut corners, zero rounded corners). 6. Click **Next**. | Profile draft with `dailyStudyMinutes: 45` and `learningMotivation: 'job_application'` is saved; app transitions to the distraction-free Diagnostic Assessment screen. |
| TC-FG03-03 | Distraction-free test & Birdie AI disabled (US2, FR-004, FR-006) | 1. Inspect the Assessment screen top bar and workspace. | Only reduced test header (`City Gate / NEXUS Intake Scan`, part pill, `Q 1 / 4`, `Esc · Exit`) is shown. Birdie AI assistant widget, helper trigger, hub nav, XP, streak, and hearts are strictly absent from the DOM. |
| TC-FG03-04 | Missing audio fallback & Skip (Edge Case) | 1. Advance to Q2 (`Part 3 · Short Conversations` with `audio_url: null`). 2. Observe audio area. 3. Click **Skip question**. | `"Audio unavailable"` banner with `x` mark appears; clicking **Skip question** advances to Q3 without blocking the test. |
| TC-FG03-05 | Abandoned test recovery via LocalStorage preserving preferences (US3, FR-005) | 1. Answer Q1 and click **Next** so Q2 is visible. 2. In DevTools LocalStorage, inspect key `littlebird_fg03_assessment_progress`: verify `currentQuestionIndex: 1`, `dailyStudyMinutes: 45`, and `learningMotivation: 'job_application'`. 3. Refresh the browser page (`F5`). | Application immediately restores the ongoing Assessment at Question 2 of 4, displays the recovery notice banner, and retains the learner's profile preferences. |
| TC-FG03-06 | Keyboard navigation & Exit confirmation (Design System 4.4) | 1. Press `A`–`D` or `↑`/`↓` on a question. 2. Press `Esc`. 3. Click **Stay in test**. | Option highlights with yellow border, `▶` cursor, and yellow key badge; `Esc` opens Quit confirmation dialog explaining progress is saved locally. |
| TC-FG03-07 | Local score calculation, Study Pact display & Goal confirmation (US2, FR-005, FR-008, FR-009) | 1. Finish all 4 questions (test both 0% all-wrong and 100% all-correct runs). 2. Verify evaluated band (`< 300` for 0%, `650+` for 100%) and recommended Target Score chip (`★`). 3. Verify the **Study Pact Summary** card prominently displays the chosen Daily Study Commitment (`45 mins/day`) and Learning Motivation badge (`Job Application`). 4. Select target score `750` and click **Confirm Target & Save Profile**. | Target Score UI renders cleanly; Console logs `[FG03 Mock DB Save]` containing `dailyStudyMinutes: 45`, `learningMotivation: 'job_application'`, `targetScore: 750`, and `is_new_user: false`; `littlebird_fg03_completed_profile` is saved in LocalStorage; in-progress draft is cleared. |
| TC-FG03-08 | Skip Assessment preserving Study Commitment & Motivation (US4, FR-007, FR-008, SC-004) | 1. Load `/`. 2. Enter Display Name and Occupation. 3. Select `60+ mins/day` and `Career Promotion`. 4. Click secondary cyan **"Skip Assessment"** button. 5. In confirmation modal, click **Cancel** to verify accidental skip prevention. 6. Click **"Skip Assessment"** again and click **Confirm Skip**. 7. Verify Goal Selection displays `< 300` band, `"Assessment Skipped"` pill, recommended `450` target, and the Study Pact Summary card displaying `60+ mins/day` and `Career Promotion`. 8. Click **Confirm Target & Save Profile**. | Diagnostic scan is bypassed in under 1 minute; Goal Selection assigns `< 300` (`Lv 1 · New Arrival`); final payload and LocalStorage store `assessment_skipped: true`, `is_new_user: false`, `dailyStudyMinutes: 60`, and `learningMotivation: 'career_promotion'`. |
| TC-FG03-09 | Mid-test Skip Assessment & LocalStorage cleanup (US4, FR-007) | 1. Enter assessment and advance to Q2. 2. Verify `littlebird_fg03_assessment_progress` exists in LocalStorage. 3. Click secondary cyan **"Skip Assessment"** button. 4. In confirmation modal, verify **Stay in test** leaves learner on Q2. 5. Re-open modal and click **Confirm Skip**. 6. Inspect LocalStorage and refresh browser. | In-progress assessment state is cleared from LocalStorage (`null`); learner transitions to `< 300` Goal Selection; browser reload does not trap learner in Q2. |
| TC-FG03-10 | Full Option Grid & Keyboard/A11y verification (US1, FR-002, FR-003) | 1. On Step 1, click through each Daily Study Commitment chip (`15 mins/day`, `30 mins/day`, `45 mins/day`, `60+ mins/day`). 2. Click through each Learning Motivation card (`University Graduation`, `Job Application`, `Career Promotion`, `Self-Improvement`). 3. Tab through using keyboard `Tab` and `Space`/`Enter`. | Each option toggles active state styling (`#fcee0a` border/accent, cyan glow, cut corners); preview updates instantly; `aria-pressed` / keyboard focus indicators are visible. |
