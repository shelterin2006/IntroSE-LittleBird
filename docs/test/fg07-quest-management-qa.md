# FG07 Quest Management QA

Performed by: Codex | Reviewed by: Pending team review | Edited by: Codex

Task [TASK-54](https://nguyendiepthan.atlassian.net/browse/TASK-54). Scope covers the
administrator and learner flows under the existing staging QA flag.
The [22 learner regression cases](fg07-quest-ui-staging.md)
cover navigation, delayed results, replay, and session isolation. This checklist
adds authoring and database lifecycle cases. Use synthetic accounts and lessons.

## Local setup

Performed by: Codex | Reviewed by: Pending team review | Edited by: Codex

Run the staging QA configuration locally with a disposable PostgreSQL database.
Apply the normal migrations, then start the API with
`APP_ENV=staging FG07_STAGING_QA_ENABLED=true` and real sessions. Create distinct,
published graded lessons for the prerequisite and each checkpoint. Use two learner
sessions and one admin session. Pick lessons accessible to both learners. Open
**Quests** from the admin navigation or the learner map.

- In `src/`, set `TEST_DATABASE_URL` for isolated test databases and run
  `go vet ./...`, `go test -race -count=1 ./...`, and `go build ./...`.
- In `src/client/`, run `npm ci`, `npm run typecheck`, `npm test`, and
  `npm run build`. The client tests include the learner regression fixtures.
- Verify the real admin and learner routes at 1280 × 800 and 1024 × 800.
  Use a separate learner context to check ownership.

## Acceptance cases

Performed by: Codex | Reviewed by: Pending team review | Edited by: Codex

| ID | Exercise | Expected result |
| --- | --- | --- |
| ADM-Q07-01 | Open the empty catalog with published graded lessons. Save a title, prerequisite, checkpoint list and optional badge. Reload and reopen the draft. | Catalog and form match stored values. The draft stays hidden from learners. |
| ADM-Q07-02 | Add, reorder and remove checkpoints. Use distinct lessons and vary the checkpoint score and replay settings. | The saved order, score and replay settings survive reload. Each checkpoint requires the preceding one. |
| ADM-Q07-03 | Try blank/oversized titles, an empty/oversized checkpoint list, duplicate lesson IDs, an absent lesson, or scores outside the allowed integer ranges. | The request is rejected without a partial quest write. Activation accepts 0–100. Checkpoints accept 1–100. |
| ADM-Q07-04 | Save a draft, then archive a linked lesson before publication. Replace it with a valid lesson and publish. | Publication is denied while the dependency is unavailable. An updated draft can publish with valid lesson references. |
| ADM-Q07-05 | Retry a lost create response. Open the draft in two tabs and save with the same version. Try updating checkpoints after publication. | Matching create retry reuses the draft. One concurrent edit is accepted. The other editor reloads before saving. Published checkpoint structure is read-only. |
| ADM-Q07-06 | Use guest, learner and cross-site requests against protected admin endpoints. Disable the staging QA flag and retry. | The requests are denied or the route is unavailable, with no catalog writes. |
| ADM-Q07-07 | Upgrade a database with an existing catalog. Attempt a downgrade with an archived quest. | Existing quests stay published and are editable even without an activation rule. New catalog positions are distinct. The downgrade refuses to expose archived or draft content. |
| LRN-Q07-01 | Check the learner Quest Log before and after publication. Submit below target, then meet the threshold. Also try a zero-percent rule with no submission and after a graded submission. | The worker assigns only published quests to eligible learners. Prior qualifying results are accepted. A zero-percent rule still requires a stored result. |
| LRN-Q07-02 | Open Quest via keyboard, check the pass threshold, attempt the second checkpoint early, and finish both ordered checkpoints. Visit the linked lesson directly as a control. | The locked checkpoint cannot start. A graded, quest-bound attempt controls completion. Standalone attempts do not count toward checkpoints. |
| LRN-Q07-03 | Archive while a learner has an active checkpoint. Submit the checkpoint and reload Quest. Meet the prerequisite with another learner after archival. | Existing assignments and outcomes survive. The second learner cannot receive the archived quest. |
| LRN-Q07-04 | Submit twice, replay an allowed checkpoint, try a forbidden replay, reload and try the stored attempt as another learner. | Exactly one badge is confirmed. Replay uses a new attempt and preserves completion. Foreign attempts remain private. |

## Evidence and release scope

Performed by: Codex | Reviewed by: Pending team review | Edited by: Codex

`admin_quests_test.go` covers validation. `fg07_management_test.go` covers real HTTP
sessions, concurrent edits, persistence and the worker.
`activation_test.go` and `migration_test.go` cover stale activation candidates and
legacy data. `quest-activation.test.tsx` and `quest-contract-v0.test.ts` cover the
admin flow, create retry and learner score display contract.

Local run on December 17, 2026 (ICT), macOS with Node 24.22.2, Go 1.27.5 and
disposable PostgreSQL 18. Client typecheck, 428 tests, and Vite build passed.
Go vet, the PostgreSQL-backed race suite across 35 packages, and Go build passed.
Chrome 159 completed the admin and learner lifecycle at 1280 × 800 and
1024 × 800 without console errors. The test covered keyboard start, draft
persistence, publication, archival, ordered checkpoint completion and the
badge after reload. Five sampled rule mutations triggered the expected test failures.

- [Published quest in the admin catalog](evidence/fg07-quest-management/admin-published-1280.png)
- [Learner's completed quest and badge](evidence/fg07-quest-management/learner-completed-1024.png)

The staging QA contract uses the existing Quest reward ledger for completion
badges. Official XP and World access rules remain part of
[D1–D3 approval](../../src/specs/006-fg07-quest-ui/spec.md#contract-decisions-for-clarification).
