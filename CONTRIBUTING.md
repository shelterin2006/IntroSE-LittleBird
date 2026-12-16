# Contributing Guidelines & Git Workflow

> **Group:** Little Bird
> **Course:** Introduction to Software Engineering (Intro SE)
> **Authority:** Aligned with [Constitution](src/.specify/memory/constitution.md) and Group Formation Contract (Sections 4, 5, 6, 8, and 9)

Welcome to the **Little Bird** repository. All members and AI assistants must follow these engineering standards, naming conventions, and verification gates.

---

## 1. Git Workflow & Branching Strategy

We follow a two-tier branching and deployment workflow (`staging` → `main`):

- **`main` (Production):** Always stable and deployable. Direct pushes are blocked. Only verified milestone release PRs from `staging` may merge into `main`.
- **`staging` (Staging & Integration):** Primary integration branch deployed automatically to Coolify staging (`https://staging-littlebird.shel.id.vn`). Direct pushes are blocked.
- **Task Branches:** One short-lived branch per Jira task, created from the latest `staging`, named `<type>/<short-description>`:
  - `feat/<short-description>`: New feature or capability (e.g., `feat/fg01-auth-login`)
  - `fix/<short-description>`: Bug fix (e.g., `fix/quest-duplicate-reward`)
  - `docs/<short-description>`: Documentation updates (e.g., `docs/srs-update`)
  - `refactor/<short-description>`: Restructuring code without changing behavior
  - `test/<short-description>`: Adding or updating automated/manual tests
  - `chore/<short-description>`: Maintenance, dependencies, or tooling updates
  - `ci/<short-description>`: CI/CD workflows, Docker, or Coolify deployment updates
- **Deployment Lifecycle (Coolify):**
  1. Open a PR from your task branch targeting `staging` for peer review.
  2. Once merged into `staging`, `.github/workflows/deploy.yml` verifies checks, publishes the scanned image to GHCR, and requests a Coolify deployment. Confirm the matching image digest is running and smoke-test `/health` and sign-in on Staging before releasing.
  3. **Milestone Release Criteria:** Promote `staging` → `main` only when all scheduled milestone features are verified on Staging.
  4. Delete merged task branches immediately.
- **Small, frequent commits:** Commit using your personal GitHub account so Git history reflects real individual contributions.

---

## 2. Commit Message & PR Title Standards (Conventional Commits)

Commit messages and task-branch PR titles into `staging` follow Conventional Commits (`requireScope: false`, scope recommended when clear). Release PRs from `staging` → `main` may use any free-form title without prefix restrictions:

```text
<type>(<scope>): <short description>
```

### Supported Types

- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation changes
- `refactor`: Code change that neither fixes a bug nor adds a feature
- `test`: Adding or correcting tests
- `chore`: Maintenance, dependencies, or tooling
- `ci`: CI/CD workflow or deployment changes
- `build`: Build system or container changes (PR titles)

### Example

```text
feat(fg01): implement session login endpoint [TASK-123]
```

### Linking Jira Issues to GitHub

A Jira issue key has the form `TASK-<number>`, where `TASK` is this project's current key and the number identifies the issue. The `TASK-123` and `TASK-124` keys below are illustrative placeholders. Include the actual issue key in the task branch, commit messages, and PR title so that the team can trace development work back to its Jira issue. Keep the Conventional Commits prefix on commits and PR titles:

| Item | Example |
| --- | --- |
| Feature branch | `feat/TASK-123-user-login` |
| Bug fix branch | `fix/TASK-124-login-error` |
| Commit message | `feat(auth): implement user login [TASK-123]` |
| PR title | `feat(auth): implement user login [TASK-123]` |

For example, after identifying the real issue key in Jira:

```bash
git switch staging
git pull --ff-only origin staging
git switch -c feat/TASK-123-user-login
# Make and review the changes, then stage the relevant files.
git add <files>
git commit -m "feat(auth): implement user login [TASK-123]"
git push -u origin feat/TASK-123-user-login
```

Open a PR into `staging` and include the Jira issue in the PR template. The examples above are placeholders; use the key of the actual task and never invent an issue key.

A Jira administrator can install [GitHub for Jira](https://marketplace.atlassian.com/apps/1219592/github-for-jira), connect the GitHub organization or account, and grant access to this repository. Once connected, Jira can associate branches, commits, and PRs containing issue keys with the matching issues. Verify the connection and repository permissions in Jira if development information does not appear. Adding a key alone does not install or configure the integration.

Merging a PR does not automatically mark an issue Done: that requires a separately configured Jira Automation rule. Any automation must respect this project's Definition of Done, including verification on staging and merge into `main`; a merge into `staging` alone is not sufficient.

---

## 3. Naming Conventions

Follow one consistent naming convention across all 5 members so any feature or test can be located immediately:

| Target | Convention | Example |
| --- | --- | --- |
| **Git Branch** | `<type>/<short-description>` (from `staging`) | `feat/fg01-auth-login`, `ci/coolify-deploy` |
| **Commit & PR Title** | `<type>(<scope>): <short description>` | `feat(auth): enforce server RBAC checks` |
| **Spec Kit Directory** | `src/specs/<NNN>-<slug>/` | `src/specs/001-fg01-auth-rbac/` |
| **Go Backend (`src/server/`)** | `modules/<feature>/` split by handler, service, repository | `modules/auth/handler.go`, `modules/auth/service_test.go` |
| **React Client (`src/client/`)** | Feature folders under `features/<fg>/`; `kebab-case` file names, `PascalCase` exported component names | `features/auth/login-form.tsx`, `features/auth/login-form.test.tsx` |
| **Companion Unit Tests** | Colocated next to source file | `service_test.go`, `login-form.test.tsx` |

---

## 4. When to Use Full Spec Kit vs. Standard PR

Canonical Spec Kit artifacts live under `src/` (`src/.specify/`, `src/.agents/`, `src/specs/`). Always read [Constitution](src/.specify/memory/constitution.md) and [requirements.txt](requirements.txt) first.

- **Use Full Spec Kit (`/speckit-specify` → `clarify` → `plan` → `tasks` → `implement`)**:
  - New functional groups or major features (FG01–FG10)
  - Database schema changes or new API contracts
  - Major architectural or deployment-pipeline changes
- **Use Standard PR (no new spec folder required)**:
  - Small bug fixes (must include a regression unit test)
  - Minor CSS/copy adjustments
  - Routine documentation or CI maintenance

---

## 5. Secret Management & Environment Variables

- **Zero credential leaks:** API keys, passwords, Coolify webhook URLs/tokens, private keys, and credentials must **NEVER** be committed to Git or placed in AI prompts.
- **Local Secrets:** Keep local secrets in an ignored `.env` file. Update `.env.example` with non-sensitive placeholders in the same commit whenever application environment variables change.
- **Emergency Response:** If a secret is committed by mistake, revoke/rotate it immediately and notify the DevOps / Tester / Quality lead.

---

## 6. Coding Conventions & AI-Assisted Development

- **Locked Stack Baseline:** Follow exact versions in [requirements.txt](requirements.txt) (Go `1.27` / `go1.27.5`, Node `24.22.x`, TypeScript `6.0.3` strict, React `19.3.1`, Vite `8.3.6`, Phaser `4.2.1`). Do not introduce unlisted frameworks without a recorded decision.
- **Code Style:** Use descriptive English identifiers. Remove unused code, commented-out code, hard-coded URLs/secrets, and leftover debug prints before opening a PR. Comments explain *why*, not *what*.
- **AI Accountability & Practical AI Disclosure:** Treat AI output as a draft; the author must understand, test, and own every line. Record concise AI disclosure directly in the PR description (compatible with automated PR log export) rather than causing merge conflicts in a shared file on every small commit.
- **GitHub Agentic Workflows Policy (Deferred / Non-Blocking):** Deterministic CI checks (`.github/workflows/lint.yml`, branch/PR checks) and human peer review are the sole merge gates. Heavy compiled agentic workflow suites (`gh aw` lockfiles) and quota-dependent blocking AI reviewers are intentionally not used. Any future AI PR review workflow must be strictly opt-in (manual label trigger), read-only (comment-only), and non-blocking.

---

## 7. Documentation Standards

- **Language & Format:** Project documents in `docs/` are written in **English** using **Markdown** (with Mermaid diagrams where helpful).
- **Scoped Attribution Header & PDF Export:**
  - **Required for `docs/` course deliverables:** Place `Performed by: <Name> | Reviewed by: <Name> | Edited by: <Name>` below major section headers and export corresponding PDFs for submission.
  - **Exempt (do NOT add attribution headers or PDF exports):** Source code (`src/client/`, `src/frontend/`, `src/server/`, `src/database/`), CI/CD workflows (`.github/`), `README.md`, `CONTRIBUTING.md`, and upstream Spec Kit skills/templates (`src/.agents/skills/`, `src/.specify/templates/`).

---

## 8. Pull Request Evidence Gate & Code Review

### Pre-Merge Evidence Gate (Mandatory)

Before opening a PR, complete and attach verifiable evidence in `.github/PULL_REQUEST_TEMPLATE.md`:

1. **Business Logic / API PRs:** Include companion unit-test files covering **positive** (normal), **boundary**, and **negative** (invalid input, unauthorized access, failure) cases, plus local command output (`go test -race ./...` / `npm test`).
2. **UI / Frontend PRs:** Verify on desktop browsers (**`>= 1024px` width, target `1280×800`** per Constitution — no horizontal scroll), confirm zero browser console errors, and attach a screenshot or short recording.
3. **Major Feature PRs (FG01–FG10):** Link the corresponding `src/specs/<NNN>-.../` folder and Jira ticket (`[TASK-<number>]`).
4. **Hygiene & Secrets:** Confirm linters/typechecks pass locally and zero secrets or debug prints are present.

### Review Responsibilities

- Every PR requires at least **1 independent approval** (the author cannot approve their own PR).
- **48-Hour SLA:** Reviewers respond within 48 hours or arrange a replacement reviewer.
- **Merge Conflicts & CI:** Rebase/merge latest `staging` locally and ensure all required CI checks pass green before merging.
- **Disagreements (Section 9):** After 2 comment rounds without consensus, hold a brief call, record the conclusion on the PR, and escalate to the **Technical lead** if unresolved.

---

## 9. Testing Standards & Definition of Done (DoD)

- **Tier 1 (Unit Tests — Mandatory per PR):** Companion unit tests for all new/modified business logic (Go `*_test.go` and frontend `*.test.ts(x)`), running deterministically without live external services.
- **Tier 2 (Integration & Tooling Tests):** Go `httptest` integration tests for critical API flows, plus `src/.specify/tests/test_bash_scripts.py` for Spec Kit scripts.
- **Tier 3 (Manual / E2E):** Core use-case test cases in `docs/test/` and Staging verification before promoting to `main`.

A Jira task is marked **Done** only when:

- [x] Output matches the Jira task and specification requirements.
- [x] Approved by at least one independent reviewer (or deliverable lead).
- [x] Mandatory companion unit tests, security checks, CI checks, and affected docs pass.
- [x] Changes are verified on Staging and merged into `main`.
- [x] The Jira task status is updated to `Done`.
