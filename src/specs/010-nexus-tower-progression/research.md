# Research & Design Decisions: Minimal NEXUS Tower Progression (TASK-80)

**Feature**: [spec.md](spec.md) | **Jira**: [TASK-80](https://nguyendiepthan.atlassian.net/browse/TASK-80) | **Date**: 2026-12-14

## Decision 1: Reuse `world.Store` Level Formula & Zero New Migrations

- **Decision**: Implement Tower progression inside the existing `src/server/modules/world/` package (`tower.go`, `tower_test.go`) reusing `levelForEXP(exp)` (`attempts.LevelForExperience`) and reading persisted progress from existing `lesson_exp_awards`, `lessons`, `fg04_lesson_manifests`, and `lesson_attempts` tables. Zero new database migrations.
- **Rationale**:
  - Guarantees 100% alignment with Dũng's world-map level rule (`src/server/modules/world/store.go:44-47`) — literally the exact same SQL sum and `attempts.LevelForExperience` helper.
  - Reuses existing `lesson_attempts` persistence (`status = 'in_progress' | 'submitted'`, `correct_count`, `total_count`) so active attempts, cleared status, and best internal scores persist across reloads/sessions without new tables or migrations.
  - Avoids over-engineering (explicit TASK-80 constraint: *"không over-engineer"*).
- **Alternatives considered**:
  - Creating a dedicated `tower_floors` / `learner_tower_progress` migration: rejected as unnecessary schema churn for a fixed 3-floor minimal Sprint 5 climb when `lesson_attempts` already tracks per-learner attempts and scores.
  - Evaluating floor locks on the frontend only: rejected because Constitution Core Principle I requires authoritative server-side access enforcement.

## Decision 2: Fixed 3-Floor Schedule (Option A: Lv 1 / Lv 3 / Lv 5)

- **Decision**: Define 3 ordered milestone floors in a single authoritative backend constant table (`towerFloorSpecs`):
  - **Floor 1 (`Entry Drill`)**: `requiredLevel = 1`
  - **Floor 2 (`Mid-Tier Mock`)**: `requiredLevel = 3`
  - **Floor 3 (`Tower Trial`)**: `requiredLevel = 5`
- **Rationale**:
  - Locked by owner decision (`Q1: A`) to resolve TASK-80's explicit requirement (*"chốt ngưỡng cụ thể trước triển khai vì biên bản chỉ nêu ví dụ"*).
  - Deterministically binds each floor to a published graded lesson (`fg04_lesson_manifests` with questions) so all 3 floors are runnable immediately in dev/staging without manual admin wiring.
- **Alternatives considered**:
  - 5-floor or 10-floor schedules: deferred beyond Sprint 5 minimal scope per owner choice.

## Decision 3: Server-Authorized Floor Start & Idempotent Resume

- **Decision**: Expose `GET /api/v1/world/tower` and `POST /api/v1/world/tower/floors/{floor}/start` on the existing learner-authenticated `world` router. `Start` checks `learnerLevel >= floor.RequiredLevel` (returning `403 FLOOR_LOCKED` if denied), resumes any existing `in_progress` attempt for that floor's lesson, or delegates to existing `attempts.Service.StartLesson` to create a new attempt.
- **Rationale**:
  - Prevents locked-floor bypass via crafted URLs/requests (`SC-002`, `SC-005`).
  - Reuses existing `AttemptStudy` UI (`/learn/attempts/:attemptId`) and grading/redaction pipeline (`FR-007`), preserving pre-submission answer-key redaction and restricted Birdie mode.
- **Alternatives considered**:
  - Building a separate Tower exam runner UI: rejected as redundant over-engineering.

## Decision 4: Seamless Post-Scan & Map Entry Transitions

- **Decision**: Add `/learn/tower` (`src/client/features/tower/TowerPage.tsx`) and link directly to it from:
  1. `DiagnosisPage.tsx` (primary CTA `Enter NEXUS Tower` when `result?.status === "submitted"`).
  2. `WorldMap.tsx` (existing `NEXUS Tower` HUD card alongside `Open NEXUS Scan`).
- **Rationale**:
  - Delivers the exact scan/dialogue → Tower transition (`FR-001`, `SC-001`) in 1 click while keeping returning-learner access equally direct from the map.
