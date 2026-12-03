# Research: FG07 Quest UI

## Route and Design Reuse

**Decision** Propose `/learn/quests` under the existing learner branch and AppShell, with a normal Quest link in the map's mission sidebar.

**Rationale** The router already separates the learner shell from the immersive Attempt scene. The map sidebar exists outside the successful map/progress response, so the Quest entry can stay available through map data errors and Phaser fallback. The shell already supplies skip navigation and a main landmark. [Router](../../client/app.tsx) · [WorldMap](../../client/features/world/WorldMap.tsx) · [AppShell](../../client/features/shell/AppShell.tsx)

**Alternatives considered** A Phaser hit target requires keyboard and fallback equivalents. A separate full-screen route would duplicate the learner shell for a list and detail view.

## Read Authority and Retry

**Decision** Use the proposed owner-scoped `fg07-dev/v0` snapshot in explicitly opted-in development and the owner-approved read for official integration. Reuse `request()` and the normal same-origin session. Treat activity return, submission or an authorized notification as a trigger to obtain current state.

**Rationale** The existing lesson progress endpoint summarizes lesson and TOEIC Part activity. The lesson result identifies an activity submission. Quest order, completion conditions, ownership decisions, confirmed grants, and zone access need the FG07-approved sources. `request<T>()` casts decoded JSON to its type parameter, so the new consumer must validate the approved payload before rendering or using destinations. [Lesson progress handler](../../server/modules/lessons/progress/progress.go) · [FG04 contract](../004-fg04-lessons-validation/contracts/http.md) · [Request wrapper](../../client/shared/api.ts)

**Alternatives considered** Inferring Quest outcomes from lesson results, total EXP or cached lesson state cannot verify which checkpoint completed or which outcome was granted. For development, use user-triggered read-only Check status with a bounded server reconciler for committed results. Official polling or event delivery awaits D1.

## Session Races and Failure States

**Decision** Guard both the Quest state commit and earlier request-level auth side effects with the current session and read context. Compare server-provided freshness within an explicit protected read key, distinct from request sequence and session generation. Use a verified-empty state only for a valid confirmed empty payload.

**Rationale** The shared wrapper dispatches a global unauthorized event for a JSON 401 before the caller catches the error. The provider responds by clearing identity. A component-only stale response check therefore misses the case where learner A's late 401 clears learner B. An opt-in context and cancellation path for Quest requests preserve the existing default callers. [Request wrapper](../../client/shared/api.ts) · [Auth provider](../../client/features/auth/auth-context.tsx) · [Learner guard](../../client/shared/route-guards.tsx)

**Alternatives considered** Cancellation alone can lose a race with response parsing or an already queued completion. Arrival order can misidentify old server state as new. T035 requires checking the protected reference as well as the session. A retention check on generation alone can display an obsolete snapshot when A and B use the same session. Scope-safe revision checks allow a lower revision for B.

## Lesson, Attempt, and Replay

**Decision** Reuse existing Lesson/Attempt UI and FG04 grading. For development, authorize creation and association at a protected launch, restore the binding on reload, and send the linked submit through the development adapter. Official integration uses the approved handoff.

**Rationale** Standalone Lesson resume currently reads session storage by lesson ID. Attempt offers a general lesson replay and recovery after lost submit. The Quest path needs an owner-scoped attempt reference and the checkpoint's own permissions. Existing standalone behavior has independent scopes and regression coverage. [Lesson route](../../client/features/lessons/LessonStudy.tsx) · [Attempt route](../../client/features/lessons/AttemptStudy.tsx) · [Activity API](../../client/features/lessons/lesson-api.ts)

**Alternatives considered** Reimplementing the study route would duplicate answer recovery and grading. Trusting a browser-provided return URL or generic lesson replay for Quest would bypass its presentation and permission rules.

## Test Strategy

**Decision** Colocate companion tests for pure state and decoding logic, then use the existing Vitest and RTL harness for route, auth, and UI behavior. Verify the proposed API with two learner sessions and real PostgreSQL locally. Run official contract-backed acceptance on Staging.

**Rationale** The client already uses jsdom, `MemoryRouter`, `user-event`, and deferred promises. Deferred responses make retries and session-switch races reproducible. The stale 401 component test must exercise the real wrapper against controlled fetch responses to cover its event dispatch. Browser checks can verify visible focus, the real server's authorization and true reload behavior. [Attempt tests](../../client/features/lessons/AttemptStudy.test.tsx) · [Auth tests](../../client/features/auth/auth-context.test.tsx) · [Wrapper tests](../../client/shared/api.test.ts)

**Alternatives considered** Component stubs alone cannot observe the wrapper side effect. Real-time sleeps add test variability. Fixture coverage cannot establish real access controls or persisted progression.

## Go and PostgreSQL Development Integration

**Decision** Mount the preview under the existing API only when opted in, use normal FG01 sessions, and reuse the FG04 attempt service and stored result. Use a development schema and explicit bootstrap outside the release migration embed. Keep the Map on its existing progress read.

**Rationale** FG04 already owns grading, idempotent submit and publication checks. Its existing `StartLesson` opens its own transaction. A small transaction-bound integration permits permission checks, attempt creation and binding in one commit. Persisting submit intent and reconciling the committed result independently gives durable recovery and keeps GET read-only. The static dev principal bypasses normal session restoration, so development Quest uses real learner sessions. [FG04 start](../../server/modules/lessons/attempts/service.go) · [Submit](../../server/modules/lessons/attempts/submit.go) · [PG store](../../server/modules/lessons/persistence/postgres/store.go) · [Router](../../server/cmd/api/main.go) · [Migration embed](../../database/embed.go)

**Alternatives considered** Two independent launch commits can strand a created attempt. A new grading engine duplicates FG04. The draft event pipeline requires additional infrastructure and approval. Generating outcomes on GET conflicts with read-only Retry. The development reconciler consumes committed results and supports a later swap to an approved event.

## Development Policies and Contract Replacement

**Decision** Use a deterministic seed of published FG04 lessons with configurable thresholds, prerequisites and replay eligibility. Record stable demo grants and zone access separately. Choose the official contract and service adapters only after owner approval.

**Rationale** Demonstration can validate qualifying, incomplete, pending, locked and replay paths against real persistence. Immutable launch policy versions and unique outcome keys allow retry after interruption and preserve prior outcomes. An isolated ledger keeps demo rules from changing FG05 XP or FG06 release zones. The UI receives typed, normalized data through the adapter boundary. [Development contract](contracts/fg07-dev-v0.md) · [Scope and evidence](spec.md#contract-decisions-for-clarification)

**Alternatives considered** Hard-coded browser policy would bypass server authority. Sharing provisional and release tables risks carrying demo data into the official contract.

## Outstanding Owner Decisions

| Dependency | Resolution required | What the design can establish now |
| --- | --- | --- |
| D1 — FG07 and Technical Lead | Approved read and post-submit handoff, pre/post-correlation and reload rules, event behavior if applicable, freshness metadata, and paired pending and confirmed-incomplete payloads | Proposed persisted attempt correlation, read-only recovery and response fencing |
| D2 — FG07 and activity owner | Approved ordered checkpoint/activity definitions, start/resume destinations, saved-result and replay rules and authorization | Proposed authorized launch and outcome policy with a deterministic dev catalog |
| D3 — FG07 with FG05 and FG06 | Evidence of issued grants and open access, stable outcome identity, lock reasons, authorized next action, and delay/reconciliation rules | Proposed independent dev ledgers and deterministic late-update validation |

The read contract request on PR #20 remains unanswered in the checked discussion. PR #16 covers lesson EXP and PR #20 describes the proposed FG06 map handoff. Link the approved FG07 artifacts and sample payloads in the specification once owners reply. [D1–D3](spec.md#contract-decisions-for-clarification) · [Team request](https://github.com/shelterin2006/IntroSE-LittleBird/pull/20#issuecomment-7348849976) · [FG05 progress PR](https://github.com/shelterin2006/IntroSE-LittleBird/pull/16)
