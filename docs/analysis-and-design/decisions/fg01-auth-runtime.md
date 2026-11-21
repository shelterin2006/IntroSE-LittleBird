# FG01 Authentication Runtime Decisions

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Status:** Implementation choices recorded for team review. The owner confirmed security approval gates were complete in chat; approval references were not provided here.

## Context

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

FG01 needs a Go HTTP router, password hashing, CSRF protection, and authentication rate limiting. The project Constitution requires unlisted dependencies to have a recorded technical decision and prohibits replacing established security packages with custom implementations.

## Decisions

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Concern | Implementation | Reason |
| --- | --- | --- |
| HTTP routing | `github.com/go-chi/chi/v5` | Small composable router, compatible with `net/http` handlers and middleware. |
| Password hashing | `github.com/alexedwards/argon2id` with Argon2id, 64 MiB memory, 3 iterations, parallelism 2, 16-byte salt and 32-byte key | Maintained wrapper handles PHC encoding, secure salt generation, parsing and comparison. |
| CSRF | Go standard library `net/http.CrossOriginProtection` | Reuse maintained standard-library browser cross-origin checks; unsafe cross-origin requests are denied. |
| Rate limiting | `github.com/go-chi/httprate`, keyed on the direct TCP peer IP; default budget 10 requests per minute | Reuse maintained middleware; do not trust forwarded client-IP headers without a documented trusted-proxy boundary. |
| Sessions | PostgreSQL opaque random token; only SHA-256 digest is stored | Supports server-side revocation and active-account rechecks. |

## Configuration and Limitations

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- `AUTH_SESSION_TTL`, `AUTH_COOKIE_SECURE`, `AUTH_COOKIE_DOMAIN`, `AUTH_RATE_LIMIT_REQUESTS`, and `AUTH_RATE_LIMIT_WINDOW` configure runtime behavior. Production defaults to Secure cookies; disabling Secure requires `APP_ENV=development`.
- The rate limit keys on the TCP peer. Deployments behind a proxy will share the proxy's bucket until a trusted-proxy policy is agreed and implemented. The implementation intentionally does not trust arbitrary `X-Forwarded-For` values.
- Session expiry/rotation, token digest algorithm, hash work factor, cookie policy, and throttling budgets should be reviewed against the team's security ADR and adjusted only with recorded approval.
- The registration profile initializer is a narrow shared FG03 integration boundary. This change adds only the initial profile persistence needed for atomic registration; it does not implement FG03 profile/onboarding APIs.

## Verification

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

See [`docs/test/fg01-auth-test-results.md`](../../test/fg01-auth-test-results.md) for unit and PostgreSQL-backed results. Dependency versions are locked in `src/go.mod` and `src/go.sum`.
