# AI Assistance Log

Performed by: Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Project:** Little Bird — English Learning Through a Virtual World.

**Source ownership:** The original `AI-LOG.md` belongs to Nguyễn Diệp Thân;
`ai_-log.md` belongs to Sử Trường Giang; `ai_usage_log.md` belongs to Lê Trần Nguyên Ngọc.
The original `AI-LOG.md` header credited Anti Gravity as the performer/editor and Nguyễn Diệp Thân
as reviewer. Individual entries below retain their original tool and review records.

## 2026-12-15: Use Phúc's 10 district maps in the current map UI, test TASK-79 data, link map and profile

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Tạ Đức Dũng, Huỳnh Thanh Phúc) | Edited by: Claude Code

- **Request:** Tạ Đức Dũng asked to change the map to Phúc's (fazeisfaze) maps while keeping the
  current UI, then test the data Phúc had just uploaded, and connect the map with the profile.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** Merged PR #38 (TASK-90: 10 district maps, Phaser engine, `0023_world_ten_maps`,
  map gigs API) and Phúc's loading-screen commit into `feat/TASK-78-81-world-maps`, on top of
  current staging. The map page keeps the TASK-78 layout: no sector overlay or top switcher on the
  street, no "Other lessons" list, HUD as its own column with the World maps card and Atlas.
  Movement is no longer blocked by standing NPCs; Rook offers the Sim Room (Words); the player
  reappears outside the last building they entered; the loading screen uses the production sprites.
  `0024` now spreads the ETS 2024 lessons of each Part over the 10 maps by average difficulty
  (easiest in Night City, hardest in NEXUS Citadel). The Hero page shows the current district,
  districts open and the next unlock, and each chip links to its building in that district; the map
  HUD links to the Hero sheet.
- **Validation:** `go test` on database, world, API, lessons and content packages against
  PostgreSQL 18.7 (0024 run twice and rolled back); `npm run build`; Vitest 342 tests (5 timeouts
  under the full parallel run pass when run alone). Local browser check with the 10 staging ETS
  bundles: 7 lessons per map, walking past Grace and Rook, Rook → Words, return outside Media
  Tower, Lv 3 learner on Iron Foundry, Hero district card. PR #44 data (70 teaching lessons) was
  checked on its own branch: validator 70/70, Go tests, seeded twice (70 then 0), learner list,
  guide page and a Part 5 mixed lesson submitted with explanations and +10 EXP.

## 2026-12-11: Restore the map layout, connect Enter Sim and add level maps (TASK-78, TASK-81)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Tạ Đức Dũng) | Edited by: Claude Code

- **Request:** Tạ Đức Dũng asked to complete Jira TASK-78 (restore each panel's layout as before the
  merge, remove the top-left panel, connect Enter Sim to Words, fix movement) and TASK-81 (2–3
  simple maps by level, the current map for Lv 1–3 and a new map from Lv 3–4, harder content at
  higher levels, enough buildings for every skill, buildings linked by skill rather than by fixed
  location names), on current staging rather than on PR #38.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** Removed the "Open sectors" overlay and the "Other lessons" list. The HUD is its own
  column, so the walkable stage no longer runs under it; the header e-mail is truncated. The Sim
  Room door opens `/vocabulary`. Standing NPCs no longer block the sidewalk next to the spawn point.
  Migration `0024_world_level_maps` adds Subway Undercity (Lv 4) and Data Vaults (Lv 6) with one
  training building per Part (ids and slugs from PR #38). It places the published ETS 2024 lessons
  by average question difficulty: easiest third in Night City, middle third in Subway Undercity,
  hardest third in Data Vaults. Sector activities list higher-map placements only for learners
  who unlocked the map. The client has a map switcher (`?map=`). Tags, doors and NPCs resolve a
  building by its TOEIC Part on the shown map, and the Sector page lists the Part's zones on every
  unlocked map.
- **Validation:** `go test` on the database, world, API and lessons packages against PostgreSQL
  18.7 (includes a new 0024 test that runs the migration twice and rolls it back). `npm run build`
  and the world, Sector and quest-route Vitest files pass. A local browser check at 1366×768,
  900×800 and 1920×1080 covered walking east past Grace, the Sim Room door opening Words, a Lv 4
  learner's default map, a Part door opening its zone, and switching maps with progress kept.

## 2026-12-03: Reconcile zone practice with staging (PR #24)

- **Tool:** Codex for merge resolution, implementation and local verification.
- **Scope:** Integrated the verified FG05 result, retained learner map and practice access checks, and routed Start and Replay through scoped preflight. Restored access to published unplaced lessons in multi-zone Parts.
- **Review:** Terra High identified the dependency between the two catalog requests and the mobile layout issues. Ordinary lessons remain available during a practice-list outage. The compact Sector view brings the lesson into view and increases the Map touch target.
- **Evidence:** Local PostgreSQL suites and signed-in browser tests covered scoped practice media, group answers, rewards and the map chooser.

## 2026-12-03: Reconcile FG05 with staging (PR #16)

- **Tool:** Codex for merge resolution, local verification and Markdown cleanup.
- **Scope:** Preserved NEXUS preflight, pinned media, learner world routes and FG05 progress, per-attempt EXP and recommendations. Kept the FG05 migration test's subset setup and left the V6 CI guard disabled.
- **Review:** Terra High identified the result layout issues. Answer review now precedes the optional score breakdown on narrow screens, and the result tables fit their panel.
- **Evidence:** The PR review and local integration checks cover the combined code.

## 2026-12-02: PA4 Scrum 1 — FG09 Vocabulary Notebook (`T06` & `U03`) Implementation via Antigravity IDE

Performed by: Lê Trần Nguyên Ngọc (AI-assisted via Antigravity IDE) | Reviewed by: Pending peer review | Edited by: Lê Trần Nguyên Ngọc

- **Owner:** Lê Trần Nguyên Ngọc.
- **Tool:** Antigravity IDE (Spec Kit & Implementation).
- **Purpose / Prompt Summary:** Executed `/speckit-specify`, `/speckit-plan`, `/speckit-tasks`,
  `/speckit-implement`, and `/speckit-converge` to build migration `0018`, Go `vocabulary` module
  (`POST/GET/DELETE /api/v1/vocabulary` with learner ownership & deduplication), React
  `VocabularyNotebookPage` & `SaveVocabularyModal`, automated Go/Vitest tests, and
  `docs/test/fg09-vocabulary-test-cases.md`.
- **Output & Verification:** Reviewed generated diff, ran `go run ./server/cmd/migrate`,
  `go test ./...`, `npm test`, `npm run typecheck`, and end-to-end browser smoke tests; resolved
  all 4 convergence gaps (`T034`–`T037`).
- **Review:** Pending independent peer review before merging into `staging`.

## 2026-12-02: PA4 Scrum 1 — FG09 Vocabulary Notebook (`T06` & `U03`) Planning via Gemini (Web)

Performed by: Lê Trần Nguyên Ngọc (AI-assisted via Gemini Web) | Reviewed by: Pending peer review | Edited by: Lê Trần Nguyên Ngọc

- **Owner:** Lê Trần Nguyên Ngọc.
- **Tool:** Gemini (Web).
- **Purpose / Prompt Summary:** Planned PA4 Scrum 1 execution for FG09 (`T06` Backend & `U03`
  Frontend), diagnosed local PostgreSQL/Go environment and `seedfg04` fixture setup, and drafted
  Spec Kit prompts (`specify`, `plan`, `tasks`, `converge`) plus PA5-ready test case structure.
- **Output & Verification:** Used to structure the implementation workflow, initialize
  `specs/006-fg09-vocabulary-notebook/`, and verify Git/PR compliance; all commands and outputs
  were tested locally.
- **Review:** Pending independent peer review before merging into `staging`.

## 2026-12-01: R2 media registry and ETS 2024 Tests 1–10 data load (migration 0017)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

- **Request:** Phúc (via Tạ Đức Dũng) noted that the v6 change only created schema: the data was not
  inserted and the R2 static-file storage was missing. Patch both, targeting staging.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** `0017_media_assets` (`media_assets` file registry for R2/local storage and
  `question_media` links). `importexam` now writes the question number, difficulty, Part tips
  teaching, media rows and links. It has R2 flags (`-media-storage`, `-media-bucket`,
  `-media-key-prefix`), checks file size and SHA-256 against the manifest, and normalizes lesson
  titles and order. Schema and importer tests, including a PostgreSQL import run twice. Data docs
  and `unified-database-v6.md` updated.
- **Validation:** Full `go test -count=1 ./...` against PostgreSQL 18.7. All ten tests were imported
  locally over a copy of the staging state: 70 lessons, 2000 questions, 870 files (816 MB), 2060
  links, 70 tips, and the 17 sourced explanations kept. The SQL bundles were re-applied twice with
  identical counts.
- **Staging:** 870 files uploaded to R2. `0017` was applied by hand through Adminer and recorded in
  `schema_migrations`; the ten bundles were loaded. Counts match the local load, and the learner API
  check passed (Test 7 Part 3 audio plays; the Part 6 markers are present).

## 2026-12-01: Fit the v6 schema to the ETS 2024 Tests 1–10 data (migration 0016)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Nguyễn Diệp Thân) | Edited by: Claude Code

- **Request:** Tạ Đức Dũng asked to update the database design for Phúc's FullTest-Grade bundle
  (ETS 2024 Tests 1–10): difficulty 1–6, Vietnamese Part tips and Part 6 blank binding.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** `0016_question_difficulty`: scale table `question_difficulty_levels` seeded with the
  export's 1–6 scale; nullable `questions.source_number` (unique per lesson), `difficulty_level` and
  `difficulty_status`; `question_classification` exposes the difficulty. Part tips map to existing
  `tips_tricks` teachings; Part 6 markers `_______[n]` resolve through `source_number`. Mapping in
  `docs/analysis-and-design/unified-database-v6.md` §5.
- **Validation:** `TestQuestionDifficultyAndSourceNumber` and the rollback test against PostgreSQL
  18.7; throwaway fit check with all ten tests: 2000 questions filled, 70 tips teachings, markers of
  all 10 Part 6 lessons match their question numbers.
- **Review:** Schema review by the team; importer write-back follows after merge.

## 2026-11-30: Implement the unified database v6 schema (migrations 0010–0015)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Nguyễn Diệp Thân) | Edited by: Claude Code

- **Request:** Tạ Đức Dũng asked to update the database to `LittleBird_Unified_Database_Architecture_v6.md`,
  schema scope only, delivered as a pull request to `staging`.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** Migrations `0010_world_placements`, `0011_teachings` (with classification views),
  `0012_vocabulary_memory`, `0013_assessment_forms`, `0014_assessment_placements` and
  `0015_test_attempts`, each with a down file; integration tests in `src/database/unified_schema_test.go`;
  design notes in `docs/analysis-and-design/unified-database-v6.md`. Numbering starts at `0010`
  because PR #16 already uses `0009`.
- **Decisions:** Existing tables and write contracts unchanged except the `test` attempt kind; no
  Part/skill on questions or teachings (ADR-01); teachings CASCADE with their lesson and word contexts
  SET NULL with snapshots (ADR-02); test details can attach only to `test` attempts through a
  composite FK; no triggers. Publication compiler, teaching projection and `StartTest` remain backend
  slices.
- **Validation:** Full `go test -count=1 ./...` against PostgreSQL 18.7, including upgrade of a
  populated pre-v6 schema, rollback through every down file and re-apply.
- **Review:** Schema review by the team before merge; no production migration.

## 2026-11-28: FG05 learner progress and study recommendations

- **Task:** SCRUM-44, US4–US6; contributor Huynh Thanh Phuc; independent review pending.
- **Tool:** OpenCode assisted with planning, tests, implementation and verification.
- **Scope:** Acknowledged answers and per-attempt reward; profile EXP, levels and skill metrics;
  deterministic recommendations from daily minutes, Placement and recent submitted practice.
- **Evidence:** See [FG05 local verification](docs/test/fg05-progress-manual-tests.md).

## 2026-11-28: Lesson data dictionary, import mapping and reviewed sample (SCRUM-41)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

- **Request:** Complete Jira SCRUM-41: standardize lesson data from Drive (lesson, question, answer,
  audio, TOEIC Part, media sources and keys); deliver a data dictionary, import mapping and reviewed
  sample data.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** `docs/data/DATA_DICTIONARY.md` (export schema 2.0, FG02 tables, FG04 manifest, Part
  rules, review statuses, media, transcript, explanation and key sources); `docs/data/DATA_MAPPING.md`
  rewritten from the obsolete Part 5-only mapping to the implemented `importexam` mapping;
  `docs/data/SAMPLE_REVIEW.md`. `importexam` now stores a sourced `explanation` (text + source,
  both required) when present, and generates Part 3/4 group instructions from the question range
  instead of the machine transcript (one transcript started in lower case, another with "Question").
- **Sample:** one group per Part (17 questions) of ETS 2024 Test 1. Printed text compared with the
  source crops (8 OCR choice errors in 6 questions and the Part 6 passage corrected); Part 1–4
  transcripts corrected to the official ETS script on Drive (15 segment changes, including the
  Part 2 spoken choice `Company officers` → `Company offices`); 17 explanations copied verbatim from
  the Drive ebook with page references (none generated). All 200 Test 1 keys cross-checked with the
  ebook answer tables: 0 mismatches. The sample stays out of Git and is attached to the Jira issue.
- **Validation:** importer unit tests (sourced explanation, placeholder, missing source rejected);
  sample imported twice into a disposable PostgreSQL 18 database (7 draft lessons, 17 questions,
  keys and sourced explanations, unchanged on re-run); full 200-question export imported with the
  same build; markdownlint with the repository configuration; PDFs re-exported.
- **Review:** AI-assisted check only. A team member still has to play the audio once and sign off
  (checklist in `SAMPLE_REVIEW.md`); the ebook's use inside the app needs the team's confirmation.

## 2026-11-20: Fix PR #12 CI, walkable map and missing learner profiles

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Nguyễn Diệp Thân) | Edited by: Claude Code

- **Request:** Team feedback on PR #12: the CI check failed, the map no longer let the player walk
  like the prototype, and NEXUS Scan showed "The learner profile was not found".
- **Tool:** Claude Code, Claude Opus 5.5.
- **CI:** only "Check Branches" failed: branch policy allows `feat/*` → `staging`, and PR #12 targeted
  the PR #11 branch. Retargeted PR #12 to `staging` and merged `origin/staging` (PR #10) without
  conflicts; PR #12 now contains the PR #11 commits.
- **Map:** `/learn/map` runs the prototype Phaser world (`public/prototype/game.js`): keyboard/click
  walking, NPCs, sector doors (E) leading to the real sector pages, NEXUS Tower to the scan.
  `game.js` gained optional hooks (tag layer, NPC list, Birdie, extras off, size) and `destroy()`;
  the click-through prototype is unchanged. NPCs only mention real gigs and progress; the prototype's
  XP, credits, vending machines and data shards are left out. Falls back to the static map if Phaser
  cannot load.
- **Profiles:** accounts created before migration 0004 (and the inserted fixture learner) had no
  `profiles` row, so profile reads returned 404. Migration `0008_backfill_learner_profiles` creates
  them with the e-mail local part as display name.
- **Validation:** reproduced the 404 locally (learner without a profile) and confirmed 200 after
  migration; browser check of walking, door entry, NPC dialogue, repeated SPA navigation (one Phaser
  canvas, no console errors) and the original prototype; typecheck, 42 Vitest cases, build, full
  `go test -count=1 ./...` on PostgreSQL 18; PR #12 CI all green.
- **Review:** Peer review pending. Existing databases must run `go run ./server/cmd/migrate`.

## 2026-11-20: Import ETS 2024 Test 1 from the Kaggle export

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Nguyễn Diệp Thân) | Edited by: Claude Code

- **Request:** Load Phúc's ETS 2024 Test 1 export (Kaggle) into the database.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** `server/cmd/importexam` maps the export (manifest schema 2.0) to seven FG04 lessons,
  one per Part, validates them and writes them in one idempotent transaction; the development media
  handler now also serves raster images (PNG/JPEG/WebP, never SVG/HTML) for photos and source pages.
- **Decisions:** placeholder explanations naming the official answer key (no generated explanation);
  published only in the local development database; Part 7 stored as one passage plus page images.
  Details and limits are in `docs/data/IMPORT_REPORT.md`.
- **Validation:** importer unit tests, media handler test, full `go test -count=1 ./...` against
  PostgreSQL 18; local import of 200 questions run twice with unchanged counts; browser check of
  Part 1 photo/audio playback and Part 7 passage/page image.
- **Review:** OCR/audio proofreading, explanations, server import and media hosting remain open.

## 2026-11-20: Build the prototype learner screens on the integrated client (PR #11)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Nguyễn Diệp Thân) | Edited by: Claude Code

- **Request:** On top of PR #11, make the learner UI follow the Operation 650 prototype (world map,
  sector page, gig scene, gig result, Hero sheet) and load the available data for a demo.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** New learner-only `GET /api/v1/progress/me` (per-lesson best/last/active attempt and
  per-part accuracy read from stored results) with a PostgreSQL integration test; React world map with
  the seven Part sectors and NEXUS Tower drawn on the prototype city; sector page with gig timeline;
  one-question-at-a-time gig scene with "Lock answer" and submit; "Gig complete" result with stars and
  answer review; Hero sheet with per-Part cyberware chips. `/learn/lessons` was replaced by
  `/learn/map` and `/learn/sectors/:part`; the obsolete gig-board list was removed.
- **Data:** Only the existing development fixtures (`seedfg04`, `content_dev.sql`) were loaded into
  a local database. No ETS content was imported; real exam data still needs the private source files.
- **Not built:** XP, levels, credits, Sim Room vocabulary and Birdie tutor have no backend, so the
  screens show no invented values for them.
- **Validation:** `go test -count=1 ./...` against PostgreSQL 18 (all packages), `npm run typecheck`,
  42 Vitest cases, `npm run build`, and a browser walkthrough (register, map, sector, Part 6 and
  Part 1 gigs, submit, result, Hero sheet, 390 px map).
- **Review:** Owner and peer review pending; PDF export of this log not refreshed.

## 2026-11-19: Integrate FG03 placement and complete FG04 automated journeys

Performed by: Codex (AI-assisted) | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Stay on FG04, fetch/merge the latest `feat/fg03-onboarding-profile`, then use the
  current specification and codebase to complete unfinished tasks.
- **Merge result:** Fetch confirmed `origin/feat/fg03-onboarding-profile` at `349db0c`; it was already
  contained in FG04 merge commit `81baa8d`, so no second merge or worktree rewrite was needed.
- **Changes:** Add deterministic `foundation-v1` FG03 placement from immutable exact counts, persist
  placement with the base result in one PostgreSQL transaction, wire it into production/local
  composition, add the nine-format SQL journey, and complete submitted feedback/not-assessed/
  reference-only estimate UI behavior and tests. Update task, plan, quickstart and test evidence
  while leaving browser E2E, human review, exports and deployment gates open.
- **Validation:** Disposable PostgreSQL 18: `go test -count=1 ./...` passed every package, including
  real FG01 database sessions, ownership/origin/role checks, FG02 content integration, all-format
  save/reload/submit/archive/replay, atomic diagnostic placement, concurrency and rollback.
  Client: 21/21 Vitest cases and `npm.cmd run build` passed.
- **Review:** T047-T050 still require browser/manual/human/reviewer/staging/release evidence. No
  independent approval, educational/rights acceptance, PDF refresh or release clearance is claimed.

## 2026-11-17: Process ETS source after user confirmation

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Authorization:** User instructed continued use of the supplied Drive for educational,
  noncommercial development without another permission question. Record user_authorized scope;
  do not claim a verified rights-holder redistribution license or content-review approval.
- **Execution:** Download all 38 files (868,126,958 bytes) via authenticated connector references;
  verify sizes and SHA-256; keep all source/derived content inside ignored datasets directories.
  Extract 36 TXT files and 1,392 image objects; inspect two MP3s; detect 924 textless PDF pages
  and 127 suspect-encoding explanation pages. Run Tesseract on textless pages with review flags.
- **Final OCR:** 924/924 textless pages processed with zero command failures; all remain
  unreviewed. Conservative Part 5 parsing recognized 168 candidates; all are rejected pending
  OCR/blank/explanation/source verification. 132 expected Part 5 IDs are unrecognized by the
  parser, not proven absent from the sources. No ETS database write was attempted.
- **Keys:** Parse 2,000 unique answers using explicit test headers, question numbers and PDF
  geometry. Preserve OCR candidates separately; no ETS lesson is imported or published yet.
- **Defect:** Fix Windows ffprobe metadata decoding with explicit UTF-8; add original MP3 regression.
- **Validation:** Python suite extended to 19 passing tests. OCR/content review and grouped-schema
  compatibility remain separate from development-use confirmation. Exact OCR completion is in
  the private OCR report and updated data-quality report.

## 2026-11-17: Build and execute the private dataset ingestion pilot

Performed by: Codex (AI-assisted) | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Re-scan ETS 2024, implement reusable extraction/validation/import tooling and execute
  an authorized development pilot without overriding revised FG04 contracts.
- **Sources:** Connected Google Drive plugin metadata listing; 38 files found. ETS usage rights
  unverified, so no restricted files were downloaded, extracted or imported.
- **Changes:** Private Python PDF/DOCX/audio extraction, reviewed JSON validation, resumable runner,
  original fixture generator, schema and inventory; server-only FG02 transactional Part 5 draft
  import and loopback development/test CLI. No new migrations or learner HTTP routes.
- **Validation:** 11 Python tests pass; PostgreSQL-backed Go regression has 137 named test/subtest
  passes, zero failures/skips; go vet and targeted race tests pass. SQL pilot counts 0/0/0/0 to
  1/1/4/1 (lessons/questions/options/keys); second import returns the same ID and counts.
- **Limitations:** ETS licensing, complex layout curation/OCR, grouped formats/protected transcript
  schema, independent content review and production integration remain blocked or deferred.
  Reports are in docs/data/ and docs/test/dataset-ingestion-test-results.md.

## 2026-11-17: Merge FG02 content and FG01 authentication into FG04

Performed by: Codex (AI-assisted) | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Fetch and merge `feat/SCRUM-33-fg02-content-db` and
  `feat/fg01-auth-rbac-local` into the current `feature/FG04` branch.
- **Changes:** Preserve both branches' log entries and dependencies. Compose content, health,
  fixture-media and authentication routes; use FG01 sessions for content authorization unless
  the explicit development fixture mode is enabled. Share the verified principal context
  between FG01 and FG02, retain cross-origin protection and HTTP header limits.
- **Validation:** `go test ./... -count=1` passes with Go 1.27.3, including a regression test
  that FG01 principals reach the content admin guard (admin allowed, learner forbidden).
  Database-dependent integration cases are skipped when `TEST_DATABASE_URL` is absent;
  no database or browser acceptance is claimed. Formatting and `git diff --check` pass.
- **Review:** Independent review and refreshed PDF export remain pending. Existing local
  uncommitted work is preserved separately and restored after the merge.

## 2026-11-19: Merge staging (FG01) into the FG02 branch (SCRUM-33)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Tạ Đức Dũng) | Edited by: Claude Code

- **Request:** Resolve PR #6 conflicts after FG01 (PR #7) was merged into staging.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** `src/go.mod`/`src/go.sum` take the staging dependency set (superset of FG02's); the API
  entry point now loads FG01 `app.ConfigFromEnv` (address from `PORT`, replacing `API_ADDR`) and
  serves `/api/v1/auth/*` through FG01's router while health, content admin routes and fixture
  media keep FG02's middleware and `DEV_PRINCIPAL` guard; `.env.example` deduplicated.
- **Validation:** `go build ./...`, `go vet ./...` and the Go tests that do not need a database pass
  after the merge; a router check confirmed auth, content, 404 and 405 responses. PostgreSQL
  integration tests were not run (no database available) and must be re-run.
- **Review:** Content admin routes are not yet guarded by FG01 sessions (T029). Peer review pending.

## 2026-11-17: Move the Neon Night City prototype into the client app

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Tạ Đức Dũng) | Edited by: Claude Code

- **Request:** Bring the latest UI prototype (v0.6, Neon Night City) into `src`.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** Moved `docs/analysis-and-design/ui-design/prototype/rpg/*` to `src/client/public/prototype/`
  with `git mv` (history kept) and the screen export script to `src/client/scripts/`; Phaser 4.2.1 now
  comes from npm through a small Vite plugin instead of the jsDelivr CDN; the admin header links to the
  prototype; design docs point to the new location. Prototype logic and art are unchanged.
- **Validation:** `npm run build` emits `prototype/vendor/phaser.min.js`; in the browser the world map
  starts Phaser 4.2.1 locally with no CDN request; ESLint with the repository rules reports 0 errors.
- **Review:** Owner and peer review pending. Porting screens to React components remains learner FG work.

## 2026-11-17: Complete FG02 API and admin UI after review (SCRUM-33)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Tạ Đức Dũng) | Edited by: Claude Code

- **Request:** Address the PR #6 review: use a routing library instead of the standard library and
  complete all unticked FG02 tasks.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** Merged the content API into the PR; replaced the `net/http` mux with `chi` v5.5.0 and
  added JSON 404/405 responses and development fixture-media serving; rebuilt the admin UI with
  React Router 8.5.1 (lesson list, create, editor, question form, publish/archive); integration notes.
- **Validation:** 27 Go tests against PostgreSQL 18.6, `npm run build`, and a browser walkthrough of
  13 UI cases with agent-browser; results in `docs/test/fg02-content-management-test-results.md`.
- **Independent AI review:** a separate review agent found editor defects (form remount losing input,
  publish errors shifting after deletes, a stuck editing state, a failed reload clearing the page),
  unrestricted fixture media serving, and ESLint template failures. All were fixed and re-verified
  (29 Go tests, ESLint 0 errors, 3 additional browser cases); its claim was checked against real runs.
- **Review:** T025 and T029 remain blocked on FG04 and FG01. Owner and peer review pending.

## 2026-11-17: Implement FG01 authentication backend

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending owner and independent peer review | Edited by: OpenCode

- **Owner:** Huỳnh Thanh Phúc (confirmed in chat).
- **Request:** Use Spec Kit and existing FG01 requirements to implement backend registration, sign-in/out, current identity, session authorization, and continue by using maintained libraries rather than hand-writing infrastructure.
- **Tool:** OpenCode, GPT-6.1 Sol.
- **Changes:** Add Spec Kit tasks; session/profile migrations; Go auth handlers, chi routing, Argon2id password hashing, httprate middleware, standard-library cross-origin protection, principal/role/ownership guards, API server composition, and deployment configuration. Added a minimal FG03 transaction-aware initial profile persistence boundary; profile/onboarding APIs remain out of scope.
- **Dependencies:** `github.com/go-chi/chi/v5`, `github.com/go-chi/httprate`, and `github.com/alexedwards/argon2id`; exact versions are in `src/go.mod` and `src/go.sum`. Technical choices are recorded in `docs/analysis-and-design/decisions/fg01-auth-runtime.md`.
- **Validation:** `TEST_DATABASE_URL=postgres://... go test -count=1 ./...`, `go vet ./...`, and `git diff --check` pass against disposable PostgreSQL 18. Integration coverage exercises registration transaction rollback, duplicate normalized emails, login/session lifecycle, disabled/expired/revoked sessions, role enforcement, logout failure, rate limiting, and migrations.
- **Review and limitations:** Owner stated the Jira/review/security approval gates were complete, but supporting references were not shared in this session. Independent code review, deployment configuration, trusted reverse-proxy policy, and browser UI validation remain pending. No production database was used.
- **Follow-up verification:** Race-detector tests cover concurrent duplicate registration; session-cookie parsing rejects malformed tokens. A compiled API process passed the registration/login/current-user/logout HTTP smoke sequence against a separate disposable database.

## 2026-11-17: Implement the FG02 content database (SCRUM-33)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Tạ Đức Dũng) | Edited by: Claude Code

- **Request:** Plan and implement the database part of FG02 from the reviewed FG02 data model and
  contract, then prepare it for a pull request to staging.
- **Tool:** Claude Code, Claude Opus 5.5.
- **Changes:** PostgreSQL 18 development service; `0001_users` shared baseline and `0003_content`
  migrations with uniqueness, check and composite foreign keys; embedded SQL migration runner;
  original seed content with synthesized fixture audio; schema tests; decision record and tasks.
- **Correction:** The assistant first assumed FG02 also covered the API and admin UI. The owner
  limited the task to the database; the unfinished UI was deleted and the API code was moved to a
  separate branch for handover instead of this pull request.
- **Validation:** `go vet` and `go test -v ./...` against PostgreSQL 18.6 in a clean checkout;
  results in `docs/test/fg02-database-test-results.md`. The seed was also loaded twice locally.
- **Review:** AI-generated work must be read and confirmed by the owner. Peer review, FG01 review
  of `0001_users`, and FG03/FG04 confirmation of `ON DELETE RESTRICT` remain pending.

## 2026-11-12: Create separate Spec Kit designs for FG01–FG04

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- **Request:** Use the installed Spec Kit workflow to create a separate spec and plan for each
  assigned Foundation function, rather than only shared overview documents.
- **Tool:** OpenCode, GPT-6.1 Sol Fast; one read-only research agent under the installed plan skill.
- **Workflow:** Read installed specify/plan skills; no extension hook registry exists. Run
  create-new-feature and setup-plan once per feature using the bundled template resolver.
- **Changes:** Four feature directories under `src/specs/`, each with spec, plan, research, data
  model, contract, quickstart and quality checklist. Preserve existing tooling and shared docs.
  Correct mapping to canonical Constitution IDs and refine durable diagnostic results and races.
- **Validation:** Run each feature's prerequisite check, Markdown lint, local link/attribution and
  placeholder checks, PDF exports and Git whitespace checks; record outcomes in
  `docs/test/foundation-speckit-validation.txt`. Application tests are not available or claimed.
- **Review:** AI draft content checks do not constitute human review. Jira, technical/content ADR
  approvals, independent review and runtime/staging evidence remain blocking gates.

## 2026-11-12: Draft Foundation specification and implementation plan

Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- **Request:** Specify and plan the Foundation packages assigned to Phúc, Dũng, Ngọc, and Thân;
  follow CONTRIBUTING and submit toward staging.
- **Tool:** OpenCode, GPT-6.1 Sol Fast.
- **Changes:** Add proposed scope, project structure, relational schema, API semantics, acceptance
  criteria, package ownership, dependencies, milestones, validation strategy, and release gates.
  Distinguish Foundation package identifiers from the proposal's product functional groups.
- **Baseline:** Read current staging CONTRIBUTING, PR template, requirements.txt, and Constitution;
  preserve the recorded stack, existing Spec Kit tooling, and milestone-only production releases.
- **Validation:** Markdown lint passes for all three changed Markdown files using the Super-Linter
  v7.4.0 Markdown rules; local document links and Git whitespace checks pass. Export both new
  documents and this log to PDF. Mermaid diagrams remain source listings in PDFs. Evidence is in
  `docs/test/foundation-doc-validation.txt`. No application implementation, API tests, educational
  validation, or peer approval is claimed.
- **Review:** Pending independent team review. Jira reference must be supplied before PR submission.

## 2026-11-07: Document cross-platform Spec Kit and Matt Pocock skills setup

Performed by:  Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Add a README under `src/` covering setup and usage on Linux, Windows, and macOS.
- **Tool:** Anti-Gravity.
- **Changes:** Document the checked-in baseline, prerequisites, pinned Spec Kit CLI setup,
  agent workflows, Bash and PowerShell commands, Matt Pocock's configuration skill, optional
  installation and updates, and troubleshooting. Link the guide from the project README.
- **Validation:** Check commands against the installed Spec Kit 1.3.0 CLI, installed scripts,
  and official upstream installation and skills CLI documentation. All eight local guide links
  resolve, and the documented counts match 38 Matt Pocock and nine Spec Kit skills. The Bash
  template-resolution smoke check passes; the local `pwsh` application alias is unavailable,
  so PowerShell 7 runtime verification is not claimed. Check Markdown and whitespace before
  committing. No shared setup or dependencies are changed.
- **Review:** Human peer review remains pending.

## 2026-11-07: Add macOS and Linux Spec Kit scripts

Performed by:  Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Supply Bash equivalents of the Windows PowerShell scripts for macOS users.
- **Tool:** Codex, using skill-creator guidance for the existing skills' platform command edits.
- **Source:** Six unchanged Bash scripts and the MIT license from `github/spec-kit` v1.3.0,
  commit `34a0d388eac671d656eb05b125ad3ed6056168ed`. Record their hashes in the core manifest.
  The installed PowerShell scripts match that release apart from integration command hints
  in two files. Preserve the PowerShell files and installation defaults.
- **Changes:** Add executable Bash entry points with LF line endings, document macOS usage,
  and show platform-specific commands in all nine Spec Kit skills. Add isolated workflow tests
  and a GitHub Actions matrix for macOS's `/bin/bash` and Linux. Merge the current `staging`
  into the PR branch, retaining its README updates alongside the macOS instructions.
- **Validation:** Bash syntax checks pass. Locally, 19 behavioral tests pass under Git Bash;
  preset composition is skipped on Windows because it requires POSIX Python paths and is
  covered by both CI runners. Verify Markdown, YAML, JSON, file hashes, and whitespace before
  committing. The skill validator rejects the upstream `compatibility` frontmatter field;
  preserve that existing metadata and verify all nine frontmatter blocks are unchanged.
- **Review:** Human peer review remains pending. GitHub Actions verifies the target platforms
  after pushing; local Windows checks alone do not establish macOS runtime compatibility.
- **CI follow-up:** All 20 tests passed on macOS Bash 3.2.57 and Linux, including preset
  composition. Super-Linter v7's commit-count comparison included unchanged documents after
  merging `staging`. Select actual PR files with the base-to-head Git diff and apply that filter
  to the tracked file list; retain all enabled validators and the existing push-event behavior.

## 2026-11-07: Refresh documentation and chore PR description

Performed by:  Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Write a commit message for the constitution update and the Project Plan and
  Vision Document additions; update the pull request description and name to document and chore.
- **Changes:** Refresh `PULL_REQUEST_chore-speckit.md` for the current branch scope and use
  `docs(chore): document and chore` to satisfy the repository's PR-title format.
- **Validation:** The refreshed PR Markdown passes the cached Super-Linter Markdown rules
  and its targeted Git whitespace check. GitHub Actions passes for existing commit `eeb1fd7`.
  Local document edits and PDF exports are not included in that CI result.
- **Review:** Peer review remains pending. Existing document edits are preserved; no commit
  history is rewritten and no new application tests are claimed.

## 2026-11-07: Commit and push project documentation

Performed by:  Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Commit and push the current changes on `chore/speckit`.
- **Changes:** Include the current Project Plan and Vision Document revisions, their PDF exports,
  the refreshed PR description, and existing AI-LOG edits. Remove trailing whitespace in this log.
  The constitution update is already committed in the branch history.
- **Validation:** Run Markdown lint and Git whitespace checks. PR Markdown passes; the Project
  Plan and Vision Document still have line-length, list-spacing, and table-spacing lint errors.
  Preserve the submitted document content and record these outstanding formatting issues.
- **Review:** Human review and CI for the new commit remain pending.

## 2026-11-07: Fix project document Markdown formatting

Performed by:  Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Resolve the 103 Markdown lint errors in the Project Plan and Vision Document.
- **Changes:** Wrap long prose, normalize list spacing, and add missing blank lines around tables.
  Represent four wide tables as HTML tables within Markdown so rows can span source lines without
  changing their displayed contents. Keep the shared lint rules enabled and unchanged.
- **Validation:** All 82 PR Markdown files pass the cached Super-Linter Markdown configuration;
  `git diff --check` passes. Compare the rendered HTML before and after normalizing whitespace:
  both documents retain identical content and structure, and all fenced blocks, including Mermaid,
  remain byte-for-byte unchanged. Existing PDF exports retain the same displayed content.
- **Review:** Human review remains pending. Local Markdown checks do not establish the new CI result.

## 2026-11-07: Translate Spec Kit learning evidence and attach learner images

Performed by:  Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Translate Vietnamese Markdown in `docs/speckit-learning-evidences/` into English
  and place each learner's matching image at the beginning of their report.
- **Changes:** Translate Vietnamese prose and example annotations, retain the existing English
  review, add matching images from `docs/images/speckit-learning-evidences/` below all five titles,
  and replace the group report's placeholder image links with existing learner images. Preserve
  student names, references, commands, and the distinction between completed and pending work.
  Add attribution and export all five reports to PDF alongside their Markdown sources.
- **Validation:** All five reports pass the cached Super-Linter Markdown rules. Verify the first
  image matches its report filename, all nine image references resolve, original reference URLs
  and Spec Kit commands remain present, and no Vietnamese prose remains outside student names.
  Generate PDFs from local HTML with embedded images using an isolated headless browser profile.
- **Review:** The learners must review the translations and their original learning claims;
  no training completion, practical test result, or peer approval is newly asserted by this edit.

## 2026-11-07: Commit and push Spec Kit learning evidence

Performed by:  Nguyễn Diệp Thân, Sử Trường Giang, Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Commit and push the current learning-evidence changes on `chore/speckit`.
- **Changes:** Add five English learning reviews and five learner images, including the video
  notes and official command overview in Nguyen Diep Than's review. Include the current AI log.
- **Validation:** All five reviews and this log pass the cached Super-Linter Markdown rules;
  learner image links resolve and match each report. Check staged whitespace before committing.
- **Review:** Student and peer review remain pending; GitHub Actions will validate the pushed commit.

## 2026-11-07: Review constitution dependency controls — Sử Trường Giang

Performed by: Sử Trường Giang (AI-assisted) | Reviewed by: Human developer (reported in source) | Edited by: Codex

- **Owner:** Sử Trường Giang.
- **Request:** "Evaluate my Constitution file. I want to lock it down completely so the AI writes code
  based exactly on manifest files (like package.json) instead of hardcoding '>=' versions. It must
  ask humans for new things."
- **Tool:** Gemini, as identified in the report metadata; the interaction table uses "AI Assistant".
- **Source:** `ai_-log.md`, first interaction dated 2026-11-07; project group: Group 2 - Little Bird.
- **Changes:** The AI evaluated the draft positively and proposed revisions to Technology Standards
  and the AI System Directive, using a "Zero-Tolerance" policy and a single source of truth for
  dependencies. The source reports replacing those sections to require project configuration reads,
  constrain unsupported dependency assumptions, and refer new choices to humans.
- **Validation:** The source provides no test commands or execution results. Its stated intent is
  strict configuration-based development; the reported changes are not new verification evidence.
- **Review:** The source declares human review under a "Default Deny" approach and alignment with
  the team's goal of controlling the codebase and architecture before repository integration.

## 2026-11-07: Review additional constitution guardrails — Sử Trường Giang

Performed by: Sử Trường Giang (AI-assisted) | Reviewed by: Human developer (reported in source) | Edited by: Codex

- **Owner:** Sử Trường Giang.
- **Request:** "Besides Technology Standards and AI Directive, are there any other loopholes I need
  to close to prevent AI from being creative?"
- **Tool:** Gemini, as identified in the report metadata; the interaction table uses "AI Assistant".
- **Source:** `ai_-log.md`, second interaction dated 2026-11-07.
- **Changes:** The AI identified three areas for additional rules: code quality through linter
  configuration, security through restrictions on hardcoded mock credentials, and testing through
  restrictions on inadequate mocks. The source reports integrating the proposed constraints into
  the Constitution's Code Quality, Security, and Testing sections.
- **Validation:** The source describes AI use as a governance sparring partner to identify gaps
  and draft "Mega-Prompt", "Zero-Tolerance", and anti-hallucination constraints. It records no
  automated checks or test results for these changes.
- **Review:** The source reports that the human developer reviewed and guided the suggested rules
  using a "Default Deny" approach before repository integration.

## 2026-10-31: Draft the Vision Document outline — Lê Trần Nguyên Ngọc

Performed by: Lê Trần Nguyên Ngọc (AI-assisted) | Reviewed by: Team members (reported in source) | Edited by: Codex

- **Owner:** Lê Trần Nguyên Ngọc.
- **Request:** "create vision document outline (in English). note what to put in each section"
- **Tool:** Google Gemini.
- **Source:** `ai_usage_log.md`, first interaction dated 2026-10-31; source group label: Little bird 2.0.
- **Changes:** Gemini provided a standard RUP/IEEE Vision Document outline and explained what each
  section should contain. The outline served as the foundational structure and template for the
  PA2 Vision Document.
- **Validation:** The source describes checking alignment with project goals and academic
  integrity, but provides no commands, test results, or named review evidence.
- **Review:** The source declares that team members reviewed, edited, and verified AI-generated
  content before including it in the final repository.

## 2026-10-31: Draft the English Markdown Vision Document — Lê Trần Nguyên Ngọc

Performed by: Lê Trần Nguyên Ngọc (AI-assisted) | Reviewed by: Team members (reported in source) | Edited by: Codex

- **Owner:** Lê Trần Nguyên Ngọc.
- **Request:** "complete the vision document in Markdown. notice me if any document required before
  do anything. all document must be written in English"
- **Tool:** Google Gemini.
- **Source:** `ai_usage_log.md`, second interaction dated 2026-10-31.
- **Changes:** Gemini translated the supplied Vietnamese project notes and core features into
  English and drafted a complete Vision Document in Markdown. The source identifies this as the
  initial PA2 draft and declares AI use for understanding the document structure, translating
  meeting notes, and formatting the text.
- **Validation:** The source reports subsequent team review, editing, and verification for
  consistency with project goals and academic integrity; it supplies no automated validation results.
- **Review:** Team review is reported in the source. This consolidation preserves that historical
  statement without recording a new review approval or independently verifying repository integration.
