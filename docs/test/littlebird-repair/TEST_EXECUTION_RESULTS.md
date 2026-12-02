# Little Bird repair test execution results

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

## T006 checkpoint reconciliation and fresh local verification — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Source HEAD `b09f5791a0dd573c852ee741d94534c66ddfd893` on `feat/littlebird-toeic-repair`, with the pre-existing modified/untracked Repair work and this uncommitted codec test and evidence update. No commit, deployment, staging, production, or R2 access. Both Spec Kit checklists currently have all boxes checked (requirements 15/15; repair-review 40/40); CHK019 was already checked before this checkpoint and was not changed. The `src/.specify/extensions.yml` hook file is absent. Spec Kit prerequisite check passed using `SPECIFY_INIT_DIR=src` and the PowerShell script with `-ExecutionPolicy Bypass`.

| Checkpoint | Status | Actual basis / remaining gate |
| --- | --- | --- |
| T006-A | COMPLETE | Audited compiler, draft/lesson codec, authoritative row adapter, Admin `Service.Publish`, and importer `writeLesson`; supported flat Part 5, explicit groups, current schema 2 lesson envelopes, and legacy schema 0 decode. Prior ledger and this run record the code and commands. |
| T006-B | COMPLETE | `TestCompileTeachingOnlyAndMixedPublication`, `TestCompilePublicationRejectsIncompleteLessonWithoutOutput`, `TestCompilePublicationRejectsIncompleteGroupAndMissingResource`, and SQL `TestAdminPublishTeachingRowsAndMixed` pass. |
| T006-C | COMPLETE | `CompileStoredPublicationCandidate` loads persisted FG02 questions, options, keys, and ordered teachings for both consumers; `TestCompileDraftPublicationFlatFG02Question`, `TestSourceMetadataRoundTripAndDuplicate`, and importer/Admin SQL parity pass. |
| T006-D | PARTIAL | Explicit group/resource membership and private keys are tested. New `TestDraftCodecKeepsOrderedDefinitionsAndRejectsUnknownVersion` checks draft order, identity, resource body restoration, unknown version and malformed JSON. The full ambiguous/absent group identity and Parts 6/7 matrix is not yet demonstrated. |
| T006-E | PARTIAL | `TestImporterMixedDraftAndAdminPublishShareStoredCompiler` proves real SQL consumer parity for one injected Mixed Part 7 draft, including rejection of an empty teaching body and byte-identical private manifests. External Part tips parsing and all-composition entry-path parity remain open. Final transactional guarantees belong to T007. |
| T006-F | IMPLEMENTATION_GAP | Public lesson projection filters protected group resources and nested references, and active-attempt JSON/direct-resource tests pass. It has no phase-aware teaching payload or submitted-owner/assessment teaching projection; no claim of phase authorization is made. Delivery HTTP wiring remains with T023 where absent. |
| T006-G | PARTIAL | Teaching-only compile and schema 2 encode/decode are tested without graded groups. No completion, grade, XP or `after` unlock was added. Dependency on unfinished F and complete payload-level eligibility evidence remain open; downstream Start rules belong to T023/T008. |
| T006-H | MISSING_EVIDENCE | `TestReconstructedLegacyMixedEnvelopeRestoresSecrets` now verifies decode mechanics and secret restoration with a reconstructed schema 0 Mixed envelope; it is explicitly not a genuine persisted historical fixture. Existing question-only test is generated from `testsupport.ExpandedLesson()`. No genuine historical Mixed payload or pinned attempt/resource-byte baseline was found in repository files or Git history, so TC-INT-HISTORY-001 remains open. |
| T006-I | PARTIAL | Fresh T035 SQL package run passed, including importer. It predates only the new database-free codec tests. No source Part tips ingestion, genuine historical Mixed fixture, or complete retry/conflict regression was executed. T007 owns atomic rollback fault cases. |
| T006-J | PARTIAL | Local Go tests/vet/build, V6 guard, source-tree database comparisons, and diff check pass; T006 remains open because D–I gates above are incomplete. Hosted CI and staging are NOT_RUN. |

External tips ownership: pinned V6 §5 maps `study_guidance.part_tips` to one `tips_tricks`/`before` teaching per Part lesson. Repair research, T006's importer candidate integration, and T006-E/I consumer tests make source teaching ingestion a T006 acceptance dependency; T005 covers source ordinal/difficulty only. The genuine local `D:\\1_Study\\3.Year 3\\Semester_1\\Intro_Software\\ets2024-t01-full.zip` has SHA-256 `3F1EAD112698CD880A782D22E91054142C6CAE6BD5000A9E103C2B54B26FE65E`, manifest schema `2.0`, 103 groups and 200 questions, but **no** `study_guidance` field. The different ten-test FullTest-Grade bundle referenced by V6 §5 is unavailable in this workspace. Its actual `part_tips` JSON shape and authentic content cannot be inferred from this archive. No parser mapping or source-ingestion test was added; a fixture from that bundle is required before implementing the exact parser contract. The existing `smallExport` test data and injected Mixed teaching are synthetic, and neither verifies the ETS ten-test dataset.

Database-free commands from `src/` with `TEST_DATABASE_URL` and `DATABASE_URL` unset and workspace `GOCACHE`: `go test -count=1 ./server/modules/content ./server/modules/lessons/persistence ./server/modules/lessons/attempts ./server/modules/lessons/delivery ./server/cmd/importexam` PASS; `go test -count=1 ./server/...` PASS (SQL tests skipped without the URL); `go vet ./server/...` PASS; `go build ./server/...` PASS. After adding the two codec tests, `go test -count=1 ./server/modules/lessons/persistence ./server/modules/content ./server/cmd/importexam` PASS. The new tests were **not** part of the SQL run; they do not require SQL.

Fresh command `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1`: initial sandbox invocation failed before connecting because Docker API/config access was denied. Escalated local invocation PASS. Pre-SQL receipt: database `littlebird_local_test`, role `littlebird_t035`, PostgreSQL `180007`, schema `public`, empty catalog, loopback `127.0.0.1:55432`. `./database`, `./server/modules/content`, `./server/modules/lessons/persistence/postgres`, `./server/modules/lessons/attempts`, `./server/modules/lessons/delivery`, `./server/modules/auth`, `./server/cmd/api`, and `./server/cmd/importexam` PASS. Relevant SQL functions include `TestAdminPublishTeachingRowsAndMixed`, `TestAdminPublishCompilesPersistedDraftDefinition`, and `TestImporterMixedDraftAndAdminPublishShareStoredCompiler`. The workflow logged removal of container `littlebird_t035-fg04-db-1` and network `littlebird_t035_default`; its disposable target was not reused. No SQL tests were run after the pure codec test edit.

`C:\\Program Files\\Git\\bin\\bash.exe scripts/check-repair-schema.sh` PASS against `65c3bed66133c67f694c3450042f2eb98c2fc37a`. Direct `git diff --exit-code <V6> HEAD -- src/database`, merge-base `git diff --exit-code <V6>...HEAD -- src/database`, `git ls-files --others --exclude-standard -- src/database`, and `git diff --check` found no Repair schema or whitespace change. The guard also checked staged and unstaged migration/startup paths. T006 remains **INCOMPLETE**; T007 is **NOT_RUN** and not ready for its acceptance run.

## T006 Admin/importer real-consumer Mixed parity — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Source HEAD `b09f5791a0dd573c852ee741d94534c66ddfd893` plus uncommitted work. The owner checked CHK019; this entry does not claim or alter that independent review. The importer `writeLesson` and Admin `Service.Publish` now both call `CompileStoredPublicationCandidate`, which reloads authoritative FG02 questions, options, keys and teachings and invokes one compiler with explicit group metadata. `TestImporterMixedDraftAndAdminPublishShareStoredCompiler` uses the actual importer write path to persist a synthetic Part 7 Mixed draft with ordered pages and a tips teaching, then the actual Admin service to publish the same draft. The compiled private manifest bytes match. Both consumers reject the same invalid empty teaching body; after correction Admin publishes successfully. The first parity run exposed equivalent timestamps encoded as UTC and local offset; the compiler now canonicalizes creation time to UTC. This is real consumer-path evidence beyond the earlier helper-only test. The test injects a supported in-memory teaching into `importedLesson`; it does not prove the external export parser populates `study_guidance.part_tips` from a real source manifest.

Fresh `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1` **PASS** after the correction, including `./server/cmd/importexam` and the prior seven packages. Receipt before SQL: database `littlebird_local_test`, role `littlebird_t035`, PostgreSQL `180007`, schema `public`, empty catalog, loopback `127.0.0.1:55432`. The dedicated container and network were removed by the workflow. Earlier parity runs **FAIL** first on byte equality, then identified a timestamp offset mismatch; those failures were corrected, not relabelled as PASS. Database-free focused tests, `go test ./server/...`, `go vet ./server/...` and `go build ./server/...` **PASS** with workspace cache. No staging, production or real R2 access. T006 remains unchecked for its other gates, including external tips ingestion and historical Mixed evidence; T007 remains NOT_RUN.

## Revised Mixed-positive T006 implementation checkpoint — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Source HEAD `b09f5791a0dd573c852ee741d94534c66ddfd893` plus existing uncommitted work and this uncommitted checkpoint. The preceding T006 records below are historical executions under the superseded Mixed-rejection rule; their PASS results have not been rewritten or counted as Mixed-positive evidence. `CompilePublication` now validates teachings and graded groups independently and accepts valid Mixed content; the FG02 draft adapter reads both authoritative row sets, and actual Admin `Publish` uses it for versioned draft metadata and flat Part 5. Existing compiled legacy drafts with explicit groups are revalidated against current FG02 rows before publication. The importer still calls the same `CompilePublication` in its build and persistence paths. The learner lesson projection now omits protected resource descriptors and nested question references without changing the private manifest. These are local implementation observations, not full T006 completion.

Database-free command from `src/` with workspace `GOCACHE`: `go test -count=1 ./server/modules/content ./server/modules/lessons/content ./server/modules/lessons/persistence ./server/modules/lessons/attempts ./server/cmd/importexam ./server/modules/lessons/delivery` **PASS**. `go test ./server/...`, `go vet ./server/...` and `go build ./server/...` **PASS** with Go `1.27.3` selected by `src/go.mod`. Initial default-cache test invocation failed with Windows cache access denied before meaningful package tests; switching to workspace cache resolved it.

SQL workflow `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1`: first disposable run **FAIL** in `TestAdminPublishTeachingRowsAndMixed` because its Part 5 fixture had only three options; the test fixture was corrected to four. A fresh second disposable run **PASS** for `./database`, `./server/modules/content`, `./server/modules/lessons/persistence/postgres`, `./server/modules/lessons/attempts`, `./server/modules/lessons/delivery`, `./server/modules/auth` and `./server/cmd/api`. Each run verified `littlebird_local_test`, role `littlebird_t035`, PostgreSQL `180007`, schema `public`, empty catalog and loopback `127.0.0.1:55432` before SQL. The workflow removed its dedicated container and network after both runs; no staging or production database was contacted. The later pure Part/skill adapter check was added after the successful SQL run and passed database-free tests; that exact final source state has **NOT_RUN** SQL integration.

V6 guard **PASS** against `65c3bed66133c67f694c3450042f2eb98c2fc37a`; direct, merge-base, staged, unstaged and untracked `src/database` comparisons found no Repair change. `git diff --check` **PASS**. CHK019 remains unchecked for independent requirements review. Genuine historical persisted Mixed fixture provenance is unavailable in this checkpoint; only current/reconstructed shapes are evidenced, so TC-INT-HISTORY-001 and T006-H remain open. Complete phase-aware teaching projection, importer consumer parity with Admin for equivalent persisted Mixed inputs, and all remaining T006 checkpoint assertions are not yet verified. T006 remains **INCOMPLETE**; T007, hosted CI and staging remain **NOT_RUN**.

## T006 partial checkpoint — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Teaching-row follow-up: compared `src/database/migrations/0011_teachings.up.sql` with local `remotes/origin/feat/unified-database-v6` at `16e45f696adf46976ab53e45098767b3765dd46f` (no migration diff). The live GitHub URL/API was unavailable to this session, so this is local remote-ref evidence, not confirmation of the latest hosted branch head. FG02 `Publish` now reads `teachings` ordered by position and ID, compiles Teaching-only from the existing lesson-owned rows, and rejects any new draft containing both questions and teachings before publication. `TestAdminPublishTeachingRowsAndRejectMixed` PASS in a new T035 SQL run: verified `littlebird_local_test`, role `littlebird_t035`, PostgreSQL `180007`, empty public catalog, loopback `127.0.0.1:55432`. All seven SQL package suites in `run-t035-local.ps1` PASS; dedicated container and network removed. Historical mixed-manifest compatibility remains unverified, so T006 remains unchecked.

Follow-up T006-A on the same uncommitted HEAD: versioned `EncodeDraft`/`DecodeDraft` now carries ordered group and resource metadata in the existing JSONB-compatible payload shape, omitting question keys so FG02 rows remain authoritative. `PreparePublicationCandidate` decodes and checks draft identity/revision before calling the shared compiler. The importer now calls `CompilePublication` for validation and its stored payload. The Admin `Publish` transaction still uses its legacy validator and does not consume the draft envelope; the test named Admin/importer preparation exercises two shaped inputs through the shared helper, not the Admin HTTP/service path. `go test ./server/modules/content ./server/modules/lessons/persistence ./server/cmd/importexam` PASS; V6 guard PASS. T006 remains unchecked.

Further T006-A implementation: existing FG02 Admin `Service.Publish` now reads a persisted draft envelope, compiles against authoritative question rows, and replaces that draft payload with the compiled manifest inside its existing transaction. Legacy lessons without a draft envelope, including importer-created compiled drafts, retain the old validation path. `TestAdminPublishCompilesPersistedDraftDefinition` exercises the actual Admin HTTP/service path, rejection with draft status retained, and successful manifest readback. A fresh T035 isolated local receipt confirmed `littlebird_local_test`, role `littlebird_t035`, PostgreSQL `180007`, schema `public`, empty catalog, and loopback `127.0.0.1:55432`; seven SQL-backed package suites passed, including `./server/modules/content`. The dedicated container and network were removed by the workflow. The initial sandboxed Docker invocation failed before any connection because Docker access was denied; the approved workflow succeeded on retry with escalated local execution. No staging database was contacted. T006 remains unchecked pending its other checkpoints.

Source HEAD `b09f5791a0dd573c852ee741d94534c66ddfd893` plus uncommitted work. Database-free `go test ./server/modules/content ./server/modules/lessons/content ./server/modules/lessons/persistence ./server/modules/lessons/attempts ./server/cmd/importexam` PASS; `go vet` and `go build` for the same packages PASS. Tests cover FG02 flat Part 5 and explicitly grouped Part 3 adaptation, source identity and metadata, teaching-only compile/codec, mixed and empty rejection, and serialized active-attempt protected-resource filtering. Existing historical question-only envelope regression PASS. `scripts/check-repair-schema.sh` PASS against V6 pin `65c3bed66133c67f694c3450042f2eb98c2fc37a`; direct, merge-base and worktree `src/database` diffs empty; `git diff --check` PASS. The direct `bash` alias was unavailable, so the guard ran through `C:\Program Files\Git\bin\bash.exe`.

T006 overall remains **INCOMPLETE**: the existing FG02 draft persistence has no ordered group/resource definition or teaching row writer/loader, and current Admin `Publish` and importer writes do not consume the new adapter. The current `CompileDraftPublication` accepts explicit verified group descriptors but cannot reconstruct missing identity/version/page order from flat rows. Historical mixed-content decoding has not been verified against a repository historical mixed fixture. No SQL-backed test was run in this checkpoint, so PostgreSQL integration is **SKIPPED** and no new T035 receipt or cleanup is claimed. T007 is **NOT_RUN** because T006 is incomplete. Hosted CI and staging are **NOT_RUN**. A later full database-free `go test ./server/...`, `go vet ./server/...` and `go build ./server/...` also PASS, including the edited content, codec and HTTP packages.

## T005 Core metadata implementation — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Source HEAD at test time: `b09f5791a0dd573c852ee741d94534c66ddfd893` plus uncommitted Repair changes. T005 stores and reads authentic source ordinals and optional paired source difficulty/status in the existing V6 `questions` columns. Missing source difficulty remains null; no game level is inferred. Legacy updates preserve recorded metadata, and duplicate source numbers are rejected. Companion unit tests cover 1/200, 1/6, null, invalid pair/range and duplicate export ordinal. `go test -count=1 ./server/modules/content ./server/cmd/importexam` PASS with SQL disabled; `go vet ./server/modules/content ./server/cmd/importexam` PASS. A fresh T035 local receipt verified `littlebird_local_test`, PostgreSQL 18.7, empty public catalog and loopback binding before SQL tests. `go test -count=1` PASS in `./database` (5.982s), `./server/modules/content` (6.207s), `./server/modules/lessons/persistence/postgres` (4.880s), `./server/modules/lessons/attempts` (1.705s), `./server/modules/lessons/delivery` (0.781s), `./server/modules/auth` (4.566s) and `./server/cmd/api` (1.350s). The T005 metadata round-trip/duplicate test was included. The dedicated container and network were removed. Actual staging source difficulty coverage remains unverified.

## T030 exact client runtime verification — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Local host Node is v24.11.0 and correctly fails `node scripts/check-client-baseline.mjs`. The official `node:24.22.2-alpine` image resolved to `node@sha256:a34ab6d7f6f4813f4d0c5469d74685604b962fbdbf5793a7bc7b4998ecb867c8`. `docker build --target client-builder -f docker/Dockerfile -t littlebird-t030-client:local .` PASS, including clean `npm ci` and production build. In that image: baseline assertion PASS; Node v24.22.2; npm 11.19.1; `npm run typecheck` PASS; `npm test` PASS (11 files, 42 tests); `npm run build` PASS. The first full local image build passed, but revealed the floating `golang:1.27-bookworm` tag resolved to Go 1.27.4. The Dockerfile was then changed to `golang:1.27.3-bookworm` with a pre-download version assertion. The corrected full build result is recorded separately when complete. Hosted CI remains NOT_RUN; no image was pushed or deployed. This repository has no `npm run lint` script, so a separate frontend lint command is NOT_APPLICABLE.

The corrected `docker build -f docker/Dockerfile -t littlebird-t030-full:local .` PASS used `golang:1.27.3-bookworm` (`sha256:dc0963f32053e4bc451d24d87e3892d42d01021b61f093e98eb95c0352bb84b0`), and the pre-download version assertion passed. Direct container verification returned `go version go1.27.3 linux/amd64`. Local final image ID: `sha256:c0347fa038824ed62e7296de80e8cc86e018d7421703807521a012e88933e6f8`. The client and server builds completed; hosted PR-head CI remains a later review gate. No image was pushed or deployed.

## T035 verified local isolation — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

**PASS for the local SQL target gate.** Authorized command: `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1`. The new dedicated Docker Compose project `littlebird_t035` used the existing `postgres:18` image and `src/database/compose.yaml`, with tmpfs data and loopback binding `127.0.0.1:55432`. A read-only receipt before setting `TEST_DATABASE_URL` returned database `littlebird_local_test`, role `littlebird_t035`, PostgreSQL `server_version_num=180007`, schema `public`, no migration ledger and zero public tables. The random credential was generated in process and was not printed. `DATABASE_URL` and `FG04_DATABASE_URL` were unset for tests. The approved empty baseline was populated only inside random test schemas by the existing embedded V6 migration runner. Migration inventory contained 15 paired up/down versions, 0001–0008 and 0010–0016. No migration or automatic initialization file changed.

Actual `go test -count=1` results: `./database` PASS (5.262s); `./server/modules/lessons/persistence/postgres` PASS (4.078s); `./server/modules/lessons/attempts` PASS (1.583s); `./server/modules/lessons/delivery` PASS (0.713s); `./server/modules/auth` PASS (3.643s); `./server/cmd/api` PASS (0.921s). The existing tests supplied synthetic identities, lessons, world placements, manifests and attempts in isolated schemas; the development seed and real R2 were not used. The dedicated container and network were confirmed absent after `docker compose down -v --remove-orphans`; the temporary Go cache was removed. Source HEAD `b09f5791a0dd573c852ee741d94534c66ddfd893`; V6 pin `65c3bed66133c67f694c3450042f2eb98c2fc37a`. The schema guard and `git diff --check` passed; direct, merge-base and worktree database differences were empty.

This receipt is specific to this disposable invocation. Future SQL-backed tests must recreate and reverify the target immediately before running. New NEXUS Core MVP rules still need their own complete ten-slot positive and negative synthetic fixtures in their owning task tests; this run does not prove staging question-bank coverage, media/CORS behavior or future integrated journeys.

## T035 local isolation attempt — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

**BLOCKED; T035 remains open.** The user authorized a dedicated disposable local PostgreSQL 18 Docker database and existing V6 migrations in isolated local test schemas. Read-only inspection found `src/database/compose.yaml` already defines PostgreSQL 18 with loopback port 55432 and tmpfs storage. Existing database, FG01, API and FG04 SQL tests take `TEST_DATABASE_URL`, create random schemas, apply `database.Migrations` from `src/database/embed.go`, and drop those schemas in cleanup. The development seed is separate and is not a test prerequisite. Existing in-memory T004 fixtures and local media files remain independent of SQL and R2.

`docker info --format '{{.ServerVersion}}'` failed because `npipe:////./pipe/docker_engine` does not exist; no Docker Engine, local PostgreSQL connection or `psql` tool was available. No container, credential, SQL fixture, schema, database connection or cleanup operation was created or executed. Consequently database identity, PostgreSQL version, catalog, migration ledger, role isolation and cleanup could not be verified; **all SQL-backed tests are NOT_RUN**, not PASS. No synthetic fixture establishes actual staging NEXUS coverage. The test owner/DB operator must provide a working local Docker Engine, then execute the quickstart read-only receipt before any SQL-enabled command. Approval for local disposal was supplied by the user; no staging or production access was authorized.

Source pin `65c3bed66133c67f694c3450042f2eb98c2fc37a` remains the V6 reference. The local Repair HEAD is `b09f5791a0dd573c852ee741d94534c66ddfd893`; direct, merge-base and working-tree database checks and the schema guard were clean at this attempt. Migration files and automatic initialization were not edited.

## T030 partial local baseline evidence — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Official Node 24.22.2 distribution checksum source: `https://nodejs.org/download/release/v24.22.2/SHASUMS256.txt`; `node-v24.22.2-linux-x64-musl.tar.xz` SHA-256 is `d1601d1defdbb0f02963c89bd979e858aa97f0a3d08a55a1eeb4ddd2b8fa374a`. This records the published distribution artifact, not an approved Docker image digest or a locally verified container. CI and the Docker client stage now select/check 24.22.2 before frontend install or build. The manifest and lockfile declare TypeScript 6.0.3, React/React DOM 19.3.1, Vite 8.3.6, Phaser 4.2.1 and strict TypeScript; CI runs a direct assertion. The local `node scripts/check-client-baseline.mjs` correctly rejected Node v24.11.0 before installation. The local Go launcher reports 1.26.5; `src/go.mod` declares language 1.27 and toolchain 1.27.3. A clean Node 24.22.2 install, typecheck, frontend tests/build, Docker build, hosted CI and exact Go toolchain build were NOT_RUN here. T030 remains open until those checks produce actual evidence.

## T002 local schema-guard run — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Source HEAD: `b09f5791a0dd573c852ee741d94534c66ddfd893` with uncommitted T002 scripts and CI edit. `C:\Program Files\Git\bin\bash.exe scripts/check-repair-schema.sh` passed against pinned V6 `65c3bed66133c67f694c3450042f2eb98c2fc37a`. `C:\Program Files\Git\bin\bash.exe scripts/test-repair-schema.sh` passed: clean disposable repository accepted; unstaged, staged, untracked, embedded-inventory, Docker-entrypoint and committed migration drift rejected. `git diff --check` passed. The fixture used a temporary local Git repository and no SQL connection. This is local evidence for TC-INT-SCHEMA-001 and TC-INT-CI-001, not a PR CI result or a live database check. ShellCheck and hosted CI were not run locally.

## Initial execution ledger

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Generation status is **60 NOT_RUN**, with zero execution runs. This ledger records future actual outcomes. Append a row per run or retest and preserve earlier rows. Use BLOCKED only with a specific missing prerequisite, and PASS only with observed evidence.

| TC-ID | Run ID | Status | Actual result | Timestamp | Commit SHA | CI URL | Deployment / image ID | Evidence path | Bug ID |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [TC-FG01-LIST-001](TEST_CASES.md#tc-fg01-list-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-CREATE-001](TEST_CASES.md#tc-fg01-create-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-RBAC-001](TEST_CASES.md#tc-fg01-rbac-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-ROLE-001](TEST_CASES.md#tc-fg01-role-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-DEMOTE-001](TEST_CASES.md#tc-fg01-demote-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-DISABLE-001](TEST_CASES.md#tc-fg01-disable-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-REVOKE-001](TEST_CASES.md#tc-fg01-revoke-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-DELETE-001](TEST_CASES.md#tc-fg01-delete-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-RETAIN-001](TEST_CASES.md#tc-fg01-retain-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-LAST-001](TEST_CASES.md#tc-fg01-last-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-CSRF-001](TEST_CASES.md#tc-fg01-csrf-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG01-LOG-001](TEST_CASES.md#tc-fg01-log-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-DRAFT-001](TEST_CASES.md#tc-fg02-draft-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-STALE-001](TEST_CASES.md#tc-fg02-stale-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-MIX-001](TEST_CASES.md#tc-fg02-mix-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-PART-001](TEST_CASES.md#tc-fg02-part-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-MAP-001](TEST_CASES.md#tc-fg02-map-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-MAPNONE-001](TEST_CASES.md#tc-fg02-mapnone-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-COMPILER-001](TEST_CASES.md#tc-fg02-compiler-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-ROLLBACK-001](TEST_CASES.md#tc-fg02-rollback-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-P3P4-001](TEST_CASES.md#tc-fg02-p3p4-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-PASSAGE-001](TEST_CASES.md#tc-fg02-passage-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-TEACH-001](TEST_CASES.md#tc-fg02-teach-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG02-VOCAB-001](TEST_CASES.md#tc-fg02-vocab-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-DEFAULT-001](TEST_CASES.md#tc-fg03-default-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-DIFFICULTY-001](TEST_CASES.md#tc-fg03-difficulty-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-MAX-001](TEST_CASES.md#tc-fg03-max-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-COMPLETE-001](TEST_CASES.md#tc-fg03-complete-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-POOL-001](TEST_CASES.md#tc-fg03-pool-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-AUDIT-001](TEST_CASES.md#tc-fg03-audit-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-UNKNOWN-001](TEST_CASES.md#tc-fg03-unknown-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-NOOP-001](TEST_CASES.md#tc-fg03-noop-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-VERSION-001](TEST_CASES.md#tc-fg03-version-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-INVALID-001](TEST_CASES.md#tc-fg03-invalid-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-STALESTART-001](TEST_CASES.md#tc-fg03-stalestart-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG03-PLACEMENT-001](TEST_CASES.md#tc-fg03-placement-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-P02-001](TEST_CASES.md#tc-fg04-p02-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-P05-001](TEST_CASES.md#tc-fg04-p05-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-MEDIA-001](TEST_CASES.md#tc-fg04-media-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-QUOTA-001](TEST_CASES.md#tc-fg04-quota-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-EXPIRY-001](TEST_CASES.md#tc-fg04-expiry-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-INTERRUPT-001](TEST_CASES.md#tc-fg04-interrupt-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-FG04-GRADE-001](TEST_CASES.md#tc-fg04-grade-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-CORS-001](TEST_CASES.md#tc-int-cors-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-MEDIAFAIL-001](TEST_CASES.md#tc-int-mediafail-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-DISCLOSE-001](TEST_CASES.md#tc-int-disclose-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-HISTORY-001](TEST_CASES.md#tc-int-history-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-ISOLATE-001](TEST_CASES.md#tc-int-isolate-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-SCHEMA-001](TEST_CASES.md#tc-int-schema-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-DML-001](TEST_CASES.md#tc-int-dml-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-DRIFT-001](TEST_CASES.md#tc-int-drift-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-R2CLEAN-001](TEST_CASES.md#tc-int-r2clean-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-CI-001](TEST_CASES.md#tc-int-ci-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-DEPLOY-001](TEST_CASES.md#tc-int-deploy-001) | — | NOT_RUN | — | — | — | — | — | — | — |
| [TC-INT-ROLLBACK-001](TEST_CASES.md#tc-int-rollback-001) | — | NOT_RUN | — | — | — | — | — | — | — |

## Recording rules

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Use PASS, FAIL, BLOCKED, SKIPPED or NOT_RUN. Record actual observations rather than copying expected results. Mark unavailable fields as N/A with the reason where needed, such as a local run with no CI URL. For staging record deployment ID and immutable image digest. Link sanitized evidence and a bug ID for each failure or known defect. A failed assertion remains recorded when a retest passes.

## T006 simplified implementation, 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Baseline b09f579 is retained in the historical entries above. This run used HEAD 7c3d8a649b11585eab1fc2cffec2b5c39305a6cd plus the Spec 006 revision and uncommitted implementation. Historical outcomes remain unchanged. The owner superseded the external data and historical Mixed completion gates.

| Checkpoint | Status | Executed evidence |
| --- | --- | --- |
| T006-A/B/C | COMPLETE | Reused canonical compiler and authoritative FG02 rows. Existing compiler tests reran. |
| T006-D | COMPLETE | TestPublicationKeepsSyntheticGroupMembershipAndResourceOrder and TestDraftCodecKeepsOrderedDefinitionsAndRejectsUnknownVersion PASS. |
| T006-E | COMPLETE | TestImporterMixedDraftAndAdminPublishShareStoredCompiler and its Question-only and Teaching-only subtests PASS in T035. Equivalent inputs produced byte-identical JSONB. Admin now compiles compatible flat Part 5 drafts without a prior manifest. |
| T006-F/G | COMPLETE | TestTeachingAuthoringAndCanonicalPublication, TestServiceDeliversTeachingOnlyAndMixedLessons and TestTeachingOnlyDeniesGradedStarts PASS. LessonStudy test reads ordered content without a graded Start button. |
| T006-H | NOT_APPLICABLE | Teaching is new. Existing Question-only codec regression remains. |
| T006-I/J | COMPLETE | Local Go, client and disposable SQL checks below. |

Commands from src with a workspace Go cache: go test -count=1 ./server/..., go vet ./server/..., and go build ./server/... PASS. The later focused go test -count=1 ./server/modules/lessons/attempts PASS covers the new denial test.

The first powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1 run FAILED on legacy three-choice Part 5 publication and changed legacy validation assertions. The corrected run PASS in all eight SQL packages. Fresh receipt: littlebird_local_test, littlebird_t035, PostgreSQL 180007, public empty catalog, 127.0.0.1:55432. Both runs removed the disposable container and network. Listening drafts without explicit group metadata now return a draft-definition error after other legacy validation errors are corrected.

docker build --target client-builder -f docker/Dockerfile -t littlebird-t006-client:local . PASS (Node 24.22.2, TypeScript and Vite). docker run --rm littlebird-t006-client:local npm test -- LessonStudy PASS (14 tests). V6 schema guard, Spec Kit prerequisites and git diff --check PASS.

Part tips JSON mapping, authentic export coverage and staging question-bank verification are deferred. The importer accepts internal teaching rows. The local dataset shape was not inferred. TC-FG02-VOCAB-001 remains outside revised acceptance. T007 and the broader authoring and delivery tasks remain open.

## T006 review and staging dependency

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Local review used HEAD `7c3d8a649b11585eab1fc2cffec2b5c39305a6cd` plus the uncommitted T006 and Spec 006 changes. With both database URLs unset, `go test -count=1 ./server/modules/content ./server/modules/lessons/content ./server/modules/lessons/persistence ./server/modules/lessons/delivery ./server/modules/lessons/attempts ./server/cmd/importexam` passed. No new SQL receipt was issued. Prior T035 and frontend results apply to the earlier local working tree recorded above.

The V6 guard and direct and merge-base comparisons against `65c3bed66133c67f694c3450042f2eb98c2fc37a` passed. GitHub PR #1 is a draft with head `7c3d8a6` and staging base and common ancestor `f30deb22ffe698828d62bf1b66a06b3c0fd2b76c`. The prospective staging diff adds the inherited V6 migration pairs 0010–0016 as well as inherited database test changes. **BLOCKED for merge and staging startup.** DB owner handoff is pending for the approved V6 integration, target ledger/catalog, startup inventory, deployment hold and Prompt 10 controls under T033/T034.

**CI FAIL on the published head.** PR title lint rejects the `Draft:` prefix, backend runs show Go 1.27.4 against the 1.27.3 workflow assertion, and Markdown lint reports MD022 heading spacing. Client unit and frontend verification passed on that head. Build/push and deploy jobs were skipped. The local T006 changes have no hosted result. Jira linkage, explicit authorization for remote changes and an independent reviewer are pending.

## Spec 006 implementation continuation

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Source HEAD 7c3d8a649b11585eab1fc2cffec2b5c39305a6cd plus the existing uncommitted Spec 006/T006 work and this continuation.

| Task | Local disposition | Evidence |
| --- | --- | --- |
| T005 | IMPLEMENTATION_COMPLETE | importexam maps documented questions[].difficulty.level and review_status, preserves unknown values and favors reviewed data over estimates. TestBuildLessonsPreservesOptionalSourceDifficulty passes. The SQL parity fixture verifies stored metadata. Real export verification is deferred. |
| T006 | Existing implementation retained; collision fix verified | Importer upserts require matching parent ownership. The foreign question case in TestImporterMixedDraftAndAdminPublishShareStoredCompiler verifies rejection and transaction rollback. Teaching/option writes have the same parent predicate. T006-H remains NOT_APPLICABLE. |
| T010 | IMPLEMENTATION_COMPLETE | AudioPlayer and listening-state tests exercise retry before start, same-tab remount, and identity scoping. The browser marker does not enforce replay across tabs or devices. |
| T012 | IMPLEMENTATION_COMPLETE | useAttempt serializes writes to an original question while allowing separate questions to progress independently. AttemptStudy regression verifies request ordering. Existing ownership, independent grading, save/submit race and replay tests pass. |
| T013 | IMPLEMENTATION_COMPLETE | TestSelectDefaultUsesTenSlotsAndPrefersVerifiedPool and TestSelectDefaultSeparatesUnknownCoverageFromVerifiedShortage pass. Real pool inventory remains unverified. |
| T018 | PARTIAL | Real API routing with session guards, account list/create/update/revoke and last-admin serialization. TestAdminIdentityAndPaginationValidation and TestAdminAccountLifecycleAndLastAdminRace pass. Permanent deletion fails closed pending affirmative retention eligibility and dependency handling. T019 remains open. |
| T023 | IMPLEMENTATION_COMPLETE | Existing authorized Lesson reader and shared Teaching-only predicate, safe list classification, diagnostic selector filter, and guided legacy Start denial. TestTeachingOnlyStartHTTPReturnsReaderGuidance and DiagnosisPage tests pass. Prepared Starts remain T008. |

Go from src: go test -count=1 ./server/..., go vet ./server/..., go build ./server/... PASS. go test -race -count=1 ./server/modules/lessons/attempts ./server/modules/profile/nexus ./server/modules/auth PASS. Database-backed cases are skipped in the database-free invocations. Configured Node 24.22.2 Docker client build includes TypeScript and Vite and passed. docker run --rm littlebird-spec006-client:local npm test passed 46 tests across 13 files.

T035 command: powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1. Initial importer suite PASS. The interim run failed on Teaching-only HTTP fixture behavior because the memory adapter intercepted the shared eligibility rule. The corrected final run PASS in all eight SQL packages. Fresh local identity receipt: littlebird_local_test, littlebird_t035, PostgreSQL 180007, public empty catalog, 127.0.0.1:55432. Disposable container and network removed.

Remaining local implementation: T007, T008, T009, T011, T014, T015, T016, T017, T018, T019, T020, T021, T022, T024, T029, T031. T036 remains externally blocked pending authorization and private immutable storage capability. Protected tasks T025-T028 and T032-T034 were not executed. No new hosted CI, release or Converge evidence.

## Spec 006 continuation: revision, placement, prepared activities and editor

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Source HEAD 7c3d8a649b11585eab1fc2cffec2b5c39305a6cd plus the previously recorded uncommitted Repair implementation and this continuation.

| Task | Local disposition | Evidence and remaining work |
| --- | --- | --- |
| T007 | IMPLEMENTATION_COMPLETE | Revision-aware publication reuses T006, checks current authority, and updates status, manifest and placement in one transaction. TestPublishRevisionRollsBackPlacementFailureAndRejectsStale and TestPlacedPublicationAndSectorAccess pass. |
| T008 | PARTIAL | Lesson and NEXUS preparation and prepared Start are routed. Fixtures verify media filtering/deduplication, version drift and Teaching-only rejection. Private preflight byte delivery is still open. |
| T009 | IMPLEMENTATION_COMPLETE | LessonStudy and DiagnosisPage gate Start on preflight and playable bounded media. media-readiness.test.ts covers deduplication, zero assets, partial response denial and object URL cleanup. |
| T011 | PARTIAL | ImageZoomDialog covers Escape/focus return. Part 1/6/7 group layout reflows. Full Part-specific layout and browser viewport acceptance remain open. |
| T014 | PARTIAL | V6 FormStore and admin routes support expected-current revisions, synchronized refs and immutable snapshots. SQL stale publish/rebase and existing-snapshot tests pass. Concurrent admin publication and full route-level form journeys remain open. |
| T015 | IMPLEMENTATION_COMPLETE | Real NEXUS Start pins the current version and retains diagnostic semantics. SQL TestNexusFormExpectedCurrentAndImmutableSnapshot rejects stale Start, then grades and persists placement against the earlier 18-question fixture. |
| T016 | PARTIAL | PlanProvisioning is a read-only deterministic planner with checksum, no-op and coverage classifications. TestProvisioningPlanSeparatesUnknownCoverageAndNoOp passes. Operator CLI, approved apply and recovery implementation remain open. |
| T017 | IMPLEMENTATION_COMPLETE | DiagnosisPage prepares and starts the exact form revision through the real API and retains the existing sample path. Test exercises readiness and version propagation. |
| T018 | PARTIAL | SQL fixture verifies affirmative policy allows a disposable unreferenced account to be deleted and rejects a dependent account. The live router has no approved affirmative retention provider. |
| T019 | IMPLEMENTATION_COMPLETE | Account list, pagination, role/status, revoke and deletion feedback use the actual admin API. Tests cover endpoint shapes, privacy, restriction, stale authorization and clearing passwords. |
| T020 | PARTIAL | Draft GET/PUT supports revision checks and metadata, group and teaching changes. TestPatchDraftDefinitionPreservesUnmodifiedCollections passes. Revision-bound question authoring and fuller group edit coverage remain open. |
| T021 | IMPLEMENTATION_COMPLETE | FG06 map/location selection, atomic placement, ordered sector discovery, and placement checks for direct and Start routes. SQL TestPlacedPublicationAndSectorAccess confirms wrong Part rollback and archived placement denial. Placements above baseline level stay ineligible without authority from the owning progression contract. |
| T022 | PARTIAL | Revision-aware lesson editor adds Teaching, group/resource binding and placed publication. group-builder.test.tsx passes. Full editor acceptance and registration remain open. |
| T024 | PARTIAL | Account, authoring, preparation, NEXUS and world routes wired. Protected NEXUS form editor, private media route and integrated browser journeys remain open. |
| T029 | PARTIAL | Reuses approved existing media by ID/version. URL and private bytes are absent from candidate output. Live registration is disabled and the fake-backed registration path remains open. |
| T031 | PARTIAL | The available SQL regression ran and passed. Remaining integrated coverage depends on the open implementation tasks. |

From src with DATABASE_URL and TEST_DATABASE_URL unset: go test -count=1 ./server/..., go vet ./server/..., go build ./server/... PASS. The database-free run skips SQL integration cases. The Node 24.22.2 client build and npm test in the configured client-builder image passed 56 tests across 18 files. Earlier UI tests failed on jsdom modal support and a content-specific access message before correction.

Final powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1 PASS across all eight packages. Receipt before SQL: littlebird_local_test, littlebird_t035, PostgreSQL 180007, public empty catalog, 127.0.0.1:55432. Disposable container/network removed. Interim SQL runs exposed a package dependency cycle, a missing test import and non-UUID IDs in the NEXUS fixture. All were corrected before the passing run.

V6 schema guard and direct/merge-base source comparisons against 65c3bed66133c67f694c3450042f2eb98c2fc37a are clean. git diff --check PASS. Historical test executions remain intact. T036 and the protected release gates remain open. No Converge run or hosted verification for this working tree.

## Simplified MVP implementation batch, 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

| Task | Observed local evidence | Remaining acceptance |
| --- | --- | --- |
| T030-CI | Go setup selects 1.27.3 in test, lint and candidate builds. Local `go version` from `src/` confirms 1.27.3. Repair test documents pass Markdown lint with repository rules. | The broader local lint sweep reports errors outside Repair test documents. Remote PR title and exact-head checks are unverified. |
| T011 / T024-ATTEMPT | The attempt route renders shared Question components and all members of Parts 3–4 together. A diagnostic component test confirms leave cancellation, independent selection and the original ID on save. The existing Part 5 submit case reran. | Manual viewport matrix, media journey and full answer/exit/review matrix remain open. |
| T024-NEXUS | DiagnosisPage tests confirm displayed counts from preparation and replacement after stale Start. Delivery test confirms counts sum actual group membership. | Integrated browser and SQL journeys remain open. |
| T014 | Companion tests cover initial ten-slot validation, variable later group count and order, duplicate rejection, and required Listening and Reading. | Protected editor and concurrent publish evidence remain open. |
| T016-AUDIT | Planner regression confirms unchanged snapshots yield no-op and a changed pinned resource version requires review. | Operator CLI and authorized coverage audit remain open. |

With database URLs unset, `go test -p 2 -count=1 ./server/...` passed before the T014 revision change. After it, the focused NEXUS, delivery and API package rerun passed. The default cache was inaccessible and the default temporary drive ran out of space. The successful commands used workspace paths for both Go caches and temporary files. SQL-backed cases did not run.

In `src/client/`, `npm.cmd test` passed 58 tests across 18 files and `npm.cmd run build` passed TypeScript and Vite on Node 24.11.0. This run establishes local behavior only. The required Node 24.22.x build and full browser acceptance remain unverified. Protected access, migration execution and deployment were outside this run.

## MVP media, form editor and read-only tooling follow-up

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

- T008/T011 · a prepared lesson uses restricted playback. Companion tests verify the pre-start policy, playback interruption without replay, and image error followed by retry. Private-byte delivery remains partial.
- T014 · the admin editor loads complete groups from published lessons and requires review before rebase. Component and Go tests cover rebase tokens and reference-only candidate projection. The disposable API test confirms distinct revisions, one concurrent winner, retention of the losing draft, reordered variable-size membership and prior snapshot grading.
- T016-AUDIT · read-only audit and existing-bank dry run compile. `go test -p 2 -count=1 ./server/cmd/nexusprovision` passed with database URLs unset. Tests exercised wrong-target denial without connecting, exact media-version gating and unknown pool members. Approved fixture planning, a live source audit and apply/compensation remain open.
- A new T035 run passed all eight SQL packages. Receipt before tests: `littlebird_local_test`, role `littlebird_t035`, PostgreSQL 180007, empty public catalog, loopback `127.0.0.1:55432`. The disposable container and network were removed. No staging access was used.
- The configured Docker client builder passed on Node 24.22.2. The initial container test run ended with Docker reporting unexpected EOF. A network-disabled retry with `--maxWorkers=2` passed 60 tests across 19 files. Browser viewport acceptance and exact-head hosted CI remain open.

## MVP draft concurrency, pinned bytes and browser smoke

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

- T020 · the existing admin question create, update and delete routes accept the draft revision returned with the same question snapshot. The T035 route test confirms stale edits return 409 without modifying the question or its options and a refreshed edit succeeds. The fresh disposable run passed all eight SQL packages and removed the container and network.
- T008 · the pinned attempt byte route uses the existing owner, submission and exact version authorization before calling the injected fixture reader. The companion test confirms private no-store delivery of the exact bytes and denial before storage access. Private preflight and verified live provider registration remain open.
- T011/T024-ATTEMPT · Part 1 displays the photograph before audio. The attempt test confirms intentionally unanswered items, confirmed-answer retention during an uncertain submit, explicit status check and eventual result. The Part 5 save/submit regression passed.
- T024-BROWSER · `node .cache/mvp-chrome-smoke.mjs` passed at 1280×800 and 1024×800 using loopback fixture APIs. Parts 1–7 had no horizontal overflow, listening groups had one Play control, and the two-page passage had Escape dismissal and restored focus. The ten-display NEXUS fixture prepared actual synthetic image/audio bytes, reported 19 dynamic questions, persisted an answer in the fixture server, then submitted and displayed counts and placement. The review used fixture data. Real route/DB/provider browser acceptance remains open.
- Final Go 1.27.3 database-free `go test -p 2 -count=1 ./server/...`, `go vet -p 2 ./server/...` and `go build -p 2 ./server/...` passed. The Node 24.22.2 Docker build and network-disabled test run passed 61 tests across 19 files.
- T022 · the group editor can reorder question groups, members and passage pages. Companion tests confirm resource identities and versions survive page reordering and a format change receives a new draft group identity while retaining the original question IDs. The subsequent Node 24.22.2 Docker build and network-disabled test run passed 63 tests across 19 files. The full uploaded-content publication journey remains open.
