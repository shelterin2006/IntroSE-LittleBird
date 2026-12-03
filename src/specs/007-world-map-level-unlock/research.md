# Research: TASK-47 world/map access

| Decision | Rationale and evidence | Alternative rejected |
| --- | --- | --- |
| Gate maps, never individual zones | Requester explicitly clarified that all zones within an entered map are open; Night City's seven Parts must not imply seven unlock levels. | Story §5 prose mapping sector N to Lv N conflicts with current requester clarification; do not silently apply it. |
| Reuse existing FG04 level thresholds | `src/server/modules/lessons/attempts/model.go` defines inclusive EXP minima 0/200/500/1000/1700/2500/3500/4700/6000/7500. FG05 was expected to calculate player level from committed EXP. | A second world-only threshold ladder or question-difficulty level. |
| Night City is the only published map at Lv1 | Current client `src/client/features/world/sectors.ts` lists seven zones; `staging` has no map catalogue or map-zone lesson binding. | Hardcode Lv2–Lv7 for the seven zones or invent production map 2. |
| Persist an owner/map unlock and reconcile existing EXP | Allows session persistence and previously earned progression; unique `(owner_id,map_id)` and committed award consistency prevent duplicates. | Browser local storage or recomputation without the required durable unlock state. |
| Enforce on zone reads and lesson starts | Direct links bypass a locked client view. Published content is an independent check. | UI-only locking or a read-only world endpoint. |
| Integrate the two dependent PR branches locally, without claiming they merged upstream | `staging` `/progress/me` is lesson/Part only; the FG05 branch provides EXP awards and the zone-practice branch includes FG05 plus `game_maps`, `map_locations`, and `lesson_placements`. Merge commit `22267ea` brings their code to the isolated TASK-47 branch for implementation/tests. | Estimate EXP from scored questions, or claim the dependency PRs are already accepted into `staging`. |
| Require a trusted map→zone→lesson binding | The locally integrated world schema has server-owned `lesson_placements`. Training/practice routes can now enforce map access without treating a TOEIC Part as a map identity. Existing unplaced FG04 generic lessons are global; **new map-specific lessons must be placed**. | Infer authorization from untrusted request map or from Part number alone across maps. |

## Open integration decisions

1. Merge/review the FG05 and zone-practice PRs into `staging`, then rebase/reconcile the TASK-47 stacked branch and migration 0021 before its PR.
2. Confirm with content/world owners that all new map-specific lessons require a published placement; unplaced legacy generic FG04 lessons stay globally accessible.
3. Confirm whether a later EXP correction revokes earned map unlocks; [spec.md](spec.md) currently assumes monotonic earned unlocks.
