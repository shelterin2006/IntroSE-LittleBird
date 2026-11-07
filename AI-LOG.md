# AI Assistance Log
Performed by: Anti Gravity | Reviewed by: Nguyễn Diệp Thân | Edited by: Anti Gravity

## 2026-11-07: Document cross-platform Spec Kit and Matt Pocock skills setup
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Add a README under `src/` covering setup and usage on Linux, Windows, and macOS.
- **Tool:** Anti-Gravity.
- **Changes:** Document the checked-in baseline, prerequisites, pinned Spec Kit CLI setup,
  agent workflows, Bash and PowerShell commands, Matt Pocock's configuration skill, optional
  installation and updates, and troubleshooting. Link the guide from the project README.
- **Validation:** Check commands against the installed Spec Kit 1.3.0 CLI, installed scripts,
  and official upstream installation and skills CLI documentation. All eight local guide links
  resolve, and the documented counts match 38 Matt Pocock and nine Spec Kit skills. The Bash
  template-resolution smoke check passes; the local `pwsh` application alias is unavailable,
  so PowerShell 7 runtime verification is not claimed. Check Markdown and whitespace before
  committing. No shared setup or dependencies are changed.
- **Review:** Human peer review remains pending.

## 2026-11-07: Add macOS and Linux Spec Kit scripts
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Supply Bash equivalents of the Windows PowerShell scripts for macOS users.
- **Tool:** Codex, using skill-creator guidance for the existing skills' platform command edits.
- **Source:** Six unchanged Bash scripts and the MIT license from `github/spec-kit` v1.3.0,
  commit `34a0d388eac671d656eb05b125ad3ed6056168ed`. Record their hashes in the core manifest.
  The installed PowerShell scripts match that release apart from integration command hints
  in two files. Preserve the PowerShell files and installation defaults.
- **Changes:** Add executable Bash entry points with LF line endings, document macOS usage,
  and show platform-specific commands in all nine Spec Kit skills. Add isolated workflow tests
  and a GitHub Actions matrix for macOS's `/bin/bash` and Linux. Merge the current `staging`
  into the PR branch, retaining its README updates alongside the macOS instructions.
- **Validation:** Bash syntax checks pass. Locally, 19 behavioral tests pass under Git Bash;
  preset composition is skipped on Windows because it requires POSIX Python paths and is
  covered by both CI runners. Verify Markdown, YAML, JSON, file hashes, and whitespace before
  committing. The skill validator rejects the upstream `compatibility` frontmatter field;
  preserve that existing metadata and verify all nine frontmatter blocks are unchanged.
- **Review:** Human peer review remains pending. GitHub Actions verifies the target platforms
  after pushing; local Windows checks alone do not establish macOS runtime compatibility.
- **CI follow-up:** All 20 tests passed on macOS Bash 3.2.57 and Linux, including preset
  composition. Super-Linter v7's commit-count comparison included unchanged documents after
  merging `staging`. Select actual PR files with the base-to-head Git diff and apply that filter
  to the tracked file list; retain all enabled validators and the existing push-event behavior.
## 2026-11-07: Refresh documentation and chore PR description
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Write a commit message for the constitution update and the Project Plan and
  Vision Document additions; update the pull request description and name to document and chore.
- **Changes:** Refresh `PULL_REQUEST_chore-speckit.md` for the current branch scope and use
  `docs(chore): document and chore` to satisfy the repository's PR-title format.
- **Validation:** The refreshed PR Markdown passes the cached Super-Linter Markdown rules
  and its targeted Git whitespace check. GitHub Actions passes for existing commit `eeb1fd7`.
  Local document edits and PDF exports are not included in that CI result.
- **Review:** Peer review remains pending. Existing document edits are preserved; no commit
  history is rewritten and no new application tests are claimed.

## 2026-11-07: Commit and push project documentation
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Commit and push the current changes on `chore/speckit`.
- **Changes:** Include the current Project Plan and Vision Document revisions, their PDF exports,
  the refreshed PR description, and existing AI-LOG edits. Remove trailing whitespace in this log.
  The constitution update is already committed in the branch history.
- **Validation:** Run Markdown lint and Git whitespace checks. PR Markdown passes; the Project
  Plan and Vision Document still have line-length, list-spacing, and table-spacing lint errors.
  Preserve the submitted document content and record these outstanding formatting issues.
- **Review:** Human review and CI for the new commit remain pending.

## 2026-11-07: Fix project document Markdown formatting
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Resolve the 103 Markdown lint errors in the Project Plan and Vision Document.
- **Changes:** Wrap long prose, normalize list spacing, and add missing blank lines around tables.
  Represent four wide tables as HTML tables within Markdown so rows can span source lines without
  changing their displayed contents. Keep the shared lint rules enabled and unchanged.
- **Validation:** All 82 PR Markdown files pass the cached Super-Linter Markdown configuration;
  `git diff --check` passes. Compare the rendered HTML before and after normalizing whitespace:
  both documents retain identical content and structure, and all fenced blocks, including Mermaid,
  remain byte-for-byte unchanged. Existing PDF exports retain the same displayed content.
- **Review:** Human review remains pending. Local Markdown checks do not establish the new CI result.

## 2026-11-07: Translate Spec Kit learning evidence and attach learner images
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Translate Vietnamese Markdown in `docs/speckit-learning-evidences/` into English
  and place each learner's matching image at the beginning of their report.
- **Changes:** Translate Vietnamese prose and example annotations, retain the existing English
  review, add matching images from `docs/images/speckit-learning-evidences/` below all five titles,
  and replace the group report's placeholder image links with existing learner images. Preserve
  student names, references, commands, and the distinction between completed and pending work.
  Add attribution and export all five reports to PDF alongside their Markdown sources.
- **Validation:** All five reports pass the cached Super-Linter Markdown rules. Verify the first
  image matches its report filename, all nine image references resolve, original reference URLs
  and Spec Kit commands remain present, and no Vietnamese prose remains outside student names.
  Generate PDFs from local HTML with embedded images using an isolated headless browser profile.
- **Review:** The learners must review the translations and their original learning claims;
  no training completion, practical test result, or peer approval is newly asserted by this edit.

## 2026-11-07: Commit and push Spec Kit learning evidence
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Commit and push the current learning-evidence changes on `chore/speckit`.
- **Changes:** Add five English learning reviews and five learner images, including the video
  notes and official command overview in Nguyen Diep Than's review. Include the current AI log.
- **Validation:** All five reviews and this log pass the cached Super-Linter Markdown rules;
  learner image links resolve and match each report. Check staged whitespace before committing.
- **Review:** Student and peer review remain pending; GitHub Actions will validate the pushed commit.
