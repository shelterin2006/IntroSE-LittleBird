# Staging lesson recovery and NEXUS pretest

## Learner outcomes

1. Lessons, ETS activities and NEXUS prepare and play learner-visible image and audio resources through the application origin on staging. R2 CORS configuration stays unchanged.
2. The default NEXUS pretest contains exactly ten original, scored questions. Level refers to `question.level` from the published lesson manifest, using the learning progression scale of 1–10.
3. A successfully submitted NEXUS grants all seven TOEIC Part chips. A learner can open eligible lessons in every Night City Part regardless of the NEXUS score. Existing map level, publication and placement rules still apply. Existing learner access remains available while the new pretest is prepared.

| Slot | Skill | Part | Progression level | Scored items |
| --- | --- | --- | --- | --- |
| 1 | Listening | 1 | 2 | 1 |
| 2 | Listening | 1 | 2 | 1 |
| 3 | Listening | 2 | 3 | 1 |
| 4 | Listening | 2 | 3 | 1 |
| 5 | Listening | 3 | 6 | 1 |
| 6 | Listening | 4 | 6 | 1 |
| 7 | Reading | 5 | 4 | 1 |
| 8 | Reading | 5 | 4 | 1 |
| 9 | Reading | 6 | 4 | 1 |
| 10 | Reading | 7 | 5 | 1 |

The slot levels reflect the published staging bank. Select distinct questions for the repeated slots in Parts 1, 2 and 5. Each question keeps its source identity, answer key and required context. Preserve the full source audio for Parts 3 and 4 and the complete passage or required pages for Parts 6 and 7. Grade only the selected question in each slot. Keep existing attempt snapshots and results reproducible.

## Acceptance

- A signed-in browser prepares a published ETS activity with complete image and audio responses from the application origin. A missing R2 CORS header does not block the server's media fetch. Anonymous or unauthorized requests and stale versions cannot retrieve preparation media.
- The default preflight reports `questionCount: 10`. The attempt exposes ten selectable items and the result has `totalCount: 10`, with six Listening and four Reading items. Missing slots, duplicates, mismatched progression levels, stale source versions and missing required context prevent publication. A valid published question can be selected when `difficultyLevel` and `difficultyStatus` are absent.
- A committed real NEXUS submission with `0/10` installs all seven chips. An unanswered submission that successfully commits does the same. An in-progress attempt, failed submit or legacy sample alone does not establish NEXUS completion. Existing earned chip states and historical real NEXUS completions are retained.
- Reload and another signed-in session for the same learner show the same seven chips after completion. UI and direct lesson access agree for eligible Night City activities. Score, existing EXP rules and access controls continue to use actual stored evidence.
