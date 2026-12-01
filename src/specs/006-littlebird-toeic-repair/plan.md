# Little Bird TOEIC Repair MVP implementation plan

## Phase 0 — Baseline and CI repair

### Goal

Establish a reproducible baseline for the existing `feat/littlebird-toeic-repair` branch at `22fcae4981220b21a7a6b230583994bd7d4ff863`.

### Existing implementation to reuse

Use the V6 guard and baseline audit (T001–T002), fixture and environment setup (T003–T004), pinned toolchain checks (T030), and disposable SQL runner (T035). The [execution record](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md) reports Go test, vet and build, 56 client tests on Node 24.22.2, and eight disposable SQL packages passing on the working tree that preceded this commit. Hosted failures for the title, Go version and Markdown spacing are recorded on the older PR head `7c3d8a6`. Hosted results for the current head are unverified in that record.

### Remaining implementation work

- Verify and fix any reproducible CI failures in title validation, Markdown formatting or toolchain resolution. Use the existing workflow, PR template and focused fixes. Record results against the exact evaluated PR head.
- Independently compare Repair to the V6 pin and inspect the prospective staging merge diff. The database tree matches the pin at planning HEAD. Against cached `origin/staging`, the common ancestor is `f30deb22ffe698828d62bf1b66a06b3c0fd2b76c` and the merge diff adds inherited migration pairs 0010–0016. Refresh and repeat against the actual PR base before integration. Route the inherited schema dependency to the DB owner.

### Dependencies

Follow [AGENTS.md](../../../AGENTS.md), [the constitution](../../.specify/memory/constitution.md), [runtime requirements](../../../requirements.txt) and [approved scope](spec.md). Use Go 1.27 with toolchain 1.27.3, Node 24.22.x and the existing React/Vite, strict TypeScript, Phaser, Go and PostgreSQL stack. Unified V6 remains frozen at `65c3bed66133c67f694c3450042f2eb98c2fc37a`, including both migration directions. Schema, DDL and automatic initialization changes are outside this plan.

### Acceptance criteria

Record actual commands, runtime versions, exact SHAs and outcomes. Required CI passes for the evaluated PR head before integration, and the diff stays within Repair scope with frozen database source. Report review readiness, CI outcomes and integration blockers separately.

### Required tests

Run the schema guard, direct tree and merge-base comparisons, Go tests/vet/build, client tests, typecheck and build, and required PR checks. Require a fresh T035 isolation receipt before every SQL-backed execution, including T024 and T031.

## Phase 1 — TOEIC Question Engine completion

### Goal

Complete the Parts 1–7 learner journey from lesson preparation through answering, submission and results using the existing engine.

### Existing implementation to reuse

Reuse `AttemptStudy`, `Question`, `QuestionGroup`, `LessonStudy`, `useAttempt`, `AudioPlayer`, `ImageZoomDialog` and media readiness. Keep FG04 delivery, attempt persistence, grading and review, FG02 canonical publication (T006–T007), listening state (T010), serialized answer saves (T012), placement checks (T021) and the Teaching-only reader (T023).

### Remaining implementation work

- Finish T011 by sharing question rendering and callbacks where practical. Keep image, Play and answers in the approved Part 1 layout, Play with three choices in Part 2, all three items with one shared control in Parts 3–4, the existing Part 5 interaction, and ordered passage pages beside answers in Parts 6–7 with keyboard-accessible zoom. Preserve approved historical passage fallback.
- Finish the learner-facing T008/T024 paths. Cover loading, empty and invalid content, unavailable or expired media, interruption, network errors and retry. Show pending, failed and confirmed saves, retain selection through navigation, confirm exit, and complete submission and review. Keep authorization on direct and placement-originated routes.
- Complete same-origin private preflight and pinned-resource byte behavior with an isolated storage substitute. Use the contract's owner, version, membership, phase and review rules. Live provider validation stays in Phase 3.

### Dependencies

Use the existing [HTTP contract](contracts/http.md) and stable original question IDs. Keep private grading material outside active projections. Teaching-only opens the authorized reader with all phases and creates no graded attempt or XP. Mixed instruction exposes before/both sections, and only original questions count toward assessment.

### Acceptance criteria

Every Part displays supported content with independent save and grading by original question ID. At 1280×800 and 1024 px width, verify approved layouts or reflow without horizontal page scrolling, visible focus, announced status, Escape-to-close zoom and focus restoration. A listening group consumes Play on confirmed start and shares the state through navigation in the active tab. Missing required media prevents Start. Part 5 and existing pinned attempts retain their behavior across publication changes.

### Required tests

Add or extend colocated Question, QuestionGroup, AttemptStudy, AudioPlayer, ImageZoomDialog and lesson-service tests for changed rules. Exercise save ordering, retry, save/submit races, owner-only review, media version and disclosure checks, focus and responsive browser flows. Use deterministic fixtures for each Part and existing historical Question-only snapshots.

## Phase 2 — NEXUS Scan completion

### Goal

Deliver the published default from introduction and preparation through assessment, result and placement.

### Existing implementation to reuse

Reuse `DiagnosisPage`, the published-form preflight and prepared Start, the FG03 V6 form store and deterministic selector (T013–T015), the FG04 attempt and grader, and the existing diagnostic result and FG06 placement integration (T017/T021).

### Remaining implementation work

- Simplify introduction, preparation progress, Start, shared assessment and result screens. Show totals from actual complete membership. Handle no eligible default, missing media, request failure and stale Start with a clear refresh and reprepare path. Keep the legacy sample route and result behavior compatible and label it separately from the published default.
- Finish T014/T024 authorized form edit, review, explicit rebase and publish flows. Recheck the draft token and expected current version under the publication lock. Preserve a losing draft for review and keep existing attempts pinned to their original form.
- Complete result and placement verification through actual routes. Reconcile correct, incorrect answered and unanswered counts, and verify placement persists with final grading and governs subsequent world access.

### Dependencies

Use the Phase 1 engine and the [approved matrix](spec.md) and [HTTP contract](contracts/http.md). Initial slots are Part 1 at source difficulties 3 and 5, Part 2 at 3 and 5, one complete group each for Parts 3 and 4 with maximum source difficulty 5, Part 5 at 3 and 5, and one complete group each for Parts 6 and 7 with maximum source difficulty 5. Source difficulty and provenance remain separate from game level. Later validated revisions may vary quantity and order under the spec.

### Acceptance criteria

The initial default has ten ordered displays with distinct original questions and full group and resource membership. The actual initial graded count equals 12 plus the Part 6 and Part 7 member counts. A Start pins the exact prepared revision or returns a recoverable conflict. Concurrent publications produce one winner and preserve the other draft. Existing attempts keep their prior content and grading. The learner receives the FG03 result and placement with reconciled totals.

### Required tests

Extend selector, form route and DiagnosisPage tests for unavailable default, ordering, variable counts, stale version and legacy sample compatibility. Use disposable SQL integration for competing publications, refresh/rebase, stale Start, pinned attempts, answer replay and atomic placement. Run a browser journey through default preparation, submission, result and world access.

## Phase 3 — Real-data compatibility and integration preparation

### Goal

Make both learner workflows accept valid imported V6 content through existing contracts and prepare database and media verification.

### Existing implementation to reuse

Use the [V6 data model](data-model.md), FG02 authoritative question, option, key and teaching rows, versioned group/resource manifest metadata, the importer (T005–T006), draft and lesson editor (T020/T022), existing-resource binding (T029) and read-only provisioning planner (T016). Reuse the current account routes and UI (T018–T019).

### Remaining implementation work

- **Local implementation-ready.** Finish revision-bound question editing, complete group and resource binding, and verify Admin/importer parity through real entry points. Complete T016 operator tooling with isolated fixtures for audit, dry run, approved-plan apply and compensation. Exercise T029 authorization, provenance, immutable version and failure handling against an isolated substitute. Complete T024/T031 learner and administrator journeys, including retention-policy allow and deny behavior against fixtures.
- **Database-dependent validation.** After authorization, inspect the reported 30-question pool and approved bank with the DB owner. Verify source ordinals, difficulty/provenance, group order, page order and authorized immutable media. Use the verified pool before eligible bank content with stable ordering. Classify slots as covered, missing or unknown. T036 requires independent verification of private immutable storage, exact bytes, access and retention before enabling live registration. Protected staging access belongs to Phase 4.
- **Deferred approved requirements.** Verify authentic FullTest-Grade mapping and ingest Part tips when the format and export arrive. Activate live registration only after T036. Enable live permanent account deletion only with the approved affirmative retention policy and dependency checks. Carry these gates and the unresolved durable Teaching-only completion decision forward under the spec. Historical Mixed evidence remains not applicable under the approved revision, with Question-only and pinned attempt regression retained.

### Dependencies

Use the [provisioning contract](contracts/provisioning.md) and approved, deterministic V6-compatible fixtures and media for local tests. Production-shaped reads must use real IDs, explicit group and resource versions, known source metadata and authorized URLs from existing services. A missing source difficulty stays unknown. Real export, bank and provider access require separate owner approval.

### Acceptance criteria

Valid content with variable counts, long text, different image sizes, shared audio and ordered multipage passages works without frontend changes. Existing immutable history survives replacement. Preflight enforces full download and decode/playability with the contracted 24 MiB per asset, 96 MiB total, three concurrent loads, 30 seconds per load and 180 seconds total. Reports distinguish fixture results, verified real coverage, proven shortages and unresolved inputs. Unknown coverage blocks apply. Verified complete reuse needs no bank writes, and a missing default with sufficient coverage needs separately approved form-only publication.

### Required tests

Run deterministic import retry, changed-source identity, authoring, canonical publication, provenance, drift/no-op and recovery tests. Cover partial transfers, expiry, MIME, corrupt/private bytes, unauthorized access and byte equality before and after replacement. Run T024/T031 with fresh T035 receipts and both browser widths. Record real inventory and T036 provider results independently when authorized.

## Phase 4 — Authorized integration, regression and release verification

### Goal

Integrate and verify the exact reviewed candidate under the approved staging controls.

### Existing implementation to reuse

Use the existing GitHub Actions, private GHCR, Coolify deployment, Docker entrypoint and embedded migration inventory, plus the [quickstart](quickstart.md) and [staging verification record](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md).

### Remaining implementation work

- Establish the T032 recovery and credential-containment evidence and T033 pre-merge controls. Route inherited V6 approval to the DB and repository owners. Demonstrate an enforced deployment hold across the staging webhook and alternate paths. Use a Jira-linked PR into staging, the actual PR template, independent peer review and required CI on the exact head.
- After T033, run the authorized T025 staging audit for `littlebird_staging` and approved media inventory. Use zero writes for an already-correct form. Require separate reviewed approval for form-only publication or insert-only staging fixtures for verified gaps. Review identity, ledger, catalog, fingerprints and compensation before any applicable write.
- Under T034, approve the exact candidate SHA and immutable digest, embedded SQL inventory, database identity, applied ledger, compatible catalog, zero pending SQL and the recovery receipt before any protected startup or webhook. Under T026 verify the running digest and OCI revision, DB-backed health and authenticated response.
- Run T027 staging acceptance on the verified candidate. If verification fails or is blocked after rollout, use separately authorized T028 recovery with a compatible prior digest, reviewed publication compensation and only approved scoped data or asset cleanup. Preserve retained attempts and media. Down migrations are outside recovery scope.

### Dependencies

Phase 0 exact-head CI, local integrated evidence from Phases 1–3, independent review, T036 provider evidence, DB owner approval and the Prompt 10 pre-merge controls. Protected merge, DB access, startup, deployment and data changes each require their applicable authorization.

### Acceptance criteria

The pre-merge hold is enforceable and inherited V6 integration is approved. Authorized rollout is tied to the verified running revision and digest. Record CI, registry, webhook, runtime identity and actual staging E2E as separate evidence. Mark unresolved gates BLOCKED and test failures FAIL with linked evidence. Acceptance requires the real learner and administrator journeys to pass on the approved candidate.

### Required tests

Verify schema and ledger parity, zero pending startup SQL, the release hold and recovery rehearsal. Run the authorized staging matrix for real default coverage/count, placement, Parts 1–7, answer persistence and review, role/session controls, authoring and teaching, media CORS/MIME/cache, playback limits and private delivery. Capture timestamp, SHA, digest, redacted evidence and defect links in the existing test records.
