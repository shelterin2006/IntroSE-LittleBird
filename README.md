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

## Project Guidelines & Team Documents

All team members must adhere to our standardized workflows and agreements:
- [Contributing Guidelines & Git Workflow](CONTRIBUTING.md)
- [Team Contract & Working Agreement](docs/management/markdown/Team_Contract.md)
- [Pull Request Template](.github/PULL_REQUEST_TEMPLATE.md)
- [Development Tools and Process Setup](docs/management/markdown/Development_Tools_and_Process_Setup.md)

---

## 4. Repository and Folder Structure

In strict compliance with the **Group Formation Contract (Section 5)**:

```text
├── .github/
│   ├── workflows/             # Automated CI/CD workflows
│   └── PULL_REQUEST_TEMPLATE.md # Pull request template
├── docs/                      # Project documentation
│   ├── management/            # Team contract, weekly plans, meeting minutes
│   ├── requirements/          # Requirements specification (SRS, Use cases)
│   ├── analysis-and-design/   # Architecture design, ERD, Class diagrams
│   └── test/                  # Test plan, Test cases, Test report
├── src/                       # Application source code
├── .env.example               # Environment variables template (contains no secrets)
├── .gitignore                 # List of files ignored by Git
├── CONTRIBUTING.md            # Team conventions & Git workflow
└── README.md                  # Project overview and documentation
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
3. Run the static preview:
   ```bash
   python3 -m http.server 8080
   ```
   Open `http://localhost:8080` in your browser.

### Spec Kit on macOS and Linux
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

See the [source setup guide](src/README.md) for Spec Kit and Matt Pocock skills
installation and usage on Linux, Windows, and macOS.

The Spec Kit project root is `src/`. Bash equivalents of all six PowerShell scripts
are available in `src/.specify/scripts/bash/`, using the matching
[Spec Kit 1.3.0 scripts](https://github.com/github/spec-kit/tree/v1.3.0/scripts/bash).
Run them with Bash, including from macOS's default zsh terminal:

```bash
cd src
bash .specify/scripts/bash/create-new-feature.sh --json --short-name user-auth 'Add user authentication'
bash .specify/scripts/bash/setup-plan.sh --json
```

Populate the generated `spec.md` and `plan.md`, then inspect the task template and
prerequisites:

```bash
bash .specify/scripts/bash/setup-tasks.sh --json
bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec
bash .specify/scripts/bash/resolve-template.sh spec-template --json
```

`setup-tasks.sh` returns template content; write the task list to `tasks.md` before
using `check-prerequisites.sh --require-tasks`. `common.sh` supplies shared helpers
and is sourced by the other scripts. Each entry point supports `--help`.

Use Bash 3.2 or newer and standard Unix command-line tools. Install Python 3 for
Unicode feature names; Python 3 with PyYAML is required when using preset YAML
manifests for template composition. `jq` is optional. The regular bundled templates
work without these optional tools.

The scripts share `.specify/feature.json` with PowerShell. `--dry-run` on feature
creation and `--paths-only` on prerequisite checks do not write feature state.
To run from the repository root, use `SPECIFY_INIT_DIR=src` and the full script path:

```bash
SPECIFY_INIT_DIR=src bash src/.specify/scripts/bash/check-prerequisites.sh --json --paths-only
```

Feature creation creates specification files; it does not create or switch Git
branches. Follow the task branch workflow in `CONTRIBUTING.md`. Windows users can
continue using the scripts in `src/.specify/scripts/powershell/`; Spec Kit skills
now show both command variants.

From `src/`, run `SPECKIT_TEST_BASH=/bin/bash python3 .specify/tests/test_bash_scripts.py`
to exercise the scripts in temporary projects. The Spec Kit Scripts workflow runs
these checks on macOS and Linux, including template composition with PyYAML installed.

## Governance & Documentation

- [Team Contract](docs/management/markdown/Team_Contract.md) – Working principles, sprint cadence, DoD, decision making, and grading criteria.
- [Contributing Guidelines](CONTRIBUTING.md) – GitHub Flow, Conventional Commits, coding conventions, and review procedures.
- [Pull Request Template](.github/PULL_REQUEST_TEMPLATE.md) – PR checklist and DoD verification.
- [Development Tools and Process Setup](docs/management/markdown/Development_Tools_and_Process_Setup.md) – Communication, Jira setup, CI/CD, and VPS infrastructure.
