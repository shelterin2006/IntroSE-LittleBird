# Quickstart and Acceptance: Integrated Client Experience
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

## Current Status
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

This document is the planned implementation and acceptance procedure for `005-integrated-client-experience`. The current repository already contains portions of FG01-FG04, but the new character importer, Profile Overview, attempt list, diagnostic start UI, consolidated client, and full E2E suite do not exist yet. Do not treat the commands below as passing evidence until actual output is recorded in `docs/test/fg01-fg04-client-integration.md`.

## Prerequisites
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Go 1.27 with toolchain go1.27.3.
- Node.js 24.22.x and npm.
- Docker with Compose for disposable PostgreSQL 18.
- A local ignored `.env` containing non-shared development credentials.
- Approved character manifest and image files under `database/seeds/characters/`.
- Ports 8080, 5173, and the selected local PostgreSQL port available.
- `DEV_PRINCIPAL` unset or `none` for real FG01 acceptance; fixture-principal results do not prove login/RBAC.

## Local Environment
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

From repository `src/`, create an ignored local `.env` based on the repository-root `.env.example`. Example PowerShell session values use placeholders only:

```powershell
$env:APP_ENV = 'development'
$env:AUTH_COOKIE_SECURE = 'false'
$env:AUTH_SESSION_TTL = '8h'
$env:FG04_DB_PASSWORD = '<local-only-password>'
$env:DATABASE_URL = 'postgres://littlebird_fg04:<local-only-password>@127.0.0.1:55432/littlebird_fg04?sslmode=disable'
$env:TEST_DATABASE_URL = $env:DATABASE_URL
```

Never commit the chosen password or command history containing real shared credentials.

## Database and Fixtures
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

```powershell
docker compose -f database/compose.yaml up -d
go run ./server/cmd/migrate
go run ./server/cmd/seedfg04
go run ./server/cmd/importcharacters -manifest ./database/seeds/characters/manifest.json
```

Expected behavior after implementation:

- Migrations are idempotent and create the character/profile schema once.
- FG04 fixtures and character import refuse staging/production.
- Re-running character import does not duplicate keys, versions, or hashes.
- Character files are decoded and verified; corrupt, unsupported, oversized, or hash-mismatched assets abort without partial writes.
- Development fixture users with unusable passwords are not login evidence. Use an approved local/test administrator provisioning path with a local-only password for administrator E2E tests.

## Start API and Client
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

Terminal 1 from `src/`:

```powershell
go run ./server/cmd/api
```

Terminal 2 from `src/client/`:

```powershell
npm.cmd ci
npm.cmd run dev
```

Open `http://127.0.0.1:5173`. Vite proxies `/api` and approved local media to the Go server so cookie requests remain same-origin.

`src/frontend` is not started. After migration it is not a production application.

## API Smoke Sequence
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

Use a temporary cookie jar outside the repository. The following shows the sequence, not reusable credentials:

```powershell
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/auth/register `
  -H 'Content-Type: application/json' -H 'Origin: http://127.0.0.1:5173' `
  --data '{"email":"local-learner@example.test","password":"local-password-at-least-12","displayName":"Local Learner"}'

curl.exe -i -c $env:TEMP\littlebird-cookie.txt -X POST http://127.0.0.1:8080/api/v1/auth/login `
  -H 'Content-Type: application/json' -H 'Origin: http://127.0.0.1:5173' `
  --data '{"email":"local-learner@example.test","password":"local-password-at-least-12"}'

curl.exe -i -b $env:TEMP\littlebird-cookie.txt http://127.0.0.1:8080/api/v1/auth/me
curl.exe -i -b $env:TEMP\littlebird-cookie.txt http://127.0.0.1:8080/api/v1/character-assets
curl.exe -i -b $env:TEMP\littlebird-cookie.txt http://127.0.0.1:8080/api/v1/profile/me
curl.exe -i -b $env:TEMP\littlebird-cookie.txt 'http://127.0.0.1:8080/api/v1/attempts?status=in_progress&page=1&pageSize=20'
curl.exe -i -b $env:TEMP\littlebird-cookie.txt -X POST http://127.0.0.1:8080/api/v1/auth/logout `
  -H 'Origin: http://127.0.0.1:5173'
```

Expected: register 201 without session cookie; login 200 with HttpOnly cookie; authenticated reads 200; logout 204; later protected read 401.

## Automated Verification
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

Backend from `src/`:

```powershell
go test ./...
```

Client from `src/client/`:

```powershell
npm.cmd test
npm.cmd run typecheck
npm.cmd run build
```

Browser suite after the approved runner is pinned:

```powershell
npm.cmd run test:e2e
```

Required evidence includes actual commands, tool versions, environment, pass/fail/skip counts, test database isolation, and companion test paths. A skipped database suite is not persistence evidence.

## Manual Acceptance Journey
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### Journey A - Visitor and Learner
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Open the public prototype-styled landing page.
2. Register a new learner; verify no logged-in UI is shown until login.
3. Log in and reload; verify `/auth/me` restores the learner shell without protected-content flash.
4. Complete onboarding with name, occupation, character, target, daily minutes, motivation, and optional exam date.
5. Reload and clear local/session storage; verify Profile Overview and character still come from the API.
6. Start the current diagnostic, answer several questions, reload, and resume the same attempt/selections.
7. Submit and verify exact overall/per-skill counts, stage, weak skills, version, and time on Hero.
8. Confirm the result is labeled internal diagnostic guidance, not an official TOEIC score.
9. Discover a published lesson on map/zone, start, save, reload, submit, and reopen the persisted result.
10. Log out and verify direct profile/attempt URLs and APIs return to a safe 401 flow.

### Journey B - Administrator to Learner
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Sign in using an approved local administrator account.
2. Verify learner profile/attempt routes return 403 and administrator navigation is shown.
3. Create a draft lesson and valid question, handle one validation failure without losing input, then publish.
4. Sign in as a learner and verify the lesson appears without authoring keys/explanations.
5. Start an attempt; return as administrator and archive the lesson.
6. Verify the learner can reopen the original attempt/result but cannot start a new attempt on archived content.

### Journey C - Character Lifecycle
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Import approved assets twice and compare counts/hashes.
2. Select an active character and verify it in onboarding, shell, map, and Hero.
3. Request the image with and without `If-None-Match`; verify bytes, MIME, length, ETag, `nosniff`, and 304.
4. Retire the asset through the approved non-public lifecycle path.
5. Verify it disappears from new selection but the existing profile still renders it.
6. Attempt corrupt, unsupported, oversized, and hash-mismatched imports; verify no partial row/profile change.

## Security Matrix
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

Test each protected route group using:

- guest;
- learner A;
- learner B using learner A's IDs;
- administrator;
- disabled learner;
- expired session;
- revoked session;
- spoofed `userId`/`role`/score fields;
- untrusted Origin for mutations.

Expected outcomes:

- 401 for missing/inactive session.
- 403 for wrong role or denied origin.
- 404/non-disclosing denial for foreign private resources.
- No profile, result, answer key, transcript, evidence, character internals, or cache leakage.
- No state change after denied requests.

## Persistence and Recovery Checks
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Record profile, onboarding, selected asset ID/hash, in-progress answers, and submitted result IDs.
2. Restart API and database connections; clear browser storage; verify the same state.
3. Run the agreed database backup and restore procedure into an isolated target.
4. Verify all FKs, character hashes/bytes, owner IDs, attempt membership, answers, base result, and diagnostic extension.
5. Re-run migrations/importer and confirm no duplicates or destructive rewrites.

## Accessibility and Compatibility Checks
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Complete all journeys by keyboard with visible focus.
- Verify semantic labels, error association, live announcements, skip link, and focus after navigation/modal errors.
- Verify image alt text/fallback and that color is not the only status signal.
- Verify reduced-motion behavior and semantic list fallback when Phaser/canvas is unavailable.
- Run latest two desktop versions of Chrome, Edge, Firefox, and Safari or record justified environment limitations.

## Performance Protocol
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

Record deployment, CPU/memory, database size, browser/network, dataset, warm/cold cache, workload, concurrency, percentile, and sample count. Exercise representative auth boot, character catalog/image, Profile Overview, map lesson list, attempt read/save, and result read. Compare usable landing under 2 seconds and ordinary authenticated API under 500 ms without claiming success before measurement.

## Known Non-Acceptance Conditions
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- `DEV_PRINCIPAL` is active during login/RBAC evidence.
- Diagnostic values originate from onboarding request/local mock instead of a finalized attempt.
- Resume succeeds only because `sessionStorage` still contains an attempt ID.
- Character rendering still depends only on `city.js`/free-form key rather than database bytes.
- Learner/admin restrictions exist only in React routes.
- Database tests are skipped, browser tests use mocked APIs, or failures are omitted.
- Prototype XP/credits/AI/words/mock features look functional while remaining memory-only.
- Required peer review, Jira, PDFs, AI log, staging, backup/restore, or rollback evidence is missing.
