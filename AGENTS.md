# AGENTS.md — IntroSE-LittleBird

## 1. Spec Kit Location (Course Rubric — DO NOT MOVE)
- All Spec Kit artifacts MUST remain inside `src/`:
  - Config, scripts, templates, constitution: `src/.specify/`
  - Skills: `src/.agents/skills/`
  - Generated feature specs: `src/specs/<NNN>-<slug>/`
- Whenever any skill (`SKILL.md`) references `.specify/...` or `specs/...`, resolve it to `src/.specify/...` and `src/specs/...`.
- When running Spec Kit scripts from the repo root, always set `SPECIFY_INIT_DIR=src` (or `cd src` first):
  - macOS/Linux (Bash): `SPECIFY_INIT_DIR=src bash src/.specify/scripts/bash/<script>.sh ...`
  - Windows (PowerShell): `$env:SPECIFY_INIT_DIR="src"; pwsh src/.specify/scripts/powershell/<script>.ps1 ...`

## 2. Full-Repository Working Scope
- Even though Spec Kit artifacts live in `src/`, **planning and implementation apply to the ENTIRE repository**.
- Read context from repo root: `requirements.txt`, `docs/**`, `.github/**`, `Dockerfile`, `docker-compose.yml`, `src/.specify/memory/constitution.md`.
- Tasks and implementation MAY create or modify files outside `src/` (e.g. `.github/workflows/`, `Dockerfile`, `.dockerignore`, `docker-compose.yml`, `docs/`, root configs) as well as inside `src/client/`, `src/frontend/`, `src/server/`, and `src/database/`.

## 3. Tech Stack & Constraints
- Follow `requirements.txt`, `src/.specify/memory/constitution.md`, and `docs/analysis-and-design/decisions/frontend-tech-stack.md`.
- Stack: React + Vite + TypeScript (strict) + Phaser 4 + Go + PostgreSQL. Do NOT add Next.js or Tailwind.

## 4. Git Rules (Overrides Spec Kit Defaults)
- Do NOT auto-create `[###-feature-name]` branches from `main`.
- Always create task branches from `staging` using `<type>/<short-description>` (`feat/`, `fix/`, `docs/`, `refactor/`, `test/`, `chore/`, `ci/`) and open PRs into `staging`.

## 5. Hygiene Rules
- Only add `Performed by: | Reviewed by: | Edited by:` headers to course docs in `docs/`.
- NEVER edit or add attribution headers to `src/.agents/skills/**`, `src/.specify/templates/**`, or code files.
