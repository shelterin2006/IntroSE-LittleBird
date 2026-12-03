# Tasks: FG07 Quest UI

**Branch** `feat/fg07-quest-ui` · **Task** U06 · **Owner** Sử Trường Giang

**Inputs** [Specification](spec.md) · [Plan](plan.md) · [Research](research.md) · [Data model](data-model.md) · [UI contract](contracts/quest-ui.md) · [Acceptance matrix](quickstart.md#acceptance-matrix)

**Tests** Use the existing Vitest and React Testing Library setup. Colocate unit tests with business logic. The acceptance matrix links each AC to unit, component, and Staging checks.

**Implementation status (2026-12-02)** The opted-in `fg07-dev/v0` flow runs with real FG01 sessions and PostgreSQL. T003 awaits owner approval of D1–D3. T010, T020, T022 and the official bindings still await approved contract verification. T001, T024 and T026 cover the remaining review and Figma gates. T025 has 0/22 scenarios run on Staging. The prior clean lockfile and fixture evidence is preserved. [Reviewed sources](spec.md#source-evidence-review) · [Fixture evidence](../../../docs/test/fg07-quest-ui-fixture-evidence.md#clean-lockfile-revalidation) · [Development evidence](../../../docs/test/fg07-quest-ui-development-evidence.md)

## Phase 1 — Setup and Requirements Review

- [ ] T001 [P] Review the requirements and all 22 acceptance scenarios in `src/specs/006-fg07-quest-ui/spec.md`. The reviewer records findings and marks accepted items in `src/specs/006-fg07-quest-ui/checklists/quest-ui-review.md`.
- [X] T002 [P] Prepare the synthetic, test-only Quest fixtures from the Quickstart catalog in `src/client/features/quests/test/fixtures.ts` for empty, mixed-order, error, replay, pending, late-outcome, and identity-switch cases.
- [ ] T003 Record owner approval and source links for D1–D3 in `src/specs/006-fg07-quest-ui/spec.md` and reflect the approved read, checkpoint actions and outcome evidence in `src/specs/006-fg07-quest-ui/contracts/quest-ui.md`. This task awaits the FG07 and upstream owners.

## Phase 2 — Foundational Client Work

- [X] T004 Define the client Quest projection and read states in `src/client/features/quests/quest-state.ts` from `src/specs/006-fg07-quest-ui/data-model.md`. Keep the last confirmed state separate from the relevant submission outcome and retain supplied checkpoint order.
- [X] T005 [P] Add the opt-in request scope in `src/client/shared/api.ts`. Verify credentialed request behavior, current 401 handling and suppression of a stale unauthorized event in `src/client/shared/api.test.ts`.
- [X] T006 [P] Expose an active session generation in `src/client/features/auth/auth-context.tsx` and cover expiry, logout, account changes and re-login to the same account in `src/client/features/auth/auth-context.test.tsx`.
- [X] T007 Implement the scoped read lifecycle in `src/client/features/quests/use-quest.ts`. In `src/client/features/quests/use-quest.test.tsx`, cover entry and remount, cancellation or discard on cleanup, and a Retry that only repeats the read. Use the test read boundary while the live adapter awaits approval.
- [ ] T008 Implement the owner-scoped read and normalization through `request()` in `src/client/features/quests/quest-api.ts` after T003. Verify approved payloads, missing required evidence, unsupported actions and unsafe references in `src/client/features/quests/quest-api.test.ts`.

## Phase 3 — US1 Find and Open the Next Checkpoint (P1, MVP)

**Independent test** Open Quest from the map with the mixed fixture. Check order, status text, available destinations and lock reasons. Repeat with confirmed empty, read failure and recovery, unavailable destination and keyboard-only use (AC1-01–AC1-09).

- [X] T009 [P] [US1] Cover supplied order, item state, action eligibility, lock reasons, valid empty data and unavailable destinations in `src/client/features/quests/quest-state.test.ts` (AC1-01–AC1-08).
- [ ] T010 [P] [US1] Cover map entry, list and detail, approved Start/Continue, loading and Retry, lock reasons, unavailable recovery, keyboard and status text in `src/client/features/quests/quest-page.test.tsx` (AC1-01–AC1-09).
- [X] T011 [US1] Map validated state and permissions to text labels and supported actions in `src/client/features/quests/quest-state.ts`. Withhold launches for locked or unverified choices.
- [X] T012 [US1] Build the list and ordered checkpoint view in `src/client/features/quests/quest-page.tsx` with shared `StatusBanner`, design tokens, visible focus and text labels in `src/client/styles.css`.
- [X] T013 [US1] Register `/learn/quests` under learner `RequireRole` and `AppShell` in `src/client/app.tsx`. Add the one-action map entry in `src/client/features/world/WorldMap.tsx` outside the map data-ready branch. The development link is opt-in. The registered route test verifies keyboard entry even when the Map read fails.
- [ ] T014 [US1] Integrate approved lesson and attempt references and the validated Quest return path in `src/client/features/lessons/LessonStudy.tsx` and `src/client/features/lessons/AttemptStudy.tsx`. Add route-context regression cases in their existing `src/client/features/lessons/LessonStudy.test.tsx` and `src/client/features/lessons/AttemptStudy.test.tsx`.

## Phase 4 — US2 Recover and See Confirmed Outcomes (P1)

**Independent test** Use a seeded checkpoint and directed read replies. Exercise return and reload, a lost reply with pending or definitive status, a replay, and late or reordered grant and unlock evidence (AC2-01–AC2-10).

- [X] T015 [P] [US2] Cover attempt correlation, pending versus confirmed incomplete, freshness, independent grants and unlocks, and replay deduplication in `src/client/features/quests/quest-state.test.ts`. Cover return and Check status as read-only triggers in `src/client/features/quests/use-quest.test.tsx`.
- [X] T016 [P] [US2] Exercise reload and return, lost reply outcomes, result replay versus activity replay, and delayed or reordered updates in `src/client/features/quests/quest-page.test.tsx` (AC2-01–AC2-10).
- [ ] T017 [US2] Reconcile the relevant attempt against approved freshness evidence in `src/client/features/quests/quest-state.ts`. Retain the confirmed state during pending verification and present each confirmed outcome once per approved identity.
- [ ] T018 [US2] Wire activity return and the approved submit handoff to a current Quest read in `src/client/features/quests/use-quest.ts` and `src/client/features/lessons/AttemptStudy.tsx`. Enforce Quest replay permissions and cover the handoff in `src/client/features/lessons/AttemptStudy.test.tsx`.
- [X] T019 [US2] Display pending, confirmed incomplete, and verified outcomes with the permitted next action or Return to map in `src/client/features/quests/quest-page.tsx`. Keep Check status read-only.

## Phase 5 — US3 Keep Quest Activity Private (P1)

**Independent test** Use two learner sessions and a denied or absent reference. Expire the current session, then resolve the previous learner's deferred success or 401 after a new sign-in (AC3-01–AC3-03).

- [ ] T020 [P] [US3] Cover session and read generation fencing, fresh-session restoration and private reference denial in `src/client/features/quests/use-quest.test.tsx` and `src/client/features/quests/quest-api.test.ts`.
- [X] T021 [P] [US3] Cover current expiry, denied or absent references, and stale success and 401 after account switch using the real auth guard and request wrapper with deferred fetch in `src/client/features/quests/quest-page.test.tsx` (AC3-01–AC3-03).
- [ ] T022 [US3] Clear prior snapshots, pending actions and announcements at session changes in `src/client/features/quests/use-quest.ts`. Apply generic non-disclosing denial and allow a fresh authorized read after sign-in in `src/client/features/quests/quest-page.tsx`. Verify server ownership and action enforcement through the approved integration.

## Phase 6 — Cross-Cutting Validation and Delivery

- [X] T023 Run the targeted and full client checks from `src/specs/006-fg07-quest-ui/quickstart.md` in `src/client/package.json`'s Node 24.22.x baseline and record command outcomes for the task PR in `docs/test/fg07-quest-ui-fixture-evidence.md`.
- [ ] T024 Prepare the task PR targeting `staging` using `.github/PULL_REQUEST_TEMPLATE.md`. Link the Jira task, requirement review, unit and component results, and Staging evidence or blockers. Request independent review.
- [ ] T025 Run the 22 contract-backed Staging scenarios after deployment with the required services, fixtures and authorized QA accounts. Record browser, viewport, deployed commit, contract version, sanitized outcomes and blockers in `docs/test/fg07-quest-ui-staging.md` and link the report from the PR.

## Dependencies and Execution Order

```mermaid
flowchart TD
    Review["Reviewer checklist"] --> Delivery["PR and Staging acceptance"]
    Fixtures["Synthetic fixtures"] --> Foundation["Client state and request foundation"]
    Approval["D1–D3 owner approval"] --> Adapter["Approved live adapter"]
    Foundation --> Adapter
    Foundation --> US1["US1 Map, list and checkpoint actions"]
    US1 --> US2["US2 Return, confirmation and replay"]
    US2 --> US3["US3 Session and privacy regression"]
    Adapter --> Delivery
    US3 --> Delivery
```

- T001 and T002 can proceed independently while T003 awaits owners. T008, confirmed route bindings in T014/T018, and T025 depend on the relevant approved D1–D3 evidence.
- T007 uses the shared scope from T005/T006. Each story can be verified with its own fixture set. Integrate the shared Quest state, hook and page in story order to avoid concurrent edits to those files.
- Record findings in the reviewer checklist ahead of PR review and follow the [acceptance matrix](quickstart.md#acceptance-matrix) for live verification.

## Parallel Examples

- **Foundation** — T005 and T006 touch separate request and auth modules. T004 can define internal state while those modules are reviewed.
- **US1** — T009 and T010 can prepare unit expectations and the component harness once T002/T004 are available.
- **US2** — T015 and T016 cover model/hook logic and component behavior in separate files after the US1 test baseline.
- **US3** — T020 and T021 cover session scoping and protected-route integration in separate files after the shared test baseline.

## Implementation Strategy

Deliver the US1 map, list and checkpoint flow first, with the foundational session and permission controls. Add US2 outcome recovery and US3 account-switch regressions as independently testable increments. Use fixtures for local validation and the approved contract and real accounts for Staging acceptance. [Local validation commands](quickstart.md#local-checks) · [Staging prerequisites](quickstart.md#staging-prerequisites)

## Phase 7: Convergence

- [ ] T026 **CRITICAL** Obtain the UI lead's approved Quest Figma design link and record it under `docs/analysis-and-design/` before implementation review, including the keyboard focus and text status designs, per Constitution Code Quality and Maintainability, plan Constitution Check, FR-011 and AC1-09 (missing)
- [X] T027 **CRITICAL** Add step-by-step manual procedures and expected results for the core Quest use cases in `docs/test/fg07-quest-ui-staging.md`. Cover Map and launch, return and reload, lost submit and read-only Retry, replay, independently delayed outcomes, expiry and owner denial. Label the runs, contract version and QA data required for T025 separately from fixture evidence, per Constitution Testing and Validation, FR-001/003/004/005/006/007/008/009/010, AC1-01/02/06, AC2-01/03/07/09 and AC3-01/02/03 (partial)
- [ ] T028 **CRITICAL** Add backend-backed Quest authorization cases to T022 and T025 after T003 and FG07 deployment. With authorized QA accounts, verify an allowed owner read and action, denial of a locked or foreign checkpoint launch, and equivalent generic feedback for foreign, absent and invalid private references. Verify denied operations create no attempt and change no progress, grant or zone access, per Constitution I, FR-002/003/009/010, AC1-06 and AC3-02 (missing)
- [ ] T029 **CRITICAL** Add a regression through the registered App routes after T008/T013/T014. Open Quest from Map inside the learner AppShell and follow Start and Continue to the checkpoint's approved lesson or attempt, including when another attempt is stored by standalone Lesson. Verify Review does not expose Replay for a denied checkpoint, permitted Replay enters the approved activity, and the standalone path keeps its behavior. Exercise Map entry, checkpoint, Retry and next action by keyboard with visible focus and text labels, per FR-001/002/003/008/011, AC1-01/02/09, AC2-07 and SC-001/006 (missing)
- [ ] T030 Scope Quest-origin Lesson/Attempt reads, start, replay, answer writes, submit and recovery to the active authenticated session when wiring T014/T018. Verify that late success and 401 responses from learner A cause no navigation, confirmation or sign-out for learner B. Verify current expiry during submit or confirmation hides private UI and a subsequent sign-in triggers a fresh authorized read. Preserve standalone Lesson/Attempt behavior, per FR-003/005/009, AC2-07, AC3-01/03 and SC-005 (partial)
- [ ] T031 Add route and component cases for reopening a saved Quest checkpoint link and for an activity that becomes unavailable between read and activation. Show the current lock reason and withhold launch for a confirmed locked checkpoint. Give a safe Quest or map return for an unavailable activity and use the same generic message for invalid, foreign and missing private references. Assert no launch from the locked link and no success or outcome change from a denied launch. Wire real decisions after T003/T008/T014, per FR-002/003/005/009/010, AC1-06/08, AC3-02 and SC-002/005 (partial)
- [ ] T032 Extend Quest return and reload tests to assert loading, the same confirmed quest and checkpoint completion, checkpoint order and confirmed outcomes before and after reload. Add an unresolved-attempt remount with an older or unrelated result, and verify that read-only Check status cannot resolve it. Verify the approved owner-scoped attempt handoff in the real flow after T008/T018, per FR-005/006, AC2-01/08 and SC-002/003 (partial)
- [ ] T033 Extend the result tests for reward only, unlock only and both, approved next destinations and map fallback, and restoration of the authorized recovery action after a matching confirmed-incomplete read. Wait for duplicate or older reads to settle and assert one displayed completion and each outcome once with zero additional grant or unlock announcements, per FR-006/007/008, AC2-02/04/05/06/10 and SC-003/004 (partial)
- [ ] T034 Extend the Quest projection and view to distinguish pending from absent outcome evidence and to represent confirmed locked and open zone access. With fixture tests, apply late grant and unlock confirmations in both orders, leave the other outcome pending, replace the same zone's lock reason only when it opens, and expose its approved next action or map fallback. Bind live fields, freshness and stable outcome identities only after T003/T008/T017, per FR-007/008, AC2-09/10 and SC-004 (partial)

### Phase 7 verification · 2026-12-02

Node **24.22.3** passed `npm --prefix src/client test` (90 tests in 16 files), `npm --prefix src/client run typecheck`, and `npm --prefix src/client run build`. Quest fixture data and routes are confined to the test harness. Staging execution remains open in T025.

| Task | Verified | Remaining |
| --- | --- | --- |
| T027 | The [Staging manual procedures](../../../docs/test/fg07-quest-ui-staging.md) cover all 22 ACs with expected results, QA seed and contract requirements, and a separate T025 run record. | Execute under T025 when Staging is ready. |
| T031 | Six [reference tests](../../client/features/quests/quest-references.test.tsx) pass. A saved checkpoint is read again, shows its updated lock reason and withholds launch. Invalid, foreign and absent references show the same generic unavailable state. A Continue target returning 404 offers a map return from AttemptStudy and leaves fixture outcomes unchanged. | Approved saved-reference and Quest-origin Start recovery, plus server authorization and unchanged record evidence under D1/D2, T008/T014 and T028. |
| T032 | The [QuestPage tests](../../client/features/quests/quest-page.test.tsx) verify loading and the same completed Quest, ordered checkpoints and outcomes after activity return and remount. Older and unrelated evidence keeps the unresolved attempt pending across remount and read-only Check status. | Owner-scoped correlation across an actual submit, return and reload under D1 and T008/T018. The test harness supplies the unresolved attempt reference on remount. |
| T033 | The [QuestPage tests](../../client/features/quests/quest-page.test.tsx) cover grant only, unlock only, both, next destinations, map fallback and restored recovery after matching confirmed incomplete. Settled repeat and older reads leave one completion and one of each outcome with no additional grant or unlock live-region message. | Verify the approved next destinations, recovery permission and repeated result identities with the D1–D3 contract. |
| T034 | The [outcome component tests](../../client/features/quests/quest-outcomes.test.tsx) and [projection unit tests](../../client/features/quests/quest-state.test.ts) cover absent versus pending, both arrival orders, a pending sibling outcome, the same zone's lock reason disappearing only on confirmed access, and approved navigation or map fallback. | Bind approved D1/D3 fields, outcome identities and freshness after T003/T008/T017. |

The `fg07-dev/v0` run adds PostgreSQL and registered-route evidence for T028–T034. It verifies ownership and denied writes, standalone regression, saved locks and unavailable activities, return and reload, stale-session responses, and independent outcomes. The checks for the approved contract, Figma, and Staging remain open. [Development run](../../../docs/test/fg07-quest-ui-development-evidence.md#acceptance-trace)

## Phase 8: Convergence

- [X] T035 Scope retained Quest snapshots, submission correlation and freshness checks to the current protected reference as well as the learner session. Add a fixture regression that changes from saved reference A to B without remounting. Assert that A's details and actions disappear during loading or failed reads for B and that B's successful response applies even when its revision is equal to or lower than A's. Verify Retry for the same reference remains read-only and retains only that reference's last confirmed state. The development route applies the v0 scope and freshness rules. Apply the approved D1 rules through T003 and T008 for the official adapter, per plan Read Lifecycle and Confirmed State, FR-004/005/009, AC1-06/08 and AC2-10.

## Phase 9 — Development Foundations

This backlog implements the opted-in `fg07-dev/v0` slice from the [updated plan](plan.md) and [proposed contract](contracts/fg07-dev-v0.md). The approval and Staging dependencies recorded above continue to govern the official integration. Use [Development Integration](quickstart.md#proposed-development-integration) for local execution and capture new evidence separately from the prior fixture results.

1. **Start with T035.** Use `src/client/features/quests/use-quest.ts`, `src/client/features/quests/use-quest.test.tsx`, `src/client/features/quests/quest-references.test.tsx` and `src/client/shared/api.test.ts`. Separate the protected read key from the request counter. Exercise A → B while mounted, loading and read failure, B with an equal or lower revision, and a late 200 or 401. Keep same-scope Retry read-only.
2. **Then run T013.** Add the opt-in route under the real learner AppShell and the keyboard-operable WorldMap link in `src/client/app.tsx` and `src/client/features/world/WorldMap.tsx`. Use an injected reader only inside `src/client/features/quests/quest-route.test.tsx` until T042 binds the real adapter. Verify the link remains available during Map read failure, and both link and route are absent in disabled mode.

- [X] T036 Add the isolated `fg07_dev` schema and versioned up/down migrations in `src/database/dev/fg07/migrations/9001_fg07_dev.up.sql` and `src/database/dev/fg07/migrations/9001_fg07_dev.down.sql`. Requires T035 and T013. Verify in `src/server/modules/quests/dev/migration_test.go` on disposable PostgreSQL that explicit setup creates the dev schema after normal migrations, and that the release migration path never applies it. Enforce positive unique checkpoint positions, one active bound attempt per owner/checkpoint, one intent and evaluation per attempt, separate unique outcome keys by owner and kind, and a nonnegative integer projection revision. [Data model](data-model.md#development-storage-model)
- [X] T037 Implement the idempotent development bootstrap and assignment command in `src/server/cmd/seedfg07dev/main.go` and document the non-secret opt-in placeholders in `.env.example`. Requires T036 and the existing FG04 seed. Verify in `src/server/cmd/seedfg07dev/main_test.go` that it uses published FG04 lesson IDs, resolves `--learner-email` to existing learner accounts, rejects shared or non-development databases and invalid assignments, and preserves learner progress on rerun. Seed ordered prerequisites, qualifying and non-qualifying cases, and explicit replay permissions. [Quickstart](quickstart.md#proposed-development-integration)
- [X] T038 Add decoder and transport test cases in `src/client/features/quests/quest-contract-v0.test.ts` and `src/client/features/quests/quest-api.test.ts`. Requires T035 and T013. Verify a valid versioned scope, ordered and empty snapshots, malformed and wrong-version payloads, invalid or mismatched references and unsupported action targets. Assert bodyless scoped GET for Retry and POST only for explicit authorized actions. [Contract](contracts/fg07-dev-v0.md)

## Phase 10 — US1 Find and Open Checkpoints on Development Data

**Independent test.** Sign in as a learner, open Quest from Map with a keyboard, see PostgreSQL-backed checkpoints in order, launch and continue authorized activities, and verify locked and unavailable items have safe recovery.

- [X] T039 [US1] Implement the version decoder in `src/client/features/quests/quest-contract-v0.ts` and runtime read and launch adapter in `src/client/features/quests/quest-api.ts` using `request()`. Requires T038. Verify its tests pass with a `fg07-dev/v0` envelope, nonnegative safe-integer revisions, normalized read scopes, preserved order, explicit typed attempt targets and generic denial or read-only recovery. Reject unsafe responses before rendering or navigation. Covers AC1-01–AC1-08.
- [X] T040 [US1] Build the owner-scoped PostgreSQL snapshot reader in `src/server/modules/quests/dev/read.go` and `src/server/modules/quests/dev/store.go`. Requires T036 and T037. Verify in `src/server/modules/quests/dev/store_test.go` that the snapshot and revision agree in a read-only transaction, valid empty snapshots work, ordered checkpoints and lock reasons match the seed, and GET leaves progress, attempt, grant and access records unchanged. Covers AC1-01 and AC1-03–AC1-08.
- [X] T041 [US1] Implement the authorized launch service in `src/server/modules/quests/dev/service.go` and isolate transaction-aware FG04 start reuse in `src/server/modules/lessons/attempts/service.go` and `src/server/modules/lessons/persistence/postgres/store.go`. Requires T040. Verify in `src/server/modules/quests/dev/service_test.go` and `src/server/modules/quests/dev/store_test.go` that Start and Replay create and bind one attempt in one transaction, repeated operation IDs reuse the binding, conflicting IDs and locked or unpublished activities are denied without writes, and Continue and Review reuse authorized attempts. Covers AC1-02 and AC1-05–AC1-08.
- [X] T042 [US1] Mount the v0 read and launch endpoints through `src/server/modules/quests/dev/http.go` and `src/server/cmd/api/main.go`. Bind the T013 route to the real adapter in `src/client/app.tsx` and launch from `src/client/features/quests/quest-page.tsx`. Requires T013 and T039–T041. Verify in `src/server/modules/quests/dev/http_test.go` and `src/client/features/quests/quest-route.test.tsx` that loopback and dev opt-ins are enforced, disabled routes remain absent, the Map link works by keyboard even after a Map read error, and a signed-in learner reaches a bound attempt through the typed response. Verify this slice in controlled tests until T043 adds the bound submit guard and T047 passes authorization checks for the full dev flow. Covers AC1-01–AC1-09.

## Phase 11 — US2 Submit, Recover and Confirm Outcomes

**Independent test.** Submit a linked attempt, return and reload with the same confirmed result. Recover a dropped reply without a write from Retry, replay only when allowed, and observe one reward and one unlock as their confirmations arrive independently.

- [X] T043 [US2] Implement bound-attempt intent and submit in `src/server/modules/quests/dev/submit.go` and wire the guarded FG04 Attempt read, save and generic submit check in `src/server/modules/lessons/attempts/http.go` with its service and store. Requires T041 and T042. Verify in `src/server/modules/quests/dev/service_test.go` and `src/server/modules/quests/dev/http_test.go` that submit intent is unique and recorded before FG04 grading, an answer write cannot race accepted submit, reload obtains owner-authorized `questContext`, repeated submit returns its stored FG04 result, and direct generic submit cannot bypass the bound attempt policy. Cover committed, pending, wrong-owner and unbound standalone attempts. Covers AC2-01, AC2-03–AC2-08.
- [X] T044 [US2] Add the bounded committed-result reconciler in `src/server/modules/quests/dev/reconcile.go` and coordinate startup in `src/server/cmd/api/main.go`. Requires T043. Verify in `src/server/modules/quests/dev/reconcile_test.go` and `src/server/modules/quests/dev/store_test.go` that absent or unmatched results keep the exact quest/checkpoint/attempt pending, definitive FG04 results settle against the bound rule version, revision advances in the same transaction as changes, and interruption or restart reprocesses safely. Assert GET performs neither grading nor reconciliation writes. Covers AC2-01, AC2-03–AC2-08 and AC2-10.
- [X] T045 [US2] Add independent reward and zone reconciliation in `src/server/modules/quests/dev/outcomes.go` and project the evidence in `src/server/modules/quests/dev/read.go`. Requires T044. Verify in `src/server/modules/quests/dev/outcomes_test.go`, `src/server/modules/quests/dev/store_test.go` and `src/client/features/quests/quest-outcomes.test.tsx` that reward-first and unlock-first both work, pending differs from absent, a matching lock reason persists until confirmation, eligible Next or Return to map is shown, and duplicate or replayed outcomes issue once without changing FG05 XP or FG06 release access. Covers AC2-02, AC2-06 and AC2-09–AC2-10.
- [X] T046 [US2] Connect the Quest-origin activity return, submit and Replay in `src/client/features/lessons/LessonStudy.tsx`, `src/client/features/lessons/AttemptStudy.tsx`, `src/client/features/lessons/useAttempt.ts` and `src/client/features/quests/quest-api.ts`. Requires T035 and T042–T045. Verify in `src/client/features/lessons/LessonStudy.test.tsx`, `src/client/features/lessons/AttemptStudy.test.tsx` and `src/client/features/quests/quest-page.test.tsx` that saves flush before submit, a reloaded or returning linked attempt uses the verified triple and v0 submit, lost reply leaves pending, Check status stays a GET, replay gets a distinct authorized attempt, and standalone Lesson/Attempt behavior remains intact. Covers AC2-01, AC2-03–AC2-08.

## Phase 12 — US3 Enforce and Verify Learner Isolation

**Independent test.** Use one authenticated learner with an active Quest attempt and a second learner with a different reference. Check expiry and account switch during both reads and activity operations, and confirm that denied operations never modify PostgreSQL.

- [X] T047 [US3] Verify server authorization and release isolation in `src/server/modules/quests/dev/http_test.go` and `src/server/cmd/api/fg07_test.go` using two FG01 learner sessions and disposable PostgreSQL. Requires T042–T045. Assert allowed owner operations, anonymous and admin denial, same-origin write protection, equivalent generic errors for foreign, missing and malformed refs, zero writes on denied actions, and the absence of v0 routes outside dev opt-in. Covers AC1-06, AC3-01 and AC3-02.
- [X] T048 [US3] Cover live client route and activity session regression in `src/client/features/quests/quest-route.test.tsx`, `src/client/features/quests/quest-references.test.tsx`, `src/client/features/lessons/AttemptStudy.test.tsx` and `src/client/shared/api.test.ts`. Requires T035, T046 and T047. Assert that late success and 401 from A cannot change B's data, navigation, confirmations or session after a read, save, submit or replay; repeat across same-account re-login. Verify current expiry hides private state and the next authenticated session performs a fresh scoped read. Covers AC3-01–AC3-03.

## Phase 13 — Local Verification, Owner Review, and Staging

- [X] T049 Run the [local integration guide](quickstart.md#proposed-development-integration) on Node 24.22.x with real Go and disposable PostgreSQL. Record reproducible commands and sanitized evidence in `docs/test/fg07-quest-ui-development-evidence.md`. Requires T046–T048. Verify Vitest, typecheck/build, Go race tests and Go build. Record a result or explicit blocker for all 22 ACs, including browser Map → Quest → Attempt → submit → Quest, reload, keyboard at 1024px and 1280×800, and the two-learner run. Keep fixture results and Staging results in their existing evidence files.
- [X] T050 Prepare the development handoff and replacement guidance in `src/specs/006-fg07-quest-ui/contracts/fg07-dev-v0.md` and link it with the T049 packet in `docs/test/fg07-quest-ui-development-evidence.md`. Requires T049. Verify the packet points to the decoder and service boundaries, proposed D1 freshness and correlation, D2 checkpoint and replay policy, D3 reward and access evidence, design and known blockers. Show the official replacement sequence and identify seeded dev data that remains isolated. Link the independent review through T024. Record owner decisions only when received through T003.

**Development verification (2026-12-02)** T013, T035 and T036–T050 passed in the proposed development scope. Node 24.22.3 passed 112 targeted tests, 126 full tests, typecheck and build. Go 1.27.3 passed vet, targeted and full race tests with PostgreSQL 18.6, and build. Two Chrome runs verified the real local browser flows. [Commands, 22-case trace and screenshots](../../../docs/test/fg07-quest-ui-development-evidence.md)

### Dependency Order and Parallel Work

```mermaid
flowchart LR
    Scope["T035 · scope"] --> Map["T013 · Map entry"]
    Map --> Storage["T036–T037 · database and seed"]
    Map --> Decode["T038–T039 · client adapter"]
    Storage --> Server["T040–T041 · snapshot and launch"]
    Decode --> Bind["T042 · real development binding"]
    Server --> Bind
    Bind --> Result["T043–T045 · intent, result and outcomes"]
    Result --> Flow["T046 · activity handoff"]
    Result --> Access["T047 · server authorization verification"]
    Flow --> Races["T048 · client regression"]
    Access --> Races
    Races --> QA["T049 · local validation"]
    QA --> Handoff["T050 · owner handoff"]
```

- After T035 and T013, T036–T037 and T038–T039 touch separate backend and client files and can run in parallel.
- After T043–T045, the client handoff (T046) and server authorization tests (T047) can run in parallel. T048 consumes both.
- **Owner review** stays in T003 for D1–D3 and T001/T026 for spec and Figma. T050 supplies development evidence for review. Technical implementation and local tests do not constitute approval. After T003 and an approved server are available, use the existing official binding tasks T008, T014, T017 and T018 and the corresponding regression and security tasks above. Keep dev data isolated during replacement.
- **Staging acceptance** stays in T025 and T028. Run only against the deployed, official contract with authorized QA accounts after owner review and binding. Record the deployed version, browser evidence, outcomes and blockers in `docs/test/fg07-quest-ui-staging.md`. Development evidence is tracked by T049.

### Acceptance Coverage and MVP

| Acceptance scenarios in the existing spec | Development tasks | Official verification |
| --- | --- | --- |
| AC1-01–AC1-09 | T013, T035, T038–T042, T047, T049 | T010, T029 and T031, then T025 |
| AC2-01–AC2-10 | T035, T043–T046, T049 | T017–T018 and T032–T034, then T025 |
| AC3-01–AC3-03 | T035, T047–T049 | T020, T022, T028 and T030, then T025 |

The first demoable slice is US1 through T042 with the real development database. The end-to-end development MVP also needs submit, return, confirmation and privacy verification through T049. The existing [22-case acceptance matrix](quickstart.md#acceptance-matrix) and T027 procedures remain the detailed sources.

## Phase 14: Convergence

- [X] T051 **CRITICAL** Add deterministic companion unit tests for the FG07 development rules in `src/server/modules/quests/dev/`, including reference and role validation, locked and eligible actions, Replay, attempt correlation, the scoring threshold and absent results, and independent pending and confirmed outcomes. Isolate the clock and persistence where needed. Verify the rule cases execute with `TEST_DATABASE_URL` unset, and retain the PostgreSQL cases for transactional, authorization and outcome verification. Trace the rule-to-test mapping for T040–T045 and T047, per Constitution II and Testing and Validation, FR-002/003/006/007/009/010, AC1-06, AC2-05/07/08/09 and AC3-02 (missing)
- [X] T052 **HIGH** Carry the expected launch triple from `src/client/features/quests/quest-dev-route.tsx` to `src/client/features/lessons/AttemptStudy.tsx` across navigation and reload as an untrusted lookup hint. Require the authorized Attempt read to match the full `questContext`, the attempt ID and the result attempt ID when a result is present, including during status recovery. Give safe recovery without activity controls or generic submit or replay when evidence is missing or mismatched. Extend the registered-route tests for Start, Continue, Review and Replay, including reload, and preserve genuinely standalone Attempt behavior, per T042/T046, plan Entry, Layout, and Activity Routes, FR-003/005/006/009 and AC1-02/08, AC2-07/08 (partial)
- [X] T053 **HIGH** Enforce the requested reference on each successful scoped Quest response in `src/client/features/quests/quest-contract-v0.ts`. Reject extra quest rows and require matching quest, checkpoint and attempt evidence for attempt-scoped reads. Add decoder and registered-route regressions for extra rows, missing or mismatched attempt evidence, and valid pending, empty-list and full-scope reads. Verify malformed scoped responses use read-only recovery and expose no new actions or outcomes. Align example responses in `contracts/fg07-dev-v0.md` with the server wire shape, per T035/T038/T039/T050, plan Read Lifecycle and Confirmed State, FR-004/005/006/009 and AC1-04, AC2-08, AC3-03 (partial)
- [X] T054 **HIGH** Clear browser-only submit hints for the departing learner on sign-out or account change using `src/client/features/quests/quest-activity-reference.ts` and the active auth lifecycle. Verify through the registered routes that A → B → A does not restore a lost-before-intent hint from the previous session. Also verify same-session reload keeps the recovery hint and a durable server intent still restores pending for its authorized owner, per T046/T048, spec D1 development source and recovery, FR-006/009 and AC2-08, AC3-01/03 (partial)

**Phase 14 verification (2026-12-02)** Node 24.22.3 passed 147 targeted cases, 161 full cases, typecheck and build. The targeted Go unit run without a database passed 87 cases across 14 groups with 0 skips. The fresh full Go run without a database recorded 57 PostgreSQL-dependent skips separately. The run with PostgreSQL 18.6 passed 472 cases with 0 skips. T025 remains 0/22. [Rule-to-test mapping and measured results](../../../docs/test/fg07-quest-ui-development-evidence.md#phase-14-regression-verification)

## Phase 15: Convergence

- [X] T055 **HIGH** Scope the learner Map's lesson and progress reads to the active session and Map read operation in `src/client/features/world/WorldMap.tsx`, `src/client/features/lessons/lesson-api.ts` and `src/client/features/world/progress-api.ts`. Invalidate both reads on leaving Map, retrying, or changing sessions so an obsolete 401 cannot reach the global auth handler. Preserve the Quest entry while Map is loading and normal sign-in recovery for a current Map 401. Add registered-route regression cases in `src/client/features/quests/quest-route.test.tsx` that delay each Map GET from learner A, open Quest, change to learner B and then deliver A's 401. Verify B stays signed in and sees B's authorized Quest state. T048 covers Quest and activity requests. This check covers the Map entry requests, per T013/T042/T048, plan Entry, Layout, and Activity Routes, FR-001/009, AC1-01, AC3-01/03 and SC-005 (partial)

**Phase 15 verification (2026-12-02)** T055 passed 64 targeted tests and 169 full tests on Node 24.22.3. Typecheck and build passed. [Evidence](../../../docs/test/fg07-quest-ui-development-evidence.md#phase-15-map-read-verification)
