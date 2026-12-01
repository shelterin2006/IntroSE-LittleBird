# HTTP contract: Practice sets by map, zone and level

Use `/api/v1`, existing success/error envelopes, admin/learner role middleware and session/CSRF rules. These routes and additions are proposed for implementation.

## Admin authoring

| Endpoint | Input and result |
| --- | --- |
| `POST /admin/map-locations/{locationId}/practice-sets` | JSON `{"targetLevel":2,"setKey":"photo-basics"}`. The server resolves the active blueprint, map policy and approved bank. With a valid `Idempotency-Key`, repeating the same request returns the original draft, without creating duplicates. Return `201` for a new draft. |
| `POST /admin/practice-sets/{revisionId}/publish` | Empty body. Publish the reviewed draft through the FG02/FG04 compiler. Return `200` with the active lesson and placement IDs. A retry of the same successful publication returns those IDs. |

Admin responses include the draft/revision ID, status, zone, target level, item count, pinned policy version, `difficultyHundredths`, and stable group/question version references for review. Return safe errors: `400` for malformed input or unknown fields, `401`/`403` for missing authorization, `404` for an unknown target, `422` with `NO_MATCHING_SET` for a complete search with no valid set, `409` for stale inputs or conflicting use of the same idempotency key, and `503` for temporarily unavailable dependencies. Reject client-supplied alpha, weights, Part, band, score or membership on generation. Do not leak answer keys in these responses.

## Learner discovery and delivery

- Extend the FG06 server-backed training-zone catalog to offer only published generated placements matching the authenticated learner's derived level and the requested zone, after applying world-access gates. Return an empty list if an accessible zone has no matching published set. The client cannot supply a target level.
- A generated lesson detail or new-start request must validate its placement, current level and eligibility server-side, including when a caller knows the lesson ID. Use the validated placement context of the FG06 flow; reject mismatched or unauthorized access without falling back to the direct path.
- Owner-scoped resume, save, submit and result review retain the [FG04 contract](../../004-fg04-lessons-validation/contracts/http.md). No difficulty or points fields are added to learner attempts or results; no result or answer feedback is available earlier than before.
