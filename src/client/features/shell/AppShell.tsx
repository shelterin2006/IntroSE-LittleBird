import { useEffect, useRef, useState } from "react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router";
import { describeError } from "../../shared/api";
import { localizedNavCopy } from "../../shared/content-i18n";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import {
  readTutorialStatus,
  shouldAutoOpenTutorial,
  writeTutorialStatus,
} from "../tutorial/tutorial-state";
import { UserTutorialDialog } from "../tutorial/UserTutorialDialog";
import { CharacterPortrait, PixelIcon } from "../world/art/PixelCanvas";

function FlagIcon({ country }: { country: "en" | "vi" }) {
  if (country === "vi") {
    return (
      <svg className="lang-flag" viewBox="0 0 24 16" width="20" height="14" aria-hidden="true">
        <rect width="24" height="16" rx="1.5" fill="#DA251D" />
        <polygon points="12,3.2 13.15,6.7 16.85,6.7 13.85,8.85 15,12.35 12,10.2 9,12.35 10.15,8.85 7.15,6.7 10.85,6.7" fill="#FFCD00" />
      </svg>
    );
  }
  return (
    <svg className="lang-flag" viewBox="0 0 24 16" width="20" height="14" aria-hidden="true">
      <clipPath id="uk-flag-clip"><rect width="24" height="16" rx="1.5" /></clipPath>
      <g clipPath="url(#uk-flag-clip)">
        <rect width="24" height="16" fill="#012169" />
        <path d="M0,0 L24,16 M24,0 L0,16" stroke="#FFFFFF" strokeWidth="3.2" />
        <path d="M0,0 L24,16 M24,0 L0,16" stroke="#C8102E" strokeWidth="1.6" />
        <path d="M12,0 V16 M0,8 H24" stroke="#FFFFFF" strokeWidth="5.2" />
        <path d="M12,0 V16 M0,8 H24" stroke="#C8102E" strokeWidth="3" />
      </g>
    </svg>
  );
}

export function AppShell({ enableQuestAdmin = false }: { enableQuestAdmin?: boolean }) {
  const auth = useAuth();
  const { lang, setLang } = useContentLanguage();
  const nav = localizedNavCopy(lang);
  const location = useLocation();
  const navigate = useNavigate();
  const [logoutError, setLogoutError] = useState<string | null>(null);
  const [loggingOut, setLoggingOut] = useState(false);
  const [tutorialOpen, setTutorialOpen] = useState(false);
  const autoOpenedFor = useRef<string | null>(null);
  const user = auth.user;

  useEffect(() => {
    if (!user?.id || user.role !== "learner") {
      setTutorialOpen(false);
      return;
    }
    if (autoOpenedFor.current === user.id) return;
    const status = readTutorialStatus(user.id);
    if (shouldAutoOpenTutorial(user.role, location.pathname, status)) {
      autoOpenedFor.current = user.id;
      setTutorialOpen(true);
    }
  }, [location.pathname, user?.id, user?.role]);

  function completeTutorial() {
    if (user?.id) writeTutorialStatus(user.id, "completed");
    setTutorialOpen(false);
  }

  function dismissTutorial() {
    if (user?.id) writeTutorialStatus(user.id, "dismissed");
    setTutorialOpen(false);
  }

  function navigateFromTutorial(route: string) {
    if (user?.id && readTutorialStatus(user.id) === "unseen") {
      writeTutorialStatus(user.id, "dismissed");
    }
    setTutorialOpen(false);
    navigate(route);
  }

  async function signOut() {
    setLoggingOut(true);
    setLogoutError(null);
    try {
      await auth.logout();
      navigate("/", { replace: true });
    } catch (error) {
      setLogoutError(describeError(error));
    } finally {
      setLoggingOut(false);
    }
  }

  return (
    <>
      <a className="skip-link" href="#main">Skip to content</a>
      <header className="topnav shell-topnav" data-quest-admin={enableQuestAdmin || undefined}>
        <NavLink className="logo" to={user?.role === "admin" ? "/admin/lessons" : "/learn/map"}><PixelIcon name="bird" aria-hidden="true" />Little Bird</NavLink>
        <nav className="nav" aria-label="Main">
          {user?.role === "learner" && <NavLink data-tutorial-target="map" to="/learn/map">{nav.districtMap}</NavLink>}
          {user?.role === "learner" && <NavLink data-tutorial-target="nexus" to="/learn/diagnosis">{nav.nexusScan}</NavLink>}
          {user?.role === "learner" && <NavLink data-tutorial-target="hero" to="/learn/profile">{nav.hero}</NavLink>}
          {user?.role === "learner" && <NavLink data-tutorial-target="words" to="/vocabulary">{nav.words}</NavLink>}
          {user?.role === "admin" && enableQuestAdmin && <NavLink to="/admin/quests">{lang === "vi" ? "Quản lý Quest" : "Quests"}</NavLink>}
          {user?.role === "admin" && <><NavLink to="/admin/lessons">{nav.gigEditor}</NavLink><NavLink to="/admin/assessments/nexus">{nav.nexusForms}</NavLink><NavLink to="/admin/users">{nav.accounts}</NavLink></>}
        </nav>
        <div className="spacer" />
        <div className="lang-toggle" role="group" aria-label="Content language">
          <button
            type="button"
            className={`lang-btn${lang === "en" ? " is-active" : ""}`}
            aria-pressed={lang === "en"}
            aria-label="English"
            title="English"
            onClick={() => setLang("en")}
          >
            <FlagIcon country="en" />
          </button>
          <button
            type="button"
            className={`lang-btn${lang === "vi" ? " is-active" : ""}`}
            aria-pressed={lang === "vi"}
            aria-label="Tiếng Việt"
            title="Tiếng Việt"
            onClick={() => setLang("vi")}
          >
            <FlagIcon country="vi" />
          </button>
        </div>
        <div className="me">
          <CharacterPortrait who={user?.role === "admin" ? "rook" : "dung"} className="pbg" aria-hidden="true" />
          <span><strong>{user?.email}</strong><small>{user?.role === "admin" ? nav.contentOperator : nav.newArrival}</small></span>
          {user?.role === "learner" && (
            <button className="cb sm" type="button" onClick={() => setTutorialOpen(true)}>{nav.tutorial}</button>
          )}
          <button className="cb sm" type="button" onClick={() => void signOut()} disabled={loggingOut}>{loggingOut ? nav.leaving : nav.logOut}</button>
        </div>
      </header>
      {logoutError && <div className="shell-banner"><StatusBanner kind="error">{logoutError}</StatusBanner></div>}
      <main id="main" className="app-main shell-app-main"><Outlet /></main>
      {user?.role === "learner" && (
        <UserTutorialDialog
          open={tutorialOpen}
          onComplete={completeTutorial}
          onDismiss={dismissTutorial}
          onNavigate={navigateFromTutorial}
          onPreview={(route) => navigate(route)}
        />
      )}
    </>
  );
}
