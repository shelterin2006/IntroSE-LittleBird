# Data Model: FG07 Quest UI

The client concepts below remain the adapter's normalized model. The proposed development API populates them from PostgreSQL and committed FG04 results. The browser keeps presentation state for the current session and reference. Official data requirements await D1–D3.

## Entities

| Entity | Information consumed by the view | Relationships and authority |
| --- | --- | --- |
| Quest | Stable reference, display name, confirmed state, available actions, lock reason when supplied | Belongs to the current learner's Quest projection and contains ordered checkpoints. |
| Checkpoint | Stable reference, display name, supplied order, confirmed state, approved actions and activity reference, lock reason when locked | Belongs to one Quest. D2 identifies the qualifying activity and allowed start, resume or replay context. |
| Linked activity and submission | Supported activity type, target reference, approved attempt reference if applicable, and D1 correlation for the submitted activity | FG04 or another approved activity provider confirms the stored activity result. FG07 determines its effect on the checkpoint. |
| Reward outcome | Stable outcome identity and approved display values, with separate pending and issued evidence | FG07 or the approved source confirms issuance for the learner. A repeated delivery with the same grant identity is one outcome. |
| Zone access | Stable zone reference, pending access confirmation when supplied, confirmed locked or open status, supplied lock reason, and authorized next action if available | D3 identifies the source and relation to the relevant Quest outcome. An unlock may remain pending while the same zone is confirmed locked. UI navigation follows the authorized destination once access is confirmed. |
| Read context | Active session generation, route and read identity, and server freshness and correlation evidence | Local scope prevents obsolete requests from affecting the view. Upstream evidence determines which state is current for the same session and outcome. |

## State and Transition Rules

- A protected route starts without learner data. An authorized, valid read can produce confirmed empty or a confirmed ordered list. A failed or invalid read produces a verification error. A denial or unavailable private reference uses generic safe feedback.
- Keep latest confirmed checkpoint state separate from the current submission outcome. For an affected attempt, a timeout, lost reply, or only an older checkpoint state leaves confirmation pending. A definitive correlated result resolves it to confirmed complete or confirmed incomplete. The last confirmed checkpoint can already be completed when a deliberate replay is pending.
- Apply only a current authoritative update for the relevant stream or entity. Evaluate session and request context before display and upstream freshness before reconciliation. A late current grant or unlock adds that outcome when confirmed. Repeated deliveries and demonstrably older state leave newer confirmation and announcements intact.
- Keep reward, unlock, and activity completion evidence independent. Display pending only when the projection supplies pending evidence. Deduplicate persistent outcome display by approved identity. A fresh view can show already confirmed outcomes without presenting them as new grants. A zone access action requires verified permission and a supported destination.
- Expiry, logout, account change, and superseded route/read contexts invalidate private state or that request as applicable. A session or protected reference change clears the retained snapshot, private actions, pending correlation and announcement state for that context. An in-scope pending read may retain last-confirmed information. Restore current state through a valid read after authentication.

## Boundary Validation

Validate decoded types, required values, allowed combinations, references, and authority cues against D1–D3 and accept only supported in-app activity destinations. Preserve the contract's order or its documented order field. A duplicate or ambiguous reference, unusable order, unsupported action, or missing evidence required to use a response must fail safely. An invalid mutation destination is unavailable. A response that cannot establish Quest state presents the verification error and read-only Retry. Test both denial and invalid-input cases with the companion tests. [Quest UI contract](contracts/quest-ui.md) · [Validation matrix](quickstart.md#acceptance-matrix)

## Development Storage Model

Apply an opt-in, versioned SQL migration under `src/database/dev/fg07/migrations/`. Set up the separate `fg07_dev` schema only in a disposable PostgreSQL database after existing FG01/FG04 migrations. Use real existing learner, published lesson and attempt IDs. The table names are design entities for the provisional service.

| Entity | Identifiers and fields | Validation and consistency |
| --- | --- | --- |
| Development catalog and assignment | Stable `questId` and `checkpointId`, unique position within each quest, prerequisite refs, published FG04 lesson ref, configured threshold/replay policy, learner assignment | Require positive unique positions, valid prior prerequisites and a published lesson. Assignment is keyed by learner and quest. Seed deterministic policies using known dev lesson IDs. Capture rule version at launch so later edits do not reinterpret a saved attempt. |
| Attempt binding and launch operation | Owner, quest, checkpoint, unique FG04 `attemptId`, origin mode, rule version, requested action and invocation ID | Validate the existing learner and lesson attempt owner. Scope operation IDs to the owner and persist request fingerprint plus response binding. Protect uniqueness for one active bound attempt per owner/checkpoint. Persist an attempt and its binding in one transaction. |
| Submission intent and evaluation | `attemptId`, owner and binding, pending intent time, terminal evaluation, committed FG04 result reference, rule version | One intent and evaluation per attempt. Evaluate only a committed result for this triple. A pending intent and answer writes share the FG04 attempt row lock. Keep pending when grade has not committed. Missing correlation stays unresolved. |
| Checkpoint projection | Owner, quest, checkpoint, confirmed state, known best/eligible completion reference | Mark completed once the configured rule passes. An unsuccessful attempt or pending replay leaves the previous confirmed completion intact. |
| Reward and zone ledgers | Owner, stable outcome ID, qualifying rule/ref, pending/issued reward or pending/locked/open zone, lock reason and allowed next reference | Separate unique keys by owner and outcome kind. Treat duplicates as idempotent. Keep a pending sibling independent when another outcome settles. Lock reason remains until matching access is confirmed. |
| Projection revision | Owner and nonnegative integer version | Advance in the same transaction as a visible change. Read the snapshot and revision together in a short read-only repeatable-read transaction. |

The reconciler loads committed, bound FG04 results outside the Quest write transaction, then locks the pending evaluation and rechecks eligibility against the stored rule version before updating the projection. Idempotency constraints and a consistent lock order prevent duplicate launches and writes on re-delivery or restart. Retry of an activity uses the existing attempt result. Retry of the Quest snapshot only reads. Approval of an official contract replaces these development bindings and ledgers without promoting their data.

[Development contract](contracts/fg07-dev-v0.md) · [FG04 submission](../../server/modules/lessons/attempts/submit.go) · [Release migration embed](../../database/embed.go)
