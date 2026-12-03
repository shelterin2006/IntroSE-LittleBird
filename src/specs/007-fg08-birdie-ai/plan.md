# Implementation Plan: FG08 Birdie AI

**Branch** `feat/fg08-birdie-ai` | **Date** 2026-12-03 | **Spec** [FG08 specification](spec.md)

**Input** FG08 spec and Birdie AI MVP plan v0.3 §§4–11.

## Summary

Mount one React widget in permitted learning and submitted review views. Register two authenticated Go handlers and use one GroqCloud client. Only review and practice actions read education records. Roll out B5 with Lesson and Placement review, and gate tutoring on authoritative coverage for every enabled restricted mode.

## Technical Context

- **Language and dependencies** Go 1.27/toolchain 1.27.3, Node 24.22.x, TypeScript 6.0.3 strict, React 19.3.1, Vite 8.3.6 and Phaser 4.2.1 per root requirements and client manifests. Use existing router, session auth, pgx and Go HTTP client.
- **Storage** Existing PostgreSQL records and widget RAM. Use bounded content-free counters in one generation process. Fail closed on lost quota state until the budget is verifiable or reset. Multiple generation replicas require shared reservation state. Browser and API use the existing Docker build.
- **Testing** Go unit and PostgreSQL integration, Vitest client, mocked provider CI and explicit live tests. Target 15 seconds total, at most one call per model and zero paid usage.
- **Scope** Three actions, two routes, one widget, disabled FG09 contexts. See [research](research.md), [data model](data-model.md), [contract](contracts/birdie-api.md) and [validation guide](quickstart.md).

## Constitution Check

| Gate | Before research | After design |
| --- | --- | --- |
| Scope and ownership | Three stories and reviewer alignment identified | BIR-01–23 mapped in spec. Project Plan names Nguyễn Diệp Thân as FG08 owner and Huỳnh Thanh Phúc as reviewer. Jira [TASK-66](https://nguyendiepthan.atlassian.net/browse/TASK-66) is In Progress and assigned to Diệp Thân Nguyễn. Independent PR review evidence is pending. The requester approved the CHK015 design baseline on 2026-12-03. |
| Technical alignment | Repo stack required | Docker and CI confirm src/client. Live account and integration contracts remain verification gates. |
| Structure and docs | Spec artifacts under src | The requester asked for a custom widget. Implementation uses the existing Birdie prototype as the UI reference. Record the independent design review and any required Figma link in the course documentation before release. |
| Validation | Companion tests and critical integration required | File mapping and commands below and in quickstart. |
| Security and AI | Authorization, privacy and default deny required | Per-action allowlists, authoritative state, bounded provider calls, prohibited-data validation before both model calls, and no conversation retention. Update .env.example and record assistance in the agreed AI-LOG. Shared log path unverified. |
| Delivery | Branch from staging and PR to staging | Before opening the PR, record related tests/builds, available formatting and lint results, secret scan and the PR template evidence. Record independent review, B5 live demo and B6 regression against staging. Verify backup/restore and deployment/rollback evidence for release, then record production smoke after authorized deployment. |
| Product quality | Quality, latency and UX targets proposed | Test keyboard and Vietnamese display, safety, provider failure, latency and correctness. Targets are unmeasured. |

## Project Structure

### Documentation (this feature)

`src/specs/007-fg08-birdie-ai/` contains spec, plan, research, data model, contracts and quickstart.

### Source Code (repository root)

| Area | Existing path and planned integration |
| --- | --- |
| Runtime frontend | `docker/Dockerfile` builds `src/client`, also tested in `.github/workflows/test.yml`. `src/frontend` is a separate prototype directory. |
| Learning and review | `src/client/app.tsx` routes `/learn/lessons/:lessonId` to LessonStudy and `/learn/attempts/:attemptId` to AttemptStudy. Add shared widget under proposed `src/client/features/birdie/`. Mount on permitted lesson teaching and in `src/client/features/lessons/AttemptFeedback.tsx` for submitted Lesson and Placement. Practice starts from either entry. `/learn/diagnosis` selects Placement via DiagnosisPage, with review on the attempt route. |
| HTTP and DB | `src/server/cmd/api/main.go` composes handlers and shared PostgreSQL pool. Register an authenticated Chi group at /api/birdie parallel to /api/v1 in newAPIHandler, retaining the API cross-origin protection and middleware. Reuse src/server/modules/auth/middleware.go Authenticate and src/server/shared/auth/principal.go. Use a backward-compatible AbortSignal and explicit same-origin Birdie path in src/client/shared/api.ts, which defaults to /api/v1. Vite and the deployment entrypoint already proxy /api. Proposed package `src/server/modules/birdie`. |
| FG02/04 | `src/server/modules/content/handler.go` and `src/server/modules/lessons/attempts` own visibility, attempts and review. Reuse `persistence/codec.go`, `persistence/postgres/store.go`, and pinned media access. Resolve only owned submitted items using the stored key/version. Reuse src/server/modules/lessons/delivery/content_adapter.go published candidates and intersect with actor placement and visibility rules. |
| FG03/05 | `src/server/modules/profile/onboarding.go` provides minutes and placement stage. `src/server/modules/lessons/persistence/postgres/progress.go` and `src/server/modules/lessons/progress/progress.go` expose aggregate observations. Item mistakes require an authorized existing submitted-record read. Null accuracy is unknown. |
| Activity state | FG03 diagnostic and FG04 lesson attempts use `src/server/modules/lessons/attempts/model.go` and `src/database/migrations/0005_fg04_attempts.up.sql`. B5 needs an authoritative learner-wide check. FG07 scene/trial adapters and FG10 live Mock state integration require verification. `src/database/migrations/0015_test_attempts.up.sql` alone establishes a schema, not an authoritative runtime contract. |

### Delivery and validation

1. Inventory enabled modes and approved fixtures. Run a minimal direct provider probe for both models with the approved schema and Qwen images before core integration when account verification allows. Independent mock implementation can proceed while live access is pending.
2. Add authoritative learner-wide guards and intake, fallback and delivery checks. Existing unfinished Lesson/Placement attempts remain active through leaving or resuming until persisted submission. Put the start-side lock in the existing attempt persistence transaction. Use the same learner-scoped PostgreSQL lock for the final fallback access check and bounded request write. Release it before the model response wait and verify both orderings with separate database sessions. FG07/FG10 adapters must document authoritative start and terminal states and prove that their attempt starts participate in the same ordering. The widget checks availability at least every two seconds while open and foreground, clears on denied or stale checks, and rechecks after resuming.
3. Validate privacy at the provider boundary for both models. Use action-specific educational projections and check actual provider request bodies in tests. Log only operational metadata. Test quota reservations for text, media and completion including reasoning, usage gaps and reset recovery. Treat unknown-scope upstream failures as unavailable without fallback. Enforce the 15-second server route budget with a response tail and discard an entire practice response when a provider-visible candidate loses access.
4. Run pre-PR checks, then demonstrate three live B5 actions with FG09 absent, Lesson and Placement review, a compatible fallback, authoritative blocking for enabled modes and reviewer scoring of each demo. Verify the FG09 controls stay disabled. B6 adds the broader quality evaluation, regression and newly approved review surfaces. Keep release evidence content-free using fixture aliases, outcomes, build metadata and defect links.
5. Use companion tests in `src/server/modules/birdie/{policy,contract,service,review,practice,groq,quota,http,egress,validator}_test.go` and PostgreSQL/API integration for ownership, state transitions, restart and pinned versions. Use `src/client/features/birdie/BirdieWidget.test.tsx` for history, policy freshness and stale responses. Keep manual steps and expected outcomes in `docs/test/fg08-birdie-validation.md` and map BIR cases into the shared PA5 suite.
6. Follow the [approved CHK015 baseline](spec.md#chk015-acceptance-baseline--2026-12-03) for US01, read-only full-stack evidence and text-only fallback within GroqCloud. For BIR-T02, record the deliberate difference from source plan §9. FG08 skips fallback on unclassified upstream failures. Source plan §9 permits a call when a healthy alternate route appears plausible. Model, media and quota capability checks and B5/B6 runtime evidence remain pending.

## Complexity Tracking

The feature uses the existing client, API and PostgreSQL deployment.

## Durable quota correction

BIR-20 now requires PostgreSQL reservations and persisted cooldowns across restarts. Migration 0018 adds content-free learner/model/time/token reservations and scope cooldown/bootstrap state. A single advisory lock serializes reservations and reconciliation across API instances. Daily application counts use UTC boundaries and configured provider windows use rolling reservations.

Remove the startup-relative 24-hour wait. On the first database initialization only, unknown legacy application usage is blocked until the next UTC day. An operator may select BIRDIE_QUOTA_BOOTSTRAP=confirmed-clear only after verifying no earlier local application usage. The stored bootstrap decision survives restart. Groq enforces actual organization limits and external usage.

HTTP 429 persists Retry-After and exhausted request/token reset windows. Request reset headers describe daily requests and token reset headers describe minute tokens, and do not establish daily token availability. Unknown 429 scope creates a shared cooldown and suppresses fallback. A positively model-scoped limit can use the other model within the existing policy and budget. Diagnostics distinguish RATE_LIMITED, PROVIDER_RATE_LIMIT, PROVIDER_COOLDOWN, INVALID_CREDENTIALS, AI_UNAVAILABLE and QUOTA_STORAGE_UNAVAILABLE.

Live validation on 2026-12-03 produced schema-valid Qwen replies (217/255 tokens) and a schema-valid GPT-OSS reply (611 total tokens including input). Repeated combined live smoke also exposed intermittent provider failures or invalid candidates, a subsequent combined smoke passed; see test-evidence.md for the latest run and its limits. Tokens are operational usage metadata. No response text was retained. PostgreSQL restart/concurrency/cooldown test and package race tests passed. Remaining verification includes the full repository suite, actual API restart test and deployment migration guard review.

## UI integration correction

Use the same BirdieWidget in Lesson preparation and a native modal dialog in WorldMap. Store dialog visibility only in React state, pause/resume the existing NightCityWorld via its public adapter, and unmount the widget on close. Extend availability with authenticated UTC daily model-call allowance from existing durable reservations. The account figure excludes other users and does not advertise Groq capacity. Fix session cookie scope at the existing auth boundary (/api) and expire the old /api/v1 cookie on login/logout; maintain HttpOnly/Secure/SameSite protections. Browser evidence and repeatable opt-in synthetic-text script are recorded in test-evidence.md.
