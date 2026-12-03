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
## Extended Chrome E2E (2026-12-03)

The local Chromium/Playwright run at 1280 × 800 used the normal Vite proxy, authenticated Go API, PostgreSQL and live Groq Free Tier. The review source was project-authored synthetic material explicitly allowlisted in the local API environment by exact question and resource versions.

- US01: authenticated learner sent a TOEIC question from Lesson preparation, received HTTP 200 and saw an answer. Account quota decreased from 7/10 to 6/10. Map B and the button opened the popup, and Close and Escape dismissed it.
- US02: Parts 5 and 7 used the normal prepare, answer, lock, submit and review screens. Both received HTTP 200 and displayed an answer. A second learner requesting the same Part 5 review received HTTP 404 CONTEXT_NOT_FOUND. Part 7 previously returned HTTP 422 INSUFFICIENT_CONTEXT because the pinned reading evidence was stored as a document. The resolver now projects approved documents as reading evidence. A Go regression failed before and passed after the fix, including wrong-version and unapproved-document cases.
- US03: a new learner without placement/progress received a concept suggestion without lesson links. After submit, a suggestion from authorized review produced a lesson link that opened for that learner.
- Assessment guard: starting a Lesson attempt in another tab cleared the first tab's conversation and blocked input.
- API process restart: after the US01 smoke and two real local API restarts, the same account still had 6/10 calls left and availability returned 200.
- Provider variability: earlier extended runs hit a Groq 429, which recorded a shared cooldown, and an intermittent 503 AI_UNAVAILABLE. The paced extended run passed every scenario above. Upstream rejection logs now carry only HTTP status and a fixed failure category.
- Local Go vet, build and full race suite with PostgreSQL passed after the review fix. The repeatable extended test is `client/e2e/birdie-stories.cjs`.

This run covers local FREE_CHAT and submitted Lesson review. Placement browser review, reviewed staging materials, image-dependent live review, the wider B6 suite, and the full FG03-backed practice matrix remain outstanding. No prompts, answers, session tokens or Groq credentials are included in this evidence.

## Staging reconciliation

Staging removed the V6 schema guard in `e400079`. Birdie now installs as `0022_birdie_quota` after the world map migration. The upgrade keeps reservations, cooldowns and the bootstrap decision in databases that already ran the earlier FG08 migration. Historical checks above describe the build on which they ran.

The FG07 development flow uses the same committed lesson-attempt state and dispatch lock, so an active Quest checkpoint blocks Birdie. Quest-bound review requests are outside the approved FG08 review scope and receive `CONTEXT_NOT_FOUND`. Birdie’s practice candidates use the same actor-specific world access rules as lesson delivery and perform read-only checks against scores, EXP and map access.

### Local verification after the staging merge

The merge uses staging commit `184e973`. The verification stack used Node 24.22.2, Go 1.27.3 and PostgreSQL 18.6.

- A clean database applied all 24 ledger entries. A database upgraded from staging kept its 23 original entries and their timestamps, preserved a fixture learner, and added only `0022_birdie_quota`. Repeating migration applied nothing. A separate Go test preserved existing quota and cooldown rows from the earlier FG08 migration.
- The client passed typecheck, build and 254 tests. Go passed vet, build and the race suite with PostgreSQL enabled. The two opt-in live-provider tests were skipped.
- Chrome with a fixture Groq transport verified Prepare, Map and submitted Lesson and Placement review. Parts 5 and 7 used pinned fixtures. The map paused while Birdie was open and resumed on close. The API denied anonymous, active and foreign review requests, and submitted Placement scores stayed unchanged. The account quota and shared cooldown survived an API process restart. The real login/logout routes replaced the old cookie path and revoked the session. PostgreSQL tests covered concurrent reservations, separate learner allowances and reset at UTC midnight.
- A browser starting with only the valid legacy cookie could open Birdie after normal app startup without another login. The server kept the original token and expiry. Closing Birdie on a submitted review returned keyboard focus to the originating question button.
- Staging acceptance still needs deployment with migration 0022 and real Groq checks against approved Lesson and Placement records, practice data, text fallback and image-required review. Record the outcomes against the B5/B6 gates before enabling Birdie for learners.
