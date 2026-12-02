# Feature 006 MVP validation report

Date: 2026-12-02 (Asia/Saigon). Feature branch: `feat/littlebird-toeic-repair`. This report distinguishes local fixture validation from real-data acceptance.

## Passed tests

- Backend: `go test -p 2 -count=1 ./server/...` and `go vet -p 2 ./server/...` passed with workspace cache and database URLs unset. SQL cases are skipped in this run.
- Client: `npm.cmd test -- --maxWorkers=2` passed 63 tests in 19 files. `npm.cmd run typecheck` and `npm.cmd run build` passed.
- Isolated database: `scripts/run-t035-local.ps1` passed all eight configured packages after the staging merge conflict was resolved. The runner verified `littlebird_local_test`, role `littlebird_t035`, PostgreSQL `180007`, an empty public catalog and loopback binding `127.0.0.1:55432` before testing. It removed its container and network afterward. Earlier merge attempts failed the synthetic published re-import case; they were corrected before the passing run.
- The V6 guard passed before the staging merge. The merged staging branch adds migration 0017; the guard baseline was advanced to the exact staging commit to protect the inherited migration and existing files. Its post-commit check remains pending.

## Failed and unexecuted tests

| Check | Status | Reason |
| --- | --- | --- |
| Initial Go invocation | Environment failure, resolved | Default Windows Go cache denied access; workspace cache passed. |
| Separate `frontend/` package tests | Unexecuted | Vitest is not installed in that package. Feature 006 app tests ran under `client/`. |
| Markdown lint | Unexecuted | Local `npx --no-install` lint invocation did not complete. |
| 1280×720, 1366×768, 1920×1080, and narrow browser viewports | Unexecuted | Headless Chrome failed before rendering due to GPU process failure; Edge failed on profile/Crashpad access. No screenshots were captured. |
| Browser console and failed network requests | Unexecuted | No rendered browser session was available. |
| Real imported data and protected staging | Unexecuted | No protected database, object store, or deployment was accessed. |

## UI/UX defects

**MVP-006-01 (P0): prepared media is discarded at Start.** Reproduce with a prepared lesson or NEXUS form containing audio or images: complete preparation, press Start, then revisit a shared group. `DiagnosisPage` and `LessonStudy` keep downloaded bytes in a page-local map and revoke its object URLs on unmount. `AttemptStudy`/`ResourceView` then fetch each resource again, and group remounts repeat the request. This is code-path evidence; browser request counts remain unmeasured. It breaks guaranteed reuse of the preloaded bytes. See `client/features/diagnostic/DiagnosisPage.tsx`, `client/features/lessons/LessonStudy.tsx`, and `client/features/lessons/QuestionGroup.tsx`.

No visual defect or screenshot is claimed.

## Remaining gaps and external dependencies

- Open tasks include private preflight/provider wiring, complete browser journeys, uploaded-content authoring, form provisioning apply, integrated V6 regression, exact-head CI, and release gates. See `tasks.md`.
- Authentic FullTest-Grade source content and Part tips shape, authorized pool coverage, immutable media-provider behavior, and protected staging identity require separate evidence. The staging branch's documentation reports a data load; this validation did not independently test that data.
- Durable Teaching-only completion remains an open product decision. Its reader must not create a graded attempt or XP.

## Prioritized bug-fix backlog

1. P0: Preserve usable media bytes across Start and attempt navigation; reuse each ID/version and verify request counts and offline-after-Start behavior in a browser.
2. P0: Complete private preflight/provider wiring and run the NEXUS plus Parts 1–7 viewport, console, network, and screenshot matrix.
3. P1: Verify uploaded draft-to-learner and importer parity using isolated V6 fixtures; audit authentic data before real-data acceptance.
4. P1: Run Markdown lint and required hosted CI on the exact PR head.

## Final MVP readiness

**Not ready for MVP acceptance.** Unit, build, type, vet, and isolated SQL checks pass. Media reuse, integrated browser acceptance, provider behavior, and real-data evidence remain open. No protected database was accessed and no deployment was performed.

## Staging access audit, 2026-12-02

- `luongcode.zip` describes staging DB access through `https://db-littlebird.shel.id.vn` (Adminer) after Cloudflare Access email OTP. It does not provide an authenticated session or a read-only database connection for this validation run. The archive also contains R2 credentials; these were not used, logged, or committed.
- An unauthenticated HEAD request to `https://staging-littlebird.shel.id.vn/health` returned HTTP 302 to Cloudflare Access. App/API and Adminer UX were not reached. No staging database query, migration, seed, upload, or deployment was run.
- Learner NEXUS/FG04 and admin browser testing against staging are **BLOCKED pending authorized Cloudflare Access and test accounts**. Read-only staging data inspection also requires a usable authenticated path. A local frontend proxy would still need that access; it cannot bypass Cloudflare Access.
- PR #23 has no submitted review, inline review, or conversation comments as checked on this date. Its Docs Lint CI failure was fixed in commit `ae1da1f`; the exact Markdown lint scope reported zero issues locally and the new Docs Lint job passed. Other required checks passed except the image build, which was pending at the last check.
