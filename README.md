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
   - Locked technology versions: [requirements.txt](requirements.txt) (Go `1.27` / `go1.27.3`, Node `24.22.x`, TypeScript `6.0.3` strict, React `19.3.1`, Vite `8.3.6`, Phaser `4.2.1`, PostgreSQL)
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
├── docker/                      # Container entrypoint (auto-migrate + Go API + Nginx)
├── Dockerfile                   # Multi-stage build (Node 24 + Go 1.27 -> Nginx port 80)
├── docker-compose.yml           # Local full-stack container preview (web + PostgreSQL 18)
├── .dockerignore                # Excludes Spec Kit, docs, secrets & build clutter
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

Pull Requests targeting `staging` or `main` run verification and a Docker dry-run build. Merges into `staging` or `main` trigger full deployment in `.github/workflows/deploy.yml`:

1. **Verify**: Runs Go backend (`vet`, `test -race`, `build`) and `src/client` (`typecheck`, `test`, `build`) before packaging.
2. **Build & Push**: Builds the multi-stage `Dockerfile` (packaging the built `src/client` React + Vite + Phaser 4 SPA, `littlebird-api`, and `littlebird-migrate`; excluding root placeholder `index.html`, `src/.specify/`, `src/.agents/`, `src/specs/`, and `.env`) and pushes `ghcr.io/<owner>/<repo>:staging` (or `:latest` on `main`) plus a commit-SHA tag.
3. **Trigger Coolify & Smoke Test**: Calls the environment's `COOLIFY_WEBHOOK_URL` secret so Coolify pulls and deploys the prebuilt image on exposed port `80`, then verifies both `/health` and the live Little Bird HTML page (e.g., `https://staging-littlebird.shel.id.vn`).
4. **Database in Coolify**: Attach a PostgreSQL 18 database and configure `DATABASE_URL` (plus `APP_ENV=staging` or `production`) in Coolify's environment variables so the container automatically runs migrations and proxies `/api/*` to the Go backend. Without `DATABASE_URL`, the container still serves the built client UI cleanly in static preview mode.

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
