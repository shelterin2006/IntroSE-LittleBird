# IntroSE-LittleBird Constitution
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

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

- The Technical lead MUST propose the technology stack for a group decision under Team Contract
  section 8. Important technical decisions MUST be recorded in `docs/analysis-and-design/`, with
  context, options, the decision, and its date.
- The Vision Document describes a React/TypeScript frontend, PostgreSQL, a backend using one of
  Node.js, Go, or Python, an external AI API, and Firebase or custom media storage. The Project
  Plan leaves these technology choices open. Treat them as proposed until the team resolves and
  records its decision; do not assume they are implemented or approved.
- Proposed version boundaries for a React/TypeScript implementation are Node.js 24 LTS
  (`>=24.22.2 <25`), React and React DOM `>=19.3.0 <20`, and TypeScript `>=6.0.0 <7`. The existing
  prototype is standalone HTML, CSS, and JavaScript and does not establish or test these versions;
  verify the selected build tools and dependencies together before adopting the boundaries.
- If Go or Python is selected, use the latest stable release available when the team establishes
  the implementation baseline. On 2026-11-07 those releases are Go 1.27.3 and Python 3.15.2.
  Record the actual versions used for development, CI, and deployment; update the baseline through
  the team's technical decision process after compatibility testing.

Version references: [Node.js releases](https://nodejs.org/en/blog/release),
[React versions](https://react.dev/versions),
[TypeScript 6.0](https://www.typescriptlang.org/docs/handbook/release-notes/typescript-6-0.html),
[Go downloads](https://go.dev/dl/), and [Python releases](https://www.python.org/downloads/source/).

## Security Requirements

- API keys, passwords, private keys, and other credentials MUST NEVER be committed to Git.
- Local development secrets MUST reside in an ignored `.env` file. Tracked `.env.example`
  values MUST be non-sensitive placeholders only. Environment variable additions or changes
  MUST update `.env.example` in the same commit.
- If a secret is accidentally committed, its owner MUST revoke or replace it immediately and
  inform the DevOps / Tester / Quality lead.
- Secrets, API credentials, passwords, and personal private data MUST NEVER be placed in AI prompts.
- Reviewers MUST check contributions for exposed credentials before approval.
- Repository access follows the Team Contract's private-repository agreement, including access
  for instructors and TAs when requested.
- Enforce role-based authorization on the server for protected administrator operations and
  test that learners cannot perform them. Protect authenticated sessions, validate inputs, use
  parameterized database queries, and test account recovery without exposing credentials.
- Limit data sent to the AI service to the context needed for a permitted request.

Sources: CONTRIBUTING sections 3, 5, and 7; Team Contract sections 5.1 and 5.4; PR template;
Vision Document section 6.

## Performance and Scalability

The Vision Document proposes, but does not establish as measured results, an initial dashboard
load under 2 seconds and standard authenticated API responses under 500 ms. It also proposes a
test with 100 concurrent users performing representative map and lesson activities, with AI
response times measured separately. Before testing, record the deployment, browser and device,
network conditions, data volume, duration, and tools; record response-time distribution, error
rate, and resource usage. The team must agree on the percentile, acceptable error rate, and
baseline workload before using the concurrency target as a pass/fail gate.

Source: Vision Document section 6.

## Coding Standards

The following principles consolidate existing Little Bird agreements and the explicit project
rules recorded under Governance. MUST and MUST NOT denote mandatory requirements. This draft
does not select a new technology stack or expand the delivery scope.

### Code Quality and Maintainability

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
Sources: CONTRIBUTING sections 4, 5, and 7; Team Contract sections 5.3, 5.4, and 8.3; PR template.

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
  reviewer, and explain what changed, why, and how it was tested locally.
- Commits MUST be small and frequent, made using the contributor's personal GitHub account,
  and follow `<type>(<scope>): <short description>` using the supported types above.
- Reviewers MUST respond within 48 hours or notify the team and name a replacement reviewer.
  Review discussions and their conclusions MUST remain recorded on the PR.

Governance makes this workflow authoritative for branching when project documents conflict.
Sources: CONTRIBUTING sections 1, 2, and 7; Development Tools and Process Setup section 3;
Team Contract section 6.1; PR template.

## Testing and Validation

- Each contributor MUST write unit tests for their business logic and integration tests for
  critical APIs and data flows.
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
- The Project Plan calls for a final test suite covering at least five use cases with ten test
  cases each, including AI correctness, access control, restricted hints, and failure scenarios.
  Record execution outcomes and link failures to bug reports, including defects already fixed.
- Report failed saves without showing them as successful; test that retries do not duplicate
  quest rewards and that lessons work when Birdie is unavailable where AI is not required.
  Define and test backup and restore procedures before release.

No testing framework, coverage percentage, or test-first sequence is prescribed by the current
agreements. Sources: CONTRIBUTING sections 7-9; Team Contract section 6; PR template;
Project Plan section 4.5; Vision Document section 6.

## Usability and Compatibility

- Use consistent navigation and visual components. The Vision Document proposes a desktop
  acceptance target of at most three clicks from the main dashboard to open an available lesson
  and to view progress; record the starting screen and click count when testing.
- Prioritize current desktop versions of Chrome, Edge, Firefox, and Safari where available.
  Record operating system, browser version, viewport, audio playback, and outcomes for sign-in,
  map navigation, lessons, and progress. Android and iOS browser access remains an intended
  extension to validate, not a verified release guarantee.
- Check that feedback, unavailable services, and save errors are understandable to participants.

Source: Vision Document section 6.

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

Sources: README repository structure and governance guidance; CONTRIBUTING section 6;
Team Contract sections 4.2 and 5.1-5.5.

## Team Collaboration and Accountability

- Every project task MUST be created and assigned in Jira before work starts, with exactly one
  accountable owner. Large work MUST be split into smaller tasks. Members MUST update progress
  through `To Do -> In Progress -> Review -> Done` as it happens rather than in bulk afterward.
- Lead roles coordinate their areas; all members contribute to development, testing,
  documentation, and assigned round-robin review and testing.
- Members MUST attend the agreed sprint events, provide their weekly report contributions,
  and follow the Team Contract's availability and absence notice rules.
- A risk of missing a deadline MUST be reported as soon as it is known and at least 24 hours
  before the task deadline. Members MUST help resolve blockers; any reassignment MUST be
  recorded in Jira before the reassigned work starts.
- Feedback MUST be specific, constructive, and about the work. After two unresolved rounds of
  review comments, members MUST switch to a short call or face-to-face discussion and record
  the conclusion in the PR. Remaining technical disagreements go to the Technical lead.
- Group decisions MUST follow discussion and consensus, then majority voting if needed, with
  at least four of five members participating. The Technical lead resolves technical deadlocks;
  the Leader / Scrum Master resolves other deadlocks. Decisions MUST be recorded in meeting minutes.
- Contribution assessment MUST use verifiable evidence from completed work, Jira, PRs, Git
  history, and reports. Accountability and escalation follow the existing Team Contract.

Sources: CONTRIBUTING sections 1, 5, and 7; Team Contract sections 2-4 and 6-9.

## Project Context and Sources

IntroSE-LittleBird is the Little Bird Virtual World English Learning Platform for the
Introduction to Software Engineering course. This constitution draws on:

- [Project README](../../../README.md).
- [Contributing Guidelines](../../../CONTRIBUTING.md).
- [Group Formation Contract](../../../docs/management/markdown/Team_Contract.md).
- [Pull Request Template](../../../.github/PULL_REQUEST_TEMPLATE.md).
- [Staging Deployment Workflow](../../../.github/workflows/deploy-staging.yml).
- [Production Deployment Workflow](../../../.github/workflows/deploy-prod.yml).
- [Development Tools and Process Setup](../../../docs/management/markdown/Development_Tools_and_Process_Setup.md).
- [Project Proposal](../../../docs/analysis-and-design/markdown/Project_Proposal.md).
- [Project Plan](../../../docs/management/markdown/Project_Plan.md).
- [Vision Document](../../../docs/management/markdown/Vision_Document.md).

At drafting, the application is a minimal root-level `index.html` static preview, with no
implemented application under `src/`. The two checked-in workflows deploy pushes to `staging`
and `main` through SSH; they contain no formatting, linting, build, or test jobs. No shared
linter, formatter, application dependency manifest, or automated test suite is checked in. The tooling
obligations above therefore distinguish the agreed setup responsibilities from available checks.
The preview and environment placeholders do not establish an agreed application stack.

### Product Scope

The proposal names the product **Little Bird TOEIC Journey**: a browser-based English learning
platform for Vietnamese students and early-career learners preparing for TOEIC Listening and
Reading, with a target of 650. Learners study and track progress; administrators curate content
and maintain quality. Featherport, the 2D world, provides the story and learning interface.
Desktop browsers are the initial priority. The technology stack remains unresolved as described
in Technology Standards.

Feature specifications should trace to the Project Plan and Vision Document functional-group
numbering below. The original Project Proposal uses different IDs; cross-reference it by name.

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

The complete checked-in `.github/` directory contains the PR template and these two workflows:

| File | Trigger | Remote directory | Remote command |
| --- | --- | --- | --- |
| `.github/workflows/deploy-staging.yml` | Push to `staging` | `~/Intro_SE-PA1-staging` | `git pull origin staging` |
| `.github/workflows/deploy-prod.yml` | Push to `main` | `~/Intro_SE-PA1` | `git pull origin main` |

Both workflows run on `ubuntu-latest` and connect through `appleboy/ssh-action@v1.0.3` on port
22 using GitHub Actions secrets `HOST`, `USERNAME`, and `SSH_KEY`. These are deployment secrets,
not application `.env.example` entries; their values MUST NOT be copied into tracked files.

The triggers are branch pushes, including those resulting from PR merges. Neither YAML file
enforces PR approval or branch protection; those remain repository settings required by the
contribution rules. Neither workflow handles pull-request events or runs a dependency install,
formatter, linter, build, test suite, database migration, container rebuild, or application restart.
The workflows do not verify remote runtime health.

Development Tools and Process Setup sections 3.3 and 4.2 describe PR quality checks and
rebuild/restart automation beyond the checked-in implementation. Contributors MUST report
the actual checks performed. If a feature needs deployment steps beyond a Git pull, its plan
must identify the gap and the necessary deployment work rather than assume automation exists.
Staging verification and release review follow the Git Branching and Pull Request Workflow and the review gates below.

## Spec Kit Constitution Checks

Spec Kit configuration resides in `src/.specify/`; this document is its constitution. Repository
paths in this document are relative to the repository root unless expressed as Markdown links.
Use the existing specification, plan, and task templates, applying the project conventions
above when generic examples differ. In particular, `[###-feature-name]` examples do not authorize
departing from `<type>/<short-description>` task branches or using a different integration branch.
The task template's optional-test wording does not waive Testing and Validation's required tests for
business logic and critical API/data flows. Include those tests in the feature specification
and task list when applicable. Sample test-first instructions do not establish a new team-wide
test-first policy; use the agreed validation requirements.

For the implementation plan's **Constitution Check**, evaluate the following before Phase 0
research and again after Phase 1 design, as required by the plan template:

1. **Scope and ownership:** Link the assigned Jira task, identify its owner and relevant product
   capability, and give testable acceptance scenarios. Record unresolved scope as an open question.
2. **Technical decisions:** Use the team-approved stack and documented decisions. If these are
   missing, mark them as unresolved and route the decision through Technology Standards and Team
   Contract section 8; do not infer a stack from `.env.example`, the static preview, or the Vision
   Document's proposed choices.
3. **Structure and documentation:** Place application work under `src/` and course documentation
   in the agreed `docs/` areas. Include affected documentation, attribution, and submission exports.
4. **Validation:** Identify applicable unit, integration, and manual cases, where evidence will
   be recorded, and the commands actually available. Explain missing tooling explicitly; a green
   deployment run does not satisfy a quality check.
5. **Security and AI accountability:** Keep credentials out of tracked files and prompts, plan
   `.env.example` updates when application variables change, and record AI assistance in the
   agreed AI-LOG. Report a missing shared log location rather than claim evidence was recorded.
6. **Delivery and review:** Use a task branch from `staging`, independent PR review, local checks,
   Staging verification, and release promotion to `main`. Identify any deployment work beyond the
   current SSH pull workflows and carry the PR template's checklist into the delivery evidence.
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
updated. The reviewer records the PR template's requirements check, clarity check, 48-hour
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
3. Related automated or manual tests pass and associated documentation is updated.
4. The changes are merged into `main`.
5. The corresponding Jira task is updated and marked completed.

Merging into `staging` alone does not complete a task. Sources: CONTRIBUTING sections 7-9;
Team Contract sections 4.4 and 6; PR template.

## Compliance and Governance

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
resolution. Missing tooling MUST be reported accurately. Process Setup claims about PR checks
and rebuild/restart automation do not establish implemented checks; use the checked-in workflows
and actual validation evidence. Local files do not establish live server configuration, enabled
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

**Version**: 2.0.0 | **Ratified**: TODO(RATIFICATION_DATE): record actual team adoption date |
**Last Amended**: 2026-11-07
