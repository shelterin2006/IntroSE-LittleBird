# Tasks: TASK-86 — FG01 & FG05 QA Execution and Fixes

- [x] **T001**: Audit FG01 (`auth`) and FG05 (`progress`, `persistence/postgres`, `ProfilePage`) and fix `BUG-FG01-01` (`api.ts` 401 `invalid_credentials` message) and `BUG-FG01-02` (`returnPathForRole` cross-role redirect in `LoginPage.tsx` & `route-guards.tsx`).
- [x] **T002**: Expand `src/server/modules/auth/qa_fg01_test.go` to cover all 10 `UC-ACC-02` cases (`ACC02-01`..`ACC02-10` backend coverage) on real PostgreSQL.
- [x] **T003**: Expand `src/server/modules/lessons/persistence/postgres/qa_fg05_test.go` and add `src/server/modules/lessons/progress/qa_fg05_progress_test.go` to cover all 10 `UC-PRG-01` cases (`PRG01-01`..`PRG01-10`).
- [x] **T004**: Expand `src/client/features/qa-fg01-fg05-test-cases.test.tsx` to cover client-side assertions for `ACC02-01`..`ACC02-10` and `PRG01-01`..`PRG01-06`.
- [x] **T005**: Run full Go (`go vet` + real PostgreSQL `go test`) and Client (`npm run build` + Vitest) verification.
- [x] **T006**: Write PA5 Final Test and Bug Report in `docs/test/fg01-fg05-test-report-task86.md` and update PR #84.
