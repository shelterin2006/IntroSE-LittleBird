import { useState } from "react";
import { NavLink, Outlet, useNavigate } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import { usePrototypeArt } from "../prototype/use-prototype-art";

export function AppShell() {
  usePrototypeArt();
  const auth = useAuth();
  const navigate = useNavigate();
  const [logoutError, setLogoutError] = useState<string | null>(null);
  const [loggingOut, setLoggingOut] = useState(false);
  const user = auth.user;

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
      <header className="topnav prototype-topnav">
        <NavLink className="logo" to={user?.role === "admin" ? "/admin/lessons" : "/learn/map"}><canvas data-art="bird" />Little Bird</NavLink>
        <nav className="nav" aria-label="Main">
          {user?.role === "learner" && <NavLink to="/learn/map">Map</NavLink>}
          {user?.role === "learner" && <NavLink to="/learn/diagnosis">NEXUS Scan</NavLink>}
          {user?.role === "learner" && <NavLink to="/learn/mock-exams">Mock Tests</NavLink>}
          {user?.role === "learner" && <NavLink to="/learn/profile">Hero</NavLink>}
          {user?.role === "admin" && <><NavLink to="/admin/lessons">Gig Editor</NavLink><NavLink to="/admin/assessments/nexus">NEXUS Forms</NavLink><NavLink to="/admin/users">Accounts</NavLink></>}
        </nav>
        <div className="spacer" />
        <div className="me">
          <canvas data-person={user?.role === "admin" ? "rook" : "dung"} className="pbg" />
          <span><strong>{user?.email}</strong><small>{user?.role === "admin" ? "Content operator" : "New Arrival"}</small></span>
          <button className="cb sm" type="button" onClick={() => void signOut()} disabled={loggingOut}>{loggingOut ? "Leaving…" : "Log out"}</button>
        </div>
      </header>
      {logoutError && <div className="shell-banner"><StatusBanner kind="error">{logoutError}</StatusBanner></div>}
      <main id="main" className="app-main prototype-app-main"><Outlet /></main>
    </>
  );
}
