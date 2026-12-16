# Page Component Dependency Trees (`src/client/`)

Traced from `src/client/app.tsx` down to all local UI, style, and feature dependencies (`node_modules` omitted).

---

## `/learn/map` (World Map — Primary Target)
Entry: `src/client/features/world/WorldMap.tsx`
Layout: `src/client/features/shell/AppShell.tsx`
Dependencies:
- `src/client/features/shell/AppShell.tsx`
  - `src/client/shared/api.ts`
  - `src/client/shared/status-banner.tsx`
  - `src/client/features/auth/auth-context.tsx`
  - `src/client/features/prototype/use-prototype-art.ts`
- `src/client/shared/api.ts`
- `src/client/shared/status-banner.tsx`
- `src/client/features/auth/auth-context.tsx`
- `src/client/features/birdie/BirdieWidget.tsx`
  - `src/client/features/birdie/birdie-api.ts`
  - `src/client/features/birdie/BirdieWidget.module.css`
- `src/client/features/lessons/lesson-api.ts`
- `src/client/features/lessons/types.ts`
- `src/client/features/prototype/use-prototype-art.ts`
- `src/client/features/world/progress-api.ts`
- `src/client/features/world/world-api.ts`
- `src/client/features/world/night-city.ts` (current prototype bridge to `public/prototype/game.js`)
- `src/client/features/world/sectors.ts`
- `src/client/styles.css`
- `src/client/public/prototype/story.css` (current prototype stylesheet)

---

## `/learn/sectors/:part` (Sector Detail)
Entry: `src/client/features/world/SectorPage.tsx`
Layout: `src/client/features/shell/AppShell.tsx`
Dependencies:
- `src/client/shared/api.ts`
- `src/client/shared/status-banner.tsx`
- `src/client/features/lessons/lesson-api.ts`
- `src/client/features/lessons/types.ts`
- `src/client/features/prototype/use-prototype-art.ts`
- `src/client/features/world/progress-api.ts`
- `src/client/features/world/world-api.ts`
- `src/client/features/world/sectors.ts`

---

## `/learn/attempts/:attemptId` (Immersive Gig Runner & Feedback)
Entry: `src/client/features/lessons/AttemptStudy.tsx`
Layout: Standalone full-screen `.gig-scene` (no `AppShell`)
Dependencies:
- `src/client/shared/api.ts`
- `src/client/shared/status-banner.tsx`
- `src/client/features/prototype/use-prototype-art.ts`
- `src/client/features/world/sectors.ts`
- `src/client/features/lessons/lesson-api.ts`
- `src/client/features/lessons/AttemptFeedback.tsx`
  - `src/client/features/birdie/BirdieWidget.tsx`
  - `src/client/features/lessons/QuestionGroup.tsx`
  - `src/client/features/vocabulary/SaveVocabularyModal.tsx`
- `src/client/features/lessons/gig-steps.ts`
- `src/client/features/lessons/QuestionGroup.tsx`
  - `src/client/features/lessons/AudioPlayer.tsx`
  - `src/client/features/lessons/ImageZoomDialog.tsx`
  - `src/client/features/lessons/Question.tsx`
- `src/client/features/lessons/useAttempt.ts`
- `src/client/features/lessons/media-readiness.ts`
- `src/client/features/lessons/prepared-attempt-media.ts`
- `src/client/features/vocabulary/SaveVocabularyModal.tsx`

---

## `/learn/profile` (Hero Sheet)
Entry: `src/client/features/profile/ProfilePage.tsx`
Layout: `src/client/features/shell/AppShell.tsx`
Dependencies:
- `src/client/shared/api.ts`
- `src/client/shared/status-banner.tsx`
- `src/client/features/profile/CharacterPicker.tsx`
- `src/client/features/profile/StudyRecommendations.tsx`
  - `src/client/features/world/progress-api.ts`
- `src/client/features/profile/profile-api.ts`
- `src/client/features/profile/profile-validation.ts`
- `src/client/features/prototype/use-prototype-art.ts`
- `src/client/features/world/progress-api.ts`
- `src/client/features/world/sectors.ts`

---

## `/learn/diagnosis` (NEXUS Intake Scan)
Entry: `src/client/features/diagnostic/DiagnosisPage.tsx`
Layout: `src/client/features/shell/AppShell.tsx`
Dependencies:
- `src/client/shared/api.ts`
- `src/client/shared/status-banner.tsx`
- `src/client/features/profile/profile-api.ts`
- `src/client/features/profile/profile-validation.ts`
- `src/client/features/prototype/use-prototype-art.ts`
- `src/client/features/lessons/lesson-api.ts`
- `src/client/features/lessons/media-readiness.ts`
- `src/client/features/lessons/prepared-attempt-media.ts`

---

## `/learn/onboarding` (Operation 650 Pact)
Entry: `src/client/features/onboarding/OnboardingPage.tsx`
Layout: `src/client/features/shell/AppShell.tsx`
Dependencies:
- `src/client/shared/api.ts`
- `src/client/shared/status-banner.tsx`
- `src/client/features/auth/auth-context.tsx`
- `src/client/features/prototype/use-prototype-art.ts`
- `src/client/features/onboarding/onboarding-api.ts`
- `src/client/features/onboarding/onboarding-validation.ts`

---

## `/` (Home / Landing)
Entry: `src/client/features/prototype/PrototypeLanding.tsx` (via `HomeRoute` in `src/client/app.tsx`)
Dependencies:
- `src/client/features/prototype/use-prototype-art.ts`
- `src/client/styles.css`
- `src/client/public/prototype/story.css`

---

## `/login` & `/register`
Entries: `src/client/features/auth/LoginPage.tsx`, `src/client/features/auth/RegisterPage.tsx`
Layout: `src/client/features/prototype/PrototypeAuthLayout.tsx`
Dependencies:
- `src/client/shared/api.ts`
- `src/client/shared/field.tsx`
- `src/client/shared/status-banner.tsx`
- `src/client/features/auth/auth-context.tsx`
- `src/client/features/auth/auth-validation.ts`
- `src/client/features/prototype/PrototypeAuthLayout.tsx`

---

## `/vocabulary` (Vocabulary Notebook)
Entry: `src/client/features/vocabulary/VocabularyNotebookPage.tsx`
Layout: `src/client/features/shell/AppShell.tsx`
Dependencies:
- `src/client/shared/api.ts`
- `src/client/shared/status-banner.tsx`
- `src/client/features/vocabulary/api.ts`
- `src/client/features/vocabulary/types.ts`
