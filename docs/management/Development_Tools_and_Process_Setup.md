# Development Tools and Process Setup

## Project Overview

*Performed by: Su Truong Giang | Reviewed by: Nguyen Diep Than | Edited by: Le Tran Nguyen Ngoc*

**Project:** Virtual World English Learning Platform – Little Bird  
**Course:** Introduction to Software Engineering (Intro SE)

### Team Members

| No. | Full Name | Student ID | Primary Role | GitHub Username |
| --- | --- | --- | --- | --- |
| 1 | Sử Trường Giang | 24127005 | DevOps / Tester / Quality Lead | @shelterin2006 |
| 2 | Lê Trần Nguyên Ngọc | 24127090 | Proposal / Documentation Lead | @Lengoc06 |
| 3 | Huỳnh Thanh Phúc | 24127105 | Technical Lead | @fazeisfaze |
| 4 | Nguyễn Diệp Thân | 24127120 | Leader / Scrum Master | @THANForeigner |
| 5 | Tạ Đức Dũng | 24127171 | Survey Lead / UI, UX Lead | @dungta1610 |

### Project Guidelines & Team Documents

All team members must follow the agreed project workflow and documentation:

- **Contributing Guidelines & Git Workflow (`CONTRIBUTING.md`):** contribution rules, Git conventions, and review procedures.
- **Team Contract & Working Agreement (`docs/management/markdown/Team_Contract.md`):** working principles, sprint cadence, Definition of Done, decision-making, and grading criteria.
- **Pull Request Template (`.github/PULL_REQUEST_TEMPLATE.md`):** PR checklist and Definition of Done verification.

## 1. Communication Tools

*Performed by: Nguyen Diep Than | Reviewed by: Le Tran Nguyen Ngoc | Edited by: Le Tran Nguyen Ngoc*

### Messenger (Facebook)

- A group is created between the group members to communicate and upload files.
<img src="images/processSetup/messenger.png" alt="Messenger group communication" width="225">

### Discord

- A sub-channel in the class Discord group is created for the group to communicate internally and with the teacher.
- Furthermore, the Scrum Master and leader use it to upload the latest news and change announcements for group members.
<img src="images/processSetup/discord.png" alt="Discord class group channel" width="500">

## 2. Task Management Tools and Setup

*Performed by: Nguyen Diep Than | Reviewed by: Su Truong Giang | Edited by: Le Tran Nguyen Ngoc*

**Main tool for task management:** Jira

### Sprint Setup

1. At the beginning of each sprint, tasks are created and posted on Jira by the Scrum Master and the leader responsible for current sprint tasks.
2. When members start a task, they must move it to the **In Progress** section so the team can observe sprint progress.
3. When a task is completed, the member needs to move it to the **In Review** section for the assigned member to review.
4. After finishing the review, the assigned member is required to move the task to the **Done** section, and Jira will let other team members know the progress of the sprint.
<img src="images/processSetup/jira.png" alt="Jira sprint management board" width="500">

### AI Setup

- Teammates make use of academic and student accounts for AI coding assistants (such as GitHub Copilot for Students, Google Gemini, and IDE-integrated AI tools).
- The team also evaluates free-tier or trial plans (such as ChatGPT Plus) where applicable and cancels any paid subscription before the free trial is over.
- All AI-assisted work is logged in `AI-LOG.md` and verified by the author before opening a Pull Request, in accordance with Section 5.4 of the Team Contract.

## 3. Source Code & CI/CD Workflow

*Performed by: Su Truong Giang | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

**Main tool:** GitHub

### 3.1. Repository & Branching Strategy

The team follows a two-tier branching and deployment workflow.

#### Branching Model

- **`main`**: The primary production branch, always deployable, and used for the live website on the VPS. Protected with direct pushes disabled. Releases into `main` strictly require the full completion and acceptance of the milestone feature scope on Staging.
- **`staging`**: The main integration branch used for pre-release testing on Staging. Protected with direct pushes disabled. All features and bug fixes are integrated and verified here before reaching Production.
- **Task branches**: Each Jira task is done on a separate branch created from `staging`, using the format `<type>/<short-description>` (e.g., `feat/login`, `fix/bug-ui`). Task branches are deleted immediately after merging into `staging`.

### 3.2. Pull Request (PR) & Code Review Procedures

#### Pre-Merge Testing & Developer Self-Checklist

Before submitting a Pull Request, the author must complete:

1. **Local Self-Testing:** Run the feature locally without console errors or runtime crashes. Verify that the implementation strictly matches the task acceptance criteria.
2. **Task-Specific Testing Requirements:**
    - **UI / Frontend Tasks:** Manual verification of user flows, visual layout, and responsive design across desktop and mobile screen sizes.
    - **Backend / Logic Tasks:** Mandatory unit tests for business logic and integration tests for new or modified API endpoints.
3. **Code Hygiene & Security:** Run formatting and linting tools. Ensure no dead code, placeholder debug logs, or hard-coded secrets (passwords, tokens, API keys) exist in commits.

#### Reviewer Responsibilities

- Every PR requires at least **one approval** from a designated peer reviewer or lead before merging.
- Reviewers must inspect:
  - Specification compliance and code structure.
  - Attached test evidence (screenshots, terminal logs, or test reports) in the PR template.
  - Absolute zero committed credentials.
- **48-Hour Response SLA:** Reviewers must respond within 48 hours.
- **Conversation Resolution:** All feedback comments must be addressed and resolved before merging.

#### Conflict & Failure Resolution

- **Merge Conflicts:** The author must rebase or merge the latest `staging` branch into their task branch locally, resolve conflicts, verify tests, and push the updated branch.
- **Failed CI Checks:** If automated checks fail (red indicator), merging is blocked. The author must fix the underlying issues until checks pass green.
- **Review Disagreements:** If review comments exceed two rounds without consensus, members escalate to a brief direct discussion or the Technical Lead decides as defined in the Team Contract.

### 3.3. Automation & CI/CD Pipeline

The repository integrates automated GitHub Actions workflows and branch protection rulesets:

1. **Branch Naming Validation (`branch-name.yml`):**
    - Uses `AlbertHernandez/branch-name-action@v1.0.2` on pull requests to enforce standard branch naming conventions (`feat/`, `fix/`, `docs/`, `refactor/`, `test/`, or `chore/`).
    - Automatically comments on invalid PRs and blocks merging until the branch is compliant with `CONTRIBUTING.md`.
2. **PR Branching Strategy Validation (`branch-enforcement.yml`):**
    - Uses `ncalteen/branch-enforcement@v2` to enforce merge policy (`feat/*`, `fix/*`, `docs/*`, `refactor/*`, `test/*`, `chore/*` into `staging`, and `staging` into `main`).
3. **Conventional Commits PR Title Linter (`lint-pr.yml`):**
    - Uses `amannn/action-semantic-pull-request@v6.1.1` to enforce Conventional Commits formatting on all Pull Requests matching permitted types (`feat`, `fix`, `docs`, `refactor`, `test`, `chore`).
4. **Unified Code Quality & Security Scanning (`lint.yml`):**
    - Uses `super-linter/super-linter@v7` (standard) to enforce quality and security checks in a single pipeline:
        - **Code Quality:** Lints HTML, YAML, Markdown, and GitHub Actions workflows (`actionlint`).
        - **Secret Scanning:** Scans git history for hardcoded secrets, passwords, and tokens via integrated `Gitleaks`.
        - **Security Scanning:** Scans filesystem for vulnerabilities and CVEs via integrated `Trivy`.
5. **Unified Docker Build & Deployment (`deploy.yml`):**
    - Combines Docker build & push and automated VPS deployment in a single two-stage pipeline:
        - **Job 1 (`build-and-push`):** Uses `docker/setup-buildx-action@v3` and `docker/build-push-action@v6` to build and push versioned Docker images to GitHub Container Registry (`ghcr.io`) on push to `staging` and `main`.
        - **Job 2 (`deploy`):** Runs immediately after build (`needs: build-and-push`), uses `appleboy/ssh-action@v1.2.5` to connect to the VPS, pulls the latest Docker image (`:staging` on port 8401 for staging, `:latest` on port 8400 for production), and restarts the application container without downtime.
6. **Automated Pull Request Labeler (`labeler.yml` & `.github/labeler.yml`):**
    - Uses `actions/labeler@v5` to automatically categorize and label incoming Pull Requests based on:
        - **Task branch prefix:** Automatically assigns labels like `feature`, `bug`, `docs`, `refactor`, `test`, `chore`.
        - **Target branch:** Automatically assigns `target:staging` or `target:main`.
        - **Changed file paths:** Automatically assigns `documentation` (`docs/**`), `ci/cd` (`.github/**`), `docker` (`Dockerfile`, `docker-compose.yml`), `frontend` (`**/*.tsx`, `**/*.ts`, `**/*.css`, etc.), or `backend` (`**/*.go`, `**/*.py`, `**/*.sql`, etc.).

### 3.4. Repository & Folder Structure

The repository follows the team working agreement and separates source code, documentation, deployment configuration, and GitHub automation.

```text
.github/
  workflows/                 # Automated CI/CD workflows
  PULL_REQUEST_TEMPLATE.md   # Pull request template
docs/                        # Project documentation
  management/                # Planning documents, reports, team contract
  requirements/              # Requirements specifications, vision, use cases
  analysis-and-design/       # Architecture, diagrams, UI design, decision records
  test/                      # Test plans, test cases, test reports
src/                         # Application source code
.env.example                 # Environment variable template (no secrets)
.gitignore                   # Files ignored by Git
CONTRIBUTING.md              # Team conventions and Git workflow
README.md                    # Project overview and documentation
```

### 3.5. Local Development Setup

1. Clone the repository:

   ```bash
   git clone https://github.com/shelterin2006/IntroSE-LittleBird.git
   cd IntroSE-LittleBird
   ```

2. Set up local configuration. **Secrets must never be committed:**

   ```bash
   cp .env.example .env
   ```

3. Run the static preview:

   ```bash
   python3 -m http.server 8080
   ```

   Open `http://localhost:8080` in a browser.

> The preview command is from the initial repository README; refer to `src/` documentation for running the full application stack.

## 4. Server & Deployment Environment

*Performed by: Su Truong Giang | Reviewed by: Huynh Thanh Phuc | Edited by: Le Tran Nguyen Ngoc*

### 4.1. Infrastructure Setup

- **Hosting Server:** A Linux VPS (Ubuntu Server 20.04.6) hosting two separate environments:
  - **Production:** The official live environment running from the `main` branch.
  - **Staging:** An independent testing environment used to verify features before pushing to Production.
- **Web Server & Reverse Proxy:** Nginx is used as a reverse proxy with SSL/TLS (Let's Encrypt HTTPS via Certbot) to handle client requests securely.
- **Process & Container Management:** Docker / Docker Compose (or PM2/systemd) is used to containerize the app and make sure it runs the same on both local machines and the VPS.

### 4.2. Deployment Pipeline

Automatic deployment runs through GitHub Actions upon merging PRs:

- Code merged into `staging` → Triggers Docker build and pushes `ghcr.io/shelterin2006/introse-littlebird:staging` → `deploy.yml` triggers SSH to VPS, pulls the new image, and restarts the staging container.
- Code merged into `main` → Triggers Docker build and pushes `ghcr.io/shelterin2006/introse-littlebird:latest` → `deploy.yml` triggers SSH to VPS, pulls the new image, and restarts the production container.

Everything runs automatically via `deploy.yml`.