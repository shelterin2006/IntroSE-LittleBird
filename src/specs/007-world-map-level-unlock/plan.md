# Implementation Plan: Level-Gated Maps (TASK-47)

**Branch**: `feat/world-map-level-unlock` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `src/specs/007-world-map-level-unlock/spec.md`

## Summary

Use the FG04 level catalog and FG05 committed EXP ledger to unlock **maps**, never zones. Night City is the sole published map and requires Lv1. Persist owner/map unlocks, backfill existing owners from committed EXP, enforce map authorization on world/zone reads and every zone-bound attempt start, and expose a map-scoped world/zone contract. A test-only second map proves level boundaries without shipping an arbitrary second map. Implement rule tests and PostgreSQL-backed HTTP integration tests.

## Technical Context

**Language/Version**: Go 1.27 (toolchain go1.27.3), TypeScript 6.0.3 strict, React 19.3.1, Vite 8.3.6, Phaser 4.2.1; Node 24.22.x (`requirements.txt`).

**Primary Dependencies**: Existing chi HTTP server, pgx/PostgreSQL, FG01 session principal, FG04 level catalog, FG05 EXP award/summary integration and practice-set map/zone placements. Both pending PR branches have been integrated into this task branch locally (merge commit `22267ea`), not into `staging`.

**Storage**: PostgreSQL `game_maps`, `map_locations`, `lesson_placements`, `learner_map_unlocks` with owner/map unique key; FG05 `lesson_exp_awards` for cumulative EXP.

**Testing**: Go unit and HTTP integration tests (`go test ./server/...` from `src/`), PostgreSQL schema-backed tests using existing `DATABASE_URL` test conventions; client tests if UI is modified.

**Target Platform**: Desktop browser and Go API on Linux; responsive client in `src/client/`.

**Project Type**: Existing web application with Go API and React client.

**Performance Goals**: A world read returns a small map list without per-zone queries; record response distribution before adopting a latency gate (constitution proposes authenticated API under 500 ms, not measured).

**Constraints**: No client-only access checks; no invented future-map thresholds; no protected state on missing authorization/storage; maintain independent practice and diagnostic flows. Do not substitute FG04 question level for player level.

**Scale/Scope**: One released map (Night City, seven zones), configurable later maps; two-owner/two-map fixtures for tests. No production second map.

## Constitution Check

Pre-research and post-design:

| Gate | Status | Evidence / action |
| --- | --- | --- |
| Scope and ownership | **Unresolved** | TASK-47 requester summary and two corrections recorded in [spec.md](spec.md); Jira owner/full acceptance not readable. Confirm before PR. |
| Technical decisions | Satisfied locally, **upstream PR gate outstanding** | FG05 EXP ledger and zone placements exist on this branch after integrating dependent PR code; `staging` does not yet contain them. Migrations through 0020 precede TASK-47's 0021. Do not open a standalone PR before dependencies merge or recheck the stacked diff. |
| Structure and documentation | Satisfied for design | Spec Kit files remain under `src/specs/`; implementation paths and contract below. Course docs in `docs/` need attribution and PDF export if changed. |
| Validation | In progress | Companion business-rule, HTTP, and persistent integration tests run against an isolated temporary PostgreSQL instance; complete suite results in [quickstart.md](quickstart.md). Client dependencies are not installed in this worktree, and full task review remains pending. |
| Security and AI | Planned | Principal-scoped reads, default-deny map gate at server and attempt-start boundary, safe errors; no secrets or personal data in artifacts. Record AI work in team's agreed log before PR. |
| Delivery and review | Planned | Branch created from `staging`; PR into `staging` with independent review and staging verification; no approval claimed. |
| Product quality | Planned | All zones open inside an unlocked map, locked direct links denied, unknown map isolated, error and boundary tests; no asserted measured latency. |

**Gate decision**: Local development proceeded with both dependent PR branches integrated into this task branch. A PR/release remains gated on their independent review/merge to `staging`, TASK-47 owner confirmation, verification of map-specific lesson placement for future maps, and completed task acceptance. Rebase/reconcile migrations if upstream changes before review.

## Project Structure

### Documentation (this feature)

```text
src/specs/007-world-map-level-unlock/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/world-zone.md
└── tasks.md
```

### Source Code (repository root)

```text
src/database/migrations/             # map/unlock schema, after map/zone binding decision
src/server/modules/world/            # map policy, HTTP projection and companion tests
src/server/modules/lessons/attempts/ # start authorization; retain diagnostic behavior
src/server/modules/lessons/persistence/postgres/
src/server/cmd/api/                  # registration and PostgreSQL HTTP integration tests
src/client/features/world/           # world-state consumer, existing sector presentation
docs/test/                            # manual acceptance evidence, if executed
```

**Structure Decision**: Integrate with existing Go module and React client; avoid standalone service or speculative map engine.

## Complexity Tracking

No policy exceptions authorized. Missing FG05 ledger and map/zone bindings are **blockers**, not accepted deviations.
