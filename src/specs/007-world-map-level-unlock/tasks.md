---
description: "TASK-47 implementation tasks"
---

# Tasks: Level-Gated Maps (TASK-47)

**Input**: `src/specs/007-world-map-level-unlock/{spec,plan,research,data-model,quickstart}.md` and `contracts/world-zone.md`.

**Prerequisites**: Reviewed FG05 committed EXP/level and a trusted map→zone→lesson placement; see blocked foundation tasks. Tests are mandatory under the constitution and feature spec.

## Phase 1: Setup

- [X] T001 Verify `src/` baseline via `go test ./server/...` and record the passed result in `src/specs/007-world-map-level-unlock/plan.md`.
- [ ] T002 Confirm TASK-47 owner, complete Jira acceptance and map-unlock correction policy with team; record decisions in `src/specs/007-world-map-level-unlock/research.md`.

## Phase 2: Foundational (blocks implementation)

- [X] T003 Integrate FG05 committed EXP/level, award transaction and ledger locally from its dependent branch into `src/server/modules/lessons/progress/progress.go`, `src/server/modules/lessons/persistence/postgres/` and `src/database/migrations/`; verify `go test ./server/...` (upstream PR review/merge pending).
- [X] T004 Integrate trusted published map→zone→lesson binding locally from the zone-practice branch into `src/database/migrations/` and `src/server/modules/lessons/persistence/postgres/`; direct placed lessons use server-owned associations. Existing unplaced generic FG04 lessons remain globally available; policy for new unplaced map lessons requires review.
- [X] T005 Define the published Night City map (stable ID, Lv1, published) and seven zone identities in `src/database/migrations/0021_world_map_unlocks.up.sql` with required level constrained to 1–10; no released future-map threshold.

**Checkpoint**: Do not start map/lesson authorization implementation until T003–T005 pass security and compatibility review.

## Phase 3: User Story 1 — All zones within an open map (P1, MVP)

**Independent Test**: New learner with 0 EXP can list Night City and enter every published Part 1–7 zone, including Part 7, and start its published lesson; unavailable content remains unavailable.

- [X] T006 [US1] Write failing canonical level tests for 0/200/500/1000/1700/2500/3500/4700/6000/7500 and invalid levels in `src/server/modules/world/policy_test.go`; Night City Part 7 is open at Lv1.
- [X] T007 [US1] Implement map/zone policy and persisted projection in `src/server/modules/world/policy.go` and `src/server/modules/world/store.go`; no zone required-level field.
- [X] T008 [US1] Write failing authenticated contract tests for `GET /api/v1/world/maps` and zone reads in `src/server/modules/world/http_test.go` and `src/server/cmd/api/world_access_test.go`.
- [X] T009 [US1] Add learner-only world/zone routes with safe error mapping in `src/server/modules/world/http.go`, registered in `src/server/cmd/api/main.go`.
- [X] T010 [US1] Add PostgreSQL-backed Night City seven-zone visibility at 0 EXP in `src/server/modules/lessons/persistence/postgres/world_test.go` and a placed Part 7 lesson-start on an open Lv1 test map in `src/server/cmd/api/world_access_test.go`; neither is gated by TOEIC Part.
- [X] T011 [US1] Wire server-owned placement, publication, map gating and content checks into `src/server/modules/lessons/attempts/service.go`, `src/server/modules/lessons/delivery/content_adapter.go`, `src/server/modules/lessons/persistence/authorized_lesson.go`, and `src/server/modules/lessons/persistence/practice_placements.go`; sample diagnostics authorize each selected source.
- [X] T012 [US1] Update `src/client/features/world/` to read server-owned maps and zones, show locked map metadata, and derive zone gig counts from eligible practice lists rather than unrelated generic lessons; verify via `WorldMap.test.tsx`. Only Night City has a navigable scene in this release.

## Phase 4: User Story 2 — Earn and retain an additional map (P2)

**Independent Test**: With a test-only Lv2 map, 199 EXP denies direct zone/lesson start; after a committed award reaches 200 EXP, all its published zones open and survive a new session.

- [X] T013 [US2] Write failing unit threshold/authorization tests in `src/server/modules/world/policy_test.go` for 199/200 and the other canonical level boundaries; ensure no zone-specific gate.
- [X] T014 [US2] Test locked direct zone/list/detail/start, 199/200 EXP and a new signed-in learner session in `src/server/cmd/api/world_access_test.go`; test rollback, replay, simultaneous award and backfill against PostgreSQL in `src/server/modules/lessons/persistence/postgres/world_test.go`.
- [X] T015 [US2] Create `learner_map_unlocks` in `src/database/migrations/0021_world_map_unlocks.{up,down}.sql` with owner/map foreign keys, unique `(owner_id,map_id)`, and `unlocked_at`.
- [X] T016 [US2] Implement eligibility from canonical committed EXP and transactional unique owner/map unlock writes in `src/server/modules/world/store.go` and `src/server/modules/lessons/persistence/postgres/store.go`; a failed award rolls back both.
- [X] T017 [US2] Enforce map lock at published zone reads, training-zone resolution, practice-set reads and starts, generic placed-lesson reads and starts in `src/server/modules/world/http.go`, `src/server/modules/lessons/delivery/`, and `src/server/modules/lessons/attempts/`; return `403 MAP_LOCKED` before creating attempts.

## Phase 5: User Story 3 — Existing progress and ownership (P3)

**Independent Test**: Existing 500-EXP learner with zero unlock rows initializes eligible maps once; another learner or map never inherits the record.

- [X] T018 [US3] Test idempotent backfill, learner isolation, unknown/draft maps and zones in `src/server/modules/lessons/persistence/postgres/world_test.go`; test safe storage-error HTTP behavior in `src/server/modules/world/http_test.go`.
- [X] T019 [US3] Reconcile existing learners from committed EXP with conflict-safe owner/map writes in `src/server/modules/world/store.go`, preserving already earned unlocks; tested with separate learner sessions.
- [X] T020 [US3] Check invalid map levels in `src/server/modules/world/policy_test.go`, unpublished/unknown maps and zones via PostgreSQL in `src/server/modules/lessons/persistence/postgres/world_test.go`, and sanitized failure responses in `src/server/modules/world/http_test.go`.

## Phase 6: Polish and verification

- [ ] T021 Run Go and changed-client format/lint/build/tests from `src/` after final fixes, preferably with pinned Node 24.22.x; record actual PostgreSQL fixture/command evidence in `src/specs/007-world-map-level-unlock/quickstart.md`. An interim serial Go run and a Node 26 client run passed.
- [ ] T022 Run security acceptance and manual world-to-zone checks, record real steps/results in `docs/test/` with the course attribution format and export PDF if submitted; review secrets and AI-LOG according to team policy.
- [ ] T023 Verify contract against `src/specs/007-world-map-level-unlock/spec.md`, obtain independent review and prepare task PR into `staging` with TASK-47 linked; do not mark Jira Done before the constitution's gates.

## Dependencies and execution order

T001, T003–T020 are implemented/tested on this stacked task branch. **T002 remains an upstream owner/acceptance gate**, not an implicit waiver. T021–T023 final review/manual gates remain open. FG05/zone-practice are still missing from `staging`; re-evaluate the stacked diff after their PRs merge. Within each story write and observe failing tests before production changes. Changes to `world/store.go`, `world/http.go` and `cmd/api/world_access_test.go` are sequential.

## Implementation strategy

First resolve the upstream dependency and map ownership decisions, then deliver Night City all-zone access, then test-only map threshold/award integration, then reconciliation. The full integration test suite is the acceptance gate; a contract draft alone does not finish TASK-47.
