import { useEffect, useState } from "react";
import { AdminUsersPage } from "./features/auth/AdminUsersPage";
import { BrowserRouter, Link, Navigate, Route, Routes } from "react-router";
import { AuthProvider, useAuth } from "./features/auth/auth-context";
import { ContentLanguageProvider } from "./shared/content-language";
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
import { NexusScanPage } from "./features/diagnostic/NexusScanPage";
import { MockExam, MockLobby, MockResultPage } from "./features/mockexam/pages";
import { NexusFormsPage } from "./features/diagnostic/NexusFormsPage";
import { LandingPage } from "./features/auth/LandingPage";
import { AdminQuestActivationPage } from "./features/quests/admin-quest-activation-page";
import { readQuestCatalogAvailability } from "./features/quests/quest-api";
import { QuestDevRoute, questDevelopmentEnabled } from "./features/quests/quest-dev-route";
import { OnboardingPage } from "./features/onboarding/OnboardingPage";
import { VocabularyNotebookPage } from "./features/vocabulary/VocabularyNotebookPage";
import { VocabularyReviewPage } from "./features/vocabulary/VocabularyReviewPage";
import { TowerPage } from "./features/tower/TowerPage";
import { SectorPage } from "./features/world/SectorPage";
import { WorldLoadingScreen } from "./features/world/WorldLoadingScreen";
import { WorldMap } from "./features/world/WorldMap";
import { PublicOnly, RequireRole } from "./shared/route-guards";
import { StatusBanner } from "./shared/status-banner";

function HomeRoute() {
  const auth = useAuth();
  if (auth.status === "loading") return <main className="auth-page" id="main"><WorldLoadingScreen label="Syncing neural link…" /></main>;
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
  return <LandingPage />;
}

function NotFoundPage() {
  const auth = useAuth();
  const destination = auth.user ? defaultPathForRole(auth.user.role) : "/";
  return (
    <section>
      <h1>Signal Lost · Sector Not Found</h1>
      <p><Link to={destination}>Return to District Map</Link></p>
    </section>
  );
}

export function AppRoutes({ enableDevQuests = questDevelopmentEnabled, questAvailabilityPending = false }: {
  enableDevQuests?: boolean;
  questAvailabilityPending?: boolean;
} = {}) {
  const enableCatalogQuests = enableDevQuests && !import.meta.env.DEV;
  const questLoading = <WorldLoadingScreen label="Checking Quest availability…" />;

  return (
    <Routes>
      <Route path="/" element={<HomeRoute />} />
      <Route element={<PublicOnly />}>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
      </Route>
      <Route element={<RequireRole role="learner" />}>
        <Route element={<AppShell />}>
          <Route path="/learn/mock-exams" element={<MockLobby />} />
          <Route path="/learn/mock-exams/attempts/:attemptId/result" element={<MockResultPage />} />
          <Route path="/learn/map" element={<WorldMap enableDevQuests={enableDevQuests} />} />
          <Route path="/learn/map/:mapId" element={<WorldMap enableDevQuests={enableDevQuests} />} />
          {(enableDevQuests || questAvailabilityPending) && (
            <Route path="/learn/quests" element={enableDevQuests ? <QuestDevRoute /> : questLoading} />
          )}
          <Route path="/learn/sectors/:part" element={<SectorPage />} />
          <Route path="/learn/lessons/:lessonId" element={<LessonStudy enableQuestNotice={enableCatalogQuests} />} />
          <Route path="/learn/practice-sets/:locationId/:practicePlacementId" element={<LessonStudy />} />
          <Route path="/learn/profile" element={<ProfilePage />} />
          <Route path="/learn/diagnosis" element={<NexusScanPage />} />
          <Route path="/learn/tower" element={<TowerPage />} />
          <Route path="/learn/onboarding" element={<OnboardingPage />} />
          <Route path="/vocabulary" element={<VocabularyNotebookPage />} />
          <Route path="/vocabulary/review" element={<VocabularyReviewPage />} />
        </Route>
        {/* The gig scene is immersive: it brings its own top bar instead of the app shell. */}
        <Route path="/learn/mock-exams/attempts/:attemptId" element={<MockExam />} />
        <Route path="/learn/attempts/:attemptId" element={<AttemptStudy enableDevQuests={enableDevQuests || !import.meta.env.DEV} />} />
      </Route>
      <Route element={<RequireRole role="admin" />}>
        <Route element={<AppShell enableQuestAdmin={enableCatalogQuests} />}>
          {(enableCatalogQuests || questAvailabilityPending) && (
            <Route path="/admin/quests" element={enableCatalogQuests ? <AdminQuestActivationPage /> : questLoading} />
          )}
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
  const [questAvailability, setQuestAvailability] = useState<"checking" | "unknown" | "disabled" | "enabled">(
    () => !import.meta.env.DEV ? "checking" : questDevelopmentEnabled ? "enabled" : "disabled",
  );
  useEffect(() => {
    if (import.meta.env.DEV) return;
    const controller = new AbortController();
    let retry: ReturnType<typeof setTimeout> | undefined;
    let delay = 2000;
    async function discoverQuestAvailability() {
      const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(2000)]);
      try {
        const enabled = await readQuestCatalogAvailability(signal);
        if (!controller.signal.aborted) setQuestAvailability(enabled ? "enabled" : "disabled");
      } catch {
        if (controller.signal.aborted) return;
        setQuestAvailability("unknown");
        retry = setTimeout(() => void discoverQuestAvailability(), delay);
        delay = Math.min(delay * 2, 30_000);
      }
    }
    void discoverQuestAvailability();
    return () => {
      controller.abort();
      clearTimeout(retry);
    };
  }, []);
  if (questAvailability === "checking") return <WorldLoadingScreen label="Connecting to Little Bird…" />;
  return (
    <BrowserRouter>
      <ContentLanguageProvider>
        <AuthProvider>
          <AppRoutes enableDevQuests={questAvailability === "enabled"} questAvailabilityPending={questAvailability === "unknown"} />
        </AuthProvider>
      </ContentLanguageProvider>
    </BrowserRouter>
  );
}
