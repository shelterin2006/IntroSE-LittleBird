# FG01 Quickstart and Validation Guide
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Spec Kit Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Run from `src/` on the FG01 branch:

```bash
SPECIFY_FEATURE_DIRECTORY=specs/001-fg01-auth-rbac bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec
```

Expected: feature directory and required spec resolve. This checks Spec Kit artifacts only, not runtime behavior. Review [spec.md](spec.md), [data-model.md](data-model.md), and [contracts/http.md](contracts/http.md).

## Runtime Setup
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

From repository root, configure a disposable PostgreSQL database and local ignored `.env` using `.env.example` placeholders. Set `DATABASE_URL`, `TEST_DATABASE_URL`, `APP_ENV=development`, `AUTH_COOKIE_SECURE=false`, and a local `PORT`. Never use production credentials for tests.

```bash
docker compose -f docker-compose.dev.yml --env-file .env up -d db
set -a
. ./.env
set +a
cd src
go run ./server/cmd/migrate
go run ./server/cmd/api
```

For tests, from `src/`:

```bash
go test -count=1 ./...
go vet ./...
```

`TEST_DATABASE_URL` must point to a disposable database where the test role may create and drop schemas. Integration tests skip when it is unset; skipped tests are not passes.

## Acceptance Runbook
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Create one valid account: expect learner role and one profile, no automatic session. Repeat with case/whitespace variation: expect 409 and unchanged row counts.
2. Submit role/status fields: expect rejection, never administrator privilege. Try invalid password length/display name: expect 422.
3. Login correctly: expect session cookie and same identity after reload. Try wrong credentials/disabled account: expect generic 401. Verify disabled status also blocks an existing session.
4. Exercise guest/learner/admin management permissions and two-learner private-resource access: expect 401/403/404 boundaries without disclosure.
5. Logout then retry old cookie: expect 401. Repeat logout: expect 204. Test expired/revoked session and cookie clearing attributes.
6. Test untrusted Origin/CSRF and rate-limit budgets against approved ADR; every rejection must leave state unchanged.
7. Check latest two desktop Chrome/Edge/Firefox/Safari versions where available, 1280×800 and width 1024 without horizontal scrolling, keyboard/focus, ≥4.5:1 text contrast and Vietnamese names. Record unavailable platforms instead of claiming support.

Record exact commands and environment/results under [`docs/test/fg01-auth-test-results.md`](../../../docs/test/fg01-auth-test-results.md). Database integration tests passed locally; browser UI checks remain unavailable because this branch contains no client application.
