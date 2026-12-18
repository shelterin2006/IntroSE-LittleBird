# TASK-86 — Test and Bug Report: FG01 (UC-ACC-02) and FG05 (UC-PRG-01)

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Antigravity

## 1. Scope, build and environment

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Antigravity

| Item | Value |
| --- | --- |
| Use cases | UC-ACC-02 Log In (FG01: TASK-32); UC-PRG-01 View Progress and Study Plan (FG05: TASK-44, TASK-45, TASK-51) |
| Tested build | `staging` commit `d839cc2` + PR #84 (`fix/fg01-fg05-qa-tests`), database migrations through `0027_revert_lesson_tutorials` |
| Environment | Local PostgreSQL 18 (`littlebird-dev-db`, real schema per test), Go 1.27 (`go vet` + `go test -count=1`), React 19 + Vitest 5.1.1 + TypeScript 6.0.3 (`tsc --noEmit` + `vite build`) |
| Execution date | 2026-12-18 |
| Automated suites | `src/server/modules/auth/qa_fg01_test.go`, `src/server/modules/lessons/persistence/postgres/qa_fg05_test.go`, `src/server/modules/lessons/progress/qa_fg05_progress_test.go`, `src/client/features/qa-fg01-fg05-test-cases.test.tsx` |
| Summary | **20 / 20 Pass** (after fixing 2 FG01 client defects `BUG-FG01-01` and `BUG-FG01-02` found during execution and retesting) |

## 2. Review and refinement of PA3/PA4 Spec Kit test cases

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Antigravity

- **FG01 sources:** `docs/test/fg01-auth-test-results.md` and `src/specs/001-fg01-auth-rbac/spec.md`. Refined and expanded into 10 functional test cases (`ACC02-01`–`ACC02-10`) covering login, cookie flags, email normalization, logout revocation, invalid/unknown/disabled credential parity, role enforcement, guest/expired session rejection, and post-login cross-role redirect safety.
- **FG05 sources:** `docs/test/fg05-progress-manual-tests.md` and `src/specs/006-fg05-progress-exp/spec.md`. Refined and expanded into 10 functional test cases (`PRG01-01`–`PRG01-10`) covering single EXP award idempotency, history persistence, learner data isolation, `0%` vs unassessed distinction, level thresholds (`Lv1`–`Lv10`), weighted Listening/Reading accuracy, cursor pagination validation, `study-v1` recommendations ranking/budget, and learner-only RBAC.

## 3. UC-ACC-02 — Log In and Session Access Control (FG01)

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Antigravity

| TC ID | Flow | Ref | Steps | Expected | Date | Result | Actual | Evidence | Bug |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| ACC02-01 | Positive | UC-ACC-02 | POST `/api/v1/auth/login` with valid learner credentials; call `/api/v1/auth/me` and open `/learn/map` | `200`, `HttpOnly` `SameSite=Lax` cookie issued, `/auth/me` returns `role: "learner"`, `/learn/map` opens | 2026-12-18 | Pass | Login `200`, cookie `HttpOnly` + `SameSite=Lax`, `/auth/me` `200` with `role: "learner"`, UI opened World Map | `TestQA_FG01_01_LoginLogoutAndWrongPassword`, `qa-fg01-fg05-test-cases.test.tsx` | – |
| ACC02-02 | Alternative | UC-ACC-02 | Login with mixed-case and whitespace-padded email (`"  MAP3.DEMO@LittleBird.LOCAL  "`) | Normalized email authenticates with `200` | 2026-12-18 | Pass | Login returned `200` with active learner session | `TestQA_FG01_01_LoginLogoutAndWrongPassword` | – |
| ACC02-03 | Positive | UC-ACC-03 | Call `POST /api/v1/auth/logout`; replay previous session cookie on `/api/v1/auth/me`; open `/learn/map` | Logout `204`, session revoked, replayed cookie returns `401`, UI returns to `/login` | 2026-12-18 | Pass | Logout `204`, replayed cookie `401`, UI redirected to `/login` | `TestQA_FG01_01_LoginLogoutAndWrongPassword`, `qa-fg01-fg05-test-cases.test.tsx` | – |
| ACC02-04 | Error | UC-ACC-02 | Submit valid email with wrong password on `/login` and API | API returns `401 invalid_credentials` without cookie; UI displays invalid-credentials error (not session-expired) | 2026-12-18 | Pass (Retested) | Initial run failed (`BUG-FG01-01`: UI showed "Your session has ended"); fixed in `api.ts` and retested Pass showing `"Invalid email or password."` | `TestQA_FG01_01_LoginLogoutAndWrongPassword`, `qa-fg01-fg05-test-cases.test.tsx` | BUG-FG01-01 |
| ACC02-05 | Error | UC-ACC-02 | Login with unregistered email (`nobody@littlebird.local`) | Generic `401 invalid_credentials` identical to wrong password (no account enumeration) | 2026-12-18 | Pass | Returned `401 invalid_credentials`, no cookies set | `TestQA_FG01_01_LoginLogoutAndWrongPassword` | – |
| ACC02-06 | Error | UC-ACC-02 | Mark account `status = 'disabled'` in PostgreSQL; attempt login | Rejected with generic `401 invalid_credentials` | 2026-12-18 | Pass | Returned `401 invalid_credentials` | `TestQA_FG01_01_LoginLogoutAndWrongPassword` | – |
| ACC02-07 | Error | UC-ACC-02 / RBAC | Learner accesses `/learn/*` and `/admin/*`; Admin accesses `/admin/*` and `/learn/*` | Own workspace `200`; cross-role API `403`; UI shows Access Denied for learner on `/admin/*` and redirects admin to `/admin/lessons` | 2026-12-18 | Pass | Learner `200`/`403` + UI "Access denied"; Admin `200`/`403` + UI redirected to Gig Editor | `TestQA_FG01_02_RoleAccessAndExpiredSession`, `qa-fg01-fg05-test-cases.test.tsx` | – |
| ACC02-08 | Error | UC-SYS-01 | Unauthenticated guest accesses `/learn/map` and `/admin/lessons` (API & UI) | API returns `401`; UI redirects to `/login` | 2026-12-18 | Pass | Both endpoints returned `401`; UI redirected to `/login` | `TestQA_FG01_02_RoleAccessAndExpiredSession`, `qa-fg01-fg05-test-cases.test.tsx` | – |
| ACC02-09 | Error | UC-SYS-01 | Expire learner's session (`expires_at < now()`) in PostgreSQL; access protected API and emit `401` in UI | API returns `401` on learner and admin routes; UI clears stale identity and redirects to `/login` | 2026-12-18 | Pass | Both API probes returned `401`; UI cleared identity and returned to `/login` | `TestQA_FG01_02_RoleAccessAndExpiredSession`, `qa-fg01-fg05-test-cases.test.tsx` | – |
| ACC02-10 | Alternative | UC-ACC-02 | Guest visits `/admin/lessons` (redirected to `/login` with `state.from`), then logs in as learner; also test `/vocabulary` and external open-redirect URLs | Learner is routed to learner default path (not Access Denied); `/vocabulary` preserved for learners; external URLs rejected | 2026-12-18 | Pass (Retested) | Initial audit found `BUG-FG01-02` (`LoginPage` ignored role on `state.from`); fixed with `returnPathForRole` and verified Pass | `auth-validation.test.ts`, `qa-fg01-fg05-test-cases.test.tsx` | BUG-FG01-02 |

## 4. UC-PRG-01 — View Progress and Study Plan (FG05)

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Antigravity

| TC ID | Flow | Ref | Steps | Expected | Date | Result | Actual | Evidence | Bug |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| PRG01-01 | Positive | UC-PRG-01 | Learner A starts and submits a lesson with `completion_exp = 10`; reload progress & history | EXP increases `0 -> 10`; history has 1 row for the attempt; totals persist across reload and render on Hero | 2026-12-18 | Pass | `TotalEXP = 10`, `len(history) = 1` matching `attemptId`, Hero rendered `"10 EXP"` | `TestQA_FG05_01_SingleExpAwardAndHistoryPersistence`, `qa-fg01-fg05-test-cases.test.tsx` | – |
| PRG01-02 | Alternative | UC-PRG-01 | Repeat `Submit` with the exact same `attemptId` | Idempotent success; EXP stays `10`; history stays 1 row | 2026-12-18 | Pass | Repeat submit returned stored result; `TotalEXP = 10`, `len(history) = 1` | `TestQA_FG05_01_SingleExpAwardAndHistoryPersistence` | – |
| PRG01-03 | Alternative | UC-PRG-01 | Start and submit a second distinct attempt of the same lesson | EXP awarded strictly once per `(owner_id, lesson_id)` (`TotalEXP = 10`) | 2026-12-18 | Pass | `TotalEXP` remained `10` after second attempt submission | `TestQA_FG05_01_SingleExpAwardAndHistoryPersistence` | – |
| PRG01-04 | Positive | UC-PRG-01 | Learner B submits 2 attempts (3/4 = 75%) while Learner A submits 1 attempt (0/2 = 0%) | Learner A and Learner B summaries remain strictly isolated with zero cross-account leakage | 2026-12-18 | Pass | Learner B kept `75% (3/4)` before and after Learner A's `0% (0/2)` submission | `TestQA_FG05_02_LearnerIsolationAndZeroPercentVsUnassessed` | – |
| PRG01-05 | Positive | UC-PRG-01 | Compare unassessed Listening skill (`totalCount = 0`) vs assessed Reading Part 6 (`0/2`) in API and Hero UI | API returns `nil` for unassessed and `0.0` for `0/2`; UI shows `"Not assessed"` / `"no data yet"` vs `"0% · 0/2"` | 2026-12-18 | Pass | API `Listening.Accuracy == nil`, `Reading.Accuracy == 0`; UI displayed `"Not assessed"` and `"0% · 0/2"` | `TestQA_FG05_02_LearnerIsolationAndZeroPercentVsUnassessed`, `qa-fg01-fg05-test-cases.test.tsx` | – |
| PRG01-06 | Positive | UC-PRG-01 | Evaluate `progress.Load` at `0`, `200`, `500`, and `7500` EXP | Maps to `Lv1` (next `200`), `Lv2` (next `500`), `Lv3` (next `1000`), and `Lv10` (`NextLevelEXP = nil`) | 2026-12-18 | Pass | All 4 level thresholds and `NextLevelEXP` values matched spec | `TestQA_FG05_06_LevelThresholdsAndWeightedSkills`, `ProfilePage.test.tsx` | – |
| PRG01-07 | Positive | UC-PRG-01 | Aggregate Part 1 (`3/4`) + Part 2 (`3/6`) into Listening and Part 5 (`8/10`) into Reading | Weighted Listening = `60%` (`6/10`), weighted Reading = `80%` (`8/10`) | 2026-12-18 | Pass | Listening `60%`, Reading `80%` | `TestQA_FG05_06_LevelThresholdsAndWeightedSkills` | – |
| PRG01-08 | Error | UC-PRG-01 | Call `/progress/me/history` with malformed cursor, `limit=0`, and `limit=999` | All rejected with `400 Bad Request` | 2026-12-18 | Pass | All 3 invalid queries returned `400` | `TestQA_FG05_10_ProgressEndpointsRBACAndInvalidCursor` | – |
| PRG01-09 | Positive | UC-PRG-02 | Run `RankStudy` (`study-v1`) with active attempt, `<60%` practiced part, placement weak skill, and `DailyMinutes` = `30 / 15 / 10` | Orders `resume` -> `weak_practice_part` -> `placement_weak_skill`; caps list to `3 / 2 / 1` items | 2026-12-18 | Pass | Exact order and budget counts (`3`, `2`, `1`) verified | `TestQA_FG05_09_RecommendationsRankingAndBudget` | – |
| PRG01-10 | Error | UC-PRG-01 | Call `/progress/me`, `/progress/me/history`, `/progress/me/recommendations` as guest and as admin | Guest receives `401`; Admin receives `403` on all 3 endpoints | 2026-12-18 | Pass | Guest `401` × 3, Admin `403` × 3 | `TestQA_FG05_10_ProgressEndpointsRBACAndInvalidCursor` | – |

## 5. Bug Reports

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Antigravity

| Bug ID | Linked TC | Severity | Summary | Root Cause | Fix & Retest Status |
| --- | --- | --- | --- | --- | --- |
| BUG-FG01-01 | ACC02-04 | Medium | Wrong-password login displayed `"Your session has ended. Please sign in again."` instead of invalid-credentials message | `describeError` in `src/client/shared/api.ts` overrode every HTTP `401` (including `code: "invalid_credentials"`) and fired `AUTH_UNAUTHORIZED_EVENT` | **Fixed & Retested Pass** in PR #84 (`src/client/shared/api.ts`) |
| BUG-FG01-02 | ACC02-10 | Low | Learner signing in after visiting `/admin/lessons` was redirected to `/admin/lessons` (Access Denied) instead of learner workspace | `LoginPage.tsx` passed `safeReturnPath(state.from)` directly without checking role workspace ownership | **Fixed & Retested Pass** in PR #84 (`returnPathForRole` in `auth-validation.ts`, wired into `LoginPage.tsx` and `route-guards.tsx`) |
