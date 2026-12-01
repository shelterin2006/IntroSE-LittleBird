# Data model: Difficulty-weighted lesson points

| Entity | Proposed fields and rules |
| --- | --- |
| Map scoring configuration | `game_maps.scoring_alpha_hundredths`, non-null integer `1..1000`, default `100`; equivalent to `0.01..10.00`. Apply to new attempts only. Trusted configuration changes; no learner write surface. |
| Question classification | Reuse PR #18 `questions.difficulty_level` and `difficulty_status`. Validate the pair; null/null yields effective difficulty `1`. Do not persist the fallback to the question row. |
| Attempt scoring snapshot | Optional private block in the stored attempt manifest: `policyVersion` (`lesson-weighted-v1`), `alphaHundredths`, optional `placementId` and `mapId` (both present or both absent), and one effective difficulty per exact manifest question identity/version. Identity and version come from the manifest, with no new foreign key to mutable source rows. |
| Submitted lesson points | Optional block in `attempt_results.payload`: policy version, earned and maximum points; each existing feedback item contains its earned/maximum points when the block exists. Store these together with the original FG04 result. |

The published placement resolves to its training location and map. Require matching TOEIC Part and an authoritative FG05 learner level that meets each of the required levels on the map, location and placement. Apply those checks only to placed starts; direct starts use existing lesson authorization and never grant map access. Resolve eligibility and inputs inside the start transaction using a joint read or locks that hold source versions stable through attempt creation; PostgreSQL's default `READ COMMITTED` alone cannot guarantee consistency across separate reads.

Reject duplicate or missing membership, invalid coefficients, unsupported policy, corrupt ratings and non-practice scoring blocks. A missing entire scoring block is valid for pre-feature attempts. A partial or unreadable block is an error.

## Arithmetic and invariants

For each question, `maxHundredths = alphaHundredths × effectiveDifficulty`. Set `earnedHundredths = maxHundredths` if correct, otherwise `0`. Sum each independently over the attempt. For a nonempty scored lesson, `0 ≤ earned ≤ max` and `max > 0`. Compute with checked integer arithmetic and enforce JSON safe-integer bounds before persistence/serialization; validate bounds on read of scored payloads.

Example: `alphaHundredths=125`, difficulties `[2,3,5]`, outcomes `[correct,unanswered,correct]`. Maxima are `[250,375,625]`, earned values are `[250,0,625]` and the result is `875/1250`, displayed as `8.75 / 12.50`.

## Lifecycle and migration

New scored lesson start pins inputs → owner saves answers → successful submit commits scored result and submitted state together → replay/read returns that result. A failed submit leaves the attempt in progress without partial points. Source edits, archiving and policy tuning affect only later starts. Legacy submitted rows and legacy in-progress attempts are never regraded; their results omit weighted fields. Diagnostics and tests omit the fields as well.

The map migration follows PR #18's `0016`; choose the next free migration number at implementation. Rollback removes future map configuration without rewriting stored results. Drain or disable scoring starts before falling back to an older API; use a reader that preserves scored snapshots and results so an in-progress scored attempt is never silently graded as legacy.

## Learner progression and mock goal

| Entity | Source and invariants |
| --- | --- |
| Cumulative EXP | Sum of the owner's committed FG05 awards; no rows means `0`. Keep the full nonnegative integer total, including amounts over `7500`. A replay does not add another award. |
| Level definition | Existing FG04 catalog; one range contains the total: `min ≤ total ≤ max` for Lv1–Lv9 and `total ≥ 7500` for Lv10. Each next minimum is the preceding maximum plus one. Derive level on read; do not store a second level value. |
| Full-mock goal | A submitted, reviewed and published FG10 full mock, pinned to a form of 200 questions (100 Listening and 100 Reading), with an available estimate of at least `650` under its approved conversion policy. A diagnostic, partial mock or unavailable estimate cannot establish the goal. This is a practice estimate; the goal does not alter EXP or level. |

An invalid negative EXP total cannot produce a valid progress summary or grant placement access. Treat it as a server-side integrity error. Place a learner only after their derived level satisfies all applicable gates.
