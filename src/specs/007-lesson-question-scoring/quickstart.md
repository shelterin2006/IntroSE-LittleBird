# Quickstart: Validate difficulty-weighted lesson points

## Validate the design

From the repository root:

```bash
SPECIFY_INIT_DIR=src \
SPECIFY_FEATURE_DIRECTORY="$PWD/src/specs/007-lesson-question-scoring" \
bash src/.specify/scripts/bash/check-prerequisites.sh --json --require-spec

npx --yes markdownlint-cli2 "src/specs/007-lesson-question-scoring/**/*.md"
```

The prerequisite output should resolve the feature and list the researched design artifacts. This checks documentation only.

## Validate the implementation

Run the checks below after implementation, with PR #18's schema available and an FG06 placement resolver for the placed cases. Use the Go toolchain from `requirements.txt` and an isolated PostgreSQL 18 test database. See [FG04 disposable database setup](../004-fg04-lessons-validation/quickstart.md#disposable-postgresql-commands-2026-11-19). Set `TEST_DATABASE_URL` locally to the disposable instance so SQL-backed tests run rather than skip. Run from `src/`:

```bash
go test -count=1 ./server/modules/lessons/grading ./server/modules/lessons/attempts
go test -count=1 ./server/modules/lessons/progress
go test -race -count=1 ./database ./server/modules/lessons/persistence/postgres ./server/cmd/api
go vet ./...
go build ./...
```

| Companion test path under `src/` | Required cases |
| --- | --- |
| `server/modules/lessons/grading/grade_test.go` | Mixed difficulty, coefficient `1.25`, all-correct/all-zero, wrong vs. unanswered, integer bounds, missing/partial/invalid snapshots, legacy/diagnostic omission and unchanged accuracy. |
| `server/modules/lessons/attempts/service_test.go` | Use exact membership and the trusted coefficient, normalize a null difficulty to `1`, retain direct access, and reject unknown/mismatched/locked or unpublished placements without fallback. |
| `server/modules/lessons/attempts/submit_test.go` | Reuse stored result on repeat, roll back on write failure and preserve diagnostic/EXP behavior with the scoring extension present. |
| `server/modules/lessons/attempts/http_test.go` and `server/cmd/api/main_test.go` | Compatibility of empty body and `{}`, strict placement/body validation, real session/role/CSRF or owner denial, active response secrecy, and optional points in submit/read. |
| `database/schema_test.go` and `server/modules/lessons/persistence/postgres/{attempts,results}_test.go` | Coefficient bounds/default, combined migration upgrade, legacy JSON, source edits during an attempt, concurrent submit and durable replay after restart, atomicity with FG05 enabled. |
| `server/modules/lessons/attempts/level_test.go` | Canonical bounds on both sides of each cutoff and Lv10 without an upper bound. |
| `server/modules/lessons/progress/summary_http_test.go` and `server/modules/lessons/persistence/postgres/awards_test.go` (PR #16) | Summary fields from one committed total; boundary-crossing award; wire-level assertion that Lv10 has `nextLevelExp: null`; reject invalid negative totals; no level change from mock results or lesson points; no duplicate award on replay. |

## End-to-end acceptance

In the same disposable environment, seed a published three-question lesson (difficulties `2`, `3`, `5`), two published eligible placements with coefficients `1.00` and `1.25`, a locked placement and two learner sessions. Use the [HTTP contract](contracts/http.md) for payloads.

1. Start through the first placement. Save a correct answer for questions 1 and 3; leave question 2 unanswered. Submit and verify per-item earned values `200`, `0`, `500` and totals `700/1000` in hundredths, with accuracy `66.67`.
2. Start through the second placement and repeat the answers. Before submitting, edit the second map coefficient and the source difficulty, and archive the placement. Submit and verify the original `875/1250`; submit again and read the attempt after a service restart. Verify both return the same stored result.
3. Start directly with an empty body and verify the neutral map coefficient. Try the locked placement as an under-level learner and the archived placement as an eligible learner; both should return `404`. Try supplying `alpha` or `difficulty` in a start body; expect `400`. Read or submit another learner's attempt; expect `404`. Verify no active attempt exposes points or answer keys.
4. Submit an in-progress fixture written by the old API and read a previously submitted fixture. Verify that both omit weighted fields and keep the existing result behavior. Confirm a diagnostic and a test result omit them, and that placed and direct completion of the same lesson do not award FG05 EXP twice.

## Progression acceptance

1. Use deterministic, owner-scoped award fixtures for zero and both sides of every cutoff listed in [the level table](spec.md#learner-progression). Read `/api/v1/progress/me` and compare its EXP, level and bounds. The exact `7499` and `7500` cutoffs can be tested with a stubbed progress reader since normal awards are multiples of 10.
2. In PostgreSQL, start from `190` EXP and complete a distinct 20-EXP lesson. Verify `210` EXP, Lv2 and an unchanged total on replay. From `7490` EXP, award `20` on a distinct lesson and verify `7510`, Lv10, `nextLevelExp: null` and that a Lv10 placement gate uses the same level.
3. Once eligible FG10 full mocks are available, compare mocks scoring `649` and `650` for the completion goal. At the same EXP total, both learners retain the same level. A learner at `7500` EXP without any mock is already Lv10. A partial mock or unavailable score does not meet the goal.
4. On Staging, total first-completion awards from a fresh account's reachable published lessons. Recompute available placements each time a threshold is crossed and count each lesson once across all its placements and direct paths. Record whether this progression can reach `7500` EXP.

Record test evidence and manual outcomes in `docs/test/` with the tested build, migration set and fixture IDs. These are acceptance procedures for future implementation.
