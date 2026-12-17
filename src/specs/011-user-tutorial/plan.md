# Implementation Plan: Interactive User Tutorial (TASK-93)

**Branch**: `feat/task-93-user-tutorial` | **Date**: 2026-12-17 | **Spec**: [spec.md](spec.md)  
**Jira Task**: `TASK-93` (`S5 | P0 | UI | Add tutorial for user`) | **Owner**: `htphuc2413`

## Summary

Add a 5-step interactive cyberpunk tutorial modal (`UserTutorialDialog`) mounted inside `AppShell` for authenticated `learner` accounts. New learners see the walkthrough automatically once per account on eligible learner routes (never on `/learn/onboarding`, active attempts, or `/admin/*`), and any learner can replay it anytime via a `Tutorial` button in the navigation header. All tutorial rules (step clamping, eligibility, per-user storage persistence) live in a pure TypeScript module (`tutorial-state.ts`) with mandatory companion Vitest unit tests.

## Technical Context

- **Language / Stack**: TypeScript `6.0.3` (`strict: true`), React `19.3.1`, React Router `8.5.1`, Vite `8.4.4` (aligned with `requirements.txt` and `src/client/package.json`)
- **Primary Dependencies**: Existing `src/client` dependencies only (zero new packages). Reuses `PixelIcon` / `CharacterPortrait` from `src/client/features/world/art/PixelCanvas.tsx` and `isDialogBackdropClick` from `src/client/shared/dialog-backdrop.ts`.
- **Storage**: Browser `localStorage` under versioned per-user key `littlebird.tutorial.v1.<userId>` storing `"completed"` or `"dismissed"` only.
- **Testing**: Vitest `5.1.1` + `@testing-library/react` (`npm --prefix src/client test`, `npm --prefix src/client run typecheck`, `npm --prefix src/client run build`).
- **Target Platform**: Desktop browsers (`1024px`–`1280px` primary, responsive down to mobile).
- **Backend / DB Changes**: None (pure frontend UI + client-side state).

## Constitution Check

1. **Scope and ownership**: Satisfied — linked to `TASK-93` (`htphuc2413`), scoped to learner UI walkthrough with testable acceptance scenarios in `spec.md`.
2. **Technical decisions**: Satisfied — follows `requirements.txt` stack (React 19.3.1, TypeScript 6.0.3 strict, Vite); adds zero dependencies.
3. **Structure and documentation**: Satisfied — Spec Kit artifacts live under `src/specs/011-user-tutorial/`; implementation lives under `src/client/features/tutorial/` and `src/client/features/shell/`.
4. **Validation**: Satisfied — companion unit tests required and mapped for every new business-logic and UI module (`tutorial-state.test.ts`, `UserTutorialDialog.test.tsx`, `AppShell.test.tsx`), verified with `tsc --noEmit`, Vitest, and `vite build`.
5. **Security and AI accountability**: Satisfied — role boundary (`learner` only), assessment integrity (never auto-opens on `/learn/onboarding` or active attempt routes), data minimization (opaque `user.id` key + status string only, no PII/secrets).
6. **Delivery and review**: Satisfied — task branch `feat/task-93-user-tutorial` branched from `staging`; small per-task Conventional Commits; PR targets `staging`.
7. **Product quality**: Satisfied — keyboard-accessible native `<dialog>` (`Escape`, `ArrowLeft`/`ArrowRight`, visible focus rings, backdrop click dismissal), zero horizontal overflow, responsive layout.

*Post-Design Re-Check*: All 7 checks remain satisfied; no complexity exceptions required.

## Project Structure

```text
src/specs/011-user-tutorial/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── tasks.md
└── checklists/
    └── requirements.md

src/client/features/tutorial/
├── tutorial-state.ts            # Pure step definitions, navigation math, eligibility & storage rules
├── tutorial-state.test.ts       # Companion unit tests for all business rules & edge cases
├── UserTutorialDialog.tsx       # Native <dialog> interactive 5-step walkthrough UI
├── UserTutorialDialog.module.css # Cyberpunk modal styling
└── UserTutorialDialog.test.tsx  # Companion component & accessibility tests

src/client/features/shell/
├── AppShell.tsx                 # Learner-only Tutorial header trigger + auto-open mount
└── AppShell.test.tsx            # Companion integration tests (auto-open, replay, admin exclusion)
```
