# Review: Implement Spec-Driven Development Using the GitHub Spec Kit

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

![Tạ Đức Dũng — Spec Kit learning completion evidence](../images/speckit-learning-evidences/TaDucDung_SpeckitCerti.png)

> Source: [Microsoft Learn — Module](https://learn.microsoft.com/en-us/training/modules/spec-driven-development-github-spec-kit-enterprise-developers/).
> Level: Intermediate (300) · 13 units · approximately 3 hours (including a 75-minute lab) · Audience: Developer / DevOps Engineer.
> Prerequisites: Experience with GitHub Copilot in VS Code and application development; familiarity with SDD and Spec Kit is recommended.

---

## 1. Overview

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

The course teaches **Spec-Driven Development (SDD)** with **GitHub Spec Kit** and **GitHub Copilot in VS Code**, focusing on **brownfield** development: adding features to an existing enterprise system rather than building from scratch.

**Running example:** Add a **Document Upload** feature to an internal Employee Portal with a React frontend, .NET backend, and Azure services: Blob Storage, SQL Database, and Entra ID. Every unit uses this example, making the sequence easy to follow.

**Learning objectives:**

- Understand SDD and why it suits large enterprise projects: early clarity, fewer regressions, and easier maintenance.
- Use Spec Kit and Copilot to generate the constitution, specification, plan, and tasks.
- Capture internal security, performance, and compliance rules in `constitution.md` for AI to follow.
- Run the complete workflow from specification to code.
- Extend the workflow to teams, Azure DevOps/GitHub Enterprise, and CI/CD.

---

## 2. Content by Unit

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

### Unit 2 — Review of SDD

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Core idea:** Traditional development treats *code as the source of truth*, while specifications serve the code and quickly become outdated. SDD reverses this relationship: **the specification is the primary artifact, and code is its expression** in a particular language or framework.

**Four principles:**

| Principle | Meaning |
| --- | --- |
| Specifications as the primary artifact | Maintaining software means updating specifications, not just patching code. |
| Executable specifications | Specifications must be precise, complete, and unambiguous enough to generate a working system. |
| Living documentation | Debugging means correcting the specification that produced incorrect code; refactoring means restructuring the specification. |
| AI–human collaboration | AI turns specifications into code. Unstructured generation creates disorder, and SDD provides the necessary structure. |

**Four-stage workflow:** `Specify` (what/why) → `Plan` (how) → `Tasks` (break down the work) → `Implement`. Each stage's artifacts become input to the next, providing traceability from requirements to code.

**Why enterprises need SDD:** AI can generate code from natural language, systems are increasingly complex, and requirements change quickly. With SDD, a requirement change starts with updating the specification and regenerating downstream artifacts.

**Brownfield development:** The constitution records existing architectural patterns, the specification identifies current infrastructure and integration points, and the plan explains how to fit into the existing architecture instead of proposing an isolated solution.

### Unit 3 — GitHub Spec Kit: Workflow and Optional Commands

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**The problem Spec Kit addresses:** Preserving context and consistency across multiple AI interactions, avoiding *context fragmentation*.

**Three main capabilities:**

1. **Persistent artifacts:** Specifications, plans, and tasks are saved as Markdown files in the repository.
2. **Standardized workflow:** A consistent four-stage process.
3. **Reusable commands:** Slash commands package useful prompt patterns.

**Components:** The `specify` CLI, `constitution.md` / `spec.md` / `plan.md` / `tasks.md`, and `/speckit.*` slash commands.

**Supported AI agents:** Copilot, Claude Code, Cursor, Windsurf, Amazon Q, Gemini CLI, and others: more than 15 agents. Each receives templates in its own prompt format while sharing the same artifacts.

**Feature tracking:** Spec Kit infers the active feature from the Git branch name. Without Git, set the environment variable:

```powershell
$env:SPECIFY_FEATURE = "001-document-upload"
```

**Project structure:**

```text
my-project/
├── .github/{agents,prompts}/
├── .specify/
│   ├── memory/constitution.md
│   ├── scripts/
│   └── templates/
├── SourceCode/
└── specs/001-document-upload-feature/{spec,plan,tasks}.md
```

Each feature has a numbered directory (001, 002, and so on), allowing multiple features to progress in parallel without interfering with each other.

**Git integration:** Artifacts share a branch and PR with the code, so reviewers can examine both *what* is required (the specification) and *how* it is implemented (the code). For example, the reason for a 50 MB limit is recorded in `spec.md`.

**Full command sequence:**

`/speckit.specify` → `/speckit.clarify` → update the specification → `/speckit.plan` → `/speckit.analyze` → `/speckit.tasks` → `/speckit.implement`.

**Optional quality commands:**

| Command | When to use it | Example output |
| --- | --- | --- |
| `/speckit.clarify` | After the initial specification | “Is there a limit on concurrent uploads?”, often with multiple-choice options. |
| `/speckit.analyze` | After planning and tasks, **before** implementation | “The plan uses PostgreSQL, but the constitution requires Azure SQL.” |
| `/speckit.checklist` | During specification self-review | A checklist like “unit tests for English prose”: does every user story have acceptance criteria? |

**Applicable scenarios:** Greenfield development (the main use case), brownfield development, refactoring (treat the target state as the specification), and exploration (one specification with several plans, such as Blob Storage versus Azure Files, then prototype both and compare).

### Unit 4 — Constitution (`constitution.md`)

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Role:** Record **nonnegotiable** principles, constraints, and standards that act as **guardrails** for AI. For example, if the constitution requires encryption at rest, AI incorporates encryption into the plan and code.

**Benefits:** Maintain consistency, such as preventing one developer from choosing local storage while another chooses Blob Storage; preserve compliance evidence for audits and organizational knowledge; and reduce the burden of remembering every rule.

**Typical sections:**

- **Technology Standards:** Azure, .NET 8+, React/Blazor, Azure SQL/Cosmos DB, Key Vault.
- **Security Requirements:** Entra ID, AES-256, TLS 1.2+, no PII logging, RBAC.
- **Performance and Scalability:** p95 < 200 ms, 10,000 concurrent users, asynchronous processing for operations longer than 5 seconds.
- **Coding Standards:** C# conventions, coverage ≥ 80%, dependency injection, structured logging.
- **Compliance and Governance:** Audit logs, WCAG 2.1 AA, Application Insights, log retention ≥ 90 days.

**Creating a constitution:** Use `/speckit.constitution <description>`. For existing projects, Copilot reads the codebase to infer initial principles or propose updates.

**Refining generated content:** Add missing principles, remove boilerplate, make requirements **specific and verifiable** (replace “fast” with “200 ms p95”), reference internal documents, and obtain security, compliance, and architecture review.

**Use throughout the workflow:** Specify identifies conflicts; Plan includes a compliance check; Analyze compares specifications, plans, and tasks against the constitution; Implement produces compliant code. *Write it once, and AI applies it at every stage.*

### Unit 5 — Writing Effective Specifications (`spec.md`)

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**The specification is the single source of truth:** A feature absent from the specification should not appear in the product unless the specification is updated and downstream artifacts are regenerated.

**Six standard sections, using upload examples:**

1. **Summary:** One or two sentences from the user's perspective.
2. **User Stories:** “As an employee, I want…”
3. **Acceptance Criteria:** Testable conditions: PDF/DOCX, ≤ 50 MB, progress shown for files > 1 MB, Contributor role only.
4. **Functional Requirements:** Interface, upload flow, storage path `{userId}/{fileId}/{filename}`, and user feedback.
5. **Non-Functional Requirements:** Performance, security, scalability (five simultaneous uploads per user), and compliance.
6. **Edge Cases:** Interrupted connections, duplicate filenames, exhausted quotas, and MIME-type checks rather than extension-only checks.

**Process:** Run `/speckit.specify <what/where/how/who/constraints/UX description>`, review completeness, accuracy, consistency, and AI assumptions, then run `/speckit.clarify` repeatedly. The first pass finds major gaps, the second finds edge cases, and the third refines non-functional requirements. Stop when no questions remain or only intentionally deferred questions are left.

**Best practices:**

- Use specific, measurable requirements: “≤ 50 MB” and “≤ 5 seconds on a 10 Mbps connection.”
- Keep terminology consistent: after choosing “documents,” do not switch to “files” or “attachments.”
- Specify error handling, including message text and HTTP codes.
- Split specifications longer than approximately 300 lines into Upload / Download / Sharing / Search.
- **Write what, not how:** Do not put NuGet package or class names into the specification.
- Check the constitution before finalizing the specification.

### Unit 6 — Technical Plan (`plan.md`)

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Separate responsibilities:** The specification remains stable (what), while the plan can change (how). Switching from Blob Storage to Azure Files only requires updating the plan.

**Plan structure:**

- **Architecture overview:** Component interactions.
- **Technology stack and key decisions:** Include rationale: .NET 8 with Azure.Storage.Blobs v12, React 18 with Ant Design, a `DocumentMetadata` table, and so on.
- **Implementation sequence:** Database schema → API → frontend → integration → security → error handling → tests.
- **Constitution verification:** List each principle and how the plan satisfies it.
- **Assumptions and open questions.**

**Creating the plan:** Provide the current stack's context *before* running `/speckit.plan`, preventing a greenfield-style proposal for an existing system.

**Plan review:**

- Every specification requirement must have an implementation approach in the plan.
- Check organizational standards, including approved libraries and naming conventions.
- Check constitution violations, such as storing connection strings in `appsettings.json` when Key Vault is required.
- Check feasibility: synchronous 50 MB uploads with a 30-second timeout may be unsuitable.
- Cover performance, security, scalability, maintainability, and accessibility.
- Use an appropriate level of detail: avoid both “implement upload” and “write 47 lines of code.”
- Common omissions include error handling, test strategy, and **rollback**.

**Refining the plan:** Regenerate it with better context, manually edit when it is approximately 90% correct, and request senior-developer or architect review.

**Recording architectural decisions:** Document considered alternatives and reasons: Blob Storage selected, Azure Files and SQL FILESTREAM rejected. Also record assumptions and future extension points, including versioning, sharing, and virus scanning.

**Pitfalls:** Skipping planning, accepting AI plans without review, overconstraining the solution, ignoring constitution conflicts, and failing to update plans when code changes.

### Unit 7 — Tasks and Implementation (`tasks.md`)

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Good tasks are:** Actionable, testable, independent, and time-bounded, taking a few hours to one day.

**Organization by phase:**

1. Foundation and Configuration.
2. Core Upload Functionality.
3. Frontend.
4. Security and Validation: Entra ID, magic-number checks, request limits against DoS, and audit logging.
5. Testing and Documentation.

Each phase is a milestone: after phase 2, a minimal backend exists; after phase 3, users can upload; after phase 4, the feature is ready for production.

**Task granularity:** A useful example is “Implement POST /api/documents/upload, validate < 50 MB, save to Blob Storage, and return the URL and ID.” “Make the upload work” is too vague; “Add a method at line 47” is too detailed.

**Dependency order:** Configuration/database → API → frontend → security → tests. Independent tasks can run in parallel.

**Task review:** Compare tasks against the plan; find gaps in error handling, edge cases, configuration, user feedback, and cleanup after partial uploads; then check sequencing and granularity.

**Implementation:** Invoke `/speckit.implement` with a task number, range, or description, for example:

```text
/speckit.implement Implement the MVP first strategy (Tasks: T001 - T027)
```

AI processes tasks sequentially and may request permission to build or run the application. After each run, verify the application and tests, mark completed tasks, and commit with task references.

**Handling problems:** Split expanding tasks; record blocked tasks as `BLOCKED: <reason / ticket>`; reorder tasks when priorities change; and pause unclear tasks to reread the specification and plan before rewriting them.

### Unit 8 — Development Environment

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Components:**

- **Specify CLI:** Written in Python; requires Python ≥ 3.11.
- **uv:** The recommended tool for installing and managing the CLI (`uv tool list/upgrade/uninstall`). Use `uvx` for a one-time invocation.
- VS Code with Copilot Chat, Git (GitHub, GHES, or Azure Repos), and the runtime for the chosen stack.

**CLI commands:**

- `specify check`: Check whether Git and the AI agent are ready.
- `specify init --ai copilot`: Initialize the project structure.
- Flags: `--no-git`, `--here`, `--force`, `--github-token`, `--skip-tls` (for use behind a proxy), and `--debug`.

**Slash-command architecture:** Each command corresponds to a `*.prompt.md` file in `.github/prompts/`: constitution, specify, clarify, plan, tasks, implement, analyze, and checklist. Templates reference other artifacts to maintain consistency and can be customized by the organization.

**Characteristics:** Independent of programming language, framework, and cloud platform. Supports Windows (PowerShell/CMD) and macOS/Linux (bash/zsh), with both `.sh` and `.ps1` scripts.

**Enterprise considerations:** Proxies and internal CA certificates, extension approval processes, Python version conflicts, PATH configuration, and managed development VMs.

### Unit 9 — Lab (75 Minutes)

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Practice with a sample GitHub repository in eight steps: import the repository and run `specify init`; inspect the code and Spec Kit files; generate the constitution from the repository; create `spec.md` from stakeholder requirements; clarify; generate `plan.md`; generate `tasks.md`; and implement the MVP tasks. A GitHub account (Copilot Free is sufficient) and VS Code are required.

### Unit 10 — Extending the Workflow to Teams

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Shared constitution:** Include technology, security, performance, and **process** requirements, such as two PR reviewers and version bumps for breaking changes.
- **Constitution consistency:** **Assign a maintainer**, such as a senior developer or architect. Changes require team agreement and version control.
- **Coordination:** Share specifications early in review sessions, share plans with database/infrastructure/backend leads, and assign tasks by expertise (`[Assigned: Alex]`).
- **Branching:** One feature branch per specification. The workflow is specification → review → plan → review → tasks → implementation → PR → merge. When requirements change, update the specification first, followed by the plan and tasks, with **separate commits** alongside code changes.
- **Specification-based code review:** Compare code objectively with the specification, plan, and constitution. Constitution violations are more serious than plan deviations.
- **Distributed teams:** Work asynchronously through artifacts, assign a clear owner to each specification, use specification reviews as synchronization points, and agree on overlapping working hours across time zones.
- **Conflict resolution:** Classify conflicts as requirements, technical, or priority conflicts; use the constitution as the reference; and record the rationale, such as accepting 50 MB now and 100 MB in Q2.
- **Onboarding:** Read the constitution, key specifications, and ADRs; learn patterns from plans; and start with small tasks. Rotate specification owners for cross-training and update specifications before a member leaves.
- **Multiple teams:** Use hierarchical constitutions (organization, then team), explicit API contracts in specifications, and potentially a centralized specification repository.

### Unit 11 — CI/CD and DevOps Integration

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Specification checks in CI:** Every acceptance criterion should have a corresponding test, and specifications should contain all required sections. The course includes an Azure Pipelines PowerShell task example.
- **Automated constitution compliance:** For example, scan ARM/Bicep/Terraform files for prohibited AWS/GCP resources, or check that every controller has an Entra ID authorization attribute.
- **Azure DevOps:** Link work items to specifications, plans, and tasks; generate work items from `tasks.md`; and require acceptance-criteria references in PR templates.
- **GitHub:** Use Actions to validate `spec.md` / `plan.md` / `tasks.md` changes with `validate_spec.py`, `check_constitution.py`, and `verify_test_coverage.py`; create issues through `gh issue create`; and notify stakeholders through bot comments when specifications change.
- **Drift detection:** Periodically audit acceptance criteria without tests, features without specifications, implemented “Future Enhancement” items, and constitution violations, alongside coverage metrics.
- **Versioning:** Tag specifications with releases and include a changelog in `spec.md`.
- **Deployment gates:** All acceptance criteria have passing tests, no constitution violations remain, and documentation matches the specification.
- **Advanced AI use:** Generate specifications from user stories, test scaffolds from acceptance criteria, and warnings about constitution violations during code generation.
- **Governance:** Assign specification owners, hold retrospectives on specification quality, and build a shared collection of patterns and antipatterns.

---

## 3. Assessment

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

### Strengths

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **A consistent running example** (Document Upload) shows how the same requirement moves through constitution → specification → plan → tasks → code.
- **Clear artifact responsibilities:** Constitution (rules), specification (what/why), plan (how), and tasks (execution steps). This core distinction is reinforced throughout.
- **Immediately useful templates:** Constitution snippets, six-section specifications, PR templates, pipeline YAML, and GitHub Actions.
- **Realistic enterprise coverage:** Brownfield systems, proxies, extension approvals, compliance, distributed teams, and onboarding.
- Units 10–11 extend SDD from an individual productivity tool to an **organization-wide process**.

### Weaknesses and Considerations

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Microsoft/Azure emphasis:** Most examples use Azure, Entra ID, .NET, and Azure DevOps. Spec Kit itself is platform-neutral, so AWS/GCP users must adapt the examples.
- **Some inconsistencies:** Feature directories are sometimes shown as `features/…` (units 3 and 11) and sometimes `specs/…` (the directory tree); examples alternate between .NET 8 and .NET 10; and unit 8 describes artifact templates at the project root while the tree places them in `.specify/templates/`. Compare with the current [github/spec-kit](https://github.com/github/spec-kit) repository.
- **Conceptual CI/CD coverage:** Scripts such as `validate_spec.py` and `check_constitution.py` are named without implementations; mapping acceptance criteria to tests through test names alone is fragile in practice.
- **Limited discussion of SDD's costs and limitations:** Detailed specifications take time and may not suit small features or quick prototypes. The course also does not address confidently incorrect AI implementations across many tasks in one run.
- Theory is lengthy and repetitive, particularly units 6–7. The lab is the most valuable part, but its content is hosted on an external GitHub page.

### Overall Assessment

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

The course suits **developers already using Copilot or another AI coding agent** who want to move from individual prompts to a structured, traceable workflow. Units 2–8 establish
the SDD *mindset*; **complete the unit 9 lab** to understand the command flow in practice. Units 10–11 are useful for team adoption. The central lesson is: **update the
specification first, regenerate downstream artifacts, and treat the constitution as the rules AI must follow.**

---

## 4. Cheat Sheet

Performed by: Tạ Đức Dũng | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

| Stage | Command | Input | Output |
| --- | --- | --- | --- |
| Installation | `uv tool install …` / `specify check` | — | Ready-to-use CLI |
| Initialization | `specify init --ai copilot` | — | `.github/prompts`, `.specify/` |
| Rules | `/speckit.constitution` | Principles / codebase | `constitution.md` |
| What | `/speckit.specify` | Feature description | `spec.md` |
| Clarification | `/speckit.clarify` | `spec.md` | Questions and an updated specification |
| Specification quality | `/speckit.checklist` | `spec.md` | Checklist |
| How | `/speckit.plan` | Specification + constitution + context | `plan.md` |
| Work breakdown | `/speckit.tasks` | Specification + plan | Phased `tasks.md` |
| Consistency check | `/speckit.analyze` | Specification + plan + tasks + constitution | List of inconsistencies |
| Code | `/speckit.implement T001-T027` | Tasks + specification + plan | Source code |
