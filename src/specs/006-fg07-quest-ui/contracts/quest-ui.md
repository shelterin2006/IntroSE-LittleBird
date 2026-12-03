# Quest UI Contract: FG07 U06

**Status** Conditional client interaction contract. Official wire operation, payloads, event details and authorization rules await D1–D3. Use the proposed `fg07-dev/v0` contract only for enabled development. [Development contract](fg07-dev-v0.md) [Spec decisions](../spec.md#contract-decisions-for-clarification)

## Route and Interaction

| Entry | Conditions | Behavior |
| --- | --- | --- |
| `/learn/map` → proposed `/learn/quests` | Authenticated learner under `RequireRole` | An ordinary Quest link opens the AppShell page. Direct entry and reload use the same guard and read. |
| Quest → Lesson or Attempt | The current approved checkpoint action names a supported target | Route to the existing lesson briefing or confirmed attempt as appropriate. Carry validated same-app return intent to the activity. The service checks any protected operation for the active learner. |
| Activity → Quest | Learner uses the Quest return path or navigates back | Read current Quest state and present any confirmed changes. A Quest outcome displayed on the result screen uses the approved Quest source. |
| Quest → approved next action or map | The source authorizes the action, or a safe fallback is needed | Offer the approved in-app destination. Offer Return to map for a confirmed result without a supplied next action, or for a confirmed empty list. |

For a Quest-origin lesson, default to the approved start or resume context. A route parameter, history state or standalone lesson storage supplies neither ownership nor a checkpoint permission. Preserve the standalone activity's behavior for its own entry points. Replay and Review remain distinct actions with the permissions supplied for the particular checkpoint.

## Read and Response Acceptance

- The approved read is scoped to the authenticated learner with the existing credentialed `request()` wrapper. Session identity is independent of any browser-provided reference. Authenticate before reading. Validate the response at the feature boundary before rendering fields or deriving actions.
- Trigger the read on entry, activity return, reload, or Retry. Development uses its scoped submit and snapshot. Official integration follows the D1 handoff and any approved notifications. A trigger supplies context for a read. A submit result or event can itself supply authoritative Quest state only with contract approval.
- Retry and Check status repeat the approved read for the active context. They have no request path to a write, activity start or replay. If the contract specifies an authorized submission recovery action, expose it through the activity route.
- An opt-in request scope supports canceling superseded operations and checks the active session, protected read key and operation before broadcasting a 401. Retain snapshots and compare revisions only within the same session and key. A current 401 clears private data and hands off to the existing auth guard. A superseded response or error has no visible effect. Upstream ordering and correlation govern when a response can update a checkpoint, grant or zone.

| Verified meaning | User-visible behavior |
| --- | --- |
| Loading | Info banner. Wait for permission-sensitive actions. |
| Valid empty / valid list | Empty message with Back to map, or ordered quests and checkpoints with text states and approved actions. |
| Locked | Supplied reason and an unavailable launch action. Current denial overrides previously displayed permission. |
| Submission pending | Pending confirmation message and Check status. Keep the same session's last verified checkpoint state labeled when shown. |
| Submission resolved incomplete | Confirmed incomplete for the correlated attempt and approved recovery, if available. |
| Confirmed result | Confirmed progress, any independently issued rewards or opened zones, and an allowed next action. |
| Read failed or could not verify | Error banner with safe text and read-only Retry. Withhold new claims and actions that require current authorization. |
| Absent, foreign, or invalid private reference | Generic unavailable message with safe return and no identifying details. |

## Implementation Evidence

The PA4 D01/D02 reports verify earlier FG01 and FG04 behavior and assign Quest acceptance to B4. T12 §2 lists two proposed reads, `GET /api/v1/quests` and `GET /api/v1/quests/{questId}`. T12 §§3–4 describe the proposed internal `LessonCompleted` event and record pending Tech/UI review. Its timestamp belongs to the saved attempt and its event ID serves delivery deduplication. Client freshness and post-submit correlation still need an explicit Quest read contract. [Sources and current router](../spec.md#source-evidence-review)

At `b428d50`, the available learner endpoints provide lesson and attempt evidence. FG07 must supply checkpoint authorization before the learner route can bind Start, Continue or Replay. The current lesson start operation accepts only a lesson reference, and the current lesson progress read returns lesson and Part summaries. [FG04 contract](../../004-fg04-lessons-validation/contracts/http.md) · [Current lesson start](../../../server/modules/lessons/attempts/service.go) · [Current lesson progress](../../../server/modules/lessons/progress/progress.go)

## Evidence Needed for the Live Adapter

1. D1 supplies the approved route or operation and response examples, the submit and notification handoff, a mechanism to correlate an outstanding attempt after reload, paired pending versus resolved-incomplete examples, and authoritative freshness rules.
2. D2 supplies ordered checkpoints and their activity IDs, launch and return context, completion and replay decisions, and server enforcement for protected operations.
3. D3 supplies the source and stable reference for each grant, the evidence for pending versus issued rewards or absent evidence, authoritative zone access and reasons for locks, next action, and delayed and repeated delivery behavior.

See the FG04 excerpt and synthetic Quest examples in the specification. Approve a versioned upstream reference and examples before binding to the official server. The provisional adapter can bind to real development responses while that review is pending. [Spec examples and dependencies](../spec.md#contract-decisions-for-clarification)
