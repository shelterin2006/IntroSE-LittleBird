# Little Bird Repair — Core MVP Completion and Database Freeze

## 1. Objective

Prioritize completion of the existing Little Bird MVP repair feature instead of expanding architecture, requirements, or database scope.

Target feature:

`src/specs/006-littlebird-toeic-repair/`

Read the latest Phase E analysis report, all 40 reviewer-owned checklist findings, and the existing feature artifacts.

Focus on remaining issues that materially affect:

- Core learner journeys.
- Core administrator journeys.
- Security.
- Content publication.
- NEXUS diagnostic.
- TOEIC Parts 1–7.
- Attempt and grading correctness.
- Media readiness.
- Historical compatibility.
- MVP integration and validation.

Do not restart the specification process or create a new feature.

## 2. Authoritative database and hard constraints

Use Unified Database V6 from:

https://github.com/THANForeigner/IntroSE-LittleBird/tree/feat/unified-database-v6

Previously inspected reference:

`65c3bed66133c67f694c3450042f2eb98c2fc37a`

Verify the approved V6 pin recorded by the current feature artifacts.

The latest review reports empty direct and merge-base database differences. Recheck them without changing the schema.

Hard constraints:

- No new SQL migrations.
- No changes to existing migrations.
- No new tables, columns, indexes, or constraints.
- No changes to Unified V6 SQL.
- No changes to migration 0016.
- No changes to automatic database initialization.
- No unauthorized DDL.
- No destructive data cleanup.
- No changes to existing Functional Group data ownership.
- No production operations.

Reuse verified existing tables, JSONB structures, repositories, services, transactions, and media storage.

Normal authorized application DML and approved isolated test fixtures are allowed during the appropriate implementation and test phases.

If a requirement cannot be implemented using the frozen schema, report the specific blocker and propose the smallest scope adjustment for stakeholder approval.

Do not invent database fields, existing services, or storage capabilities.

## 3. Spec Kit workflow

Follow:

- `AGENTS.md`
- `CONTRIBUTING.md`
- `requirements.txt`
- `src/.specify/memory/constitution.md`
- Actual installed skills under `src/.agents/skills/`

All Spec Kit artifacts must remain under `src/`.

Use `SPECIFY_INIT_DIR=src` when running prerequisite scripts from the repository root.

Preserve existing feature 006 and all valid approved clarifications.

Do not rerun `$speckit-specify`.

Do not repeat completed clarification sessions.

Use `$speckit-clarify` only if a remaining material behavioral decision cannot be derived from approved requirements.

Do not ask stakeholders to decide low-level implementation details that belong in technical planning.

Apply targeted corrections through:

1. `$speckit-plan`
2. `$speckit-tasks`
3. `$speckit-analyze`
4. Human checklist review
5. `$speckit-implement` only after applicable implementation gates and reviewer approval

Avoid endless specification refinement.

Do not expand the MVP merely to eliminate a documentation finding.

## 4. Priority P0 — Resolve core blockers

### P0.1 — Media registration and authorization

Related: CHK005, CHK006, CHK010, CHK011.

Preserve the approved Option A.

Authorized content administrators may select existing assets or register new assets within the scoped lesson editor.

Reuse verified media storage and existing persistence capabilities.

Define a server-verifiable authorization handoff from asset registration to draft binding.

Recheck current authority at registration, binding, and publication.

Validate:

- Resource identity.
- Resource version.
- Media role.
- Group membership.
- Ordered passage pages.
- Asset availability.
- Target draft eligibility.

Protect previously published resource bytes and historical attempt references.

Do not use `attempt_resources` as a global media registry.

Do not build a standalone media-management platform.

If new asset registration cannot be supported safely without schema changes, block that operation and report the dependency.

Continue independent existing-resource selection work where possible.

Do not silently replace approved Option A with Option B.

### P0.2 — NEXUS concurrency and publication

Related: CHK017, CHK037.

Use existing V6 persistence:

- `assessment_forms.draft_definition`
- `assessment_forms.version`
- `assessment_manifests.payload`
- `assessment_question_refs`

Define the missing expected-current revision field and HTTP refresh/retry contract.

Use schema-compatible atomic revision checking.

Preserve:

- Accepted draft edits.
- One consistent current revision.
- Immutable published manifests.
- Synchronized question references.
- Historical attempts.

Require explicit refresh and retry after stale conflicts.

Use the same concurrency protection for publication and approved compensation operations.

Do not implement collaborative editing, automatic merging, or a separate revision database.

### P0.3 — Teaching-only and legacy compatibility

Related: CHK003, CHK019.

Preserve the approved teaching-only behavior.

All graded Start paths must reject Teaching-only targets before attempt creation.

Cover:

- Legacy lesson Start.
- Legacy diagnostic Start.
- Prepared Start.

Teaching-only reading creates no graded attempt, grade, or grading-derived XP.

Preserve historical mixed content and existing valid Question-only behavior.

Define precise legacy HTTP error behavior and regression fixtures using the existing application error conventions.

Prefer shared business rules over duplicated endpoint-specific logic.

### P0.4 — Core authorization

Related: CHK005–009.

Ensure server-side enforcement of:

- Role permissions.
- Current session validity.
- Account status.
- Attempt ownership.
- Media access.
- Protected review access.

Apply the appropriate existing forged-request and CSRF protections to learner Start, answer, and submit operations.

Apply equivalent protection to administrator registration, binding, and publication operations.

Do not expose answer keys, credentials, or protected review media before the permitted lifecycle stage.

Do not log personal email addresses unless a documented and approved operational requirement requires them.

Preserve deletion eligibility, retained data, and final-enabled-admin protection.

### P0.5 — Default NEXUS and grading

Related: CHK012–018.

Focus on one complete working default NEXUS journey.

Preserve the approved initial ten-slot matrix.

Verify actual question-bank coverage.

Distinguish verified coverage, missing coverage, and unknown coverage.

Do not invent questions, difficulty values, source numbers, or provenance.

Use migration 0016 fields for verified source difficulty and question number.

Keep source difficulty 1–6 distinct from game level 1–10.

Preserve complete group membership and original question identity.

The expected graded question count remains:

12 + complete Part 6 group size + complete Part 7 group size.

Reuse the shared FG04 attempt and grading engine.

Ensure exactly one grading outcome per original question.

Ensure correct + incorrect answered + unanswered equals total.

Preserve idempotent submission and transactional FG03 placement finalization.

Clarify FR-007:

Restrictions on shortage-only writes apply to fixture or bank writes.

A missing default form may require separately approved form-only publication.

Do not provision or publish data during specification remediation.

### P0.6 — Safe test execution

Related: E2, CHK036, CHK040.

Place verified isolated database access before every SQL-backed test.

This includes SQL-backed tests invoked indirectly through shared tasks such as T024.

Before SQL-backed execution, verify:

- Authorized test environment.
- Database identity.
- Unified V6 compatibility.
- Safe test isolation.
- Applicable credential containment.

Do not assume a database is safe because it is labeled development or staging.

Run independent database-free unit tests without waiting for unrelated deployment gates.

### P0.7 — Constitution and companion tests

Related: C4, E1, CHK035, CHK040.

Enforce the repository-declared Node.js baseline, currently reported as `24.22.x`, in applicable CI and Docker build stages.

Verify the actual current requirements file.

Do not weaken the Constitution.

Add direct companion unit-test mappings for every new or changed business rule.

Explicitly resolve missing mappings for:

- `QuestionGroup.tsx`
- `Question.tsx`

Use actual repository test conventions.

Do not substitute manual or integration tests for mandatory unit tests.

## 5. Priority P1 — Complete MVP usability

### Media readiness

Related: CHK021–027.

Explicitly define zero-resource readiness.

A valid zero-media activity must not be blocked by media readiness.

Complete the CORS contract for the actual browser transfer workflow:

- Applicable methods.
- Applicable request headers.
- Expected response headers.
- Preflight requirements.
- Byte-range behavior, where used.
- MIME and cache expectations.
- Authorization and expiry behavior.

Preserve cancellation, retry, object URL cleanup, and late-completion isolation.

Use existing media services.

Do not build advanced streaming or caching infrastructure outside the current scope.

Keep the existing initial planning limits until verified fixture and browser tests support approved acceptance thresholds.

### TOEIC Parts 1–7

Related: CHK028–035.

Preserve the existing approved layouts and functionality.

Prioritize:

- Correct group membership.
- Shared audio for Parts 3–4.
- Independent answers for every original question.
- Exactly three Part 2 choices.
- Part 5 regression preservation.
- Complete Part 6 passage membership.
- Ordered Part 7 passage pages.
- Accessible image zoom.
- Keyboard operation.
- Visible focus.
- Clear loading and error states.

Define a small representative viewport matrix.

Define expected reading order, focus order, modal dismissal, announced status, and overflow behavior.

Do not introduce advanced animations or unrelated UI redesigns.

### World placement

Related: CHK020.

Preserve the existing V6 placement ownership and Part compatibility rules.

Provide actionable errors for stale selection and temporary placement unavailability.

Do not expand the entire FG06 or FG07 implementation.

### Traceability

Related: CHK040.

Add missing FR references, owner references, gate mappings, and expected evidence to the identified shared tasks.

Preserve valid existing task IDs and saved test cases where practical.

Do not regenerate unrelated artifacts.

## 6. Independent environment and release gates

### Credential containment — C3

Require sanitized owner-attested containment for affected credentials.

Block access to affected resources until containment is confirmed.

Do not expose secrets.

Do not block independent safe local coding or database-free testing solely because unrelated staging credentials remain unresolved.

### Staging release safety — C2

Retain pre-merge and pre-webhook holds.

Require an enforceable deployment hold point before startup can run migrations against a protected database.

Require the approved candidate migration inventory, correct database identity, compatible catalog, applied ledger, and zero pending SQL before Repair rollout against protected staging.

Do not change startup migration behavior.

Do not trigger deployment during remediation.

### Recovery

Preserve separate recovery readiness and conditional recovery execution.

Recovery must remain possible after deployment or E2E failure.

Do not require successful E2E completion before rollback.

Do not use down migrations or destructive database operations as routine Repair recovery.

### Release verification

Separate:

- Local implementation readiness.
- Authorized Unified V6 testing readiness.
- Staging integration readiness.
- Staging deployment readiness.
- Release acceptance.

A staging-only blocker must not automatically block unrelated local code implementation.

## 7. MVP scope control

Prioritize the following complete vertical slices.

### Learner

Authentication → NEXUS → grading → learner placement → world access → lesson selection → teaching reader or TOEIC attempt → results.

### Administrator

Authentication and RBAC → account/content management → lesson draft → questions or teaching → media binding → placement → validation → publication → learner access.

Preserve already-approved feature requirements.

Do not expand into:

- New AI assistant capabilities.
- New quest systems.
- Adaptive testing.
- New TOEIC scoring engines.
- Full vocabulary or spaced-repetition systems.
- New game-world systems.
- Standalone media management.
- Database redesign.

Any previously approved requirement that cannot be completed must remain explicitly BLOCKED or be changed only through stakeholder approval.

## 8. Required targeted artifact changes

Inspect and update only where necessary:

- `spec.md`
- `plan.md`
- `research.md`
- `data-model.md`
- `contracts/http.md`
- `contracts/provisioning.md`
- `quickstart.md`
- `tasks.md`
- Existing test case documents

Do not change reviewer-owned checklist markers.

Preserve the existing approved clarifications.

Separate specification defects from missing execution evidence.

## 9. Final analysis and readiness

Run `$speckit-analyze` after targeted corrections.

Produce:

### Remaining finding summary

| Finding | Severity | MVP impact | Resolution | Evidence | Blocking scope |
|---|---|---|---|---|---|

### Implementation priorities

| Task | FG owner | Priority | Dependencies | Implementation path | Companion test |
|---|---|---|---|---|---|

### Schema freeze verification

Report the actual Git comparisons against the approved Unified V6 baseline.

Confirm whether the proposed repair requires any schema or migration changes.

### Readiness assessment

| Stage | Status | Remaining blocker |
|---|---|---|
| Requirements review | | |
| Code implementation | | |
| Safe V6 integration tests | | |
| Core MVP completion | | |
| Staging integration | | |
| Staging deployment | | |

Do not fabricate evidence.

Do not claim that a runtime condition has been verified because its corresponding requirement is written.

Do not execute protected database operations, deployment, or unrestricted implementation automatically.

Stop after producing the revised analysis and readiness report for human approval.

The final objective is the smallest secure, correct, testable implementation of the approved Repair MVP using the existing Unified V6 schema.
