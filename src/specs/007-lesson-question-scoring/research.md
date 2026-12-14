# Research: Practice sets by map, zone and level

## Assemble existing questions before delivery

- **Decision:** Generate an author-reviewable draft by assembling curated question-bank groups for one target level and one training zone. Use PR #18's map → location → lesson placement model. Bind the blueprint to the training location rather than applying a single topic list to a whole map.
- **Rationale:** A map hosts different knowledge areas. `required_level` expresses world access; it does not say which questions teach a particular topic. An explicit zone–level blueprint records the knowledge scope and lets learners receive already reviewed content without running a selector on every attempt.
- **Alternatives:** Random sampling at attempt start is harder to review and yields unstable sets. Authoring new questions is outside this scope. PR #18's assessment-form model serves tests such as zone trials; reuse the lesson path for ordinary practice instead.

## Select by knowledge and level before checking difficulty

- **Decision:** Filter approved, rated questions by TOEIC Part, authored FG04 level and blueprint tags. Preserve full groups or vetted, resource-complete subsets. Search eligible groups for a combination within both item-count and score bounds. Do not accept duplicate question identities.
- **Rationale:** The authored level (`1`–`10`) describes curriculum classification; the PR #18 rating (`1`–`6`) supplies the weight. Neither substitutes for topic eligibility. Shared listening or reading context must survive selection.
- **Alternatives:** Picking any set with the right sum can produce a wrong-topic lesson. Greedy selection alone can miss viable combinations. Substituting a rating for unknown content can make unreviewed difficulty appear intentional.

## Make the combination search exact

- **Decision:** Use deterministic subset selection over `(question count, summed difficulty)` with a finite eligible group list. Each group contributes a count and a summed difficulty and may be used once. Use stable source ordering and a fixed tie-break: smallest legal question count, then lowest qualifying difficulty sum, then first solution in stable group order.
- **Rationale:** A 200-item safety ceiling limits summed difficulty to 1,200. The search does not need floating-point arithmetic or repeated fetching. It can distinguish a genuine no-match from an unavailable or incomplete bank read.
- **Alternatives:** Scaling an unsuitable result into range hides a mismatch between the content and its target. Materialize alternatives from overlapping source groups only when the selector can enforce mutually exclusive use; the first version accepts a disjoint set of eligible groups and rejects conflicting group membership.

## Keep the units and ranges separate

- **Decision:** Reuse the FG04 thresholds numerically. Represent map alpha and set difficulty in hundredths; compare exactly with the written inclusive bounds. For Lv2, `499.00` passes and `499.01` fails. Fractions between adjacent whole-number bands belong to neither. Lv10 starts at `7500.00` with no band ceiling.
- **Rationale:** The stated min/max values remain literal, and review can reproduce the total without rounding. The map coefficient is tuned independently of the learner's EXP and is frozen with a published version.
- **Alternatives:** Reusing the EXP ledger or graded result would measure learner performance instead of content difficulty. Deriving alpha from the desired band after choosing the questions would make the score check meaningless.

## Confirm that intended sets can be generated

- **Decision:** Report eligible question counts and attainable weighted totals for each configured zone–level pair during rollout. Course authors choose the coefficient, count range and knowledge tags; the generator never tunes them silently.
- **Rationale:** With ten items of difficulty at most `6` and `α = 10`, a set scores at most `600`. That configuration cannot generate Lv10. Map-wide alpha also has to work for every intended zone–level pair on that map.
- **Alternatives:** Defaulting to a nearby level or adding off-topic filler would conceal missing content. Fix bank coverage, intended item count or reviewed map configuration, then generate a new version.
