# FG07 Quest UI Development Integration Evidence

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

**Run** December 2, 2026 on `feat/fg07-quest-ui` at a local worktree based on `7fe44fa`. The opt-in runtime used `fg07-dev/v0`, real FG01 sessions, the Go API and a disposable PostgreSQL 18 database. The two assigned learners and the unassigned learner were synthetic. The release contract and QA execution remain tracked separately. [Development quickstart](../../src/specs/006-fg07-quest-ui/quickstart.md#proposed-development-integration) · [Client fixture evidence](fg07-quest-ui-fixture-evidence.md) · [Staging execution record](fg07-quest-ui-staging.md#t025-execution-record)

## Reproduction

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

Follow the quickstart to run the normal migrations, seed FG04 content, then apply the isolated FG07 migration. Start the API and Vite with both dev flags enabled. Register three synthetic learners and run `seedfg07dev --learner-email` for two of them. The catalog contains First briefing followed by Field practice. Both require 100% on the linked FG04 attempt. Review is offered for stored results. Only First briefing permits replay after qualifying completion. The second checkpoint queues a demo badge and zone access, each with its own confirmation and revision.

Use Tab and Enter in Chrome to go from Map to Quest, Retry and Start. Check the saved Field practice reference before the prerequisite qualifies. Return from First briefing without submitting and Continue to the same attempt. To simulate a lost reply after commit, use browser interception to forward the v0 submit to Go, wait for its response, then close the browser request before delivering the response. Hold the next Quest read at HTTP 503 until the Retry banner renders, then restore the API. Inspect that Retry sends a bodyless GET and the read confirms the matching attempt. Complete Field practice and reload after both independent outcomes are confirmed. Open the other learner's saved attempt reference and compare the generic denial with an absent reference.

To exercise an unresolved save, drop the submit request before it reaches Go. Return with the same reference and reload. Check status while it remains pending, then reopen the same attempt and explicitly retry submission using non-qualifying answers. A matching committed result must switch the view to confirmed incomplete. Use the regular logout endpoint or expire the FG01 test session, then re-authenticate and verify a new authorized read.

## Acceptance trace

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

The case IDs follow the 22 acceptance scenarios in the specification. Browser fault controls intercepted local requests. Successful browser reads and mutations went through the Go API and PostgreSQL. The RTL suite runs controlled response ordering and session races in the test harness. [Specification](../../src/specs/006-fg07-quest-ui/spec.md#user-scenarios--testing)

| AC | Development evidence |
| --- | --- |
| AC1-01 | Chrome opened Quest in one activation from Map. FG07 returned the assigned quest and the checkpoint order First briefing → Field practice. |
| AC1-02 | Chrome Start and Continue opened the same persisted FG04 attempt. Review opened its submitted result. |
| AC1-03 | A real signed-in, unassigned learner received a successful empty list and the map return action. |
| AC1-04 | With the first Quest read unavailable, Chrome showed Retry. Activating it sent only GET and restored the confirmed list. |
| AC1-05 | After qualifying First briefing, Chrome retained its original position and exposed Start for Field practice. The fixture covers a mixed list that still contains another locked checkpoint. |
| AC1-06 | Chrome showed the prerequisite reason with no launch after opening the saved Field practice reference. The PostgreSQL tests assert denial before creating an attempt. |
| AC1-07 | PostgreSQL and component coverage exercise a fully locked quest with its reason and no actions. |
| AC1-08 | Controlled component and PostgreSQL cases cover activity unavailability on activation, the safe recovery message, and unchanged attempt and Quest outcomes. |
| AC1-09 | Desktop checks used Chrome at 1280 × 800 and 1024 × 800. Tab focus was visible and statuses and lock reasons appeared as text. The dev seed's next action is Return to map. |
| AC2-01 | Chrome returned from Field practice and reloaded to the same completed quest and checkpoints with one badge and one open zone. |
| AC2-02 | The development run confirmed both persisted outcomes and Return to map. Tests cover each outcome independently. The official Next destination awaits D3 and FG06. |
| AC2-03 | Chrome lost the submit response after server receipt and then encountered a 503 reading Quest. Pending, the status error and read-only Retry were visible. |
| AC2-04 | Following the dropped committed reply, the authorized read confirmed the same First briefing attempt. |
| AC2-05 | The 1024 px run recovered the same pending attempt explicitly, dropped its committed submit reply, and read confirmed incomplete. The authorized Start action returned. No reward or unlock appeared. |
| AC2-06 | Reopened results and repeated reads preserved one badge and one zone. PostgreSQL ledger tests check idempotent issuance independently of replay. |
| AC2-07 | Chrome Replay created a different bound attempt and retained the prior completion. Field practice offered Review with no Replay. |
| AC2-08 | Chrome reloaded a scoped attempt without a committed result. Check status sent only GET and kept pending. RTL proves that an older or unrelated result cannot settle it. |
| AC2-09 | PostgreSQL and component cases apply late reward and zone evidence independently. The zone keeps its lock reason until its own confirmation. The official Next destination awaits D3 and FG06. |
| AC2-10 | The controlled tests deliver a lower revision, repeated outcome identities and late responses. The confirmed view retains the newer state without a repeat announcement. |
| AC3-01 | Real-session PostgreSQL tests deny expired sessions. Chrome invalidated the session and re-authenticated into a fresh read. The route tests cover expiry during submit and confirmation. |
| AC3-02 | Learner B's signed-in browser received a 404 and the generic unavailable banner for A's saved reference. PostgreSQL tests compare denied and absent references and check for writes. |
| AC3-03 | RTL tests the late 200 and 401 cases on read, save, submit and Replay after a learner change and same-account re-login. |

## Results and desktop captures

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

| Check | Result |
| --- | --- |
| Node 24.22.3 targeted Vitest/RTL | 112/112 tests across 13 files. The filter was `features/quests shared/api.test.ts features/auth/auth-context.test.tsx features/lessons`. |
| Node 24.22.3 full Vitest | 126/126 tests across 19 files. |
| Client `npm run typecheck` and `npm run build` | Passed with TypeScript strict checking and Vite production build. |
| Go 1.27.3 with PostgreSQL 18.6 | Targeted `go test -race -count=1 -v` passed for the Quest service, bootstrap and composed API. Full `go test -race -count=1 ./server/... ./database/...`, `go vet` and `go build` passed. The test role created isolated databases. |
| Chrome 158.0.8127.89 on macOS 15.8.3 | Two local browser flows passed. Entry from Map took 107 ms including keyboard activation in the smoke run. The test checked confirmed data separately after Retry. |

All screens use synthetic learner accounts. [Locked checkpoint at 1280 × 800](evidence/u06-quest-dev-locked-1280.png) · [Independent outcomes after reload at 1280 × 800](evidence/u06-quest-dev-confirmed-1280.png) · [Pending and read-only Check status after reload at 1024 × 800](evidence/u06-quest-dev-pending-1024.png)

## Implementation boundaries

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

The development adapter decodes the versioned payload before rendering or navigating. The server derives ownership from FG01, reuses FG04 for attempt and answer persistence, and records Quest confirmation and outcomes under `fg07_dev`. The official adapter, outcome destinations and acceptance require approval and a matching deployed FG07 service. T024 tracks independent review. T025 is blocked with 0/22 scenarios run on Staging. [Versioned contract and replacement sequence](../../src/specs/006-fg07-quest-ui/contracts/fg07-dev-v0.md#replacement) · [Owner decisions](../../src/specs/006-fg07-quest-ui/spec.md#contract-decisions-for-clarification) · [Tasks](../../src/specs/006-fg07-quest-ui/tasks.md)

## Phase 14 regression verification

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

**Run** December 2, 2026 on Node 24.22.3 and Go 1.27.3. The registered client route tests used controlled responses. A separate Go run used a disposable PostgreSQL 18.6 instance over a local Unix socket. The earlier browser captures record the previous development run. T025 remains blocked with 0/22 Staging scenarios run. [Quickstart commands](../../src/specs/006-fg07-quest-ui/quickstart.md#proposed-development-integration) · [Staging record](fg07-quest-ui-staging.md#t025-execution-record)

| Task | Verified behavior and companion tests |
| --- | --- |
| T051 | The DB-free Go tests cover role and malformed-reference denial in `http_unit_test.go`, launch actions and exact read/submission scope in `read_unit_test.go`, and owner checks, stable replay and recovery in `service_unit_test.go`. `reconcile_unit_test.go` covers the captured score threshold, exact result, and revision only on a new evaluation. `outcomes_unit_test.go` covers independent confirmations, pending, and no revision bump on duplicate or early delivery. PostgreSQL tests still cover locks, persistence and transactions. |
| T052 | `quest-attempt-route.test.ts` and `quest-route.test.tsx` cover the full launch binding, missing or wrong Quest/checkpoint metadata for the same attempt, wrong or stale result ID, reload and Check status. A rejected binding leaves read-only recovery. The registered standalone Lesson and Attempt tests still pass. |
| T053 | `quest-contract-v0.test.ts`, `quest-api.test.ts` and `quest-route.test.tsx` verify valid collection and scoped reads, reject an extra quest or absent or foreign attempt evidence, and recover with a bodyless GET. An authorized matching `pending` response stays pending. |
| T054 | `quest-activity-reference.test.ts`, `quest-route.test.tsx` and the existing auth regressions cover same-document route remount, A → B → A, same-account logout and re-login, current expiry, late 200/401 and reload. A transient hint is cleared with its authenticated document session. Reload restores the Attempt pending prompt from the owned server response's durable intent. |

| Command or check | Passed | Skipped | Failed |
| --- | --- | --- | --- |
| Targeted Vitest and RTL | 147 tests across 15 files | 0 | 0 |
| Full client Vitest | 161 tests across 21 files | 0 | 0 |
| Client typecheck and Vite build | Both commands exited 0 | — | 0 |
| Quest unit race tests without `TEST_DATABASE_URL`, with `-run '^TestUnit'` | 87 cases across 14 test groups | 0 | 0 |
| Fresh full `env -u TEST_DATABASE_URL go test -race -count=1 -json ./...` from `src/` | 333 cases | 57 PostgreSQL cases, including 8 from FG07 | 0 |
| Fresh full `go test -race -count=1 -json ./...` with disposable PostgreSQL | 472 cases | 0 | 0 |
| `go vet ./...` and `go build ./...` from `src/` | Both commands exited 0 | — | 0 |

Go totals count the most specific reported test or subtest. A group whose child tests skipped does not count as an executed case. The requested `env -u TEST_DATABASE_URL go test -race ./...` also exited 0. The uncached JSON run above records individual passes and skips.

## Phase 15 Map read verification

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

**Run** December 2, 2026 on Node 24.22.3. Eight T055 cases use the registered Map and Quest routes, the auth provider and the real request wrapper with controlled responses. The cases hold each Map GET after entry to Quest, deliver an old 401 after learner B signs in, repeat the delayed 401 after Retry, switch learners on a ready or loading Map, and verify sign-in recovery after a current 401. They also check that the Quest entry is available while Map is loading or showing a read error. Six of these cases reproduced the failure on the original code. The completed run passed with the Map reads scoped by session and operation. [Registered-route tests](../../src/client/features/quests/quest-route.test.tsx)

| Check | Result |
| --- | --- |
| `npm --prefix src/client test -- features/quests/quest-route.test.tsx shared/api.test.ts features/auth/auth-context.test.tsx` | 64 tests passed across 3 files |
| `npm --prefix src/client test` | 169 tests passed across 21 files |
| `npm --prefix src/client run typecheck` | Passed |
| `npm --prefix src/client run build` | Passed |

T025 remains 0/22 on Staging. [Staging execution record](fg07-quest-ui-staging.md#t025-execution-record)

## SCRUM-54 draft PR verification

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

The review branch starts from `staging` at `10c80d5`. The registered-route test resumes a standalone attempt, submits it, and starts its replay through the Lesson preflight. The Quest route tests check exact attempt correlation, pending and read-only recovery, separate late outcomes, and session isolation.

| Command | Result |
| --- | --- |
| Client baseline check and `npm ci` | Locked versions verified with Node 24.22.2. Installation completed. |
| Targeted Quest, Map, request, auth and Lesson/Attempt Vitest | 167 passed across 20 files. |
| Full client `npm test` | 193 passed across 30 files. |
| Client `npm run typecheck` and `npm run build` | Both passed. |
| `env -u TEST_DATABASE_URL go test -race -count=1 -json ./...` | 391 passed, 69 database cases skipped, and none failed. All 87 Quest unit cases ran. |
| `go test -race -count=1 -json ./...` with disposable PostgreSQL 18.6 | 544 passed with zero skips or failures. |
| `go vet ./...` and `go build ./...` | Both passed. |
| Markdown lint, `actionlint` and the approved migration guard | Passed. The guard fixtures rejected all six drift cases. |

Chrome 158 exercised keyboard entry, the checkpoint lock reason, Start, same-attempt Continue, Review, distinct Replay, the dropped submit response, Retry with only GET, confirmed reload, an empty assignment and a server 404 for a foreign learner. It showed a single badge and open zone after their server updates. At 1280 × 800 and 1024 × 800 the Quest screen fit without horizontal scrolling. Normal Map and Quest navigation reported zero browser console errors. The local seed uses placeholder lesson media. [Confirmed outcomes at 1280 × 800](evidence/u06-quest-scrum54-confirmed-1280.png) · [Quest after entering from Map at 1024 × 800](evidence/u06-quest-scrum54-map-entry-1024.png)

A second Chrome run dropped submit before the server recorded intent. The scoped Quest read stayed pending after reload and Check status sent one bodyless GET. Continue reopened the same attempt and the transient prompt cleared. A separate submission committed an incomplete result even though the reply was dropped. The matching Quest read showed confirmed incomplete, no grant or unlock, and the authorized Start action. Signing back in recovered the same server result. [Pending after reload at 1024 × 800](evidence/u06-quest-scrum54-pending-1024.png)

T025 is 0/22 on Staging. Owner approval for D1–D3, official FG07 integration, the Quest Figma link and independent review are pending. [Staging execution record](fg07-quest-ui-staging.md#t025-execution-record)
