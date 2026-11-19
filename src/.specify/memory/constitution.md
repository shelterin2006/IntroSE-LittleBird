<!--
Sync Impact Report (temporary review material; remove before committing)
Version change: 2.1.0 -> 2.2.0 (MINOR: expanded security and unit-test obligations)
Modified principles:
- Security Requirements -> Security Requirements (Security-First enforcement)
- Testing and Validation -> Testing and Validation (mandatory companion unit-test files)
Added sections:
- Core Principles: I. Security-First; II. Mandatory Unit Tests for Business Logic
Renamed sections: Compliance and Governance -> Governance
Removed sections: None
Related sections synchronized: Spec Kit Constitution Checks; Review Gates and Definition of Done
Template review: plan, spec, and tasks templates remain unchanged; the constitution supplies
runtime gates and explicitly overrides optional-test wording for mandatory tests.
Deferred TODOs: TODO(RATIFICATION_DATE) retained; actual team adoption date is unknown.
-->
# IntroSE-LittleBird Constitution
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

## Core Principles

### I. Security-First

Security MUST be a design constraint from specification through release. Every feature MUST
identify protected data, trust boundaries, applicable threats, and security acceptance checks
before implementation. Designs and implementations MUST apply least privilege, deny access by
default, validate untrusted input at system boundaries, and enforce authorization on the server.
Security-sensitive failures MUST deny the protected operation without exposing secrets or private
data. Reviewers MUST block changes with unresolved security requirements or failing security
checks. These rules prevent security from being deferred until after feature delivery; the
Security Requirements section supplies the detailed obligations.

### II. Mandatory Unit Tests for Business Logic

ALL business logic, whether in the backend or frontend, MUST have an accompanying unit-test file.
Business logic includes validation rules, calculations, authorization decisions, scoring,
progression, rewards, and other domain decisions or state transitions, regardless of file type.
Every new or modified business rule MUST include a new or updated unit-test file in the same PR.
The file MUST be traceable to the implementation through the project's test naming convention
or an explicit mapping in the PR. Existing business logic MUST receive missing companion tests
when it is modified.

Tests MUST assert observable business outcomes for normal cases, boundaries, and applicable
invalid-input, failure, and access-denial cases. Empty test files, skipped tests, and assertions
that do not verify business outcomes do not satisfy this requirement. Integration or manual
tests supplement unit tests and MUST NOT replace them. A business-logic change MUST NOT merge
without its companion unit-test file and passing results. This keeps domain behavior verifiable
and protects it against regressions.

## AI System Directive

AI assistants working on this repository MUST strictly enforce and comply with this Constitution
when generating specifications, plans, tasks, code, tests, documentation, and reviews. Before
completing work, they MUST check the result against the applicable principles and review gates.
They MUST NOT bypass requirements, invent approvals, or grant themselves policy exceptions.
If a request cannot be fulfilled within these rules, they MUST identify the conflict and seek
an explicit resolution rather than produce work that violates the Constitution.

For conflicting project documents, AI assistants MUST use Governance's explicit precedence
rules for branching and this document's attribution. Other unresolved policy conflicts MUST
be reported for a team decision before proceeding with the affected work.

## Technology Standards

- Contributors and AI assistants MUST read the repository-root
  [requirements.txt](../../../requirements.txt) before writing specifications, plans, tasks,
  implementation, dependency changes, or development/CI/deployment configuration. This file is
  the authoritative technology-version baseline; use its values instead of assuming the latest
  releases or reusing version suggestions from older documents.
- The selected baseline uses **Go** for the backend, **TypeScript and React with Vite** for the
  frontend, **Node.js** as the frontend build runtime, and **Phaser** for the 2D world.
  PostgreSQL remains the planned database; its version and other unlisted dependencies require
  a recorded technical decision rather than an invented version pin.
- Follow the Go language version and toolchain separately, keep Node.js within its specified
  release line, use the exact TypeScript, React, Vite, and Phaser versions, and enable TypeScript
  `strict: true` as recorded in `requirements.txt`. Keep React DOM aligned with React when the
  frontend is initialized. Upgrading TypeScript requires checking the ESLint/typescript-eslint
  integration as well as the application build.
- `requirements.txt` is a cross-language version reference, not a pip installation manifest.
  Declare JavaScript dependencies in `package.json` and its lockfile, and the Go language and
  toolchain in `go.mod` when those projects are initialized. Application development environments,
  CI build jobs, container builds, and deployment configuration MUST agree with the recorded
  baseline. Separate tooling environments, such as the Spec Kit Python tests and Super-Linter
  container, retain their own dependencies; their runtimes do not select the application's stack.

## Security Requirements

- Specifications and plans MUST record the feature's security risks, required controls, and
  acceptance checks; task lists MUST include their implementation and verification. A check
  marked not applicable MUST include a reason for review.
- API keys, passwords, private keys, and other credentials MUST NEVER be committed to Git.
- Local development secrets MUST reside in an ignored `.env` file. Tracked `.env.example`
  values MUST be non-sensitive placeholders only. Environment variable additions or changes
  MUST update `.env.example` in the same commit.
- If a secret is accidentally committed, its owner MUST revoke or replace it immediately and
  inform the DevOps / Tester / Quality lead.
- Secrets, API credentials, passwords, and personal private data MUST NEVER be placed in AI prompts.
- Enforce role-based authorization on the server for protected administrator operations and
  test that learners cannot perform them. Protect authenticated sessions, validate inputs, use
  parameterized database queries, and test account recovery without exposing credentials.
- Limit data sent to the AI service to the context needed for a permitted request.

## Performance and Scalability

The Vision Document proposes, but does not establish as measured results, an initial dashboard
load under 2 seconds and standard authenticated API responses under 500 ms. It also proposes a
test with 100 concurrent users performing representative map and lesson activities, with AI
response times measured separately. Before testing, record the deployment, browser and device,
network conditions, data volume, duration, and tools; record response-time distribution, error
rate, and resource usage. The team must agree on the percentile, acceptable error rate, and
baseline workload before using the concurrency target as a pass/fail gate.

The UI/UX requirements add distinct frontend targets: an interactive landing page within
3 seconds on a 10 Mbps connection, a map rendering at least 50 fps on a mid-range laptop with
integrated graphics, audio starting within 2 seconds, and in-app page changes within 1 second.
These describe different operations from the dashboard/API targets above. Use the requirements'
measurement methods, record actual results, and resolve ambiguous acceptance conditions before
claiming a pass. Source: `docs/requirements/vision-ui-ux-input.md`, section 3.4.

## Code Quality and Maintainability

- Code MUST follow the standard style guide of the language or framework selected by the team.
  Identifiers MUST be descriptive and written in English. Unused code, commented-out code,
  hard-coded configuration values, and leftover debugging prints MUST NOT be submitted.
- Comments MUST explain the reason for a decision rather than repeat what the code does.
- The DevOps / Tester / Quality lead owns the shared linter and formatter configuration. Members
  MUST run those shared tools before opening a PR once the configuration is available.
- UI design MUST be done in Figma, with design links kept in `docs/analysis-and-design/`.
- AI-generated work MUST be treated as a draft. Its contributor MUST read, understand, test,
  and take responsibility for it, retain evidence in the agreed `AI-LOG`, and submit it through
  the same review process as other work. Shared AI skills and Spec Kit follow the team agreement
  and instructor guidance.

These rules keep contributions readable and maintainable across all five members.

## Git Branching and Pull Request Workflow

- `main` MUST remain stable and deployable. Direct pushes to `main` and `staging` MUST NOT be
  used; changes go through pull requests.
- Following CONTRIBUTING section 1, each Jira task MUST use one short-lived branch from the
  latest `staging`, named `<type>/<short-description>`. Supported types are `feat`, `fix`,
  `docs`, `refactor`, `test`, and `chore`.
- Task PRs MUST target `staging`. After integration and verification in Staging, a release PR
  promotes `staging` to `main` for Production. Task branches MUST be deleted after merging.
- Every code or documentation PR MUST be small, focused on one task, and reviewed and approved
  by at least one team member other than its author before merging.
- PRs MUST use the repository PR template, link the Jira task, identify the deliverable lead or
  assigned reviewer, and explain what changed, why, and how it was tested locally. Request review
  from the responsible lead identified in `docs/management/markdown/Team_Contract.md` or an
  independent reviewer under the round-robin assignment. The PR author cannot approve their own
  contribution as the required independent reviewer.
- Commits MUST be small and frequent, made using the contributor's personal GitHub account,
  and follow `<type>(<scope>): <short description>` using the supported types above.
- Reviewers MUST respond within 48 hours or notify the team and name a replacement reviewer.
  Review discussions and their conclusions MUST remain recorded on the PR.

Governance makes this workflow authoritative for branching when project documents conflict.

## Testing and Validation

- Each contributor MUST provide companion unit-test files for ALL business logic under Core
  Principle II, including new or changed rules in frontend code. Critical APIs and data flows
  MUST additionally have integration tests.
- Unit tests MUST run deterministically without live external services; isolate network,
  database, clock, and AI-service dependencies as needed. The PR MUST identify the business
  rules covered, companion test-file paths, execution command, and actual results. Missing
  test tooling MUST be resolved before merging a business-logic change.
- Core use cases MUST have manual test cases in `docs/test/`, with step-by-step procedures
  and expected outcomes.
- Before opening a PR, contributors MUST run the related tests locally and verify that the
  affected application builds or runs cleanly. The PR MUST describe the validation performed.
- Once automated formatting, linting, and test checks are configured, those checks MUST pass
  before merging. A deployment run alone does not demonstrate that tests passed.
- Reviewers MUST verify the output against the task specification, including relevant unit,
  integration, or manual test evidence.
- Bugs MUST be recorded as Jira tickets with reproduction steps. The author of the affected
  component owns the fix unless the team reassigns it.
- The DevOps / Tester / Quality lead owns the master test plan and test reports, with input
  from every member. Cross testing follows the team's round-robin assignments.
- The Project Plan calls for a final test suite covering at least five use cases with at least
  ten test cases each, including AI correctness, access control, restricted hints, and failure scenarios.
  Record execution outcomes and link failures to bug reports, including defects already fixed.
- Report failed saves without showing them as successful; test that retries do not duplicate
  quest rewards and that lessons work when Birdie is unavailable where AI is not required.
  Define and test backup and restore procedures before release.

The current agreements do not prescribe an application testing framework, coverage percentage,
or universal test-first sequence. The frontend decision record proposes Vitest, React Testing
Library, and Playwright; distinguish those proposals from installed application test tooling.
Spec Kit's existing script tests cover the shared tooling rather than application features.
Sources: CONTRIBUTING sections 7-9; Team Contract section 6; PR template; Project Plan
sections 2.3.1 and 4.5; Vision Document section 6; frontend technology decision record.

## Usability and Compatibility

- Use consistent navigation and visual components. The Vision Document proposes a desktop
  acceptance target of at most three clicks from the main dashboard to open an available lesson
  and to view progress; record the starting screen and click count when testing.
- The UI/UX input targets the latest two desktop versions of Chrome, Edge, Firefox, and Safari,
  with a 1280 x 800 design frame and usability down to 1024 px width without horizontal scrolling.
  Record operating system, browser version, viewport, audio playback, and outcomes for sign-in,
  map navigation, lessons, and progress. Mobile layout remains an open group decision; Android
  and iOS access must be validated before being promised as supported.
- Apply the UI/UX accessibility targets: keyboard-reachable actions and visible focus, text
  contrast of at least 4.5:1, question/answer text at least 24 px, and state indicators beyond
  colour. Use Vietnamese-capable fonts for names and explanations. Provide listening transcripts
  after answered questions without exposing them during mock tests. Source:
  `docs/requirements/vision-ui-ux-input.md`, sections 3.2-3.3.
- Check that feedback, unavailable services, and save errors are understandable to participants.

## Documentation Standards

- Project documents MUST be written in English using Markdown, with Mermaid diagrams whenever
  possible. Authors MUST use clear, concise sentences and check spelling and grammar before review.
- The first line after each major section header MUST identify the people who performed,
  reviewed, and edited the work using
  `Performed by: <Name> | Reviewed by: <Name> | Edited by: <Name>`.
  This Constitution MUST instead keep a single attribution block immediately below its title;
  its section headings MUST NOT repeat that block. Other documents retain section attribution.
- Documents MUST follow the agreed repository structure: management records in `docs/management/`,
  requirements in `docs/requirements/`, architecture, design links, and decision records in
  `docs/analysis-and-design/`, and test plans, cases, and reports in `docs/test/`.
- The README MUST explain the project and how to run it. Source code belongs in `src/` under
  the agreed repository structure.
- Documents MUST be reviewed through PRs. Code changes affecting documentation MUST update the
  affected documents in the same PR.
- Each Markdown document MUST also be exported to PDF, and both formats MUST be included in the
  submission as required by the team agreement and course packaging instructions.

## Team Collaboration and Accountability

- Every project task MUST be created and assigned in Jira before work starts, with exactly one
  accountable owner. Large work MUST be split into smaller tasks. Members MUST update progress
  through `To Do -> In Progress -> Review -> Done` as it happens rather than in bulk afterward.
- Contribution assessment MUST use verifiable evidence from completed work, Jira, PRs, Git
  history, and reports. Accountability and escalation follow the existing Team Contract.

## Project Context and Sources

IntroSE-LittleBird is the Little Bird Virtual World English Learning Platform for the
Introduction to Software Engineering course. This constitution draws on:

- [Project README](../../../README.md).
- [Contributing Guidelines](../../../CONTRIBUTING.md).
- [Group Formation Contract](../../../docs/management/markdown/Team_Contract.md).
- [Pull Request Template](../../../.github/PULL_REQUEST_TEMPLATE.md).
- [Technology Version Baseline](../../../requirements.txt).
- [Frontend Technology Decision Record](../../../docs/analysis-and-design/decisions/frontend-tech-stack.md).
- [Vision UI/UX Requirements](../../../docs/requirements/vision-ui-ux-input.md).
- [Build and Deploy Workflow](../../../.github/workflows/deploy.yml).
- [Super-Linter Workflow](../../../.github/workflows/lint.yml).
- [Spec Kit Script Tests Workflow](../../../.github/workflows/speckit-scripts.yml).
- [Branch Enforcement Workflow](../../../.github/workflows/branch-enforcement.yml).
- [Branch Name Workflow](../../../.github/workflows/branch-name.yml).
- [PR Title Workflow](../../../.github/workflows/lint-pr.yml).
- [PR Labeler Workflow](../../../.github/workflows/labeler.yml).
- [Container Build](../../../Dockerfile) and [Compose Configuration](../../../docker-compose.yml).
- [Spec Kit Setup Guide](../../README.md) and [Script Tests](../tests/test_bash_scripts.py).
- [Development Tools and Process Setup](../../../docs/management/markdown/Development_Tools_and_Process_Setup.md).
- [Project Proposal](../../../docs/analysis-and-design/markdown/Project_Proposal.md).
- [Project Plan](../../../docs/management/markdown/Project_Plan.md).
- [Vision Document](../../../docs/management/markdown/Vision_Document.md).

The repository contains a root-level `index.html` static preview, UI prototypes under
`docs/analysis-and-design/ui-design/prototype/`, and shared Spec Kit scripts, skills, templates,
and script tests under `src/`. CI includes Super-Linter, branch/PR checks, and path-filtered
Spec Kit tests. The deployment workflow builds and publishes a container image to GHCR and
replaces the corresponding VPS container.

No application `package.json` or `go.mod` is checked in at this review. The Dockerfile serves
copied static files with nginx; it does not build the selected Vite frontend or Go backend.
The selected version baseline is recorded in `requirements.txt`; application implementation,
dependency compatibility, and production readiness still require evidence. Shared tooling tests
and a successful container build do not demonstrate completed learning features.

### Product Scope

The proposal names the product **Little Bird TOEIC Journey**: a browser-based English learning
platform for Vietnamese students and early-career learners preparing for TOEIC Listening and
Reading, with a target of 650. Learners study and track progress; administrators curate content
and maintain quality. Featherport, the 2D world, provides the story and learning interface.
Desktop browsers are the initial priority. Technology Standards and `requirements.txt` define
the selected stack/version baseline; unlisted dependencies and integration choices remain open.

Feature specifications should trace to the Project Plan and Vision Document functional-group
numbering below. The original Project Proposal, UI/UX input, and frontend decision record retain
different IDs for some capabilities; cross-reference those documents by capability name.

| ID | Proposed capability |
| --- | --- |
| FG01 | Authentication and role-based access |
| FG02 | Administration and learning content management |
| FG03 | Onboarding and diagnostic assessment |
| FG04 | TOEIC Listening and Reading lessons |
| FG05 | Personalized study plan and progress tracking |
| FG06 | Story-driven virtual world exploration |
| FG07 | Quests, scene assessments, and zone trials |
| FG08 | Birdie AI learning assistant |
| FG09 | Vocabulary notebook and spaced review |
| FG10 | Tower mock examination |

The Project Plan defines an internal MVP as Foundation plus the MVP capabilities of FG01-FG08,
including onboarding, basic progress, and real AI-powered Birdie assistance. Diagnostic assessment,
advanced personalization, FG09, and FG10 are post-MVP but planned for final delivery alongside
the other groups; post-MVP is not permission to omit them. Integration and release checks remain
separate from MVP coding completion. Prioritize one complete, testable learning journey. Mockups
are concepts, not implemented functionality. Google sign-in, a public preview, extra zones, and
the full versus partial mock exam remain uncommitted; the mock's coverage needs a team decision
and TA clarification where needed.
Practice results must be described as internal results unless independently validated; no
guaranteed examination outcome is claimed. Birdie's assistance must respect assessment rules
that restrict answer disclosure. These are proposal constraints to carry into specifications,
not evidence that these capabilities already exist.

## Deployment Workflow

`.github/workflows/deploy.yml` runs on pushes to `main` and `staging`, and supports manual
dispatch. Its jobs build a `linux/amd64` image, publish it to GHCR, and deploy through SSH.
For the two environment branches, the configured deployment settings are:

| Branch | Deployment image tag | Container | VPS port |
| --- | --- | --- | --- |
| `staging` | `staging` | `app-staging` | `8401` mapped to container port `80` |
| `main` | `latest` | `app-prod` | `8400` mapped to container port `80` |

The workflow connects through `appleboy/ssh-action@v1.2.5`, with the SSH port supplied by the
`PORT` secret. It uses `HOST`, `USERNAME`, and `SSH_KEY` for remote access and `GITHUB_TOKEN`
for registry authentication. These are workflow credentials, not application `.env.example`
entries; their values MUST NOT be copied into tracked files. The remote script pulls the image,
removes the old container, starts its replacement, and prunes unused images.

`Dockerfile` defines an HTTP healthcheck, but the deployment script does not wait for a healthy
container or run a post-deployment smoke test. The current image copies static files into nginx;
Vite compilation, Go service deployment, PostgreSQL provisioning/migrations, backup, and rollback
procedures require additional implementation and verification before the full-stack release.

The other checked-in workflows have distinct responsibilities:

| Workflow | Configured responsibility |
| --- | --- |
| `lint.yml` | Super-Linter on PRs and pushes to `main`/`staging`; PR file selection uses the base-to-head diff. |
| `speckit-scripts.yml` | Bash syntax and script tests on Ubuntu/macOS for Bash script, template, test, or its own workflow changes. |
| `branch-enforcement.yml` | Validate task PRs into `staging` and release PRs from `staging` into `main`. |
| `branch-name.yml` | Validate branch naming when a PR is opened. |
| `lint-pr.yml` | Validate PR titles against the configured Conventional Commit types. |
| `labeler.yml` | Apply labels to PRs targeting `staging` or `main`. |

Workflow definitions establish available automation, not its latest execution result or the
repository's required-check settings. Verify current runs and branch protection before claiming
enforcement. The deploy workflow runs independently of the lint/test workflows and is not itself
gated on their success. Review and required checks MUST pass before merging; staging verification
and release review follow the Git workflow and review gates in this Constitution.

## Spec Kit Constitution Checks

Spec Kit configuration resides in `src/.specify/`; this document is its constitution. Repository
paths in this document are relative to the repository root unless expressed as Markdown links.
Use the existing specification, plan, and task templates, applying the project conventions
above when generic examples differ. In particular, `[###-feature-name]` examples do not authorize
departing from `<type>/<short-description>` task branches or using a different integration branch.
The task template's optional-test wording MUST NOT waive mandatory companion unit-test files for
ALL business logic or integration tests for critical API/data flows, even when a feature request
does not explicitly mention tests. Specifications MUST identify the business rules to verify;
plans and task lists MUST identify the corresponding unit-test file paths and execution commands.
Sample test-first instructions do not establish a new team-wide
test-first policy; use the agreed validation requirements.

For the implementation plan's **Constitution Check**, evaluate the following before Phase 0
research and again after Phase 1 design, as required by the plan template:

1. **Scope and ownership:** Link the assigned Jira task, identify its owner and relevant product
   capability, and give testable acceptance scenarios. Record unresolved scope as an open question.
2. **Technical decisions:** Read `requirements.txt` and use its selected stack/version baseline
   with the recorded technical decisions. Identify unresolved dependencies or integration choices
   and route them through the Technical lead and Team Contract section 8. Check compatibility
   through actual manifests, builds, lint, and tests; environment placeholders and prototypes do
   not establish that verification.
3. **Structure and documentation:** Place application work under `src/` and course documentation
   in the agreed `docs/` areas. Include affected documentation, attribution, and submission exports.
4. **Validation:** Map every new or modified business rule to a companion unit-test file and
   normal, boundary, and applicable rejection/failure cases. Identify additional integration
   and manual cases, where evidence will be recorded, and the commands actually available.
   Explain missing tooling explicitly and plan its resolution before merge; a green deployment
   run does not satisfy a quality check.
5. **Security and AI accountability:** Identify protected data, trust boundaries, threats,
   controls, and security acceptance checks before implementation. Verify least privilege,
   default-deny access, server authorization, and safe failure handling where applicable.
   Keep credentials out of tracked files and prompts, plan `.env.example` updates when
   application variables change, and record AI assistance in the agreed AI-LOG. Report a
   missing shared log location rather than claim evidence was recorded.
6. **Delivery and review:** Use a task branch from `staging`, independent PR review, local checks,
   Staging verification, and release promotion to `main`. Identify any deployment work beyond the
   current container build/deploy workflow and carry the PR template's checklist into the delivery evidence.
7. **Product quality:** Identify applicable authorization, privacy, usability, compatibility,
   reliability, and performance checks. Record proposed numerical targets and unresolved test
   conditions separately from measured results and approved acceptance gates.

Record each check as satisfied, unresolved, or not applicable with a reason and supporting
evidence. Unresolved decisions must become explicit follow-up work. The plan's Complexity
Tracking section records conflicts and their rationale; filling it in does not approve a policy
exception or replace the team's decision and amendment process.

## Review Gates and Definition of Done

Before opening a PR, the contributor MUST link the assigned task, perform the applicable local
validation, run the shared formatter and linter when available, check for secrets, and update
affected documentation and environment placeholders. The PR template records this evidence.

Before merging, an independent reviewer MUST confirm that the task requirements are met, the
contribution is readable, relevant tests pass, secrets are absent, and related documentation is
updated. For every business-logic change, the reviewer MUST verify the companion unit-test files,
rule-to-test mapping, meaningful assertions, and passing execution evidence. The reviewer MUST
also verify the planned security controls and acceptance checks. Missing mandatory unit tests
or unresolved security requirements block merging. The reviewer records the PR template's
requirements check, clarity check, 48-hour
response, and disagreement resolution when applicable. Approval and any configured automated
quality checks MUST pass. Staging verification precedes promotion to Production under the
contribution workflow.

Before a release PR is merged, review all changes being promoted and record the tested staging
commit and build, applicable acceptance, integration and regression results, known issues, and
deployment and recovery procedures. Block releases with known critical-flow, data-integrity,
authorization, or exposed-secret failures. Verify configuration, content, and migrations, then
perform a production smoke test after deployment and record failures and follow-up work. The
Project Plan's release schedule and proposed CI/CD tools are plans, not evidence of completed
builds or active automation. Source: Project Plan sections 3.3 and 4.5.2.

A task MUST be marked Done only when all existing DoD conditions are met:

1. The output matches the Jira task and assignment requirements.
2. At least one other member, including the deliverable lead when acting as reviewer, has approved it.
3. Mandatory companion unit tests for all affected business logic, applicable security checks,
   and other required automated or manual tests pass; associated documentation is updated.
4. The changes are merged into `main`.
5. The corresponding Jira task is updated and marked completed.

Merging into `staging` alone does not complete a task. Sources: CONTRIBUTING sections 7-9;
Team Contract sections 4.4 and 6; PR template.

## Governance

This Constitution defines mandatory project rules. Reviewers MUST apply its principles and
gates with the existing PR template. The following precedence rules resolve the identified
document conflicts for contributors and AI assistants:

- **Branching:** the Git Branching and Pull Request Workflow and CONTRIBUTING section 1 govern. Task branches MUST start from
  the latest `staging`, task PRs MUST target `staging`, and verified releases MUST use a PR from
  `staging` to `main`. Team Contract section 5.2's instruction to branch from `main` MUST NOT be
  used for task work. Updating that contract text is a documentation follow-up; it does not
  leave the operational branch choice unresolved.
- **Constitution attribution:** Documentation Standards' single attribution block governs this document,
  taking precedence over CONTRIBUTING section 6 and Team Contract section 5.5's requirement
  for attribution under every section. That exception does not extend to other documents.

These rules do not claim that the Team Contract has already been amended or ratified.
Other policy conflicts MUST be raised for a team decision; AI assistants MUST NOT invent a
resolution. Missing tooling MUST be reported accurately. Process documentation MUST be checked
against the current workflows and actual validation evidence. Local files do not establish
live server configuration, enabled
branch protection, or configured secret values.

Governance changes follow Team Contract section 10: review at Sprint Review or upon a member's
written request; propose agreement changes by PR to the contract under `docs/management/`;
require approval from at least four of five members before those changes take effect; record
the change in the contract change log; and have every member confirm the updated agreement.
Rules MUST NOT be changed to excuse a previous violation. Constitution changes MUST go through
the documentation PR process. A draft MUST NOT be presented as evidence of team approval;
changes to the Team Contract still require its amendment process.

Document versions track governance changes: a major version denotes incompatible principle
changes or removals, a minor version denotes added or expanded guidance, and a patch version
denotes wording corrections without policy changes. This remains a project-specific draft;
its version and preparation date do not establish team ratification.

**Version**: 2.2.0 | **Ratified**: TODO(RATIFICATION_DATE): record actual team adoption date |
**Last Amended**: 2026-11-17
