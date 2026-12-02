# Implementation Plan: FG07 Quest UI

**Branch** `feat/fg07-quest-ui` · **Date** 2026-12-02 · **Task** U06 / SCRUM-54 · **Owner** Sử Trường Giang · [Feature specification](spec.md)

**Status** The opted-in development flow uses the proposed `fg07-dev/v0` contract. Official binding and Staging acceptance await D1–D3 owner approval. [Clarification](spec.md#contract-decisions-for-clarification) · [Development evidence](../../../docs/test/fg07-quest-ui-development-evidence.md)

## Summary

Add the one-activation Quest link to `/learn/map` and the protected `/learn/quests` page inside the learner AppShell. In opted-in development, the app follows Map → Quest → Lesson/Attempt → submit → Quest confirmation using authenticated Go HTTP endpoints and PostgreSQL persistence. Build on the existing FG04 attempt and progress services. Keep the provisional contract behind a client adapter and a small server module so the owners can replace either side independently. Fix T035 before connecting T013.

## Technical Context

- **Client stack** — TypeScript 6.0.3 with `strict: true`, React and React DOM 19.3.1, Vite 8.3.6, Node 24.22.x, and the existing React Router 8.5.1. Phaser 4.2.1 remains the map engine. Quest uses React DOM. [Version baseline](../../../requirements.txt) · [Client manifest](../../client/package.json) · [TypeScript config](../../client/tsconfig.json)
- **Server and storage** — Go 1.27 with toolchain 1.27.3, existing chi and pgx, and PostgreSQL 18 as used by repository Compose and CI. Reuse FG01 session middleware, FG04 grading and attempt persistence, and the existing lesson progress read for the Map. Persist Quest-only catalog, bindings, evaluations and outcomes in an isolated development schema. [Go module](../../go.mod) · [API composition](../../server/cmd/api/main.go) · [Disposable database](../../database/compose.yaml) · [CI verification](../../../.github/workflows/reusable-verify.yml)
- **Shared client** — Reuse `RequireRole`, `AuthProvider`, `AppShell`, `request()`, `StatusBanner` and existing `--sh-*` tokens. Authoritative order, attempt binding, lock state, progression, grants and zone access arrive from the server. [Router](../../client/app.tsx) · [Client tokens](../../client/public/prototype/story.css)
- **Testing and platform** — Existing Vitest with jsdom, React Testing Library and `user-event`, plus Go unit and PostgreSQL integration tests. Exercise supported desktop browsers and keyboard navigation at 1280×800 and a minimum width of 1024px. [Vitest configuration](../../client/vitest.config.ts) · [UI/UX requirements](../../../docs/requirements/vision-ui-ux-input.md)
- **Performance and scale** — One entry activation from Map. Coalesce duplicate checks and cancel superseded reads. Use short indexed reads scoped to the learner and bounded reconciliation batches. The one-second in-app navigation target is measured separately from confirmation latency. [Constitution performance requirements](../../.specify/memory/constitution.md#performance-and-scalability)
- **Authority** — D01/D02 substantiate existing session and lesson behavior. T12's Quest routes and `LessonCompleted` remain proposals. The reviewed Go router has no FG07 registration. This plan supplies a development source and leaves official policy with FG07, the Technical Lead and the relevant FG04–FG06 owners. [Source evidence](spec.md#source-evidence-review) · [Team request on PR #20](https://github.com/shelterin2006/IntroSE-LittleBird/pull/20#issuecomment-7348849976)

## Constitution Check

| Check | Before research | After Phase 1 design |
| --- | --- | --- |
| Scope and ownership | U06 owner, SCRUM-54 and 22 ACs identified. Development scope authorized. | Satisfied for development planning. Record the actual Jira URL before PR review. D1–D3 remain unresolved for official integration. |
| Technology standards | Existing React, Go and PostgreSQL composition identified. | Satisfied for design. Reuse manifests and dependencies. Verify the implementation on Node 24.22.x and the repository Go and PostgreSQL baseline. |
| Structure and documentation | Spec Kit under `src/`. | Satisfied for design. App and server code stay under `src/`. UI lead's Figma link, executed Staging evidence and course exports remain delivery work. |
| Validation | Existing client fixture suite and desktop evidence available. | Satisfied for design. Companion tests, real local PostgreSQL integration and the 22-case matrix are mapped. Development integration and Staging have no new run evidence from this plan. [Fixture evidence](../../../docs/test/fg07-quest-ui-fixture-evidence.md#clean-lockfile-revalidation) · [Staging QA](../../../docs/test/fg07-quest-ui-staging.md) |
| Security and AI accountability | Session, ownership and denied-action risks identified. | Satisfied for design. Enforce session and resource ownership server-side, deny malformed or foreign references, bind retries and writes to the active context, and isolate dev migrations and data. Add non-secret placeholders to `.env.example` when implementing the flags. Record implementation assistance through the project disclosure workflow. |
| Delivery and review | The existing `feat/fg07-quest-ui` task branch is in scope. | Satisfied for planning. PR to `staging`, independent review, and environment-specific evidence remain required. The development opt-in stays out of Staging and Production. |
| Product quality | Accessibility, confirmation, privacy and ordering are in the ACs. | Satisfied for design. Route, stale responses, duplicate outcomes, loss recovery and real server checks are mapped in the validation guide. [Acceptance matrix](quickstart.md#acceptance-matrix) |

The development design gate is satisfied. Official contract binding and Staging acceptance remain gated by owner decisions and the corresponding deployed services. No constitution exception is needed.

## Project Structure

### Documentation

```text
src/specs/006-fg07-quest-ui/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── tasks.md
└── contracts/
    ├── quest-ui.md
    └── fg07-dev-v0.md
```

### Source Code

```text
src/
├── client/
│   ├── app.tsx, shared/api.ts
│   └── features/
│       ├── auth/, shell/, world/WorldMap.tsx, lessons/
│       └── quests/   # QuestPage, read lifecycle, state, adapter and version decoder
├── server/
│   ├── cmd/api/                  # Conditional module composition, existing FG01/FG04 routes
│   ├── cmd/seedfg07dev/            # Proposed explicit dev schema setup and demo seed
│   └── modules/
│       ├── lessons/               # Existing attempts, grading and progress
│       └── quests/dev/            # Proposed HTTP, service/rules, PG store and reconciler
└── database/
    └── dev/fg07/migrations/        # Proposed SQL outside the release migration embed
```

Keep unknown JSON decoding in `quest-contract-v0.ts` and scoped HTTP plus normalization in `quest-api.ts`. Keep view decisions in `quest-state.ts` and operation lifetime in `use-quest.ts`. The backend HTTP layer decodes and extracts the session, the service owns decisions through storage and FG04 interfaces, and the PostgreSQL store owns transactions and constraints. Use the existing router, layout and activity UI. [UI integration boundary](contracts/quest-ui.md) · [Development wire contract](contracts/fg07-dev-v0.md)

## Phase 0 — Research

The existing authenticated router, attempt service and progress read can support a development slice. Design decisions cover owner-scoped reads, reference lifetime, reuse of FG04 without nested transactions, isolated persistence, and the later adapter swap. Preserve the recorded D01/D02 and T12 evidence as release context. [Research decisions](research.md)

## Phase 1 — Development Design

### Implementation Order

1. **T035 first.** Fix retention and response fencing with an explicit protected read key. Prove A → B without remounting during loading, recoverable error and equal/lower revision, as well as candidate late 200/401 responses after a session or reference change.
2. **T013 next.** Add the router and Map link under an opt-in, and test navigation under the real learner layout. Wire the route to the development adapter once the service supports all required reads. Leave the default route and menu behavior inactive until configured.
3. Implement the version decoder, adapter, dev API and persistence, then connect Quest launch, AttemptStudy submission and measured return behavior. Validate local persistence with a real database. Keep client fixture adapters in test harnesses. Address the existing live-dependent tasks with separate official binding and Staging evidence.

### Entry, Layout, and Activity Routes

- Put a keyboard-operable Quest link in `WorldMap`'s mission sidebar outside the map data-ready branch. Use `RequireRole` and `AppShell` for `/learn/quests`. Enable the client only with Vite development mode and explicit `VITE_FG07_DEV_ENABLED=true`. Register development HTTP routes only in `APP_ENV=development` with `FG07_DEV_ENABLED=true` and the designated development schema present. Default off. An enabled UI with an unavailable service offers safe recovery through the existing banner and Map link.
- Use the server's ordered checkpoints and permitted actions. For development, Start, Continue, Review and Replay call the protected launch operation and route to the returned FG04 Attempt. A linked Lesson briefing may show the published content. Its Quest start uses the same protected launch instead of the standalone lesson cache. Keep ordinary Lesson/Attempt routes and standalone behavior.
- When the linked attempt is reloaded, use an owner-authorized server binding lookup. Plan an optional `questContext` annotation on the existing authenticated Attempt read in development for a bound attempt. It carries the development contract version and validated quest/checkpoint/attempt references. Return targets are same-app Quest URLs derived from the verified reference. Browser location and session storage supply hints. They do not grant permissions. Failed or mismatched lookup with a Quest context withholds actions and offers safe recovery.
- Scope the initial Attempt read while its development context is being resolved. For a Quest-owned attempt, flush answer saves before submission and scope FG04 reads, saves, submit, replay and navigation to the active operation. Use the v0 submit route, retain the same opaque attempt hint in the development session over reload until verified, and return to Quest for a read. Hide generic Replay for a Quest-bound result unless routed through its authorized action. The backend rejects generic submit for dev-bound attempts so a missing URL hint cannot bypass the Quest handoff. Authorize attempts and their activity operations on the server.

### Read Lifecycle and Confirmed State

| Trigger | Planned behavior |
| --- | --- |
| Entry or reload | Wait for learner auth, then issue a scoped GET. Restore recorded pending intent through the current learner's binding. A supplied attempt hint selects evidence to check. |
| Return after activity or lost submit reply | Read fresh state for the same quest, checkpoint and attempt. FG04 result feedback and Quest confirmation are separate. A timeout or absent result leaves confirmation pending. |
| Retry or Check status | Repeat the same GET with the active scope. Keep pending reward or unlock checks available after completion. Writes stay in the explicit activity actions. |
| Late outcome | Apply the incoming revision only in the current scope. Each issued reward and confirmed unlock can arrive independently using its own ID. |
| Session or reference changes | Invalidate previous operations and scope immediately, abort whenever possible, and remove its retained data, actions, pending correlation and announcement state. |

Use the auth provider's session generation for identity changes, including the same learner signing in again. Define the protected read key from the active contract adapter and normalized quest, checkpoint and attempt selectors. Distinguish this key from the per-request operation identity, which advances on Retry and refresh. Render, retain on error, compare revisions and reconcile submissions only within the same session generation and read key. Compare revisions only for that pair, so B's lower revision is accepted after leaving A. Allow an in-scope load or recoverable error to display last-confirmed data without actions that need fresh permission. Check the active scope and operation before the wrapper emits a 401 and before state changes, announcements or navigation. A current 401 uses the existing auth guard.

### Server Write Path and Persistence

- In one PostgreSQL transaction, lock the learner's Quest state, recheck prerequisites and permission, reuse FG04 to create the attempt in that transaction, and persist the binding and idempotency record. Use a transaction-aware FG04 start primitive or a transaction-bound store adapter so the public standalone wrapper retains its existing behavior. Continue and Review reuse a verified attempt. Serialize submission intent and answer saves on the same attempt lock so a save cannot race an accepted submit.
- Persist submit intent before grading. FG04 stores the result and attempt status in its existing atomic submit transaction. On interruption, a bounded in-process reconciliation runner reads committed results for bound attempts with pending intent and applies an idempotent evaluation. No extra broker or `LessonCompleted` delivery dependency is required for development. If grading has no committed result, the learner can explicitly recover the same attempt through submit. GET and Retry cause zero mutations.
- Apply recorded completion and each independent reward or zone confirmation in transactions with stable unique identities. Increment the learner revision in the same transaction as each visible change. Use a consistent read-only snapshot for the projection. Keep the prior checkpoint completion and issued outcomes during a new replay. Isolate development progress, grants and zone access from FG05 XP and FG06 release decisions. [Data model](data-model.md)

### Error Handling and Access Control

Use distinct loading, confirmed empty, pending, definitive incomplete, verified, and failed read states. A failed decode or unknown contract version shows a safe verification error with read-only Retry. Denied, absent and invalid private references use the same generic unavailable state. Derive ownership from FG01 session context, validate typed route targets, and require permission checks for launch and submit. Development routes use normal learner sessions and reject configuration with the static development principal. Do not enable either development opt-in outside a disposable database and local dev host. The allowlisted Next destination is available after the matching access confirmation. Otherwise offer Return to map. [Contract](contracts/fg07-dev-v0.md)

### Verification and Release Boundary

| Rule | Companion tests planned |
| --- | --- |
| T035 session/reference fence, status, and freshness | `src/client/features/quests/use-quest.test.tsx`, `quest-state.test.ts`, `quest-references.test.tsx`, and `src/client/shared/api.test.ts` |
| Decoder/version/invalid destination and scoped read-only Retry | `src/client/features/quests/quest-contract-v0.test.ts`, `quest-api.test.ts`, and `quest-page.test.tsx` |
| T013 route/keyboard entry and validated Attempt context | `src/client/features/quests/quest-route.test.tsx` and `src/client/features/lessons/{LessonStudy,AttemptStudy}.test.tsx` |
| Eligibility, replay, commit and outcome rules | `src/server/modules/quests/dev/service_test.go` for positive, boundary and denied cases. `store_test.go` covers PostgreSQL rollback, duplicate writes and restart. `http_test.go` covers versioned read/write semantics and two learner sessions. |
| Runtime dev isolation and existing app regressions | `src/server/cmd/api/main_test.go` covers disabled routes and anonymous, admin, owner and foreign actions through router composition. Run existing auth and FG04 regressions. |

After approval, select the official client adapter and runtime service binding using D1–D3. Support only confirmed data fields, actions and ordering for that version. Keep replacement contract tests and rerun the 22 AC scenarios on Staging with official data. Development ledgers do not migrate to official data. No new acceptance result is asserted by this plan. [Migration boundary](contracts/fg07-dev-v0.md#replacement) · [Quickstart and validation](quickstart.md)

## Phase 1 Deliverables

- [Research decisions and dependencies](research.md)
- [Client projection and development storage model](data-model.md)
- [Quest UI and upstream integration boundary](contracts/quest-ui.md)
- [Proposed development contract](contracts/fg07-dev-v0.md)
- [Quickstart, fixture catalog, and 22-case validation matrix](quickstart.md)
