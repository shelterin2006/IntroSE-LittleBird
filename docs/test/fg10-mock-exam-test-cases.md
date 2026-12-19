# FG10 PA5 QA Verification — Timed Mock Exams

<!-- markdownlint-disable MD022 -->

## Overview & Environment
Performed by: Le Tran Nguyen Ngoc | Reviewed by: Su Truong Giang | Edited by: Le Tran Nguyen Ngoc

| Item | Value |
| --- | --- |
| Tasks and scope | TASK-65 and TASK-68. UC-MCK-01 timed mock exam and UC-MCK-02 results and review regression. |
| Tested Build | `efc505a`, from `git rev-parse --short HEAD` on `test/pa5-qa-fg03-fg09-fg10`. The local staged release base was `91b3f92`. |
| Execution Date | 2026-12-14. Local logs are timestamped 2026-12-15 ICT, corresponding to 2026-12-14 UTC. |
| Environment | Linux, Go 1.27.3, local PostgreSQL using `TEST_DATABASE_URL="$DATABASE_URL"`, Node 24.24.0 and Vitest 5.1.1. Node was outside the repository's pinned 24.22.x patch line. Supplemental client verification used jsdom and headless Google Chrome. |
| Supplemental commit | Unmerged `feat/fg10-mock-exam` at `1e51d34`, extracted with `git archive` into a temporary directory. It is not an ancestor of the Tested Build. PostgreSQL tests applied existing migrations to isolated test schemas. |

### Implementation availability

- At `efc505a`, `src/specs/007-fg10-mock-exam/`, `src/server/cmd/api/mock_integration_test.go` and `src/client/features/mockexam/` are absent from the Git tree. [The API composition](../../src/server/cmd/api/main.go) registers no mock routes. [The client router](../../src/client/app.tsx) opens the Placement Diagnosis page and has no mock exam lobby, attempt or result route.
- [The current attempts model](../../src/server/modules/lessons/attempts/model.go) exposes lesson and diagnostic kinds. [The registered handlers](../../src/server/modules/lessons/attempts/http.go) cover those flows, with no timed Mock Test start or result. Existing assessment schema and vocabulary restrictions alone do not make a mock exam runnable.
- At `1e51d34`, all requested FG10 paths exist. The specification, plan, test sources and route registration were inspected in that snapshot. The learner entry is **NEXUS Scan → Timed Mock Tests**, which is distinct from Placement. The feature pins a mock manifest and deadline in PostgreSQL, and separates active payloads from scored result and review payloads.

## Test Execution Summary
Performed by: Le Tran Nguyen Ngoc | Reviewed by: Su Truong Giang | Edited by: Le Tran Nguyen Ngoc

### Sprint 5 case verdicts for `efc505a`

| Scope | Total | Pass | Fail | Blocked |
| --- | ---: | ---: | ---: | ---: |
| UC-MCK-01 functional cases | 10 | 0 | 0 | 10 |
| UC-MCK-02 regression cases | 6 | 0 | 0 | 6 |
| Total | 16 | 0 | 0 | 16 |

| Evidence | Execution and outcome |
| --- | --- |
| C1 — Go, current build | From `src/`, `TEST_DATABASE_URL="$DATABASE_URL" go test -v -count=1 -run TestMock ./server/...`. Exit 0 with **zero matching tests**. Package output reported `[no tests to run]` or `[no test files]`; the run supplied no FG10 PostgreSQL execution evidence. |
| C2 — Vitest, current build | From `src/client/`, `npm test -- features/mockexam`. Exit 1 with **No test files found**. |
| C3 — Git tree and route audit, current build | `git rev-parse --short HEAD`, `git ls-tree -r --name-only HEAD` and inspection of `app.tsx`, `main.go` and the attempt handlers. The FG10 implementation is absent at this SHA. |
| F1 — Go, feature snapshot only | Same PostgreSQL-enabled `TestMock` command at `1e51d34`. **6 passed**, including `TestMockExamPostgresLifecycle`, the exact-cutoff and late-save tests, DTO projection, route protection and score projection. |
| F2 — Vitest, feature snapshot only | Same `npm test -- features/mockexam` command at `1e51d34`. **9 passed across 2 files**. The component tests use mocked API responses. The frontend also passed the TypeScript and Vite production build. |
| F3 — Go, feature snapshot only | **2 passed.** Ran `TestEstimateMockDoesNotExtrapolate` and `TestBirdieProviderRequiresOwnedSubmittedReviewAndNoActiveMock` separately because neither name matches `TestMock`. |
| F4 — Browser and PostgreSQL, feature snapshot only | Temporary harness served the built client and real router with seeded forms and real session cookies. Chromium verified lobby/start, reconnect and F5, lock, submission and static review. The router returned 403 to an authenticated admin. A separate free-chat request while the learner had an active mock returned 200 and reached a local stub provider. The harness passed its assertions, including reproducing that defect. |

The case verdicts apply to `efc505a`. F1–F4 provide evidence for the unmerged snapshot only. None of the Sprint 5 cases could reach an FG10 entry point.

## UC-MCK-01 Functional Test Cases
Performed by: Le Tran Nguyen Ngoc | Reviewed by: Su Truong Giang | Edited by: Le Tran Nguyen Ngoc

Run the walkthrough with a published full mock and a partial mock, a draft control, an unrelated Placement form, two learner sessions and a non-learner session.

| Test Case ID | UC ID | Scenario | Steps | Expected Result | Execution Date | Tested Build | Status | Actual Result | Evidence | Linked Bug ID |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| TC-MCK-01 | UC-MCK-01 | Lobby scope, counts and time limits | 1. Open NEXUS Scan and select **Timed Mock Tests**. 2. Compare full and partial cards with their published forms. 3. Check that unpublished and Placement forms are excluded. | Only eligible published `mock_full` and `mock_partial` forms appear with scope, covered Parts, actual item count and configured time limit. | 2026-12-14 | `efc505a` | Blocked | Current NEXUS Scan has no mock lobby. The feature fixture supplied a 200-item, 120-minute full form and a 2-item, 3-minute partial form. Chromium rendered both scope cards and both time limits. The Go fixture excluded the published Placement control, and the branch query filters on published status. | C1–C3. F1 lifecycle, F2 lobby component, F4 browser. | — |
| TC-MCK-02 | UC-MCK-01 | Start and authoritative deadline | 1. Start a timed form. 2. Capture attempt ID, server time and deadline. 3. Compare server-start plus duration with stored `deadline_at`, and verify elapsed time decreases. | A new attempt pins the form and its timing policy. The server clock and stored deadline govern the countdown and answer cutoff. | 2026-12-14 | `efc505a` | Blocked | Current API has no mock start or timer contract. On the feature snapshot, the SQL fixture created a mock and reissued Start, receiving the same ID and deadline; the server unit covered the equality boundary. Chromium showed an elapsed countdown tied to the unchanged deadline. | C1–C3. F1 lifecycle and cutoff tests, F2 timer tests, F4 browser. | — |
| TC-MCK-03 | UC-MCK-01 | Part-grouped question locator and saved progress | 1. Navigate between Parts and groups. 2. Save an answer. 3. Jump by question number and inspect the current marker, answered state and progress. | Navigator groups by TOEIC Part, preserves original numbering, and counts only server-confirmed saves. | 2026-12-14 | `efc505a` | Blocked | Current client has no mock question navigator. The feature component test rendered Part groups, showed saved progress and kept numbering on jumps. | C2/C3. F2 navigator and grouped-listening tests. | [BUG-MCK-03](#bug-report) (historical feature fix) |
| TC-MCK-04 | UC-MCK-01 | F5 and reconnection without resetting the timer | 1. Save an answer and jump to a different question. 2. Go offline briefly, reconnect, and press F5. 3. Compare the restored state with the original attempt and deadline. | The same attempt restores confirmed answers and cursor; the original deadline remains unchanged and time continues to elapse during interruption. | 2026-12-14 | `efc505a` | Blocked | No mock session read or resume route exists in the current build. Chromium went offline for two seconds, reconnected, and fully reloaded. It restored one saved answer and the second-question cursor with the same attempt ID and exact deadline. The countdown continued to decrease. | C1–C3. F1 lifecycle, F2 restoration fixture, F4 browser. | — |
| TC-MCK-05 | UC-MCK-01 | Lobby lock with an active mock | 1. Start a partial mock and leave to the lobby. 2. Inspect Resume and disabled Start on the other form. 3. Attempt another form start via the authenticated test client. | The lobby exposes resume for the active attempt, prevents starting another and returns 409 `MOCK_ACTIVE` with the active reference. | 2026-12-14 | `efc505a` | Blocked | No current lobby or active-mock state exists. Chromium showed Resume and disabled the other Start. The authenticated start request for the other form returned 409 `MOCK_ACTIVE`. | C1–C3. F2 lobby lock fixture and F4 browser/router. | — |
| TC-MCK-06 | UC-MCK-01 | Early submission and unanswered confirmation | 1. Save one answer and leave at least one blank. 2. Open **Submit Mock Test**. 3. Inspect the numbers, return, then confirm. 4. Repeat with a stale unanswered list. | Warning shows server-confirmed unanswered numbers. Returning keeps the session running. Confirm submits when the warning matches; stale warning receives 409 and updated numbers. | 2026-12-14 | `efc505a` | Blocked | There is no current mock confirmation UI or submit contract. Chromium showed question 2 as unanswered, allowed cancel and then accepted confirmation. PostgreSQL rejected a stale acknowledgement with 409. | C1–C3. F1 lifecycle, F2 modal test, F4 browser. | — |
| TC-MCK-07 | UC-MCK-01 | Auto-submit on expiry and late-save exclusion | 1. Leave a timed attempt active until zero. 2. Repeat with browser disconnected. 3. At or beyond cutoff, send a changed answer and retry submission. | Connected UI requests expiry once. Server can finalize from pre-deadline saves without browser input, excludes late changes and persists one result. A late PATCH can return the canonical submitted status with HTTP 200. | 2026-12-14 | `efc505a` | Blocked | No mock expiry worker or cutoff is wired into the current API. On the feature snapshot, fake timers triggered one expiry request. PostgreSQL's explicit expiry sweep finalized without a browser request; retries kept one summary and the late change left the result unchanged. The equality case passed in the service unit test. | C1–C3. F1 expiry lifecycle and exact-cutoff tests. F2 fake timer. | — |
| TC-MCK-08 | UC-MCK-01 | Active payload omits keys and explanations | 1. Start and read an active attempt. 2. Inspect raw response fields and an active result request. 3. Compare with legitimate post-submit content. | Active data contains question text/options but omits answer keys, static explanations, correctness and grade. Result rejects early access. | 2026-12-14 | `efc505a` | Blocked | There are no current mock payloads to inspect. On the feature snapshot, the safe projection and PostgreSQL Start assertions withheld the key identifier, explanation fixture and secret metadata. Owner's early result returned 409. Shared resource and cache paths were not exhaustively tested. | C1–C3. F1 DTO and lifecycle tests. | — |
| TC-MCK-09 | UC-MCK-01 | Distraction-free exam and Birdie restrictions | 1. Inspect active exam for Birdie AI and Save Word. 2. Check the attempt-specific Birdie guard while active. 3. With the same test learner, check whether the normal Birdie route remains available outside the exam. | No Birdie or Save Word on the active test. Server rejects new Birdie requests from the test learner until submission, including from another screen or tab. | 2026-12-14 | `efc505a` | Blocked | No current active mock screen exists. At `1e51d34`, the UI fixture had neither control and the mock-specific endpoint returned 409. A separate authenticated request to normal Birdie free chat returned 200 and reached the stub provider once with a mock still active. | C1–C3. F1 lifecycle, F2 active UI, F3 mock-specific guard, F4 recorded free-chat dispatch. | [BUG-MCK-01](#bug-report) (feature snapshot) |
| TC-MCK-10 | UC-MCK-01 | Authentication, ownership and early results | 1. Request the lobby signed out and as a non-learner. 2. As another learner, read or change an owner's mock and request its result. 3. As owner, request the result before submission. | 401 signed out, 403 authenticated non-learner, 404 for foreign attempts and 409 for the owner's early result. | 2026-12-14 | `efc505a` | Blocked | The current build never registers those protected mock routes. The feature tests observed signed-out lobby 401, cross-learner read/write/result 404 and owner early result 409. F4 also verified 403 from the real-session mock lobby for an admin. | C1–C3. F1 route protection and lifecycle, F4 production router fixture. | — |

## UC-MCK-02 Result and Review Regression
Performed by: Le Tran Nguyen Ngoc | Reviewed by: Su Truong Giang | Edited by: Le Tran Nguyen Ngoc

| Test Case ID | Scenario and steps | Expected Result | Execution Date | Tested Build | Status | Actual Result and evidence |
| --- | --- | --- | --- | --- | --- | --- |
| TC-MCK-R01 | Open submitted full and partial results and compare scores and labels. | Listening, Reading and Total appear under **Internal Practice Estimate** when an eligible policy yields a score. Unavailable forms display the fallback. | 2026-12-14 | `efc505a` | Blocked | No mock result route on the Tested Build. The feature SQL fixture returned 5 Listening, 5 Reading and 10 Total under its synthetic conversion table. The partial returned unavailable. F1/F3 covered the projection and no extrapolation; F2 rendered the estimate label and sample scores. |
| TC-MCK-R02 | Compare covered-Part accuracy and denominator with submitted item outcomes. | Each covered Part shows correct count, total and accuracy. Uncovered Parts are omitted. | 2026-12-14 | `efc505a` | Blocked | No mock breakdown on the Tested Build. The feature browser showed **Part 5: 0% (0/2)** for its partial fixture. The handler filters out uncovered Parts. F1 verified result counts in the SQL fixture, and F4 verified the rendered breakdown. |
| TC-MCK-R03 | Switch between **All**, **Mistakes** and **Unanswered** on a mixed result. | Mistakes lists incorrect answered items. Unanswered lists only blanks. The view handles an empty filter. | 2026-12-14 | `efc505a` | Blocked | No mock review screen on the Tested Build. F2 and F4 distinguished incorrect from unanswered and switched displayed items between filters. |
| TC-MCK-R04 | Submit a form with a known DB-seeded explanation, then inspect item review. | Static explanation from the frozen assessment content is displayed with the correct answer after submission. | 2026-12-14 | `efc505a` | Blocked | No current mock static review. F1 seeded **Stored static hint** in DB-backed content, excluded it on Start and observed it on result. F2 and F4 displayed the DB-backed review item. |
| TC-MCK-R05 | Open a submitted result, click **Ask Birdie AI to Explain**, and inject or receive unavailable status. | Opening the result triggers no AI. The explicit action receives a graceful unavailable response and preserves static review. | 2026-12-14 | `efc505a` | Blocked | No mock Birdie action on the Tested Build. F1 received a 503 on the owned submitted item. F2 and F4 verified no automatic request and preserved static explanation after one click returned 503. |
| TC-MCK-R06 | Use the explicit review action with a configured provider and owned submitted attempt. | An eligible request returns supplemental AI explanation on demand. | 2026-12-14 | `efc505a` | Blocked | No current mock review provider route. The feature handler passed with an injected unit-test provider (F3), but the production router has no `WithMockBirdie` hookup, so live provider success is also unverified there. See [BUG-MCK-02](#bug-report). |

## Test Review & Refinement Notes
Performed by: Le Tran Nguyen Ngoc | Reviewed by: Su Truong Giang | Edited by: Le Tran Nguyen Ngoc

- Recorded the SHA for each evidence source. A successful test in an isolated unmerged snapshot does not establish availability in the release candidate.
- Used the published mock policy for expected duration and item counts. The full fixture has all seven Parts, and the partial fixture exercises a limited form without a full-score conversion.
- Checked canonical status and unchanged results after late writes alongside HTTP status. The feature contract permits a late save to return submitted status with 200 while discarding the payload.
- Checked both client control visibility and server-side provider admission. Suppressing the Birdie control in the active exam and guarding a mock review endpoint do not prove the same learner is blocked at the normal Birdie entry point.
- Split result estimate, Part breakdown, filters, DB explanations, fallback and successful provider delivery so the unavailable state does not count as verification of live AI delivery.

## Bug Report
Performed by: Le Tran Nguyen Ngoc | Reviewed by: Su Truong Giang | Edited by: Le Tran Nguyen Ngoc

The two open findings below apply to the unmerged FG10 feature snapshot. All Sprint 5 cases are blocked by absent FG10 implementation.

| Bug ID | Linked Case | Reproduction | Expected vs Actual | Severity | Tested Build | Owner | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| BUG-MCK-01 | TC-MCK-09 | In the isolated feature fixture, start a mock as a learner, then use ordinary Birdie free chat in the same authenticated session while it remains active. | Expected no provider dispatch until submission. The normal Birdie endpoint returned 200 and the stub received one call. The mock-specific Birdie route returned 409. | High | `1e51d34` only | FG10 Backend / FG08 Birdie (suggested) | Open |
| BUG-MCK-02 | TC-MCK-R06 | Submit an owned mock and choose **Ask Birdie AI to Explain** in its result. Compare the composed route with the injected-provider unit setup. | With a configured provider the action should return a supplemental explanation. The production router does not inject the mock explainer and responds with 503. Static review remains usable. | Medium | `1e51d34` only | FG10 Backend / FG08 Birdie (suggested) | Open — provider integration |
| BUG-MCK-03 | TC-MCK-03 | In a grouped Listening item, start playback and navigate among its questions. | One shared single-play stream should stay mounted within the group. Commit `44928d1` fixed the grouped audio behavior. The existing grouped playback component test passed in F2. | Medium | `1e51d34` only | FG10 Frontend | Fixed on feature branch |
