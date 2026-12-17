# Virtual World English Learning Platform - Little Bird

> **Course:** Introduction to Software Engineering (Intro SE)

---

## Team Members

| No. | Full Name | Student ID | Primary Role | GitHub Username |
| :---: | :--- | :---: | :--- | :--- |
| 1 | Sử Trường Giang | 24127005 | DevOps / Tester / Quality lead | @shelterin2006 |
| 2 | Lê Trần Nguyên Ngọc | 24127090 | Proposal / Documentation lead | @Lengoc06 |
| 3 | Huỳnh Thanh Phúc | 24127105 | Technical lead | @fazeisfaze |
| 4 | Nguyễn Diệp Thân | 24127120 | Leader / Scrum Master | @THANForeigner |
| 5 | Tạ Đức Dũng | 24127171 | Survey lead / UI, UX lead | @dungta1610 |

---

## Spec Kit & AI Assistant Quick-Start

> **Canonical Spec Kit Root:** `src/` (required by course rubric). Do **not** create duplicate `.specify/`, `.agents/`, or `specs/` directories at the repository root.

1. **Read Authority Files First:**
   - Project governance & review gates: [Constitution](src/.specify/memory/constitution.md)
   - Locked technology versions: [requirements.txt](requirements.txt) (Go `1.27` / `go1.27.5`, Node `24.22.x`, TypeScript `6.0.3` strict, React `19.3.1`, Vite `8.3.6`, Phaser `4.2.1`, PostgreSQL)
   - Shared AI skills: `src/.agents/skills/`
   - Feature specifications: `src/specs/<NNN>-<slug>/`
2. **Git Branching Rule (Overrides Generic Spec Kit Examples):**
   - Branch task work from latest `staging` using `<type>/<short-description>` (`feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`) and open PRs into `staging`.
   - Promote `staging` to `main` only via verified milestone release PRs.
3. **Run Spec Kit Scripts From Root or `src/`:**
   - macOS/Linux from root: `SPECIFY_INIT_DIR=src bash src/.specify/scripts/bash/<script>.sh --json`
   - Windows PowerShell from `src/`: `.specify/scripts/powershell/<script>.ps1 -Json`
4. **Local Verification Commands Before Opening a PR:**
   - Go backend: `cd src && go vet ./... && go test -race ./... && go build ./...`
   - Client frontend: `cd src/client && npm run typecheck && npm test && npm run build`
   - Spec Kit Bash scripts: `cd src && SPECKIT_TEST_BASH=/bin/bash python3 .specify/tests/test_bash_scripts.py`
5. **Documentation Attribution Rule:**
   - Keep `Performed by: | Reviewed by: | Edited by:` headers and PDF exports for course submission documents under `docs/` only — do not add them to source code, workflows, `README.md`, `CONTRIBUTING.md`, or upstream Spec Kit skills/templates.

---

## Project Guidelines & Team Documents

All team members must adhere to our standardized workflows and agreements:

- [Contributing Guidelines & Git Workflow](CONTRIBUTING.md)
- [Project Constitution](src/.specify/memory/constitution.md)
- [Team Contract & Working Agreement](docs/management/markdown/Team_Contract.md)
- [Pull Request Template](.github/PULL_REQUEST_TEMPLATE.md)
- [Development Tools and Process Setup](docs/management/markdown/Development_Tools_and_Process_Setup.md)

---

## Repository and Folder Structure

In strict compliance with the **Group Formation Contract (Section 5)** and Course Rubric Section C:

```text
├── .github/
│   ├── workflows/               # CI quality checks & Coolify-compatible CD
│   └── PULL_REQUEST_TEMPLATE.md # Pull request template with Evidence Gate
├── docs/                        # Course submission documentation (Markdown + PDF)
│   ├── management/              # Team contract, weekly plans, meeting minutes
│   ├── requirements/            # Requirements specification (SRS, Use cases)
│   ├── analysis-and-design/     # Architecture design, ERD, UI prototypes, ADRs
│   └── test/                    # Test plan, Test cases, Test report
├── src/                         # Canonical Spec Kit root + Application source code
│   ├── .specify/                # Spec Kit config, constitution, scripts, tests
│   ├── .agents/skills/          # Shared AI skills
│   ├── specs/                   # Feature specs, plans, and task lists
│   ├── client/                  # Integrated React + Vite + Phaser 4 client
│   ├── frontend/                # Legacy/secondary frontend workspace
│   ├── server/                  # Go JSON API backend
│   ├── database/                # PostgreSQL schema & migrations
│   └── go.mod                   # Go module manifest
├── docker/                      # Dockerfile (multi-stage), entrypoint & docker-compose files
├── scripts/                     # Utility scripts (e.g., export_pr_log.py)
├── .dockerignore                # Excludes Spec Kit, scripts, docs, secrets & build clutter
├── .env.example                 # Environment variables template (no secrets)
├── .gitignore                   # Ignored files and local artifacts
├── requirements.txt             # Authoritative technology version baseline
├── CONTRIBUTING.md              # Team conventions, Evidence Gate & Git workflow
└── README.md                    # Project overview and Quick-Start
```

## Getting Started

### Local Setup

1. Clone the repository:

   ```bash
   git clone https://github.com/shelterin2006/IntroSE-LittleBird.git
   cd IntroSE-LittleBird
   ```

2. Set up local configuration (secrets must never be committed):

   ```bash
   cp .env.example .env
   ```

3. Run the client locally:

   ```bash
   cd src/client
   npm ci
   npm run dev
   ```

4. Run the Go API locally (in another terminal):

   ```bash
   cd src
   go run ./server/cmd/api
   ```

### Deployment (Coolify Prebuilt Image)

The pipeline has three paths:

- **Pull request:** Run branch and title checks, lint, security checks, tests, and an image build and scan. `CI Gate` reports the combined result.
- **Merge to staging:** Publish the scanned image to GHCR, tag its digest as `:staging`, then send the staging Coolify webhook.
- **Merge to main:** Publish the scanned image under a candidate tag. After the R2 copy succeeds, tag that digest as `:main` and `:latest`, then send the production webhook.

```mermaid
flowchart LR
    Checks["Lint / security / tests"] --> Image["Build → scan image"]
    Image --> Staging["Staging: publish → Coolify webhook"]
    Image --> Production["Main: publish candidate → copy R2 → tag digest → Coolify webhook"]
```

| Workflow | Purpose |
| --- | --- |
| `deploy.yml` | Triggers the pipeline and selects staging or production. |
| `reusable-verify.yml` | Go tests with PostgreSQL and client typecheck/tests/build. |
| `lint.yml`, `security.yml` | Lint and source/secret checks before image publication. |
| `reusable-image.yml` | Builds the image once, scans it with Grype, and publishes it on branch runs. |
| `promote-r2.yml` | Copies staging R2 assets to production with rclone. |
| `reusable-coolify.yml` | Sends the selected environment's deployment webhook with curl. |
| `pr-checks.yml` | Checks branch naming, merge policy, and PR titles. |
| `speckit-scripts.yml` | Runs Spec Kit tests when its tooling changes. |

All workflow files are under `.github/workflows/`. R2 and Coolify commands live
in their YAML files; no custom Python deployment scripts are needed.

External actions are pinned to full commit SHAs with release-version comments.
JavaScript actions use the Node.js 24 action runtime; the application's Node.js
baseline remains `24.22.x`. Merge-policy checks run directly in Bash.

Require `CI Gate` on `staging` and `main` in GitHub after the check has reported
on an eligible PR. Release PRs must come from `staging` in this repository.
Only `refs/heads/staging` and `refs/heads/main` can publish images. Safe Anything
fails CI on high-severity findings and saves its SARIF report as a workflow artifact.

#### R2 Configuration

Set repository variables `R2_STAGING_BUCKET` and `R2_PROD_BUCKET` to the bucket
names. Keep secrets `R2_ENDPOINT`, `R2_STAGING_ACCESS_KEY_ID`,
`R2_STAGING_SECRET_ACCESS_KEY`, `R2_PROD_ACCESS_KEY_ID`, and
`R2_PROD_SECRET_ACCESS_KEY` in GitHub Actions. The staging credentials need read
access; production credentials need read/write access to the existing bucket.

The workflow installs the pinned upstream rclone release after verifying its
SHA-256 digest, then runs
[`rclone copy --immutable --checksum`](https://rclone.org/commands/rclone_copy/)
with separate credentials for each bucket. New objects are copied and existing
production objects are preserved. A detected content mismatch at an existing
key stops the release. Publish changed media under a new versioned key so
existing attempts can still use the original object.

#### Coolify Configuration

Configure Coolify to pull the prebuilt GHCR image (`:staging` for staging,
`:latest` for production), with container port `80`. Set the corresponding
GitHub environment secrets:

- **staging:** `COOLIFY_WEBHOOK_URL_STAGING`, `COOLIFY_API_TOKEN_STAGING`.
- **production:** `COOLIFY_WEBHOOK_URL_PROD`, `COOLIFY_API_TOKEN_PROD`.

The token needs deploy permission. GitHub Actions records `Deployment requested`
only after an HTTP 2xx response. Before promoting to production, confirm that
the matching Staging deployment succeeded in Coolify and compare the running
image digest with the scanned image reference in the GitHub Actions job summary.
Then smoke-test `/health` and the learner sign-in flow on that deployment and
record the result in the release PR.

Attach PostgreSQL 18 in Coolify and set `DATABASE_URL` plus `APP_ENV=staging` or
`production`. The container applies migrations and proxies the Go API through
Nginx. Its `/health` endpoint checks API process liveness. For a local frontend-only
preview, use no `DATABASE_URL`.

### Spec Kit on macOS, Linux, and Windows

See the [source setup guide](src/README.md) for detailed Spec Kit and skill usage across operating systems.

- **macOS / Linux**: Run Bash scripts in `src/.specify/scripts/bash/` from `src/` (or from root with `SPECIFY_INIT_DIR=src`).
- **Windows**: Run PowerShell scripts in `src/.specify/scripts/powershell/` from `src/`.
- **Script Tests**: From `src/`, run `SPECKIT_TEST_BASH=/bin/bash python3 .specify/tests/test_bash_scripts.py`.

## Governance & Documentation

- [Team Contract](docs/management/markdown/Team_Contract.md) — Working principles, sprint cadence, DoD, decision making, and grading criteria.
- [Contributing Guidelines](CONTRIBUTING.md) — Git workflow, Conventional Commits, naming conventions, Evidence Gate, and review procedures.
- [Pull Request Template](.github/PULL_REQUEST_TEMPLATE.md) — PR checklist and DoD verification.
- [Development Tools and Process Setup](docs/management/markdown/Development_Tools_and_Process_Setup.md) — Communication, Jira setup, CI/CD, and hosting infrastructure.
