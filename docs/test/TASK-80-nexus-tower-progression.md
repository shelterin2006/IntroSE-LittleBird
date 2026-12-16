# TASK-80 — Minimal NEXUS Tower Progression Test Cases & Evidence

## 1. Scope & Metadata

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

- **Jira Task**: [TASK-80](https://nguyendiepthan.atlassian.net/browse/TASK-80) (`S5 | P1 | Tech | Implement minimal Next Tower progression`)
- **Feature Spec**: `src/specs/010-nexus-tower-progression/spec.md`
- **Locked Threshold Schedule (Option A)**:
  - Floor 1 (`Entry Drill`): `requiredLevel = 1`
  - Floor 2 (`Mid-Tier Mock`): `requiredLevel = 3`
  - Floor 3 (`Tower Trial`): `requiredLevel = 5`
- **Shared Level Rule**: Reuses `world.Store` `levelForEXP` (`attempts.LevelForExperience` over `lesson_exp_awards`) — identical to world map unlocks.

## 2. Manual Test Cases

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

| Case ID | Scenario | Steps | Expected Result |
| --- | --- | --- | --- |
| TC-01 | Post-scan transition to NEXUS Tower | Complete NEXUS Diagnosis Scan, click **Enter NEXUS Tower** on `/learn/diagnosis`. | Navigates directly to `/learn/tower` showing learner level and 3 ordered floors. |
| TC-02 | World Map entry | On `/learn/map`, click **Enter NEXUS Tower** on the NEXUS Tower HUD card. | Navigates directly to `/learn/tower`. |
| TC-03 | Level 1 lock boundaries | Open `/learn/tower` as a Level 1 learner. | Floor 1 is `Unlocked` (`Start Floor`); Floor 2 (`Requires Lv 3`) and Floor 3 (`Requires Lv 5`) are `Locked` and disabled. |
| TC-04 | Server-side locked-floor bypass denial | Send `POST /api/v1/world/tower/floors/2/start` as a Level 1 learner. | Returns `403 FLOOR_LOCKED` with required level message; zero attempt rows created. |
| TC-05 | Start and resume active attempt | Click **Start Floor** on Floor 1, reload `/learn/tower`. | Floor 1 shows `In Progress` with **Continue Floor** resuming the same attempt ID. |
| TC-06 | Persistent cleared score & replay | Submit Floor 1 (e.g., 4/5), reload `/learn/tower`, then replay with a lower score (2/5). | Floor 1 remains `Cleared` and retains `Best internal score: 4/5`. |

## 3. Automated Verification Evidence

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

| Suite | Command | Result |
| --- | --- | --- |
| Go Tower domain & HTTP tests | `cd src && go test -v ./server/modules/world/... ./server/cmd/api/...` | PASS (all level boundaries, best-score retention, `401`/`403 FLOOR_LOCKED`/`404`/`200`/`201`) |
| Client TypeScript & production build | `cd src/client && npm run build` | PASS (`tsc --noEmit && vite build`, 0 errors) |
| Client Vitest (`TowerPage`, `DiagnosisPage`, `WorldMap`) | `cd src/client && npm test -- --run features/tower/TowerPage.test.tsx features/diagnostic/DiagnosisPage.test.tsx features/world/WorldMap.test.tsx` | PASS (`13/13` tests) |
