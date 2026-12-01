# Research: Difficulty-weighted lesson points

## Use per-question weights

- **Decision:** For a practice lesson, maximum points are `α_map × Σ d(q)` over all attempt questions; earned points are `α_map × Σ d(q)` over correct questions. When all questions have the same difficulty this reduces to `α_map × (question count × difficulty)`. Proposed Map 1 and global default: `α = 1.00`.
- **Rationale:** This accounts for mixed difficulty within one lesson, reuses FG04's authoritative item outcomes and keeps the maximum stable when a learner leaves an item unanswered. The maximum measures weighted workload, not learner proficiency.
- **Alternatives:** Using the mean difficulty alone hides lesson length; giving equal points ignores difficulty. Feeding the weighted score into EXP, TOEIC estimation or progress accuracy would change independent contracts.

## Source the difficulty and handle old content

- **Decision:** Join to the question rows referenced by the validated FG04 manifest at start. Use PR #18's `difficulty_level` (`1`–`6`), including `automatic_estimate` and `reviewed`. A null pair maps to effective difficulty `1`; malformed non-null input is an integrity error. Pre-feature attempt snapshots with no scoring block remain unweighted.
- **Rationale:** PR #18's `0016` permits nulls for previously published content. FG04's learner-facing `level` is a separate `1`–`10` scale. No PR #19 import is required to grade a legacy lesson.
- **Alternatives:** Rejecting null would block existing lessons; converting the FG04 level or imputing a current average would invent ratings.

## Resolve the placement, then pin inputs

- **Decision:** Store one coefficient per map. At start, resolve an explicit optional `placementId` to the published placement, training location and map through the FG06 access policy. Direct starts use the neutral coefficient and have no map provenance. Store the resolved inputs in the server-only attempt snapshot and persist the outcome in the existing result payload.
- **Rationale:** PR #18's `0010` allows a lesson on multiple maps and adds schema without an authorization service. Existing start consumers can still send an empty body. The submit path already locks the attempt and returns the committed result on replay.
- **Alternatives:** Inferring a map from the lesson is ambiguous; accepting `mapId` or `alpha` from the client does not prove placement eligibility. Reading current map and question data at submit would change in-progress scores.

## Keep exact arithmetic and additive transport

- **Decision:** Persist and exchange integers in hundredths of a point, with a documented display conversion; give the policy its own version. Add an optional result block and per-item fields to the FG04 contracts.
- **Rationale:** For `α = 1.25` and difficulty `3`, multiplication produces exactly `375` hundredths. Totals reconcile to item values without a rounding policy or float drift. Older expected result shapes and missing scoring inputs keep their meaning.
- **Alternatives:** Using binary floats requires a second rounding policy; replacing the existing result or tables creates unnecessary migration and compatibility work.

## Reuse the existing level catalog

- **Decision:** Derive the learner's level from the full committed EXP total using FG04's `attempts.LevelForExperience`, as FG05 already does in PR #16. A total above the preceding level's upper bound advances to the range that contains it. Lv10 starts at 7,500 and has no upper bound.
- **Rationale:** The catalog and its unit tests already cover every boundary. One server-owned lookup keeps the level and EXP consistent when a reward crosses a boundary, and gives FG06 the same level FG05 displays. The weighted lesson score, the authored question level and a mock score serve different purposes.
- **Alternatives:** Capping EXP at the current range would lose earned rewards. Storing a separate learner level could get out of sync with the reward ledger. Requiring 650 for Lv10 could leave a learner showing Lv9 with more than 7,499 EXP.
- **Integration note:** The story proposal mentions both EXP and a 650 mock target in its endgame description. Use FG04's EXP range for level and retain 650 as the endgame study goal. PR #18 provides assessment storage, but approval of a form, its conversion policy and full-mock qualification belong to FG10.

## Check whether 7,500 EXP is reachable

- **Decision:** Keep PR #16's once-per-lesson awards of 10, 20 or 30 EXP. Before rollout, verify a fresh learner can reach 7,500 from reachable published lessons, accounting for level-gated placements and authenticated direct starts.
- **Rationale:** At 30 EXP per first completion, 250 distinct reachable lessons are needed; at 10 EXP, 750 are needed. A catalog-wide sum alone does not prove a learner can cross a level gate. The approved full mock's 650 target does not award EXP under this plan.
- **Alternatives:** Auto-crediting EXP or granting repeatable rewards would change FG05 policy. If the content does not supply enough reachable EXP, record the gap for the FG05 owner rather than changing the level ranges.
