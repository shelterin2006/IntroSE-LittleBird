import { Link, Navigate, Outlet, useLocation } from "react-router";
import { defaultPathForRole, safeReturnPath } from "../features/auth/auth-validation";
import { useAuth } from "../features/auth/auth-context";
import type { UserRole } from "../features/auth/auth-api";
import { WorldLoadingScreen } from "../features/world/WorldLoadingScreen";
import { StatusBanner } from "./status-banner";

function AuthResolution() {
  const auth = useAuth();
  if (auth.status === "loading") return <WorldLoadingScreen label="Restoring your session…" />;
  if (auth.status === "error") {
    return (
      <StatusBanner kind="error">
        <p>{auth.error}</p>
        <button className="btn btn-small" type="button" onClick={() => void auth.refresh()}>Retry</button>
      </StatusBanner>
    );
  }
  return null;
}

export function RequireRole({ role }: { role: UserRole }) {
  const auth = useAuth();
  const location = useLocation();
  if (auth.status === "loading" || auth.status === "error") return <AuthResolution />;
  if (auth.status === "anonymous" || !auth.user) {
    const from = safeReturnPath(`${location.pathname}${location.search}${location.hash}`);
    return <Navigate to="/login" replace state={{ from }} />;
  }
  if (auth.user.role !== role) {
    const destination = defaultPathForRole(auth.user.role);
    if (role === "admin") {
      return (
        <main className="auth-page" id="main">
          <section className="auth-card" aria-labelledby="access-denied-heading">
            <h1 id="access-denied-heading">Access denied</h1>
            <StatusBanner kind="error">This page requires an administrator account.</StatusBanner>
            <Link className="btn btn-primary" to={destination} replace>Return to learning</Link>
          </section>
        </main>
      );
    }
    return <Navigate to={destination} replace />;
  }
  return <Outlet />;
}

export function PublicOnly() {
  const auth = useAuth();
  const location = useLocation();
  if (auth.status === "loading" || auth.status === "error") return <AuthResolution />;
  if (auth.status === "authenticated" && auth.user) {
    const state = location.state as { from?: unknown } | null;
    const from = safeReturnPath(state?.from);
    const destination = from?.startsWith(auth.user.role === "learner" ? "/learn/" : "/admin/") ? from : defaultPathForRole(auth.user.role);
    return <Navigate to={destination} replace />;
  }
  return <Outlet />;
}
