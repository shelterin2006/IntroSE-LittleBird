# AI Assistance Log

## 2026-11-21: Prepare the PA3 submission package
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

- **Request:** Gather the PA3 deliverables and source from the local Little Bird repository and export the Markdown files to PDF.
- **Tool:** OpenAI Codex (GPT-6).
- **Work:** Exported the Git history, copied the tracked source and existing screenshot evidence, prepared Markdown/PDF pairs with rendered Mermaid diagrams, and assembled the Group 02 archive.
- **Open evidence:** The Sprint 3 meeting reports and Jira screenshots were unavailable in the local files reviewed. The use-case specification lists four uncaptured prototype screen items.

## 2026-11-20: Fix PR #12 CI, walkable map and missing learner profiles
*Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

- **Tool:** OpenAI Codex.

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

## 2026-11-19: Specify, implement, and test FG03 onboarding
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

### 1. Overview and Feature Metadata

This document records the primary prompts, prompt engineering strategies, AI-assisted modifications, human corrections, and verification evidence used to specify, plan, implement, and test **FG03 (Learner Onboarding and Diagnostic Assessment)** for **Little Bird (PA3-2026 / Sprint 3)**.

#### Metadata

- **Feature Identifier:** `FG03` (`001-fg03-onboarding-profile`)
- **Feature Name:** Learner Profile, Study Preferences & Diagnostic Assessment
- **Feature Owner:** Lê Trần Nguyên Ngọc (`Lengoc06`)
- **Reviewer:** Nguyễn Diệp Thân (Product Lead / Scrum Master)
- **Primary AI Assistant:** Google Antigravity (powered by Gemini 2.5 Pro)
- **Methodology:** Spec-Driven Development (SDD) via GitHub Spec Kit v1.3.0
- **Git Branch:** `feat/fg03-onboarding-profile`
- **Canonical Feature Spec Directory:** `src/specs/001-fg03-onboarding-profile/`
- **Frontend Codebase:** `src/frontend/` (React 19, TypeScript 6, Vite 8, Vitest)

---

### 2. Executive Summary of AI Assistance

During Sprint 3, AI assistance was utilized under a **Spec-Driven Development** workflow and governed by the team's Constitution and Team Contract:

1. **Specification & Requirements Framing:** Transforming high-level user stories into structured requirements (`FR-001` to `FR-010`) and measurable acceptance criteria (`SC-001` to `SC-005`), with strict anti-distraction guardrails (explicitly disabling Birdie AI during test execution).
2. **Architecture & State Planning:** Designing deterministic local score calculation, in-progress LocalStorage draft recovery, and mock schema definitions.
3. **Task Decomposition:** Structuring 33 granular tasks organized by User Story (`US1`–`US4`) and convergence gap closure.
4. **Implementation & Refinement:** Generating type-safe React components, Neon Night City cyberpunk styling (strict 10px cut corners, zero rounded corners), and a comprehensive Vitest automated test suite.
5. **Quality Assurance & Verification:** Resolving TypeScript compiler warnings, addressing DOM query collisions in Testing Library, and updating manual QA test cases (`TC-FG03-01` to `TC-FG03-10`).

---

### 3. Chronological Primary Prompts & Lifecycle Records

> **Note:** Spec Kit slash commands below were executed relative to the `src/` workspace root (where `specs/001-fg03-onboarding-profile/` resolves to `src/specs/001-fg03-onboarding-profile/`).

#### Phase 1: Feature Specification (`/speckit-specify`)

- **Date:** 2026-11-19
- **Tool:** Google Antigravity (Gemini 2.5 Pro)
- **Intent:** Specify new onboarding preferences (Daily Study Commitment and Learning Motivation) into `spec.md` with explicit anti-distraction guardrails.

##### Exact Primary Prompt

```text
/speckit-specify Update specs/001-fg03-onboarding-profile/spec.md to add two new onboarding fields during the Profile Setup / Goal Setting flow:
1. Daily Study Commitment (Study Time): Allow learners to select their available daily study time (e.g., 15 mins, 30 mins, 45 mins, 60+ mins/day).
2. Learning Motivation: Allow learners to select their primary reason for taking TOEIC (e.g., University Graduation, Job Application, Career Promotion, Self-Improvement) to provide context for future Birdie AI encouragement.
Update the User Stories, Functional Requirements, Key Entities (Learner Profile), and Acceptance Scenarios accordingly. Keep Birdie AI strictly disabled during the Diagnostic Assessment.
```

##### AI Changes & Outputs
- Updated `spec.md`:
  - Added User Story 1 & 2 requirements for study commitment (`FR-002`) and learning motivation (`FR-003`).
  - Added `FR-006`: Strict prohibition of Birdie AI during the Diagnostic Assessment.
  - Added `FR-008`: Prominent display of study commitment and motivation in the Goal Selection pact.
  - Added `FR-009`: Persistence of study commitment and motivation in `UserProfile` (`is_new_user = false`).
  - Defined Success Criteria `SC-002` (selection under 20 seconds) and `SC-004` (Skip Assessment under 1 minute).
  - Updated specification quality checklist (`checklists/requirements.md`).

---

#### Phase 2: Technical Planning & Mock Data Schema (`/speckit-plan`)

- **Date:** 2026-11-19
- **Tool:** Google Antigravity (Gemini 2.5 Pro)
- **Intent:** Establish the frontend architecture, container state transitions, LocalStorage draft recovery, and options data schemas for both new fields.

##### Exact Primary Prompt

```text
/speckit-plan Update specs/001-fg03-onboarding-profile/plan.md to include state management and mock data schema for dailyStudyMinutes and learningMotivation.
```

##### AI Changes & Outputs
- Updated `plan.md` & `data-model.md`:
  - Defined `DailyStudyMinutes` (`15 | 30 | 45 | 60`) and `LearningMotivation` union types.
  - Added schema for `src/frontend/src/services/mockData/onboardingOptions.json`.
  - Detailed state lifecycle across `step === 'profile'`, `'assessment'`, `'goal'`, and `'completed'`.
  - Documented LocalStorage key `littlebird_fg03_assessment_progress` including `profileDraft`.

---

#### Phase 3: Task Breakdown & Work Breakdown Structure (`/speckit-tasks`)

- **Date:** 2026-11-19
- **Tool:** Google Antigravity (Gemini 2.5 Pro)
- **Intent:** Decompose implementation into independent, testable tasks organized by User Story.

##### Exact Primary Prompt

```text
/speckit-tasks Regenerate specs/001-fg03-onboarding-profile/tasks.md to add UI components and validation tasks for selecting Daily Study Time and Learning Motivation.
```

##### AI Changes & Outputs
- Generated `tasks.md` with tasks `T001` through `T025`:
  - Phase 1: Setup (`T001`–`T003`).
  - Phase 2: Foundational models and mock options (`T004`–`T009`).
  - Phase 3: User Story 1 UI components, validation, and tests (`T010`–`T014`).
  - Phase 4: User Story 2 Assessment, Goal Selection pact, and persistence (`T015`–`T018`).
  - Phase 5: User Story 3 LocalStorage draft recovery (`T019`–`T020`).
  - Phase 6: User Story 4 Skip Assessment alternative flow (`T021`–`T023`).
  - Phase 7: Polish & validation (`T024`–`T025`).

---

#### Phase 4: Convergence Audit (`/speckit-converge`)

- **Date:** 2026-11-19
- **Tool:** Google Antigravity (Gemini 2.5 Pro)
- **Intent:** Automatically compare codebase against specification and plan to identify implementation gaps.

##### Exact Primary Prompt

```text
/speckit-converge
```

##### AI Changes & Outputs
- Identified missing frontend UI components for Daily Study Commitment and Learning Motivation.
- Identified missing persistence logic in `onboardingService.ts` and `onboardingStorage.ts`.
- Appended `## Phase 8: Convergence` to `tasks.md` with actionable gap tasks `T026`–`T033`.

---

#### Phase 5: Code Implementation & Test Engineering (`/speckit-implement`)

- **Date:** 2026-11-19
- **Tool:** Google Antigravity (Gemini 2.5 Pro)
- **Intent:** Implement all components, services, styling tokens, and automated test suites.

##### Exact Primary Prompt

```text
/speckit-implement
```

##### AI Changes & Outputs
1. **Types & Options:**
   - `src/frontend/src/types/onboarding.ts`: Added `DailyStudyMinutes`, `LearningMotivation`, `DailyStudyOption`, `MotivationOption`, `ProfileDraft`, `UserProfile`.
   - `src/frontend/src/services/mockData/onboardingOptions.json`: Added options presets with labels, icons, descriptions, and Birdie AI context.
2. **Design System & Styling:**
   - `src/frontend/src/styles/design-system.css`: Added `.choice-card`, `.lb-choice-grid`, `.choice-chip`, strictly enforcing zero rounded corners (`border-radius: 0`) and 10px cut corners (`clip-path`).
3. **Components & Pages:**
   - `src/frontend/src/components/onboarding/WelcomeForm.tsx`: Built study time chips, motivation cards, live preview in aside, and required validation.
   - `src/frontend/src/components/onboarding/GoalSelection.tsx`: Added Study Pact Summary card displaying selected study time and motivation.
   - `src/frontend/src/components/assessment/AssessmentTest.tsx`: Maintained distraction-free layout with Birdie AI completely absent from DOM.
   - `src/frontend/src/pages/Onboarding.tsx`: Wired container state, Skip Assessment flow, LocalStorage sync, and simulated DB save.
4. **Automated Vitest Tests:**
   - `src/frontend/tests/components/Onboarding.test.tsx`: Added comprehensive tests covering field selection, validation error, LocalStorage recovery, Skip flow, and payload persistence.

---

### 4. Human Oversight, Refinements, and Corrections

In accordance with Section 5.4 of the Team Contract (*"AI output is a draft. The member who uses it must read, understand, and test it"*), the following manual corrections and refinements were applied:

1. **TypeScript Compiler Warning (`TS6133`):**
   - *Issue:* In `GoalSelection.tsx`, an unused state setter `setSelectedMotivation` caused a compile error under strict mode (`noUnusedLocals: true`).
   - *Correction:* Replaced redundant state with direct evaluation from `profileDraft.learningMotivation ?? 'graduation'`.
2. **Testing Library Multiple Matching Elements:**
   - *Issue:* In `Onboarding.test.tsx`, querying `screen.getByText('45 mins/day')` failed because the text appeared both in the button chip and the live summary aside card.
   - *Correction:* Refined the assertion to `expect(screen.getAllByText('45 mins/day').length).toBeGreaterThanOrEqual(2)`.
3. **Design System Token Strictness:**
   - *Issue:* AI initially proposed standard CSS rounded pill shapes (`border-radius: 9999px`) for selection chips.
   - *Correction:* Overrode styles to strictly conform to project Constitution (`design-system.md` Rule 1.1: zero rounded corners, 10px cut corners via `clip-path: polygon(...)`).
4. **Anti-Distraction AI Boundary (`FR-006`):**
   - *Issue:* Verifying that Birdie AI is strictly absent during test execution.
   - *Correction:* Explicitly ensured no AI widget, trigger, or floating bubble exists in the DOM while `step === 'assessment'`.

---

### 5. Verification and Testing Evidence

All code and documentation produced through AI assistance were validated using automated and manual verification:

| Check | Tool / Command | Result | Notes |
| --- | --- | --- | --- |
| TypeScript Strict Check | `npm --prefix src/frontend run typecheck` | Passed (0 errors) | `strict: true`, no implicit any, no unused locals |
| Automated Vitest Suite | `npm --prefix src/frontend test` | Passed (15/15 tests) | Covers score calculation, validation, LocalStorage recovery, Skip flow |
| Production Build | `npm --prefix src/frontend run build` | Passed (97ms) | Clean production bundle generated in `dist/` |
| Spec Kit CLI Test Suite | `python3 src/.specify/tests/test_bash_scripts.py` | Passed (20/20 tests) | Validates Spec Kit script resolution and templates |
| Manual QA Scenarios | `docs/test/fg03-onboarding-manual-tests.md` | Verified (10/10 cases) | `TC-FG03-01` through `TC-FG03-10` documented and verified |

## 2026-11-17: Process ETS source after user confirmation
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

- **Tool:** OpenAI Codex.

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
*Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

- **Tool:** OpenAI Codex.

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

- **Tool:** OpenAI Codex.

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
*Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Huỳnh Thanh Phúc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

- **Owner:** Huỳnh Thanh Phúc (confirmed in chat).
- **Request:** Use Spec Kit and existing FG01 requirements to implement backend registration, sign-in/out, current identity, session authorization, and continue by using maintained libraries rather than hand-writing infrastructure.
- **Tool:** OpenCode, GPT-6.1 Sol.
- **Changes:** Add Spec Kit tasks; session/profile migrations; Go auth handlers, chi routing, Argon2id password hashing, httprate middleware, standard-library cross-origin protection, principal/role/ownership guards, API server composition, and deployment configuration. Added a minimal FG03 transaction-aware initial profile persistence boundary; profile/onboarding APIs remain out of scope.
- **Dependencies:** `github.com/go-chi/chi/v5`, `github.com/go-chi/httprate`, and `github.com/alexedwards/argon2id`; exact versions are in `src/go.mod` and `src/go.sum`. Technical choices are recorded in `docs/analysis-and-design/decisions/fg01-auth-runtime.md`.
- **Validation:** `TEST_DATABASE_URL=postgres://... go test -count=1 ./...`, `go vet ./...`, and `git diff --check` pass against disposable PostgreSQL 18. Integration coverage exercises registration transaction rollback, duplicate normalized emails, login/session lifecycle, disabled/expired/revoked sessions, role enforcement, logout failure, rate limiting, and migrations.
- **Review and limitations:** Owner stated the Jira/review/security approval gates were complete, but supporting references were not shared in this session. Independent code review, deployment configuration, trusted reverse-proxy policy, and browser UI validation remain pending. No production database was used.
- **Follow-up verification:** Race-detector tests cover concurrent duplicate registration; session-cookie parsing rejects malformed tokens. A compiled API process passed the registration/login/current-user/logout HTTP smoke sequence against a separate disposable database.

**Project:** Little Bird — English Learning Through a Virtual World.

**Scope:** FG01 work explicitly attributed to Huỳnh Thanh Phúc in the shared log.
This excludes other members' work and does not claim the shared FG01–FG04 design
entries as my individual work.

**Record provenance:** This log was compiled retrospectively from `AI-LOG.md`,
FG01 documentation and Git history. The original conversation transcript is not
available to verify individual prompts. The requests below are paraphrases, not
verbatim quotations. Test results come from existing records; they were not rerun
while preparing this document.

### 1. Tool and scope

- **Tool / model:** OpenCode — GPT-6.1 Sol.
- **Scope:** Registration, login, logout, current identity, session management
  and authorization checks for the FG01 backend.
- **Out of scope:** Frontend, profile editing APIs and FG03 onboarding.

### 2. What did I prompt?

**Main request — paraphrased from the log, translated into English:**

Use Spec Kit and the existing FG01 requirements to implement backend registration,
login, logout, current-user identity and session-based authorization.

**Follow-up direction — paraphrased from the log, translated into English:**

Continue implementation using maintained libraries rather than hand-writing
infrastructure for which suitable solutions already exist.

The original log combines these requests into one work entry. I have not split
technical steps into hypothetical prompts because the number and order of
messages are not documented. Verbatim prompts require the original chat export.

### 3. What did AI do?

#### Tasks and technical decisions

- Added Spec Kit tasks for FG01 implementation.
- Recorded runtime decisions in
  `docs/analysis-and-design/decisions/fg01-auth-runtime.md`.
- Added `github.com/go-chi/chi/v5` for routing,
  `github.com/alexedwards/argon2id` for password hashing and
  `github.com/go-chi/httprate` for rate limiting.
- Used Go's `net/http.CrossOriginProtection` for cross-origin checks.
- Recorded dependency versions in `src/go.mod` and `src/go.sum`.

#### Database and registration

- Added session and initial-profile migrations.
- Created accounts and initialized profiles in the same transaction, with
  rollback if profile initialization fails.
- Normalized emails and handled duplicate normalized addresses.
- Hashed passwords with Argon2id and restricted self-registration to learners.
- Did not automatically log users in after registration.
- Added only the initial-profile persistence boundary needed by FG01, not the
  full FG03 profile/onboarding functionality.

#### Login and session management

- Implemented login, current identity and logout.
- Used random session tokens, storing only their SHA-256 digests in PostgreSQL.
- Configured session cookies and validated malformed tokens.
- Rejected expired or revoked sessions and sessions belonging to disabled users.

#### Authorization and API protection

- Added identity, learner/admin role and resource-ownership checks.
- Tested `404` responses for access to another owner's resources.
- Rejected untrusted Origins.
- Applied rate limiting with `429` responses using the API error envelope.
- Used the direct TCP peer IP without automatically trusting `X-Forwarded-For`
  in the absence of a trusted reverse-proxy policy.

#### Server integration

- Integrated authentication components into the API server.
- Added configuration for session lifetime, Secure cookies, cookie domain and
  rate-limit budgets.
- Defaulted to Secure cookies in production; disabling Secure requires the
  development environment.

### 4. What did I do and decide?

The existing log records the following actions by me:

- Requested FG01 implementation based on Spec Kit and existing requirements.
- Directed AI to use maintained libraries instead of hand-writing infrastructure.
- Confirmed that I was the FG01 owner.
- Reported that Jira/review/security approval gates were complete, without
  supplying supporting references in the work session.

**Direction change:** I requested preference for maintained libraries. The
resulting implementation uses chi, argon2id and httprate. The available evidence
does not establish that a particular library was previously removed or that
specific custom infrastructure was replaced, so I do not claim those events.


### 5. Recorded verification and results

Source: `docs/test/fg01-auth-test-results.md`, identified as an OpenCode-assisted
draft. The results below are existing records, not new checks for this log.

**Recorded environment:** Linux amd64, Go 1.27.3 and PostgreSQL 18 in a disposable
test container. Integration tests used random schemas with cleanup after runs.
No production or staging database was used.

| Command | Recorded result |
| --- | --- |
| `TEST_DATABASE_URL=... go test -count=1 ./...` | Pass |
| `TEST_DATABASE_URL=... go test -race -count=1 ./...` | Pass |
| `go vet ./...` | Pass |
| `go build ./server/cmd/api ./server/cmd/migrate` | Pass |
| `git diff --check` | Pass |

Documented test scenarios include:

- Normalized registration, duplicate-email conflicts and learner-only roles.
- No implicit login after registration; rollback on profile initialization failure.
- Invalid-credential rejection and cookie-attribute checks.
- Login, current-identity and logout lifecycle.
- Rejection of revoked, expired and disabled-account sessions.
- Learner/admin authorization and cross-owner access.
- Untrusted-Origin denial and rate limiting with `429` responses.
- Session-digest migration constraints.
- Concurrent registration with the same email: one `201`, one `409`, and exactly
  one persisted user and profile; the suite passed with the race detector.
- Rejection of cookies with empty tokens, wrong lengths or noncanonical base64.

**Recorded HTTP smoke test:** The compiled API ran against a separate disposable
database after applying four migrations. Responses were registration `201`, login
`200`, current identity `200`, logout `204`, then current identity `401`.

### 6. File and commit references

| Commit | Description |
| --- | --- |
| `f48dcd1` | Add FG01 session and initial-profile migrations |
| `6017e2d` | Add chi, Argon2id and rate-limit libraries |
| `4d49988` | Implement authentication, authorization and tests |
| `c645745` | Integrate the API server with secure runtime configuration |
| `6ab7dc7` | Record Spec Kit tasks, runtime decisions and test evidence |

These commits list `fazeisfaze` as the Git author. Commit authorship alone does
not establish which code was handwritten or AI-generated.

Supporting documents:

- [FG01 runtime decisions](source/docs/analysis-and-design/decisions/fg01-auth-runtime.md).
- [FG01 test results](source/docs/test/fg01-auth-test-results.md).

### 7. Limitations and next actions

- Supply the original conversation if verbatim prompts are required.
- Attach Jira references and the approvals previously reported.
- Complete or provide evidence of the owner's code read-through and independent
  PR review; existing documentation still identifies these as required.
- Agree on a trusted reverse-proxy policy before using forwarded IP headers.
- UI, cross-browser, accessibility, live deployment and backup verification are
  not evidenced. Backend tests do not replace these checks.

## 2026-11-17: Implement the FG02 content database (SCRUM-33)
*Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Huỳnh Thanh Phúc, Tạ Đức Dũng, Lê Trần Nguyên Ngọc, Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Nguyễn Diệp Thân | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

- **Owner:** Nguyễn Diệp Thân.
- **Request:** Commit and push the current learning-evidence changes on `chore/speckit`.
- **Changes:** Add five English learning reviews and five learner images, including the video
  notes and official command overview in Nguyen Diep Than's review. Include the current AI log.
- **Validation:** All five reviews and this log pass the cached Super-Linter Markdown rules;
  learner image links resolve and match each report. Check staged whitespace before committing.
- **Review:** Student and peer review remain pending; GitHub Actions will validate the pushed commit.

## 2026-11-07: Review constitution dependency controls — Sử Trường Giang
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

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
