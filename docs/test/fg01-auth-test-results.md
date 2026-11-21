# FG01 Authentication — Test Results

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Scope:** FG01 registration, login, opaque sessions, logout, current identity, authorization guards, rate limiting, and the minimal initial-profile transaction boundary. No frontend or profile/onboarding APIs are included.

## Environment

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Date: 2026-11-17
- Go: `go1.27.3 linux/amd64`
- PostgreSQL: `postgres:18` Docker image, disposable test instance
- Dependencies: versions pinned in `src/go.mod` / `src/go.sum`
- Database: random-schema integration tests using `TEST_DATABASE_URL`; test schemas are dropped by cleanup.

## Automated Results

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Command | Result |
| --- | --- |
| `TEST_DATABASE_URL=... go test -count=1 ./...` | Pass |
| `TEST_DATABASE_URL=... go test -race -count=1 ./...` | Pass |
| `go vet ./...` | Pass |
| `go build ./server/cmd/api ./server/cmd/migrate` | Pass |
| `git diff --check` | Pass |

Coverage exercised includes normalized registration and duplicate conflict, no implicit login, learner-only self-registration, atomic rollback when profile initialization fails, generic credential rejection, cookie attributes, login/current-user/logout lifecycle, revoked/expired/disabled session denial, learner/admin role enforcement, cross-owner 404 behavior, untrusted Origin denial, 429 rate limiting with the API error envelope, session migration digest constraints, and FG02 schema/seed tests.

## Limitations and Follow-up

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- PostgreSQL checks passed against a disposable local PostgreSQL 18 container; no production or staging database was used.
- The profile initializer writes only the initial display name in the user-creation transaction. FG03 profile editing and onboarding remain out of scope.
- Rate limiting uses the direct TCP peer IP. A reverse-proxy deployment needs an explicitly trusted proxy configuration before using forwarded IP headers.
- Browser-based UI acceptance, cross-browser checks, accessibility verification, and deployment/backup validation are not applicable or available because no client application/runtime deployment exists in this branch.
- Human owner read-through and independent PR approval are still required. The owner stated in chat that the Jira/review/security approval gates were complete; references were not supplied in this work session.

## Additional Runtime Verification

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Concurrent registrations for the same normalized email produce one 201 and one 409, with exactly one user and one initial profile persisted. The PostgreSQL-backed suite passes with the Go race detector.
- Session-cookie decoding rejects empty tokens, wrong decoded lengths, and noncanonical base64 input.
- A compiled API process against a separate disposable database passed real HTTP requests: registration 201, login 200, current identity 200, logout 204, and subsequent current identity 401. The migration command applied all four migrations to that database before startup.
