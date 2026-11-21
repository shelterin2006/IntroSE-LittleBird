# Tasks: FG01 Authentication and Role-Based Access

**Input**: Design documents from `src/specs/001-fg01-auth-rbac/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/http.md`, `quickstart.md`

**Implementation gate**: The requirements checklist still requires the assigned Jira task, independent human review, and security ADR approval. Complete T001 before TDD/implementation tasks. Do not treat this task list as approval to bypass that gate.

**Owner confirmation**: On 2026-11-17 the user confirmed that the gates were completed. Supporting Jira/review/ADR references have not been supplied in this session; checklist markers remain unchanged.

**Library-first direction**: Per the owner's instruction, prefer maintained libraries and Go standard packages over hand-written security infrastructure. Password code uses `github.com/alexedwards/argon2id`, routing uses chi, throttling uses httprate, and CSRF checks use Go's `net/http.CrossOriginProtection`. PostgreSQL session persistence and the initial profile transaction are implemented and integration-tested. Human integration review and frontend acceptance remain pending.

## Phase 1: Setup and approval gates

Routing uses `github.com/go-chi/chi/v5` at the owner's request. Keep the existing `/api/v1/auth` contract and CSRF protection when composing routes.

- [ ] T001 Record the FG01 Jira assignment, independent design review, and approved password/session/CSRF/security parameters in `docs/analysis-and-design/decisions/` and update `src/specs/001-fg01-auth-rbac/checklists/requirements.md` only after evidence is supplied.
- [ ] T002 Confirm auth service integration paths and the FG03 transaction-aware profile initializer contract with its owner; record the agreed boundary in `src/specs/001-fg01-auth-rbac/contracts/http.md`.

## Phase 2: Foundational persistence and security primitives

- [x] T003 [P] Write PostgreSQL migration tests for session token digest uniqueness and user FK in `src/database/schema_test.go`.
- [x] T004 Add reversible `0002_sessions` migration with opaque token digest, expiry, revocation, and indexes in `src/database/migrations/0002_sessions.up.sql` and `src/database/migrations/0002_sessions.down.sql`.
- [x] T005 [P] Write unit tests for email normalization, 12–128 character password limits, 1–80 character display names, Argon2id hash verification, and malformed hash rejection in `src/server/modules/auth/`.
- [x] T006 Implement validated registration inputs and maintained Argon2id hashing in `src/server/modules/auth/`.
- [x] T007 Implement session token generation, digest storage, expiry checks, revocation, and current-active-account lookup in `src/server/modules/auth/`.
- [x] T008 Add authenticated principal context and server-side role/ownership guards in `src/server/shared/authorization/` with tests for guest, learner, and admin.

## Phase 3: User Story 1 — Register and sign in (P1)

**Goal**: Learners register with normalized unique email, sign in with active credentials, and recover their identity from a server session.

**Independent test**: Registration creates exactly one learner identity and profile without logging in; normalized duplicates conflict; valid login sets a session cookie; wrong credentials and disabled accounts return the same generic error.

- [x] T009 [P] [US1] Write tests for privileged-field rejection, validation, duplicate normalized email, generic login failures, and no implicit login in `src/server/modules/auth/`.
- [x] T010 [US1] Implement atomic user/profile registration through the transaction-aware initializer in `src/server/modules/auth/handler.go` and `src/server/modules/profile/initialize.go`.
- [x] T011 [US1] Implement login with generic credential errors, active-status checks, Argon2id verification, and opaque session issuance in `src/server/modules/auth/handler.go`.
- [x] T012 [US1] Add JSON handlers for `POST /api/v1/auth/register` and `POST /api/v1/auth/login` using chi and unknown-field rejection in `src/server/modules/auth/handler.go`.
- [x] T013 [US1] Add per-IP rate limiting and retry-later error responses with `github.com/go-chi/httprate` in `src/server/modules/auth/handler.go`.

## Phase 4: User Story 2 — Enforce roles and ownership (P1)

**Goal**: Protected operations use verified server identity and role, never client-supplied privilege fields.

**Independent test**: Guest is unauthorized, learner is forbidden from admin-only actions, admin is allowed, and principal role comes only from the current database user record.

- [x] T014 [P] [US2] Write integration tests for expired, disabled-user, learner, and admin session behavior in `src/server/modules/auth/integration_test.go`.
- [x] T015 [US2] Implement session authentication middleware that rechecks active account status and emits `{userId, role}` principal in `src/server/modules/auth/middleware.go`.
- [x] T016 [US2] Implement admin role guard and reusable owner-guard contract in `src/server/shared/authorization/guards.go`.
- [x] T017 [US2] Add `GET /api/v1/auth/me` handler backed by verified active session in `src/server/modules/auth/handler.go`.

## Phase 5: User Story 3 — End access safely (P2)

**Goal**: Logout revokes the current server session and clears the cookie; repeated logout is safe.

**Independent test**: Reusing the old cookie after logout fails protected requests; a second logout succeeds; CSRF/untrusted Origin attempts do not mutate state.

- [x] T018 [P] [US3] Write logout and cross-origin tests, including cookie-clearing attributes and safe repeated logout, in `src/server/modules/auth/`.
- [x] T019 [US3] Implement logout revocation, retryable database failure, and cookie clearing in `src/server/modules/auth/handler.go`.
- [x] T020 [US3] Apply Go `net/http.CrossOriginProtection` to auth routes and deny cross-origin unsafe requests.

## Final Phase: Integration and verification

- [x] T021 Register auth routes with chi application router and API command; configure cookie policy from environment in `src/server/app/` and `src/server/cmd/api/`.
- [x] T022 Add database-backed authentication integration cases in `src/server/modules/auth/` and run them using a disposable `TEST_DATABASE_URL`.
- [x] T023 Run `go test -count=1 ./...`, `go vet ./...`, migration integration tests, and FG01 acceptance tests; record exact results in `docs/test/fg01-auth-test-results.md`.
- [x] T024 Export updated Spec Kit docs and AI log to PDF; keep PDFs synchronized with Markdown.

## Dependencies and execution order

- T001–T002 are approval/integration gates. T003–T008 establish persistence and shared security foundations.
- US1 (T009–T013) depends on approved profile transaction and foundational persistence.
- US2 (T014–T017) depends on session persistence and principal context; US3 (T018–T020) depends on login/session behavior and approved CSRF policy.
- T021–T024 follow the backend story work. PostgreSQL-backed tests require the disposable development/test database; unset database configuration must be reported as skipped, not passed.
- Tests precede implementation for every behavior. Parallel work is limited to independent test files/tasks marked `[P]`.

## MVP strategy

Deliver User Story 1 first after the approval and profile-initializer gates, then validate it independently. Add role middleware (US2), logout/CSRF (US3), and final integration afterward. Frontend screens are not included because no client application structure or frontend test tooling exists in this checkout.
