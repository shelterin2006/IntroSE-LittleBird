# Learner progress and recommendation API (proposed)

All routes below are under `/api/v1`. Require an active learner session; derive owner from the principal. Use the existing `data` success envelope and safe error envelope. Send `Cache-Control: private, no-store` on reward and recommendation responses, including errors. Missing/expired session: 401; wrong role: 403; unavailable dependency: retryable 503, never a successful zero/empty result.

| Method and route | Response data on 200 |
| --- | --- |
| `PUT /attempts/{id}/answers/{questionId}` | Existing `{questionId,selectedOptionId}` acknowledgement only. Same-origin mutation. Update the saved milestone on success. No score, explanation or credited EXP. |
| `POST /attempts/{id}/submit` | Existing immutable result with `feedback[]`. On success or replay the client can read the receipt below. |
| `GET /attempts/{id}/reward` | `{attemptId,expAwarded}` for an owned submitted lesson. Integer 0, 10, 20 or 30 under v1. Active owned lesson: 409; absent, non-owned or non-lesson: 404. The result page can retry this read without re-submitting. |
| `GET /progress/me` | Preserve [summary fields](progress.md); add `levelName` (string), `levelMinExp` (integer), `nextLevelExp` (integer or null). Between thresholds, display `totalExp - levelMinExp` out of `nextLevelExp - levelMinExp`; at max, show level cap. |
| `GET /progress/me/recommendations` | No body or query parameters; reject unknown parameters, including `ownerId`, with 400. Return `policyVersion:"study-v1"` and ordered `items` (0–3), following [selection rules](../research.md). |

Example recommendation response:

```json
{"data":{"policyVersion":"study-v1","items":[{"lessonId":"10000000-0000-4000-8000-000000000005","title":"Sentence completion","toeicPart":5,"skill":"reading","action":"start","attemptId":null,"reason":"weak_practice_part"}]}}
```

Each item has exactly the fields shown. `lessonId` is a UUID, `toeicPart` is 1–7, `skill` is `listening` or `reading`. `action` is `resume`, `start` or `review`. Only `resume` has a non-null owned `attemptId` and opens `/learn/attempts/{attemptId}`. Both other actions open `/learn/lessons/{lessonId}`; starting uses the existing authorized endpoint. If availability changes before click, show the existing unavailable state and refresh. `reason` encodes the Part priority, respectively `weak_practice_part`, `placement_weak_skill`, `explore_unassessed_part` or `maintain_practice`. Show a readable reason alongside the action, e.g. “Practise Part 5: fewer than 60% correct in recent lessons.” The recommendation read creates no attempt or award.

The profile reads recommendations on entry and re-entry, including after a submit or a goal change on another screen. If a goal change is acknowledged while the panel remains mounted, read again after acknowledgement. If the learner opens a suggestion that is no longer available, show the unavailable state and fetch a new list when they return to the profile. A failed recommendation fetch can be retried from the panel.
