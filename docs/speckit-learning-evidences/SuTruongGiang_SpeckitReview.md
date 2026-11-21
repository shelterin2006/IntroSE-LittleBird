# GitHub Spec Kit

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

![Sử Trường Giang — Spec Kit learning completion evidence](../images/speckit-learning-evidences/SuTruongGiang_SpeckitCerti.png)

> **Author:** Sử Trường Giang · **Student ID:** 24127005 · **Course:** Introduction to Software Engineering — 24C02 · **Team:** Group 2 — Little Bird · **Completion date:** November 7, 2026 · **Main reference:** Microsoft's “Implement spec-driven development using the GitHub Spec Kit.”

---

## Resources

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

[https://github.com/github/spec-kit](https://github.com/github/spec-kit)

[https://youtu.be/a9eR1xsfvHg?si=7p9RalnjfnAVIEuV](https://youtu.be/a9eR1xsfvHg?si=7p9RalnjfnAVIEuV)

[Microsoft Learn: Implement spec-driven development using the GitHub Spec Kit](https://learn.microsoft.com/en-us/training/modules/spec-driven-development-github-spec-kit-enterprise-developers/?fbclid=IwZXh0bgNhZW0CMTAAcGRvZgVicmlkETFVTHF2dXFBRVZCSm1NZTNoc3J0YwZhcHBfaWQQMjIyMDM5MTc4ODIwMDg5MgABH6vY4DucsR0VxCPrLem4NiiphXvHhPFX9kqPL7c2Wf_3KKA6nfcM0vwb00-l_aem_4ZUUwUQmVnEabVIasTeYug)

[Spec Kit command overview](https://github.github.io/spec-kit/reference/agentic-sdd.html#command-overview)

## Installation

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

```text
uv tool install specify-cli

//specify init IntroSE-LittleBird --integration agy
specify init . --integration agy
```

Choose a script type, or press Enter:

- **sh (POSIX Shell: bash/zsh):** Select this for macOS.
- **ps (PowerShell):** Select this for Windows.
- **py (Python):** Select this to use Python scripts.

**Pull-request workflow:** When creating a feature PR, include `spec.md`, `plan.md`, and `tasks.md` alongside the code changes. Reviewers verify that the implementation matches the specification and that the specification aligns with the project's goals.

If requirements change at any time, return to earlier stages, update their artifacts, and regenerate downstream artifacts. For example, if a stakeholder changes the file-size limit after tasks have been generated, update `spec.md`, regenerate `plan.md` to reflect architectural implications, regenerate `tasks.md` with updated checks, and then update the implementation.

This flexibility supports real development, where requirements continually evolve. A specification-first approach propagates changes systematically instead of patching code while leaving documentation outdated.

```text
# Workflow
/speckit.constitution ->
/speckit.specify ->
/speckit.clarify ->
/speckit.plan ->
/speckit.checklist ->
/speckit.tasks ->
/speckit.analyze ->
/speckit.implement ->
/speckit.converge
```

## Step 0: Set Up the Constitution

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

The constitution records nonnegotiable principles, constraints, and standards that keep the repository consistent. It also provides guardrails for AI-assisted development. When AI generates specifications, plans, tasks, or code, it must reference the constitution to keep proposals aligned with the project's standards.

**Benefits and purpose:**

1. **Enforce consistency:** Maintain architectural decisions across long-running projects and multiple developers.
2. **Document compliance:** Make regulatory requirements and security policies explicit and auditable.
3. **Preserve organizational knowledge:** Retain lessons learned in a format that guides AI code generation.
4. **Reduce cognitive load:** Automate enforcement of organizational policies throughout development.

**Basic structure:**

1. Technology standards.

```markdown
## Technology Standards

- All cloud resources must be hosted on Microsoft Azure.
- Back-end services use .NET 8 or later.
- Front-end applications use React or Blazor.
- Database: Azure SQL Database or Cosmos DB (no on-premises SQL Server).
- Secret management exclusively via Azure Key Vault.
```

1. Security requirements.

```markdown
## Security Requirements

- Authenticate all API requests using Microsoft Entra ID tokens.
- Encrypt all data at rest using AES-256 encryption.
- Encrypt data in transit using TLS 1.2 or higher.
- Never log personally identifiable information (PII).
- Store no secrets in source code or configuration files.
- Implement role-based access control (RBAC) for all features.
```

1. Performance and scalability.

```markdown
## Performance and Scalability

- APIs must respond within 200ms for 95th percentile requests.
- System must handle 10,000 concurrent users.
- Use asynchronous processing for operations exceeding 5 seconds.
- Implement caching for frequently accessed data.
- Design for horizontal scalability using Azure App Service or Container Apps.
```

1. Coding standards.

```markdown
## Coding Standards

- Follow Microsoft C# Coding Conventions.
- Maintain minimum 80% unit test coverage.
- All public APIs documented with XML comments.
- Use dependency injection for service dependencies.
- Implement structured logging using ILogger interface.
```

1. Compliance and governance.

```markdown
## Compliance and Governance

- Comply with local and international standards that protect personal information for all user data processing.
- Implement audit logging for all data modifications.
- Support accessibility standards (WCAG 2.1 Level AA).
- Enable monitoring and alerting via Azure Application Insights.
- Retain logs for minimum 90 days for compliance audits.
```

1. Process expectations.

```text
"All code changes require pull request reviews from at least two team members."
"Breaking API changes require version bumps and deprecation notices."
"Production deployments happen only after successful integration tests."
```

### Creating a Constitution with GitHub Spec Kit

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Open the project with **GitHub Spec Kit** already installed, then open Antigravity chat and enter the following command to generate an initial constitution:

```text
/speckit.constitution Create principles focused on code quality, testing standards, user experience consistency, and performance requirements. Include governance for how these principles should guide technical decisions and implementation choices.

(Create principles focused on code quality, testing standards, user experience consistency, and performance requirements. Include governance for how these principles guide technical decisions and implementation choices.)
```

### The Constitution in the Workflow

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Specification stage:** When running `/speckit.specify`, ensure feature requirements do not violate established principles.
- **Planning stage:** `/speckit.plan` generates technical plans with explicit constitution checks, including sections explaining how the design satisfies each relevant principle.
- **Analysis stage:** `/speckit.analyze` compares the specification, plan, and tasks with the constitution and identifies inconsistencies.
- **Implementation stage:** `/speckit.implement` generates implementations that respect the constitution's constraints.

## Step 1: Specify — Define the Specification

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

The specification should describe the following precisely:

- **Summary:** A brief description of the application or new feature from the end user's perspective.
- **User stories:** Short narratives explaining how users interact with the application.
- **Acceptance criteria:** Specific, testable conditions that must be satisfied before the feature is considered complete.
- **Functional requirements:** Detailed descriptions of system behavior.
- **Non-functional requirements:** Quality attributes such as performance, security, and scalability.
- **Edge cases:** Unusual scenarios, failure conditions, and boundary behavior.

The specification is especially important as the **single source of truth**:

- **Single source of truth:** In SDD, every feature and programming decision originates from the specification; a feature absent from it does not belong in the product.
- **Mindset shift:** Writing specifications matters as much as writing code. It is not administrative overhead but “executable documentation” that guides AI code generation.
- **Update process:** Requirement changes must start with the specification, followed by regenerated plans and tasks. Specifications are version-controlled in Git just like code.
- **Relationship to Agile:** Similar to user stories and acceptance criteria, but standardized so AI can read, understand, and act on them directly.

**Specification structure:**

1. Summary.

```markdown
## Summary

This feature enables employees to upload PDF and DOCX documents to their personal dashboard. Files are stored securely in Azure Blob Storage and appear in the user's document list immediately after upload.
```

1. User stories.

```markdown
## User Stories

As an employee, I want to upload documents to my dashboard so that I can access them from any device.

As an employee, I want to see upload progress for large files so that I know the system is processing my request.

As a system administrator, I want uploads to be logged so that we can audit file activity for compliance purposes.
```

1. Acceptance criteria.

```markdown
## Acceptance Criteria

- User can select PDF or DOCX files for upload
- Maximum file size is 50MB
- Files larger than 50MB display an error message
- Unsupported file types display an error message
- Successfully uploaded files appear in the document list within 2 seconds
- Upload progress is displayed for files larger than 1MB
- Only users with 'Contributor' role can upload documents
- Uploaded files are stored in user-specific folders in Azure Blob Storage
```

1. Functional requirements.

```markdown
## Functional Requirements

### Upload interface
- Dashboard displays an "Upload Document" button in the documents section
- Clicking "Upload Document" opens a file selection dialog
- User selects a file from their local filesystem
- System validates file type and size before initiating upload

### Upload process
- Files are uploaded via multipart HTTP POST to /api/documents endpoint
- Upload includes file content and metadata (filename, size, content type)
- Server validates authentication token before accepting upload
- Server checks user has 'Contributor' role before processing

### Storage
- Files are stored in Azure Blob Storage container 'employee-documents'
- Storage path follows pattern: {userId}/{fileId}/{filename}
- Server generates unique file ID to prevent naming collisions
- File metadata (original filename, upload timestamp, user ID) stored in Azure SQL Database

### User feedback
- Upload progress bar updates every 10% completion
- Success message displays upon completion: "Document uploaded successfully"
- Error messages display for: file too large, unsupported type, network error, server error
```

1. Non-functional requirements.

```markdown
## Non-Functional Requirements

### Performance
- File uploads under 5MB complete within 5 seconds on typical network
- Upload progress updates display with less than 100ms latency
- Document list refresh completes within 1 second after upload

### Security
- All uploads require valid Microsoft Entra ID authentication token
- HTTPS/TLS 1.2 enforced for all data transmission
- Files scanned for malware before storage (future enhancement)
- No sensitive data logged (filenames logged, content never logged)

### Scalability
- Support concurrent uploads (up to 5 simultaneous per user)
- Handle 1000 concurrent users uploading files

### Compliance
- Audit log records: user ID, filename, timestamp, file size, IP address
- Audit logs retained for 90 days minimum
- Support data deletion requests within the specified timeline
```

1. Edge cases.

```markdown
## Edge Cases

### Network interruption during upload
- If connection drops, display error: "Upload failed due to network error. Please retry."
- No partial files stored in Azure Blob Storage
- User can retry upload from beginning

### Duplicate filename
- System allows duplicate filenames by generating unique file IDs
- User sees original filename in document list
- Back end uses unique IDs to prevent overwrites

### Storage capacity limits
- If Azure Blob Storage quota exceeded, display error: "Upload failed due to storage limit. Contact support."
- Log storage errors for administrator notification

### Concurrent uploads by same user
- System supports up to 5 simultaneous uploads per user
- Sixth concurrent upload queued until one completes
- Progress bars update independently for each upload

### File type detection
- System validates file type by MIME type, not just extension
- File with .pdf extension but non-PDF content rejected
- Error message: "File appears corrupted or has incorrect type"
```

### Creating a Specification

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

```text
/speckit.specify Create a new document upload feature. The feature should allow employees to upload PDF or DOCX documents through the web dashboard. Files are stored in Azure Blob
Storage under the user's account folder. After upload, the file appears in the user's document list. Only users with 'Contributor' role can upload. Maximum file size is 50MB. Show
error messages for oversized files or unsupported types. Display upload progress for files larger than 1MB.
```

This description includes:

- **What:** Upload PDF/DOCX documents.
- **Where:** The web dashboard interface.
- **How:** Store documents in Azure Blob Storage.
- **Who:** Users with the Contributor role.
- **Constraints:** A 50 MB limit and specific file types.
- **User experience:** Progress display and error messages.

Review the generated specification against these criteria:

- **Completeness:** Does it include every stated requirement? If only PDF and DOCX are allowed, confirm those types appear in the acceptance criteria.
- **Accuracy:** Are the details correct? If the limit is 50 MB, check that the specification says 50 MB rather than another value.
- **Consistency:** Do the sections agree? If the summary mentions progress display, acceptance criteria should include it as well.
- **Missing or inferred details:** What did Copilot omit or assume? Check whether generated requirements contain assumptions you do not accept.

### Effective Specification-Writing Practices

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Be specific and measurable:** Replace vague terms with exact limits, such as maximum file size and response times under stated bandwidth conditions, so AI can implement the expected behavior.
- **Use consistent terminology:** Define terms once and use them throughout. Mixing “documents,” “files,” and “attachments” can confuse both AI and people.
- **Specify error handling:** Define HTTP status codes, failure flows, and displayed messages instead of leaving AI to invent generic errors.
- **Keep scope manageable:** Split long specifications (> 300 lines) into independent upload, download, or search features for easier review, testing, and incremental delivery.
- **Focus on what rather than how:** Describe behavior and business requirements, leaving library and syntax choices to implementation unless a mandatory standard applies.
- **Check the project constitution:** Review security, logging, and technical constraints before finalizing the specification to avoid expensive architectural conflicts later.

## Step 2: Identify Gaps and Clarify Requirements

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Use `/speckit.clarify` to identify ambiguity, gaps, and assumptions that require clarification.

```text
/speckit.clarify
```

Example AI response:

```text
I've analyzed the specification and have some questions:

1. File retention: How long should uploaded documents be retained? Forever, or is there a retention policy?

2. Duplicate filenames: If a user uploads a file with the same name as an existing file, should the system:
    - Overwrite the existing file
    - Create a new version
    - Reject the upload with an error
    - Store both with unique identifiers

3. Virus scanning: Should uploaded files be scanned for malware? If so, when—before storage or asynchronously after upload?

4. Download capability: The spec describes upload but doesn't mention download. Should users be able to download their uploaded documents?

5. File sharing: Can users share documents with other employees, or are documents private to the uploader?
```

These questions help you decide aspects that may have been overlooked initially.

Example answers:

```text
1. File retention: Retain documents indefinitely until user deletes them. No automatic deletion.

2. Duplicate filenames: Option d - Store both with unique identifiers. Users can have multiple files with the same name. Display upload timestamp to distinguish them in the list.

3. Virus scanning: Not required for initial release. Mark as future enhancement in the spec.

4. Download capability: Yes, users should be able to download their documents. Add this to the spec.

5. File sharing: Documents are private to the uploader for this release. Sharing is a future feature.
```

After receiving the answers, AI updates `spec.md` accordingly. Repeat this step as needed until the result is suitable.

## Step 3: Plan — Create the Technical Plan

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Structure of `plan.md`:**

- **Architecture overview:** Describe high-level interactions between frontend, backend, database, and other components.
- **Technology stack and decisions:** State the chosen technologies, such as .NET 8, React, and Azure Blob Storage, and **why** they were selected.
- **Implementation sequence:** Arrange work logically: database → API → UI → integration → testing.
- **Constitution verification:** Demonstrate how selected technical solutions satisfy the principles and constraints in `constitution.md`.
- **Assumptions and open questions:** Record assumed conditions and issues that need discussion before coding.

```text
[speckit-plan](slashCommand;speckit-plan)
I am going to use Next.js with static site configuration, no databases - data is embedded in the content for the mock episodes. Site is responsive and ready for mobile
```

Provide context before generation. Tell AI which technologies the current project already uses.

## Step 4: Validate Specification Quality

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Generate a quality checklist for the feature. Rather than testing whether code runs correctly, it evaluates whether `spec.md` itself is complete, clear, and free of gaps.

```text
/speckit.checklist
```

**Purpose and behavior:**

- **Identify reasoning gaps:** AI examines the specification and asks about overlooked details.
- **Quality gate:** The checklist provides `[ ]` boxes for a human reviewer or developer to complete. A checked item means *“I confirm this requirement is clarified and approved,”* rather than “The code is finished.”
- **Prevent mistakes:** The later `/speckit.implement` command reads checklist status. If items remain unchecked, AI stops, warns the user, and asks before proceeding with code.

If the checklist exposes gaps, return to `/speckit.clarify` or edit `spec.md` directly to strengthen the requirements before generating tasks.

### Reviewing the Generated `plan.md`

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Check coverage:** Does the plan address every specification requirement?
- **Check feasibility:** Is the proposed architecture realistic? Are security or performance requirements missing?
- **Clarify ambiguity:** If AI writes “implement appropriate error handling,” ask which errors and how they will be handled.
- Regenerate the plan with new context, or **edit the Markdown manually** when that is faster.

## Step 5: Tasks — Create the Task List

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

The `speckit-tasks` command converts high-level architectural decisions into concrete work items in `tasks.md`. Each task is a distinct unit that can be implemented, tested, and verified independently.

**A good task is:**

- **Actionable:** It states exactly what needs to be done.
- **Testable:** Completion can be verified clearly and easily.
- **Independent:** It can be completed without waiting for unrelated work.
- **Time-bounded:** It fits a reasonable period, from a few hours to one day.

**Benefits:**

- **Improve AI code generation:** Keep AI focused on one objective instead of overwhelming it by generating an entire feature at once.
- **Create natural verification points:** Test, review, and isolate problems in individual pieces before moving on.
- **Make progress transparent:** Identify completed and outstanding work rather than relying on subjective estimates.
- **Improve team coordination:** Clarify dependencies and turn architecture into manageable database, API, UI, validation, and unit-test tasks with visible progress.

```text
[speckit-tasks](slashCommand;speckit-tasks) break this down into tasks
```

**Verify plan coverage:** Compare [tasks.md](http://tasks.md/) with [plan.md](http://plan.md/). Every architectural decision should correspond to one or more tasks.

### Checking Logical Gaps

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Error handling:** Are there tasks for network and storage failures?
- **Edge cases:** How are duplicate filenames and concurrent uploads handled?
- **Configuration:** Are connection-string and API-key setup tasks included?
- **User feedback:** How will users know whether an upload succeeded or failed?
- **Cleanup:** If an upload fails halfway through, is cleanup handled?

**Review ordering and dependencies:** Ensure tasks are sequenced correctly. If an API-calling task precedes API implementation, reorder them manually.

**Validate granularity:** Keep task scope appropriate. Split tasks that are too large and combine tasks that are too small.

## Step 6: Verify Consistency

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

After `plan.md` and `spec.md` are generated, technical solutions may diverge from requirements. `/speckit.analyze` acts as an independent reviewer, cross-checking the documents against one another and against `constitution.md`.

```text
/speckit.analyze
```

**Purpose and benefits:**

- **Detect conflicts early:** Find places where the plan fails to satisfy the specification or violates the constitution.
- **Save implementation time:** Avoid discovering incorrect technology choices or missing business logic only after coding.

Use the analysis to revise `plan.md`, or ask AI: *“Update plan.md to resolve the issues above.”*

## Step 7: Implement Incrementally

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Instead of generating an entire feature at once, AI processes tasks sequentially, producing more focused and accurate code.

```text
/speckit.implement

You can invoke the command with a specific task number or a range of tasks:
/speckit.implement Implement the MVP first strategy (Tasks: T001 - T027)
```

**Task-related risks:**

- **Task expansion:** If a task becomes too complex during coding, stop and divide it into subtasks.
- **Blocked tasks.**
- **Changing priorities:** Reorder task priorities.
- **Ambiguity during coding:** Stop implementation and clarify requirements. Reread [spec.md](http://spec.md/) and update the task description clearly before continuing.

## Step 8: Acceptance Review

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

After implementation, ask AI to act as QA and assess its output by comparing the actual code with the original documents.

```text
/speckit.converge
```

**How Converge works:**

- **Read-only code review:** Do not delete, edit, or otherwise change source code.
- **Append-only tasks:** Compare code with `spec.md`, `plan.md`, and `tasks.md`. If requirements are not fully met, append new tasks under *Convergence* in `tasks.md`, then run `/speckit.implement` again for those tasks.

## Where Can GitHub Spec Kit Be Applied?

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

1. **Greenfield development:** Entirely new projects.
2. **Brownfield improvements:** Existing systems.
3. **Refactoring and modernization.**
4. **Exploratory development.**

## Workflow

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

Follow this process for each feature:

1. Create a feature branch from `staging`.
2. Run `/speckit.specify` and `/speckit.clarify`. Finalize requirements, then **commit `spec.md`**.
3. Run `/speckit.plan`, review the architecture with the team, then **commit `plan.md`**.
4. Run `/speckit.checklist` for reviewer acceptance of requirements, then **commit `checklists/requirements.md`**, if present.
5. Run `/speckit.tasks` and `/speckit.analyze` to finalize the work list, then **commit `tasks.md`**.
6. Run `/speckit.implement` in task groups and **commit code regularly**.
7. Run `/speckit.converge` for cross-checking. If new tasks appear, repeat step 6 until it reports `Converged`.
8. Create a PR containing all Markdown files and source changes.
9. Merge into `staging` after successful code review.

This structured process commits specifications before coding begins. It creates a clear audit trail showing requirements, architectural decisions, and implementation in chronological order.

## Code Review Process

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

- **Compare against the specification (`spec.md`):** Confirm that code satisfies acceptance criteria, constraints, and edge cases. The assessment is binary: the requirement is met, or there is a defect.
- **Verify the plan (`plan.md`):** Check alignment with the agreed architecture and technical approach. If a justified change is necessary, update the plan alongside the code.
- **Check constitution compliance (`constitution.md`):** Confirm compliance with shared project rules, such as API response formats and architectural standards. This is the most serious type of violation because it undermines consistency and integration.

## Conflict Resolution

Performed by: Sử Trường Giang | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân

**Step 1. Classify the conflict and involve the right decision-maker:**

- *Requirement conflicts (product versus security/operations):* Require a product-level decision.
- *Technical conflicts (new technology versus system standards):* Require architecture-team review.
- *Priority conflicts (feature scope versus delivery speed):* Require stakeholder negotiation and compromise.

**Step 2. Use the constitution as the reference:** Compare competing options against agreed principles in `constitution.md`, such as simplicity, to avoid decisions based only on personal preference.

**Step 3. Record decisions:** Document the context, compromise rationale, and concrete roadmap in the specification or plan to prevent repeated disputes and help future contributors understand numerical limits and technical constraints.
