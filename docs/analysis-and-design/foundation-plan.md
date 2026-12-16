# Foundation Implementation Plan

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

Status: Proposed. No implementation, approval, or test completion is asserted.

## 1. Inputs and Working Rules

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

- Scope and acceptance criteria: [Foundation specification](../../requirements/foundation-spec.md).
- Workflow: [CONTRIBUTING.md](../../../CONTRIBUTING.md). All work starts on a task branch from current `staging`; never push directly to protected branches.
- FG01–FG04 match current canonical IDs in the Constitution/Project Plan/Vision; the older proposal has different IDs. Use the [specification index](../../requirements/foundation-spec.md) to access each feature's separate Spec Kit spec, plan and design artifacts.
- The estimates below are provisional working-day windows for one Foundation iteration, not committed calendar dates. Thân confirms capacity and Jira scheduling with the team.
- Preserve the existing `src/.specify/` and `src/.agents/` tooling. Use the root `requirements.txt` technology baseline and the Spec Kit Constitution; framework choices must not override the recorded Go/React/TypeScript/Vite versions or the planned PostgreSQL database.

## 2. Milestones and Dependencies

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

| Milestone | Proposed window | Deliverables | Exit gate |
| --- | --- | --- | --- |
| M0: Agree contracts | Days 1–2 | Scope, stack/session ADRs, schema, OpenAPI, DTO examples, fixture plan | All four owners review affected contracts; at least one non-author approval per PR |
| M1: Shared skeleton | Days 2–3 | Client/server shells, configuration, migrations, shared errors, API mocks, CI baseline | Clean setup and migration commands work; CI runs agreed checks |
| M2: Parallel packages | Days 3–6 | FG01 auth; FG02 authoring; FG03 profile/diagnostic; FG04 learner delivery/validator | Each package passes its acceptance tests against frozen contracts |
| M3: Integrated journey | Days 7–8 | Real adapters replace mocks, deterministic seeds, end-to-end journey | Fresh database → seeded content → register → onboard → diagnostic → lesson → persisted feedback |
| M4: Stabilize and release | Days 9–10 | Security/error regression, documentation/PDFs, staging demonstration, release PR | Peer approval, passing CI, staging acceptance, merge to main, Jira closure |

```mermaid
flowchart TD
    M0[Approve architecture, schema, API contracts] --> M1[Skeleton, migration baseline, CI, mocks]
    M1 --> A[FG01: sessions and RBAC]
    M1 --> B[FG02: authoring and publication]
    M1 --> C[FG03: profile and onboarding with mocks]
    M1 --> D[FG04: lesson UI and shared validator with mocks]
    A --> I[Integrate protected APIs]
    B --> I
    D --> E[FG03: diagnostic grading and seed integration]
    C --> E
    I --> J[End-to-end checks on staging]
    E --> J
    J --> R[Release to main and close Jira]
```

No package waits for another package's complete UI: approved DTOs and deterministic mocks enable parallel work. Real diagnostic grading depends on FG04's validator; publishable sample lessons depend on FG02's constraints; protected integration depends on FG01.

## 3. Task Breakdown and Ownership

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

Task IDs below are planning labels, not existing Jira keys. Create/link actual Jira tickets before opening PRs. Reviewers are proposed assignments, not recorded approvals.

| Task | Owner | Concrete output | Dependencies | Proposed reviewer |
| --- | --- | --- | --- | --- |
| FND-01 | Phúc; all owners contribute | Confirm baseline; ADRs for unlisted dependencies, PostgreSQL version, migration runner, sessions/CSRF, password hashing, rate limits | None | Thân |
| FND-02 | Dũng; Phúc coordinates | Initial schema/ERD, constraints, migration ownership and order | FND-01 | Ngọc |
| FND-03 | Thân; all owners contribute | OpenAPI endpoints, DTOs, error examples, public/admin separation | Scope and FND-02 | Phúc |
| FND-04 | Phúc; coordinate with Giang | Project skeleton, configuration validation, `.env.example`, formatter/linter, CI/test commands | FND-01 | Thân |
| FG01-01 | Phúc | Users/profile transaction, password hashing, register/login/logout/me | FND-02–04 | Thân |
| FG01-02 | Phúc | Session expiry/revocation, RBAC, ownership helpers, CSRF/origin/rate-limit tests | FG01-01 | Dũng |
| FG01-03 | Phúc | Registration/login screens, session restoration, protected routing | FND-03–04; mock auth allowed | Ngọc |
| FG02-01 | Dũng | Content repositories, DTOs, draft CRUD, publication/archive rules | FND-02–04 | Thân |
| FG02-02 | Dũng | Admin lesson/question forms and lists, validation/error states | FG02-01; auth mock until FG01 | Phúc |
| FG03-01 | Ngọc | Profile/goal APIs and screens, persistence and ownership tests | FND-02–04; auth mock until FG01 | Phúc |
| FG03-02 | Ngọc | Diagnostic definition, start/resume/result flow, placement rules | FND-03; FG04-01 for real grading | Thân |
| FG03-03 | Ngọc; Dũng reviews content | Original fixtures/audio attribution, development/test seed runner, scenario data | FG02-01, FG03-01, FG04 attempt schema | Dũng |
| FG04-01 | Thân | Pure answer validator, immutable attempt membership, save/submit/result services | FND-02–04 | Phúc |
| FG04-02 | Thân | Published lesson APIs, lesson/question/audio/feedback screens, mock adapter | FND-03–04; FG02-01 for real content | Dũng |
| FND-05 | All four; Thân coordinates | Real API integration, E2E scenarios, regression fixes | All package tasks | Giang proposed for QA coordination |
| FND-06 | Ngọc coordinates; all owners contribute | Setup guide, test report, PDF exports, staging evidence and release checklist | FND-05 | Non-author team member |

Giang's QA/CI involvement follows his documented specialist role and must be confirmed with him; it does not transfer ownership of the four requested packages.

## 4. Implementation and Integration Sequence

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

1. Review this specification, resolve decisions, and commit ADRs and OpenAPI before implementation. Enumerate request/response schemas, required fields, status codes, and examples for every endpoint.
2. Scaffold only the agreed structure. Document executable setup, development, migration, seed, lint, format, and test commands in README once tooling exists; do not present invented commands as runnable.
3. Merge a shared migration baseline first: users → sessions/profiles/onboarding → lessons/questions/options/keys → diagnostics/membership → attempts/items/answers. Phúc coordinates globally unique migration IDs; each owner reviews their tables.
4. Generate/validate DTOs and mocks from approved contracts. Keep privileged answer-key fixtures on the server/test side, never in frontend production assets.
5. For each package, first write failing acceptance-focused tests, implement the smallest behavior, then refactor. Unit-test grading/placement without HTTP or database dependencies.
6. Build backend and frontend slices in focused PRs, keeping each PR linked to one task. Use branches such as `feat/foundation-auth`, `feat/foundation-content`, `feat/foundation-onboarding`, and `feat/foundation-lessons`.
7. Replace mock adapters with real APIs. Confirm session credentials/CSRF, authorization, DTO compatibility, save/reload, immutable published content, and repeat submission behavior.
8. Run migrations/seeds on a fresh disposable database and rerun seeds. Test migration upgrades from the baseline without erasing data. Destructive resets are limited to explicitly identified disposable databases.
9. Demonstrate the journey on `staging`, record test evidence and limitations, and resolve defects. Open the reviewed release PR to `main` only when the full scheduled milestone is implemented, verified, and accepted; do not release a partial package independently.

## 5. Validation Plan

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

| Layer | Required checks | Responsible owner |
| --- | --- | --- |
| Unit | Field validation, grade correct/incorrect/unanswered, placement at 40%/70% and skill 60%, percentage rounding | Each package; Thân grades, Ngọc placement |
| Database | Fresh migration, upgrade, FK/uniqueness/check constraints, seed repeatability, transaction rollback | Each table owner |
| Auth/security | Duplicate email, role injection, generic login failure, expired/revoked/disabled session, CSRF, rate limit, unauthorized admin access, cross-user access | Phúc with package owners |
| Content | Invalid publication, draft isolation, archived visibility, immutable published items, referenced deletion rejection | Dũng |
| Contract | Validate actual responses and mocks against OpenAPI; verify public DTOs exclude keys/explanations | All API owners |
| Attempt integration | Foreign option/question rejection, reload saved selection, archived-content resume, concurrent/repeated submit, post-submit write rejection | Thân; Ngọc diagnostic cases |
| UI | Loading, empty, validation, permission, network failure/retry; labels and keyboard-operable forms/options; usable agreed desktop viewport | Each screen owner |
| End-to-end | Register/login → profile/goals → diagnostic/result → lesson/result → reload/logout; admin creates/publishes content visible to learner | All four; proposed Giang coordination |

Record commands, environment, expected/actual results, and pass/fail evidence under `docs/test/`. CI should run formatting/lint, unit/integration/contract tests, and build once the toolchain is chosen; use disposable test services and no production credentials.

## 6. Risks and Change Control

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

| Risk | Mitigation |
| --- | --- |
| Unlisted dependency versions or session strategy remain undecided | Preserve the recorded stack; block affected implementation at M0 until ADR approval |
| Product IDs confused with Foundation IDs | Include the mapping in task/PR descriptions and retain proposal numbering |
| Contract/schema drift between developers | Version OpenAPI and migrations together; require affected consumers to review changes |
| FG03/FG04 duplicate grading or attempt tables | Shared validator and attempt service owned by FG04; FG03 owns diagnostic orchestration/placement |
| Answer leakage or tampering | Server-only keys, response-schema tests, ownership checks, server-calculated grades |
| Editing content changes historical results | Immutable published versions and immutable attempt membership; archive instead of delete |
| Unavailable or unlicensed sample audio | Approve a playable original/licensed fixture during M0 and record attribution |
| Sample diagnostic mistaken for official scoring | Label practice guidance, publish versioned heuristic rules, avoid official-score claims |
| Scope exceeds iteration capacity | Preserve the six-question vertical slice; defer additional content and non-Foundation features explicitly |

For a contract change, the proposing owner updates the specification, OpenAPI, migration impact, fixtures, tests, and affected adapters in the same coordinated change. Thân tracks schedule impact; Phúc resolves technical disagreements according to the contribution guidelines.

## 7. Release Checklist

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

- [ ] Team approves scope, ADRs, OpenAPI, schema, diagnostic heuristics, and fixtures.
- [ ] All acceptance criteria have linked passing test evidence.
- [ ] Fresh setup, migrations, seeds, and seed rerun work from documented instructions.
- [ ] No secrets, raw tokens, answer keys, or real private data leak through client assets/logs.
- [ ] Non-author reviews are recorded; CI passes and review discussions are resolved.
- [ ] Staging demonstration covers both learner and admin journeys.
- [ ] README, `.env.example`, test report, known limitations, and Markdown/PDF deliverables are updated.
- [ ] Approved release reaches `main`; Jira tasks are then marked Done under the existing DoD.
