# FG04 Quickstart and Validation Guide
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

**Revised:** 2026-11-19. This runbook now records the automated implementation checks listed under “Executed implementation evidence”. It is not browser/manual, educational-review, independent-review, staging or release acceptance evidence.

## Current Design Validation
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

From repository `src/`, resolve this feature explicitly without changing the current branch:

```powershell
$env:SPECIFY_FEATURE_DIRECTORY = 'specs/004-fg04-lessons-validation'
./.specify/scripts/powershell/check-prerequisites.ps1 -Json -RequireSpec -RequireTasks -IncludeTasks
```

Equivalent Bash command:

```bash
SPECIFY_FEATURE_DIRECTORY=specs/004-fg04-lessons-validation bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec --require-tasks --include-tasks
```

An execution-policy restriction may require the repository-approved process invocation on Windows. These commands only resolve design artifacts; they do not run feature tests. Read spec.md acceptance/traceability together with plan.md, data-model.md, contracts/http.md and tasks.md.

## Stage A: Backend Without Database (T001-T025)
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

Review interfaces/scope/toolchain first. Implement domain structural validation, grouped public projection, pure grader, start/read/save/submit and resource authorization through transaction interfaces and explicit memory test fixtures. Inject trusted identity in tests; never ship a production bypass. A memory adapter may serialize writes and roll back copies; it loses state after process restart.

The shared module is `src/go.mod`. From `src/`, the verified baseline commands are `go test ./...` and `go build ./...`; format changed Go files with `gofmt -w <files>`. Use `go test -race ./...` when the host/toolchain supports the race detector. The 2026-11-18 pre-FG04 baseline `go test ./...` passed on Windows/amd64 with Go 1.27.3. That baseline is not FG04 acceptance evidence.

Demonstrate browse -> start -> save -> navigate/read -> submit -> read with no running database. Reload means another request against the same running process. Check all-format projections/negative descriptors and diagnostic stub contract tests separately from real FG03 integration. This checkpoint does not establish SQL locks, persisted recovery or full-story acceptance.

FR-031 tests use only clearly labelled synthetic 101-entry tables. Run `go test ./server/modules/lessons/grading -count=1` to check full-section boundaries, approved short-sample half-up extrapolation, unanswered denominators, missing/malformed/wrong-form tables, single-question refusal, absent skills and total omission. No production conversion table or official-score claim is supplied by these fixtures.

For an isolated local memory run, execute `go run ./server/cmd/fg04dev` from `src/`. It binds only to `127.0.0.1:8081`; set `FG04DEV_PORT` to another local port if needed. State is lost whenever the process stops. The harness starts anonymous and accepts only the fixed request header `X-FG04-Test-Persona: learnerA`, `learnerB` or `admin`. For example:

```powershell
curl.exe -H "X-FG04-Test-Persona: learnerA" http://127.0.0.1:8081/api/v1/lessons
curl.exe -X POST -H "X-FG04-Test-Persona: learnerA" http://127.0.0.1:8081/api/v1/lessons/fg04-expanded-lesson/attempts
```

No header means 401; `admin` demonstrates the learner-only 403; an unknown persona is rejected. This selector is request-scoped and unavailable in `server/cmd/api`. It is not real login, session, CSRF or FG01 acceptance evidence.

## Stage B: Database, Adapters and Seed (T026-T040)
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

Agree PostgreSQL/driver/migration versions and actual FG01/FG02/FG03 source schemas. Provision an isolated disposable database, apply owned migrations in dependency order, connect SQL adapters without rewriting application services, then load explicitly requested development/test content through FG02's approved path. Do not auto-seed production; seed refuses production before writes and reruns without duplicate or unrelated-data changes.

Keep FG03 baseline two lessons/six items separate from expanded FG04 fixtures. Every expanded positive fixture has original/licensed media, rights/review records, supported classifications, exact option counts, complete standard groups or declared resource-complete subsets and valid version references. The minimum full speaker-count set is ten groups/22 questions plus negative/document/competency variants, as described in spec.md; this is not a production-bank target.

Use independent real database connections and deterministic barriers for concurrency. Close/reopen the service and database connections to prove confirmed answer/result/resource history survives restart. The implemented PostgreSQL tests cover these FG04-owned behaviors. The `foundation-v1` FG03 placement adapter and the FG01 session/ownership/origin matrix now run through the real PostgreSQL transaction and production route composition; the full browser E2E and human acceptance gates remain separate.

## Stage C: UI and Acceptance Matrix (T041-T050)
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

Each row is **Not run** until actual evidence exists.

| Cases / requirements | Procedure and expected outcome | Status |
| --- | --- | --- |
| AC1-01; FR-001 | Filter published lessons, stable pages/order; drafts/archives hidden; empty state shown | Not run |
| AC1-02/03; FR-013-015 | Open Parts 1/2; correct photo/audio and 4/3 labels; no spoken text/transcript in nested data/metadata | Not run |
| AC1-04/05; FR-016/017 | Open both speaker counts and talk groups; 3 questions share audio; referenced graphics available | Not run |
| AC1-06/07; FR-018/019 | Select Part 5/6 word/phrase/sentence choices; preserve layout/blank binding; other blank answers unchanged | Not run |
| AC1-08/09; FR-020/028 | Read single/double/triple documents together; cross-passage access/order and four insertion marker choices correct | Not run |
| AC1-10/12/13; FR-010/025/026 | Fail audio/image/graphic fetch, retry; keyboard play/pause/resume/replay in lessons; enforce approved diagnostic policy | Not run |
| AC1-11; EC-01/02/03/08 | Invalid counts/duplicates/keys/classifications/groups/resources/markers/rights/review fail start with no partial write | Not run |
| AC2-01/02/04; FR-003/004/027 | Save/navigate/reload; change one blank only; fail/lose responses and retry without false success/stale overwrite | Not run |
| AC2-03; EC-04; FR-002/029 | Guest/nonlearner/two learners; direct/nested/resource/cache/metadata access leaks nothing; no private mutation | Not run |
| AC2-05/06; FR-009/030/035 | Replace/archive source; existing manifests/media/options/results unchanged; standard membership or declared subset intact | Not run |
| AC3-01/03/04; EC-06; FR-005/031-033 | All correct/incorrect/mixed/unanswered; exact reconciled overall/skill/Part counts, absent not_assessed/null accuracy | Not run |
| AC3-02/06; FR-007/034 | Submit and review original selected/correct answers, transcripts, spoken text, explanations and evidence; later reads unchanged | Not run |
| AC3-05/08; EC-05/07; FR-006 | Concurrent submit/save/archive with injected result/placement failure; one complete result or rolled-back retryable state | Not run |
| AC3-07; FR-008 | Identical lesson/diagnostic versions/selections give same base grades and one stored FG03 placement | Not run |
| NFR-002 | Restart actual service and connections; confirmed saves, original resource versions and results persist | Not run |
| NFR-003/004 | Desktop latest-two versions where available; 1280x800/1024 width, no horizontal scrolling, >=24px text, >=4.5:1 contrast, focus/noncolour status | Not run |
| NFR-005 | Agree measurement workload/percentile/device/network then record audio/navigation/API latency/errors | Not run |
| FR-022/023/036; SC-009 | FG02 reviewer confirms educational rationale, distractors, audio/transcript agreement and lawful usage, separately from structural checks | Not run |

## Evidence and Completion
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

Record commands, tested commit/build, environment, fixture IDs/versions, OS/browser/viewport, expected/actual outcomes, concurrency ordering and failures in the agreed `docs/test/` area. Link all FR-001-FR-036/SC-001-SC-009 through spec.md's traceability; include human content review references. Do not mark keyboard/cross-browser/performance results from documentation inspection.

T049 covers AI-log/document/export handoff; writing repository-root AI log or docs outside this source workspace requires authorized access. Task branches/independent review/staging checks, backup/restore, migrations and production seed policy follow the Constitution. No release clearance or completed Jira task is inferred here.

## Disposable PostgreSQL Commands (2026-11-19)
Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

The local integration baseline uses PostgreSQL 18 and pgx v5.13.0. From `src/`:

```powershell
$env:FG04_DB_PASSWORD = '<local-only-password>'
docker compose -f database/compose.yaml up -d
$env:DATABASE_URL = 'postgres://littlebird_fg04:<local-only-password>@127.0.0.1:55432/littlebird_fg04?sslmode=disable'
go run ./server/cmd/migrate
$env:APP_ENV = 'development'
go run ./server/cmd/seedfg04
```

Set `TEST_DATABASE_URL` only to a disposable database before PostgreSQL integration tests. Tests
create and drop isolated schemas. Never use staging, production or a shared developer database.
Stop and discard this tmpfs-backed service with `docker compose -f database/compose.yaml down`.
There is intentionally no automatic production seed path.

## Executed Implementation Evidence (2026-11-19)
Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

Environment: Windows/amd64, Go 1.27.3, PostgreSQL 18 disposable Docker container and Node.js 24.11.0. The installed Node version is below the repository's required 24.22.x line, so npm emitted an engine warning; the checks nevertheless completed successfully and must be rerun on the approved Node baseline before release.

From `src/`, the following completed successfully against the disposable database:

```powershell
go run ./server/cmd/migrate
$env:APP_ENV = 'development'
go run ./server/cmd/seedfg04
go run ./server/cmd/seedfg04  # idempotent rerun
$env:TEST_DATABASE_URL = 'postgres://...disposable...'
go test -race ./...
```

The race-enabled suite passed all packages, including migration constraints, SQL content delivery, start/archive races, answer replacement/restart recovery, simultaneous submissions, save/submit locking, injected result/placement rollback and immutable result/estimate replay. The database container and its tmpfs data were removed afterward.

The FG04 branch was then merged with `origin/staging` at `bec1ae5` (merge commit `dc975b7`). The
production API composition now mounts FG04 delivery/attempt routes behind FG01's database-backed
session middleware while retaining FG02's admin role guard. A SQL-backed router integration test
passes for real learner sessions, admin denial on learner routes, owner/non-owner attempt access,
cross-origin mutation denial, identity header/body spoofing, expired/revoked sessions and disabled
accounts. This is concrete T039 and partial T054 evidence; it does not complete T040/T054 because
the all-format HTTP journey, approved FG03 diagnostic adapter/playback contract and full resource
matrix remain pending.

From `src/client/`:

```powershell
npm.cmd test
npm.cmd run build
```

Vitest passed 21/21 component cases across three files. These cover nine format renderers, label-only Parts 1/2, document/insertion structure, keyboard selection, protected resource retry, database/storage-ready audio URL loading, play/pause/resume/replay keyboard logic, restricted-mode replay suppression, browser media retry, confirmed reload, failed-save retry, stale response suppression, foreign-attempt denial, post-submit refusal, immutable feedback, not-assessed categories, diagnostic placement, reference-only estimates and unavailable/short-sample disclosures. TypeScript strict checking and the Vite production build passed. T041-T046 and T057 are implemented using the established in-client design rather than Figma. Full browser E2E with real codecs/devices and cross-browser/viewport/contrast measurement remain pending under T047-T050.

The follow-up database run used `go test -count=1 ./...` with `TEST_DATABASE_URL` set to the disposable PostgreSQL 18 instance. All packages passed, including `TestPostgresAllFormatJourneySurvivesReloadArchiveAndReplay`, atomic FG03 placement persistence/replay, and the real FG01 session/role/ownership/origin matrix. This completes the automated implementation evidence for T037, T040 and T054; it is not independent review, staging, deployment, human educational review or release approval.

## Automated Requirement Traceability (2026-11-19)

`Automated` means the cited local suite passed against the disposable database where applicable. `Partial` means the machine-verifiable slice passed but a named human/browser/release gate remains.

| Requirement | Evidence | Status |
| --- | --- | --- |
| FR-001 | delivery service/HTTP tests; all-format SQL journey | Automated |
| FR-002 | projection, submit HTTP and resource authorization tests | Automated |
| FR-003 | SQL start/save/reload and immutable manifest tests | Automated |
| FR-004 | save validation, owner denial and foreign-option SQL constraints | Automated |
| FR-005 | deterministic grader tables and all-format journey | Automated |
| FR-006 | concurrent submit/save plus rollback/retry/replay tests | Automated |
| FR-007 | grading aggregates, feedback serialization and UI feedback tests | Automated |
| FR-008 | lesson/diagnostic grade parity and atomic `foundation-v1` placement tests | Automated |
| FR-009 | archive/start race and archived-attempt reload tests | Automated |
| FR-010 | component loading/error/retry/save/submitted/keyboard states | Partial: manual accessibility pending |
| FR-011 | content classifier/level validation and catalog tests | Automated |
| FR-012 | all nine single-choice formats and invalid answer-type validation | Automated |
| FR-013 | option-count/order validation tests | Automated |
| FR-014 | Part 1 label-only projection and UI renderer tests | Automated |
| FR-015 | Part 2 label-only projection and UI renderer tests | Automated |
| FR-016 | conversation group/resource/speaker fixture tests | Automated |
| FR-017 | short-talk group/resource fixture tests | Automated |
| FR-018 | Part 5 blank/predefined-option renderer and validation tests | Automated |
| FR-019 | Part 6 mapping, isolated save and SQL reload tests | Automated |
| FR-020 | single/double/triple passage and insertion renderer tests | Automated |
| FR-021 | grouped immutable manifest/resource reference tests | Automated |
| FR-022 | FG02 SQL content adapter/import and structural metadata tests | Automated |
| FR-023 | structural review-record enforcement | Partial: human educational/rights approval pending |
| FR-024 | invalid/unavailable descriptor and no-partial-membership tests | Automated |
| FR-025 | audio keyboard playback/replay component tests | Automated |
| FR-026 | restricted diagnostic playback suppression test | Automated |
| FR-027 | navigation, retained selection and save-state tests | Automated |
| FR-028 | document/blank/insertion structure and order tests | Automated |
| FR-029 | public/nested/resource disclosure and cache-header tests | Automated |
| FR-030 | archived original manifest/result/resource persistence tests | Automated |
| FR-031 | full/short/missing/single/absent estimate tests plus UI disclosure | Automated with synthetic tables |
| FR-032 | mutually exclusive count reconciliation tests | Automated |
| FR-033 | skill/Part assessed and not-assessed category tests | Automated |
| FR-034 | owner-only stored feedback/review resource tests | Automated |
| FR-035 | standard/subset membership validation tests | Automated |
| FR-036 | positive/negative project-authored fixture suites | Partial: human content acceptance pending |
| SC-001 | all-format PostgreSQL journey plus component renderers | Automated; browser E2E pending |
| SC-002 | exact grader and diagnostic placement boundary tests | Automated |
| SC-003 | concurrency, rollback, retry and immutable replay tests | Automated |
| SC-004 | access/disclosure/resource matrix tests | Automated; browser cache inspection pending |
| SC-005 | format/group fixture and renderer coverage | Automated |
| SC-006 | SQL constraints, restart and race tests | Automated |
| SC-007 | grade parity, placement and estimate disclosure tests | Automated |
| SC-008 | keyboard/status/component behavior | Partial: cross-browser/viewport audit pending |
| SC-009 | fixture provenance/review-record checks | Partial: authorized human review pending |
