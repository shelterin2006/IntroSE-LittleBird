# Implementation Plan: Minimal NEXUS Tower Progression (TASK-80)

**Branch**: `feat/nexus-tower-progression` *(to be created from latest `staging` before implementation; 1 commit per completed task)* | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `src/specs/010-nexus-tower-progression/spec.md` (Jira: [TASK-80](https://nguyendiepthan.atlassian.net/browse/TASK-80))

## Summary

Deliver a minimal, non-over-engineered **NEXUS Tower** progression flow (**3 milestone floors: Floor 1 = Lv 1, Floor 2 = Lv 3, Floor 3 = Lv 5**) that transitions learners cleanly from the post-scan/dialogue screen (`/learn/diagnosis`) and World Map (`/learn/map`) into `/learn/tower`. Reuse the exact shared `levelForEXP` (`attempts.LevelForExperience`) rule from `world.Store`, existing `lesson_attempts` persistence, and existing `AttemptStudy` exam delivery with **zero new database migrations** and **zero new dependencies**. Every completed task in `tasks.md` will be committed individually (`1 commit per task`) on `feat/nexus-tower-progression`.

## Technical Context

**Language/Version**: Go `1.27` (`go1.27.3` per `requirements.txt`), TypeScript `6.0.3` (`strict: true`), React `19.3.1`, Vite `8.3.6`.

**Primary Dependencies**: Existing `chi/v5`, `pgx/v5`, `littlebird/server/modules/world`, `littlebird/server/modules/lessons/attempts`, React Router, Vitest, React Testing Library. Zero new dependencies.

**Storage**: Existing PostgreSQL tables (`lesson_exp_awards`, `lessons`, `fg04_lesson_manifests`, `lesson_attempts`). Zero new migrations.

**Testing**: Go `go test` (`src/server/modules/world/tower_test.go`), Vitest + React Testing Library (`src/client/features/tower/TowerPage.test.tsx`, `DiagnosisPage.test.tsx`, `WorldMap.test.tsx`), plus manual verification checklist in `docs/test/TASK-80-nexus-tower-progression.md` (+ `.pdf`).

**Target Platform**: Linux server (Go API) + Desktop web browser (`1280×800` down to `1024px`).

**Project Type**: Full-stack web application (Go backend + React/Vite frontend).

**Performance Goals**: Reuses single-transaction read-only snapshot (`RepeatableRead`) matching `world.Store.Maps`; proposed targets per Constitution (<500 ms API, <1 s in-app page navigation).

**Constraints**: Must use the exact same level/EXP rule as world map unlocks (`attempts.LevelForExperience`); authoritative backend lock enforcement (`403 FLOOR_LOCKED`); no over-engineering; 1 Git commit per completed task.

**Scale/Scope**: 3 milestone Tower floors (`Lv 1 / Lv 3 / Lv 5`), 2 backend endpoints (`GET /api/v1/world/tower`, `POST /api/v1/world/tower/floors/{floor}/start`), 1 minimal frontend route (`/learn/tower`), and transition links from `DiagnosisPage` and `WorldMap`.

## Constitution Check

*Evaluated pre-design (before Phase 0) and re-verified post-design (after Phase 1).*

| Gate | Status | Evidence & Notes |
| --- | --- | --- |
| 1. Scope and ownership | **Satisfied** | Linked to [TASK-80](https://nguyendiepthan.atlassian.net/browse/TASK-80), assigned to Huỳnh Thanh Phúc (`htphuc2413`), reported by Diệp Thân Nguyễn. Maps to FG10 + FG03 + FG05. Thresholds locked (`Lv 1 / Lv 3 / Lv 5`). |
| 2. Technical decisions | **Satisfied** | Follows `requirements.txt` (`go = 1.27`, React `19.3.1`, TS `6.0.3` strict). Zero new dependencies or migrations. |
| 3. Structure and documentation | **Satisfied** | Backend under `src/server/modules/world/`; frontend under `src/client/features/tower/`, `diagnostic/`, `world/`; manual test evidence in `docs/test/TASK-80-nexus-tower-progression.md` (+ `.pdf` with attribution headers). |
| 4. Validation | **Satisfied** | Every business rule mapped to deterministic companion unit tests: `src/server/modules/world/tower_test.go` (level thresholds, floor status derivation, best-score retention, `403 FLOOR_LOCKED`, idempotent resume, invalid floor) and `src/client/features/tower/TowerPage.test.tsx` + `DiagnosisPage.test.tsx` + `WorldMap.test.tsx`. |
| 5. Security and AI accountability | **Satisfied** | Learner auth + server-side `learner.level >= requiredLevel` enforcement; cross-learner isolation via owner-scoped queries; pre-submission answer-key redaction & restricted Birdie mode preserved via existing `AttemptStudy`; zero secrets in tracked files. |
| 6. Delivery and review | **Satisfied (execution pending)** | Dedicated branch `feat/nexus-tower-progression` from `staging`; **1 commit per completed task** (Conventional Commits); PR into `staging` using PR template. |
| 7. Product quality | **Satisfied** | Keyboard-accessible buttons/links, visible focus, non-color state indicators (`Locked · Requires Lv X`, `Available`, `In Progress`, `Cleared`), internal-result framing (no guaranteed TOEIC score). |

**Post-Design Re-Check**: All 7 Constitution Check gates remain **Satisfied** after Phase 1. Zero unresolved policy conflicts or complexity violations.

## Project Structure

### Documentation (this feature)

```text
src/specs/010-nexus-tower-progression/
├── spec.md                       # Feature specification (TASK-80, Option A locked)
├── plan.md                       # This file (/speckit-plan output)
├── research.md                   # Phase 0 design decisions
├── data-model.md                 # Phase 1 read model & state machine
├── quickstart.md                 # Phase 1 validation guide
├── checklists/
│   └── requirements.md           # Spec quality checklist (16/16 pass)
├── contracts/
│   └── tower-api.md              # Tower HTTP API contract
└── tasks.md                      # Phase 2 output (/speckit-tasks)
```

### Source Code (repository root)

```text
src/server/
├── modules/world/
│   ├── tower.go                  # Floor schedule (Lv 1/3/5), state derivation, Store.Tower & StartFloor
│   ├── tower_test.go             # Companion unit + HTTP handler tests
│   └── handler.go                # Register GET /world/tower & POST /world/tower/floors/{floor}/start
└── cmd/api/
    └── main.go                   # Pass attempt starter to world.RegisterRoutes (if not already wired)

src/client/
├── app.tsx                       # Register /learn/tower route
├── styles.css                    # Minimal Tower floor card styles
└── features/
    ├── tower/
    │   ├── tower-api.ts          # readTower() & startTowerFloor()
    │   ├── TowerPage.tsx         # Minimal 3-floor climb UI (status, lock, Start/Continue/Review/Replay)
    │   └── TowerPage.test.tsx    # Companion frontend unit tests
    ├── diagnostic/
    │   ├── DiagnosisPage.tsx     # Post-scan "Enter NEXUS Tower" transition CTA
    │   └── DiagnosisPage.test.tsx
    └── world/
        ├── WorldMap.tsx          # "Enter NEXUS Tower" CTA on NEXUS Tower card
        └── WorldMap.test.tsx

docs/test/
├── TASK-80-nexus-tower-progression.md   # Manual test cases & verification evidence
└── TASK-80-nexus-tower-progression.pdf  # Course submission PDF export
```

**Structure Decision**: Keep Tower backend logic inside `src/server/modules/world/` to share `levelForEXP` and `Store` directly with zero extra module boilerplate; place minimal UI in `src/client/features/tower/` and wire 1-click transitions from `DiagnosisPage` and `WorldMap`.

## Complexity Tracking

No Constitution violations or complexity exceptions are required.
