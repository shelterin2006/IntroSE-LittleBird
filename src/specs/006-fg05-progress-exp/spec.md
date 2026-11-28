# FG05 — Learning Progress, EXP, Skills and Level

**Tech T04 · P0 · Scope:** PostgreSQL, Go API and tests. The user is an authenticated learner.

| Scenario | Acceptance result |
|---|---|
| No completed attempts | EXP = 0, level = 1, history is empty; all 7 Parts have zero counts and `null` accuracy. |
| Submit a valid lesson | After commit, history contains the submitted attempt, progress reflects the server-graded result, and the learner receives the lesson's [v1 completion reward](research.md) if this is their first completion. |
| Lost response, replay or concurrent submission of the same attempt | One result, one history entry, and no duplicate reward or question counts. |
| Retry the same lesson with a new attempt | A separate history entry and additional skill evidence, but no additional completion reward. |
| Complete another lesson | An independent reward is added; level changes when total EXP reaches a threshold in the FG04 catalog. |
| Change a lesson's reward after starting an attempt | The first completion uses the reward captured when that attempt started; later reward edits do not change past awards. |
| Revisit after signing in again or after the lesson is archived | History and EXP remain available; results are not regraded against current content. |
| Submit a diagnostic | Update skill evidence according to FG04 behavior; do not create a reward or lesson-completion history entry. |
| Mid-operation failure or unauthorized access | No partial writes or exposure of another learner's history; a valid retry can succeed. |

UI, quest/practice/mock rewards and changes to FG04 grading are out of scope.

## Security requirements

Protected data includes learner identity and session information, lesson attempts, scores,
history and EXP awards. The browser and its requests are untrusted; the authenticated API
enforces authorization before accessing the PostgreSQL persistence boundary. The server, not
the client, determines the owner, grading result and award.

| Threat | Required control | Acceptance check |
|---|---|---|
| A learner changes an attempt ID or history cursor to access another learner's records | Derive owner from the authenticated principal and scope every query to that owner; deny access by default. | Two-learner tests show no cross-owner data, including with a foreign cursor and attempt ID. |
| A client forges an owner, score or reward | Validate input at the API boundary; calculate scores and rewards on the server. | Forged fields are rejected without changing results or awards. |
| A replay, concurrent submission or failed write duplicates rewards or leaves partial state | Commit result, submitted state and award atomically; enforce award uniqueness in PostgreSQL. | Concurrent and injected-failure tests show no duplicate award or partial commit; a valid retry succeeds. |
| A missing or unauthorized session accesses progress, or an error exposes private data | Require a valid learner session; return safe errors and avoid logging sessions, answers or private history. | Test 401/403 and error responses; inspect error handling for disclosure. |
