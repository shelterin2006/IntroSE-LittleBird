# Quickstart: FG07 Quest UI Validation

The client fixtures exercise controlled network cases. The opted-in `fg07-dev/v0` flow uses real FG01 sessions, Go HTTP endpoints and PostgreSQL. Official integration and Staging acceptance depend on D1–D3. [Source evidence review](spec.md#source-evidence-review)

## Local Checks

Use Node 24.22.x and the checked-in client lockfile. Run from the repository root.

```bash
cd src/client
npm ci
npm run typecheck
npm test -- features/quests shared/api.test.ts features/auth/auth-context.test.tsx features/lessons
npm test
npm run build
```

Use Vitest's existing jsdom setup and React Testing Library with `user-event`. Use the real route hierarchy with a memory router for navigation cases. Stub only network or browser boundaries as applicable. Use deferred responses for read ordering, session changes, and dropped replies. Run the expired-session and stale-401 cases through the real `request()` wrapper with controlled fetch replies. Include normal existing Lesson, Attempt and auth regressions. [Client package scripts](../../client/package.json) · [Vitest config](../../client/vitest.config.ts)

## Fixture Catalog

| Fixture | Contents and intended check |
| --- | --- |
| Empty and read errors | Successful empty list. Transient read failure followed by success. Malformed response, invalid order, and missing authority evidence. Each has a distinct expected state. |
| Ordered and partially complete | Quest order supplied by the service. Checkpoint order deliberately differs from lexical IDs. Include an available checkpoint with a lesson target, an in-progress checkpoint with an approved attempt, a completed checkpoint, a locked checkpoint and a locked quest. Give locks a supplied reason. |
| Activity targets and replay | Authorized lesson and attempt references, a destination that has become unavailable, an invalid destination, and completed checkpoints with and without replay permission. Provide one prior stored result and one distinct approved replay context. |
| Submission and freshness | One checkpoint and attempt with a common last confirmed state. Deliver a lost submit reply followed by a failed read, an older successful read, a definitive correlated incomplete read, or a confirmed completion. Include an unrelated attempt's result and controlled older/newer updates. |
| Grants and access | Confirmed completion with grant only, zone only, both, or neither yet confirmed. Use stable fixture identities for re-delivery, keep a supplied lock reason before unlock, and exercise late grant and zone updates in both orders. Include a result with no next action. |
| Learner and session | Two synthetic learners, an administrator, an expired session and a re-login as the same learner. Use synthetic absent and foreign references. Deliver A's late success and late 401 after B is active, and a separate valid 401 for B. |

Fixtures are controlled test data for the client. After approval, add de-identified contract examples and use their real field names at the consumer boundary. See the illustrative pending/incomplete pair in the specification. [Spec fixture examples](spec.md#contract-decisions-for-clarification) · [Client data model](data-model.md)

## Proposed Development Integration

Use a disposable PostgreSQL 18 database, Node 24.22.x and the repository Go toolchain. Use a separate Compose project and local database for Quest. Set the PG credentials and `DATABASE_URL` in your ignored local configuration. Point `TEST_DATABASE_URL` at a disposable PostgreSQL instance with a test role that can create isolated databases. [Database Compose file](../../database/compose.yaml)

From the repo root, start PostgreSQL and load the FG04 seed, then run the idempotent FG07 bootstrap. Bootstrap applies the isolated dev migration and seeds ordered checkpoints with published FG04 activities. It validates the designated disposable database name and a loopback or Unix-socket database target before writing. Keep the Compose service running to retain its database during browser reloads and API restarts. Use a persistent disposable Postgres instance to test restarting PostgreSQL itself.

```bash
# PostgreSQL option using the existing disposable Compose service
FG04_DB_NAME=littlebird_fg07_dev FG04_DB_PORT=55437 \
  docker compose -p littlebird-fg07-dev -f src/database/compose.yaml up -d fg04-db

# Set DATABASE_URL to that disposable database before these commands.
cd src
go run ./server/cmd/migrate
APP_ENV=development go run ./server/cmd/seedfg04
APP_ENV=development FG07_DEV_ENABLED=true go run ./server/cmd/seedfg07dev
APP_ENV=development FG07_DEV_ENABLED=true AUTH_COOKIE_SECURE=false go run ./server/cmd/api
```

Start the client in another terminal from the repo root. Vite proxies same-origin requests to the local API. Both flags default off. The Go opt-in uses real FG01 sessions and a local bind. Leave `DEV_PRINCIPAL` unset. For a non-default API port, set `LITTLEBIRD_API_TARGET=http://127.0.0.1:<port>` before running Vite.

```bash
VITE_FG07_DEV_ENABLED=true npm --prefix src/client run dev
```

Register two local test learners through FG01. With the same dev database configuration, rerun the bootstrap from `src/` using `APP_ENV=development FG07_DEV_ENABLED=true go run ./server/cmd/seedfg07dev --learner-email learner-a@example.test --learner-email learner-b@example.test`. Substitute your registered test addresses. Leave a third learner unassigned for the empty-list case. The seed preserves progress on rerun.

Open the local AppShell, sign in and go to Map. For **T013**, reach Quest through the keyboard and check that the link still renders during a map-read error. Open a startable checkpoint, save answers and submit. Return to Quest and check the confirmed result from the read. Reload and verify the same record. Replay an allowed checkpoint and check its distinct attempt and retained prior result. Exercise an incomplete attempt, lost submit reply, separate late confirmations and repeated outcomes using the developer test controls. Check the local database or sanitized response evidence for authoritative progress and stable outcome IDs.

For **T035**, switch saved references without remounting during a delayed or failed read. Check that the previous reference's private state and actions are gone, a lower revision for the new scope can load, and a same-scope Retry only reads. Switch learners during read or submit and verify that late responses and 401s cannot affect the next session. Use two real FG01 learner sessions to test denied references and launch attempts with zero writes.

Run the client checks above and the Go suites from `src/` with `TEST_DATABASE_URL` set. Capture command output, sanitized HTTP and DB observations, and viewport/focus evidence. Record development runs separately from the existing fixture and Staging evidence.

```bash
go vet ./server/... ./database/...
go test -race -count=1 -v ./server/modules/quests/... ./server/cmd/seedfg07dev/... ./server/cmd/api/...
go test -race -count=1 ./server/... ./database/...
go build ./server/... ./database/...
```

For **T051**, verify the Quest companion unit tests also run without `TEST_DATABASE_URL`. Use a verbose targeted run to distinguish passing unit cases from skipped PostgreSQL cases. Then run the PostgreSQL suites above with the disposable test URL.

```bash
env -u TEST_DATABASE_URL go test -race -count=1 -v ./server/modules/quests/dev -run '^TestUnit'
env -u TEST_DATABASE_URL go test -race ./...
```

[Development wire contract](contracts/fg07-dev-v0.md) · [Test file mapping](plan.md#verification-and-release-boundary) · [Development run evidence](../../../docs/test/fg07-quest-ui-development-evidence.md) · [Manual cases](../../../docs/test/fg07-quest-ui-staging.md)

## Staging Prerequisites

On 2026-12-02 the unauthenticated Staging root returned HTTP 302. The D01 evidence covers the earlier `f30deb2` image, and D02 assigns Quest acceptance to B4. Confirm the deployed FG07 build, contract, and approved QA sessions before running the 22 cases. [Source evidence review](spec.md#source-evidence-review)

1. Deploy the U06 client and the approved FG07 read/handoff with the same contract version. D1 needs authorized reads, refresh/notification behavior if present, confirmed freshness, and attempt correlation across reload. The learner session and protected routes rely on FG01.
2. Seed the D2 activities with linked lessons or other supported activities and real persisted attempts and results. Include current permissions, locks, and replay variants. Deploy the required activity result and confirmed progress integrations under FG04/FG05 as applicable.
3. Seed documented D3 grants, lock reasons, zone access states, and next actions using the approved staging data and FG06 map integration. Provide an authorized way to exercise delayed confirmation and ordering on Staging, including a saved submission with a lost reply, a definitively incomplete submission, and a read before Quest confirmation. Use the team's authorized QA controls for transient failures and delayed responses. Mark any scenario without a suitable control or real dependency as blocked.
4. Use two authorized synthetic learner accounts, an empty-quest account or seed reset, a non-learner role, and the team-approved session expiry setup. For local live verification with all dependencies available, run `npm run dev` and the matching Go API according to the repository README. The client uses the existing same-origin proxy. [Local setup](../../../README.md#getting-started) · [Vite dev proxy](../../client/vite.config.ts) · [D1–D3](spec.md#contract-decisions-for-clarification)

Capture build/commit, contract version, seed data set, browser, OS, viewport, outcome and defect reference in the eventual `docs/test/fg07-quest-ui-staging.md` and PR evidence. Use de-identified screenshots or request traces. Verify keyboard focus and status announcements in a browser, and record page entry time separately from confirmed data readiness. Use the supported desktop browser baseline and check 1280×800 and 1024 px width.

## Acceptance Matrix

The test filenames in the unit column are proposed companion files under `src/client/features/quests/` unless a different path is shown. The component column uses `quest-page.test.tsx` with the appropriate real provider, route and component. Hook tests are under `use-quest.test.tsx`. Staging is the contract-backed acceptance step for every row.

| Spec AC | Unit test and logic | Component test with fixtures | Staging evidence |
| --- | --- | --- | --- |
| AC1-01 Map entry and list | `quest-state.test.ts` preserves supplied order and selects authorized row actions. | From the map, use the Quest link under the learner shell. Open a quest and check labeled states and non-lexical order. | One activation from `/learn/map`. Check seeded quest list and exact checkpoint sequence. |
| AC1-02 Start or continue | `quest-state.test.ts` selects the supported lesson or approved attempt destination and return context. | Select Start and Continue on eligible rows. Verify the existing route and relevant activity context. | Open a published activity and resume a real associated attempt. Return to Quest from the activity. |
| AC1-03 Empty list | `quest-state.test.ts` yields empty only after a valid successful zero-quest read. | Resolve the empty response. Check its message and Back to map. | Open Quest as a learner with zero assigned quests and use the map action. |
| AC1-04 Read error and retry | `quest-api.test.ts` rejects failed or invalid input. `use-quest.test.tsx` verifies Retry invokes only the current read. | Reject the first read, activate Retry, resolve the read, and check the banner clears. Assert no activity writes. | Induce a temporary read failure, then recover. Record the Retry read and absence of writes. |
| AC1-05 Partial completion | `quest-state.test.ts` keeps completed checkpoints in position and exposes the appropriate remaining actions and reasons. | Render the mixed quest and check completed, eligible, and locked rows. | Compare the partial quest against seeded state on opening, activity return and reload. |
| AC1-06 Locked checkpoint | `quest-state.test.ts` preserves the reason and suppresses launch for a locked checkpoint. | Open a locked checkpoint or saved Quest link and verify there is no activity launch. | Check the reason and the service's denial for the locked checkpoint context. Verify no attempt was created. |
| AC1-07 Locked quest | `quest-state.test.ts` yields Locked and no Start or Continue on a denied quest row. | Verify reason text and absence of start/resume controls. | View a real locked quest and its approved reason. Confirm no launch is offered. |
| AC1-08 Linked activity unavailable | `quest-state.test.ts` maps unusable or unavailable targets to safe recovery without success. | Activate a previously available link that now fails and use the Quest or map recovery action. | Use an approved activity that became unavailable. Verify safe return and unchanged outcomes. |
| AC1-09 Keyboard navigation | `quest-state.test.ts` provides actions only for eligible rows. Visual focus is covered by component and browser checks. | Tab and use Enter for Quest, a checkpoint, Retry and a next action. Check focus and status text. | Run keyboard-only, confirm visible focus and readable labels, and check desktop widths. |
| AC2-01 Reload after completion | `use-quest.test.tsx` initiates a status read on entry, activity return and remount. `quest-state.test.ts` restores confirmed results. | Submit a linked activity fixture, return, then remount with loading followed by the same confirmed result. | Submit a real linked activity, return, reload the page, and verify persisted confirmed progress. |
| AC2-02 Confirmed reward and unlock | `quest-state.test.ts` maps each proof independently and selects authorized next action or map fallback. | Render grant only, unlock only and both. Verify the appropriate next action and map fallback. | Compare the UI with real issued grant and access evidence across the three outcome variants. Follow the available next action. |
| AC2-03 Lost reply and unreadable status | `quest-state.test.ts` retains pending on lost response and unreadable status. `use-quest.test.tsx` checks read-only recovery. | Drop the submit result and fail the Quest read. Show pending and Check status without new success. | Use QA failure controls for a lost submit reply followed by a failed read. Capture pending state and read-only recovery. |
| AC2-04 Lost reply after save | `quest-state.test.ts` accepts the correlated completion, with confirmed outcomes once. | Drop the reply, then resolve the current read with committed completion. Verify outcomes and next action. | Prove the submission committed while its reply was lost. Recover through the approved read and compare confirmed outcomes. |
| AC2-05 Lost reply and confirmed incomplete | `quest-state.test.ts` resolves only a definitive incomplete result for the relevant attempt. | Show pending until the matching definitive fixture arrives. Verify authorized recovery and no new success indicators. | Use a documented real attempt that resolves incomplete and verify the pending-to-incomplete transition and allowed recovery. |
| AC2-06 Replayed confirmation | `quest-state.test.ts` deduplicates outcomes and announcements by the approved identity. | Reopen a confirmed outcome and deliver the same result again. Verify one result and zero repeated announcements. | Repeat a read or use approved submit recovery for the same stored result. Verify exactly one granted outcome and no repeated award. |
| AC2-07 Replay activity | `quest-state.test.ts` separates result review from replay permission and preserves prior confirmed completion during replay. | Only the permitted row offers Replay and uses the approved route. Read prior completion after replay is interrupted. | Exercise permitted and denied checkpoint replay variants and verify the prior result and access remain as confirmed. |
| AC2-08 Successful read still pending | `quest-state.test.ts` leaves the current attempt pending when the read is older or correlated to a different attempt. | Return, remount and Retry with a valid older response. Check pending and read-only recovery. | Read Quest before the upstream confirmation completes, including reload. Verify the existing checkpoint result leaves the new attempt pending. |
| AC2-09 Late reward or unlock | `quest-state.test.ts` applies each verified outcome independently with the proper next action. | Confirm completion, then deliver each outcome late. Verify one success per outcome, lock reason until confirmed access, and approved navigation. | Exercise delayed grant and unlock in both orders. Compare UI timing and actions with authoritative records. |
| AC2-10 Older update after newer | `quest-state.test.ts` rejects older or repeated upstream snapshots. `use-quest.test.tsx` ignores superseded request completion. | Resolve controlled reads out of order and deliver an older authoritative revision after the newer state. Verify no regression or extra announcement. | Use the contract's real freshness evidence and QA response-order control. Verify current state remains intact. |
| AC3-01 Expired session | `src/client/shared/api.test.ts` checks current 401 dispatch. `use-quest.test.tsx` clears current private state and pending context. | Trigger a 401 mid-read or confirmation, then sign in. Check safe redirect, no private UI and a fresh authorized read. | Expire the learner session during Quest and activity confirmation. Verify denial, sign-in, and correct restored state. |
| AC3-02 Another learner's data | `quest-api.test.ts` and `quest-state.test.ts` map denied, absent and invalid private references to indistinguishable safe feedback. | Compare foreign and missing references under the authenticated route. Verify zero private detail and zero follow-on actions. | Use two authorized QA learners. Verify ownership denial for a protected foreign reference, equivalent feedback to absent, and unchanged records. |
| AC3-03 Learner changes during read | `use-quest.test.tsx` rejects obsolete contexts. `src/client/shared/api.test.ts` suppresses stale 401 broadcast. `src/client/features/auth/auth-context.test.tsx` checks session generation changes. | Drive AuthProvider and RequireRole with deferred fetch. Test late A success and late A 401 after B signs in and a same-learner re-login. | Switch between QA learners during a controlled read. Check no A data or actions appear, and B stays signed in after A's late response. |


## Test Quest on staging

The deployed Quest catalog is available with `APP_ENV=staging` or
`APP_ENV=production`. Keep the environment's normal PostgreSQL URL and HTTPS
origin and leave `DEV_PRINCIPAL` unset. API startup applies the Quest migrations
and advertises `questContract` in `GET /api/v1/health`. The packaged client uses
that response to show **Quests** for admins and learners. Deployment does not
require Quest-specific environment variables or sample data.

On a fresh database, sign in as an administrator and open `/admin/quests` to
create the first quest. Staging sample data is optional. Use it only on staging.

Configure the sample catalog with published, graded lessons accessible to
staging learners. Copy [the Quest configuration](../../database/dev/fg07/staging-quest.example.json)
to a writable file and replace the lesson UUIDs. The image includes the example
at `/usr/local/share/littlebird/staging-quest.example.json`.

| Quest | Key in the configuration | Checkpoints | Default activation score | Outcome |
| --- | --- | --- | --- | --- |
| Dispatch training | Top-level fields | First briefing, Field practice | 100% | Dispatch badge and Practice grounds |
| Signal Check | `signalCheck` | Read the signal, Confirm the message | 75% | Signal badge |
| Route Patrol | `routePatrol` | Read the route, File the patrol report | 80% | Patrol grounds |

Each sample uses two checkpoint lessons and a separate prerequisite. Use distinct
lessons across the samples when checking each activation independently. Omit a
sample's fields to leave its configuration intact. To add the two samples to an
existing catalog, use a file with just `signalCheck` and `routePatrol`. For entries
you include, the command reapplies their activation rule and preserves existing
assignments and checkpoint references.

```sh
seedfg07dev --quest-config /path/to/staging-quest.json
```

Sign in as an administrator and open **Quests** at `/admin/quests`.
Choose **New quest**, enter a title, select a separate prerequisite with a
minimum score, and add 1–10 checkpoints in sequence. Choose a distinct
published graded lesson and a pass threshold for each checkpoint. Set the
replay option and enter a completion badge name if needed. Save the draft
and publish it after reopening it from the catalog. The sample bootstrap is
optional.

The activation rule of a published quest can be edited for future assignments.
Learners with existing assignments keep their checkpoint rules. **Archive quest**
stops new assignments and preserves attempts and outcomes for those learners.
A zero-percent prerequisite still requires a stored graded submission.

Run the [quest management QA cases](../../../docs/test/fg07-quest-management-qa.md)
alongside the learner regression matrix. For local authoring QA, use the deployed
configuration with an isolated PostgreSQL database.

Sign in as a learner and open **Quest** on the staging map. Confirm that the
Quest card shows the required score and links to the prerequisite if it is
accessible. Follow the link and submit a result below the threshold. Return to
Quest and confirm that the card shows your best result so far. Submit a
qualifying attempt and use **Check quest status** to confirm the Quest opens
when the worker reconciles the saved result. Unlocking one Quest leaves the
other configured prerequisites visible.

Start or continue an active checkpoint from **Quest** to earn checkpoint credit.
A direct visit to the same lesson from the map shows a link back to Quest when
the lesson is a pending checkpoint in the learner's assigned catalog.

The worker also finds previously saved qualifying results. Reloading, repeating
a qualifying submission, or restarting the API preserves a single assignment
and the existing progress. Quest reads remain read-only. The first checkpoint
allows replay and unlocks the second on completion. The configured prototype
Quest outcomes stay in the Quest ledger.

This staging path exercises the current v0 contract and real persisted lesson
attempts. Official reward and zone rules still need D1–D3 approval. The
[staging checklist](../../../docs/test/fg07-quest-ui-staging.md) lists the
extra fixtures and fault controls for formal acceptance.
