# docs(chore): document and chore
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

## 1. Task Reference & Assignees
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- **Jira Task:** `SE-31`; add the Jira URL and any linked documentation tasks before merge.
- **Deliverable Lead / Proposed Reviewer:** @shelterin2006 for tooling and quality verification.
- **Supporting Reviewer:** @fazeisfaze for technical and constitution review.
- **Source / Target:** `chore/speckit` into `staging`.
- **Scope:** Project documentation, constitution, shared AI tooling, and supporting CI updates.

## 2. Type of Change
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] Feature (new application functionality)
- [ ] Bug fix (application defect)
- [x] Documentation (Markdown project documents and setup guidance)
- [ ] Refactor
- [x] Test (Spec Kit script workflow tests)
- [x] Chore / DevOps (shared tooling and CI configuration)

## 3. Description (Required by Team Contract Section 6)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### What Changed?
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Update `src/.specify/memory/constitution.md` to version 2.0.0. Define mandatory AI compliance,
  project and documentation standards, security, testing, review gates, and release evidence.
  Clarify that task branches start from `staging`, task PRs target `staging`, and verified releases
  use `staging` to `main`. Keep team ratification and technology approval explicitly pending.
- Add `docs/management/markdown/Project_Plan.md` with project scope, ownership, deliverables,
  risks, schedule, functional-group planning, and staging-to-production release requirements.
- Add `docs/management/markdown/Vision_Document.md` with product positioning, stakeholders,
  learner and administrator needs, functional groups, Mermaid diagrams, and proposed quality targets.
- Include the latest Project Plan and Vision Document revisions and their PDF exports under
  `docs/management/`. Expand release criteria and Sprint 3 ownership in the plan; correct Vietnamese
  attribution text and clarify the 2D world scope in the vision.
- Resolve all 103 document Markdown lint errors by wrapping prose, normalizing list and table
  spacing, and representing four wide tables as HTML within Markdown. Preserve rendered content
  and all Mermaid diagrams without changing lint rules.
- Configure Spec Kit 1.3.0, its templates and Full SDD Cycle workflow, nine Spec Kit skills,
  and 38 shared Matt Pocock skills with source manifests and a lockfile.
- Add Bash scripts alongside PowerShell scripts, workflow tests for macOS and Linux,
  cross-platform setup instructions in `src/README.md`, and supporting README updates.
- Fix Markdown formatting in shared skill documents. Update Super-Linter's PR file selection
  to use the actual base-to-head diff after staging merges.
- Retain AI assistance evidence in `AI-LOG.md`.

### Why?
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Establish the project's planning and requirements documents alongside its engineering rules.
- Align AI-assisted work with the team's contribution, review, and release process.
- Give Windows, macOS, and Linux contributors shared Spec Kit workflows and setup guidance.

### How Was It Tested?
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- GitHub Actions reports success for commit `eeb1fd7`: Branch Enforcement, PR title validation,
  labeler, Super-Linter, and Spec Kit Bash workflow tests on Ubuntu and macOS.
- The document additions and constitution updates are already included in commits `8fb6438`
  and `eeb1fd7`. The CI results above cover that committed revision.
- The refreshed PR Markdown passes the cached Super-Linter Markdown rules and
  `git diff --check -- PULL_REQUEST_chore-speckit.md` locally.
- Local Markdown lint passes for all 82 PR Markdown files, including both project documents,
  this PR description, and the AI log. `git diff --check` passes.
- Before/after rendered HTML matches after whitespace normalization for both documents;
  fenced code and Mermaid blocks are unchanged. Existing PDFs retain the same displayed content.
  CI for the formatting-fix commit remains pending.
- Application build and browser tests were not rerun for this PR-description update.

## 4. Pre-Merge Self-Checklist (Definition of Done)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] **Task Reference:** Link `SE-31` and confirm documentation scope against the assigned tasks.
- [ ] **No Secrets:** Complete the contributor's final review of the full PR diff.
- [x] **Environment Sync:** This PR-description update introduces no environment variables.
- [ ] **Branch & Commit Standards:** The branch is valid; address existing nonconventional
  commit subjects according to the team's merge policy.
- [ ] **Code Hygiene:** All local Markdown checks pass; verify CI for the formatting-fix commit.
- [ ] **Documentation Attribution:** Confirm attribution across the full documentation scope.
- [ ] **PDF Exports:** PDF exports are included; verify their rendered content against the Markdown.
- [ ] **AI-Assisted Code Policy:** Complete human review of AI-assisted changes and their evidence.
- [ ] **Local Verification:** Complete applicable runtime checks and review the latest document revisions.

## 5. Reviewer Checklist
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

The expanded documentation scope awaits peer review. Existing review requests must be resolved.

- [ ] Verify the output against the linked Jira requirements.
- [ ] Review the Constitution, Project Plan, and Vision Document for consistency and clarity.
- [ ] Confirm proposed technology, deployment controls, and quality targets are distinguished
  from approved decisions and measured results.
- [ ] Verify shared skills, cross-platform setup, and relevant validation evidence.
- [ ] Respond within the team's 48-hour SLA.
- [ ] Apply the team's disagreement process if comments remain unresolved after two rounds.
