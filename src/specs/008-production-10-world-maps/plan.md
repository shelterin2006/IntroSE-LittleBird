# Implementation Plan: Production World Engine & 10 Level-Gated Maps (TASK-90)

**Branch**: `feat/production-10-world-maps` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `src/specs/008-production-10-world-maps/spec.md` (Jira: [TASK-90](https://nguyendiepthan.atlassian.net/browse/TASK-90))

## Summary

Design the World Atlas UI (3D spinning coverflow carousel) and 10-district visual blueprint on Superdesign, seed the 9 remaining level-gated maps (`Lv 2–10`) and 63 training zones in PostgreSQL (`0023_world_ten_maps`), extend Go world APIs with level ordering, unlock-aware `SectorActivitiesForLearner`, and `GET /api/v1/world/maps/{mapID}/gigs`, and graduate the Night City pixel-art & Phaser 4 walkable engine out of `public/prototype/` into a data-driven TypeScript production world supporting all 10 walkable cyberpunk districts.

## Technical Context

**Language/Version**: Go `1.27` (toolchain `go1.27.3`), TypeScript `6.0.3` (`strict: true`), React `19.3.1`, Vite `8.3.6`, Phaser `4.2.1`, Node.js `24.22.x` (`requirements.txt`).

**Primary Dependencies**: Existing `chi` HTTP router, `pgx/v5` PostgreSQL driver, FG01 session auth, FG04/FG05 level & EXP catalog (`attempts.QuestionLevelCatalog`), `phaser@4.2.1` ESM bundle, Vitest `5.1.1` + Testing Library, Superdesign CLI (`@superdesign/cli`).

**Storage**: PostgreSQL `game_maps`, `map_locations`, `learner_map_unlocks`, `lesson_placements`, `lessons`, `fg04_lesson_manifests`, `practice_set_series`, `practice_set_releases`, `lesson_exp_awards`.

**Testing**: Go unit & PostgreSQL integration tests (`cd src && go test -count=1 ./...`), frontend TypeScript & Vitest suites (`npm --prefix src/client run typecheck`, `npm --prefix src/client test -- --maxWorkers=2`), production build & prototype-hygiene check (`npm --prefix src/client run build`, `! grep -rn "/prototype/" src/client/dist/index.html src/client/dist/assets/`).

**Target Platform**: Desktop web browser (`1280×800` primary frame, usable down to `1024px` without horizontal overflow) and Go Linux API server.

**Project Type**: Existing full-stack web application (`src/server/`, `src/database/`, `src/client/`).

**Performance Goals**: Single-request map gig summary (`GET /api/v1/world/maps/{mapID}/gigs`) per map switch; Phaser lazily code-split into its own chunk (`WorldGameEngine-*.js`) so non-map routes never download Phaser.

**Constraints**: No Next.js, no Tailwind; crisp `16px` pixel art at `×3` (`SCALE = 3`, `TILE = 48px`, `27×17` tiles); `10px` cut corners (zero rounded corners); zero runtime `/prototype/*` dependencies; server-enforced fail-closed map unlocks.

**Scale/Scope**: 10 published maps (`Lv 1–10`), 70 published training zones (`7` Parts × `10` maps), 10 distinct walkable layout archetypes, 10 ambient/traffic animation systems, 17 pixel-art characters (10 story NPCs + 6 player avatars + visitor).

## Constitution Check

Pre-research and post-design evaluation against `src/.specify/memory/constitution.md`:

| Gate | Status | Evidence / action |
| --- | --- | --- |
| 1. Scope and ownership | **Satisfied (Jira check at PR)** | Linked to [TASK-90](https://nguyendiepthan.atlassian.net/browse/TASK-90) (FG06 world exploration + FG05 map-level progression); testable acceptance scenarios in [spec.md](spec.md). Reviewer confirms Jira ticket acceptance details on PR. |
| 2. Technical decisions | **Satisfied** | Uses exact `requirements.txt` versions (`Go 1.27`, `TypeScript 6.0.3 strict`, `React 19.3.1`, `Vite 8.3.6`, `Phaser 4.2.1`); no Next.js or Tailwind added; builds on `feat/zone-practice-sets` (`0021`/`0022`). |
| 3. Structure and documentation | **Satisfied** | Spec Kit artifacts live in `src/specs/008-production-10-world-maps/`; code in `src/{database,server,client}/`; `docs/analysis-and-design/ui-design/graphic-assets.md` updated with existing `Performed by:` attribution preserved; `.superpowers/` excluded from Git. |
| 4. Validation | **Satisfied** | Companion unit/integration tests added for every backend and frontend business rule (`unified_schema_test.go`, `http_test.go`, `world_test.go`, `world_access_test.go`, `sprites.test.ts`, `PixelCanvas.test.tsx`, `registry.test.ts`, `map-renderer.test.ts`, `dialogue-overlay.test.ts`, `WorldGameEngine.test.ts`, `WorldMap.test.tsx`, `SectorPage.test.tsx`, `LessonStudy.test.tsx`); results recorded in [quickstart.md](quickstart.md). |
| 5. Security and AI accountability | **Satisfied** | Repeatable-read server-side unlock checks (`403 MAP_LOCKED` / `404 NOT_FOUND`), `Cache-Control: private, no-store`, DOM XSS-free `renderFormattedText`, zero secrets committed, AI assistance disclosed in PR template. |
| 6. Delivery and review | **Satisfied** | Task branch `feat/production-10-world-maps`, PR targeting `staging` following `.github/PULL_REQUEST_TEMPLATE.md` & Conventional Commits; note stacked dependency on `feat/zone-practice-sets` (`0021`/`0022`) until merged into `staging`. |
| 7. Product quality | **Satisfied** | Keyboard focus trap in `WorldAtlasModal`, Phaser pause while modal is open, visible `.game-help` controls bar, `flex-wrap` switcher bar down to `1024px`, BFS walkability proof across all 10 districts, abort-scoped map switching. |

## Project Structure

### Documentation (this feature)

```text
src/specs/008-production-10-world-maps/
├── spec.md                       # Feature specification (TASK-90)
├── plan.md                       # This implementation plan
├── research.md                   # Architecture & Superdesign decisions
├── data-model.md                 # DB entities, API projections, frontend geometry types
├── quickstart.md                 # Migration, test commands, and verification evidence
├── contracts/
│   └── world-maps-api.md         # HTTP contracts for /world/maps, /gigs, and /activities
└── tasks.md                      # Phased implementation & verification task checklist
```

### Source Code (repository root)

```text
.superdesign/
├── init/                         # 6 Superdesign repo-context files
├── resume.json                   # Project & draft metadata (Draft A v2, Draft B v1)
└── world-maps-approval.md        # Approved 3D coverflow Atlas & 10-district palettes

src/database/
├── migrations/
│   ├── 0023_world_ten_maps.up.sql
│   └── 0023_world_ten_maps.down.sql
└── unified_schema_test.go

src/server/modules/world/
├── store.go                      # Level ordering, kind='training' filter, MapGigs()
├── http.go                       # GET /world/maps/{mapID}/gigs
├── http_test.go
├── placement.go                  # SectorActivitiesForLearner() unlock enforcement
└── placement_http.go             # 403 MAP_LOCKED / 404 NOT_FOUND mapping

src/client/
├── index.html                    # Zero /prototype/* links
├── vite.config.ts                # prototypePhaser() middleware removed
├── main.tsx                      # Imports ./styles/theme.css
├── app.tsx                       # /learn/map and /learn/map/:mapId routes
├── styles/theme.css              # Extracted production design tokens & world HUD rules
├── styles.css                    # Graduated shell/auth/landing + Atlas & Switcher styles
├── features/auth/
│   ├── AuthLayout.tsx            # Graduated from PrototypeAuthLayout
│   └── LandingPage.tsx           # Graduated from PrototypeLanding
└── features/world/
    ├── art/                      # palette.ts, sprites.ts (17 chars), PixelCanvas.tsx + tests
    ├── maps/                     # types.ts, layout-archetypes.ts, collision.ts,
    │                             # districts/lv01..lv10.ts, registry.ts, map-renderer.ts + tests
    ├── engine/                   # WorldGameEngine.ts, ambient-effects.ts, dialogue-overlay.ts + tests
    ├── components/               # MapSwitcherBar.tsx, WorldAtlasModal.tsx, SectorTagLayer.tsx
    ├── world-api.ts              # readMapGigs()
    ├── sectors.ts                # Derived from CANONICAL_PARTS & lv01-night-city
    ├── WorldMap.tsx              # Multi-map container, abort-scoped switching, fail-closed guards
    └── SectorPage.tsx            # Multi-map zone resolution, <MapBackdrop>, Lv 2+ back-nav
```

**Structure Decision**: Keep all world art, 10-district definitions, procedural rendering, Phaser 4 engine, and multi-map UI cohesive under `src/client/features/world/`, backed by existing `src/server/modules/world/` and `src/database/migrations/`.

## Complexity Tracking

No Constitution policy violations. Note: `feat/production-10-world-maps` is stacked on `feat/zone-practice-sets` (`7df0e27`) because `staging` (`3663b8c`) does not yet include migrations `0021`/`0022` and zone practice sets; this dependency is explicitly documented in the PR description.
