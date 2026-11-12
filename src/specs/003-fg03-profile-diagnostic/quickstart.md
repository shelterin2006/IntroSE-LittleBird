# FG03 Quickstart and Validation Guide
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Current Design Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

From repository `src/`:

```bash
SPECIFY_FEATURE_DIRECTORY=specs/003-fg03-profile-diagnostic bash .specify/scripts/bash/check-prerequisites.sh --json --require-spec
```

Expected: feature paths/artifacts resolve. Review [spec.md](spec.md), [data-model.md](data-model.md), and [contracts/http.md](contracts/http.md); prerequisite success does not prove the app exists.

## Runtime Prerequisites
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Approve assigned Jira, diagnostic scope/thresholds/audio, dependencies and shared transaction contracts. Implement actual manifests/setup/migration/test/seed commands and document them before runtime checks.
Use a disposable development/test database, configured local demo passwords, FG01 identity, FG02 published content and FG04 attempt service. No runnable application seed/start command exists in this draft.

## Acceptance Runbook After Implementation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Initialize samples twice: expect two fixture lessons, six questions, one diagnostic and reproducible fresh/in-progress/submitted scenarios without duplicates; nonfixture learner data remains intact.
2. Test production or missing environment/password configuration: initialization refuses before writes. Use a test double/disposable target to prove this, never run destructive checks against production.
3. Edit/reload profile and goals: expect persistence. Test name/target/time/avatar limits, optional valid date and cross-user access: expect field errors or denial without data changes.
4. Start diagnostic, save several selections, reload, complete and submit with a known correct/incorrect/unanswered pattern. Expect exact stored counts/skill results/internal-guidance label.
5. Use synthetic test sets at exact 40%, 70% overall and 60% per-skill boundaries; compare unrounded ratios. The six-item fixture alone is insufficient to express all boundaries.
6. Repeat submission/read after changing the proposed active rule version in a disposable environment: the historic stored result/version stays unchanged. Simulate placement-persistence failure: finalization rolls back completely.
7. Verify no-current diagnostic, archived diagnostic/source lesson, unavailable audio, interrupted-save/retry, foreign-user access and archived existing-attempt resume.
8. Verify desktop browsers, keyboard/focus, ≥4.5:1 contrast, ≥24px question/answer text, Vietnamese names and no horizontal scrolling at 1024px width. Record actual browser/OS/viewport and audio outcomes.

Store exact implemented commands and expected/actual test evidence under `docs/test/`; no educational validation or runtime pass is claimed here.
