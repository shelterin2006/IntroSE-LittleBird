# Data Model: World and Map Unlocks

## Map

- Stable ID or slug, display name, `required_level` (integer 1–10, from the canonical FG04 player-level catalogue), publication status, deterministic display order.
- Only published `night-city` at required level 1 is shipped by TASK-47. Other maps require a reviewed catalogue entry and explicit level, not an implicit zone/Part mapping.

## Zone

- Stable zone identity belonging to exactly one map; TOEIC Part (where applicable), display name, publication/content availability.
- A zone has **no required player level**; access follows its map. On the current map, seven training zones correspond to Parts 1–7.
- Lesson placement must resolve unambiguously to a published zone/map using trusted server-owned records, never a client-supplied map ID.

## LearnerMapUnlock

- `owner_id` references an authenticated learner, `map_id` references a map, `unlocked_at` records the first successful eligibility/initialization event.
- Unique `(owner_id, map_id)`; monotonic after earning. No duplicate rows on retry/concurrency. No client mutation endpoint.
- State transitions: `locked` → `open` when committed EXP reaches the map's inclusive minimum; `open` remains open across sessions. Unpublished maps/content may be unavailable even when earned.
- Persist new unlocks consistently with a committed EXP award; initialize older learners from already committed EXP idempotently. On data-access errors fail closed; never infer unlock from a browser field.

## Dependency boundary

The two dependent PR branches have been integrated **locally into the TASK-47 branch**. `staging` still lacks their EXP ledger, map catalogue and zone placement records. The feature adds migration 0021 for the unique unlock table and the single Night City map/zone seed; recheck migration numbers when those PRs merge upstream.
