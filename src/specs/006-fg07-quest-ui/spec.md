# Feature Specification: FG07 Quest UI

**Feature Branch** `feat/fg07-quest-ui`

**Created** 2026-12-02

**Status** Clarified learner behavior and development integration scope. The development contract below is proposed. D1–D3 await owner approval.

**Task** U06 · P1 · Sử Trường Giang

**Input** The U06 task brief requests a learner Quest view from the map, ordered checkpoints, linked activities, and confirmed progress, rewards, and area unlocks.

## Clarifications

### Session 2026-12-02

The U06 brief confirms the learner-facing decisions below. The approved Quest read source, event details, and payloads are tracked under [Contract Decisions for Clarification](#contract-decisions-for-clarification).

- Q: What should Quest display while a submission is unresolved? → A: Show that confirmation is pending and offer a status check. Show confirmed incomplete only when the approved source establishes that the relevant submission was resolved without completing the checkpoint.
- Q: Who determines what completes a checkpoint and whether it can be replayed? → A: U06 consumes the approved activity link, completion decision, and replay permission for that checkpoint. Reopening a stored result and choosing to replay an activity are separate actions.
- Q: What evidence is required to display a reward or unlock? → A: The approved sources must independently confirm the issued reward and area access. While access is locked, show the supplied lock reason. Show the allowed next action when access is confirmed.
- Q: What integration work is authorized while the upstream FG07 contract or implementation is missing? → A: Add a replaceable client adapter, API, and minimum backend for an end-to-end development flow. Owner approval of D1–D3 remains required for official integration and Staging acceptance.

## User Scenarios & Testing

### User Story 1 - Find and open the next checkpoint (Priority: P1)

As a learner, I want to open Quest from the map and see what I can start, continue, or review, and why other work is locked, so I can choose my next activity.

**Why this priority** The Quest view is the starting point for the learner's next activity.

**Independent Test** Open Quest with a mix of available, in-progress, locked, and completed quests and checkpoints. Check the order, labels, lock reasons, and linked destinations. Repeat with an empty list and a temporary read failure.

**Acceptance Scenarios**

1. **AC1-01 — Map entry and list.** **Given** a signed-in learner on the map with quests, **When** they activate Quest, **Then** the view shows their quests, each quest's status, and any actions available for that status. On opening a quest, the learner sees its checkpoints in the order supplied by the approved contract.
2. **AC1-02 — Start or continue.** **Given** one checkpoint can be started and another can be continued, **When** the learner selects Start or Continue, **Then** they reach the activity linked to the chosen checkpoint in its approved start or resume context.
3. **AC1-03 — Empty list.** **Given** a successful read confirms that the learner has zero quests, **When** Quest opens, **Then** the view explains that no quests are currently available and offers a return to the map.
4. **AC1-04 — Read error and retry.** **Given** the Quest read fails, **When** the learner opens the view and then selects Retry after the read becomes available, **Then** the view first shows a read error with Retry. Retry only repeats the read, and a successful read replaces the error with the confirmed list or confirmed empty state.
5. **AC1-05 — Partial completion.** **Given** the saved state identifies a quest as in progress with completed and remaining checkpoints, **When** the learner opens it, **Then** the completed checkpoints are marked in their original positions, eligible remaining work offers the confirmed Start or Continue action, locked work gives its reason, and the quest is shown as in progress.
6. **AC1-06 — Locked checkpoint.** **Given** the contract reports a checkpoint as locked and supplies a reason, **When** the learner views it or tries to reopen it from a saved Quest link, **Then** the UI explains the reason and withholds the linked activity launch from that checkpoint.
7. **AC1-07 — Locked quest.** **Given** the contract reports a quest as locked and supplies a reason, **When** the learner views the quest list, **Then** the row shows Locked and its reason and withholds Start and Continue.
8. **AC1-08 — Linked activity unavailable.** **Given** a checkpoint offers a linked activity that is currently unavailable, **When** the learner attempts to open it, **Then** the view explains that the activity is unavailable, offers a return to Quest or the map, and withholds success indicators.
9. **AC1-09 — Keyboard navigation.** **Given** a learner uses only the keyboard, **When** they open Quest from the map and navigate its checkpoints and actions, **Then** focus is visible, the states and lock reasons are readable as text, and they can start an eligible activity and operate any Retry or next action offered.

### User Story 2 - Recover and see confirmed outcomes (Priority: P1)

As a learner, I want Quest to reflect what was saved after I return from an activity or reload, so I know what I finished, what I received, and where I can go next.

**Why this priority** Learners need to trust their progress and the outcomes shown after interruptions.

**Independent Test** Return from a linked activity and reload with saved completion. Repeat with a lost submission response and check pending, confirmed complete, and confirmed incomplete outcomes. Deliver updates out of order, reopen results, and check a completed activity with and without replay permission.

**Acceptance Scenarios**

1. **AC2-01 — Reload after completion.** **Given** the source confirms completion of the checkpoint and its quest, **When** the learner returns from the activity and later reloads Quest, **Then** both views show the same completed states and any confirmed outcomes. A loading state appears while the current state is being checked.
2. **AC2-02 — Confirmed reward and unlock.** **Given** a confirmed result reports a granted reward, a newly unlocked area, or both, **When** the learner opens the result, **Then** the view identifies the outcomes confirmed by that result and offers the approved next action or Return to map when no action is supplied.
3. **AC2-03 — Lost submission response, outcome unknown.** **Given** the linked activity submitted work and its reply was lost, **When** the learner returns to Quest and the status check also fails, **Then** the view explains that it cannot confirm the submission, offers Retry for the status check, and withholds any new completion, reward, or unlock indication.
4. **AC2-04 — Lost submission response, completion saved.** **Given** the submission reply was lost after completion was saved, **When** the authorized status check returns current confirmation for that checkpoint and the same attempt, **Then** the confirmed completion and any granted outcomes appear once and the learner can take the approved next action or return to the map.
5. **AC2-05 — Lost submission response, confirmed incomplete.** **Given** the submission reply was lost and the approved source confirms that the relevant submission has resolved without completing the checkpoint, **When** the learner returns to Quest or retries the status check, **Then** the view shows confirmed incomplete and any authorized recovery action, with no new completion, reward, or unlock indicators.
6. **AC2-06 — Replayed confirmation.** **Given** the same completion and its outcomes have already been confirmed, **When** a submission retry returns the same result or the learner reopens it, **Then** the existing completion, reward, and unlock each appear once and the view announces zero additional grants or unlocks from that confirmation.
7. **AC2-07 — Replay activity.** **Given** one completed checkpoint permits replay and another does not, **When** the learner views both and selects the available Replay action, **Then** the only Replay action belongs to the permitted checkpoint and opens its approved activity. On return or recovery under the same account, Quest presents the prior completion and outcomes as the confirmed state until a new outcome is confirmed.
8. **AC2-08 — Confirmation pending after a successful read.** **Given** a checkpoint submission is unresolved and the approved read still supplies only the prior state for that checkpoint, **When** the learner returns, reloads, or selects Retry, **Then** Quest shows that confirmation is pending and continues to offer the status check. The prior state cannot settle the new submission.
9. **AC2-09 — Reward or unlock confirmed later.** **Given** Quest already shows confirmed checkpoint completion and a related reward or area unlock is still pending, **When** Quest receives current authoritative confirmation of either outcome for the active learner, **Then** it shows the newly confirmed outcome once. If the area is confirmed open, Quest replaces its lock reason with the open state and offers the approved next action or Return to map. Any other pending outcome remains pending.
10. **AC2-10 — Older update arrives after confirmation.** **Given** Quest already shows a more recent confirmed state for the active learner, **When** an older response or a repeated notification for the same outcome arrives, **Then** the newer state remains visible and the learner sees no repeated grant or unlock announcement.

### User Story 3 - Keep Quest activity private (Priority: P1)

As a learner, I want my Quest history and outcomes to stay private when a session expires or a different account uses the same browser.

**Why this priority** Quest progress, results, and granted outcomes belong to the authenticated learner.

**Independent Test** Expire a session during Quest use and sign in again. Use two learner accounts to verify account changes and denied requests for another learner's Quest details or results.

**Acceptance Scenarios**

1. **AC3-01 — Expired session.** **Given** the learner's session expires while viewing Quest or while confirming an activity submission, **When** the protected operation reports expiry, **Then** the view hides private Quest details, withholds protected actions, prompts the learner to sign in, and withholds any success message for the interrupted operation. After sign-in, it loads confirmed state for the signed-in learner.
2. **AC3-02 — Another learner's data.** **Given** learner A is signed in and has a reference to learner B's private Quest progress or activity result, **When** A tries to open or act on it, **Then** the authoritative service denies the operation without changing the record, and the UI shows the same generic unavailable state as for an absent private resource without disclosing B's data.
3. **AC3-03 — Account change during a read.** **Given** learner A signs out and learner B signs in before a previous Quest read resolves, **When** that read eventually returns, **Then** the UI displays only B's confirmed data and applies zero pending actions from A's session.

### Edge Cases

- A loading view, a confirmed empty list, a failed list read, and an unconfirmed submission have distinct messages and available actions.
- A checkpoint whose linked activity is unavailable shows a safe unavailable message and offers a return to Quest or the map. It earns zero completion, reward, or unlock indications from the failed launch.
- Rewards and area unlocks can be confirmed independently. A reward alone carries no claim that an area opened, and an area unlock alone carries no claim that a reward was granted.
- A successful status read can show the last confirmed checkpoint state while the latest submission is still pending. A missing result, timeout, or older state leaves the latest outcome unresolved.

## Requirements

### Functional Requirements

- **FR-001** — Signed-in learners MUST be able to open Quest from the map and return to the map from Quest.
- **FR-002** — Quest MUST show the learner's quests and each quest's checkpoints in the supplied checkpoint order. Each quest and checkpoint MUST communicate its confirmed state as available to start, in progress, locked, or completed, and show applicable actions. A locked item MUST show its supplied reason and withhold launch actions.
- **FR-003** — Start and Continue MUST take the learner to the selected checkpoint's linked activity with its approved start or resume context. If the activity is unavailable, Quest MUST show a recoverable unavailable state. Replay MUST appear only where the approved contract permits it.
- **FR-004** — Quest MUST distinguish loading, confirmed empty, failed read, and confirmed list states. Failed reads MUST offer a Retry that only repeats the authorized read. The empty state MUST offer a return to the map.
- **FR-005** — Quest MUST read the signed-in learner's Quest state from the authoritative source designated by the approved FG07 contract on entry, on return from a linked activity, on reload, and on Retry. Any Quest outcome presented immediately after submission MUST use the same confirmed state. The presentation MUST preserve checkpoint order and reflect confirmed quest and checkpoint states, including partial completion. The source, submit handoff, and event behavior await confirmation in D1.
- **FR-006** — Quest MUST distinguish pending confirmation from confirmed incomplete for the relevant submission. While confirmation is pending, Quest MUST communicate that state and offer a status check. The check reads status and leaves submission recovery to the approved activity flow. Quest MUST show confirmed incomplete and its authorized recovery only when the source confirms that the relevant submission has resolved without completing the checkpoint.
- **FR-007** — Quest MUST show an issued reward and newly open area independently when the approved evidence for each is available. Quest MUST use the supplied lock reason while the area is confirmed locked, and offer its approved next action once access is confirmed. If no next action is supplied for a confirmed result, Quest MUST offer Return to map.
- **FR-008** — Repeated confirmation of the same completion, grant, or unlock MUST display that outcome once. A deliberate replay MUST use the approved activity path and show the learner's confirmed state before and after the activity. Quest MUST apply a late confirmed update when it is current for that learner and outcome. An older update MUST leave a newer confirmed state intact.
- **FR-009** — Quest MUST protect learner-specific data and actions behind the active learner session and the authoritative service's ownership decisions. On expiry or account change, it MUST hide previous private state, withhold protected actions until authorized, and disregard results or pending actions from the previous session.
- **FR-010** — Unauthorized, absent, or invalid private references MUST lead to a non-disclosing unavailable state. Denied operations MUST reveal zero protected data and cause zero progress, reward, or unlock changes.
- **FR-011** — Learners MUST be able to reach and operate the Quest entry, checkpoint, recovery, and next-step actions by keyboard with visible focus. Statuses and lock reasons MUST be available as text.

### Scope and Dependencies

U06 covers the learner's Quest list, checkpoint navigation, outcome display, and recovery under the approved FG07 consumer contract. The authenticated learner is the actor.

The upstream features own quest content and assignment, checkpoint eligibility and completion rules, activity evaluation, persistence, reward grants, and area unlock decisions. U06 depends on FG01 for the authenticated learner, FG04 for linked lesson results where applicable, FG05 for learner progress inputs, and FG06 for map entry and area navigation. FG07 owns the Quest state exposed to U06. Bind to the official FG07 service and verify Staging acceptance after owner approval of D1–D3.

Development integration may supply the missing client adapter, API, and minimum server behavior to exercise Map → Quest → activity → Quest with an authenticated learner and durable development data. Enable it only in an explicitly opted-in development environment. Keep its catalog, progress, grants, and access records isolated from release systems and validate the flow using development data. Owners may adopt the development implementation or replace it with the approved implementation at the adapter boundary.

### Security and Privacy

The protected data include learner-linked Quest progress, activity results, granted rewards, and unlocked areas. The trust boundary is between the learner's browser and the authenticated service that owns these records. Saved links, user-supplied references, and prior browser state are untrusted. The service must authorize protected reads and actions for the current learner by default-deny rules. The UI must follow those decisions and provide non-disclosing feedback. Acceptance checks AC3-01 through AC3-03 exercise expiry, cross-learner access, and stale responses after an account change. AC1-06 checks the gated Quest launch.

For implementation, verify the UI rules for status-to-action mapping, uncertain submissions, repeated and out-of-order confirmations, and session changes with companion unit tests wherever they require business logic. Exercise confirmed results, session changes, and ownership decisions in development against the provisional interface. Official integration and Staging acceptance use the owner-approved contract.

### Contract Decisions for Clarification

1. **D1 — Authoritative read and submission handoff (FR-005, FR-006).** Pending FG07 and Technical Lead confirmation. [NEEDS CLARIFICATION: Which approved read and submission or event contract supplies learner Quest state and distinguishes pending confirmation from confirmed incomplete?]
   - Provide the approved PR or document, read operation and sample responses for entry, return from an activity (including after submit), reload, and Retry. Specify whether the submit response carries authoritative Quest state or triggers a separate read. If an event is involved, identify its producer, qualifying event, relation to the read, and whether it carries authoritative state or signals the view to check again.
   - Show how a response identifies the learner's relevant checkpoint and activity attempt, how an outstanding submission can be recognized after reload, and what proves that a pending or incomplete response refers to that submission. Include the rule for recognizing older or repeated updates. The current lesson progress read provides lesson and TOEIC Part summaries. An FG07 Quest read source remains unconfirmed. [Existing lesson progress handler](../../server/modules/lessons/progress/progress.go)
   - The Technical Lead and UI Lead were asked for the approved source and paired, de-identified payloads for the same checkpoint and attempt. [Team request on PR #20](https://github.com/shelterin2006/IntroSE-LittleBird/pull/20#issuecomment-7348849976)
2. **D2 — Activity, completion condition, and replay per checkpoint (FR-002, FR-003, FR-008).** Pending FG07 owner confirmation with the activity owner. [NEEDS CLARIFICATION: Which ordered checkpoints are in U06, which activity and saved result complete each one, and what replay is permitted?]
   - Provide one row per checkpoint with its order, activity reference, prerequisites, start and resume destinations, exact completion condition, confirmed result or event, and replay permission. For replay, specify which new attempt or result can count, whether an already completed checkpoint remains completed, and whether a distinct eligible outcome can follow a deliberate replay.
   - The Project Plan names a linked lesson as representative FG07 content. The Vision also names scene assessments and zone trials. The approved U06 checkpoint list, activity mapping, and qualifying conditions remain pending. FG04 distinguishes reading a stored submission from starting a new lesson attempt. [Project Plan §2.3.3](../../../docs/management/markdown/Project_Plan.md#233-mvp-milestone-and-final-scope-dependency) · [Vision §5.1](../../../docs/management/markdown/Vision_Document.md#51-detailed-feature-descriptions) · [FG04 activity contract](../004-fg04-lessons-validation/contracts/http.md)
3. **D3 — Award evidence, lock reasons, and zone access (FR-002, FR-007, FR-008).** Pending FG07 owner confirmation with the FG05 and FG06 owners. [NEEDS CLARIFICATION: What proves that a Quest reward was issued or a zone was opened, and what lock reasons and next actions must the UI display?]
   - Provide approved examples of a grant and its stable reference, a pending reward and absent reward evidence, a locked checkpoint or area with its unmet condition and display reason, and an access decision with its affected area and available next action. Confirm whether zone access comes from FG07, the FG06 map source, or a documented combination, and which confirmed state is sufficient to offer entry.
   - Confirm the timing and refresh rule when a grant or unlock arrives after checkpoint completion, including how fresh state supersedes older data and how repeat delivery is identified. The FG05 lesson EXP scope is in open PR #16, and the FG06 map proposal and level-lock decisions await review in PR #20. U06 Quest grants, lock reasons, and unlock conditions require their own confirmed mapping. [FG05 PR #16](https://github.com/shelterin2006/IntroSE-LittleBird/pull/16) · [FG06 handoff PR #20](https://github.com/shelterin2006/IntroSE-LittleBird/pull/20) · [Draft map-by-level rules](https://github.com/shelterin2006/IntroSE-LittleBird/blob/816a52ab9c7afb6c3e8ac5af054b40e1d6f65a51/docs/analysis-and-design/ui-design/map-by-level.md)

**Proposed development contract `fg07-dev/v0`.** The user authorized development integration. The route, data shapes, and demo policy below are proposals for that work. The T12 Quest reads and `LessonCompleted` event remain draft evidence, and D1–D3 remain pending.

| Development operation | Proposed behavior |
| --- | --- |
| `GET /api/v1/dev/fg07/v0/quests` | Return the authenticated learner's current snapshot. Optional quest, checkpoint, and attempt references select the relevant records within the learner's scope. Entry, activity return, reload, Retry, and Check status use this read. |
| `POST /api/v1/dev/fg07/v0/quests/{questId}/checkpoints/{checkpointId}/launch` | Validate the requested `start`, `continue`, `review`, or `replay` action against current eligibility and the authenticated learner. Start and Replay use the FG04 attempt service, bind the new attempt to the checkpoint, and return its typed Attempt reference. Continue and Review return an existing authorized attempt reference. Repeated delivery of the same Start or Replay operation ID reuses its original attempt. |
| `POST /api/v1/dev/fg07/v0/attempts/{attemptId}/submit` | Validate the learner and checkpoint binding and record the submission intent before grading with FG04. Repeated submission for the same attempt reuses its saved result. The Quest snapshot is the source for Quest outcomes after submit. Standalone FG04 activities retain their existing flow. |

- **D1 development source and recovery.** Return a `data` envelope with `contractVersion` set to `fg07-dev/v0`, a monotonically increasing integer `revision`, ordered `quests` and checkpoints, `submission` when relevant, `grants`, `pendingRewards`, and `zones`. A submission identifies its `questId`, `checkpointId` and `attemptId`. Its status is `pending` while the bound submission is unresolved, `confirmed_incomplete` after a definitive evaluation fails the checkpoint condition, or `confirmed_complete` after that evaluation meets it. Restore recorded intent from the server on reload. An owner-scoped opaque attempt reference may help recover a lost request whose intent was never recorded. Treat it as a lookup hint, validate the binding, and clear it on account change. An absent result or an unrecorded intent cannot settle the submission. Compare server revisions only within the same learner and read scope.
- **D1 development reconciliation.** Evaluate only the committed FG04 result of the bound attempt. Reconcile it separately from snapshot reads and retry reconciliation idempotently after interruption. Snapshot reads cause zero mutations. Neither a browser notification nor a lesson progress summary confirms a Quest outcome.
- **D2 development policy.** Seed a small ordered set of published FG04 lessons with stable checkpoint IDs, explicit prerequisites, configurable score conditions, and explicit replay permissions. Use deterministic test settings to exercise both qualifying and non-qualifying submissions. Replay creates a distinct attempt and retains the prior confirmed checkpoint and outcomes during verification. Review reads the stored result. Assignment, thresholds and replay rules for release await D2.
- **D3 development evidence.** Persist reward grants and zone access separately, each with its own stable outcome ID. An explicit pending record indicates pending confirmation, and an absent record supplies no such evidence. Apply each confirmation independently and idempotently for the same learner and outcome. Keep the supplied lock reason until the corresponding zone is confirmed open. Expose the authorized development destination or Return to map. Keep demo grants and access within the development service so they cannot change FG05 XP or FG06 release zone access.
- **Authorization and replacement.** Require an authenticated learner on every operation, derive ownership from the session, and recheck eligibility and attempt ownership at the service boundary. Foreign, absent, and invalid private references return generic unavailable feedback and cause zero writes. Normalize versioned payloads into the U06 projection through a client adapter. Keep development routing, catalog and outcome persistence behind that interface. When an official implementation is available, replace the adapter and service binding after D1–D3 approval. Preserve learner UI behavior and acceptance criteria, and keep development records isolated from official data.

**Documented FG04 payload excerpt.** An authorized read of a linked lesson attempt exposes fields such as the ones below. FG04's `submitted` establishes a saved lesson submission. The effect on a Quest checkpoint requires the FG07 decision in D2. [FG04 read and result contract](../004-fg04-lessons-validation/contracts/http.md) · [Merged FG04 PR #9](https://github.com/shelterin2006/IntroSE-LittleBird/pull/9)

```json
{
  "data": {
    "id": "00000000-0000-4000-8000-000000000042",
    "kind": "lesson",
    "status": "submitted",
    "submittedAt": "2026-12-02T03:00:00Z"
  }
}
```

**Illustrative Quest payloads for owner review.** These test examples use synthetic references and names. D1 must supply approved payloads before official integration. The examples share the same checkpoint, attempt, and last confirmed progress. The confirmation outcome determines what the learner sees.

```json
[
  {
    "checkpoint": "example-checkpoint",
    "activityAttempt": "example-attempt",
    "lastConfirmedProgress": "in_progress",
    "submissionConfirmation": "pending"
  },
  {
    "checkpoint": "example-checkpoint",
    "activityAttempt": "example-attempt",
    "lastConfirmedProgress": "in_progress",
    "submissionConfirmation": "confirmed_incomplete"
  }
]
```

For the first example, Quest offers a status check and shows that confirmation is pending. For the second, Quest shows confirmed incomplete and the recovery action allowed by the contract. In both, new success indications require confirmed outcomes.

### Source Evidence Review

Reviewed on 2026-12-02 against branch HEAD `b428d50`. D01 and D02 are PA4 deliverable IDs for deployment and QA. The U06 approval decisions are D1–D3 above.

| Source | Evidence and limits |
| --- | --- |
| Attached `d01-staging-api.md`, §§1–3 | Records the `f30deb2` Staging image, same-origin lesson and lesson progress reads, and a JSON 401 without a session on `/auth/me`. New API acceptance awaits the T12 integration. |
| Attached `d02-build-b3-qa.md`, Scope and revision, B3-I01/I02, and B3-E01 | Records the B3 local FG04 lesson, attempt and owner checks at `f30deb2`. Quest, reward and unlock acceptance is assigned to B4. |
| `t12-cross-fg-api-contract.md`, cited by D01/D02, §§2–4 | Lists `GET /quests` and `GET /quests/{questId}` as B4 proposals under `/api/v1` and marks Tech/UI review pending. The draft `LessonCompleted` is an internal FG04-to-FG07 event. Its `eventId` and submit timestamp describe event delivery and the saved lesson attempt. The Quest read schema, correlation after reload, client freshness rule and allowed checkpoint actions remain open. |
| Attached `use_case_document.md`, UC-QST-01, UC-SYS-02 and traceability row FR-QST-01 | Describes authenticated eligibility, evaluation of a verified attempt, failure when verification is unavailable, configured retry and transactional grants and unlocks. The draft use case sets product behavior. Checkpoint-specific rules, action APIs and client response fields still require owner approval. |
| Attached `PA4_Changes.md`, §§1–2 | Records diagram and PDF pagination revisions and says the rest of the use-case content is unchanged. |

The current authenticated router registers lesson delivery, lesson attempts and lesson progress. The FG07 routes are still pending. `GET /progress/me` returns learner lesson and Part summaries. The existing FG04 Start service takes a lesson ID and an authenticated owner. Checkpoint eligibility and association need a separate upstream operation. T003 awaits the approved FG07 contract. Live binding also needs the corresponding server implementation and authorization evidence. [Current API router](../../server/cmd/api/main.go) · [Lesson progress](../../server/modules/lessons/progress/progress.go) · [FG04 attempt service](../../server/modules/lessons/attempts/service.go) · [Team request on PR #20](https://github.com/shelterin2006/IntroSE-LittleBird/pull/20#issuecomment-7348849976)

### Requirement Sources

- The U06 task brief supplies the task ID, priority, assignee, learner UI boundary, and required acceptance scenarios.
- The PA4 attachments provide use-case and baseline verification evidence. T12 supplies the current draft Quest API proposal and its review status. [Source evidence review](#source-evidence-review)
- The Vision Document defines FG07, the confirmed-save flow, and the reliability rule against duplicate rewards. [§5.1](../../../docs/management/markdown/Vision_Document.md#51-detailed-feature-descriptions) · [§5.2](../../../docs/management/markdown/Vision_Document.md#52-learner-activity-diagram) · [§6](../../../docs/management/markdown/Vision_Document.md#6-non-functional-requirements)
- The Project Plan establishes the linked quest and checkpoint baseline, eligible reward and unlock behavior, and the FG04, FG05, and FG06 dependencies. [§2.3.3](../../../docs/management/markdown/Project_Plan.md#233-mvp-milestone-and-final-scope-dependency) · [§4.4](../../../docs/management/markdown/Project_Plan.md#44-functional-dependencies-and-parallel-work)
- FG01 specifies session and ownership behavior. FG04 specifies linked lesson submission and recovery behavior. [FG01 specification](../001-fg01-auth-rbac/spec.md) · [FG04 submission scenarios](../004-fg04-lessons-validation/spec.md#user-story-3---submit-and-understand-feedback-priority-p1)
- The merged client integration documents the existing map and lesson flow. The pending UI–Tech handoff inventories those reads, lesson submit recovery, and the proposed map API. D1 records the remaining FG07 contract dependency. [Merged client PR #12](https://github.com/shelterin2006/IntroSE-LittleBird/pull/12) · [UI–Tech Handoff §§5–7](https://github.com/shelterin2006/IntroSE-LittleBird/blob/816a52ab9c7afb6c3e8ac5af054b40e1d6f65a51/docs/analysis-and-design/ui-design/ui-tech-handoff.md#5-screens-endpoints-fields-and-states)
- The UI design provides examples of the map, ordered learning activities, and completion feedback. The UI/UX requirements supply the one-action hub entry, keyboard, and state-indicator expectations. [UI Design §6](../../../docs/analysis-and-design/ui-design/ui-design.md#6-screens) · [UI/UX §3.1](../../../docs/requirements/vision-ui-ux-input.md#31-usability) · [UI/UX §3.2](../../../docs/requirements/vision-ui-ux-input.md#32-accessibility)
- The project constitution requires server-side authorization, safe failure handling, and verification of business rules. [Security Requirements](../../.specify/memory/constitution.md#security-requirements) · [Testing and Validation](../../.specify/memory/constitution.md#testing-and-validation)

### Key Entities

- **Quest** — A learner-visible objective with confirmed progress, an available action where applicable, and an ordered set of checkpoints.
- **Checkpoint** — A step in a quest with a linked activity, a confirmed state, and an explanation when locked.
- **Activity result** — The learner-owned confirmed outcome of a linked activity that can inform Quest progress.
- **Granted reward** — A confirmed benefit issued to the learner according to the upstream rules.
- **Area unlock** — Confirmed access to a named area, with any approved next action.

## Success Criteria

### Measurable Outcomes

- **SC-001** — From the ready desktop map, opening Quest requires one activation. With mixed-state test data, every quest and checkpoint has a readable state and each eligible checkpoint opens its linked activity.
- **SC-002** — In all ordered and partially complete test quests, every checkpoint stays in its supplied position across opening, returning, and reloading. Every designated locked checkpoint shows its reason and allows zero launches through Quest.
- **SC-003** — All defined empty, read retry, return, reload, and lost-response cases show confirmed state or an actionable recovery message. Every pending case is distinguishable from confirmed incomplete, and neither state creates new success indicators.
- **SC-004** — Each distinct confirmed reward or unlock is shown once, including delayed confirmations. Each confirmed result provides a next step. Repeated or older updates produce zero duplicate announcements and zero regressions from a newer confirmed state.
- **SC-005** — Expiry, cross-learner, and account switch checks expose zero private items to an unauthorized session and produce zero unauthorized changes.
- **SC-006** — A learner can complete the map-to-activity journey, use Retry, and follow the next action using only the keyboard, with visible focus at every action.

## Assumptions

- The initial Quest experience follows the project's desktop browser baseline.
- Status and action names describe learner-facing meanings. Final wording and navigation destinations follow approved design and contract decisions.
- Returning to the map is the default action for a confirmed empty list or a confirmed result with no supplied next action.
- Representative test data can supply each state and outcome for specification validation. The provisional service supports development verification. Staging acceptance requires the approved contract and confirmed state from its authoritative services.
