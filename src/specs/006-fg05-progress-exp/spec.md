# FG05 — Learning Progress, EXP, Skills and Level

**Tech T04 · P0 · Scope:** PostgreSQL, Go API and tests. The user is an authenticated learner.

| Scenario | Acceptance result |
| --- | --- |
| No completed attempts | EXP = 0, level = 1, history is empty; all 7 Parts have zero counts and `null` accuracy. |
| Submit a valid lesson | After commit, history contains the submitted attempt, progress reflects the server-graded result, and the learner receives the lesson's [v1 completion reward](research.md) if this is their first completion. |
| Lost response, replay or concurrent submission of the same attempt | One result, one history entry, and no duplicate reward or question counts. |
| Retry the same lesson with a new attempt | A separate history entry and additional skill evidence, but no additional completion reward. |
| Complete another lesson | An independent reward is added; level changes when total EXP reaches a threshold in the FG04 catalog. |
| Change a lesson's reward after starting an attempt | The first completion uses the reward captured when that attempt started; later reward edits do not change past awards. |
| Revisit after signing in again or after the lesson is archived | History and EXP remain available; results are not regraded against current content. |
| Submit a diagnostic | Update skill evidence according to FG04 behavior; do not create a reward or lesson-completion history entry. |
| Mid-operation failure or unauthorized access | No partial writes or exposure of another learner's history; a valid retry can succeed. |

The original T04 delivery excluded UI, quest/practice/mock rewards and changes to FG04 grading.

## Extension: learner-facing progress and study recommendations

- **US4 (P1) — Lesson results and reward:** Between questions, show confirmed progress through the lesson. After final submission, let the learner review each question, see the actual reward for that attempt and open their profile. A save error must never appear as earned progress.
- **US5 (P2) — Profile progress:** On `/learn/profile`, show cumulative EXP, level and progress to the next level alongside the seven TOEIC Part chips, Listening/Reading aggregates and the separate NEXUS placement. Signing in again restores the same committed progress.
- **US6 (P3) — Study recommendations:** Suggest startable lessons and give each suggestion a reason, including when evidence is missing. In `study-v1`, daily study minutes limit the number of choices; recent submitted practice and the latest submitted Placement inform priority. Target score, exam date and motivation do not change the order. Read recommendations on profile entry or re-entry, after a confirmed goal change if the profile remains open, and when the learner returns to the profile after a suggested lesson is no longer available.
- Acceptance: see the extension scenarios in [quickstart.md](quickstart.md). No new currency, Writing/Speaking assessment or change to T04's award policy is specified.

## Security requirements

Protected data includes learner identity and session information, lesson attempts, scores,
history, EXP awards, saved goals, Placement, recent practice and personalized recommendations.
The browser and its requests are untrusted; the authenticated API
enforces authorization before accessing the PostgreSQL persistence boundary. The server, not
the client, determines the owner, grading result and award.

| Threat | Required control | Acceptance check |
| --- | --- | --- |
| A learner changes an attempt ID or history cursor to access another learner's records | Derive owner from the authenticated principal and scope every query to that owner; deny access by default. | Two-learner tests show no cross-owner data, including with a foreign cursor and attempt ID. |
| A client forges an owner, score or reward | Validate input at the API boundary; calculate scores and rewards on the server. | Forged fields are rejected without changing results or awards. |
| A replay, concurrent submission or failed write duplicates rewards or leaves partial state | Commit result, submitted state and award atomically; enforce award uniqueness in PostgreSQL. | Concurrent and injected-failure tests show no duplicate award or partial commit; a valid retry succeeds. |
| A missing or unauthorized session accesses progress, or an error exposes private data | Require a valid learner session; return safe errors and avoid logging sessions, answers or private history. | Test 401/403 and error responses; inspect error handling for disclosure. |
| Someone reads another learner's reward or steers recommendations to another learner's data | Bind both read APIs to the learner principal. Reject recommendation parameters such as `ownerId`. Scope practice, Placement, goals, active attempts and award lookup to that owner. | With different data for two learners, each gets only their own recommendations; a foreign reward receipt is 404, and `ownerId` is rejected with 400. |
| A shared cache or a failed read exposes personalized data | Send `Cache-Control: private, no-store` on both new read routes, including errors. Return only the contract fields on success and a safe error envelope on failure. | Verify cache headers on success and error; simulate an unavailable store and check for a retryable 503 without goals, raw evidence, answer keys or storage details. |
| A learner sees correctness before final submission | Limit active answer saves to acknowledgements; expose only saved counts between questions and keep stored item feedback behind the existing submitted-attempt owner check. | Confirm pending, failed and successful saves disclose no correctness or credited EXP; submitted owner can review the stored result. |
