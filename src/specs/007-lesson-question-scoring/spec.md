# Feature Specification: Practice sets by map, zone and level

- **Branch:** `docs/lesson-question-scoring`
- **Task:** [SCRUM-44](https://nguyendiepthan.atlassian.net/browse/SCRUM-44) follow-up
- **Capability:** FG02 content authoring, FG04 lessons, FG05 progress and FG06 world

## User scenarios

1. **Practice the zone's knowledge.** A Lv2 learner enters a Listening Part 1 zone and is offered a Lv2 set on photo descriptions. In a basic grammar zone on the same map, they are offered a different Lv2 set. The sets use the same map coefficient and numerical range but different question pools.
2. **Keep the set in range.** At `α = 10.00`, a Lv2 set with five difficulty-2 and five difficulty-3 questions scores `10 × (5 × 2 + 5 × 3) = 250`. Reject a set scoring `199` or `500` for Lv2. Reject a wrong-zone set even if it scores `250`.
3. **Handle a small question bank.** If no eligible combination meets the zone, level, score and count rules, the author receives an explicit no-match result. The system does not lower the level, mix zone topics or change the coefficient to make a set pass.
4. **Keep published practice stable.** Publishing a new set or tuning the map coefficient affects future versions. Existing published versions retain their original inputs, and learners can resume an owned attempt with its original questions.

## Requirements

- **FR-01 — Choose the content pool:** A training-zone blueprint selects a target level, allowed knowledge tags and a question-count range. The zone's TOEIC Part and approved skills constrain selection. Select versioned bank questions authored for the target level, with approved rights, educational review and complete resources. Keep whole FG04 groups or already approved instructional subsets.
- **FR-02 — Score the set:** Use PR [#18](https://github.com/shelterin2006/IntroSE-LittleBird/pull/18)'s question difficulty `1`–`6`. `setDifficulty = α_map × Σ difficulty(question)` across the exact set membership. For mixed difficulty, this equals `α_map × Σ (number of questions at each difficulty × that difficulty)`. Unrated questions stay available through legacy content paths but are ineligible for automatic assembly.
- **FR-03 — Enforce inclusive bounds:** A nonempty generated set must be within its target level's band below. Do not round, clamp or divide the result to fit. Lv10 has no upper score bound. Failure to find a set leaves the question bank, practice catalog and learner progress unchanged.
- **FR-04 — Review and publish:** An authorized author assembles a draft from the bank. The server resolves the coefficient, checks the sum, and pins the versions of the selected questions and resources. Publish only after FG02/FG04 validation and review; commit compatible lesson content and its zone placement together.
- **FR-05 — Offer the right set:** FG06 uses the authenticated learner's FG05 level to select published sets for the current zone and exact target level. Apply existing world-access gates as well. If there is no set for that level, display an empty state without offering another zone's or level's set as equivalent.
- **FR-06 — Separate units:** The numeric thresholds define both the existing cumulative EXP levels and the proposed set-difficulty bands. Set difficulty is authoring metadata; it is not earned points, EXP, accuracy or a TOEIC result. Existing grading and EXP awards remain independent. A score of at least `650` on an approved full 200-question mock remains a separate learning goal.

## Levels and set-difficulty bands

Reuse the thresholds in the [FG04 level catalog](../004-fg04-lessons-validation/spec.md#question-level-and-experience-taxonomy).

| Level | Name | Cumulative EXP range / Set-difficulty band | Learning focus |
| --- | --- | --- | --- |
| Lv1 | New Arrival | 0–199 | Basic vocabulary, pronouns, verbs and simple sentences |
| Lv2 | Street Kid | 200–499 | Basic grammar, questions and responses, Listening Part 1 |
| Lv3 | Mercenary | 500–999 | Parts of speech, verb tenses, prepositions, Listening Part 2 |
| Lv4 | Afterlife Regular | 1,000–1,699 | Incomplete sentences and short passages |
| Lv5 | Netrunner | 1,700–2,499 | Keywords, grammar and reading comprehension |
| Lv6 | Solo | 2,500–3,499 | Listening Parts 3–4 and Reading Parts 6–7 |
| Lv7 | Elite Merc | 3,500–4,699 | Paraphrasing, inference and time management |
| Lv8 | Legend | 4,700–5,999 | Advanced practice to improve accuracy and speed |
| Lv9 | Corpo Elite | 6,000–7,499 | Accuracy, speed and full 200-question mock exams |
| Lv10 | Night City Legend | 7,500 and above | Completion goal: score at least 650 on an approved full mock |

Publication requires both a score in range and the intended knowledge coverage. A score of `250` cannot turn a grammar set into a Listening Part 1 set. The teaching lead must check that published maps have enough eligible content for the zone–level pairs they intend to offer.
