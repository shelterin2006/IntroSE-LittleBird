# Tasks: Production World Engine & 10 Level-Gated Maps (TASK-90)

**Input**: Design documents from `src/specs/008-production-10-world-maps/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/world-maps-api.md`

**Organization**: Grouped by phase and user story (`US1`–`US4`) with companion unit/integration tests per Constitution Principle II.

---

## Phase 1: Design Gate (Superdesign)

- [x] T001 Initialize `.superdesign/init/` (6 repository context files) and verify Superdesign CLI auth
- [x] T002 Create Superdesign project `Little Bird — 10 World Maps & Atlas` and author Draft A `v2` (3D spinning coverflow World Atlas + Map Switcher + HUD) and Draft B `v1` (10-District Visual Blueprint)
- [x] T003 Record user-approved palette tokens and 3D coverflow interaction contract in `.superdesign/world-maps-approval.md`

---

## Phase 2: Foundational — Database & Backend World API

- [x] T004 [US1] Write failing schema migration test `TestMigration0023SeedsTenMapsAndSeventyTrainingZones` in `src/database/unified_schema_test.go`
- [x] T005 [US1] Create idempotent migration `src/database/migrations/0023_world_ten_maps.up.sql` and rollback `0023_world_ten_maps.down.sql` seeding 9 published maps (`Lv 2–10`) and 63 `kind='training'` zones
- [x] T006 [US3] Write failing Go unit & integration tests in `src/server/modules/world/http_test.go`, `src/server/modules/lessons/persistence/postgres/world_test.go`, and `src/server/cmd/api/world_access_test.go`
- [x] T007 [US3] Update `src/server/modules/world/store.go` and `http.go` for `required_level, slug, id` ordering, `loc.kind = 'training'` filter, and `GET /api/v1/world/maps/{mapID}/gigs`
- [x] T008 [US3] Update `src/server/modules/world/placement.go` and `placement_http.go` with unlock-aware `SectorActivitiesForLearner` (`403 MAP_LOCKED`, `404 NOT_FOUND`, Lv 1-only legacy unplaced lessons)

---

## Phase 3: User Story 4 — Production Pixel-Art Module & Prototype Graduation

- [x] T009 [P] [US4] Write unit tests in `src/client/features/world/art/sprites.test.ts` and `PixelCanvas.test.tsx`
- [x] T010 [P] [US4] Implement `src/client/features/world/art/{palette.ts,sprites.ts,PixelCanvas.tsx}` (17 characters including all 10 story NPCs, 7 Cyberware chips, declarative canvas components)
- [x] T011 [P] [US4] Extract production design tokens and world-layer styles into `src/client/styles/theme.css` and import in `src/client/main.tsx`
- [x] T012 [US4] Graduate `PrototypeLanding` → `src/client/features/auth/LandingPage.tsx`, `PrototypeAuthLayout` → `src/client/features/auth/AuthLayout.tsx`, and replace `usePrototypeArt()` across `AppShell`, `ProfilePage`, `OnboardingPage`, `DiagnosisPage`, `AttemptStudy`, `AttemptFeedback`, `WorldMap`, and `SectorPage`
- [x] T013 [US4] Remove `/prototype/story.css` & `/prototype/city.js` from `src/client/index.html`, remove `prototypePhaser()` from `src/client/vite.config.ts`, delete `src/client/features/prototype/*` and `src/client/features/world/night-city.ts`, and verify zero `/prototype/` matches in `src/client/dist/index.html` and `src/client/dist/assets/`

---

## Phase 4: User Story 1 — 10-District Registry, Renderer & Bundled Phaser 4 Engine

- [x] T014 [US1] Write failing registry, SQL migration parity, single-source surface invariant, and BFS reachability tests in `src/client/features/world/maps/registry.test.ts`
- [x] T015 [US1] Implement `src/client/features/world/maps/{types.ts,layout-archetypes.ts,collision.ts,registry.ts}` and all 10 district definitions `src/client/features/world/maps/districts/lv01-night-city.ts` through `lv10-nexus-citadel.ts`
- [x] T016 [US1] Write failing multi-map canvas renderer tests in `src/client/features/world/maps/map-renderer.test.ts`
- [x] T017 [US1] Implement data-driven procedural pixel-art renderer `src/client/features/world/maps/map-renderer.ts` (10 archetypes, 21 surface kinds, 51 building styles) and wire `MapBackdrop` in `PixelCanvas.tsx`
- [x] T018 [US1] Write failing tests in `src/client/features/world/engine/dialogue-overlay.test.ts`, `ambient-effects.test.ts`, and `WorldGameEngine.test.ts` (XSS-safe text, listener teardown, synchronous boot throw cleanup)
- [x] T019 [US1] Implement bundled ESM Phaser 4 engine in `src/client/features/world/engine/{dialogue-overlay.ts,ambient-effects.ts,WorldGameEngine.ts}` with 10 ambient/traffic systems and rollback cleanup on boot failure

---

## Phase 5: User Stories 2 & 3 — World Atlas 3D Carousel, Map Switcher & Multi-Map Navigation

- [x] T020 [US2] Write failing tests in `src/client/features/world/WorldMap.test.tsx`, `SectorPage.test.tsx`, and `src/client/features/lessons/LessonStudy.test.tsx` (multi-map switching, round-trip abort race, locked/unknown direct routes, Phaser pause on Atlas open, static-mode retry, Tab focus trap, pointerCancel drag cleanup, Lv 2+ back-navigation)
- [x] T021 [US2] Add `readMapGigs` in `src/client/features/world/world-api.ts` and derive `src/client/features/world/sectors.ts` from `CANONICAL_PARTS` + `lv01-night-city`
- [x] T022 [US2] Implement `src/client/features/world/components/{MapSwitcherBar.tsx,WorldAtlasModal.tsx,SectorTagLayer.tsx}` and pure CSS styles in `src/client/styles.css` & `src/client/styles/theme.css`
- [x] T023 [US2] Update `src/client/app.tsx`, `src/client/features/world/WorldMap.tsx`, `src/client/features/world/SectorPage.tsx`, and `src/client/features/lessons/LessonStudy.tsx` for `/learn/map/:mapId`, map-scoped HUD, and Lv 2+ district back-navigation

---

## Phase 6: Polish, Documentation & Verification

- [x] T024 Update `docs/analysis-and-design/ui-design/graphic-assets.md` (§2 rows A1/A5/A8b/A13 and §4.2 NPC table) preserving course attribution headers
- [x] T025 Add `.superpowers/` to `.gitignore`, refactor specification into Spec Kit under `src/specs/008-production-10-world-maps/`, and sync `.superdesign/resume.json`
- [x] T026 Run full-stack verification (`cd src && go test -count=1 ./...`, `npm --prefix src/client run typecheck`, `npm --prefix src/client test -- --maxWorkers=2`, `npm --prefix src/client run build`, zero `/prototype/` in `dist/`)
