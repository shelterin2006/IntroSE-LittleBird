# Feature Specification: TASK-86 — QA Execution & Defect Remediation for FG01 and FG05

**Feature Branch**: `fix/fg01-fg05-qa-tests`  
**Created**: 2026-12-18  
**Status**: Implemented  
**Input**: Jira `TASK-86` (`S5 | P0 | QA | Execute and document test cases for FG01 and FG05`) covering `UC-ACC-02` (FG01, >= 10 functional test cases) and `UC-PRG-01` (FG05, >= 10 functional test cases), minimum 20 test cases total, plus PA5 test & bug report.

## User Scenarios & Testing

### User Story 1 — Reliable Authentication, Session Lifecycle & Role Isolation (`UC-ACC-02`, FG01) (Priority: P1)

Learners, administrators, and guests interact with login, logout, protected routes, and session expiry without misleading error messages or cross-role navigation leaks.

**Why this priority**: Authentication and RBAC are the security boundary for all 10 functional groups.

**Independent Test**: Run `go test -v -run TestQA_FG01 ./server/modules/auth/...` with real PostgreSQL and `npx vitest run features/qa-fg01-fg05-test-cases.test.tsx`.

**Acceptance Scenarios**:

1. **Given** a registered active learner, **When** they sign in with valid credentials (including mixed-case or padded email), **Then** the server returns `200`, sets an `HttpOnly` `SameSite=Lax` session cookie, and grants access to learner routes.
2. **Given** an authenticated user, **When** they log out or their session expires in PostgreSQL, **Then** subsequent requests with the old cookie receive `401` and the client redirects back to `/login`.
3. **Given** wrong password, unknown email, or disabled account, **When** login is attempted, **Then** the server returns generic `401 invalid_credentials` without setting a cookie, and the client displays the invalid-credentials message rather than a false session-expired banner.
4. **Given** a learner, admin, or guest, **When** accessing `/learn/*` or `/admin/*` (including via `state.from` after login), **Then** each role is confined strictly to its own workspace (`403` / Access Denied or role-default redirect) and open-redirect URLs are rejected.

### User Story 2 — Accurate EXP, Leveling, History, Isolation & Study Plan (`UC-PRG-01`, FG05) (Priority: P1)

Learners view durable EXP, level thresholds, weighted Listening/Reading accuracy, paginated history, and study recommendations strictly isolated to their own account, with unassessed skills clearly distinguished from `0%`.

**Why this priority**: Progress and EXP drive map unlocking (Lv1–Lv10), study recommendations, and learner trust.

**Independent Test**: Run `go test -v -run TestQA_FG05 ./server/modules/lessons/persistence/postgres/... ./server/modules/lessons/progress/...` with real PostgreSQL and `npx vitest run features/qa-fg01-fg05-test-cases.test.tsx`.

**Acceptance Scenarios**:

1. **Given** a learner submitting a rewarded lesson, **When** they reload progress, repeat `Submit` for the same `attemptId`, or complete a second attempt of the same lesson, **Then** EXP is awarded strictly once per `(owner_id, lesson_id)` and history does not duplicate the attempt.
2. **Given** Learner A (unassessed, then scoring `0/2`) and Learner B (scoring `3/4 = 75%`), **When** each views `/api/v1/progress/me` and the Hero sheet, **Then** data never leaks across accounts and `nil` accuracy (`Not assessed` / `no data yet`) is strictly distinguished from `0%` (`0% · 0/2`).
3. **Given** cumulative EXP, multiple graded attempts, and daily study goals, **When** progress, history, and recommendations are queried, **Then** level thresholds (`Lv1`–`Lv10`), cursor pagination, `study-v1` ranking priorities, and learner-only RBAC (`401`/`403`) hold deterministically.

## Requirements

### Functional Requirements

- **FR-001**: Automate and document at least **10 functional test cases** for `UC-ACC-02` (FG01: `ACC02-01` through `ACC02-10`) covering positive, alternative, and error flows.
- **FR-002**: Automate and document at least **10 functional test cases** for `UC-PRG-01` (FG05: `PRG01-01` through `PRG01-10`) covering EXP idempotency, history pagination, learner isolation, `0%` vs unassessed, level thresholds, weighted skills, recommendations, and RBAC.
- **FR-003**: Fix every defect discovered during QA execution (`BUG-FG01-01` wrong-password 401 message override; `BUG-FG01-02` cross-role `state.from` post-login redirect) with regression tests.
- **FR-004**: Publish the formal PA5 Test and Bug Report at `docs/test/fg01-fg05-test-report-task86.md` with TC ID, flow, ref, steps, expected, execution date, Pass/Fail, actual result, evidence, and bug IDs.

## Success Criteria

- **SC-001**: Minimum 20 distinct test cases (`10` FG01 + `10` FG05) implemented as automated tests and documented in `docs/test/fg01-fg05-test-report-task86.md`.
- **SC-002**: 100% of Go (`go vet` + real PostgreSQL `go test`) and client (`tsc --noEmit`, `vite build`, Vitest) suites pass.
- **SC-003**: All discovered bugs (`BUG-FG01-01`, `BUG-FG01-02`) are fixed, verified with regression tests, and marked Retested Pass in the report.
