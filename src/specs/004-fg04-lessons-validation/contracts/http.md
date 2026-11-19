# FG04 HTTP, Content, Attempt and Grading Contracts
Performed by: OpenCode (original draft), Codex (contract revision) | Reviewed by: Pending peer review | Edited by: Codex

**Revised:** 2026-11-18. Contract for the database-free grouped Question Engine implementation; PostgreSQL/FG02/FG03 production integration and owner review remain pending.

## Common Protocol
Performed by: OpenCode (original draft), Codex (contract revision) | Reviewed by: Pending peer review | Edited by: Codex

Prefix `/api/v1`; active FG01 learner identity; FG01 CSRF enforcement on mutations. Success `{data:...}`; list adds `meta:{page,pageSize,total}`; error `{error:{code,message,fields?,requestId}}`. Auth/ownership validation precedes private-resource details.

401 missing/expired identity; 403 nonlearner/CSRF denial under FG01; 404 missing/non-owned attempt or unpublished/archived new-start target; 409 post-submit write; 400 malformed/unknown/protected request fields; 422 invalid part/pagination/selection/content descriptor; 503 retryable required-resource/dependency unavailability. Do not expose storage/authoring secrets in error details. Repeated start creates a distinct lesson attempt, while replayed submit returns its original result.

## Endpoints
Performed by: OpenCode (original draft), Codex (contract revision) | Reviewed by: Pending peer review | Edited by: Codex

| Method / path | Input | Response / status |
| --- | --- | --- |
| GET /lessons | page?,pageSize?,toeicPart? | Published `{id,title,description,toeicPart,skill,version}` summaries; 200 |
| GET /lessons/{id} | None | Lesson summary + ordered groups:[GroupPublic]; 200, published only |
| POST /lessons/{id}/attempts | Empty | AttemptPublic; 201 |
| GET /attempts/{id} | None | Owned AttemptPublic; 200 |
| PUT /attempts/{id}/answers/{questionId} | `{selectedOptionId}` only | `{questionId,selectedOptionId}`; 200 |
| POST /attempts/{id}/submit | Empty; no grade/answer array | Complete stored result, including repeat; 200 |
| GET /attempts/{id}/resources/{resourceId} | Required version query | Authorized original-version resource payload/media delivery; 200, 404 outside membership/non-owned, 409 protected review resource before submission, 503 temporary unavailable |

Resource-delivery transport, MIME allowlist, approved origins and range-request handling need final FG02/security review. The route must validate owner, original resource version/membership and visibility before returning any payload/redirect. It must not proxy arbitrary client URLs; redirects cannot point to an unguarded transcript/answer blob. Published preview resources likewise must satisfy active-content projection rules and carry no review data.

Lists default page=1/pageSize=20, maximum=100; stable createdAt then id ascending. toeicPart is 1-7. Invalid pagination/part returns 422. IDs are UUID references; versions are positive integers; positions are positive and unique within their ordered collection. Text bounds reuse the implemented FG02 limits: title 200, description 4,000, prompt/passage 20,000, explanation 10,000 and option text 2,000 Unicode code points. FG04 additionally proposes topic 200, skill tag/resource role 100, instructions/resource descriptions 4,000 and access references 2,000; these new limits remain pending shared contract review. Resource bytes, MIME allowlist, range behavior and URL-origin limits remain pending FG02/security review and therefore are not represented as accepted production bounds.

Machine-readable drafts are [fg04.openapi.yaml](fg04.openapi.yaml) and [fg04-result.schema.json](fg04-result.schema.json). Both reject unknown object fields. Conditional Part/group rules that JSON Schema cannot express cleanly remain enforced by the server validator and serializer contract tests.

Representative request examples are an empty start/submit body (`{}` or no body) and a save body `{"selectedOptionId":"<original option UUID>"}`. Requests such as `{"selectedOptionId":"...","isCorrect":true}`, `{"score":990}` or client-supplied practiceScoreEstimate fields are rejected rather than ignored. An assessed category has numeric accuracy; a category absent from immutable membership is `{assessmentStatus:"not_assessed",totalCount:0,correctCount:0,incorrectAnsweredCount:0,unansweredCount:0,accuracy:null}`.

## Learner DTOs and Visibility
Performed by: OpenCode (original draft), Codex (contract revision) | Reviewed by: Pending peer review | Edited by: Codex

Fields below are required unless marked `?`. Nullable is distinct from omission. No protected field is set to null as a substitute for active projection: it must be absent. Structural option counts and format combinations follow spec.md.

- ResourcePublic: `{id,version,kind,role,order,accessRef,description?}` with kind audio/photo/graphic/passage/document. Passage/document descriptors include their safe ordered structure/markers; protected transcript/evidence fields do not appear. Description/metadata must not reveal answers. Reuse one descriptor per shared resource identity/version.
- GroupPublic: `{id,version,toeicPart,format,convention,position,instructions?,resources:[ResourcePublic],questions:[QuestionPublic],sourceGroup?}`. convention is standard/instructional_subset; sourceGroup is required for subset and identifies original group/version. Ordered resources/questions and stable references preserve group relationships; no incomplete standard group is accepted.
- QuestionPublic: `{id,version,groupId,position,skill,toeicPart,format,answerType:"SINGLE_CHOICE",level,levelName,topic,skillTags,options:[OptionPublic],resourceRefs:[{id,version}],prompt?,instructions?,blankRef?,insertionPositions?}`. level is the integer 1-10 and levelName is its canonical display name. Parts 3-7 require prompt. Parts 1/2 permit neutral directions only; spoken question/option text is excluded. Parts 5/6 require blankRef; insertion requires four valid distinct positions with choice mappings.
- OptionPublic: `{id,label,text?}`. Part 2 exactly A-C; all others A-D. For Parts 1/2 text is omitted, not the spoken description/response. Parts 3-7 require nonempty text, including full sentences or insertion-position labels where applicable.
- AttemptPublic: `{id,kind,targetId,contentVersion,playbackPolicy,status,groups:[GroupPublic],answers:[{questionId,selectedOptionId}],startedAt,submittedAt,result?}`. playbackPolicy is unlimited/restricted and is copied from the immutable attempt manifest so the client never invents a mode. status is in_progress/submitted; submittedAt=null while active, UTC timestamp when submitted. Saved-answer rows always contain nonnull valid option IDs; unanswered has no answer row. result omitted while active, required when submitted. Review projection is separate from active GroupPublic fields.

Never return answer keys, correctness, explanation, transcript, evidence, private rights/review notes or spoken Part 1/2 text in active lesson/group/question/resource DTOs. No per-question duplicate audio/passage payload is needed. Server-only originals cannot be serialized directly. Cache responses by authorization/attempt/state/version as applicable; do not reuse submitted review responses for public discovery or another active attempt. Scope review metadata/media accordingly and inspect nested metadata/filenames/alternative descriptions for leakage.

## Final Result Contract
Performed by: OpenCode (original draft), Codex (contract revision) | Reviewed by: Pending peer review | Edited by: Codex

Proposed grouped result schemaVersion=1 is the initial reviewed shape to be finalized, not a deployed schema migration claim.

`{schemaVersion,attemptId,totalCount,correctCount,incorrectAnsweredCount,unansweredCount,accuracy,skillResults:[CategoryResult],partResults:[CategoryResult],feedback:[ItemFeedback],practiceScoreEstimate,startingStage?,weakSkills?,scoringVersion?}`.

- Counts are nonnegative integers; correct + incorrect answered + unanswered = total. Total equals immutable question membership, not group count. Overall total>0. Accuracy uses exact counts before display rounding to at most two decimals; no official TOEIC scaled score.
- CategoryResult contains `{skill? OR toeicPart?,assessmentStatus,totalCount,correctCount,incorrectAnsweredCount,unansweredCount,accuracy}`; exactly one category discriminator. skillResults has listening/reading entries; partResults has Parts 1-7 in order. Absent membership means not_assessed, all counts=0 and accuracy=null; assessed requires total>0, including an all-unanswered category with accuracy=0. Each array's counts reconcile to overall counts.
- ItemFeedback: `{questionId,questionVersion,groupId,groupVersion,skill,toeicPart,selectedOptionId,correctOptionId,isCorrect,outcome,explanation,reviewResourceRefs:[{id,version}],evidence?}`. selectedOptionId nullable only for unanswered; isCorrect=false then. outcome is correct/incorrect_answered/unanswered. Exactly one entry per question in original global order.
- Review resources include the original Listening transcripts, Part 1 descriptions/Part 2 spoken question/responses, original passages and conditional evidence/annotations, only after submission for the owner. Correct answer text is resolved from original options/resources, not current content. Reading evidence references original passage/sentence/marker positions.
- Diagnostic adds FG03 startingStage/weakSkills/scoringVersion; its existing skillResults is extended by agreement, not duplicated with contradictory counts. FG03 placement uses exact ratios. Both read and replay return the stored complete original snapshot; never recalculate against current rules.
- practiceScoreEstimate contains `{status,methodVersion,testFormId?,conversionTableVersion?,policyVersion?,skills:[SkillEstimate],estimatedTotalScore?,unavailableReason?}`. Each SkillEstimate contains skill/status/sampleCount/correctCount/raw100?/estimatedScore?/extrapolated/unavailableReason?. The server always returns an explicit status; unavailable estimation never blocks base grading. A combined total is present only when both same-assessment skill estimates are available.

## Internal Content, Validation and Transaction Interfaces
Performed by: OpenCode (original draft), Codex (contract revision) | Reviewed by: Pending peer review | Edited by: Codex

FG02 supplies privileged immutable lesson/group/question/resource descriptors including all content-contract fields from spec.md, exactly one key per question/version, transcripts/explanations/evidence, rights/review records and publication/availability. Public descriptors are projections, not the authoring contract. FG04 validates supported structure/required resources/group completeness before start and refuses invalid input; human quality review/publication remains FG02-owned.

Attempt creation accepts an approved FG02 lesson or FG03 diagnostic descriptor with explicit ordered groups, complete membership/declared subsets, resource versions and playback policy. Source lesson/diagnostic availability remains valid through the membership transaction. The approved diagnostic playback policy is required for diagnostic acceptance; FG04 does not invent one.

The server-only grader `grade(items,savedAnswers,serverKeys)` returns exact counts/item outcomes or a corrupt-input error. Format changes presentation, not correctness comparison. No grading endpoint accepts keys, correctness or a score from the learner. Keys are read through privileged original-version content access.

Start uses a transaction-scoped content reader and shared target/source locks in deterministic order. Save and submit lock the same attempt row. Submit derives all aggregates, invokes FG03's pure placement extension if diagnostic, and persists base feedback/placement/counts/state with transaction-scoped repositories in one commit. Any failure rolls back every finalization write. Production must not use test identity/memory-storage wiring.

## Compatibility and Required Review
Performed by: OpenCode (original draft), Codex (contract revision) | Reviewed by: Pending peer review | Edited by: Codex

Existing flat `questions`, `type:"single_choice"`, per-question `audioUrl`/`passage` and always-text options cannot express this engine. This proposal replaces them with groups/resources, format and answerType; no production consumer compatibility is claimed. Finalize OpenAPI required/nullable/conditional fields, enum/length/media bounds and examples, and validate actual Go serializers before implementation acceptance.

FG02 must separately extend QuestionWrite and publication/resource/history contracts. FG03 must separately review group membership, playback policy and additive skillResults fields. Existing ownership, grading, archival and atomicity contracts remain. Schema and interface approval are pending; this file creates no extra content-authoring API.
