# Data Model: Minimal NEXUS Tower Progression (TASK-80)

**Feature**: [spec.md](spec.md) | **Jira**: [TASK-80](https://nguyendiepthan.atlassian.net/browse/TASK-80)

No new database tables or migrations are required. Tower state is derived from existing `lesson_exp_awards`, `lessons`, `fg04_lesson_manifests`, and `lesson_attempts`.

## Entities & Read Models

### 1. TowerState (`GET /api/v1/world/tower` response `data`)

| Field | Type | Constraints / Derivation |
| --- | --- | --- |
| `level` | `integer` (`1..10`) | Authoritative learner level from `attempts.LevelForExperience(sum(lesson_exp_awards.amount))` (identical to `world.Store.Maps`). |
| `exp` | `integer` (`>= 0`) | Total committed EXP from `lesson_exp_awards` for authenticated learner. |
| `scanComplete` | `boolean` | `true` if learner has at least one submitted diagnostic/NEXUS attempt in `lesson_attempts` (or `test_attempts`); `false` otherwise. |
| `floors` | `TowerFloor[3]` | Strictly ordered Floor `1`, `2`, `3`. |

### 2. TowerFloor

| Field | Type | Constraints / Derivation |
| --- | --- | --- |
| `floor` | `integer` (`1 \| 2 \| 3`) | Sequential floor number. |
| `title` | `string` | Floor display name (`Floor 1 · Entry Drill`, `Floor 2 · Mid-Tier Mock`, `Floor 3 · Tower Trial`). |
| `description` | `string` | Concise focus summary for the floor. |
| `requiredLevel` | `integer` (`1 \| 3 \| 5`) | Fixed level threshold (`1`, `3`, `5`). |
| `unlocked` | `boolean` | `learner.level >= requiredLevel`. |
| `status` | `string` | One of `"locked"`, `"available"`, `"in_progress"`, `"cleared"`. |
| `lessonId` | `string \| null` | Published graded lesson UUID bound to this floor (empty/`null` if no published graded lesson exists yet). |
| `lessonTitle` | `string \| null` | Title of the bound published lesson. |
| `activeAttemptId` | `string \| null` | Most recent `in_progress` attempt UUID for this learner on `lessonId`. |
| `lastSubmittedAttemptId` | `string \| null` | Most recent `submitted` attempt UUID for review link. |
| `bestCorrectCount` | `integer \| null` | Highest `correct_count` across submitted attempts (never downgraded on lower replay). |
| `bestTotalCount` | `integer \| null` | `total_count` corresponding to the best submitted attempt. |

### 3. Floor Status State Machine

```text
learner.level < requiredLevel  ──►  "locked" (start denied: 403 FLOOR_LOCKED)
learner.level >= requiredLevel:
  ├─ has in_progress attempt   ──►  "in_progress" (Continue resumes activeAttemptId)
  ├─ has submitted attempt(s)  ──►  "cleared" (Review + Replay; best score preserved)
  └─ no attempts yet           ──►  "available" (Start creates attempt via StartLesson)
```

## Floor-to-Lesson Binding Rule (Deterministic)

Published graded lessons (`lessons.status = 'published'`, joined with `fg04_lesson_manifests` where `questions` exist) are ordered deterministically by `(toeic_part, slug, id)` and mapped to Floors 1–3 (preferring distinct lessons when >= 3 exist; falling back cleanly if fewer exist in minimal test databases).
