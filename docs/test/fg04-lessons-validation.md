# FG04 Lessons Validation Evidence

Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending peer review | Edited by: Codex

**Date:** 2026-11-19  
**Scope:** Local automated implementation evidence only. This is not independent review, human educational/rights approval, staging verification, deployment approval, or release clearance.

## Executed environment

- Windows/amd64
- Go 1.27.3
- PostgreSQL 18 in the disposable tmpfs-backed `src/database/compose.yaml` service
- Node.js client toolchain with the lockfile-resolved Vitest/Vite dependencies

## Commands and outcomes

From `src/` with `TEST_DATABASE_URL` pointing only to the disposable local database:

```powershell
go test -count=1 ./...
```

Outcome: all Go packages passed. The run covered migrations, FG01 real database sessions and role/ownership/origin checks, FG02 content adapter/import, all-format SQL start/save/reload/submit/review, archive/replay, concurrency, rollback, restart durability, FG03 `foundation-v1` placement, disclosure and resource authorization.

From `src/client/`:

```powershell
npm.cmd test -- --reporter=verbose
npm.cmd run build
```

Outcome: 21/21 Vitest cases passed across three files; TypeScript checking and the Vite production build passed.

## Evidence location

- Requirement-by-requirement FR-001–FR-036 and SC-001–SC-009 traceability: `src/specs/004-fg04-lessons-validation/quickstart.md`
- PostgreSQL all-format journey: `src/server/modules/lessons/attempts/journey_test.go`
- FG03 placement rules: `src/server/modules/lessons/attempts/diagnostic_adapter.go` and `diagnostic_test.go`
- Atomic placement persistence/replay: `src/server/modules/lessons/persistence/postgres/results_test.go`
- Real FG01 session matrix: `src/server/cmd/api/main_test.go`
- UI format/playback/resource behavior: `src/client/features/lessons/LessonStudy.test.tsx`
- Save/reload/race/denial behavior: `src/client/features/lessons/AttemptStudy.test.tsx`
- Submitted feedback/estimate behavior: `src/client/features/lessons/AttemptFeedback.test.tsx`

## Outstanding acceptance gates

- T047: full browser E2E with real media/codecs and all required browser cache/metadata assertions.
- T048: authorized human educational/content/rights review, viewport/accessibility measurements, and agreed performance conditions.
- T049: peer review, refreshed PDF exports, and final AI contribution log handoff.
- T050: tested staging commit/build, DevOps migration/seed/backup/restore coordination, deployment and recovery evidence.

These items remain open in `tasks.md`; no local automated result is used as a substitute for them.
