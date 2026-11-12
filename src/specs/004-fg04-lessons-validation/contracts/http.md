# FG04 HTTP, Attempt, and Grading Contracts
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Common Protocol
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Prefix `/api/v1`; active learner identity; FG01 CSRF policy on mutations. Success `{data:...}`, list `meta:{page,pageSize,total}`. Error `{error:{code,message,fields?,requestId}}`.

Missing identity 401, nonlearner 403, absent/non-owned attempt 404, unavailable content for start 404, post-submit write 409, malformed input 400, invalid membership/option 422. Never distinguish non-owned private IDs with disclosed resource details.

## Endpoints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Method / path | Input | Response data / success |
| --- | --- | --- |
| GET /lessons | page?,pageSize?,toeicPart? | Published summaries `{id,title,description,toeicPart,skill,version}`, 200 |
| GET /lessons/{id} | None | Summary + questions:[QuestionPublic], 200; published only |
| POST /lessons/{id}/attempts | Empty | AttemptPublic, 201 |
| GET /attempts/{id} | None | Owner's AttemptPublic, 200 |
| PUT /attempts/{id}/answers/{questionId} | `{selectedOptionId}` only | `{questionId,selectedOptionId}`, 200 |
| POST /attempts/{id}/submit | Empty; no client grade/answer array | Stored result, 200, including repeated submission |

Lists default page 1/pageSize 20, maximum 100; stable createdAt then id ascending. Invalid part/pagination returns 422. Starting again creates a distinct attempt; retrying submit never creates an attempt.

## DTOs and Internal Interfaces
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- `QuestionPublic`: `{id,prompt,type:"single_choice",position,options:[{id,label,text}],audioUrl?,passage?}`. Excludes answer keys, isCorrect, explanation and pre-answer transcripts.
- `AttemptPublic`: `{id,kind,targetId,contentVersion,status,questions:[QuestionPublic],answers:[{questionId,selectedOptionId}],startedAt,submittedAt,result?}`. Unsubmitted result is omitted; submitted result is immutable.
- Lesson result: `{attemptId,correctCount,totalCount,accuracy,feedback:[{questionId,selectedOptionId,correctOptionId,isCorrect,explanation}]}`. Unanswered selectedOptionId=null and isCorrect=false; every item appears once in fixed order.
- Diagnostic result adds FG03's skillResults/startingStage/weakSkills/scoringVersion. Return the stored complete result, not a partially reconstructed current-rule result.
- Grader is server-only: `grade(items,savedAnswers,serverKeys)` returns counts/itemResults or a validation error for corrupt membership/keys. Keys are read via a privileged FG02 service, never a client DTO.
- Attempt creation accepts an approved FG03 diagnostic descriptor or FG02 lesson descriptor; both use one shared item/persistence service. The target must remain valid through the membership transaction.
- Save and submit lock the same attempt row. Submit writes all grade/feedback/placement data and final state atomically. Existing attempts remain readable after archival; published learner discovery does not expose archived content.
- Final OpenAPI schemas must enumerate required/nullable fields, reject unknown grade/key fields, specify bounds and examples, and test actual serializers. This document is a proposed contract, not generated OpenAPI validation evidence.
