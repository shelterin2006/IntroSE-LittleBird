# Feature Specification: Difficulty-weighted lesson points

- **Branch:** `docs/lesson-question-scoring`
- **Task:** [SCRUM-44](https://nguyendiepthan.atlassian.net/browse/SCRUM-44) follow-up
- **Capability:** FG04 lessons, with FG06 map context and FG05 compatibility

## User scenarios and acceptance

1. **See points by question.** Given a Map 1 lesson with question difficulties 2, 3 and 5, when a learner answers the first and last correctly and submits, then the result shows `7.00 / 10.00` points with respective earned points of `2.00`, `0.00` and `5.00`. An unanswered second question also earns zero. The accuracy remains `66.67%`.
2. **Play the same lesson on different maps.** Given two eligible placements of that lesson, when a learner starts from the second map with a configured coefficient of `1.25`, then the same answers earn `8.75 / 12.50`. A direct lesson start uses the default coefficient `1.00`.
3. **Review a stable result.** Given an in-progress scored attempt, when map settings, placements or difficulty metadata change before submission, then the start-time inputs govern grading. Concurrent or repeated submission and later reads return the same committed result. A pre-feature attempt continues to work without a weighted score.
4. **Reject unauthorized or inconsistent inputs.** Only an eligible placement for the requested lesson may supply map context. An unknown, unpublished, mismatched or inaccessible placement cannot select a coefficient or silently fall back to the direct path. A different learner cannot read or submit the attempt.

## Requirements

- **FR-01:** The server uses PR [#18](https://github.com/shelterin2006/IntroSE-LittleBird/pull/18)'s question difficulty (`1`–`6`) for the exact questions in the attempt. A missing rating uses difficulty `1` without changing source data. Both source review statuses are accepted.
- **FR-02:** A server-owned coefficient applies per map, with `1.00` as the proposed Map 1 and default coefficient. The maximum for each question is its effective difficulty multiplied by the coefficient. A correct answer earns its full maximum; an incorrect or unanswered question earns zero. Total and maximum sum the per-question values independently.
- **FR-03:** Capture scoring inputs at start and commit scores, feedback and submitted state atomically. Deliberately missing legacy scoring metadata is supported; invalid metadata fails with no partial write.
- **FR-04:** Expose weighted points only in the owner's submitted practice lesson result. Existing counts, accuracy, TOEIC estimates, diagnostic/test behavior, EXP and level/unlock rules retain their current meaning.
- **FR-05:** The client may identify a placement, but cannot supply an owner, map, coefficient, difficulty, answer key, correctness or points. Use authenticated owner-scoped reads, the existing learner and mutation protections, and server-side placement validation.

## Success criteria

- **SC-01:** Per-question totals and lesson totals match the acceptance examples exactly, including unequal weights and fractional coefficients.
- **SC-02:** A replay or read after configuration change or restart matches the original result; a failed write preserves the ability to retry.
- **SC-03:** Existing results and in-progress attempts remain readable/submittable, and diagnostics and mock tests receive no lesson points.
- **SC-04:** Protected fields are rejected on input and no scoring snapshot, answer key or early feedback appears in active or unauthorized responses.
