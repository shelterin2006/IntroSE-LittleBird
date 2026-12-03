# World / Zone Contract (TASK-47)

Base path: `/api/v1`. Responses use the existing `{ "data": ... }` envelope; authentication and learner role are required. The server identifies the owner from the session. This contract is implemented on the TASK-47 branch with the FG05 and practice-set PR branches integrated locally; it still needs those PRs merged into `staging`.

| Operation | Success | Locked/invalid |
| --- | --- | --- |
| `GET /world/maps` | `200 data: { level: 1..10, maps: [{ id, name, requiredLevel, unlocked, zones: [...] }] }` in published display order. A locked map may expose its id/name/requiredLevel but **not** zone content. | `401` unauthenticated; `403` wrong role; safe `503` when the underlying state cannot be read. |
| `GET /world/maps/{mapID}/zones/{zoneID}` | `200 data: { mapId, id, locationId, name, toeicPart, available }` when map is unlocked and zone published. This response is zone metadata, not a lesson or protected answer payload. No per-zone level check. | `403 MAP_LOCKED` for a published locked map; `404 NOT_FOUND` for unknown/unpublished map or zone; `503 WORLD_UNAVAILABLE` on store failure. |
| Existing `GET /maps/{mapSlug}/training-zones/{part}` and `/map-locations/{locationID}/practice-sets[/{placementID}]` | Existing responses when the map is open; the training-zone resolver returns `200 data: { locationId: null }` when that Part has no published training location, for the legacy generic-lesson fallback. Zone and practice placement content eligibility remain separate from **map** unlock. | `403 MAP_LOCKED` on a locked map; `404 NOT_FOUND` on a missing/unpublished map or a missing practice location/placement. |
| Existing lesson/attempt start for a lesson placed in a zone | Existing successful status/payload; authorize the **lesson’s trusted map placement** before creating an attempt, including direct `/lessons/{lessonID}/attempts`. | `403 MAP_LOCKED` for a placed lesson in a locked map, with no attempt or content leak; keep existing not-found/unavailable errors for unpublished content. |

`zones` in world state is an ordered list of `{ id, locationId, name, toeicPart, available }` **only for open maps**; `available` indicates a published placement and lesson, not a promise that a practice set matches the learner's current level. A content-empty zone remains open but reports unavailable. Night City requires Lv1 and exposes published zones spanning Parts 1–7 at 0 EXP. A test-only second map verifies boundary behavior without shipping a speculative level assignment. The zone slug is `id`; `locationId` selects the exact location for activities and practice when a Part has several published zones. Never accept `ownerId`, `level`, or `unlocked` from client payloads.

All protected lesson/zone reads and direct attempt starts must check the server-owned map association; a mismatch, foreign owner, unknown map, or unavailable source never falls back to Night City. Keep existing owner-protected submitted-attempt read rules and diagnostic/review behavior unchanged.

The learner's generic `GET /lessons` list excludes lessons placed in an inaccessible or unpublished map before paging/counting. Published generic lessons without a map placement remain available separately; a published zone without an eligible practice set does not advertise those generic lessons as zone gigs.

`GET /world/sectors/{part}/activities?locationId={locationId}` scopes existing placed activities to that training zone. Generate-and-publish practice sets are available through the scoped practice endpoint.
