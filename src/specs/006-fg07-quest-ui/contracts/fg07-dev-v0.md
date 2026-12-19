# Proposed FG07 Development Contract v0

**Status** Development proposal for U06. Use both local opt-ins for the development demo. The [deployed catalog](../quickstart.md#test-quest-on-staging) uses the same contract through `/api/v1/quests` and each environment's database. The official contract and Staging acceptance await D1–D3. [Spec clarification](../spec.md#contract-decisions-for-clarification) · [Official integration boundary](quest-ui.md#evidence-needed-for-the-live-adapter)

## Transport and Authorization

Local operations are same-origin under `/api/v1/dev/fg07/v0`. On staging and production, use `/api/v1/quests` for reads, launches, submissions and abandonment. Both use FG01 session authentication and the learner role guard. The server derives ownership from the session and checks references and action permissions. Writes use the existing same-origin guard. Private responses use `Cache-Control: private, no-store`. For the local demo, Vite exposes the UI with `VITE_FG07_DEV_ENABLED=true`. The API requires `APP_ENV=development`, `FG07_DEV_ENABLED=true`, an empty `DEV_PRINCIPAL`, the local `littlebird_fg07_dev` database and its dev migration. The API binds to `127.0.0.1` in this mode. It refuses to serve that database with the opt-in disabled so persisted Quest attempts stay guarded.

| Status | Meaning |
| --- | --- |
| `200` | Return the versioned read, an authorized launch result or the stored FG04 submit result. |
| `202` | The scoped submit intent was accepted and the outcome remains unresolved. Recover with a status read. |
| `401` | The active session is unavailable. The client applies its scoped auth handling. |
| `403` | The authenticated role cannot use the learner collection. |
| `404` | A private reference is invalid, missing or foreign. Use identical generic feedback and zero writes. |
| `409` | The learner owns the reference but the requested action is no longer allowed, or an operation ID was reused with different input. Recheck current state. |
| `5xx` | The service cannot verify the outcome or perform the requested operation. Show safe recovery. |

A denied launch never creates an attempt. For a locked item that the learner can read, its snapshot supplies the display reason. Errors retain the repository's JSON error envelope and avoid disclosing private record details.

## Read and Confirmation

`GET /quests` returns the learner's ordered quests and checkpoints. The optional query keys are `questId`, `checkpointId`, and `attemptId`. Attempt and lesson IDs are UUIDs. A collection read can return multiple quests or an empty list. A quest-scoped read returns only the named quest, including its ordered checkpoints. A checkpoint selector requires a quest or an attempt selector. An attempt-scoped read returns only the owned quest and includes a `submission` matching the attempt and any supplied quest or checkpoint selector. The server returns `404` when a private reference cannot be resolved. A read-only transaction returns the committed projection and its revision together. The development worker advances revisions with stored results, outcome confirmations and changes to linked lesson availability. The launch operation checks current publication directly before returning a target.

A successful read supplies `data.contractVersion = "fg07-dev/v0"` and a safe integer `revision` for the authenticated projection. Each quest and checkpoint has a stable ID, a display title, a status from `available | in_progress | locked | completed`, a supplied reason when locked, and allowed action kinds. The client groups completed quests below other work in the catalog and preserves server order within each group. Checkpoint order always follows the server. Each checkpoint describes its linked published lesson. When an action needs an attempt, the server returns it from launch. A checkpoint can include an `abandonAttemptId` for its active attempt when no grading intent has been recorded. The client decoder checks the version, field types, reference consistency, order and action/target allowlists before building a `QuestSnapshot`.

```json
{
  "data": {
    "contractVersion": "fg07-dev/v0",
    "revision": 18,
    "quests": [
      {
        "id": "dev-evening-dispatch",
        "title": "Evening dispatch",
        "status": "in_progress",
        "allowedActions": [],
        "checkpoints": [
          {
            "id": "dev-dispatch-briefing",
            "title": "Dispatch briefing",
            "lessonId": "00000000-0000-4000-8000-000000000042",
            "status": "in_progress",
            "allowedActions": []
          }
        ]
      }
    ],
    "submission": {
      "questId": "dev-evening-dispatch",
      "checkpointId": "dev-dispatch-briefing",
      "attemptId": "00000000-0000-4000-8000-000000000043",
      "status": "pending"
    },
    "grants": [],
    "pendingRewards": [],
    "zones": []
  }
}
```

These identifiers are illustrative. The development seed uses actual published FG04 lesson IDs. For a verified attempt binding, `pending` means the server has no committed evaluation, including when submit never reached the server. A response that omits the required submission proof, includes an extra quest, or identifies a different attempt leaves the status unverified. The learner can retry the read. `confirmed_incomplete` means the committed result did not qualify under its checkpoint rule. `confirmed_complete` means it qualified. Either can replace a previously observed pending status only for the same binding at a higher revision.

Restore a recorded unresolved intent using the authenticated binding. When a reply is lost before the server receives the intent, a verified owner-scoped attempt hint can request confirmation. A bound in-progress attempt for that check is still unverified and cannot be marked incomplete. Client Retry and Check status stay on GET. The activity UI can offer deliberate submit recovery of the same attempt when authorized. Compare revisions only within the same session and normalized query scope. An equal-revision successful read clears the verification error and retains the existing projection and outcomes. If multiple recorded intents match the scope without an attempt selector, return the latest intent using recorded order and the attempt ID as a tie-breaker.

The browser keeps lost-before-intent submit hints in memory for the active authenticated document. Route remounts within that session can reuse the exact hint. A new session or full page reload drops the hint. On reload, the activity restores pending from the authorized Attempt read's durable `questContext.submitPending`. An explicit Quest selector still requests the server's current status for that binding.

## Launch, Submit and Abandon

| Operation | Proposed request and result |
| --- | --- |
| `POST /quests/{questId}/checkpoints/{checkpointId}/launch` | Body contains `action` from `start`, `continue`, `review`, `replay`. Start and Replay also carry a caller-generated `operationId`. Return the version and `{ questId, checkpointId, attemptId, target: { kind: "attempt", id } }`. Create and bind the FG04 attempt in one transaction. Continue and Review return the eligible existing attempt. Reusing the same operation ID and original payload returns its bound attempt while that attempt remains valid. An operation tied to an abandoned attempt returns `409`. |
| `POST /attempts/{attemptId}/submit` | Empty body. Require the authenticated learner and bound attempt, persist intent, then use FG04 grading. The `data` response includes `contractVersion`, `questId`, `checkpointId`, `attemptId` and `status`. A `200` has `status: "submitted"` and the unchanged FG04 shape under `result`. A `202` has `status: "pending"`, with no `result`. Requests repeated for the same attempt reuse a stored result. The client's confirmed Quest outcome comes from GET. |
| `POST /attempts/{attemptId}/abandon` | Empty body. Deactivate the owned in-progress binding when no submit intent has been accepted. Return `200` with empty `data`, including on retry. Use a fresh Start or Replay operation to create a new attempt. Submitted checkpoints and outcomes remain saved. Unowned or missing attempts return `404`. An accepted grading intent or submitted attempt returns `409`. |

```json
{
  "data": {
    "contractVersion": "fg07-dev/v0",
    "questId": "dev-starter",
    "checkpointId": "dev-first-briefing",
    "attemptId": "00000000-0000-4000-8000-000000000043",
    "status": "pending"
  }
}
```

The FG04 Attempt read includes versioned `data.questContext` for an authorized bound attempt. It contains `contractVersion`, `questId`, `checkpointId` and `attemptId` to restore navigation and submit routing on reload. The Quest launch URI carries the selected quest and checkpoint beside the attempt path as an untrusted selector. The client checks the complete returned binding and the accompanying result's `attemptId` before rendering activity or result controls. The Attempt read includes `submitPending: true` after a durable intent when FG04 has yet to save a result. If the server still offers Continue, it reopens the same bound attempt for read-only checking and a separate, deliberate retry of the submission. Accepted intent blocks subsequent answer writes. Standalone Lesson and Attempt continue to use the existing paths. The server withholds generic FG04 submit for a Quest-bound attempt and checks launch, owned activity operations and Quest submit.

The `dev-starter` seed links First briefing to `50000000-0000-4000-8000-000000000001` and Field practice to `50000000-0000-4000-8000-000000000002`. Rule version 1 requires a persisted FG04 result with 100% correct for each checkpoint. Field practice first requires confirmed completion of First briefing. Only First briefing permits Replay after completion. The binding keeps the rule version and threshold from launch so a later rule change cannot reinterpret that attempt.

## Independent Outcomes

`grants` contains confirmed reward identities and display titles. `pendingRewards` contains explicit pending reward identities. Absent reward evidence yields an empty array. `zones` contains stable zone identities, display titles and `locked | pending | open` status. A locked zone has a supplied reason and can carry `unlockPending: true`. The dev seed opens the Practice grounds label and provides Return to map. The projection also supports an authorized, allowlisted Next destination when supplied by an adapter. The ledger keys each issue by learner, kind and catalog outcome ID. A reward ID identifies a particular grant rule, and a zone ID identifies a particular access rule. New attempt IDs from replay do not change either identity. The worker records each outcome independently. Its confirmations update the projection revision in the same transaction. The dev ledger is separate from FG05 XP and FG06 zone access.

## Deployed quest management

Staging and production enable real-session admin routes under
`/api/v1/admin/quests` at API startup. The health contract advertises readiness
after the Quest schema has been applied.
All writes require an administrator session that is rechecked inside the write
transaction. Quest and learner endpoints send `Cache-Control: private, no-store`.

| Operation | Behavior |
| --- | --- |
| `GET /activation` | Reads the catalog with draft, published and archived states and eligible lesson options. Each checkpoint includes its referenced lesson title, slug, Part, version and status for the admin lesson link. |
| `POST /` | Creates a draft from a caller-generated UUID and a definition. An identical retry before a subsequent change returns the same draft. |
| `PUT /{questId}` | Replaces a draft definition when its version matches. |
| `POST /{questId}/publish` | Publishes a matching draft version after rechecking every linked lesson. |
| `PUT /activation` | Adds or updates the activation rule of a published quest for future assignments. Use a null expected rule for an existing manual quest. |
| `POST /{questId}/archive` | Archives a matching published version. Existing assignments keep their checkpoints, attempts and outcomes. |

Create and update save the activation rule, 1–10 sequential checkpoints and
optional final badge in one transaction. The prerequisite threshold accepts
0–100 and checkpoint thresholds accept 1–100. Each activity refers to a distinct
published, current graded lesson. Lifecycle conflicts respond with `409`.
The learner projection reports an optional `minimumCorrectPercent` for each
checkpoint. The worker only assigns published quests from authoritative results.

## Replacement

After D1–D3 approval, bind the UI to an official decoder and adapter with the same normalized projection and activity interface. Bind the Go routes to the official service or replace the provisional module through its service boundaries. Run contract tests for the official version, including scopes, attempt recovery and reward/unlock identities, before enabling it. Keep development seeds, database namespace and opt-in binding isolated from official data. Rerun all 22 AC cases on Staging against approved behavior. [Client decoder](../../../client/features/quests/quest-contract-v0.ts) · [Client adapter](../../../client/features/quests/quest-api.ts) · [Go module](../../../server/modules/quests/dev) · [Development evidence](../../../../docs/test/fg07-quest-ui-development-evidence.md) · [Independent review, T024](../tasks.md) · [Open owner decisions](../spec.md#contract-decisions-for-clarification) · [Staging prerequisites](../quickstart.md#staging-prerequisites)
