# FG04 Quickstart and Validation Guide
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Current Design Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

From repository `src/`:

```bash
SPECIFY_FEATURE_DIRECTORY=specs/004-fg04-lessons-validation bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec
```

Expected: feature's spec/plan/artifacts resolve. Review [spec.md](spec.md), [data-model.md](data-model.md), and [contracts/http.md](contracts/http.md). This does not execute an application.

## Runtime Prerequisites
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Approve Jira, baseline dependency/layout choices, final contracts and database locking rules. Implement manifests, disposable database/migrations, frontend/backend startup, grading/integration/browser test commands; record those actual commands before acceptance.
FG01 identity and FG02 publishable fixtures must exist; FG03 supplies diagnostic placement extension. Current static preview is not this full-stack app.

## Acceptance Runbook After Implementation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Browse published lessons and part filters: stable pagination/order, no drafts/archives. Open both fixture lessons and verify text/audio and loading/empty/error states.
2. Start a lesson, save selections, reload and confirm saved values. Reject foreign option/question and foreign-user read/write without disclosure or changes.
3. Inspect pre-submit payloads/browser assets/logs: no keys/explanations/correctness; client-supplied grades/keys are rejected.
4. Submit known correct/incorrect/unanswered patterns: counts match, all items have feedback and unanswered=false correctness. Identical inputs in lesson and diagnostic produce identical base grades.
5. Send concurrent submissions: one stored result, matching responses. Race save/submit: either the committed save is included or save is rejected; no inconsistent grade or post-finalization write.
6. Force result/placement persistence failure: entire submission rolls back, retry succeeds once. Reload after scoring-rule changes returns original stored results.
7. Race start/archive: valid complete original membership or clean rejection. Existing archived-content attempts resume normally; no new attempt starts.
8. Verify latest two desktop browser versions where available, 1280×800 and 1024-width usability, ≥24px question/answer text, ≥4.5:1 contrast, visible keyboard focus, noncolour-only status and understandable failed-save/retry states.

Record exact commands, OS/browser/viewport, audio behavior, expected/actual outcomes and concurrency evidence under `docs/test/`. No runtime/concurrency/performance result is claimed by this plan.
