# AI Assistance Log
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

## 2026-11-07: Document cross-platform Spec Kit and Matt Pocock skills setup
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Add a README under `src/` covering setup and usage on Linux, Windows, and macOS.
- **Tool:** Codex.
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

## 2026-11-07: Enforce and simplify the project Constitution
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Apply the reviewed Constitution changes, validate CI/lint compatibility, commit,
  and push the existing `chore/speckit` branch.
- **Tool:** Codex.
- **Changes:** Remove the Sync Impact Report and repeated Constitution attribution; add a strict
  AI System Directive, an explicit branching precedence rule through `staging`, and a single
  attribution exception for the Constitution. Update its version to 2.0.0 and amendment date.
- **Scope:** Defer the application stack decision. Team Contract ratification and peer review
  remain pending; this work does not claim either approval.
- **Validation:** All 77 PR Markdown files pass markdownlint-cli 0.44.0 with the official
  Super-Linter v7.4.0 Markdown configuration; `git diff --check` passes. GitHub Actions results
  remain authoritative for the complete Super-Linter and PR checks after pushing.
- **Review:** Human peer review remains pending. Application behavior is unaffected by these
  documentation changes.

## 2026-11-06: Fix Markdown lint errors on chore/speckit
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

- **Request:** Fix the supplied Super-Linter failures and commit the changes.
- **Tool:** Codex.
- **Input:** The supplied CI log, branch changes, and Super-Linter v7's default Markdown configuration.
- **Changes:** Format 50 skill documents: wrap long prose, make emphasis consistent within each file,
  add missing document titles and fenced-code languages, and fence ticket/questionnaire templates.
  Add attribution lines identifying upstream authors and the formatting editor.
- **Scope:** Preserve skill frontmatter, instruction wording, commands, and template content.
  Leave CI rules enabled. Installation manifests and the skills lockfile retain their upstream provenance hashes;
  the formatted local copies differ from the originally installed files.
- **Validation:** Reproduce the 156 reported errors with markdownlint-cli 0.44.0's Markdown engine and
  Super-Linter v7's unmodified rules. After formatting, check all 76 branch Markdown documents plus this log:
  77 files pass with zero errors. Verify frontmatter and normalized instruction content against the original
  50 documents, and run `git diff --check` before committing.
- **Review:** Human peer review remains pending. Validation covers Markdown formatting; the Spec Kit runtime
  workflow and application behavior were not retested for these documentation changes.
