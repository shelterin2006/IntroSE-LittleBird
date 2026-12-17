# Research & Technical Decisions: Interactive User Tutorial (TASK-93)

## Decision 1: Mount Point (`AppShell` vs `WorldMap`)
- **Choice**: Mount `UserTutorialDialog` and the `Tutorial` trigger button in `AppShell.tsx` (restricted to `user?.role === "learner"`).
- **Rationale**:
  - `AppShell` wraps all learner hub pages (`/learn/map`, `/learn/sectors/:part`, `/learn/diagnosis`, `/learn/tower`, `/learn/profile`, `/vocabulary`, `/learn/mock-exams`) while active exam routes (`/learn/attempts/:attemptId`, `/learn/mock-exams/attempts/:attemptId`) live outside `AppShell`.
  - Mounting in `AppShell` gives learners 1-click access to replay the tutorial from any hub page without duplicating trigger wiring across pages.
  - Auto-open eligibility explicitly excludes `/learn/onboarding` and any `/attempts/` path via `shouldAutoOpenTutorial()`.

## Decision 2: Modal Implementation (`<dialog>` + `isDialogBackdropClick`)
- **Choice**: Reuse the native HTML `<dialog>` pattern and `src/client/shared/dialog-backdrop.ts` already used by `WorldMap`, `AdminUsersPage`, `ImageZoomDialog`, and `mockexam`.
- **Rationale**: Native focus trapping, `::backdrop` styling, `Escape` handling via `onCancel`, and zero external modal library dependencies.

## Decision 3: Persistence Mechanism
- **Choice**: Browser `localStorage` keyed by `littlebird.tutorial.v1.<userId>`, storing `"completed"` or `"dismissed"`.
- **Rationale**: Avoids unnecessary backend schema/migration overhead in Sprint 5 while isolating accounts on shared browsers and storing zero PII. Wrapped in `try/catch` so private browsing or quota errors degrade safely to in-memory behavior.
