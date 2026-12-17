# Feature Specification: Production World Engine & 10 Level-Gated Maps (TASK-90)

**Feature Branch**: `feat/production-10-world-maps`

**Created**: 2026-12-10

**Status**: Implemented (pending independent PR review)

**Jira**: [TASK-90](https://nguyendiepthan.atlassian.net/browse/TASK-90)

**Input**: Graduate Map 1 (Night City) out of `public/prototype/` into production TypeScript + Phaser 4, design the World Atlas UI and 10-district visual blueprint in Superdesign, and build all 9 remaining level-gated maps (Lv 2–10) end-to-end across React, Phaser 4, Go API, and PostgreSQL.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Explore 10 distinct walkable cyberpunk districts by player level (Priority: P1)

As a signed-in learner, I can walk around Night City at Lv 1 using the production Phaser 4 engine (no longer loaded from `/prototype/*`), and as my player level rises from Lv 2 to Lv 10 I unlock 9 additional themed cyberpunk districts (`Neon Docks`, `Iron Foundry`, `Subway Undercity`, `Holo Bazaar`, `Data Vaults`, `Skyway District`, `Corpo Spire`, `Orbital Elevator`, `NEXUS Citadel`), each with its own spatial layout, neon palette, ambient atmosphere, 7 TOEIC Part zones (Parts 1–7), and street NPCs.

**Why this priority**: Delivering all 10 walkable maps on a true production engine is the core user-facing goal of TASK-90 and eliminates runtime prototype dependencies.

**Independent Test**: Run `registry.test.ts` (SQL parity against migrations `0021`/`0023` + BFS walkability from spawn to every zone door, NEXUS terminal, and NPC on all 10 maps), `map-renderer.test.ts`, `WorldGameEngine.test.ts`, and verify zero `/prototype/` references in `src/client/dist/index.html` and `src/client/dist/assets/`.

**Acceptance Scenarios**:

1. **Given** a signed-in learner at Lv 1 (`0 XP`), **When** they open `/learn/map`, **Then** Night City (`Lv 1`) renders via bundled TypeScript Phaser 4 + `PixelCanvas` with zero `/prototype/*` script or stylesheet requests.
2. **Given** a learner who has unlocked Lv 2+ maps (e.g., `200 XP` for `Neon Docks`, `7,500 XP` for `NEXUS Citadel`), **When** they enter any unlocked district, **Then** the district renders its distinct layout archetype, palette, ambient/traffic animations, 7 TOEIC Part entrances, NEXUS Terminal, and Rook + district NPCs, and every door is walkable from spawn.
3. **Given** WebGL/Phaser fails to initialize (or in static fallback mode), **When** the learner visits an unlocked map, **Then** `WorldGameEngine` cleans up any attached listeners/DOM nodes cleanly before fallback and `WorldMap` renders `<MapBackdrop>` with interactive sector links, retrying Phaser on subsequent map switches.

---

### User Story 2 - Browse and switch maps via the 3D Spinning World Atlas & Map Switcher (Priority: P1)

As a learner, I can inspect all 10 maps (`Lv 1–10`) in a 3D spinning coverflow World Atlas modal and a compact top Map Switcher bar, switch rapidly between unlocked districts without stale data flickering, and see clear level/XP lock messaging on locked districts.

**Why this priority**: With 10 maps in the world catalogue, learners need a fast, accessible, on-brand way to discover progression and travel between unlocked districts.

**Independent Test**: Run `WorldMap.test.tsx` covering `WorldAtlasModal` 3D carousel spin (buttons, side cards, keyboard arrows, drag/pointerCancel, Tab focus trap), unlocked district travel, locked-map toast (`NEXUS LOCK · {name} opens at Lv {N}`), Phaser pause/resume while Atlas is open, and round-trip rapid-switch (`Night City → Neon Docks → Night City`) abort-race protection.

**Acceptance Scenarios**:

1. **Given** a learner on `/learn/map`, **When** they open the World Atlas, **Then** Phaser pauses so keyboard/pointer inputs do not leak behind the dialog, focus moves into the modal with Tab trapping, and all 10 districts appear in `Lv 1–10` order inside a circular 3D coverflow carousel with a `LV 1`–`LV 10` bottom rail.
2. **Given** a learner clicks an unlocked district in the Atlas or sidebar, **When** they navigate to `/learn/map/:mapId`, **Then** the app hot-switches the Phaser world and reloads only that map's gigs using abort-scoped fetches so slower prior responses never overwrite the active map.
3. **Given** a Lv 1 learner clicks a locked map (e.g., `NEXUS Citadel`, Lv 10) or visits `/learn/map/nexus-citadel` directly, **When** the view renders, **Then** the UI fails closed (never mounting Phaser or calling `/gigs`), displays `NEXUS LOCK · LV 10 REQUIRED` with XP progress, and offers return navigation to an unlocked map.

---

### User Story 3 - Map-scoped Mission HUD and Lv 2+ Sector/Lesson navigation (Priority: P2)

As a learner viewing any unlocked district, I see accurate per-zone gig badges (`c/t`, `DONE`, `NO GIGS`), Next Gig, and Rook's Report scoped to the active map—aggregating both admin-placed regular lessons and generated practice sets—and entering any Lv 2+ zone preserves its district context through `SectorPage` and `LessonStudy`.

**Why this priority**: Prevents Lv 2–10 zones with regular placed lessons from falsely displaying `NO GIGS` on the map and keeps learners oriented in their selected district.

**Independent Test**: Run backend `world_test.go`, `http_test.go`, `world_access_test.go` for `GET /api/v1/world/maps/{mapID}/gigs` and unlock-aware `GET /api/v1/world/sectors/{part}/activities`, plus frontend `WorldMap.test.tsx`, `SectorPage.test.tsx`, and `LessonStudy.test.tsx`.

**Acceptance Scenarios**:

1. **Given** an unlocked Lv 2 map (`neon-docks`) containing both an admin-placed regular lesson on Part 1 and a published practice set on Part 5, **When** the learner views `/learn/map/neon-docks`, **Then** `GET /api/v1/world/maps/neon-docks/gigs` returns both gigs in one call, zone badges reflect `0/1` (not `NO GIGS`), Rook's Report shows `0 / 2`, and `"Other lessons"` (legacy unplaced lessons) is hidden on Lv 2+ maps.
2. **Given** the learner enters Part 1 (`Pier Watch`) in `neon-docks` and opens a regular placed lesson, **When** they view `SectorPage` and `LessonStudy`, **Then** `SectorPage` crops `<MapBackdrop mapId="neon-docks" />`, displays canonical Part 1 host (`leo`) and `Optic Scan` chip, links `← Map` to `/learn/map/neon-docks`, and `LessonStudy`'s back link returns to `/learn/sectors/1?locationId=...&mapId=neon-docks` labeled `Back to Pier Watch`.
3. **Given** a Lv 1 learner requests `/api/v1/world/maps/neon-docks/gigs` or `/api/v1/world/sectors/1/activities?locationId=<neon-docks-loc>`, **When** the server handles the request, **Then** the server reconciles unlocks and fails closed with `403 MAP_LOCKED`.

---

### User Story 4 - Complete canonical cast and zero runtime prototype coupling (Priority: P2)

As a maintainer and learner across the app, all 10 story characters (`ben`, `leo`, `nina`, `ava`, `arthur`, `rosa`, `grace`, `max`, `rook`, `examiner`) plus 6 player avatars and all 7 Cyberware chips render via declarative React `<PixelIcon>`, `<CharacterPortrait>`, and `<MapBackdrop>` components without `<script src="/prototype/city.js">`, `/prototype/story.css`, or Vite prototype Phaser middleware.

**Why this priority**: Graduates the entire client cleanly off prototype hacks while preserving `src/client/public/prototype/` untouched on disk for static course documentation tooling.

**Independent Test**: Run `sprites.test.ts`, `PixelCanvas.test.tsx`, `npm --prefix src/client run typecheck`, `npm --prefix src/client test`, `npm --prefix src/client run build`, and verify zero `/prototype/` matches in `src/client/dist/index.html` and `src/client/dist/assets/`.

**Acceptance Scenarios**:

1. **Given** any learner or auth route (`LandingPage`, `LoginPage`, `RegisterPage`, `AppShell`, `ProfilePage`, `OnboardingPage`, `DiagnosisPage`, `AttemptStudy`, `AttemptFeedback`, `WorldMap`, `SectorPage`), **When** it renders in production or tests, **Then** all icons, character portraits, and map backdrops render via `PixelCanvas` with zero `window` prototype event dispatches.

### Edge Cases

- Unknown map slug (`/learn/map/does-not-exist`) or unpublished map returns `404 NOT_FOUND` on API and displays a safe unknown-district banner with link to `/learn/map` on client (never falling back silently to Night City on locked/unknown routes).
- Omitted `locationId` on `GET /api/v1/world/sectors/{part}/activities` returns placed activities across all maps unlocked for that learner (plus legacy unplaced lessons when the learner has an unlocked Lv 1 map), preserving existing integration tests.
- Unlocked training `locationId` queried with a mismatched `part` returns `200 []` (matching `practice_set_access_test.go:115`).
- Synchronous `Phaser.Game` constructor throw rolls back overlay DOM nodes, `.game` container class, and all `window`/`container` event listeners before rethrowing so Arrow/Space keys are never hijacked.
- `renderFormattedText` in NPC dialogue allows only `<b>...</b>` and `<span class="mute">...</span>` via DOM nodes (zero `innerHTML`) and displays any other markup literally as plain text.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Database migration `0023_world_ten_maps` MUST idempotently seed 9 published level-gated maps (`neon-docks` Lv 2 through `nexus-citadel` Lv 10) and 63 published `kind='training'` `map_locations` rows (Parts 1–7 per map, `required_level = 1`), preserving `night-city` (`72000000-0000-4000-8000-000000000001`) and its 7 existing locations unchanged, with clean rollback in `.down.sql`.
- **FR-002**: `GET /api/v1/world/maps` MUST order published maps deterministically by `required_level, slug, id` (`Lv 1..10`) and filter `readZones` to `loc.kind = 'training'`. NEXUS Terminals MUST remain frontend-only landmarks across all 10 maps.
- **FR-003**: The server MUST expose learner-authenticated `GET /api/v1/world/maps/{mapID}/gigs`, reconciling monotonic unlocks, returning `404 NOT_FOUND` for unknown/unpublished maps and `403 MAP_LOCKED` for locked maps, and returning deduplicated regular placed lessons + published level-matched practice sets (`locationId`, `lessonId`, `placementId`, `title`, `toeicPart`, `kind`).
- **FR-004**: `GET /api/v1/world/sectors/{part}/activities` MUST reconcile learner unlocks, enforce `403 MAP_LOCKED` / `404 NOT_FOUND` on locked/unknown `locationId`, serve placed lessons on unlocked Lv 2–10 maps, and restrict legacy unplaced lessons to `required_level = 1` maps.
- **FR-005**: The client MUST replace `/prototype/city.js`, `/prototype/game.js`, `/prototype/story.css`, `/prototype/vendor/phaser.min.js`, and `src/client/features/prototype/` with typed production modules under `src/client/features/world/{art,maps,engine,components}/`, `src/client/styles/theme.css`, and `src/client/features/auth/{LandingPage,AuthLayout}.tsx`, leaving `src/client/public/prototype/` untouched on disk.
- **FR-006**: The client MUST define all 10 districts (`Lv 1–10`) in a typed registry matching migrations `0021`/`0023` slugs, titles, and `(x, y)` coordinates, with 10 distinct layout archetypes whose `LayoutGeometry` is the single source of truth for both procedural pixel-art rendering (`1 art px = 3 screen px`, `27 × 17` tiles) and collision (`isBlocked` / BFS `isReachable`).
- **FR-007**: All 10 maps MUST reuse the 7 canonical TOEIC Part hosts (`leo`, `nina`, `ava`, `arthur`, `rosa`, `grace`, `max`) and 7 global Cyberware chips (`Optic Scan`–`Deep Read`), completing all 10 story NPC sprites in `sprites.ts`, with Rook + district NPCs/walkers placed on Maps 2–10.
- **FR-008**: The client MUST provide `/learn/map` and `/learn/map/:mapId` with `MapSwitcherBar`, the Superdesign-approved 3D spinning coverflow `WorldAtlasModal` (pausing Phaser when open, trapping Tab focus, supporting arrows/click/wheel/drag/rail), abort-scoped rapid map switching, fail-closed locked/unknown map views, and map-scoped HUD + `SectorPage`/`LessonStudy` district context preservation.
- **FR-009**: Superdesign design artifacts (`.superdesign/init/`, `.superdesign/world-maps-approval.md`, Draft A `v2` & Draft B `v1`) MUST record the approved World Atlas and 10-district visual blueprint.

### Key Entities *(include if feature involves data)*

- **GameMap (`game_maps`)**: Published world destination with deterministic UUID, stable `slug`, `title`, `asset_key`, `status`, and `required_level` (`1..10`).
- **MapLocation (`map_locations`)**: Published training zone (`kind = 'training'`) belonging to one `game_maps` row, carrying `toeic_part` (`1..7`), tile coordinates `(x, y)`, and `required_level = 1`.
- **MapGig**: Unified read projection of a published regular placed lesson (`question`/`teaching`) or published practice set (`practice`) scoped to one unlocked map's training zone.
- **MapDefinition & LayoutGeometry**: Frontend typed descriptor for each district (palette, archetype, 7 zone buildings, NEXUS landmark, ambient/traffic config, NPCs/walkers) and its derived walkable/blocked surfaces and door approach coordinates.

### Security Requirements

- Protected data includes learner identity, EXP/level, map unlocks, and zone/map gig catalogs. Browser route params (`:mapId`, `?locationId=`, `?mapId=`) are untrusted.
- All new and modified learner endpoints (`GET /world/maps`, `GET /world/maps/{mapID}/gigs`, `GET /world/sectors/{part}/activities`) enforce authenticated learner session via `requireLearner` / `auth.FromContext`, reconcile unlocks server-side inside repeatable-read transactions, and fail closed (`401`/`403`/`404`/`503`) with `Cache-Control: private, no-store` and no internal details exposed.
- Dialogue copy rendering (`renderFormattedText`) strictly avoids `innerHTML` to prevent DOM XSS.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Database migration `0023` seeds 10 published maps (`Lv 1..10`) and 70 published training zones (`7` Parts per map) idempotently with verified rollback.
- **SC-002**: BFS reachability tests confirm 100% of zone doors (`70/70`), NEXUS landmarks (`10/10`), and NPC positions are reachable from spawn across all 10 maps, and 100% of `walkableRects`/`blockedRects` derive from `surfaces` + `buildingSlots`.
- **SC-003**: Production Vite build (`src/client/dist/index.html` and `src/client/dist/assets/`) contains `0` references to `/prototype/`.
- **SC-004**: Backend unit and integration suites (`go test ./...`) and frontend suites (`tsc --noEmit`, `46/46` Vitest files / `342/342` tests, `vite build`) pass with `0` failures.
- **SC-005**: Locked direct map URLs and API calls fail closed (`403 MAP_LOCKED`, no Phaser boot, no `/gigs` fetch); rapid round-trip map switching (`Night City → Neon Docks → Night City`) exhibits zero stale state overwrites.

## Assumptions

- Jira [TASK-90](https://nguyendiepthan.atlassian.net/browse/TASK-90) covers graduating Night City out of prototype and implementing the 9 remaining level-gated maps using Superdesign; full Jira ticket body was not directly readable from the CLI environment and should be cross-checked by the reviewer on the PR.
- Prerequisite migrations `0021_world_map_unlocks` and `0022_birdie_quota` + zone practice sets live on `feat/zone-practice-sets` (`7df0e27`), which is the local base of this branch; merging into `staging` depends on `feat/zone-practice-sets` landing (or integrating this stacked diff).
- Authoring/importing new TOEIC question content into the 63 new Lv 2–10 zones is out of scope; empty zones gracefully display `NO GIGS` until content operators place lessons or publish practice sets.
