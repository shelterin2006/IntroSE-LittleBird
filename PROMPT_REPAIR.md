# Little Bird TOEIC Repair — Unified Database V6 Spec Kit Remediation

## 1. Mission

Remediate the existing feature specification:

`src/specs/006-littlebird-toeic-repair/`

Resolve or correctly classify the existing Specification Analysis Report findings C1–C4 and H1–H5 using the actual Unified Database V6 schema and existing application implementation.

The goal is to produce coherent, implementable, testable Spec Kit artifacts without modifying the database schema or expanding the approved functional scope.

Do not recreate the feature from scratch.

Do not execute `$speckit-implement` during this remediation.

## 2. Authoritative database baseline

Use the following repository and branch as the authoritative database schema reference for this repair:

- Repository: `THANForeigner/IntroSE-LittleBird`
- Branch: `feat/unified-database-v6`
- URL: https://github.com/THANForeigner/IntroSE-LittleBird/tree/feat/unified-database-v6
- Inspected commit: `65c3bed66133c67f694c3450042f2eb98c2fc37a`

The inspected commit is the initial evidence baseline. Verify the current remote reference and report any drift before selecting a different revision.

The current staging database is NOT the authoritative development schema for this repair.

Distinguish:

1. Unified V6 schema baseline.
2. Repair application source baseline.
3. Actual development/test database instance.
4. Staging integration target.
5. Staging deployment environment.
6. Production environment.

A Git branch defines schema source files. It does not prove the schema or contents of a running database.

## 3. Repository and Spec Kit rules

Read the following before changing any artifact:

- `AGENTS.md`
- `CONTRIBUTING.md`
- `requirements.txt`
- `src/.specify/memory/constitution.md`
- `src/.specify/extensions.yml`, if present
- Applicable Spec Kit templates
- Existing feature 006 artifacts
- Relevant directory-level instructions

Follow the actual installed skills:

- `src/.agents/skills/speckit-clarify/SKILL.md`
- `src/.agents/skills/speckit-plan/SKILL.md`
- `src/.agents/skills/speckit-tasks/SKILL.md`
- `src/.agents/skills/speckit-analyze/SKILL.md`
- `src/.agents/skills/speckit-checklist/SKILL.md`
- `src/.agents/skills/speckit-implement/SKILL.md`

All Spec Kit artifacts MUST remain under `src/`.

When running Spec Kit scripts from the repository root, set:

```powershell
$env:SPECIFY_INIT_DIR = "src"
```

Alternatively, execute the relevant scripts from the `src/` project root.

Verify that Spec Kit prerequisite scripts resolve the existing feature directory:

`src/specs/006-littlebird-toeic-repair/`

Do not allow feature discovery to select an unrelated feature.

Use the installed configuration mechanism to select feature 006 if necessary.

Respect mandatory extension hooks. If a hook would perform an unauthorized commit, branch modification, deployment, or database operation, report the conflict and stop the affected phase.

Follow Constitution governance and AGENTS.md branching rules:

- Task branches follow `<type>/<short-description>`.
- Task PRs target `staging`.
- Do not auto-create numbered feature branches from `main`.
- Do not assume the V6 schema reference replaces the repository's approved Git workflow.
- Do not create, switch, rebase, merge, or push branches during this remediation without separate authorization.

The existing repair branch may consume the V6 schema baseline while future staging integration remains independently gated.

## 4. Verified Unified V6 schema facts

The following structures were observed in the referenced V6 branch.

Revalidate them against the selected commit before finalizing the plan.

### 4.1 Base content schema — migration 0003

File:

`src/database/migrations/0003_content.up.sql`

Existing tables:

- `lessons`
- `questions`
- `question_options`
- `answer_keys`

Important properties:

- Lessons own questions.
- Questions have an existing `audio_url` and `passage` field.
- Lessons have status and version fields.
- Question options use labels A–D.
- Answer keys reference existing question options.

Do not redesign this content ownership model.

### 4.2 FG04 persistence — migration 0005

File:

`src/database/migrations/0005_fg04_attempts.up.sql`

Existing tables:

- `fg04_lesson_manifests`
- `lesson_attempts`
- `attempt_groups`
- `attempt_items`
- `attempt_resources`
- `attempt_answers`
- `attempt_results`
- `diagnostic_results`

Relevant existing persistence:

- `fg04_lesson_manifests.payload` is JSONB.
- `lesson_attempts.manifest` is JSONB.
- Attempts capture content versions.
- Groups, questions, and resources have versioned snapshots.
- `attempt_items` enforces unique original question membership per attempt.
- `attempt_resources` stores resource IDs, versions, group associations, and payloads.
- `attempt_answers` references original question and option IDs.
- `attempt_results` enforces correct + incorrect answered + unanswered = total.
- `attempt_results.total_count` must be positive.
- `diagnostic_results` references authoritative attempt results.

Do not create empty graded attempts for teaching-only content.

Do not introduce a second grading engine.

Do not use `attempt_resources` as an administrator-facing global media registry.

### 4.3 World placements — migration 0010

File:

`src/database/migrations/0010_world_placements.up.sql`

Existing tables:

- `game_maps`
- `map_locations`
- `lesson_placements`

Important rules:

- Lessons are not owned by maps.
- Training locations have a TOEIC Part.
- A training location's Part must match the placed lesson's Part through service validation.
- Required game levels range from 1 to 10.
- Map/location/lesson placement lifecycle uses draft, published, and archived states.
- Placement references use restrictive deletion behavior.

Do not duplicate Part or skill ownership in placement structures.

### 4.4 Teaching content — migration 0011

File:

`src/database/migrations/0011_teachings.up.sql`

Existing table and views:

- `teachings`
- `question_classification`
- `teaching_classification`

Teaching fields include:

- `id`
- `lesson_id`
- `kind`
- `title`
- `body_md`
- `display_phase`
- `position`
- Timestamps

Supported kinds:

- `grammar`
- `vocabulary`
- `tips_tricks`
- `strategy`
- `examples`

Supported display phases:

- `before`
- `after`
- `both`

Teaching ownership belongs to lessons.

Teaching does not have an independent Part, skill, publication status, or content version.

Draft-only editing and compilation into `fg04_lesson_manifests` are service rules.

Do not create duplicate teaching lifecycle structures.

### 4.5 Vocabulary — migration 0012

File:

`src/database/migrations/0012_vocabulary_memory.up.sql`

Existing tables:

- `vocabulary_entries`
- `teaching_vocabulary`
- `vocabulary_contexts`
- `learner_vocabulary`
- `vocabulary_review_events`

Respect FG09 vocabulary ownership.

The existence of these tables does not establish that vocabulary saving and spaced review APIs have been implemented.

Do not implement deferred FG09 functionality as an implicit part of this repair.

Preserve vocabulary entries, learner memory, review history, and retained context snapshots during permitted content lifecycle operations.

### 4.6 Assessment forms — migration 0013

File:

`src/database/migrations/0013_assessment_forms.up.sql`

Existing tables:

- `assessment_forms`
- `assessment_manifests`
- `assessment_question_refs`

`assessment_forms` contains:

- `id`
- `slug`
- `title`
- `version`
- `kind`
- `status`
- `required_level`
- `created_by`
- `draft_definition`
- `created_at`
- `published_at`

Supported assessment kinds:

- `nexus_checkpoint`
- `nexus_advanced`
- `mock_partial`
- `mock_full`
- `zone_trial`

Important lifecycle rules:

- One row represents one form version.
- A new form version receives a new UUID.
- `(slug, version)` is unique.
- Draft forms contain editable `draft_definition` JSONB.
- Published and archived forms have NULL `draft_definition`.
- Published definitions live in `assessment_manifests.payload`.
- Published manifests include `schema_version` and `content_hash`.
- Published form immutability is enforced by the service.
- `assessment_question_refs` must remain synchronized with draft or published definitions.
- Original referenced questions must not be deleted.

The schema does not expose a dedicated draft revision column.

The unique slug/version constraint alone does not guarantee a single current published revision.

These behaviors require service-level design.

### 4.7 Assessment placements — migration 0014

File:

`src/database/migrations/0014_assessment_placements.up.sql`

Existing table:

`assessment_placements`

Use it only for authorized world placement behavior within the approved scope.

Distinguish:

- FG03 learner placement results.
- FG06 world placement.
- FG02 content publication.
- FG04 assessment execution and grading.

Do not confuse learner starting-stage persistence with a form's world location.

### 4.8 Shared test attempts — migration 0015

File:

`src/database/migrations/0015_test_attempts.up.sql`

Extends `lesson_attempts.kind` to support:

- `lesson`
- `diagnostic`
- `test`

Adds:

- `assessment_attempt_details`
- `assessment_score_summaries`

Important restrictions:

- `assessment_attempt_details` can only reference an attempt whose kind is `test`.
- The assessment details row references a published manifest.
- `assessment_score_summaries` is a derived projection of authoritative `attempt_results`, not a second grader.
- Missing score-conversion policy must result in unavailable estimates rather than fabricated scores.
- Existing diagnostic results and historical attempts must remain compatible.

Do not attach test-only metadata to a diagnostic attempt.

Do not change migration 0015 or its constraints.

### 4.9 Question source metadata — migration 0016

File:

`src/database/migrations/0016_question_difficulty.up.sql`

Existing additions:

- `question_difficulty_levels`
- `questions.source_number`
- `questions.difficulty_level`
- `questions.difficulty_status`

Rules:

- Source question number ranges from 1 to 200.
- Source number is unique within a lesson.
- Source difficulty ranges from 1 to 6.
- Difficulty status is `automatic_estimate` or `reviewed`.
- Difficulty and difficulty status must both be present or both NULL.
- Existing legacy inserts may omit the new nullable fields.
- FG04 game level 1–10 remains distinct from source difficulty.

Do not create new source-number or difficulty columns.

Do not infer source difficulty from game level without an explicitly approved fallback policy.

## 5. Known V6 implementation gaps

Read:

`docs/analysis-and-design/unified-database-v6.md`

The V6 branch implements the database layer, but the document identifies separate backend slices that are still needed.

### ADR-04

- Lesson publication compiler.
- Compilation of teachings into `fg04_lesson_manifests`.
- Codec and validation.
- Phase-aware API projection.

### ADR-03

- Assessment JSON Schema.
- Form compiler.
- Generation and synchronization of `assessment_question_refs`.
- `StartTest` provider.
- Runtime assessment policies.

### ADR-02

- Draft-only teaching CRUD.
- Draft-only eligible lesson deletion.
- Explicit placement cleanup.
- Archive behavior.

### FG06/FG07

- Placement API.
- Client integration with database-driven maps and locations.
- Migration away from hard-coded `SECTORS`.

### Importer

- Mapping source question number.
- Mapping source difficulty and review status.
- Importing reviewed teaching content where applicable.

Determine which parts are required by the existing Repair user stories.

Do not automatically expand feature 006 to implement every unfinished V6 backend slice.

Record out-of-scope dependencies separately.

## 6. Phase A — Read-only baseline investigation

Before invoking `$speckit-clarify`, establish the actual source baseline.

### A1. Resolve the V6 reference

Inspect Git remotes without printing embedded credentials.

Use the remote that resolves:

`THANForeigner/IntroSE-LittleBird`

Do not assume it is named `origin`.

Fetch the required branch without changing the current working branch.

The following is an example of fetching directly into `FETCH_HEAD`:

```powershell
git fetch https://github.com/THANForeigner/IntroSE-LittleBird.git refs/heads/feat/unified-database-v6

git rev-parse FETCH_HEAD
git rev-parse HEAD
git merge-base FETCH_HEAD HEAD

git diff --name-status FETCH_HEAD HEAD -- src/database/
git diff --name-status FETCH_HEAD...HEAD -- src/database/
```

If using an existing configured remote, resolve its exact remote-tracking reference instead.

Pin the resolved commit SHA before performing additional comparisons.

Record:

- Current repair HEAD.
- V6 reference SHA.
- Merge-base SHA.
- Schema inventory.
- Migration inventory.
- Repair-specific SQL differences.
- Working-tree differences, including uncommitted files.
- Untracked migration files, if any.

Compare both direct tree state and branch-introduced changes.

### A2. Migration numbering

The V6 documentation states that migration number 0009 is reserved by the FG05 PR.

V6 migrations 0010–0016 are designed not to depend on 0009.

Do not treat the numbering gap as a migration failure without actual dependency evidence.

Inspect any Repair requirement that depends on FG05 persistence or XP behavior.

Determine whether it introduces a dependency on 0009.

If so, record it as an explicit integration dependency.

Do not renumber or modify SQL.

### A3. Runtime baseline

Identify the actual database environment used by the current repair.

Do not assume that the development database is staging.

Do not assume a separate V6 instance exists merely because the V6 branch exists.

For protected databases, require authorized read-only verification of:

- Database identity.
- PostgreSQL version.
- Schema catalog.
- Applied migration ledger.
- Candidate migration inventory.
- Pending SQL status.

Do not access live databases during this specification-remediation phase unless explicitly authorized.

Record unavailable runtime evidence as UNVERIFIED.

### A4. Evidence baseline

Update the existing baseline audit document if present:

`docs/analysis-and-design/littlebird-repair-baseline.md`

Cite exact repository paths, commit SHAs, relevant lines, and sanitized observations.

Do not record passwords, tokens, or connection-string values.

## 7. Phase B — $speckit-clarify

Run the actual installed clarification skill against feature 006.

Use its prerequisite discovery and sequential clarification procedure.

Ask at most five high-impact questions in the session, one at a time, according to the installed skill.

Do not ask questions already answered by the current specification or user instructions.

Do not convert recommended technical approaches into approved requirements without confirmation.

Prioritize the following unresolved behavioral decisions.

### B1. H1 — Teaching-only and legacy compatibility

Clarify:

- Whether teaching-only content appears in legacy lesson discovery.
- Which reader paths may display teaching-only content.
- Whether legacy lesson start, legacy diagnostic start, and prepared start reject teaching-only targets.
- How errors are returned.
- Whether existing historical content combining questions and instructional material remains accessible.

Recommended behavior:

All graded Start paths reject teaching-only targets before creating an attempt.

Teaching-only reading creates no graded attempt, grade, or grading-derived XP.

Valid Question-only behavior remains compatible.

Reconcile the repair restriction on mixed content with V6 lesson-owned teachings and the existing before/after display model.

Do not prohibit or delete historical content merely because new Repair authoring uses a narrower content policy.

### B2. H2 — Resource authoring

Clarify the administrator journey for:

- Selecting existing media.
- Registering an authorized new media asset.
- Obtaining resource ID and version.
- Assigning shared audio or passage-page roles.
- Defining page order.
- Binding media to a draft.
- Publishing only valid complete manifests.

Cover Part 3/4 audio and Part 6/7 passage pages.

Define missing, unauthorized, invalid, or stale media behavior.

The exact storage representation is a planning decision, not a stakeholder-facing implementation question.

### B3. H3 — Draft concurrency

Clarify expected behavior when two administrators modify or publish the same NEXUS draft.

Recommended behavior:

- Editors receive a draft revision token.
- Edits and publication require the expected draft revision.
- Stale requests are rejected without overwriting accepted edits.
- Concurrent publication has one consistent winner.
- Existing attempts retain their pinned references.

Distinguish draft revision from `assessment_forms.version`.

The physical storage mechanism belongs in technical planning.

### B4. NEXUS attempt semantics

Determine the intended attempt kind for each scoped NEXUS journey.

Specifically reconcile:

- Existing FG03 diagnostic flow.
- V6 `nexus_checkpoint` and `nexus_advanced` forms.
- Shared FG04 attempt engine.
- `diagnostic_results`.
- Test-only `assessment_attempt_details`.
- FG03 learner placement finalization.

Prefer preserving the current learner-facing placement behavior.

Do not assume that every NEXUS form automatically uses attempt kind `test`.

Do not change the database constraints to accommodate an incompatible decision.

If the current spec already resolves this consistently, preserve the existing decision and document its evidence instead of asking again.

### B5. Current assessment revision

Clarify how a default NEXUS form's current revision is selected.

Define:

- What happens when a new revision is published.
- Whether previous revisions are archived or remain published.
- How new Starts select the current revision.
- How active attempts retain old references.
- What happens during simultaneous publications.

Do not confuse the selection of the current form revision with FG06 world placement or FG03 learner placement.

### Clarify completion

Update `spec.md` using the installed skill's clarification format.

Record accepted behavioral decisions.

Keep unresolved high-impact decisions explicit.

Do not proceed to planning with unresolved clarification gates that prevent a coherent design.

## 8. Phase C — $speckit-plan

Run the installed planning skill.

Preserve existing user stories, feature identity, acceptance criteria, and valid requirements.

Generate or reconcile:

- `plan.md`
- `research.md`
- `data-model.md`
- `contracts/http.md`
- `contracts/provisioning.md`
- `quickstart.md`

Follow the actual plan template, research phases, design phases, Constitution Check, and applicable hooks.

### C1. Correct the migration baseline finding

Treat approved Unified V6 as the schema freeze reference.

Distinguish inherited V6 SQL from Repair-introduced SQL.

The presence of 0010–0016 relative to staging is not automatically a Repair schema violation.

However, future staging integration must account for all inherited migrations.

Keep staging integration blocked if the required schema dependency has not been approved and established.

Do not automatically merge V6 into staging.

### C2. Deployment and startup safety

Inspect:

- `docker/entrypoint.sh`
- `docker/Dockerfile`
- `src/database/embed.go`
- `src/server/cmd/migrate/main.go`
- Actual database migration runner
- `.github/workflows/deploy.yml`

Observed behavior in V6:

- Migration SQL is embedded into application build artifacts.
- `littlebird-migrate` applies pending SQL to `DATABASE_URL`.
- Docker entrypoint executes the migrator before starting Go API.
- Deployment workflow contains a staging Coolify webhook.

Do not rely on API-level environment validation to prevent pre-API migration execution.

Plan separate readiness gates for:

1. Code implementation.
2. Development/test database access.
3. Startup against protected databases.
4. Staging integration.
5. Staging deployment.
6. Post-deployment acceptance.

Before any protected startup that can execute migrations, require verified database identity and applicable migration safety conditions.

Before staging webhook invocation, require an enforceable release hold point with an assigned owner.

Require evidence of:

- Expected commit SHA.
- Candidate image digest.
- Embedded migration inventory.
- Approved database identity.
- Applied migration ledger.
- Zero unauthorized pending SQL.
- Schema compatibility.
- Recovery readiness.
- Deployment authorization.

Inspect whether GitHub Environment approvals or another actual release control can enforce the hold.

Do not assume an environment declaration proves reviewer protection exists.

Do not modify startup initialization behavior during this remediation.

If no enforceable control exists, keep the affected rollout blocked.

Local code development does not depend on a successful staging deployment.

Any initialization of an empty disposable test database using existing migrations requires an explicitly authorized test-environment policy; it must never be confused with permission to migrate shared databases.

### C3. Credential incident containment

Preserve the original C3 finding until the affected credentials and remediation status are verified.

Identify the affected environment without exposing secret values.

Require sanitized, owner-attested evidence of revocation, rotation, expiration, or effective containment.

Do not use affected credentials while containment is unresolved.

Do not automatically block unrelated development using independently verified safe resources.

### C4. Constitution technology compliance

Read the current root `requirements.txt`.

The inspected branch declares:

- Go language: 1.27
- Go toolchain: go1.27.3
- Node.js: 24.22.x
- TypeScript: 6.0.3
- TypeScript strict: true
- React: 19.3.1
- Vite: 8.3.6
- Phaser: 4.2.1

Treat these as repository-declared requirements, not proof that each version is installed or available.

The inspected Dockerfile selects `node:24-alpine`.

The inspected deployment workflow selects Node 24.

Plan enforcement of the exact approved Node release line in relevant CI and container build stages.

Require version verification that fails on mismatch.

Verify availability and compatibility of the declared versions rather than inventing image tags.

Do not relax or modify the Constitution to bypass compliance.

### C5. Teaching-only architecture

Use:

- `lessons`
- `teachings`
- `fg04_lesson_manifests.payload`

Plan the required ADR-04 compiler and phase-aware projection within Repair scope.

Do not create a separate teaching version table.

Apply consistent teaching eligibility checks across all relevant Start services.

Account for the existing positive `attempt_results.total_count` constraint.

Teaching-only reading must not be modeled as an empty graded attempt.

Preserve existing instructional content and historical manifest behavior.

### C6. Media resource architecture

Inspect:

- Current FG04 manifest codecs.
- Current resource structures.
- FG02 authoring and upload services.
- Importer implementation.
- Existing R2 integration.
- `src/server/modules/lessons/attempts/resource_http.go`
- `src/server/shared/media/`

The existing `ReadResource` service reads resources from an attempt's manifest, checks ownership and version, protects restricted resources before submission, and rejects unavailable resources.

Do not assume it is an administrator resource registration API.

Reuse existing content and manifest persistence for resource identity where the verified model supports it.

Define:

- Stable resource ID.
- Resource version.
- Media role.
- Ordered page metadata.
- Immutable content reference.
- Authorized asset binding.
- Availability validation.
- Publication validation.
- Learner access rules.
- Historical attempt media preservation.

Evaluate existing manifest JSON as a possible representation.

If the draft authoring lifecycle cannot be represented using verified existing storage, document the blocker instead of adding a table or inventing a service.

### C7. Assessment form compilation and concurrency

Use:

- `assessment_forms.draft_definition`
- `assessment_forms.version`
- `assessment_manifests.payload`
- `assessment_manifests.content_hash`
- `assessment_question_refs`

Design draft concurrency using an existing schema-compatible mechanism.

Evaluate a revision token inside draft JSONB, content-based revision tokens, and appropriate transactional locking or compare-and-set behavior.

Document the selected mechanism and alternatives in `research.md`.

Do not add a `draft_revision` column.

Require atomic updates of draft content and derived question references.

Require atomic publication of:

- Frozen manifest.
- Form status and lifecycle fields.
- Derived question references.
- Current revision selection, where applicable.

Ensure a newly published row no longer has `draft_definition`, as required by migration 0013.

Do not mutate frozen published manifest content.

Do not claim SQL uniqueness alone prevents concurrent current-revision conflicts.

### C8. NEXUS and original-question grading

Preserve the approved initial ten-slot NEXUS matrix.

Do not confuse ten display groups with ten graded original questions.

Retain complete group membership.

The previous report defines expected graded question count as:

`12 + complete Part 6 group size + complete Part 7 group size`

Verify this against the actual feature specification.

Use migration 0016 for source question numbers, difficulty levels, and provenance.

Preserve source difficulty 1–6 versus game level 1–10.

Keep the approved qualifying maximum difficulty of 5 and existing unknown-difficulty policy.

Respect original question identity throughout selection, attempts, answers, and grading.

Use the shared FG04 grading engine and authoritative `attempt_results`.

Resolve NEXUS attempt-kind compatibility with migration 0015.

Do not attach `assessment_attempt_details` to a diagnostic attempt.

Do not produce an official TOEIC score or fabricate a score-conversion policy.

### C9. Data provenance and provisioning

The V6 documentation reports a disposable fit check using ETS 2024 Tests 1–10:

- 70 lessons.
- 2,000 questions.
- 70 tips teachings.
- Source difficulty counts: 74, 265, 1,113, 496, and 52 for levels 1–5.

These are documented fit-check results, not evidence of current bank contents.

The importer update was identified as a separate pending integration dependency.

Do not assume these records are present in the current development database.

Verify the reported 30-question pool separately.

Preserve the distinction between:

- Verified suitable question-bank coverage.
- Missing coverage.
- Unverified coverage.
- Already-correct default NEXUS form.
- Missing default form requiring publication approval.
- Proven shortage requiring reviewed fixture data.

Do not invent source data.

Provisioning must be separately authorized, deterministic, repeatable, and environment-scoped.

### C10. World placement and ownership

Use:

- `game_maps`
- `map_locations`
- `lesson_placements`
- `assessment_placements`

Preserve FG06 ownership of world placement.

Keep FG03 learner placement finalization separate.

Define deterministic eligible-location selection and service-enforced Part compatibility.

Do not make a full FG06/FG07 frontend migration mandatory unless required by approved Repair scope.

Respect FG09 boundaries.

Do not implement vocabulary-saving functionality merely because the vocabulary schema exists.

### C11. H4 — Recovery planning

Separate recovery readiness from recovery execution.

Recovery readiness must precede protected release operations.

Record:

- Known-good immutable image digest.
- Compatible prior schema and code revision.
- Approved publication compensation.
- Permitted data compensation.
- Retained attempt integrity.
- Retained resource references.
- Responsible owner.

Recovery execution must be possible when deployment identity, health, or E2E verification fails.

Do not make recovery depend on successful verification.

Distinguish:

- Code/image rollback.
- Publication rollback.
- Authorized data compensation.

Do not use SQL down migrations as routine Repair rollback.

Migration 0015 down behavior intentionally protects existing test history.

### C12. H5 — Media teardown

Define lifecycle behavior for:

- Cancellation.
- Leaving preparation.
- Target replacement.
- Revision replacement.
- Component unmount.
- Expired authorization.
- Partial transfers.
- Late asynchronous completion.

Plan appropriate TypeScript resource ownership and cancellation mechanisms.

Require abandoned preparation to be incapable of modifying readiness for a later target.

Define when temporary object URLs are released without invalidating resources still legitimately owned by active preparation.

Keep browser listening limits distinct from enforceable server authorization.

### Plan completion

Reevaluate the Constitution Check after design.

Every physical database mapping must identify the actual existing table, field, constraint, or JSON representation.

Mark proposed JSON representations as proposed design, not existing schema.

Record any missing infrastructure or schema dependency explicitly.

Keep `quickstart.md` focused on runnable validation scenarios, prerequisites, commands, and expected outcomes rather than full implementation code.

## 9. Phase D — $speckit-tasks

Run the installed tasks skill using the updated feature artifacts.

Preserve valid existing task IDs where practical.

Organize work according to approved user stories and dependencies.

Do not replace the existing 28 tasks and 60 saved test cases wholesale without justification.

Add or refine tasks for:

- V6 baseline verification.
- Repair schema-freeze verification.
- Credential containment.
- Node baseline enforcement.
- Teaching-only legacy protection.
- Lesson publication compiler.
- Media authoring flow.
- NEXUS form compiler and question-reference synchronization.
- Draft concurrency.
- Current revision selection.
- Shared attempt compatibility.
- Original-question grading.
- Scoped world placement.
- Media readiness and cleanup.
- Unified V6 integration tests.
- Staging integration gates.
- Pre-deployment approval.
- Recovery readiness.
- Post-deployment verification.
- Conditional recovery execution.

Only include tasks for approved Repair scope.

### Mandatory business-logic unit tests

The Constitution requires companion unit-test files for ALL new or modified business logic in both Go and TypeScript.

Integration tests and manual test cases supplement unit tests and do not replace them.

For each business-logic task, include:

- Implementation path.
- Companion unit-test path.
- Testable normal behavior.
- Boundary conditions.
- Applicable denial and failure conditions.
- Expected persistence effects.
- Execution command.
- Required evidence.

Use actual repository paths.

### Missing test coverage

Add explicit cases for:

#### H1

- Teaching-only direct legacy lesson start.
- Teaching-only direct legacy diagnostic start.
- Teaching-only prepared start.
- No graded attempts, grades, or grading-derived XP.
- Existing Question-only compatibility.
- Preserved historical instructional content.

#### H2

- Authorized new shared audio bound to a Part 3/4 group.
- Ordered Part 6/7 passage pages.
- Invalid resource version.
- Missing or unauthorized asset.
- Publication failure without partial visibility.
- Historical resource references remain valid.

#### H3

- Two editors with the same initial draft revision.
- First valid edit succeeds.
- Stale second edit is rejected.
- Concurrent publish preserves the winning revision.
- Derived question references remain consistent.
- Existing attempts retain their original versions.

#### NEXUS persistence

- Valid diagnostic versus test kind.
- No test-only metadata attached to diagnostic attempts.
- Complete group membership.
- Original-question deduplication.
- Correct/incorrect/unanswered reconciliation.
- Retry and concurrent submission consistency.
- Placement persistence failure.
- Historical attempt compatibility.

#### H4

- Recovery readiness before rollout.
- Wrong running image identity.
- Failed backend health.
- Failed or blocked E2E.
- Recovery execution without PASS dependencies.
- Retained attempts and resource integrity after recovery.

#### H5

- Transfer cancellation.
- Owned object URL release.
- Leaving preparation.
- Target/revision replacement.
- Component unmount.
- Late completion isolation.
- Cancellation followed by retry.

### Task dependency rules

- Local code implementation must not depend on staging deployment success.
- Database-dependent execution requires a verified compatible and authorized database.
- Security-sensitive operations require applicable credential containment.
- Staging release requires integration approval and an enforceable pre-startup hold.
- Recovery readiness precedes release.
- Recovery execution is conditional on failure.
- Release acceptance requires verified running revision and actual E2E PASS.

Do not create circular dependencies.

Do not mark implementation tasks complete.

## 10. Phase E — $speckit-analyze

Run the installed read-only analysis skill against the revised feature artifacts.

Reassess:

- C1–C4.
- H1–H5.
- NEXUS attempt-kind compatibility.
- Teaching policy versus V6 content model.
- Current revision concurrency.
- Migration 0009 dependency.
- Constitution compliance.
- Functional Group ownership.
- Schema freeze.
- Requirement and test coverage.
- Task dependency correctness.
- Staging and recovery safety.

Distinguish a specification gap from a runtime defect.

Distinguish artifact remediation from actual external verification.

Do not claim that a security incident, database state, deployment gate, or test has been verified merely because its corresponding task is written.

Do not modify artifacts during the analysis phase.

Recommend the owning Spec Kit phase for unresolved issues.

## 11. Requirements checklist review

Preserve the existing reviewer-owned CHK001–CHK040 markers.

If a reviewed requirement changes materially, identify the affected checkbox for human re-review.

Do not automatically check or clear reviewer-owned markers.

Keep the built-in requirements-quality checklist separate from the custom Repair checklist.

If additional checklist coverage is needed, use the actual `$speckit-checklist` workflow without duplicating existing requirements unnecessarily.

Do not treat checklist completion as implementation or test completion.

## 12. Required reports

### 12.1 Database baseline comparison

| Item | Unified V6 | Repair | Staging | Evidence | Conclusion |
|---|---|---|---|---|---|

Include:

- Commit SHAs.
- Migration inventory.
- Direct schema differences.
- Repair-introduced differences.
- Inherited SQL.
- Runtime schema verification status.
- Migration 0009 dependency.
- Staging integration dependency.

### 12.2 Physical persistence mapping

| Requirement | FG owner | Existing table/field | Service | Read/write behavior | Constraint | Evidence |
|---|---|---|---|---|---|---|

Explicitly identify every proposed JSON extension and verify that it requires no DDL.

### 12.3 Finding remediation

| ID | Original severity | Revised severity | Artifact status | Runtime evidence | Blocking scope | Remaining action |
|---|---|---|---|---|---|---|

Report all nine original findings, plus newly verified findings.

Use separate statuses for:

- Resolved in specification.
- Resolved in plan.
- Resolved in tasks.
- Decision required.
- Partially resolved.
- Blocked.
- Not applicable with justification.

Runtime evidence must be classified independently:

- VERIFIED
- UNVERIFIED
- NOT EXECUTED
- PENDING OWNER APPROVAL

### 12.4 Traceability metrics

Report actual updated counts for:

- Functional requirements.
- Acceptance criteria.
- Success criteria.
- Tasks.
- Saved test cases.
- Mapped and unmapped requirements.
- Companion unit-test coverage plans.
- Reviewer-owned checklist status.
- Remaining critical and high findings.

Do not assume the previous counts remain unchanged.

### 12.5 Implementation readiness

| Stage | Status | Blocking finding | Required next action |
|---|---|---|---|
| Specification review | | | |
| Code implementation | | | |
| Unified V6 database-dependent execution | | | |
| Unified V6 integration testing | | | |
| Staging integration | | | |
| Staging deployment | | | |
| Release acceptance | | | |

Use READY, CONDITIONALLY READY, BLOCKED, or UNVERIFIED.

Do not use a staging-only blocker to incorrectly reject independent local implementation.

## 13. Non-negotiable restrictions

- Do not modify Unified V6 SQL.
- Do not add, edit, delete, or renumber migrations.
- Do not execute DDL during remediation.
- Do not change automatic initialization.
- Do not invent tables, columns, existing services, or database contents.
- Do not provision question data.
- Do not access protected databases without authorization.
- Do not expose credentials.
- Do not deploy or trigger Coolify.
- Do not merge branches.
- Do not implement deferred FG functionality.
- Do not bypass the Constitution.
- Do not fabricate test results.
- Do not automatically complete reviewer-owned checklists.
- Do not execute `$speckit-implement`.

## 14. Final execution sequence

Execute the workflow in this order:

1. Read-only baseline investigation.
2. `$speckit-clarify`
3. Complete required clarification decisions.
4. `$speckit-plan`
5. `$speckit-tasks`
6. `$speckit-analyze`
7. Human requirements checklist review.

Stop at the appropriate decision boundary when stakeholder approval is required.

After analysis, report the modified artifacts, verified evidence, unresolved decisions, and readiness classification.

Preserve feature 006 and the existing approved Repair scope.

The outcome must be an implementation-ready specification and task plan grounded in the actual Unified Database V6 schema, with future staging deployment independently gated.
