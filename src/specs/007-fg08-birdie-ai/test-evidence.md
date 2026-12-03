# FG08 execution evidence — 2026-12-03

Jira: https://nguyendiepthan.atlassian.net/browse/TASK-66
Branch: feat/fg08-birdie-ai. Target: staging.

## Executed checks

- `go vet ./...`: passed.
- `go test -race -count=1 ./...`: passed with PostgreSQL integration tests enabled through TEST_DATABASE_URL.
- `go build ./...`: passed.
- Client using Node 24.22.2: `npm run typecheck`, `npm test` (22 files, 76 tests), `npm run build`: passed.
- `go test -count=1 -v ./server/modules/birdie -run 'TestBirdieLiveHTTP|TestGroqLiveSmoke'` with opt-in Free Tier environment: passed in one run. Qwen schema-valid response used 478 total tokens; GPT-OSS schema-valid response used 591 total tokens. HTTP smoke returned 200 with no-store, retained quota records and allowed a further reservation after quota-manager reconstruction. No response content or credentials are recorded here.
- `TestBirdieLiveHTTP` applies migration 0018 to an isolated disposable PostgreSQL schema, sends synthetic text through a real HTTP listener, real Birdie service and real Groq gateway, then reconstructs the quota manager against that same schema. The test supplies an authenticated principal and inactive assessment reader as fixtures; it does not exercise login or browser interactions. Existing API integration tests cover real sessions and origin enforcement separately.
- `TestDurableQuotaRestart` covers concurrent reservations, daily cap persistence across reconstruction, reconciliation, window expiry and persisted shared cooldown. This is service reconstruction, not a killed/restarted production API process.
- `scripts/test-repair-schema.sh`: passed (clean baseline plus six rejected drift fixtures).
- `scripts/check-repair-schema.sh`: FAILED: new quota migration is an untracked protected file before commit; once committed the direct baseline comparison will still reject it.

## Migration and remaining acceptance

Root cause: startup derived an unconditional not-before timestamp from the longest configured quota window while counters lived only in memory. Production now uses PostgreSQL reservation metadata and persisted cooldowns; startup does not reset their state. Migration 0018 creates birdie_quota_state and birdie_quota_reservations. It is additive; its down migration destroys quota history and must not be used to reset live limits. Unknown legacy usage is held once until the next UTC daily reset. An operator can select confirmed-clear only with evidence that initial local application usage is known; that flag does not clear an already initialized database or override Groq restrictions.

The migration guard originally blocked this PR. The follow-up pins both additive 0018 migration blobs and retains the V6 and working-tree checks. The guard and its six drift fixtures passed locally. Browser E2E for all three stories, a real API process restart, reviewed live US02/US03 records, complete B6 evaluation and staging deployment evidence remain outstanding. Prior live attempts had intermittent provider/validation failures; the single passing smoke is evidence of connectivity, not a reliability guarantee. The PR is therefore a draft.

## Prepare and map browser verification (2026-12-03)

A fresh real Chrome context signed in through the normal Vite proxy (no cookie rewrite), opened Lesson preparation, opened Ask Birdie, sent synthetic grammar text, received HTTP 200 from real Groq and displayed its reply. The account allowance decreased from 8 to 7; a previous verification started at 9. Map KeyB opened the modal with quota; Close dismissed it, the visible button reopened it, and Escape dismissed it. No model-response content or session values were saved. Test script: client/e2e/birdie-smoke.cjs; requires playwright, BIRDIE_TEST_EMAIL/BIRDIE_TEST_PASSWORD, optional BIRDIE_CHROME_PATH and BIRDIE_BASE_URL. Use a dedicated local learner with available quota and no active assessment. This narrows the browser-E2E gap to live US02/US03 and other outstanding acceptance work; the schema guard fix was verified separately.
