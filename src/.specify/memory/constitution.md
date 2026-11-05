<!--
Sync Impact Report
- Version: 1.0.0 -> 1.1.0 (expanded project and delivery guidance).
- Principles: retained all six existing principles; clarified their project-specific checks below.
- Added sections: Product Scope; Deployment Workflow; Spec Kit Constitution Checks.
- Removed sections: none.
- Reviewed every .github file: PULL_REQUEST_TEMPLATE.md, workflows/deploy-staging.yml,
  and workflows/deploy-prod.yml. These files remain unchanged.
- Template compatibility: plan-template.md already provides a Constitution Check gate;
  spec-template.md and tasks-template.md retain their generic structure. Their numeric branch
  examples do not replace this project's type/short-description convention, and optional-test
  examples do not waive Principle III. No template edits.
- Follow-up: TODO(RATIFICATION_DATE): record the actual adoption date after team review.
- Follow-up: team to reconcile Team Contract section 5.2 (branches from main) with
  CONTRIBUTING.md section 1 (branches from staging) through its existing amendment process.
- Follow-up: reconcile Process Setup sections 3.3 and 4.2 with the checked-in workflows:
  PR quality checks, container rebuilds, and application restarts are not implemented there.
- Attribution: Codex prepared this draft; no team authorship or review is claimed.
- Scope: only this constitution changed; templates, application code, and PDFs remain untouched.
-->

# IntroSE-LittleBird Constitution
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

## Core Principles
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

The following principles consolidate existing Little Bird agreements. MUST and MUST NOT denote
requirements already stated in the referenced team documents. This draft does not establish a
new technology stack, delivery scope, or approval policy.

### I. Code Quality and Maintainability
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

- Code MUST follow the standard style guide of the language or framework selected by the team.
  Identifiers MUST be descriptive and written in English. Unused code, commented-out code,
  hard-coded configuration values, and leftover debugging prints MUST NOT be submitted.
- Comments MUST explain the reason for a decision rather than repeat what the code does.
- The Technical lead MUST propose the technology stack for a group decision under Team Contract
  section 8. Important technical decisions MUST be recorded in `docs/analysis-and-design/`, with
  context, options, the decision, and its date.
- The DevOps / Tester / Quality lead owns the shared linter and formatter configuration. Members
  MUST run those shared tools before opening a PR once the configuration is available.
- UI design MUST be done in Figma, with design links kept in `docs/analysis-and-design/`.
- AI-generated work MUST be treated as a draft. Its contributor MUST read, understand, test,
  and take responsibility for it, retain evidence in the agreed `AI-LOG`, and submit it through
  the same review process as other work. Shared AI skills and Spec Kit follow the team agreement
  and instructor guidance.

These rules keep contributions readable and maintainable across all five members.
Sources: CONTRIBUTING sections 4, 5, and 7; Team Contract sections 5.3, 5.4, and 8.3; PR template.

### II. Git Branching and Pull Request Workflow
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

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

The branching discrepancy with Team Contract section 5.2 is recorded under Governance below;
this constitution does not claim that the contract has been amended.
Sources: CONTRIBUTING sections 1, 2, and 7; Development Tools and Process Setup section 3;
Team Contract section 6.1; PR template.

### III. Testing and Validation
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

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

No testing framework, coverage percentage, or test-first sequence is prescribed by the current
agreements. Sources: CONTRIBUTING sections 7-9; Team Contract section 6; PR template.

### IV. Documentation Standards
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

- Project documents MUST be written in English using Markdown, with Mermaid diagrams whenever
  possible. Authors MUST use clear, concise sentences and check spelling and grammar before review.
- The first line after each major section header MUST identify the people who performed,
  reviewed, and edited the work using
  `Performed by: <Name> | Reviewed by: <Name> | Edited by: <Name>`.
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

### V. Security and Privacy
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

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

Sources: CONTRIBUTING sections 3, 5, and 7; Team Contract sections 5.1 and 5.4; PR template.

### VI. Team Collaboration and Accountability
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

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
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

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

At drafting, the application is a minimal root-level `index.html` static preview, with no
implemented application under `src/`. The two checked-in workflows deploy pushes to `staging`
and `main` through SSH; they contain no formatting, linting, build, or test jobs. No shared
linter, formatter, application dependency manifest, or automated test suite is checked in. The tooling
obligations above therefore distinguish the agreed setup responsibilities from available checks.
The preview and environment placeholders do not establish an agreed application stack.

### Product Scope
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

The proposal names the product **Little Bird TOEIC Journey**: a browser-based English learning
platform for Vietnamese students and early-career learners preparing for TOEIC Listening and
Reading, with a target of 650. Learners study and track progress; administrators curate content
and maintain quality. Featherport, the 2D world, provides the story and learning interface.
Desktop browsers are the initial priority; the proposal does not select an implementation stack.

Feature specifications should trace to the proposal's functional groups:

| ID | Proposed capability |
| --- | --- |
| FG01 | Authentication and role-based access |
| FG02 | Onboarding and diagnostic assessment |
| FG03 | Personalized study plan and progress tracking |
| FG04 | Story-driven virtual world exploration |
| FG05 | TOEIC Listening and Reading lessons |
| FG06 | Quests, scene assessments, and zone trials |
| FG07 | Old Clock Tower mock examination |
| FG08 | Vocabulary notebook and spaced review |
| FG09 | Birdie AI learning assistant |
| FG10 | Administration and learning content management |

The proposal prioritizes one complete, testable learning journey before expansion. Its mockups
are concepts, not implemented functionality. Google sign-in, a public preview, the number of
zones, and a fully populated versus partial mock exam remain subject to scope decisions.
Practice results must be described as internal results unless independently validated; no
guaranteed examination outcome is claimed. Birdie's assistance must respect assessment rules
that restrict answer disclosure. These are proposal constraints to carry into specifications,
not evidence that these capabilities already exist.

## Deployment Workflow
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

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
Staging verification and release review follow Principle II and the review gates below.

## Spec Kit Constitution Checks
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

Spec Kit configuration resides in `src/.specify/`; this document is its constitution. Repository
paths in this document are relative to the repository root unless expressed as Markdown links.
Use the existing specification, plan, and task templates, applying the project conventions
above when generic examples differ. In particular, `[###-feature-name]` examples do not authorize
departing from `<type>/<short-description>` task branches or using a different integration branch.
The task template's optional-test wording does not waive Principle III's required tests for
business logic and critical API/data flows. Include those tests in the feature specification
and task list when applicable. Sample test-first instructions do not establish a new team-wide
test-first policy; use the agreed validation requirements.

For the implementation plan's **Constitution Check**, evaluate the following before Phase 0
research and again after Phase 1 design, as required by the plan template:

1. **Scope and ownership:** Link the assigned Jira task, identify its owner and relevant product
   capability, and give testable acceptance scenarios. Record unresolved scope as an open question.
2. **Technical decisions:** Use the team-approved stack and documented decisions. If these are
   missing, mark them as unresolved and route the decision through Principle I and Team Contract
   section 8; do not infer a stack from `.env.example` or the static preview.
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

Record each check as satisfied, unresolved, or not applicable with a reason and supporting
evidence. Unresolved decisions must become explicit follow-up work. The plan's Complexity
Tracking section records conflicts and their rationale; filling it in does not approve a policy
exception or replace the team's decision and amendment process.

## Review Gates and Definition of Done
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

Before opening a PR, the contributor MUST link the assigned task, perform the applicable local
validation, run the shared formatter and linter when available, check for secrets, and update
affected documentation and environment placeholders. The PR template records this evidence.

Before merging, an independent reviewer MUST confirm that the task requirements are met, the
contribution is readable, relevant tests pass, secrets are absent, and related documentation is
updated. The reviewer records the PR template's requirements check, clarity check, 48-hour
response, and disagreement resolution when applicable. Approval and any configured automated
quality checks MUST pass. Staging verification precedes promotion to Production under the
contribution workflow.

A task MUST be marked Done only when all existing DoD conditions are met:

1. The output matches the Jira task and assignment requirements.
2. At least one other member, including the deliverable lead when acting as reviewer, has approved it.
3. Related automated or manual tests pass and associated documentation is updated.
4. The changes are merged into `main`.
5. The corresponding Jira task is updated and marked completed.

Merging into `staging` alone does not complete a task. Sources: CONTRIBUTING sections 7-9;
Team Contract sections 4.4 and 6; PR template.

## Governance
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending team review | Edited by: Codex

This constitution is a consolidation of the referenced agreements, not an override of them.
Reviewers use the principles and gates above with the existing PR template. Missing tooling or
conflicting documents MUST be reported accurately rather than presented as completed validation
or newly approved policy.

**Known discrepancy:** CONTRIBUTING section 1 and Development Tools and Process Setup section 3
describe task branches from `staging`; Team Contract section 5.2 describes branches from `main`.
Principle II records the contribution guide's two-tier workflow, which the two deployment
workflows also support. The team still needs to reconcile the contract text through its existing
review and amendment procedure; this draft does not establish approval history or silently
resolve that conflict. Likewise, the Process Setup claims about PR checks and rebuild/restart
automation must be reconciled with the workflow limitations recorded above. Local files do not
establish the live server configuration, enabled branch protection, or configured secret values.

Governance changes follow Team Contract section 10: review at Sprint Review or upon a member's
written request; propose agreement changes by PR to the contract under `docs/management/`;
require approval from at least four of five members before those changes take effect; record
the change in the contract change log; and have every member confirm the updated agreement.
Rules MUST NOT be changed to excuse a previous violation. This constitution is updated through
the documentation PR process to reflect approved agreements, without independently creating
new requirements or exemptions.

Document versions track governance changes: a major version denotes incompatible principle
changes or removals, a minor version denotes added or expanded guidance, and a patch version
denotes wording corrections without policy changes. This remains a project-specific draft;
its version and preparation date do not establish team ratification.

**Version**: 1.1.0 | **Ratified**: TODO(RATIFICATION_DATE): record actual team adoption date |
**Last Amended**: 2026-11-05
