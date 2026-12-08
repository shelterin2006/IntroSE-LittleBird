# Little Bird — Spec Kit Repair Prompts v3 (Notion Server-Aware; Two-Phase)

**Date:** 2026-12-01
**Source:** user-requested repairs for FG01/FG02/FG03/FG04; user-supplied Notion export (`luongcode.zip`); current repository `AGENTS.md`, constitution, existing `.specify` integration, CI workflows.
**Primary repo:** https://github.com/THANForeigner/IntroSE-LittleBird/tree/staging
**Staging:** https://staging-littlebird.shel.id.vn
**DB access:** https://db-littlebird.shel.id.vn (Cloudflare Zero Trust institutional email OTP)
**Staging media:** https://media-staging.shel.id.vn
**Sanitized companion:** `LittleBird_Server_Context_SANITIZED.md` (keep with these prompts, or copy a reviewed sanitized version into project documentation).

> SECURITY: The original Notion export contains plaintext credentials. Rotate/revoke those credentials, restrict the original document, and never pass those values to an agent, logs, markdown, or Git. The prompts below intentionally contain **no credentials**.

## Two-phase execution (NEW in v3)

**Phase A — Original comprehensive repair:** Run original prompts **0–10** as written below. Complete its own reviewed PR(s), CI, verified Coolify staging deploy and live server E2E; retain `docs/test/littlebird-repair/` evidence. **Do not create the follow-up branch before Phase A is PASS.**

**Phase B — A SEPARATE NEW BRANCH/PR, only after Phase A PASS:** See **`LittleBird_T12_T03_U01_Followup_SpecKit_Prompts.md`** in the same ZIP. That file contains independent prompts B0–B9 for the three P0 tasks Tech–T12 (cross-FG contracts, user ownership, `LessonCompleted`, Tech/UI review), Tech–T03 (real FG04 API, persisted answers/feedback), and UX/UI–U01 (real-data Parts 1–7 UI). Create **one new feature branch from the then-current verified staging**, a **new Spec Kit feature directory**, **one PR** and **separate test evidence**. Do not retroactively mix these three tasks into Phase A `tasks.md`. Only implement missing/unfinished requirements after verifying the Phase A code, not duplicating completed work.

**All other policies remain:** immutable database v6+0016, staging-only safe QA, no production, security/credentials redaction, test-driven implementation, review/CI/deployed-SHA/E2E gates.

---

## Execution policy

- Large repair: run the full flow **0 Audit → 1 Specify → 2 Clarify → 3 Plan → 4 Checklist → 5 Generate Test Cases → 6 Tasks → 7 Analyze → 8 Implement → 9 Converge → 10 CI/Deploy/Staging Release Gate**. Existing constitution already mandates Security-First and companion unit tests, so **do not rerun or rewrite `/speckit-constitution`** unless the team explicitly approves a governance amendment.
- The repo currently uses the Spec Kit **`agy` integration** with files under `src/.specify`, `src/.agents/skills`, `src/specs`. Work from `src/` as the Spec Kit root while treating the entire repository as implementation scope. Use the slash skill syntax supported by the actual IDE (`/speckit-specify`, etc.); if unavailable, select the installed equivalent skill instead of fabricating shell commands.
- Dev branches are created **from `staging`**, PRs target `staging`, reviewed and CI-verified; only approved milestone releases go `staging` → `main`. Do not directly push protected branches.
- **Database schema immutability:** no new migrations, DDL, added/removed/altered tables/columns/FKs/indexes, truncation, or database reset. Existing migrations 0010–0016 must remain unchanged. Only explicitly authorized, narrow **staging-only DML** for missing NEXUS data is within scope.
- **Staging server, not an isolated local mock, is the required final integration environment.** Unit tests can run locally/CI; real server/browser E2E must then pass against staging and its PostgreSQL/R2 services.
- Keep environment boundary explicit: **`littlebird_staging`** and R2 **`littlebird-staging`** are staging; **`littlebird_prod`** and R2 **`littlebird-prod`** are production, out of scope.
- Preserve historical attempts and published manifests, independent question IDs, answer-grading semantics and existing user data. Redact secrets/PII from evidence.
- A **small commit may be created after local tests** to allow PR CI to run. A change is **not DONE** until peer review, required GitHub CI, deployment of the intended SHA, staging health and server E2E are verified. Failed checks require a concrete fix and rerun; external blockers remain `BLOCKED`, never falsely `PASS`.
- Always maintain traceability `requirement → task → test ID → commit/PR → CI run → staging version → result/defect`. Course artifacts use English Markdown; generated test cases and evidence belong under `docs/test/` and within the relevant Spec Kit feature directory where appropriate.

---

## 0. Preflight Audit & Server Baseline (ordinary agent prompt, NOT a Spec Kit slash command)

```text
You are the integration lead auditing Little Bird before a large Spec Kit repair. DO NOT implement application code or change any live data yet.

Read the current staging source, `AGENTS.md`, `CONTRIBUTING.md`, `requirements.txt`, constitution, existing Spec Kit specs, tests, `.github/workflows/{test,lint,deploy}.yml`, Docker configuration and the user's sanitized Notion export summary.

Ground the environment in the actual export and verify where authorized:
- Azure VPS with Coolify + Traefik; GitHub Actions → private GHCR → Coolify webhook → staging app.
- Separate Postgres databases `littlebird_staging` / `littlebird_prod` (production forbidden).
- Coolify-injected `DATABASE_URL`; never print/read out a database password.
- Staging Adminer: https://db-littlebird.shel.id.vn, protected by Cloudflare Zero Trust institutional OTP. Access only with an approved user identity. Verify the selected DB is `littlebird_staging` and begin in read-only mode.
- Cloudflare R2 staging bucket `littlebird-staging`, public URL https://media-staging.shel.id.vn; production media is entirely out of scope. Validate CORS, MIME, cache, URLs and reachability without mass downloads.
- Notion's migration notes are general documentation, NOT approval to introduce migrations. Verify the migration-on-start behavior will not modify schema.

Audit all FG01/FG02/FG03/FG04/FG06/FG09 contracts and existing code. Identify which code already supports published manifests, group resources, parts 1–7, listening audio, teaching lessons, admin rights, NEXUS assessment form and independent attempt persistence. Audit `questions.difficulty_level` vs game question level.

For NEXUS, examine the current 30-question selection through an authorized read-only staging query and compare it to the 10 required display groups. Record only IDs, TOEIC Parts, difficulty levels, group IDs, resource availability, and missing coverage. Do not invent IDs or dump question answers/user data.

Collect baseline: staging and repo Git SHAs; open PR and workflow statuses; actual docker image identity (if readable); health and error logs; reproducible test commands; rollback procedure; known authorization gaps. A webhook 2xx response is NOT successful deployment proof.

Output `docs/analysis-and-design/littlebird-repair-baseline.md` with verified facts vs inferred facts, data ownership, exact gaps, risks, environment matrix, regression baseline, blockers, and evidence URLs. No code, database or infrastructure mutations.
```

## 1. `/speckit-specify` — Comprehensive feature specification

```text
/speckit-specify

Create a feature named `littlebird-toeic-repair`. Read current staging code and the baseline audit. Follow the existing repository constitution and established FG IDs: FG01 Authentication, FG02 Administration/Content, FG03 Onboarding/Placement, FG04 TOEIC Lessons; FG06 owns world placements and FG09 vocabulary memory.

HARD CONSTRAINTS: PostgreSQL unified v6 + migration 0016 must not change; no DDL/migrations. No production DB, bucket, server or deployment changes. Backward compatibility with staging Go/React APIs, existing content and historical attempts is mandatory. Use the real `littlebird_staging` and staging R2 as final integration resources, subject to authorized test access. All business logic needs companion unit tests. Published question IDs and independent grading remain stable.

FEATURE REQUIREMENTS

FG01 ADMIN USERS: list/create learner/admin accounts with secure authorization; disable/revoke sessions; role management without privilege escalation; permanent deletion only if safe for dependent records and retention, otherwise report restriction. Never log passwords or PII.

FG02 CONTENT: Admin author Question-only or Teaching-only lessons, never mixed. Select one TOEIC Part/skill; choose map and compatible location, default to first deterministically eligible map. Map placement is owned by FG06. Question lessons are graded; Teaching-only lessons are not graded and must never award FG04 XP. Group Builder: Part 3/4 has one shared audio and three *independent* question records; Part 6/7 preserves complete passage groups. Teaching kinds include vocabulary, grammar, tips/tricks, strategy, examples. Vocabulary-save is an extension interface for FG09, without fake successful UI actions. Shared publication compiler must produce validated manifests on publish (Admin and importer), with controlled versioning to preserve existing attempts.

FG03 NEXUS: initial Admin-editable published default form is exactly TEN DISPLAY GROUPS in this order:
(1) Part1 difficulty 3, one question;
(2) Part1 difficulty 5, one question;
(3) Part2 difficulty 3, one question;
(4) Part2 difficulty 5, one question;
(5) Part3 group difficulty 5, all 3 questions share 1 audio;
(6) Part4 group difficulty 5, all 3 questions share 1 audio;
(7) Part5 difficulty 3, one question;
(8) Part5 difficulty 5, one question;
(9) Part6 complete passage, group difficulty 5, ALL questions;
(10) Part7 complete reading group, group difficulty 5, ALL questions.

`questions.difficulty_level` uses the 1–6 SOURCE DIFFICULTY scale, not game level 1–10. Proposed group difficulty: MAX of member source difficulties (must have maximum exactly 5 for group-level 5). Clarify only if code/business requirement proves a conflict. Ten steps != ten graded questions; every original question is scored separately. Select existing IDs from the currently used 30 questions first; then query the existing authorized staging bank; only if inadequate, plan reviewed, idempotent, transaction-scoped staging DML. Never fabricate IDs, alter difficulties dishonestly, or overwrite existing questions, media or attempts. Default NEXUS runs before any Admin edit. Admin may edit quantity/order/selection and publish versions without altering old attempts. FG03 interprets results, FG04 owns grading.

FG04 COMMON: before Start, fetch and fully preload all required images and audio, report progress, fail/retry cleanly; never expose answers or explanations before submission. Listening audio uses icon-only Play, no Pause/Resume/Replay in ordinary UI, one controller per audio group; clearly specify limitations across refresh/devtools/reconnections without persistent schema changes. Cyberpunk but understandable UI strings (e.g., Initialize Signal, Jack In Answer, Signal Secured). Keep accessibility, keyboard navigation, responsive two-column layout.

FG04 BY PART: Part 1 image left, answers right, Play under image. Part 2 Play and 3 answer choices in one row. Parts 3/4 3 independent questions on one scrollable screen sharing a single audio. Part 5 UI and logic unchanged except common improvements. Parts 6/7 image instead of OCR text, answers to side, image click-to-zoom modal; retain OCR in source data, include multi-page Part 7 when present.

SEPARATION: FG01 identity; FG02 content and publication; FG03 onboarding/placement selection; FG04 delivery/attempt/grading; FG06 map placements; FG09 vocabulary memory. No unauthorized cross-module writes.

SECURITY AND DELIVERY: Coolify-injected DATABASE_URL, no hardcoded credentials. Staging media from R2 `littlebird-staging`, not production R2. Do not auto-run production R2 sync. Implement through reviewed staging PRs, required CI, deployed-SHA verification, real server E2E, and defect evidence; no green claim for unexecuted tests.

SPEC OUTPUT: measurable stories and AC, normal/negative/boundary flows, contract expectations, publication version policy, preload readiness definition, security and threat model, test case traceability, and staging rollout/rollback gates. All generated Spec Kit artifacts remain under `src/specs/`.
```

## 2. `/speckit-clarify` — Close true ambiguities, do not reopen fixed decisions

```text
/speckit-clarify

Clarify the active Little Bird repair spec using the baseline audit, source code, existing SQL and sanitized server architecture. Do NOT reopen decisions explicitly fixed in the user specification (schema remains immutable; 10 NEXUS groups; grouping remains UI-only; each answer independently graded; no mixed Question/Teaching Lessons).

Prioritize:
1. Meaning and authoritative storage of source difficulty 1–6 versus game level 1–10, including group difficulty policy.
2. Available 30 NEXUS questions, missing group/media coverage and selection fallback, without inventing staging data.
3. Secure, complete pre-attempt media loading through R2 staging; CORS, cached bytes, browser limits, expired resources, retry and authorization without answer leakage.
4. No-pause/replay UI semantics vs server-enforced anti-replay limitations without new DB fields; interruption and refresh behavior.
5. Exact published assessment manifest/version and FG03 placement-record integration using existing tables and constraints.
6. How to save draft grouping/teaching metadata using existing JSONB/entities while avoiding loss of content and historical changes.
7. Safe Admin account deletion and permission boundaries.
8. Use of existing map/location tables and first-eligible-map default.
9. Staging QA data isolation, idempotent DML and rollback, R2 test object cleanup.
10. CI/rollout evidence: distinguish successful GitHub CI, GHCR push, Coolify webhook acceptance, running deploy and E2E PASS.

If a material business ambiguity remains, ask up to the supported focused questions. Otherwise choose backward-compatible documented behavior and record the decision. Update spec Clarifications. Do not implement or change schemas.
```

## 3. `/speckit-plan` — Architecture and deploy-aware implementation design

```text
/speckit-plan

Plan the approved feature to run on the EXISTING staging infrastructure: Azure VPS, Coolify + Traefik, GitHub Actions, GHCR, PostgreSQL staging `littlebird_staging`, and Cloudflare R2 staging `littlebird-staging`. Use only Coolify-provided `DATABASE_URL` and R2_* config keys; never embed credentials. Actual `.github/workflows` and Docker runtime files supersede outdated descriptive notes if they differ.

Maintain existing stack React+Vite+strict TypeScript, Go, PostgreSQL, Phaser per repository requirements.txt and constitution. No new schemas, migrations, constraints or automatic DB init changes. Existing migration 0016 is immutable. No production operations. Keep FG ownership explicit.

Design:
- Shared publication compiler/validator and immutable published versions with correct manifest fields.
- Question metadata mapping for source_number/difficulty 1–6 and game level 1–10, without falsifying existing values.
- Assessment compiler/default NEXUS seeder (10 display groups) and FG03–FG04 runtime/placement integration using existing relational tables + JSONB.
- A read-only selection audit, dry-run and reviewed, transactional, idempotent staging-only DML provisioner with before/after IDs; no write when existing coverage suffices.
- Media Preflight API and readiness manager that loads actual bytes before Start; resource authorizations, R2 URL selection for staging, CORS, MIME, cache, retries, timeouts and quota/size limits. Never expose answer keys.
- Group-based UI state and independent attempt answers; a single one-way listening playback controller shared by grouped questions, with documented security limits.
- Part-specific React renderers; image zoom accessible modal; responsive layouts and Cyberpunk terminology.
- Admin user/role operations, deletion restrictions, session invalidation.
- Question-only versus Teaching-only authoring/publishing and Teaching reader without fake graded attempts/XP.
- FG06 placement adapter and future FG09 vocabulary save port.
- Unchanged historical attempt snapshots; schema diff checks; backward-compatible APIs and failed-deploy recovery.

Create actual `plan.md`, `research.md`, `data-model.md` (existing schema only), `contracts/*` (HTTP schemas and error/RBAC contracts), and `quickstart.md` (reproducible commands for unit, CI and real staging E2E). Include application ↔ R2 URLs and PostgreSQL environment matrix (staging vs production isolation); Docker/GHCR/Coolify verification using expected Git SHA and healthy service evidence, not merely webhook acceptance.

Record source-backed decisions vs assumptions. Supply an exact validation/rollback strategy for code and for staging data. Do NOT implement yet.
```

## 4. `/speckit-checklist` — Requirements quality, NOT executable tests

```text
/speckit-checklist

Generate reviewer-owned requirements-quality checklists under the active feature's `checklists/` directory. Cover scope, security/RBAC, immutable database schema, staging isolation, publication, NEXUS 10 groups + level policy, media R2 preflight, CORS/expiry, audio replay limitations, each of Parts 1–7, independent grading, teaching-only/XP, Admin account lifecycle, accessibility, source versions, CI/Coolify/deployed SHA and traceability.

Every checklist item must assess whether a requirement is complete, measurable, consistent, precise and testable. Do not mark items as verified and do not confuse requirement checklists with executable functional tests.
```

## 5. Generate Test Cases (ordinary agent prompt; test files are generated by the agent)

```text
Using the active Spec Kit spec/plan/contracts/ACs, generate a minimum of 50 persistent test-case definitions across at least 5 use-case families (10+ each): (1) FG01 Admin users; (2) FG02 lesson publishing/teaching/world placement; (3) FG03 NEXUS selection/default/version/placement; (4) FG04 TOEIC Parts1–7/grouped answers/media/audio; (5) integration/staging security/history/recovery.

Save to `docs/test/littlebird-repair/{TEST_PLAN.md,TEST_CASES.md,TRACEABILITY_MATRIX.md,TEST_EXECUTION_RESULTS.md,BUG_REPORTS.md,STAGING_VERIFICATION.md}` and link from the active `src/specs/` feature. English Markdown + Mermaid when useful; add documentation attribution as required in course docs.

Test schema: stable TC-ID (e.g. TC-FG04-P03-001), UC-ID, requirement-ID, acceptance criteria, prerequisites, non-secret test data, steps, expected result, automation/manual classification, target environment (unit/local, CI, or **real staging server**), actual result, timestamp, commit SHA, CI URL, deployment/image ID, evidence path, bug ID. Use NOT_RUN or BLOCKED initially, not PASS without execution.

Must cover: all 10 NEXUS groups plus actual graded-question count; source difficulty 3/5; complete Part 6/7 passages; Part 3/4 1 audio → 3 independent answers; media preflight; audio interruption and no pause/replay UI; CORS/MIME/cache; browser zoom; Admin RBAC, deletion and session revocation; publish rollback; teaching-only no XP; stale manifest/attempt invariants; environment leak prevention; staging R2 cleanup; deploy SHA identity, health and E2E. Require companion Go/TS tests for every business rule and later recording of actual outcomes.

No destructive tests on shared learner accounts, production DB or production R2. Use isolated QA fixtures on staging and document cleanup. Do not claim to have run tests at this generation step.
```

## 6. `/speckit-tasks` — Vertical slices and evidence gates

```text
/speckit-tasks

Generate precise, dependency-ordered, independently reviewable `tasks.md` for this feature. Use approved spec, plan, contracts and saved TC IDs. Keep task IDs and acceptance criteria traceable.

Slices:
S0 Safe baseline, schema diff guardrails, R2/DB config, QA fixtures.
S1 FG02 publication compiler and question metadata consistency.
S2 FG04 preflight + secure staging R2 loading + playback state machine.
S3 FG04 Part1/2/3/4/5/6/7 renderers, group navigation and image modal.
S4 FG03 NEXUS 10-group selection, existing 30-question audit, transactional staging-only data provision if needed, assessment manifest/runtime/placement.
S5 FG01 user management + server RBAC + session revoke.
S6 FG02 Questions/Teachings editor + group builder + FG06 placement adapter.
S7 Teaching delivery + future FG09 vocabulary-save interface.
S8 Regression tests, CI PR gate, Coolify staging rollout, deployed SHA validation, real staging E2E, evidence and recovery.

Each task must state scope, exact source/test files, dependencies, user story, TC IDs, owner/reviewer, task-branch naming, recommended Conventional Commit, local verification, CI, staging E2E and documentation deliverables. Unit tests are mandatory for changed business rules; integration and server E2E supplement them.

No DDL/migrations, production access, secret printing or unreviewed data changes. PRs go to `staging`, not `main`.
```

## 7. `/speckit-analyze` — Read-only cross-artifact check (MUST follow Tasks)

```text
/speckit-analyze

Perform read-only consistency analysis across the active spec.md, plan.md, tasks.md, contracts, checklists and saved TC IDs. Compare with constitution and verified staging architecture. This command does NOT edit files.

Raise CRITICAL findings for: any database schema or migration modification; accidental production DB/R2 usage; unresolved authorization or secret leak; loss of historical attempts; wrong NEXUS group/level/question counts; missing independent question grading; no real server E2E gate; missing companion business-logic unit tests; wrong or unverified deployment process.

Raise HIGH findings for: missing Part renderer, unsafe shared audio/replay, resource leaks, invalid or missing manifests, no teaching-only delivery, broken stale-version behavior, insufficient rollback, or uncovered acceptance criteria.

Provide exact file/section references and actionable remediation. Do not proceed to implementation while material CRITICAL/HIGH issues remain; send them through clarify/plan/tasks review.
```

## 8. `/speckit-implement` — Core MVP, database freeze, focused implementation batches

> **Current execution amendment (feature 006):** Prompts 0–7 above are retained as historical workflow instructions. Do not rerun completed phases or restore outdated assumptions. From this point onward, use the latest approved `src/specs/006-littlebird-toeic-repair/` artifacts and the following execution rules. Unified V6 is the authoritative **schema** baseline for Repair development; staging is a separate integration/release target. Real staging E2E remains mandatory for Phase A acceptance, not for starting independent local coding. If an earlier prompt conflicts with these execution rules, reconcile the affected current artifacts through the appropriate Spec Kit skill before executing; never override `AGENTS.md`, the Constitution, approved requirements, or reviewer-owned gates.

### 8A. Implementation (repeat for each approved dependency-ready batch)

```text
/speckit-implement

Read AGENTS.md, CONTRIBUTING.md, requirements.txt, src/.specify/memory/constitution.md, the actual installed implementation skill, current feature 006 artifacts, latest analysis, reviewer checklist and saved test cases. Use src/ as the Spec Kit project root (SPECIFY_INIT_DIR=src if running from repository root). Resolve the existing feature directory; do not create a new feature.

GOAL: Finish the smallest secure, correct, testable implementation of the APPROVED Repair MVP. Work only on one dependency-ready batch of actual tasks.md IDs. Do not invent task IDs, expand functionality or restart specification from scratch.

ENTRY GATE:
- Verify applicable Spec Kit prerequisite/checklist gates and human approval. Preserve reviewer-owned markers. Do not bypass a mandatory gate or treat unreviewed requirements as approved.
- Read the latest analysis and distinguish core implementation blockers, protected-environment blockers and staging-only release blockers. Stop affected work on material unresolved security, correctness or schema issues. Independent coding may proceed only where the installed skill and approved task dependencies permit.
- Verify the repair HEAD, working tree, actual approved V6 pin, and relevant application baseline. Preserve user changes. Follow existing Jira/branch/PR policy; do not switch, rebase, merge or create replacement branches automatically. Escalate any conflict between the current branch ancestry and the staging-based PR workflow.

DATABASE FREEZE:
- Schema reference: https://github.com/THANForeigner/IntroSE-LittleBird/tree/feat/unified-database-v6
- Previously inspected commit: 65c3bed66133c67f694c3450042f2eb98c2fc37a. Use the actual approved pin recorded by current artifacts; report drift rather than silently advancing it.
- No new, edited, deleted or renumbered migration files; no schema DDL, added tables/columns/indexes/constraints, database reset, truncation or destructive repair; no change to automatic database initialization. Inherited V6 migrations are not Repair changes.
- Use existing schema, JSONB, repositories, services, transactions and storage only where verified. Normal authorized application DML and approved isolated QA fixtures are permitted; direct bank/fixture provisioning requires separate approval. No unauthorized live writes.
- Check direct tree differences and merge-base-relative differences against the approved V6 database baseline, plus staged/unstaged/untracked changes to src/database/. Inspect schema-affecting changes elsewhere too. Do not infer safety from git status or an empty unstaged diff alone. Distinguish legitimate non-schema test changes from schema changes.
- If a requirement cannot be safely implemented without modifying the schema, record BLOCKED with the exact constraint and smallest scope-adjustment proposal. Do not silently drop approved requirements.

MVP PRIORITY (derive real dependency order from tasks.md; these are suggested batches, not new task IDs):
B0 Foundation: V6 freeze checks, Node baseline enforcement, isolated test prerequisites, shared contracts and security foundations.
B1 FG01: role/session/account lifecycle and server-side authorization.
B2 FG02/FG04 shared foundation: existing content/manifest compiler, teaching-only Start guard, shared attempt engine and grading invariants; split further if necessary.
B3 FG02/FG06: minimal authoring, authorized resource registration/binding, publication and approved placement integration.
B4 FG03/FG04: default NEXUS ten display groups, draft/current revision concurrency, grading and atomic learner placement.
B5 FG04 client: media preparation, one-play group behavior, Parts 1–7, teaching reader, accessible responsive UI and results.
B6 Integration: complete Admin and Learner vertical slices, regression/security tests and evidence.
Use already implemented code where it satisfies the current acceptance criteria. Keep all approved core requirements; defer unrelated FG expansion, standalone media management, adaptive testing and redesigns.

CORE INVARIANTS:
- H1: reject teaching-only targets before attempt creation on legacy lesson Start, legacy diagnostic Start and Prepared Start; preserve historical mixed content, valid question lessons, zero teaching grading/XP.
- H2: preserve approved Option A. Authorized administrators select existing or register authorized new media in the scoped editor. Recheck current authority at registration, binding and publication; keep resource identity/version, media roles and page order consistent. Never repurpose attempt_resources as a global registry or overwrite published/historical bytes. Failed publication keeps the prior version. If safe registration is blocked by existing persistence/storage, report that operation BLOCKED; do not substitute Option B without approval.
- H3: atomic draft revision and expected-current checks using the approved V6-compatible design. Explicit refresh/retry on conflict, one consistent current revision, synchronized question refs and immutable historical manifests. No new revision column.
- NEXUS: preserve the approved initial ten-slot matrix, complete groups, source difficulty 1–6 versus game level 1–10, qualifying group maximum exactly 5 where required, original question IDs, and graded total 12 + complete Part 6 size + complete Part 7 size. Use shared grading, correct + incorrect answered + unanswered = total, stable retry/concurrent submission, and atomic placement finalization. Respect diagnostic/test-kind restrictions in migration 0015.
- Security: deny by default; enforce RBAC, session validity, account state, owner checks, applicable forged-request protection and answer/review disclosure boundaries. Protect final enabled admin and retention. No secrets/PII in evidence.
- Media: zero-resource activity can be ready; verify full usable bytes for required media; retry, cancel, release owned object URLs and reject stale completions. Enforce browser replay behavior without claiming server anti-replay guarantees that do not exist.

PER-TASK LOOP:
1. Identify actual task/FR/AC/TC IDs, owners, prerequisites, source paths and companion tests. Select the smallest cohesive change.
2. Add/fix companion Go or TypeScript unit tests for every new or modified business rule, including E1 mappings for QuestionGroup.tsx and Question.tsx where applicable. Reproduce defects and cover denial, boundaries and failure paths.
3. Implement minimal source changes. Preserve historical data and compatibility; no unrelated refactors.
4. Run focused unit tests first. Before ANY SQL-backed test (including indirect invocations such as T024), establish E2: authorized isolated test DB, correct identity, compatible V6 schema, safe isolation and credential containment. Inspect test setup for implicit migrations, resets or writes before running it.
5. Run relevant regression checks. Inspect actual scripts/workflows and working directories before selecting commands. Enforce requirements.txt Node baseline (reported 24.22.x); do not loosen it. Candidate commands from repo root, when prerequisites are met:
   - Go (from src/): go vet ./...; go test -race -count=1 ./...; go build ./...
   - Frontend (from src/client/, or actual applicable frontend): npm ci; npm run typecheck; npm test; npm run build
   - Configured lint/security/Spec Kit checks.
   Do not execute an entire test suite that includes unverified SQL-backed tests. Run safe subsets and record omitted checks as BLOCKED/NOT_RUN with reason. Never weaken assertions or checks.
6. Verify schema freeze, review diff and update linked test evidence with actual outcomes. Mark implementation task checkboxes only as permitted by the installed skill and only after that task's required work/checks are met. Do not mark deployment-dependent tasks complete based on local tests.
7. Report local implementation status, remaining test gaps and recommended next dependency-ready batch. Create small Conventional Commits only after applicable local checks and with authorization, stage explicit files, preserve unrelated changes. Push a task PR only with authorization. Do not merge or trigger Coolify in this prompt.

NEXUS DATA AND MEDIA:
Use a verified V6-compatible isolated development/test environment for early integration. First inspect approved question data read-only; prefer verified existing selection, then deterministic eligible bank fallback. Unknown coverage is not permission to write. Distinguish correct default/no-op, bank reuse, missing form requiring separately approved form-only publication, and proven shortage requiring reviewed fixture inserts. No invented IDs, difficulty, provenance or question content. Separate dry-run from authorized apply; require transaction, current-revision protection, before/after IDs and approved compensation.

For eventual staging testing use only authorized littlebird_staging / littlebird-staging and applicable staging media URLs. Never touch production or expose secrets. Credential owner must attest revocation/rotation/effective containment before affected access. Use scoped QA identities and object keys, preserve referenced media, clean only approved unreferenced QA objects.

OUTPUT:
- Selected batch and actual task IDs; changed files; linked FR/AC/TC IDs.
- Actual test commands, results and sanitized evidence; list skipped/blocked checks.
- V6 pin, database diff checks and any remaining dependency.
- Local implementation status, PR/CI status and staging release status SEPARATELY.
- Next batch recommendation and explicit blockers/owners.

Stop after the selected batch. Do not automatically merge, deploy, execute protected provisioning, or proceed to Phase B.
```

### 8B. PR and CI preparation (ordinary agent prompt)

```text
Review the selected completed implementation batch against AGENTS.md, constitution, actual task IDs and test evidence. Verify the approved V6 pin, schema freeze and no unrelated changes. Check branch ancestry and prospective staging merge diff independently; if inherited V6 migrations would be introduced into staging, route that schema dependency to the DB owner and do not merge the Repair PR until approved staging integration requirements are met.

With explicit authorization, create small commits if needed, push the task branch, open the Jira-linked PR targeting staging and request independent peer review. Follow actual PR template and required CI. Verify results for the exact PR head SHA; fix actionable failures through focused regression tests and corrective commits. Preserve reviewer decisions and do not self-approve.

A PR may be prepared while staging is blocked. Passing local checks or PR CI does not authorize merging, database startup or deployment. No merge until Prompt 10 pre-merge controls are established. Record READY_FOR_REVIEW / CI_PASS / FAIL / BLOCKED as applicable; no false DONE.
```

## 9. `/speckit-converge` — Close material Core MVP gaps without scope creep

```text
/speckit-converge

Follow the installed converge skill in src/.agents/skills/. Compare current source and actual tests against the approved feature 006 spec.md, plan.md, contracts and tasks.md, latest analysis and persistent test cases. Do not modify application code, database, migrations, reviewer markers or existing task definitions in this step.

Prioritize complete learner and administrator vertical slices:
- Learner: auth -> default NEXUS -> grading -> placement -> world/lesson access -> teaching reader or TOEIC attempt -> results.
- Admin: authorized account/content operations -> draft -> questions or teaching -> media binding -> eligible placement -> validate/publish -> learner access.

Inspect remaining material gaps: H1 legacy guard, H2 media authorization handoff, H3 revision/refresh/retry, NEXUS ten-slot selection and original-question grading, historical content/attempt compatibility, Parts 1–7, media readiness/replay/cleanup, FG01 security, FG06 ownership, E1 companion tests and E2 SQL-backed test prerequisites. Verify actual tests rather than assuming task checkbox completion proves behavior.

Classify each gap as:
1. CORE_MVP_DEFECT: missing or incorrect approved behavior.
2. REQUIRED_TEST_GAP: missing mandatory test or actionable failed test.
3. ENVIRONMENT_OR_RELEASE_BLOCKER: unavailable external evidence, unsafe DB access, credential containment, staging integration/deploy prerequisites.
4. OUT_OF_SCOPE_IMPROVEMENT: not necessary to meet approved requirements.

Append only genuine missing in-scope work to tasks.md, as permitted by the installed skill. Link actual requirement/AC/TC IDs, source/test paths, dependency, owner, expected result and blocking scope. Do not duplicate existing pending tasks, create fictitious requirements, or convert absent external evidence into an application defect. Do not mark external blockers as resolved. Report out-of-scope improvements separately, without adding them to the MVP.

If a material requirement/design conflict is found, return it to clarify/plan/tasks rather than inventing behavior. Route genuine new tasks through another focused Prompt 8 batch; do not automatically implement them in this step.

Recheck convergence before Phase A release and after relevant corrective batches. Do not require staging E2E after every local task; retain required staging acceptance for integrated changes and Phase A completion.
```

## 10. Staging Release Gate — PRE-MERGE, PRE-WEBHOOK and POST-DEPLOY (ordinary agent prompts)

> Run 10A **before any merge that could cause staging auto-deployment**. Run 10B only after 10A passes and an authorized merge occurs. Run 10C after verified deployment. Never allow a post-deploy check to substitute for prevention of unsafe startup.

### 10A. Pre-merge and pre-webhook safety

```text
Act as release verification engineer for the reviewed Repair PR(s) targeting staging. Read current workflows, Docker entrypoint, embedded migration runner, approved artifacts and actual GitHub/Coolify controls. Do not merge, trigger a webhook, start a protected container or modify any database until the applicable gate is satisfied and the responsible human authorizes the operation.

Gate A — PR and integration:
- Verify exact PR head SHA, independent peer approval, required CI for that revision, approved V6 pin, schema-freeze comparisons and prospective merge diff against current remote staging.
- Verify staging's approved schema integration dependency. Inherited 0010–0016 are not Repair-authored migrations, but they may still be introduced by a staging merge. If required schema is not yet present/approved, stop and route to DB owner separately. Do not merge the database foundation as a side effect of Repair.
- Verify required Node version and actual CI/build evidence. No bypasses.

Gate B — Enforceable deployment hold:
- Establish a real owner-controlled pre-webhook hold AND a pre-merge hold where merge can trigger deployment automatically. Inspect workflow/environment approval settings and any alternate auto-deploy path; do not assume an environment declaration alone proves enforcement.
- Verify the hold prevents startup of unapproved images and cannot be bypassed by the automatic path. If no enforceable hold exists, keep the merge/rollout blocked as applicable.
- Verify sanitized credential containment evidence for affected staging DB/R2 access.
- Obtain authorized read-only evidence for correct littlebird_staging DB identity, compatible catalog, applied migration ledger and zero pending SQL for the candidate. Before merge, review the expected merge inventory and available evidence; after image build, attest the actual embedded inventory and immutable candidate digest before webhook/startup.
- Bind authorization to the exact image/digest and target DB/configuration. If candidate digest does not exist until after merge, do not claim pre-webhook verification is complete; the enforced hold must remain active until actual image and DB checks pass.
- Establish recovery readiness: known-good immutable image digest, schema compatibility, responsible operator, approved publication/data compensation and retained attempts/media protection.
- Do not change migration files or automatic initialization behavior; no DDL, no down migrations, no production.

Output exact SHA, sanitized evidence references, owner, gate status and missing prerequisites. A human-authorized merge may proceed only if the pre-merge gate passes; deployment authorization remains separate and contingent on candidate-specific checks. On missing evidence, report BLOCKED and preserve safe local work.
```

### 10B. Candidate image and actual deployment verification

```text
After the authorized staging merge, identify the exact merge SHA and published immutable GHCR image digest. Confirm the image contains the expected approved migration inventory and that current authorized staging DB identity, catalog and applied ledger match it with zero pending SQL. Recheck credential containment and recovery readiness. Keep pre-webhook hold in place if any condition is missing or has drifted.

Only the authorized release owner may approve the verified candidate and invoke/release the Coolify deployment path. Do not infer approval from a CI PASS or a webhook receipt.

Verify separately: required CI/build for the evaluated revision, GHCR publication, webhook acceptance, actual completed deployment, running image/digest and expected commit, Traefik reachability, Go API database-backed health and sanitized startup logs. A static-mode 200 response or webhook 2xx alone is not proof of a healthy backend.

If running identity or health is wrong or unverified, stop acceptance. Follow approved recovery procedure as applicable without waiting for E2E PASS. Do not blindly retry, use down migrations, or touch production. Report PASS/FAIL/BLOCKED for each gate with evidence.
```

### 10C. Real staging E2E, recovery and acceptance

```text
Run authorized real browser/API integration tests against https://staging-littlebird.shel.id.vn only after verifying its running SHA/digest and database-backed health.

Use isolated QA accounts/data and scoped staging media. Verify actual current staging database and bucket boundaries: littlebird_staging / littlebird-staging, with approved staging media delivery (https://media-staging.shel.id.vn for applicable public assets). Respect protected-resource delivery and cache policy. Never use littlebird_prod / littlebird-prod, real shared users for destructive tests, or production media sync.

Run applicable changed-path tests for each deployed slice and full approved Phase A regression/E2E before final Phase A PASS:
- FG01 Admin RBAC, session revocation, account lifecycle and denial.
- FG02 approved authoring, media registration/binding, publication, conflict handling and preservation of prior versions.
- Teaching-only approved placement and reader; no graded Start, grade or XP; historical mixed content remains accessible.
- FG04 Parts 1–7, complete media bytes, CORS/MIME/cache/authorization, shared audio for three independent answers (P3/P4), zoom/ordered complete passages (P6/P7), Part 5 regression, media teardown/retry.
- FG03 default NEXUS ten groups, correct difficulty and complete membership, actual graded count, correct/incorrect/unanswered reconciliation, stable submission and placement persistence.
- Historical attempts, retained content/media, isolation and applicable rollback scenarios.

NEXUS provisioning, if required, needs verified shortage or missing default, reviewed dry-run, separate authorization and transaction receipts; never fabricate data or overwrite history. Confirm no unauthorized schema/ledger changes or unexplained data changes. Clean only approved unreferenced QA objects and preserve retained attempt/media references.

Update docs/test/littlebird-repair/{TEST_EXECUTION_RESULTS.md,BUG_REPORTS.md,STAGING_VERIFICATION.md,TRACEABILITY_MATRIX.md}. Include TC/FR/AC/task IDs, UTC time, test command or steps, expected/actual, commit/PR, CI run, image/deploy identity, environment and sanitized evidence. Use PASS, FAIL, BLOCKED or NOT_RUN for individual cases; do not mark an unexecuted case PASS.

Recovery is conditional on deployment identity/health failure or failed/blocked E2E as appropriate; it never depends on verification succeeding. Use the approved known-good compatible image and authorized compensation only. If recovery itself is unsafe or unauthorized, stop and escalate to owner. Retain evidence. For code defects create focused corrective tasks/PRs and rerun applicable gates, not blind retries.

Report separate statuses:
- LOCAL_IMPLEMENTATION and LOCAL_TESTS
- PR_REVIEW and REQUIRED_CI
- STAGING_INTEGRATION and PRE_WEBHOOK
- RUNNING_REVISION and BACKEND_HEALTH
- STAGING_E2E and PHASE_A_RELEASE

Final release status: PASS, FAIL or BLOCKED. Only PASS after all required review, CI, deployment and real E2E gates authorizes declaring the relevant release/slice Done. Phase A PASS additionally requires all approved Phase A core requirements, full acceptance coverage and retained evidence. No production promotion without separate human milestone approval.
```

---

## Expected files

```text
src/.specify/memory/constitution.md                    # existing, do not overwrite
src/specs/006-littlebird-toeic-repair/
  spec.md
  plan.md
  research.md
  data-model.md                                       # verified existing schema + approved JSON design
  contracts/
  quickstart.md
  tasks.md
  checklists/                                         # reviewer-owned markers
docs/analysis-and-design/littlebird-repair-baseline.md
docs/test/littlebird-repair/
  TEST_PLAN.md
  TEST_CASES.md
  TRACEABILITY_MATRIX.md
  TEST_EXECUTION_RESULTS.md
  BUG_REPORTS.md
  STAGING_VERIFICATION.md
```

**Interpretation of commit/CI/deploy policy:** Local implementation and task-specific tests can finish before staging is ready. Preserve the distinction between implementation task completion under the installed skill and release acceptance under the Constitution. Commits/PRs may be prepared with authorization after applicable local checks. A merge that can auto-deploy must be held before it occurs; actual candidate digest and database safety must be verified before webhook/startup. CI, webhook acceptance, running revision and real staging E2E are separate evidence. No protected branch bypass, no unauthorized merge, no production operations.

---

## 11. Phase B follow-up — T12, T03, U01 (new branch + separate PR only after Phase A PASS)

```text
Do not start Phase B during feature 006 implementation, local convergence, or while any required Phase A release gate remains FAIL/BLOCKED/NOT_RUN.

After documented Phase A PASS on staging, read LittleBird_T12_T03_U01_Followup_SpecKit_Prompts.md from the original bundle and execute its B0–B9 workflow, subject to the same Constitution, security and database-freeze policies.

Verify then-current staging SHA, schema compatibility and actual Phase A implementation before creating the one new feature branch, separate Spec Kit feature directory and separate PR authorized for Phase B. Do not start from an obsolete Phase A commit.

Scope remains Tech–T12 (cross-FG contracts, user ownership, LessonCompleted, Tech/UI review), Tech–T03 (real FG04 API and persisted answers/feedback), and UX/UI–U01 (real-data Parts 1–7 UI). Implement only verified missing work; do not duplicate Phase A functionality. Keep separate test evidence. No schema expansion or automatic production promotion.

If the separate follow-up prompt file is unavailable, report that dependency instead of fabricating B0–B9.
```
