import { useEffect, useRef, useState } from "react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import {
  readTutorialStatus,
  shouldAutoOpenTutorial,
  writeTutorialStatus,
} from "../tutorial/tutorial-state";
import { UserTutorialDialog } from "../tutorial/UserTutorialDialog";
import { CharacterPortrait, PixelIcon } from "../world/art/PixelCanvas";

export function AppShell() {
  const auth = useAuth();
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
      <header className="topnav shell-topnav">
        <NavLink className="logo" to={user?.role === "admin" ? "/admin/lessons" : "/learn/map"}><PixelIcon name="bird" aria-hidden="true" />Little Bird</NavLink>
        <nav className="nav" aria-label="Main">
          {user?.role === "learner" && <NavLink data-tutorial-target="map" to="/learn/map">District Map</NavLink>}
          {user?.role === "learner" && <NavLink data-tutorial-target="nexus" to="/learn/diagnosis">NEXUS Scan</NavLink>}
          {user?.role === "learner" && <NavLink data-tutorial-target="hero" to="/learn/profile">Hero</NavLink>}
          {user?.role === "learner" && <NavLink data-tutorial-target="words" to="/vocabulary">Words</NavLink>}
          {user?.role === "admin" && <><NavLink to="/admin/lessons">Gig Editor</NavLink><NavLink to="/admin/assessments/nexus">NEXUS Forms</NavLink><NavLink to="/admin/users">Accounts</NavLink></>}
        </nav>
        <div className="spacer" />
        <div className="me">
          <CharacterPortrait who={user?.role === "admin" ? "rook" : "dung"} className="pbg" aria-hidden="true" />
          <span><strong>{user?.email}</strong><small>{user?.role === "admin" ? "Content operator" : "New Arrival"}</small></span>
          {user?.role === "learner" && (
            <button className="cb sm" type="button" onClick={() => setTutorialOpen(true)}>Tutorial</button>
          )}
          <button className="cb sm" type="button" onClick={() => void signOut()} disabled={loggingOut}>{loggingOut ? "Leaving…" : "Log out"}</button>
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
