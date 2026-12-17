---
description: "Task list for TASK-93 Interactive User Tutorial"
---

# Tasks: Interactive User Tutorial (TASK-93)

**Input**: Design documents from `src/specs/011-user-tutorial/`  
**Prerequisites**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `quickstart.md`  
**Tests**: Mandatory companion unit tests per Constitution Core Principle II (Strict TDD for domain rules, component/integration tests for UI and shell wiring).

## Phase 1: Foundational Business Logic (US1, US3)

- [x] **T001** [US1][US3] Implement pure tutorial domain logic (`TUTORIAL_STEPS`, step navigation clamping, `shouldAutoOpenTutorial` role/route eligibility, per-user `localStorage` read/write with safe fallbacks) in `src/client/features/tutorial/tutorial-state.ts` with companion unit tests in `src/client/features/tutorial/tutorial-state.test.ts`.
  - **Verification**: `npm --prefix src/client test -- features/tutorial/tutorial-state.test.ts`

## Phase 2: Interactive Walkthrough Modal UI (US1, US2)

- [x] **T002** [US1][US2] Build native `<dialog>` walkthrough component and cyberpunk styles in `src/client/features/tutorial/UserTutorialDialog.tsx` and `src/client/features/tutorial/UserTutorialDialog.module.css` (5 steps, `Next`/`Back`/`Skip`/`Finish`, clickable step dots, `ArrowLeft`/`ArrowRight`/`Escape`, backdrop click dismissal, quick-jump CTA) with companion component tests in `src/client/features/tutorial/UserTutorialDialog.test.tsx`.
  - **Verification**: `npm --prefix src/client test -- features/tutorial/UserTutorialDialog.test.tsx`

## Phase 3: AppShell Integration & Role/Route Guards (US1, US2, US3)

- [ ] **T003** [US1][US2][US3] Integrate learner-only `Tutorial` trigger button, first-visit auto-open (`shouldAutoOpenTutorial`), and replay wiring into `src/client/features/shell/AppShell.tsx` with companion integration tests in `src/client/features/shell/AppShell.test.tsx` (verifying auto-open once per learner, replay button, onboarding exclusion, and admin exclusion).
  - **Verification**: `npm --prefix src/client test -- features/shell/AppShell.test.tsx`

## Phase 4: Full Verification & Polish

- [ ] **T004** Run full client verification (`npm --prefix src/client run typecheck`, `npm --prefix src/client test`, `npm --prefix src/client run build`) and confirm zero regressions across all existing suites.

## Dependencies & Execution Order

- `T001` → `T002` → `T003` → `T004`
- Each task is committed atomically upon completion with passing tests.
