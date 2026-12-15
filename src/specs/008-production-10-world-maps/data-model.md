# Data Model: Production 10 World Maps (TASK-90)

## Database Entities (PostgreSQL)

### `game_maps` (10 Seeded Published Rows)

| Lv | Min XP | Deterministic UUID | `slug` / `asset_key` | `title` |
| :-: | ---: | :--- | :--- | :--- |
| 1 | 0 | `72000000-0000-4000-8000-000000000001` | `night-city` | Night City *(migration 0021)* |
| 2 | 200 | `72000000-0000-4000-8000-000000000002` | `neon-docks` | Neon Docks |
| 3 | 500 | `72000000-0000-4000-8000-000000000003` | `iron-foundry` | Iron Foundry |
| 4 | 1,000 | `72000000-0000-4000-8000-000000000004` | `subway-undercity` | Subway Undercity |
| 5 | 1,700 | `72000000-0000-4000-8000-000000000005` | `holo-bazaar` | Holo Bazaar |
| 6 | 2,500 | `72000000-0000-4000-8000-000000000006` | `data-vaults` | Data Vaults |
| 7 | 3,500 | `72000000-0000-4000-8000-000000000007` | `skyway-district` | Skyway District |
| 8 | 4,700 | `72000000-0000-4000-8000-000000000008` | `corpo-spire` | Corpo Spire |
| 9 | 6,000 | `72000000-0000-4000-8000-000000000009` | `orbital-elevator` | Orbital Elevator |
| 10 | 7,500 | `72000000-0000-4000-8000-000000000010` | `nexus-citadel` | NEXUS Citadel |

### `map_locations` (70 Published Training Zones)

- Every map holds 7 `kind = 'training'`, `status = 'published'`, `required_level = 1` rows covering `toeic_part` `1..7` (`position` `1..7`).
- Maps 2–10 use deterministic UUIDs `72000000-0000-4000-8000-0000000000<mapHex><part>` (`mapHex` in `2..9, a`; `part` in `1..7`) and `(x, y)` tile coordinates inside `1..23 × 2..12`.
- NEXUS Terminals are frontend-only landmarks (zero `kind = 'tower'` rows in DB), matching Night City.

### `learner_map_unlocks`

- Unchanged from migration `0021`: `(owner_id, map_id)` unique key, monotonic after earning, reconciled via `world.Store.Reconcile` from `lesson_exp_awards` + `attempts.QuestionLevelCatalog()`.

## API Read Projection: `MapGig`

```json
{
  "locationId": "72000000-0000-4000-8000-000000000021",
  "lessonId": "uuid",
  "placementId": "uuid",
  "title": "Pier Watch Briefing",
  "toeicPart": 1,
  "kind": "practice | question | teaching"
}
```

- Deduplicated per `(locationId, lessonId)`, preferring `"practice"` when a lesson belongs to `practice_set_series`.

## Frontend World Geometry (`src/client/features/world/maps/types.ts`)

- **`MapDefinition`**: `id`, `requiredLevel`, `rankName`, `minExp`, `name`, `subtitle`, `accentColor`, `archetype`, `palette`, `spawn`, `zones` (7 entries matching DB `slug`, `title`, `toeicPart`, `x`, `y`), `nexusLandmark`, `ambient`, `npcs`, `walkers`.
- **`LayoutGeometry`**: Produced once per map by `buildLayoutGeometry(map)` via `finalizeGeometry()`:
  - `surfaces: SurfaceSpec[]` (every walkable and non-walkable terrain/obstacle region).
  - `buildingSlots: BuildingSlot[]` (7 zone buildings + NEXUS landmark footprint).
  - `walkableRects` derived strictly from `surfaces.filter((s) => s.walkable)`.
  - `blockedRects` derived strictly from `surfaces.filter((s) => !s.walkable)` + `buildingSlots` footprints.
  - `doors: DoorPoint[]` and `trafficLanes: TrafficLane[]`.
