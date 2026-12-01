# Implementation Plan: Little Bird TOEIC Repair

**Branch**: `feat/littlebird-toeic-repair` | **Date**: 2026-12-01 | **Spec**: [Feature specification and approved clarifications](spec.md)

## Summary

Publish and deliver Question-only, Teaching-only and Mixed TOEIC lessons and the default ten-group NEXUS placement assessment using the existing schema. Preserve the legacy API, independent question grading, historical attempts and the FG03 result path. Release through the existing staging workflow after separate schema, content, image and real-server acceptance gates.

## Technical Context

| Area | Baseline |
| --- | --- |
| Languages and runtime | Go 1.27 / toolchain 1.27.3, Node 24.22.x, React 19.3.1, Vite 8.3.6, strict TypeScript 6.0.3 and Phaser 4.2.1 per [requirements](../../../requirements.txt). Test, lint and deploy Actions use Node 24 and the Docker client stage uses node:24-alpine. T030 must enforce 24.22.x before frontend dependency installation or builds. Capture exact Go/toolchain, frontend versions and strict TypeScript with the build evidence. |
| Dependencies | Existing chi, pgx, React Router, Vitest and React Testing Library. Use browser media primitives and the existing HTTP/session infrastructure. |
| Storage and target | Pinned Unified V6 PostgreSQL schema, including 0016, and existing authorized media storage. Linux/amd64 Docker Go and Nginx app on Azure, deployed through private GHCR and Coolify with Traefik. Live configuration and schema require verification. |
| Performance | Initial design limits are three simultaneous asset requests, 24 MiB per asset, 96 MiB per activity, 30 seconds per request and 180 seconds per preparation session. Keep these initial limits. Use approved representative activities and supported desktop browsers to measure transfer and decode, error and retry behavior, and total capacity. Approve any later threshold change against those results. |
| Scope | Parts 1–7, three valid lesson compositions (questions, teachings, or both), ten default displays, published NEXUS revisions, admin accounts and FG06 placement. No production operation, DDL, migration or automatic initialization change. |

## Constitution Check

**Before design:** Preserve branch and peer-review rules. Use server-side authorization, least privilege, approved fixtures, secure configuration and existing FG data ownership. Every changed business rule requires a companion unit test on its owning side. Critical flows require integration and browser evidence.

**After design:** The contracts retain existing routes, deny unauthorized access, separate public media from protected review and use the current schema only. The data and recovery plan separates reversible app deployment from reviewed staging DML. No exception is proposed. Release remains gated on live schema parity and safe startup, a clean schema comparison, verified content coverage, independent review, required CI and real-server E2E. Maintain Jira, design/Figma and test evidence through the normal review process. [Constitution](../../.specify/memory/constitution.md)

## Project Structure

| Area | Expected implementation location and responsibility |
| --- | --- |
| FG01 | `src/server/modules/auth` and admin account UI under `src/client/features`. Own account writes, roles and session invalidation. |
| FG02 | `src/server/modules/content` and `src/server/cmd/importexam`. Own draft validation, compiler inputs, source metadata and publication. Client authoring under `src/client/features/content`. |
| FG03 | Profile/onboarding and a form-selection boundary in `src/server/modules`. Own NEXUS form selection, publishing workflow and placement interpretation. UI under `src/client/features/diagnostic`. |
| FG04 | `src/server/modules/lessons` and `src/client/features/lessons`. Own delivery projection, preflight, attempt persistence, grading and rendering. |
| FG06 | Placement adapter around existing map tables and `src/client/features/world`. |
| Operations and tests | Planned operator CLI under `src/server/cmd/nexusprovision`. Co-locate Go and TypeScript unit tests and add contract, disposable database and browser evidence. Runtime references are `docker/` and `.github/workflows/`. |

## Design and delivery sequence

1. **Preserve the baseline.** Snapshot current HTTP contracts and representative historical attempt fixtures. Pin a reviewed Git SHA and inventory SQL/manifest codec shapes. Capture baseline schema from a disposable replica and check target schema via authorized read-only access. A pending startup migration blocks rollout. The current Docker entrypoint invokes the existing migrator before the API when `DATABASE_URL` is present.
2. **Compile and publish content.** FG02 owns one compiler for Admin, importer and supported draft input. Reconcile lesson Part/skill, composition, complete group membership, ordered resources, original questions and keys, source metadata and lesson-owned teachings. Permit any nonempty valid composition; validate both collections in Mixed lessons. Compile one FG04 envelope preserving identities, versions and private grading data. Use draft-only writes, optimistic revision checks and transactional publication. Project teaching by phase separately from question grading; Teaching-only creates no graded attempt, result or FG04 XP.
3. **Compile and deliver NEXUS.** FG03 publishes a single current form revision. The compiler resolves the ten slots together, maximizing reuse from the verified pool and breaking ties by stable IDs. It rejects duplicate original questions, incomplete groups and invalid resource versions, then stamps the schema version and a SHA-256 hash of the canonical payload. The preparation flow passes the exact form ID and version to Start. FG04 pins the diagnostic manifest and grades each item. FG03 placement is committed with final grading. A read-only operator audit and separate dry-run precede any reviewed apply.
4. **Prepare media and render groups.** FG04 preflight projects only authorized learner-visible descriptors. The client downloads full usable bytes, gates Start and manages shared resources and expiry. The attempt controller keys answers by original question ID and listening state by attempt/group/audio version. Render per-Part layouts, accessible keyboard zoom, modal focus restoration and responsive columns. Use approved Cyberpunk terms and confirmed-save feedback.
5. **Connect administrative operations and ownership boundaries.** FG01 guards account list/create/status/role/revoke/delete. FG06 validates and owns map placements with deterministic defaults. Expose FG09 availability through a port and only report a confirmed save.
6. **Verify and roll out.** Run local and CI gates, schema comparison and real staging E2E on the running image digest. Separate app rollback, publication correction, and staged data/media compensation. See [quickstart](quickstart.md).

Design details are in [research](research.md), [data model](data-model.md), [HTTP contract](contracts/http.md), and [provisioning contract](contracts/provisioning.md).

## V6-compatible lesson publication revision

| Information | Authoritative source | Draft / published use |
| --- | --- | --- |
| Lesson identity, Part, skill, lifecycle and version | `lessons` | One owner for both collections; no exclusive lesson-type column. |
| Original question, source number, nullable source difficulty/provenance, choices and answer key | `questions`, `question_options`, `answer_keys` | Draft envelope references question IDs; compiler resolves current locked rows. Game level 1–10 stays separate from source difficulty 1–6. |
| Teaching ID, kind, title, `body_md`, `display_phase` and position | `teachings` ordered within the lesson | Draft metadata does not duplicate editable teaching text. Teaching inherits lesson Part, skill, status and version. |
| Group membership/order, group and resource IDs/versions/roles, passage/page order and visibility metadata | Versioned draft `fg04_lesson_manifests.payload` | `EncodeDraft`/`DecodeDraft` store references that flat questions cannot prove. Missing identity/version/order fails validation; no URL, source-number or row-order guessing. |
| Learner runtime and history | Compiled `fg04_lesson_manifests.payload`; immutable `lesson_attempts.manifest` and related attempt rows | Publication freezes both collections when present. Existing attempts retain pinned questions, keys and resources without rereading current authoring rows. |

**Shared sequence.** Admin editing or an approved importer first persists authoritative FG02 question and teaching rows plus versioned group/resource draft metadata under the lesson lock. `PreparePublicationCandidate(Lesson, []Question, []byte)` checks the draft ID/revision and resolves `DecodeDraft`; the teaching-row adapter supplies ordered teachings. `CompileDraftPublication` and `CompilePublication` validate every present collection and encode one private FG04 manifest. T006 connects this canonical validation to the actual Admin service and importer command, with consumer-level tests; helper-only parity is insufficient. T007 consumes that established boundary in the existing publication transaction, rechecks authorization, draft status/revision and references, then commits manifest, status, publication metadata and placement coordination atomically. Existing partial transaction code is retained for T007 verification. The current importer command already calls `CompilePublication`, but its direct compiled-manifest write and legacy drafts must not bypass new-authoring validation. Distinguish a historical published snapshot from an unpublished legacy draft by status, identity and payload type; do not treat absence of draft metadata as permission to guess grouping. Preserve the existing supported flat Part 5 compatibility profile only where its independent membership is unambiguous.

**Composition and runtime.** Reject empty content. Question-only and Mixed candidates must pass all existing Part 1–7 question/group/resource rules; Teaching-only and Mixed candidates must pass teaching identity, kind, title, body, distinct position and `before|after|both` rules. A Mixed lesson's graded attempt contains its original questions only; teachings add no grading inputs, accuracy denominator or XP. A Teaching-only lesson uses an authorized instructional reader without a fabricated question, answer key, zero-question `attempt_results` or invented reward. A separate durable Teaching-only completion event is unresolved in [spec.md](spec.md#clarifications).

**Phase and disclosure.** Authorized Lesson detail carries all Teaching-only sections and before/both Mixed sections. Existing assessment and resource access rules apply.

Preserve existing Question-only lesson and attempt reads. Current Teaching-only and Mixed content uses the existing versioned manifest. Historical Mixed compatibility is not applicable.

**Verification.** T006 uses practical local fixtures for the three compositions, ordering, Admin/importer parity, retained Question-only behavior and teaching delivery. Use a fresh T035 receipt for SQL. External data and release checks are separate.

## Phase C readiness and release controls

The [Phase A audit](../../../docs/analysis-and-design/littlebird-repair-baseline.md) pins V6 at `65c3bed66133c67f694c3450042f2eb98c2fc37a`. Repair HEAD has identical database source. Compare both direct trees and merge base against this pin, including down files and the working tree. Migrations 0010–0016 are inherited relative to cached staging. Integration of that schema needs separate approval. The FG05 reservation of 0009 creates no identified dependency for Repair's no-XP behavior.

| Stage | Status | Required evidence and owner |
| --- | --- | --- |
| Specification review | READY | Approved behavior in spec.md and design review under the constitution. |
| Local code implementation | CONDITIONALLY READY | After targeted task and human requirements review, proceed with database-free companion tests, selector/compiler fixtures, authorized existing media references and approved route behavior. Real registration remains blocked on private immutable media capability. |
| Safe V6 integration tests | UNVERIFIED | Approve and verify isolated target, identity, PostgreSQL version, catalog, ledger, fixture isolation and applicable credential containment before any SQL-backed test. Disposable schema setup requires explicit test policy. |
| Core MVP completion | BLOCKED | Requires private immutable media registration capability, authorized coverage evidence for the default, compliant build and actual vertical-slice tests. |
| Protected startup | BLOCKED | Database owner verifies identity and catalog, compares the applied ledger to the exact image inventory and verifies zero pending SQL before startup. |
| Staging integration | BLOCKED | Repository owner approves inherited V6 integration and establishes an enforceable release hold before any merge capable of triggering rollout. |
| Staging deployment | BLOCKED | Staging release owner authorizes a verified SHA and immutable candidate digest, exact embedded SQL inventory, approved database identity, applied ledger, compatible catalog, zero pending SQL and recovery readiness before webhook or startup. |
| Release acceptance | BLOCKED | QA verifies running digest and revision, database-backed health and actual E2E PASS. Registry push and webhook receipt are separate evidence. |

The [Dockerfile](../../../docker/Dockerfile), [entrypoint](../../../docker/entrypoint.sh), [embedded SQL](../../database/embed.go), [migration command](../../server/cmd/migrate/main.go) and [runner](../../server/shared/db/db.go) show startup runs migrations before API validation. The runner can create its ledger and applies unapplied up files. Verify an existing ledger and catalog before protected startup. The [deploy workflow](../../../.github/workflows/deploy.yml#L168) declares the staging environment and calls Coolify on staging pushes after build. Reviewer protection and bypass restrictions are unverified. The repository and staging owners must demonstrate an enforced hold upstream of the webhook and any alternate automatic deployment path. An environment declaration or written checklist alone does not establish enforcement.

C3 stays open pending sanitized owner attestation of revocation, rotation, expiration or equivalent containment of the reported database and R2 credentials. The affected environments and effective containment require owner verification. Block operations relying on those credentials. Independently verified safe local resources remain eligible.

Post-design constitution review retains peer review, schema freeze, role checks, immutable history and mandatory companion tests. C4 remains open until version enforcement and compliant build evidence exist. Runtime, credential, version and release evidence are scoped to the gates above.

## MVP implementation order

| Work | Planned implementation and evidence |
| --- | --- |
| Admin drafts and publication | FG02 uses the existing content transactions and draft manifest to register and bind verified resources. Use minimal source credit and authenticated admin attestation for new registrations and equivalent checks for new media introduced through the importer. T029 owns the live private upload adapter; T024 wires it and authorized same-origin byte delivery. T036 verifies capabilities before live registration is enabled. Prove the handoff, denial without visibility change and preservation of archived media. Demo and test media must be original, appropriately licensed or otherwise authorized. Continue the existing-resource path while private immutable registration remains blocked. |
| NEXUS and grading | FG03 implements the explicit conflict, review and rebase flow in the HTTP contract. FG04 starts a pinned diagnostic with the existing store and shared grader. Preserve complete distinct original groups and the expected total of 12 plus the full Part 6 and Part 7 memberships. Require correct + incorrect answered + unanswered = total, and keep test-only metadata out of diagnostic persistence. Concurrent publication, Start, replay and submit tests must prove one current version, complete membership, reconciled counts and atomic placement. The actual ten-slot default is gated on authorized coverage evidence. |
| Teaching and request security | FG04 shares the teaching eligibility rule across all three Starts and preserves historical envelopes. FG01 keeps current session and role checks. All new mutations stay behind the existing cross-origin guard. Test the real router boundary and assert zero writes on denial. |
| SQL test prerequisite | Split environment authorization and verification from integrated test execution in the next task pass. The prerequisite must precede every SQL-backed command, including T024 and T031. Unit-only tasks remain runnable without a database. Staging controls remain separate. |
| Companion units | Pair `src/client/features/lessons/QuestionGroup.tsx` with planned `QuestionGroup.test.tsx` for original membership/order, one shared control, page order and historical fallback. Pair `src/client/features/lessons/Question.tsx` with planned `Question.test.tsx` for original-ID callback routing, selected state, disabled interactions and feedback disclosure. Use the existing Vitest/Testing Library conventions. Map every other changed Go and TypeScript business rule to a colocated test and command in the next task pass. |
| MVP UI and placement | Verify at 1280×800 and 1024 px width, with no horizontal page scrolling. At 1280 use the approved Part 1 columns and Part 2 row. At 1024 retain the layout where it fits or reflow Part 1 as image, Play, answers, and Part 2 as Play then three choices in reading and keyboard order. Keep all page images in order, visible focus, announced load/error/save state, Escape-to-close zoom and trigger focus restoration. Compare Part 5 prompt, choices, selection, save and review to the approved historical fixture. Shared feedback and accessibility changes apply. FG06 returns stale-selection refresh or temporary-unavailability retry. Preserve the existing sector layout and replace its Part-only lesson query with the placement-aware read in the HTTP contract. T021 owns the FG06 read and shared access policy. T024 separates learner navigation from authenticated private media integration. |

Carry the cross-cutting traceability into the next task pass. Map T001/T002 to FR-014 (DB and integration owners, pinned SQL diff and guard results), T029 to FR-005/006 (FG02, draft-scope authorization and immutable bytes), T030 to FR-014/015 (CI owner, exact versions and clean builds), T031 to FR-012/014/015 (test and DB owners, isolation receipt and actual SQL suite results), and T032–T034 to FR-014/015 (release and DB owners, recovery, containment, hold and candidate receipts). Keep T024 composition separate from its SQL-backed validation.

Prioritize the approved learner slice from authentication through NEXUS, placement, world access, lesson and results. Pair it with the administrator slice from authentication through content draft, resource binding, placement and publication. Validate each slice in isolation before combining them. The [quickstart](quickstart.md) gives the validation gates and runnable checks.

## Spec 006 revision

Use the revised execution phases in tasks.md. Account work can proceed independently of content, while compiler and payload acceptance can be tested before delivery routes and editor integration. Treat the implementation gaps in SPEC_REVISION_REPORT.md as planned work.
