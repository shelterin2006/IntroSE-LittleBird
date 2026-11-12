# FG02 Quickstart and Validation Guide
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Current Design Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

From repository `src/`:

```bash
SPECIFY_FEATURE_DIRECTORY=specs/002-fg02-content-management bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec
```

Expected: resolve this feature's spec/plan/design artifacts. This is not application acceptance. Review [spec.md](spec.md), [data-model.md](data-model.md), and [contracts/http.md](contracts/http.md).

## Runtime Prerequisites
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Approve Jira, dependency/layout/media ADRs and final OpenAPI. Implement aligned manifests, auth guards, disposable PostgreSQL/migrations, server/frontend startup and test commands before executing scenarios. No such application commands are claimed available now. Use local noncommitted admin/learner credentials and approved playable original/licensed audio.

## Acceptance Runbook After Implementation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. As admin create Listening/Reading drafts, each with three valid single-choice questions. Reload through admin detail: all saved values remain; learner lists contain neither draft.
2. Try empty publication, mismatched part/skill, absent audio, missing keys/explanations, foreign correct option and duplicate ordering/slug: expect 409/422 with no partial publication.
3. Publish valid content: learner discovery succeeds but pre-submit DTOs/network responses contain no keys, correctness or explanations.
4. Attempt authoring as guest/learner: expect 401/403. Attempt direct edits/deletion of published content: expect 409.
5. Start an FG04 attempt then archive lesson: no new start allowed; existing attempt still resumes/submits with original content. Repeat with start/archive race: no partial memberships.
6. Delete unreferenced draft: 204; delete referenced material: conflict. Create a distinct replacement draft/version without altering historic results.
7. Verify loading/empty/permission/save-failure/retry UI, keyboard/focus, ≥4.5:1 contrast, Vietnamese-capable text and desktop browsers/1280×800/1024-width behavior. Record actual versions/platform gaps.

Attach exact test/setup commands and observed outcomes under `docs/test/`. Markdown or prerequisite success is not runtime/content approval.
