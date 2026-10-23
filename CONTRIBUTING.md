# Contributing Guidelines & Git Workflow

> **Group:** ??
> **Course:** Introduction to Software Engineering (Intro SE)  
> **Document Reference:** Based strictly on the Group Formation Contract (Sections 4, 5, 6, 8, and 9)

Welcome to the **Little Bird** repository. All members must adhere to the engineering standards and collaboration workflows defined in our Group Formation Contract.

---

## 1. Git Workflow & Branching Strategy

We follow a two-tier branching and deployment workflow:
- **`main` (Production):** Always deployable and in a stable working state, representing the **Production environment**. Direct pushes are strictly prohibited. Merges into `main` require a Pull Request with at least one approval.
- **`staging` (Staging & Integration):** The primary integration branch, representing the **Staging environment**. Direct pushes are disabled. All features and bug fixes are integrated and verified here before reaching Production.
- **Task Branches:** One short-lived branch per Jira task, created from the latest `staging`, named in the format:
  ```text
  <type>/<short-description>
  ```
  - `feat/<short-description>`: New feature or capability (e.g., `feat/login-form`, `feat/virtual-classroom`)
  - `fix/<short-description>`: Bug patch or fix (e.g., `fix/search-filter`, `fix/token-refresh`)
  - `docs/<short-description>`: Documentation additions or updates (e.g., `docs/team-contract`, `docs/srs-spec`)
  - `refactor/<short-description>`: Restructuring code without changing functionality
  - `test/<short-description>`: Adding or updating automated test suites
  - `chore/<short-description>`: Tooling, dependencies, or configuration updates
- **Deployment Lifecycle:**
  1. Members submit a PR from their task branch targeting `staging` for peer review.
  2. Once merged into `staging`, CI/CD automatically deploys code to the Staging environment for testing.
  3. When verified and accepted, code is merged from `staging` into `main` to deploy to Production.
  4. Task branches are deleted immediately after merging.
- **Small and frequent commits:** Each member commits using their own personal GitHub account so that Git history reflects real individual contributions.

---

## 2. Commit Message Standards (Conventional Commits)

Commit messages follow the Conventional Commits specification:

### Format
```text
<type>(<scope>): <short description>
```

### Supported Types
- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation changes
- `refactor`: Code change that neither fixes a bug nor adds a feature
- `test`: Adding or correcting tests
- `chore`: Maintenance, dependencies, or tool configuration

### Example
```text
docs(contract): add conflict resolution section
```

---

## 3. Secret Management & Environment Variables

- **Zero credential leaks:** API keys, passwords, private keys, and credentials must **NEVER** be committed to Git.
- **Local Secrets:** Local development secrets reside in a local `.env` file that is ignored by `.gitignore`.
- **`.env.example` Synchronization:** The repository only contains `.env.example` with non-sensitive placeholder values. If you add or modify environment variables, update `.env.example` in the same commit.
- **Emergency Secret Leak Response:** If a secret is committed by mistake, the owner revokes or replaces it immediately and informs the **DevOps / Tester / Quality lead** (Section 5).

---

## 4. Coding Conventions and Tools

- **Technology Stack:** The Technical lead proposes the technology stack, and the group decides it using Section 8. The choice is recorded in a decision record in `/docs/analysis-and-design/`.
- **Linter & Formatter:** The DevOps / Tester / Quality lead sets up one shared linter and formatter configuration. Every member runs it before opening a pull request.
- **Code Style:** Code follows the standard style guide of the chosen language or framework. Identifiers are in English and descriptive. No unused code, no commented-out code, and no hard-coded configuration values.
- **Comments:** Comments explain *why*, not *what* the code does.
- **UI Design:** UI design is done in Figma, and links to the designs are kept in `/docs/analysis-and-design/`.

---

## 5. AI-Assisted Development Rules

- **Platform & Skills:** Every member registers an account on the agreed AI coding platform. The group agrees on shared main AI skills and maintains an `AI-LOG` to ensure consistent output.
- **Review & Accountability:** AI output is treated as a draft. The member using AI assistance must thoroughly read, understand, test, and take full responsibility for the code. It undergoes the standard code review process.
- **Privacy & Security:** Secrets, API credentials, passwords, and personal private data must **never** be placed into AI prompts.
- **Spec Kit:** Spec Kit will be configured according to instructor guidelines and maintained throughout the project.

---

## 6. Documentation Standards

- **Language & Format:** All project documents are written in **English** using **Markdown**. Diagrams must use **Mermaid** syntax whenever possible.
- **Mandatory Attribution Header:** The first line immediately following each major section header in all documentation must specify:
  ```markdown
  Performed by: <Name> | Reviewed by: <Name> | Edited by: <Name>
  ```
- **PDF Export:** Every Markdown file must also be exported to PDF. Both Markdown and PDF formats are submitted.
- **Version Control:** Documents are updated through Pull Requests just like source code. Any code modification affecting documentation must include documentation updates in the same PR.
- **Clarity:** Writing must be clear and composed of concise sentences. Authors must check spelling and grammar before requesting a review.

---

## 7. Pull Request & Code Review Procedures

### PR Submission Checklist
- Pull requests must be small and focused on one specific task.
- Link the corresponding task (Jira / project board) in the PR description.
- Provide a clear explanation of what changed, why, and how it was tested locally.

### Review Responsibilities
- Every PR (code or documentation) must be reviewed by at least one member other than the author.
- **48-Hour Response SLA:** Reviewers must respond within 48 hours. If unavailable, they must notify the team and designate a replacement reviewer.
- **Review Criteria:**
  1. Verified to work as described in the task specification.
  2. Code is clean, readable, and properly documented.
  3. Includes relevant unit or manual tests.
  4. Contains no secrets or credentials.
  5. Related documentation in `/docs` is updated.
- **Constructive Feedback:** Feedback must focus objectively on the code or text, never the person. Review discussions are resolved directly on the PR thread.

### Resolving Review Disagreements (Section 9)
If a review discussion is not settled after **two rounds of comments**:
1. Switch to a short call or face-to-face talk.
2. Write the conclusion in the pull request.
3. If members still disagree, the **Technical lead** decides, as in Section 8.

---

## 8. Testing Standards

- **Unit & Integration Tests:** Each member writes unit tests for their business logic and integration tests for critical APIs and data flows.
- **Manual Test Cases:** Core use cases are documented as manual test cases with step-by-step procedures and expected outcomes under `/docs/test/`.
- **Pre-Merge Validation:** All tests must pass locally before opening a PR. Once CI/CD (e.g., GitHub Actions) is set up, automated formatting, linting, and tests must pass before merging.
- **Bug Reporting:** Bugs are logged as Jira tickets with reproduction steps and are resolved by the author of the affected component unless reassigned.
- **Test Ownership:** The DevOps / Tester / Quality lead owns the master test plan and test reports, with continuous input from all team members.

---

## 9. Definition of Done (DoD)

A task is officially marked as **Done** on Jira only when:
- [x] Output strictly matches the task description and assignment requirements.
- [x] Reviewed and approved by at least one other team member (or the deliverable lead).
- [x] Related automated/manual tests pass and associated documents are updated.
- [x] Changes are cleanly merged into the `main` branch.
- [x] The corresponding Jira task is updated and marked completed.
