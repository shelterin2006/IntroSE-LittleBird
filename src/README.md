# Spec Kit and Matt Pocock Skills
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

This guide covers setup and everyday use on Linux, Windows, and macOS.
The Spec Kit project root is this directory, `src/`; the Git repository root is
one level above it. Unless stated otherwise, run terminal commands from `src/`.

## 1. What Is Already Installed
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

Cloning this repository provides the shared project files. You do not need to
reinitialize Spec Kit or reinstall skills to use those checked-in files.

| Path relative to `src/` | Purpose |
| --- | --- |
| `.specify/memory/constitution.md` | Mandatory project rules and review gates |
| `.specify/templates/` | Specification, plan, task, checklist, and constitution templates |
| `.specify/scripts/bash/` | Six Bash scripts for Linux and macOS |
| `.specify/scripts/powershell/` | Six PowerShell equivalents for Windows |
| `.specify/integration.json` | Saved Antigravity integration, key `agy`, with hyphenated commands |
| `.specify/init-options.json` | Spec Kit 1.3.0 installation settings and sequential feature numbering |
| `.agents/skills/speckit-*/` | Nine Spec Kit skills |
| `.agents/skills/` | Also contains 38 Matt Pocock skills, including setup and supporting resources |
| `skills-lock.json` | Upstream source paths and hashes for the Matt Pocock skills |
| `.specify/tests/test_bash_scripts.py` | Isolated behavioral tests for the Bash scripts |

The saved installation preference is `ps`, but both script families are present.
Choose the commands for your operating system below. Changing this preference or
running initialization again is unnecessary when moving between machines.

Read the [Constitution](.specify/memory/constitution.md) and
[contribution guidelines](../CONTRIBUTING.md) before starting work. Create task
branches from `staging`, open task PRs into `staging`, and record AI assistance in
the repository's [AI log](../AI-LOG.md).

## 2. Prerequisites and CLI Setup
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

| Tool | When it is needed |
| --- | --- |
| Git | Clone the repository and follow the team's branch workflow |
| A compatible AI coding agent | Load and execute the installed skills |
| Bash 3.2 or newer | Run `.sh` scripts on Linux/macOS; invoke `bash` even from zsh |
| PowerShell | Run `.ps1` scripts on Windows; PowerShell 7 is recommended |
| Python 3.11+ and uv | Install and manage the Spec Kit CLI |
| Node.js 22.20+ with npm/npx | Use the current skills installer; unnecessary for using existing skill files |
| Python 3 with PyYAML | Optional preset template composition and its tests |
| jq | Optional; Bash scripts include JSON output fallbacks |

Install Git, Python, Node.js, and your AI agent using their official installers or
your operating system's package manager. The uv commands below follow the
[Spec Kit installation guide](https://github.com/github/spec-kit/blob/v1.3.0/docs/install/uv.md).

### Linux and macOS
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

If uv is not installed:

```bash
curl -LsSf https://astral.sh/uv/install.sh | sh
```

Reopen the terminal or follow the installer's PATH instructions, then install the
same CLI version used by this repository:

```bash
uv --version
uv tool install 'specify-cli==1.3.0'
specify --version
```

For skills installation commands, verify Node.js and npm:

```bash
node --version
npm --version
```

### Windows
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

Use a PowerShell terminal. If uv is not installed and WinGet is available:

```powershell
winget install --id astral-sh.uv --exact
```

The script examples use PowerShell 7's `pwsh` executable. If it is missing, follow
the [official PowerShell installation guide](https://learn.microsoft.com/powershell/scripting/install/install-powershell-on-windows)
or install it with WinGet:

```powershell
winget install --id Microsoft.PowerShell --exact
```

Reopen the terminal, then run:

```powershell
uv --version
pwsh --version
uv tool install 'specify-cli==1.3.0'
specify --version
node --version
npm.cmd --version
```

Use `npm.cmd` and `npx.cmd` in Windows examples to avoid invoking the npm
PowerShell wrappers when the execution policy blocks them. This does not change
the execution policy for the project's `.ps1` scripts.

## 3. Open the Existing Project
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

The following Git commands work in Bash and PowerShell:

```text
git clone https://github.com/shelterin2006/IntroSE-LittleBird.git
cd IntroSE-LittleBird
git switch staging
git pull --ff-only origin staging
git switch -c feat/your-task-name
cd src
```

Replace `feat/your-task-name` with the branch for your assigned Jira task. If you
already cloned the project and have an active task branch, continue on that branch.

Open `src/` as the AI agent's workspace so it can discover `.agents/skills/` and
`.specify/`. Keep the parent repository available for `docs/`, `CONTRIBUTING.md`,
and `AI-LOG.md`; their paths relative to this workspace begin with `../`.

The checked-in integration is Antigravity. Its Spec Kit 1.3.0 skills layout
requires Antigravity CLI 1.0.0+ or IDE 2.0.0+, as documented in the
[Antigravity integration guide](https://github.com/github/spec-kit/blob/v1.3.0/docs/integrations/agy.md).
For another agent, check whether it discovers `.agents/skills/` or needs its own
integration configuration. Do not assume all agents use the same invocation syntax.

Validate the bundled template resolver without creating a feature:

```bash
# Linux or macOS, from src/
bash .specify/scripts/bash/resolve-template.sh spec-template --json
```

```powershell
# Windows, from src/
pwsh -NoProfile -File ./.specify/scripts/powershell/resolve-template.ps1 spec-template -Json
```

Both commands should return JSON containing `TEMPLATE_NAME` and `TEMPLATE_CONTENT`.

## 4. Spec Kit Workflow in the AI Agent
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

Enter these commands in the agent's chat, not in the terminal. The examples use
the current Antigravity integration's hyphenated skill names.

| Step | Chat command | Expected result |
| --- | --- | --- |
| Specify | `/speckit-specify Describe the assigned feature and acceptance criteria` | Create and populate `specs/NNN-feature/spec.md` |
| Clarify | `/speckit-clarify` | Resolve important ambiguities in the specification |
| Plan | `/speckit-plan Describe approved technical constraints` | Produce `plan.md` and relevant design artifacts |
| Checklist | `/speckit-checklist` | Generate a requirements-quality checklist when useful |
| Tasks | `/speckit-tasks` | Write an ordered implementation task list in `tasks.md` |
| Analyze | `/speckit-analyze` | Check consistency across the specification, plan, and tasks |
| Implement | `/speckit-implement` | Implement approved tasks and perform applicable validation |
| Converge | `/speckit-converge` | Compare the implementation with approved artifacts and append unfinished work to `tasks.md` |
| Constitution maintenance | `/speckit-constitution` | Propose Constitution changes only when explicitly requested |

Review the specification before planning and the plan before implementation.
After convergence identifies missing work, implement the approved follow-up tasks.
Give the agent the Jira task, owner, acceptance criteria, relevant documents, and
approved technical decisions. The Constitution applies throughout the workflow.

The agent reads the selected `SKILL.md` and uses the operating system's scripts.
If the agent has a skill picker instead of slash commands, select the same skill
name. If discovery fails, ask it to read the relevant file explicitly, for example
`.agents/skills/speckit-plan/SKILL.md`.

## 5. Run the Spec Kit Scripts Manually
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

Scripts prepare files and return paths or template content. They do not replace
the agent's work of writing a specification, implementation plan, or task list.

### Linux and macOS Commands
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

From `src/`, preview feature creation without writing files:

```bash
bash .specify/scripts/bash/create-new-feature.sh --json --dry-run --short-name user-auth 'Add user authentication'
```

When ready to create the feature:

```bash
bash .specify/scripts/bash/create-new-feature.sh --json --short-name user-auth 'Add user authentication'
bash .specify/scripts/bash/setup-plan.sh --json
```

Populate the generated `spec.md` and `plan.md`, then inspect task inputs:

```bash
bash .specify/scripts/bash/setup-tasks.sh --json
bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec
```

After writing `tasks.md`, check implementation prerequisites:

```bash
bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec --require-tasks --include-tasks
```

### Windows Commands
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

From `src/`, preview feature creation without writing files:

```powershell
pwsh -NoProfile -File ./.specify/scripts/powershell/create-new-feature.ps1 -Json -DryRun -ShortName user-auth 'Add user authentication'
```

When ready to create the feature:

```powershell
pwsh -NoProfile -File ./.specify/scripts/powershell/create-new-feature.ps1 -Json -ShortName user-auth 'Add user authentication'
pwsh -NoProfile -File ./.specify/scripts/powershell/setup-plan.ps1 -Json
```

Populate `spec.md` and `plan.md`, then inspect task inputs:

```powershell
pwsh -NoProfile -File ./.specify/scripts/powershell/setup-tasks.ps1 -Json
pwsh -NoProfile -File ./.specify/scripts/powershell/check-prerequisites.ps1 -Json -RequireSpec
```

After writing `tasks.md`, check implementation prerequisites:

```powershell
pwsh -NoProfile -File ./.specify/scripts/powershell/check-prerequisites.ps1 -Json -RequireSpec -RequireTasks -IncludeTasks
```

### Script Behavior and Feature State
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

- `create-new-feature` creates a numbered specification directory and persists its
  path in `.specify/feature.json`. It does not create or switch Git branches;
  `BRANCH_NAME` in its output is the generated feature identifier.
- `setup-plan` copies the active plan template when `plan.md` is absent. It keeps
  an existing plan and fails if a required new plan template is missing or empty.
- `setup-tasks` returns `TASKS_TEMPLATE_CONTENT` and available documents. It does
  not create `tasks.md`; write the task list before using `--require-tasks`.
- `resolve-template` supports project overrides, presets, extensions, and core
  templates. `common.sh` and `common.ps1` are shared helpers sourced by the entry points.
- Each entry point supports `--help` in Bash or `-Help` in PowerShell.
- `.specify/feature.json` is ignored machine-local state. Commit the feature
  specifications and plans that belong to the task, rather than this pointer file.

To return to an existing feature, override the directory explicitly. Replace the
example with your actual feature directory:

```bash
export SPECIFY_FEATURE_DIRECTORY='specs/001-user-auth'
bash .specify/scripts/bash/check-prerequisites.sh --json --paths-only
```

```powershell
$env:SPECIFY_FEATURE_DIRECTORY = 'specs/001-user-auth'
pwsh -NoProfile -File ./.specify/scripts/powershell/check-prerequisites.ps1 -Json -PathsOnly
```

Paths-only mode does not validate file existence or rewrite the saved pointer.
For other script calls, `SPECIFY_FEATURE_NO_PERSIST=1` prevents pointer writes.
`SPECIFY_INIT_DIR` can select another project root containing `.specify/`.

## 6. Set Up and Use Matt Pocock Skills
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

The 38 checked-in Matt Pocock skills are already available under `.agents/skills/`.
They provide workflows for design, debugging, implementation, testing, and review.
They complement Spec Kit; keep the approved Spec Kit artifacts and Constitution as
the project requirements when using them.

Ask the agent to use [setup-matt-pocock-skills](.agents/skills/setup-matt-pocock-skills/SKILL.md)
when establishing the team's shared skills configuration. A suitable chat prompt is:

```text
Use setup-matt-pocock-skills to inspect this repository and propose its configuration.
The Git repository root is the parent of this src workspace. Our task tracker is Jira.
Keep project documents in the existing repository-level docs structure and architecture
decisions in docs/analysis-and-design/. Preserve the Constitution and contribution rules.
Show the proposed tracker, triage, domain-document, and agent-instruction changes for review.
```

This is a prompt-driven setup skill, not a shell installer. It configures the
issue-tracker description, triage vocabulary, domain-document conventions, and
agent instructions. The shared configuration has not been generated merely by
installing the skill files. Run setup for the repository when those decisions are
needed; a teammate cloning the agreed configuration does not need to repeat it.

| Skill | Example request in the agent's chat |
| --- | --- |
| `grill-with-docs` | Use grill-with-docs to clarify this feature before planning. |
| `domain-modeling` | Use domain-modeling to agree on terms for lessons, quests, and assessments. |
| `codebase-design` | Use codebase-design to evaluate the module boundaries in this approved plan. |
| `tdd` | Use tdd to implement the approved task through agreed public interfaces. |
| `diagnosing-bugs` | Use diagnosing-bugs to reproduce and investigate this Jira issue. |
| `code-review` | Use code-review to review the current diff against the specification. |

Invoke the exact name through the agent's skill picker or supported chat syntax.
Matt Pocock's `implement` and `implement-spec` are separate from Spec Kit's
`speckit-implement`; specify which workflow you intend to use. Some skills are
designed for explicit invocation and include their own review or confirmation steps.

## 7. Optional Installation, Recovery, and Updates
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

Use this section when adding the setup to a new project, repairing missing files,
or deliberately updating shared tooling. For a normal clone, use the existing
files. Work on a task branch and review generated diffs before committing them.

### Initialize a New Spec Kit Project
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

These examples create a separate project; they are not required in this repository:

```bash
# Linux or macOS, from a directory outside this repository
specify init my-new-project --integration agy --script sh
```

```powershell
# Windows, from a directory outside this repository
specify init my-new-project --integration agy --script ps
```

The `agy` integration installs skills by default in Spec Kit 1.3.0. To intentionally
reinitialize an existing project, run `specify init --here --integration agy` with
the appropriate `--script` value from that project's root. In this repository that
directory is `src/`. Reinitialization can regenerate scripts, templates, and skills;
review the prompts and resulting diff, including local platform-command changes.

### Install or Add Matt Pocock Skills
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

Run from the intended project root. `--agent universal` targets the shared
`.agents/skills/` directory; `--copy` uses real files across operating systems.

```bash
# Linux or macOS
npx skills@latest add mattpocock/skills --list
npx skills@latest add mattpocock/skills --skill '*' --agent universal --copy
```

```powershell
# Windows
npx.cmd skills@latest add mattpocock/skills --list
npx.cmd skills@latest add mattpocock/skills --skill '*' --agent universal --copy
```

For a smaller installation, replace `--skill '*'` with the selected skill names,
including `setup-matt-pocock-skills` when needed. Upstream contents can change;
installing all current skills may differ from this repository's 38-skill baseline.
The skills installer uses a different integration name from Spec Kit:
`--agent antigravity` versus Spec Kit's `--integration agy`.

### Inspect and Review Updates
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

```bash
# Linux or macOS
npx skills@latest list
npx skills@latest check
# Run only when intentionally updating the shared skills:
npx skills@latest update
```

```powershell
# Windows
npx.cmd skills@latest list
npx.cmd skills@latest check
# Run only when intentionally updating the shared skills:
npx.cmd skills@latest update
```

The tracked copies contain local Markdown formatting changes. The lock file
records upstream provenance; its hashes do not describe all local edits or pin
an exact reproducible checkout of those edited files. Recover missing local files
from the team's Git history when you need the exact reviewed versions. After an
upstream update, review the skill files and lock-file diff and rerun lint.

## 8. Validation and Troubleshooting
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

The Bash tests use temporary projects and do not create feature state in this
checkout. From `src/`, run on Linux or macOS:

```bash
SPECKIT_TEST_BASH=/bin/bash uv run --python 3.12 --with PyYAML python .specify/tests/test_bash_scripts.py
```

The [Spec Kit Scripts workflow](../.github/workflows/speckit-scripts.yml) runs all
20 behavioral tests on Linux and macOS, including macOS's Bash 3.2. Use the
template resolver and `-DryRun` examples above for a Windows smoke check.

| Symptom | Action |
| --- | --- |
| `specify` or `uv` is not found | Reopen the terminal and check the installer or uv tool PATH instructions. |
| `No such option` during initialization | Check `specify --version` and `specify init --help`; this guide targets 1.3.0. |
| Skills are missing in the agent | Open `src/`, refresh or restart the agent session, and check its skill-discovery support. |
| `.specify` or a script is not found | Check the current directory; paths in this guide are relative to `src/`. |
| `Feature directory not found` | Create a feature or set `SPECIFY_FEATURE_DIRECTORY` to an existing one. |
| `plan.md` is absent or empty | Run plan setup, then populate the approved plan before checking task prerequisites. |
| `tasks.md` is absent | Generate and write the task list; task setup only returns its template. |
| PowerShell blocks `.ps1` scripts | Inspect `Get-ExecutionPolicy -List` and follow your machine's policy; use an allowed PowerShell environment. |
| npm's `.ps1` wrapper is blocked | Use `npm.cmd` or `npx.cmd` for the skills installer. |
| zsh reports Bash syntax errors | Invoke the `.sh` entry point with `bash`, as shown above. |
| Preset composition needs PyYAML | Use a Python 3 environment with PyYAML and set `SPECKIT_PYTHON_EXECUTABLE` to its executable. |

## 9. References
Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

- [Spec Kit 1.3.0 installation](https://github.com/github/spec-kit/blob/v1.3.0/docs/installation.md).
- [Spec Kit Antigravity integration](https://github.com/github/spec-kit/blob/v1.3.0/docs/integrations/agy.md).
- [Matt Pocock skills and setup](https://github.com/mattpocock/skills/blob/main/README.md).
- [Skills CLI commands](https://github.com/vercel-labs/skills/blob/main/docs/commands.md).
- [Skills agent directory conventions](https://github.com/vercel-labs/skills/blob/main/docs/agents.md).
- [Project overview](../README.md), [Constitution](.specify/memory/constitution.md), and
  [contribution guidelines](../CONTRIBUTING.md).
