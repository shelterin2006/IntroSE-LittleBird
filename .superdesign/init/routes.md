# Routes (`src/client/app.tsx`)

Config-based React Router (`react-router` 8.5.1) wrapped in `<BrowserRouter>` and `<AuthProvider>`.

## Route Mapping

| URL Path | Component | Layout / Guard | Summary |
| --- | --- | --- | --- |
| `/` | `HomeRoute` -> `PrototypeLanding` / redirect | Unwrapped | Auth resolution; redirects authenticated users to role home, else renders Night City landing hero + 3 area cards. |
| `/login` | `LoginPage` | `PublicOnly` -> `PrototypeAuthLayout` | Email/password login form beside Officer Ben Carter checkpoint card. |
| `/register` | `RegisterPage` | `PublicOnly` -> `PrototypeAuthLayout` | Learner account registration form beside Officer Ben Carter checkpoint card. |
| `/learn/map` | `WorldMap` | `RequireRole("learner")` -> `AppShell` | Full-bleed walkable Phaser 4 world map (or static canvas fallback), floating `sector-tag` links, left sector index, right Mission HUD (`Ask Birdie`, `Next gig`, `World maps`, `Rook's report`, `NEXUS Tower`). Planned: `/learn/map/:mapId` for Lv 1–10 districts + `MapSwitcherBar` + `WorldAtlasModal`. |
| `/learn/quests` | `QuestDevRoute` | `RequireRole("learner")` -> `AppShell` (dev-gated) | Quest checkpoint progression view. |
| `/learn/sectors/:part` | `SectorPage` | `RequireRole("learner")` -> `AppShell` | Cropped map banner, sector host portrait, gig timeline (`GigStep`), sector progress meter, cyberware chip card. |
| `/learn/lessons/:lessonId` | `LessonStudy` | `RequireRole("learner")` -> `AppShell` | Gig briefing, media readiness preloader, passage/resource preview, start/resume gig actions. |
| `/learn/practice-sets/:locationId/:practicePlacementId` | `LessonStudy` | `RequireRole("learner")` -> `AppShell` | Practice-set variant of `LessonStudy`. |
| `/learn/attempts/:attemptId` | `AttemptStudy` | `RequireRole("learner")` (no `AppShell`) | Immersive split-pane gig runner (left question navigator + progress; right cropped stage + NPC dialogue + active question) or submitted `AttemptFeedback` result screen. |
| `/learn/profile` | `ProfilePage` | `RequireRole("learner")` -> `AppShell` | Hero sheet: 3-column grid (identity + EXP meter + hero stats; 7 cyberware chips; recommendations + NEXUS rating + profile edit form). |
| `/learn/diagnosis` | `DiagnosisPage` | `RequireRole("learner")` -> `AppShell` | Two-column City Gate diagnostic intake with Officer Ben Carter portrait and NEXUS preparation/result console. |
| `/learn/onboarding` | `OnboardingPage` | `RequireRole("learner")` -> `AppShell` | Operation 650 Pact screen with target score & daily minutes choice chips. |
| `/vocabulary` | `VocabularyNotebookPage` | `RequireRole("learner")` -> `AppShell` | Saved vocabulary cards list + sticky word detail inspector + search + due review counter. |
| `/vocabulary/review` | `VocabularyReviewPage` | `RequireRole("learner")` -> `AppShell` | Spaced-repetition flip card review queue (`Again`, `Hard`, `Good`, `Easy`). |
| `/admin/lessons` | `LessonListPage` | `RequireRole("admin")` -> `AppShell` | Admin gig catalog table with status filter & pagination. |
| `/admin/lessons/new` | `NewLessonPage` | `RequireRole("admin")` -> `AppShell` | Create new TOEIC lesson form. |
| `/admin/lessons/:id` | `LessonEditorRoute` | `RequireRole("admin")` -> `AppShell` | Edit question groups, media, and placements. |
| `/admin/assessments/nexus` | `NexusFormsPage` | `RequireRole("admin")` -> `AppShell` | Manage NEXUS diagnostic forms. |
| `/admin/users` | `AdminUsersPage` | `RequireRole("admin")` -> `AppShell` | Admin user account management table. |

---

## Full Router Source (`src/client/app.tsx`)

```tsx
import { AdminUsersPage } from "./features/auth/AdminUsersPage";
import { BrowserRouter, Link, Navigate, Route, Routes } from "react-router";
import { AuthProvider, useAuth } from "./features/auth/auth-context";
import { defaultPathForRole } from "./features/auth/auth-validation";
import { LoginPage } from "./features/auth/LoginPage";
import { RegisterPage } from "./features/auth/RegisterPage";
import { LessonEditorRoute } from "./features/content/lesson-editor-page";
import { LessonListPage } from "./features/content/lesson-list-page";
import { NewLessonPage } from "./features/content/new-lesson-page";
import { AttemptStudy } from "./features/lessons/AttemptStudy";
import { LessonStudy } from "./features/lessons/LessonStudy";
import { AppShell } from "./features/shell/AppShell";
import { ProfilePage } from "./features/profile/ProfilePage";
import { DiagnosisPage } from "./features/diagnostic/DiagnosisPage";
import { NexusFormsPage } from "./features/diagnostic/NexusFormsPage";
import { PrototypeLanding } from "./features/prototype/PrototypeLanding";
import { QuestDevRoute, questDevelopmentEnabled } from "./features/quests/quest-dev-route";
import { OnboardingPage } from "./features/onboarding/OnboardingPage";
import { VocabularyNotebookPage } from "./features/vocabulary/VocabularyNotebookPage";
import { VocabularyReviewPage } from "./features/vocabulary/VocabularyReviewPage";
import { SectorPage } from "./features/world/SectorPage";
import { WorldMap } from "./features/world/WorldMap";
import { PublicOnly, RequireRole } from "./shared/route-guards";
import { StatusBanner } from "./shared/status-banner";

function HomeRoute() {
  const auth = useAuth();
  if (auth.status === "loading") return <main className="auth-page" id="main"><StatusBanner kind="info">Restoring your session…</StatusBanner></main>;
  if (auth.status === "error") {
    return (
      <main className="auth-page" id="main">
        <StatusBanner kind="error">
          <p>{auth.error}</p>
          <button className="btn" type="button" onClick={() => void auth.refresh()}>Retry</button>
        </StatusBanner>
      </main>
    );
  }
  if (auth.status === "authenticated" && auth.user) return <Navigate to={defaultPathForRole(auth.user.role)} replace />;
  return <PrototypeLanding />;
}

function NotFoundPage() {
  const auth = useAuth();
  const destination = auth.user ? defaultPathForRole(auth.user.role) : "/";
  return (
    <section>
      <h1>Page not found</h1>
      <p><Link to={destination}>Return to Little Bird</Link></p>
    </section>
  );
}

export function AppRoutes({ enableDevQuests = questDevelopmentEnabled }: { enableDevQuests?: boolean } = {}) {
  return (
    <Routes>
      <Route path="/" element={<HomeRoute />} />
      <Route element={<PublicOnly />}>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
      </Route>
      <Route element={<RequireRole role="learner" />}>
        <Route element={<AppShell />}>
          <Route path="/learn/map" element={<WorldMap enableDevQuests={enableDevQuests} />} />
          {enableDevQuests && <Route path="/learn/quests" element={<QuestDevRoute />} />}
          <Route path="/learn/sectors/:part" element={<SectorPage />} />
          <Route path="/learn/lessons/:lessonId" element={<LessonStudy />} />
          <Route path="/learn/practice-sets/:locationId/:practicePlacementId" element={<LessonStudy />} />
          <Route path="/learn/profile" element={<ProfilePage />} />
          <Route path="/learn/diagnosis" element={<DiagnosisPage />} />
          <Route path="/learn/onboarding" element={<OnboardingPage />} />
          <Route path="/vocabulary" element={<VocabularyNotebookPage />} />
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Route>
        {/* The gig scene is immersive: it brings its own top bar instead of the app shell. */}
        <Route path="/learn/attempts/:attemptId" element={<AttemptStudy enableDevQuests={enableDevQuests} />} />
      </Route>
      <Route element={<RequireRole role="admin" />}>
        <Route element={<AppShell />}>
          <Route path="/admin/lessons" element={<LessonListPage />} />
          <Route path="/admin/users" element={<AdminUsersPage />} />
          <Route path="/admin/assessments/nexus" element={<NexusFormsPage />} />
          <Route path="/admin/lessons/new" element={<NewLessonPage />} />
          <Route path="/admin/lessons/:id" element={<LessonEditorRoute />} />
        </Route>
      </Route>
      <Route path="*" element={<main id="main" className="app-main"><NotFoundPage /></main>} />
    </Routes>
  );
}

export function App() {
  return (
    <BrowserRouter>
      <AuthProvider><AppRoutes /></AuthProvider>
    </BrowserRouter>
  );
}
```
