# Implementation Plan: FG03 - Learner Onboarding and Diagnostic Assessment
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Branch**: `feat/fg03-onboarding-profile` | **Date**: 2026-11-18 · **Updated**: 2026-11-19 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `src/specs/001-fg03-onboarding-profile/spec.md`

## Summary
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

Implement the learner onboarding journey consisting of:
1. **Profile Setup & Preferences**: Capturing Display Name, Occupation, **Daily Study Commitment (`dailyStudyMinutes`)**, and **Learning Motivation (`learningMotivation`)**.
2. **Diagnostic Placement Test**: A distraction-free TOEIC test powered by local mock JSON data, with **Birdie AI strictly disabled and hidden** throughout the test.
3. **Alternative Flow ("Skip Assessment")**: Allowing absolute beginners to bypass the test and start directly at `< 300` proficiency tier while retaining study commitment and motivation preferences.
4. **State Management & Recovery**: React state container with LocalStorage recovery for abandoned tests and draft preferences.
5. **Goal Setting & Persistence**: Target Score selection and goal review (displaying daily minutes and motivation) with simulated database persistence (`is_new_user = false`).

## Technical Context
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Language/Version**: TypeScript `6.0.3` (`strict: true`), Node.js `24.22.x` (per root `requirements.txt`)

**Primary Dependencies**: React `19.3.1`, React DOM `19.3.1`, Vite `8.3.6`, CSS custom properties stylesheet derived from `docs/analysis-and-design/ui-design/design-system.md` & `prototype/rpg/story.css`

**Storage**: LocalStorage (frontend recovery for in-progress assessment and mock persisted profile under `littlebird_fg03_completed_profile` and `littlebird_fg03_assessment_progress`); PostgreSQL via Go backend planned for subsequent sprint

**Testing**: Vitest `4.x`, React Testing Library `16.x`, `@testing-library/user-event`, `jsdom`

**Target Platform**: Desktop web browsers (Chrome, Edge, Firefox, Safari) at `1280 x 800` frame, usable down to `1024px` width without horizontal scrolling

**Project Type**: web-service (Frontend application slice under `src/frontend/`)

**Performance Goals**: Initial page load < 2.0s, instant local state updates during onboarding and assessment flows (< 50ms)

**Constraints**:
- Strictly disable Birdie AI Assistant and gamification distractions during the Placement Test (`FR-006`).
- Adhere to Neon Night City UI tokens (`#07060f` bg, `#0f0e1d` cards, `#fcee0a` single primary CTA per screen, `#00f0ff` cyan secondary buttons & Listening, `#c04dff` purple Reading, `10px` `clip-path` cut corners, zero rounded corners).
- **"Skip Assessment" UI rule (`FR-010`)**: Styled as a secondary cyan outline button (`.cb`) with confirmation modal before discarding partial progress.

**Scale/Scope**: 3 primary steps (`Profile` -> `Assessment` [or `Skip Assessment` bypass] -> `Goal` -> `Completed`), 4 mock TOEIC questions, local score calculation.

## Constitution Check
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

*GATE: Evaluated before Phase 0 and re-checked after Phase 1 design.*

- **Technology Baseline (`requirements.txt`)**: SATISFIED — Exact versions pinned (`react@19.3.1`, `typescript@6.0.3` with `strict: true`, `vite@8.3.6`, `node 24.22.x`).
- **Structure (`src/` ownership)**: SATISFIED — Frontend source lives under `src/frontend/`; manual test evidence lives under `docs/test/`.
- **Design System Compliance**: SATISFIED — Zero rounded corners, `10px` cut corners, single primary `#fcee0a` button per screen, keyboard-operable actions.
- **AI Limitation Rules (`FR-006`)**: SATISFIED — Birdie AI widget is completely absent from the Assessment Test DOM and inactive during diagnostic testing.
- **Testing & Validation**: SATISFIED — Automated Vitest + RTL suite covers validation of new fields (`dailyStudyMinutes`, `learningMotivation`), grading bounds, LocalStorage recovery, and simulated DB save (`is_new_user = false`).
- **Security & Secrets**: SATISFIED — No credentials or `.env` secrets required or committed.

## Project Structure
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

### Documentation (this feature)

```text
src/specs/001-fg03-onboarding-profile/
├── spec.md                    # Feature specification (US1–US4, FR-001–FR-010)
├── plan.md                    # This implementation plan
├── data-model.md              # Entities, constraints, and state transitions
├── quickstart.md              # Runnable local validation guide
├── tasks.md                   # Dependency-ordered task list
└── checklists/
    └── requirements.md        # Specification quality checklist
```

### Source Code (repository root)

```text
src/frontend/
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts
├── src/
│   ├── main.tsx
│   ├── App.tsx
│   ├── vite-env.d.ts
│   ├── styles/
│   │   └── design-system.css           # Neon Night City tokens & shell components
│   ├── types/
│   │   └── onboarding.ts               # UserProfile, ProfileDraft, DailyStudyMinutes, LearningMotivation
│   ├── services/
│   │   ├── onboardingService.ts        # Mock data loader + simulated DB save (is_new_user = false)
│   │   └── mockData/
│   │       ├── assessment_mock.json    # 4 TOEIC questions (2 Listening, 2 Reading)
│   │       └── onboardingOptions.json  # Options for dailyStudyMinutes and learningMotivation
│   ├── utils/
│   │   ├── scoreCalculator.ts          # Local grading + createSkippedAssessmentResult (< 300)
│   │   └── onboardingStorage.ts        # LocalStorage recovery & cleanup helpers
│   ├── components/
│   │   ├── onboarding/
│   │   │   ├── WelcomeForm.tsx         # Profile Setup + dailyStudyMinutes & motivation selectors
│   │   │   └── GoalSelection.tsx       # Result summary + target score + preferences confirmation
│   │   └── assessment/
│   │       └── AssessmentTest.tsx      # Distraction-free test UI (Birdie AI disabled)
│   └── pages/
│       └── Onboarding.tsx              # Master State machine: Profile -> Assessment (or Skip) -> Goal -> Completed
└── tests/
    ├── setup.ts
    ├── utils/
    │   └── scoreCalculator.test.ts     # Grading boundaries & skipped assessment tests
    └── components/
        └── Onboarding.test.tsx         # Full flow with dailyStudyMinutes & learningMotivation validation
```

## State Management Architecture
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

State management is centralized in `src/frontend/src/pages/Onboarding.tsx` using React state combined with synchronous LocalStorage helper functions (`onboardingStorage.ts`).

### 1. State Container Model

```ts
// src/frontend/src/types/onboarding.ts

export type DailyStudyMinutes = 15 | 30 | 45 | 60;

export type LearningMotivation =
  | 'graduation'
  | 'job_application'
  | 'career_promotion'
  | 'self_improvement';

export interface ProfileDraft {
  displayName: string;
  occupation: string;
  dailyStudyMinutes: DailyStudyMinutes;
  learningMotivation: LearningMotivation;
}

export type OnboardingStep = 'profile' | 'assessment' | 'goal' | 'completed';
```

### 2. State Lifecycle & Transitions

```mermaid
stateDiagram-v2
    [*] --> Profile: Load app / No saved progress
    [*] --> Assessment: Reload with inProgress=true (recovers profileDraft & question index)
    Profile --> Assessment: Submit valid ProfileDraft (name, occupation, dailyStudyMinutes, motivation)
    Profile --> Goal: Click "Skip Assessment" + Confirm (tier = <300, profileDraft preserved)
    Assessment --> Goal: Complete all questions (calculated score + tier, profileDraft preserved)
    Assessment --> Goal: Mid-test "Skip Assessment" + Confirm (clear test state, tier = <300, profileDraft preserved)
    Goal --> Completed: Confirm Target & Save Profile (writes UserProfile with dailyStudyMinutes & learningMotivation)
```

1. **Step 1: Profile Setup (`WelcomeForm.tsx`)**:
   - Manages controlled inputs for `displayName`, `occupation`, `dailyStudyMinutes` (selector chips: `15`, `30`, `45`, `60`), and `learningMotivation` (cards/chips: `'graduation'`, `'job_application'`, `'career_promotion'`, `'self_improvement'`).
   - Default values: `dailyStudyMinutes: 30`, `learningMotivation: 'graduation'`.
   - On clicking "Next", validates `displayName.trim().length > 0` and ensures valid selections. Calls `onCompleteProfile(draft)`.
2. **Step 2: Diagnostic Assessment (`AssessmentTest.tsx`)**:
   - `Onboarding.tsx` updates `SavedAssessmentProgress` in `localStorage` containing `profileDraft` (`displayName`, `occupation`, `dailyStudyMinutes`, `learningMotivation`), `currentQuestionIndex`, and `answers`.
   - **Birdie AI Isolation**: No AI assistant state or component is mounted or active in this step (`FR-006`).
   - If user refreshes or reloads, `loadSavedAssessmentProgress()` restores the active question AND the `profileDraft` so preferences are never lost.
3. **Step 3: Goal Setting & Review (`GoalSelection.tsx`)**:
   - Receives `assessmentResult` (or `< 300` skipped result) and `profileDraft`.
   - Renders a **Study Pact Summary** card displaying:
     - Evaluated Proficiency Band & Starting Level
     - Target Score selector chips (e.g., `450`, `550`, `650`, `750`, `850`, `900`)
     - Chosen **Daily Commitment** (e.g., `30 mins/day`) with option to toggle
     - Chosen **Motivation** (e.g., `Job Application`) with context badge
   - Clicking **"Confirm Target & Save Profile"** triggers `onConfirmGoal(targetScore, dailyStudyMinutes, learningMotivation)`.
4. **Step 4: Final Persistence (`onboardingService.ts`)**:
   - Constructs `UserProfile` payload:
     ```ts
     const userProfile: UserProfile = {
       displayName: draft.displayName,
       occupation: draft.occupation,
       dailyStudyMinutes: draft.dailyStudyMinutes,
       learningMotivation: draft.learningMotivation,
       currentLevel: result.tier.startingLevel,
       evaluatedBand: result.tier.bandLabel,
       targetScore: selectedTargetScore,
       assessmentSkipped: result.assessmentSkipped,
       is_new_user: false,
       completedAt: new Date().toISOString()
     };
     ```
   - Persists to `localStorage.setItem('littlebird_fg03_completed_profile', JSON.stringify(userProfile))`.
   - Clears `littlebird_fg03_assessment_progress`.
   - Sets `step = 'completed'`.

## Mock Data Schema & Options
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

### 1. Options Schema (`src/frontend/src/services/mockData/onboardingOptions.json`)

```json
{
  "dailyStudyOptions": [
    {
      "minutes": 15,
      "label": "15 mins",
      "cadenceLabel": "15 mins/day",
      "description": "Casual pace · 1 lesson daily",
      "recommended": false
    },
    {
      "minutes": 30,
      "label": "30 mins",
      "cadenceLabel": "30 mins/day",
      "description": "Standard pace · 2 lessons + review",
      "recommended": true
    },
    {
      "minutes": 45,
      "label": "45 mins",
      "cadenceLabel": "45 mins/day",
      "description": "Accelerated pace · 3 lessons + drills",
      "recommended": false
    },
    {
      "minutes": 60,
      "label": "60+ mins",
      "cadenceLabel": "60+ mins/day",
      "description": "Intensive mastery · Comprehensive study",
      "recommended": false
    }
  ],
  "learningMotivationOptions": [
    {
      "id": "graduation",
      "label": "University Graduation",
      "icon": "graduation-cap",
      "description": "Satisfy university exit requirements",
      "birdieEncouragementContext": "Academic milestones, graduation countdown cheer, and steady habit encouragement"
    },
    {
      "id": "job_application",
      "label": "Job Application",
      "icon": "briefcase",
      "description": "Meet corporate and recruitment hiring standards",
      "birdieEncouragementContext": "CV score qualification targets and career advancement encouragement"
    },
    {
      "id": "career_promotion",
      "label": "Career Promotion",
      "icon": "trending-up",
      "description": "Qualify for overseas assignment or workplace promotion",
      "birdieEncouragementContext": "Professional business English confidence and workplace scenario praise"
    },
    {
      "id": "self_improvement",
      "label": "Self-Improvement",
      "icon": "sparkles",
      "description": "Boost personal English fluency and confidence",
      "birdieEncouragementContext": "Daily streak pride, language curiosity, and personal growth cheer"
    }
  ]
}
```

### 2. Persisted Mock Profile Schema (`UserProfile`)

```json
{
  "displayName": "Minh Anh",
  "occupation": "Final Year Student",
  "dailyStudyMinutes": 30,
  "learningMotivation": "graduation",
  "currentLevel": "Lv 2 · Harbor Cadet",
  "evaluatedBand": "400–500",
  "targetScore": 650,
  "assessmentSkipped": false,
  "is_new_user": false,
  "completedAt": "2026-11-19T10:30:00.000Z"
}
```

### 3. Birdie AI Encouragement Context Contract (Post-Assessment Future Use)

```ts
export interface BirdieAIContext {
  learningMotivation: LearningMotivation;
  dailyStudyMinutes: DailyStudyMinutes;
  targetScore: number;
  evaluatedBand: string;
  isAssessmentActive: false; // strictly false
}
```
*Note*: During `step = 'assessment'`, Birdie AI is strictly unmounted and disabled (`isAssessmentActive: true` prohibits all AI interaction). The context above is solely generated upon onboarding completion for future learning map interactions.

## Alternative Flow Architecture: Skip Assessment (`US4` / `FR-010`)
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

1. **Entry Points**:
   - `WelcomeForm.tsx`: Secondary cyan button **"Skip Assessment"** validates `displayName` and preserves chosen `dailyStudyMinutes` and `learningMotivation`, then opens confirmation modal.
   - `AssessmentTest.tsx`: Secondary cyan button opens confirmation modal warning that test answers are cleared while profile preferences are kept.
2. **Transition**:
   - Confirmation calls `createSkippedAssessmentResult()`, clearing test progress from LocalStorage while passing the active `ProfileDraft` (including `dailyStudyMinutes` and `learningMotivation`) to Goal Selection.
3. **Goal Setting with Preferences**:
   - Shows `< 300` level with `"Assessment Skipped"` badge and recommended `450` target score.
   - Shows the learner's chosen `dailyStudyMinutes` and `learningMotivation` in the confirmation pact.

## Complexity Tracking
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

No Constitution violations or complexity exceptions. The addition of `dailyStudyMinutes` and `learningMotivation` extends the typed `ProfileDraft` and `UserProfile` interfaces cleanly without requiring external libraries or breaking existing test suites.
