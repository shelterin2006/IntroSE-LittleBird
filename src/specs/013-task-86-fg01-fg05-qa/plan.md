# Implementation Plan: TASK-86 — FG01 & FG05 QA Execution and Fixes

**Branch**: `fix/fg01-fg05-qa-tests` | **Date**: 2026-12-18 | **Spec**: [spec.md](./spec.md)

## Technical Context

- **Backend**: Go 1.27 + `chi` + PostgreSQL 18 (`pgx/v5`), tested against real local PostgreSQL (`TEST_DATABASE_URL`).
- **Frontend**: React 19 + TypeScript strict + Vite 8 + React Router + Vitest / Testing Library.
- **Scope**:
  - `src/server/modules/auth/qa_fg01_test.go` (`ACC02-01`..`ACC02-09`)
  - `src/server/modules/lessons/persistence/postgres/qa_fg05_test.go` (`PRG01-01`..`PRG01-08`)
  - `src/server/modules/lessons/progress/qa_fg05_progress_test.go` (`PRG01-06`, `PRG01-08`, `PRG01-09`, `PRG01-10`)
  - `src/client/features/qa-fg01-fg05-test-cases.test.tsx` (UI coverage for `ACC02-01`..`ACC02-10` & `PRG01-01`..`PRG01-06`)
  - Client fixes: `src/client/shared/api.ts`, `src/client/features/auth/auth-validation.ts`, `src/client/features/auth/LoginPage.tsx`, `src/client/shared/route-guards.tsx`
  - PA5 QA report: `docs/test/fg01-fg05-test-report-task86.md`

## Constitution Check

- Strict TDD applied to client bug fixes (`BUG-FG01-01`, `BUG-FG01-02`).
- Real PostgreSQL integration tests verify session expiry, revocation, RBAC, EXP idempotency, history pagination, and learner isolation.
- Spec Kit artifacts stay under `src/specs/013-task-86-fg01-fg05-qa/`; course attribution headers added only to `docs/test/fg01-fg05-test-report-task86.md`.
