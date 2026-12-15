# World Maps API Contract (TASK-90)

All endpoints below require an authenticated **learner** session (`401 UNAUTHORIZED` if unauthenticated, `403 FORBIDDEN` for non-learner roles) and return `Cache-Control: private, no-store`.

---

## 1. `GET /api/v1/world/maps`

Reconciles monotonic map unlocks from committed EXP (`lesson_exp_awards`) and returns all published maps ordered deterministically by `required_level, slug, id` (`Lv 1..10`).

- **Response `200 OK`:**
  ```json
  {
    "data": {
      "level": 2,
      "maps": [
        {
          "id": "night-city",
          "name": "Night City",
          "requiredLevel": 1,
          "unlocked": true,
          "zones": [
            {
              "id": "night-market",
              "locationId": "72000000-0000-4000-8000-000000000011",
              "name": "Night Market",
              "toeicPart": 1,
              "available": true
            }
          ]
        },
        {
          "id": "neon-docks",
          "name": "Neon Docks",
          "requiredLevel": 2,
          "unlocked": true,
          "zones": [ /* 7 training zones (Parts 1–7) */ ]
        },
        {
          "id": "iron-foundry",
          "name": "Iron Foundry",
          "requiredLevel": 3,
          "unlocked": false
        }
      ]
    }
  }
  ```
- Locked maps omit `zones`. `readZones` filters strictly to `loc.kind = 'training' AND loc.status = 'published'`.

---

## 2. `GET /api/v1/world/maps/{mapID}/gigs`

Reconciles unlocks, authorizes access to `{mapID}`, and returns all published gigs (both admin-placed regular lessons and level-matched published practice sets) across that map's published training zones, deduplicated per `(locationId, lessonId)` (preferring `"practice"`).

- **Response `200 OK`:**
  ```json
  {
    "data": [
      {
        "locationId": "72000000-0000-4000-8000-000000000021",
        "lessonId": "uuid",
        "placementId": "uuid",
        "title": "Pier Watch Listening",
        "toeicPart": 1,
        "kind": "question"
      },
      {
        "locationId": "72000000-0000-4000-8000-000000000025",
        "lessonId": "uuid",
        "placementId": "uuid",
        "title": "Customs Desk Practice",
        "toeicPart": 5,
        "kind": "practice"
      }
    ]
  }
  ```
- Empty map returns `"data": []` (never `null`).
- **Errors:**
  - `403 MAP_LOCKED` — map is published but not unlocked for this learner.
  - `404 NOT_FOUND` — map slug does not exist or is unpublished.
  - `503 WORLD_UNAVAILABLE` — transient storage failure (fail-closed).

---

## 3. `GET /api/v1/world/sectors/{part}/activities`

Query parameter: optional `locationId` (UUID).

- Reconciles unlocks for the authenticated learner inside a repeatable-read snapshot.
- **When `locationId` is provided:**
  - Invalid UUID → `422 VALIDATION_ERROR`.
  - Unknown, unpublished, or non-training location (or unpublished map) → `404 NOT_FOUND`.
  - Published location in a locked map → `403 MAP_LOCKED`.
  - Published location in an unlocked map: returns published placed regular lessons for `(locationId, part)` (excluding `practice_set_series`). Legacy unplaced lessons are unioned **only** when the containing map has `required_level = 1`. Returns `200 []` if `locationId` belongs to another Part.
- **When `locationId` is omitted:**
  - Returns published placed regular lessons across all maps unlocked by this learner, plus legacy unplaced lessons if the learner has an unlocked `required_level = 1` map.
