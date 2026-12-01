# Data model: Practice sets by map, zone and level

| Entity | Proposed fields and invariants |
| --- | --- |
| Map difficulty policy | Versioned map ID and `alphaHundredths` (`1..100000`, or `0.01..1000.00`). Required before generation is enabled. A map's training zones use the same active policy version. |
| Training zone and blueprint | Reuse PR #18's `map_locations` and its Part. A blueprint identifies `(locationId, targetLevel, setKey)` and has a version, title, allowed knowledge tags, and inclusive `minItems` / `maxItems` within `1..200`. Every question must match the zone Part, authored level and at least one approved tag in the blueprint. Access requirements remain separate. |
| Eligible bank group | Existing FG04 group, question and resource identities with exact versions and approved provenance. Each question has a rated PR #18 difficulty `1..6`; either rating status is usable when the content is approved and the rating matches the selected version. Do not treat provisional Part-only metadata as approved knowledge tags. |
| Practice set revision | Stable set ID and revision, lifecycle, author, blueprint and map policy versions, pinned member references, item count and `difficultyHundredths`. Every selected group is resource-complete; no duplicate questions. Store the active lesson/placement binding on publish. |
| Published lesson | Reuse `lessons`, `fg04_lesson_manifests` and `lesson_placements`. Give each logical set one lesson ID across revisions, so a refresh does not create another FG05 award opportunity. Store original question IDs/versions in the compiled manifest and keep references to eligible source rows without reparenting them. |

## Calculation and bounds

Calculate `difficultyHundredths = alphaHundredths × Σ difficulty(question)`. Compare it with `100 × lower` and, where defined, `100 × upper`, from the target level. A fractional value above the literal upper bound fails. Lv1 still requires at least one rated item; Lv10 has no level-band upper bound. The input caps bound the result to 120,000,000 hundredths.

For the example of ten items at `α = 10.00` with difficulty sum `25`, the saved value is `25000` hundredths (`250.00`). The value never enters the result or EXP tables.

## Lifecycle and integrity

1. **Generate:** Read a consistent snapshot of the active blueprint, map policy and eligible groups. Select a legal combination and save it as a nonpublic draft with its provenance. A no-match operation writes no draft or lesson.
2. **Review and publish:** Revalidate the draft under a transaction. If the blueprint, coefficient or selected source versions changed or a source is no longer eligible, leave the draft unpublished and require regeneration. Validate FG04 grouping, learning coverage, required level and scope before atomically activating the set revision, lesson manifest and placement. Preserve prior revisions and prevent destructive changes to referenced source content.
3. **Deliver:** New starts read the current published manifest for the authorized zone and level. Existing attempts already pin their own membership, so later policy, publication or level changes do not rewrite them. Generated lessons are zone-scoped; the general lesson catalog and direct-start route may not bypass that scope. Keep hand-authored lesson behavior.

The current flat FG02 writer derives lesson membership from `questions.lesson_id`. Generated sets instead reference existing bank items, so the FG04 compiler and generated-lesson read paths must honor compiled membership. The flat writer must reject attempts to publish or edit a generated revision outside the dedicated workflow.
