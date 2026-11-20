# Tasks: FG03 - Learner Onboarding and Diagnostic Assessment
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Input**: Design documents from `src/specs/001-fg03-onboarding-profile/`
**Prerequisites**: [plan.md](plan.md) (required), [spec.md](spec.md) (required), [data-model.md](data-model.md), [quickstart.md](quickstart.md)

**Tests**: Unit and component tests are included to satisfy the project Constitution (Testing and Validation), covering validation of the new Daily Study Time and Learning Motivation fields, distraction-free test execution (Birdie AI disabled), LocalStorage recovery, and the Skip Assessment flow.

**Organization**: Tasks are grouped by user story (`US1`–`US4`) to enable independent implementation and verification. Baseline infrastructure tasks previously completed are marked `[X]`; newly added tasks for **Daily Study Time** and **Learning Motivation** components, validation, and integration are marked `[ ]`.

## Format: `[ID] [P?] [Story] Description`
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Maps to user stories in `spec.md` (`US1`, `US2`, `US3`, `US4`)
- Exact file paths are relative to repository root (`src/frontend/...`, `docs/test/...`)

---

## Phase 1: Setup (Shared Infrastructure)
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Purpose**: Initialize the React + TypeScript + Vite frontend slice aligned with `requirements.txt` and `design-system.md`.

- [X] T001 Initialize Vite + React `19.3.1` + TypeScript `6.0.3` (`strict: true`) + Vitest workspace in `src/frontend/package.json`, `src/frontend/tsconfig.json`, `src/frontend/vite.config.ts`, `src/frontend/index.html`, and `src/frontend/src/vite-env.d.ts`
- [X] T002 [P] Implement Neon Night City shell tokens and cut-corner components (`#07060f`, `#fcee0a`, `#00f0ff`, `#c04dff`, `10px` `clip-path`, zero rounded corners, `24px` Nunito questions/options) in `src/frontend/src/styles/design-system.css`
- [X] T003 [P] Configure React Testing Library + jsdom test bootstrap in `src/frontend/tests/setup.ts`

---

## Phase 2: Foundational (Blocking Prerequisites)
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Purpose**: Core data models, mock option schemas, grading logic, and storage helpers required by all user stories.

- [X] T004 [P] Create 4-question TOEIC mock assessment dataset (2 Listening including `audio_url: null` edge case, 2 Reading) in `src/frontend/src/services/mockData/assessment_mock.json`
- [X] T005 [P] Update TypeScript interfaces in `src/frontend/src/types/onboarding.ts`: Add `DailyStudyMinutes` (`15 | 30 | 45 | 60`), `LearningMotivation` (`'graduation' | 'job_application' | 'career_promotion' | 'self_improvement'`), `DailyStudyOption`, `MotivationOption`, and extend `ProfileDraft` and `UserProfile` with `dailyStudyMinutes` and `learningMotivation`
- [X] T006 [P] Create mock options dataset for study commitments (`15`, `30`, `45`, `60` mins/day) and learning motivations (`graduation`, `job_application`, `career_promotion`, `self_improvement`) in `src/frontend/src/services/mockData/onboardingOptions.json`
- [X] T007 [P] Implement deterministic local score calculation (`0%` -> `< 300`, `100%` -> `650+`, audio skipping, skipped assessment helper) in `src/frontend/src/utils/scoreCalculator.ts`
- [X] T008 [P] Implement LocalStorage persistence helpers (`saveAssessmentProgress`, `loadAssessmentProgress`, `clearAssessmentProgress`, completed profile helpers) in `src/frontend/src/utils/onboardingStorage.ts`
- [X] T009 Implement mock assessment loader and simulated DB save (`is_new_user = false`, console log + LocalStorage) in `src/frontend/src/services/onboardingService.ts`

**Checkpoint**: Foundational schemas and models ready — user story implementation can proceed.

---

## Phase 3: User Story 1 - Initial Profile Setup & Study Preferences (Priority: P1) 🎯 MVP
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Goal**: Learners enter Display Name, Occupation, and select their **Daily Study Time** and **Learning Motivation** with live validation on a dark Neon Night City styled screen before starting the assessment.

**Independent Test**: Load Step 1 (`WelcomeForm`), leave Display Name blank and verify validation error blocks submission; select Daily Study Time chip (e.g., `45 mins`) and Learning Motivation card (e.g., `Job Application`); submit and verify `profileDraft` containing all preferences passes to parent state.

### Implementation for User Story 1

- [X] T010 [P] [US1] Implement Daily Study Time selector component in `src/frontend/src/components/onboarding/WelcomeForm.tsx`: Render selectable chips for `15 mins/day`, `30 mins/day` (default/recommended), `45 mins/day`, and `60+ mins/day` with Neon Night City cut corners (`.choice-chip`), keyboard navigation, and active yellow/cyan highlight
- [X] T011 [P] [US1] Implement Learning Motivation selector component in `src/frontend/src/components/onboarding/WelcomeForm.tsx`: Render selectable option cards/chips for University Graduation, Job Application, Career Promotion, and Self-Improvement with icons, descriptive subtitles, and active state styles
- [X] T012 [US1] Implement form validation logic in `src/frontend/src/components/onboarding/WelcomeForm.tsx`: Validate that Display Name is non-empty (trimmed length >= 1) with accessible error banner (`aria-invalid`, `aria-describedby`), and that valid `dailyStudyMinutes` and `learningMotivation` are selected before allowing progression via "Next" or "Skip Assessment"
- [X] T013 [US1] Update `src/frontend/src/pages/Onboarding.tsx` to initialize and manage `profileDraft` with default preferences (`dailyStudyMinutes: 30`, `learningMotivation: 'graduation'`), passing updated values to subsequent steps

### Tests for User Story 1

- [X] T014 [P] [US1] Add unit & component tests in `src/frontend/tests/components/Onboarding.test.tsx` verifying:
  - Daily Study Time options render and clicking a chip updates selection
  - Learning Motivation options render and clicking updates selection
  - Form validation blocks progression when Display Name is empty and displays error
  - Submitting valid form passes `dailyStudyMinutes` and `learningMotivation` into state and advances to Step 2

**Checkpoint**: User Story 1 is independently functional with full preference selection and validation.

---

## Phase 4: User Story 2 - Diagnostic Assessment & Goal Selection (Priority: P1)
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Goal**: Administer the placement test with Birdie AI strictly disabled, calculate score locally, recommend a Target Score, and display chosen Daily Study Time and Learning Motivation in the Goal Selection review card before simulated DB save (`is_new_user = false`).

**Independent Test**: Complete all 4 mock questions, verify Birdie AI Assistant widget is completely absent/hidden, verify evaluated band appears, confirm Goal Selection displays selected daily study time and motivation in the summary card, and verify final save logs `is_new_user: false` with complete preferences.

### Implementation for User Story 2

- [X] T015 [US2] Implement distraction-free `AssessmentTest` UI in `src/frontend/src/components/assessment/AssessmentTest.tsx`: Reduced test header, listening audio fallback, keyboard shortcuts, and Birdie AI strictly disabled and hidden from DOM (`FR-006`)
- [X] T016 [US2] Update `GoalSelection` UI in `src/frontend/src/components/onboarding/GoalSelection.tsx`: Add a **Study Pact Summary** card displaying the learner's chosen Daily Study Commitment (e.g., `30 mins/day`) and Learning Motivation badge alongside the evaluated level, glowing skill meters, and Target Score chips (`450`–`900`)
- [X] T017 [US2] Update simulated DB persistence in `src/frontend/src/services/onboardingService.ts` and `src/frontend/src/pages/Onboarding.tsx`: Ensure the saved `UserProfile` payload contains `dailyStudyMinutes` and `learningMotivation` alongside `targetScore`, `is_new_user: false`, and `assessmentSkipped`

### Tests for User Story 2

- [X] T018 [P] [US2] Add integration tests in `src/frontend/tests/components/Onboarding.test.tsx` verifying:
  - Birdie AI is strictly absent from DOM during Diagnostic Assessment (`FR-006`)
  - Goal Selection displays chosen `dailyStudyMinutes` and `learningMotivation`
  - Clicking "Confirm Target & Save Profile" persists `dailyStudyMinutes` and `learningMotivation` in `littlebird_fg03_completed_profile` and sets `is_new_user: false`

**Checkpoint**: User Stories 1 and 2 operate end-to-end with study preferences reflected in the final goal pact.

---

## Phase 5: User Story 3 - Abandoned Test Recovery (Priority: P2)
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Goal**: Persist the learner's draft profile (including `dailyStudyMinutes` and `learningMotivation`) alongside question answers to LocalStorage, so mid-test page reloads restore preferences and question position seamlessly.

**Independent Test**: Complete Step 1 with custom daily minutes and motivation, answer Q1 in Step 2, reload page, and verify the app restores directly at Q2 with the profile preferences intact.

- [X] T019 [US3] Update `SavedAssessmentProgress` in `src/frontend/src/utils/onboardingStorage.ts` and `src/frontend/src/pages/Onboarding.tsx`: Ensure `profileDraft` in LocalStorage stores `dailyStudyMinutes` and `learningMotivation`, restoring them upon session recovery
- [X] T020 [P] [US3] Add component recovery test in `src/frontend/tests/components/Onboarding.test.tsx`: Verify mid-test browser reload restores question position, answer state, and custom `dailyStudyMinutes` / `learningMotivation` values

**Checkpoint**: Test progress and profile preferences survive browser refresh.

---

## Phase 6: User Story 4 - Skip Assessment for Absolute Beginners (Alternative Flow) (Priority: P2)
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Goal**: Allow absolute beginners to bypass the placement test via "Skip Assessment", starting at `< 300` tier while carrying forward their selected Daily Study Time and Learning Motivation to Goal Selection.

**Independent Test**: Fill Profile Setup with custom study time and motivation, click "Skip Assessment", confirm modal; verify test is bypassed, LocalStorage test progress is cleared, Goal Selection renders `< 300` with the custom study time and motivation, and confirming saves `assessment_skipped: true` and `is_new_user: false`.

- [X] T021 [US4] Add secondary cyan **"Skip Assessment"** button (`.cb`) and confirmation modals in `WelcomeForm.tsx` and `AssessmentTest.tsx`
- [X] T022 [US4] Update skip handler in `src/frontend/src/pages/Onboarding.tsx` and `src/frontend/src/components/onboarding/GoalSelection.tsx`: Ensure skipping preserves the learner's `dailyStudyMinutes` and `learningMotivation` from `profileDraft` into the `< 300` Goal Selection card and final saved profile
- [X] T023 [P] [US4] Add component integration test in `src/frontend/tests/components/Onboarding.test.tsx`: Verify skipping assessment preserves custom `dailyStudyMinutes` and `learningMotivation` into `< 300` Goal Selection and final saved `UserProfile`

**Checkpoint**: Skip Assessment alternative flow preserves all study preferences and persists correctly.

---

## Phase 7: Polish & Cross-Cutting Verification
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Purpose**: Update manual test documentation and run full build, typecheck, and automated test validations.

- [X] T024 [P] Update manual test scenarios in `docs/test/fg03-onboarding-manual-tests.md`: Add verification steps for Daily Study Time selection, Learning Motivation selection, required validation, Goal Selection display, and persistence (`TC-FG03-01`, `TC-FG03-02`, `TC-FG03-07`, `TC-FG03-08`)
- [X] T025 Run full verification suite (`npm --prefix src/frontend run typecheck`, `npm --prefix src/frontend test`, `npm --prefix src/frontend run build`) and verify quickstart scenarios from `quickstart.md`

---

## Dependencies & Execution Order
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

### Phase Dependencies

- **Setup (Phase 1)**: Complete (`[X]`).
- **Foundational (Phase 2)**: Complete `T005` & `T006` (types and mock options) before advancing to UI implementation.
- **US1 (Phase 3)**: Depends on `T005`–`T006`.
  - `T010` (Daily Study Time UI) and `T011` (Learning Motivation UI) can run in parallel (`[P]`).
  - `T012` (validation) and `T013` (state wiring) depend on `T010` & `T011`.
  - `T014` (tests) verifies `T010`–`T013`.
- **US2 (Phase 4)**: Depends on Phase 3 (`T016` -> `T017` -> `T018`).
- **US3 (Phase 5)**: Depends on Phase 4 (`T019` -> `T020`).
- **US4 (Phase 6)**: Depends on Phases 3 & 4 (`T022` -> `T023`).
- **Polish (Phase 7)**: Runs after all implementation tasks (`T024` -> `T025`).

### Parallel Execution Opportunities

```bash
# Foundational: Types and Mock options in parallel
Task T005: "Update TypeScript models in src/frontend/src/types/onboarding.ts"
Task T006: "Create mock options in src/frontend/src/services/mockData/onboardingOptions.json"

# User Story 1 UI components in parallel
Task T010: "Implement Daily Study Time selector in WelcomeForm.tsx"
Task T011: "Implement Learning Motivation selector in WelcomeForm.tsx"

# Verification in parallel
Task T024: "Update manual test cases in docs/test/fg03-onboarding-manual-tests.md"
Task T025: "Run typecheck, vitest, and build in src/frontend"
```

---

## Implementation Strategy
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

1. **Foundational (T005–T006)**: Establish `DailyStudyMinutes` and `LearningMotivation` types and mock options dataset.
2. **User Story 1 UI & Validation (T010–T014)**: Deliver and test the study time chips, motivation cards, and validation rules in `WelcomeForm.tsx`.
3. **Goal Setting & Persistence (T016–T018)**: Integrate preferences into `GoalSelection.tsx` and `onboardingService.ts`.
4. **Recovery & Skip Flow Sync (T019–T023)**: Guarantee LocalStorage recovery and Skip Assessment retain preferences.
5. **Quality Gate (T024–T025)**: Verify full test suite passes with zero type errors and update manual QA test cases.


---

## Phase 8: Convergence
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Purpose**: Address gaps identified by `/speckit-converge` between current code implementation and updated feature requirements for Daily Study Commitment and Learning Motivation.

- [X] T026 Implement Daily Study Commitment selection UI (`15 mins/day`, `30 mins/day`, `45 mins/day`, `60+ mins/day`) in `src/frontend/src/components/onboarding/WelcomeForm.tsx` per `FR-002` (`missing`)
- [X] T027 Implement Learning Motivation selection UI (`University Graduation`, `Job Application`, `Career Promotion`, `Self-Improvement`) in `src/frontend/src/components/onboarding/WelcomeForm.tsx` per `FR-003` (`missing`)
- [X] T028 Update `GoalSelection` UI in `src/frontend/src/components/onboarding/GoalSelection.tsx` to display Study Pact Summary card with Daily Study Commitment and Learning Motivation per `FR-008` (`missing`)
- [X] T029 Persist Daily Study Commitment and Learning Motivation in `UserProfile` (`is_new_user = false`) via `src/frontend/src/services/onboardingService.ts` per `FR-009` (`missing`)
- [X] T030 Define `DailyStudyMinutes` and `LearningMotivation` interfaces in `src/frontend/src/types/onboarding.ts` and add options dataset in `src/frontend/src/services/mockData/onboardingOptions.json` per `plan: data-model` (`missing`)
- [X] T031 Preserve Daily Study Commitment and Learning Motivation in LocalStorage recovery (`onboardingStorage.ts`) per `US3/AC1` (`missing`)
- [X] T032 Carry forward Daily Study Commitment and Learning Motivation through Skip Assessment flow to `< 300` Goal Selection in `src/frontend/src/pages/Onboarding.tsx` per `US4/AC2` (`missing`)
- [X] T033 Add automated component and integration tests covering Daily Study Commitment and Learning Motivation in `src/frontend/tests/components/Onboarding.test.tsx` per `SC-002` & `Constitution: Testing and Validation` (`missing`)
