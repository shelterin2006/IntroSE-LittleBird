# Implementation Plan: Difficulty-weighted lesson points

**Branch:** `docs/lesson-question-scoring` | **Date:** 2026-12-01 | **Spec:** [spec.md](spec.md)

## Summary

Use the difficulty scale and world placement tables proposed in [PR #18](https://github.com/shelterin2006/IntroSE-LittleBird/pull/18) to compute weighted practice points in the existing FG04 submit transaction. The backend resolves the map and captures its coefficient and question difficulties at start. Reuse the ten-level FG04 catalog for FG05 progress and FG06 placement access: derive level from committed cumulative EXP, with Lv10 beginning at 7,500. Keep the full-mock target of 650 separate. Implementation depends on the v6 migration and an authoritative FG06 placement/access resolver.

## Technical Context

- **Language/version:** Go 1.27 / toolchain 1.27.3; reuse existing React 19.3.1, Vite 8.3.6, strict TypeScript 6.0.3 and Phaser 4.2.1 when consumers adopt the API.
- **Dependencies and storage:** Existing pgx adapter, PostgreSQL and FG04 immutable attempt/result payloads; no new libraries or application environment variables.
- **Testing:** Go unit, HTTP and disposable PostgreSQL integration tests. See [quickstart.md](quickstart.md) for commands and fixture matrix.
- **Platform:** Linux web API; existing browser clients retain the direct lesson start flow.
- **Performance:** One batched lookup for difficulty across attempt membership at start. Scoring is linear in question count, with no mutable map or difficulty lookup at submit. Compare start/submit latency before release under the agreed workload.
- **Scope:** Practice lesson scoring, optional FG06 placement and the cumulative EXP range invariant for existing FG05 progress. No new public route, UI redesign, scoring for diagnostic/test, EXP award change or legacy regrade.

## Constitution Check

| Gate | Before research | After design |
| --- | --- | --- |
| Scope and ownership | SCRUM-44 follow-up, owner Huỳnh Thanh Phúc; FG04/FG06 with FG05 compatibility | Acceptance scenarios and non-goals in [spec.md](spec.md). |
| Technology | Requirements and frontend decision record reviewed; reuse Go/PostgreSQL | No version changes; implementation uses PR #18, the FG05 progress path in PR #16 and FG06 access resolution. |
| Structure and docs | Use `src/specs/` and existing application modules | Contract, data model and validation guide included; implementation adds manual cases under `docs/test/`. |
| Validation | Unit, integration and manual evidence required for implementation | Test paths and acceptance matrix in [quickstart.md](quickstart.md); no claim that runtime scoring is tested in this design PR. |
| Security and AI accountability | Treat attempts, keys, configuration and results as protected; trust session and server storage only | Contract documents denial, strict input, private outputs and atomicity. AI assistance disclosed in PR template. |
| Delivery and review | Start from `staging`; independent review required | Design PR targets `staging`. Validate future migration and API on Staging, then use normal release flow. |
| Product quality | Preserve existing accuracy, TOEIC, EXP and unlock behavior | Additive result, exact arithmetic, legacy compatibility, replay tests and one level per committed total. Check that available rewards can reach 7,500 before rollout. Browser layout checks apply only to a future UI change. |

## Project Structure

```text
src/specs/007-lesson-question-scoring/
  spec.md
  plan.md
  research.md
  data-model.md
  contracts/http.md
  quickstart.md
```

Implementation extends `src/server/modules/lessons/attempts/`, `grading/`,
`delivery/` and `persistence/`, plus the production router and
`src/database/migrations/`. Update FG04's machine-readable contracts in
`src/specs/004-fg04-lessons-validation/contracts/` and corresponding client
result types when implementing. Reuse existing attempt and result rows.

## Design Sequence

1. After PR #18 lands, add a new migration for the coefficient on `game_maps`. Verify existing maps receive `1.00` and pre-feature JSON remains readable.
2. Extend `attempts/http.go`, `service.go` and `ports.go` plus `persistence/postgres/store.go` to resolve placement and read scoring inputs for exact manifest membership. Extend `attempts/model.go`, `persistence/codec.go` and the memory adapter to preserve the private block. Gate placement-aware starts on the FG06 resolver and the authoritative FG05 level source.
3. Score from immutable inputs in `grading/grade.go`, and persist additive result fields under the existing attempt row lock in `attempts/submit.go`. Verify coexistence with the independent FG05 award transaction from [PR #16](https://github.com/shelterin2006/IntroSE-LittleBird/pull/16), including the combined populated-database upgrade and range consistency on `/api/v1/progress/me`. Reuse `attempts.LevelForExperience` in the progress and placement paths; do not persist or configure a second level table.
4. Update `src/client/features/lessons/types.ts` and `lesson-api.ts` with the contract. FG06 must supply real placement IDs before `src/client/features/world/SectorPage.tsx` can start a placed attempt. The existing generic retry remains a new direct attempt; reopening a prior attempt preserves that attempt's result. Design any feedback UI changes in Figma for separate review.
5. Run local and Staging checks before enabling the map caller. Check level gates and the reward budget of reachable published lessons; report a content or reward shortfall to the FG05 owner before rollout. No production data migration or rollout is part of this plan PR.
