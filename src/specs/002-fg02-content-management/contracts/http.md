# FG02 HTTP and Content Service Contracts
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Common Protocol
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

All paths use `/api/v1`; JSON `{data:...}`, errors `{error:{code,message,fields?,requestId}}`. Auth/CSRF follows [FG01 contract](../../001-fg01-auth-rbac/contracts/http.md). Every route below requires admin; guest 401, learner 403. Lists add `meta:{page,pageSize,total}`; defaults 1/20, max 100; order by createdAt then id ascending.

Creation 201, read/update/action 200, delete 204; malformed JSON 400, missing ID 404, duplicate slug or invalid lifecycle 409, invalid field/publication 422. Strictly validate fields against the [data model](../data-model.md).

## Endpoints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Method / path | Input | Response data |
| --- | --- | --- |
| GET /admin/lessons | page?, pageSize?, status? | Authoring lesson summary list |
| GET /admin/lessons/{id} | None | Authoring lesson including ordered questions/options/keys/explanations |
| POST /admin/lessons | slug,title,description,toeicPart,skill | Draft lesson with id/version=1/status |
| PATCH /admin/lessons/{id} | Editable lesson fields; draft only | Updated lesson |
| DELETE /admin/lessons/{id} | None | 204; unreferenced draft only |
| POST /admin/lessons/{id}/questions | QuestionWrite | Authoring question with assigned option IDs |
| PATCH /admin/questions/{id} | Complete QuestionWrite; draft only | Updated authoring question |
| DELETE /admin/questions/{id} | None | 204; unreferenced draft only |
| POST /admin/lessons/{id}/publish | Empty | Published lesson after complete validation |
| POST /admin/lessons/{id}/archive | Empty | Archived lesson |

`QuestionWrite`: `{prompt,position,type:"single_choice",options:[{label,text}],correctOptionLabel,explanation,audioUrl?,passage?}`. Correct option labels resolve only within the newly saved question. All option/key replacement occurs atomically; no published question may change. Optional type defaults to single_choice; other types are rejected.

## Publication and Consumer Boundary
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Review addition of `GET /admin/lessons/{id}` with shared OpenAPI: forms need draft retrieval after reload, not learner endpoints.
- Authoring DTOs can expose keys only behind admin guards. Public content readers return `{id,prompt,type,position,options:[{id,label,text}],audioUrl?,passage?}`, never explanations/keys/correctness.
- Server-only key reader is available to FG04 grading; no browser-callable key endpoint.
- Replacement: create a new draft with new slug/ID, then assign next version through a reviewed service/provisioning workflow. No arbitrary client mutation of published version/status/creator is accepted.
- Audio allows reviewed HTTPS origins/local fixture paths; reject other schemes/hosts and never fetch/proxy arbitrary URLs. Record media licensing with fixtures.
- Publish/archive and attempt start share locking semantics; missing/ineligible publication errors return field details without leaking private content.
