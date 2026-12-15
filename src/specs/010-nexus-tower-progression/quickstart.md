# Quickstart & Validation Guide: Minimal NEXUS Tower Progression (TASK-80)

**Feature**: [spec.md](spec.md) | **Contracts**: [tower-api.md](contracts/tower-api.md) | **Data Model**: [data-model.md](data-model.md)

## 1. Run Backend Unit & HTTP Tests

From `src/`:

```bash
go test -v ./server/modules/world/...
```

**Expected outcome**: All Tower business-rule tests pass:
- Floor level-boundary matrix (`Lv 1`, `Lv 2`, `Lv 3`, `Lv 4`, `Lv 5` against `1 / 3 / 5`).
- Floor status transitions (`locked` → `available` → `in_progress` → `cleared`) and best-score retention on lower replay.
- HTTP `GET /api/v1/world/tower` and `POST /api/v1/world/tower/floors/{floor}/start` authorization, `403 FLOOR_LOCKED`, idempotent resume, and invalid floor `404`.

## 2. Run Frontend Typecheck, Build & Unit Tests

From `src/client/`:

```bash
npm run build
npm test -- --run features/tower/TowerPage.test.tsx features/diagnostic/DiagnosisPage.test.tsx features/world/WorldMap.test.tsx
```

**Expected outcome**: TypeScript strict build passes with 0 errors; all Tower, Diagnosis transition, and WorldMap entry tests pass.

## 3. Manual End-to-End Flow Verification

1. Start local PostgreSQL + `go run ./server/cmd/migrate` + Go API (`:8080`) + Vite (`:5173`).
2. Complete Diagnosis Scan (or open `/learn/diagnosis` with a submitted scan) and click **Enter NEXUS Tower** → verify navigation to `/learn/tower`.
3. As a Level 1 learner, verify **Floor 1** is `Available` while **Floor 2 (Requires Lv 3)** and **Floor 3 (Requires Lv 5)** are `Locked`.
4. Attempt `POST /api/v1/world/tower/floors/2/start` directly → verify `403 FLOOR_LOCKED`.
5. Start Floor 1, reload `/learn/tower` → verify `In Progress` + `Continue` resumes the same attempt; submit Floor 1 and reload → verify `Cleared` + saved internal best score.
