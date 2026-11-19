# FG03 HTTP and Diagnostic Service Contracts
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Common Protocol
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Prefix `/api/v1`; `{data:...}`; errors `{error:{code,message,fields?,requestId}}`. Active identity required; diagnostic/onboarding routes require learner role; profile supports the current authenticated owner. Auth/CSRF follows FG01. Unknown/protected fields rejected.

Missing identity 401, wrong role 403, missing/non-owned item 404, invalid state 409, malformed input 400, field validation 422. Save/read/submit 200; creation 201. Goal/profile limits follow [data-model.md](../data-model.md).

## Endpoints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Method / path | Request | Response data |
| --- | --- | --- |
| GET /profile/me | None | `{userId,displayName,avatarKey}` |
| PATCH /profile/me | displayName?, avatarKey?; nonempty patch | Updated profile; avatarKey can be null |
| GET /onboarding/me | None | `{targetScore,dailyMinutes,examDate,completedAt}` or null |
| PUT /onboarding/me | targetScore,dailyMinutes,examDate? | Saved goals with completion timestamp; omitted examDate clears it |
| GET /diagnostics/current | None | `{id,title,version,questionCount,skills}` or 404 if unavailable |
| POST /diagnostics/{id}/attempts | Empty | Shared AttemptPublic, 201 |

Saving answers, resuming, and submitting use [FG04 attempt endpoints](../../004-fg04-lessons-validation/contracts/http.md). No separate diagnostic grader endpoint exists. Current selection is a singleton configuration pointer, not an implicit latest-date query.

## Result and Transaction Interface
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Diagnostic result extends shared lesson result with `{skillResults:[{skill,correctCount,totalCount}],startingStage,weakSkills,scoringVersion:"foundation-v1"}`. Skills are listening/reading. Display internal practice guidance, never official TOEIC score.

Placement v1 uses exact ratios: overall <40% foundation; ≥40% and <70% developing; ≥70% practice_ready. A skill <60% is weak. Require at least one item per skill. Stored result contains the scoring version and computed counts/labels so repeated reads never use current rules.

Proposed server interface: `deriveDiagnosticResult(immutableItems, grade, scoringVersion)` produces immutable placement fields; FG04 persists them inside its finalization transaction using an FG03-owned repository interface. Any extension failure rolls back submission. It does not make a second network call or commit independently.

Publication/current-pointer updates are controlled provisioning operations for this slice, not a new unguarded admin API. Definitions must be immutable after publication, sourced from valid published questions across both skills, and cannot be deleted when referenced.
