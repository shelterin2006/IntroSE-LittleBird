# Data Model: FG03 - Learner Onboarding and Diagnostic Assessment
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Feature**: `src/specs/001-fg03-onboarding-profile/spec.md` | **Date**: 2026-11-18 · **Updated**: 2026-11-19

## Entities
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

### 1. `ProfileDraft`
Temporary client-side draft captured on Step 1 (`WelcomeForm`) and passed through to Goal Setting.

| Field | Type | Constraints | Description |
| --- | --- | --- | --- |
| `displayName` | `string` | Required; trimmed non-empty string (`minLength >= 1`) | Learner screen name |
| `occupation` | `string` | Optional; free text or preset chip value | Learner occupation / background |
| `dailyStudyMinutes` | `15 \| 30 \| 45 \| 60` | Required; member of `[15, 30, 45, 60]`; default `30` | Selected daily study time commitment |
| `learningMotivation` | `'graduation' \| 'job_application' \| 'career_promotion' \| 'self_improvement'` | Required; enum; default `'graduation'` | Primary reason for taking TOEIC |

### 2. `MockQuestion` & `MockAssessment`
Static JSON payload loaded from `src/frontend/src/services/mockData/assessment_mock.json`.

| Field | Type | Constraints |
| --- | --- | --- |
| `assessment_id` | `string` | Non-empty identifier |
| `title` | `string` | Screen header title |
| `total_questions` | `number` | Matches `questions.length` (`4` in mock dataset: 2 Listening, 2 Reading) |
| `questions[].id` | `string` | Unique question ID (`q1`–`q4`) |
| `questions[].skill` | `'listening' \| 'reading'` | Drives color token (`cyan` vs `purple`) |
| `questions[].part` | `number` | TOEIC part number (`1`–`7`) |
| `questions[].part_label` | `string` | Human-readable part badge |
| `questions[].audio_url` | `string \| null` | Nullable; `null` or load failure triggers `"Audio unavailable"` fallback + skip |
| `questions[].text` | `string` | Question prompt (`24px` Nunito) |
| `questions[].options` | `Record<'A' \| 'B' \| 'C' \| 'D', string>` | Four answer choices |
| `questions[].correct_answer` | `'A' \| 'B' \| 'C' \| 'D'` | Used locally for mock grading |

### 3. `ProficiencyTier` & `AssessmentResult`
Computed locally by `scoreCalculator.ts` after completing or skipping the placement test.

| Field | Type | Constraints |
| --- | --- | --- |
| `correctCount` | `number` | `0..totalQuestions` (`0` when skipped) |
| `totalQuestions` | `number` | Positive integer (`4` in mock) |
| `skippedCount` | `number` | Count of audio-skipped individual questions (`0` when whole test skipped) |
| `assessmentSkipped` | `boolean` | `true` when learner used the **Skip Assessment** alternative flow (`FR-010`); `false` otherwise |
| `percentage` | `number` | `0..100` integer (`0` when skipped) |
| `listeningCorrect` / `listeningTotal` | `number` | Skill sub-score |
| `readingCorrect` / `readingTotal` | `number` | Skill sub-score |
| `tier.id` | `'below-300' \| '300-400' \| '400-500' \| '500-650' \| '650-plus'` | Maps `0%` or `assessmentSkipped === true` to `'below-300'` (`< 300`), `100%` to `'650-plus'` (`650+`) |
| `recommendedTargetScore` | `number` | Member of `[450, 550, 650, 750, 850, 900]` (`450` for `< 300`) |

### 4. `SavedAssessmentProgress` (LocalStorage)
Stored under key `littlebird_fg03_assessment_progress`.

| Field | Type | Constraints |
| --- | --- | --- |
| `assessmentId` | `string` | Matches active mock assessment |
| `currentQuestionIndex` | `number` | Integer `0 <= idx < total_questions` |
| `answers` | `Partial<Record<string, 'A' \| 'B' \| 'C' \| 'D'>>` | Selected answers keyed by question ID |
| `skippedIds` | `string[]` | Individual Listening questions skipped due to missing audio |
| `inProgress` | `boolean` | `true` while active; cleared on completion OR when learner confirms **Skip Assessment** |
| `profileDraft` | `ProfileDraft` | Preserved so reload restores learner name, occupation, `dailyStudyMinutes`, and `learningMotivation` |
| `updatedAt` | `string` | ISO-8601 timestamp |

### 5. `UserProfile` (Persisted Output)
Simulated DB record saved to `littlebird_fg03_completed_profile` and logged to `console.info`.

| Field | Type | Constraints |
| --- | --- | --- |
| `displayName` | `string` | Non-empty learner name |
| `occupation` | `string` | Learner occupation (may be empty) |
| `dailyStudyMinutes` | `15 \| 30 \| 45 \| 60` | Persisted daily study commitment (`FR-002`) |
| `learningMotivation` | `string` | Primary TOEIC motivation (`FR-003`) for future Birdie AI encouragement |
| `currentLevel` | `string` | Starting level label (e.g., `Lv 1 · New Arrival`) |
| `evaluatedBand` | `string` | Band label (`< 300`, `300–400`, `400–500`, `500–650`, `650+`) |
| `targetScore` | `number` | Selected TOEIC target (`450`–`900`) |
| `assessmentSkipped` | `boolean` | `true` if beginner bypassed the diagnostic test |
| `is_new_user` | `boolean` | Always set to `false` on final confirmation (`FR-009`) |
| `completedAt` | `string` | ISO-8601 timestamp |

## State Transitions
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

```mermaid
stateDiagram-v2
    [*] --> Profile: First login (no saved progress)
    [*] --> Assessment: Reload with inProgress=true in LocalStorage
    Profile --> Assessment: Valid Display Name & Preferences + Click "Next"
    Profile --> Goal: Valid Display Name & Preferences + Click "Skip Assessment" + Confirm (tier = <300, assessmentSkipped = true)
    Assessment --> Goal: Finish final question (local score graded)
    Assessment --> Goal: Click "Skip Assessment" + Confirm (clear LocalStorage, tier = <300, assessmentSkipped = true)
    Goal --> Completed: Confirm Target Score & Preferences (simulate DB save, is_new_user = false)
```
