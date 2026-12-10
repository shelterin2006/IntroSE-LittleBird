# Shared Layouts (`src/client/`)

## AppShell
- File: `src/client/features/shell/AppShell.tsx`
- Renders: Sticky top navigation bar (`.topnav.prototype-topnav`) with Little Bird pixel logo, role-based links (Learner: `Map`, `NEXUS Scan`, `Hero`, `Words`; Admin: `Gig Editor`, `NEXUS Forms`, `Accounts`), user identity badge + `Log out` button, logout error banner, and `<main id="main" className="app-main prototype-app-main"><Outlet /></main>`.

```tsx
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
          {user?.role === "learner" && <NavLink to="/learn/profile">Hero</NavLink>}
          {user?.role === "learner" && <NavLink to="/vocabulary">Words</NavLink>}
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
```

---

## PrototypeAuthLayout
- File: `src/client/features/prototype/PrototypeAuthLayout.tsx`
- Renders: Full-viewport auth wrapper with Night City backdrop canvas, topnav, scanlines, Officer Ben Carter checkpoint aside card, and auth form slot (`children`). (Note: slated to graduate to `src/client/features/auth/AuthLayout.tsx` without `usePrototypeArt`).

```tsx
import type { ReactNode } from "react";
import { Link } from "react-router";
import { usePrototypeArt } from "./use-prototype-art";

export function PrototypeAuthLayout({ children }: { children: ReactNode }) {
  usePrototypeArt();
  return (
    <main className="prototype-auth" id="main">
      <header className="topnav"><Link className="logo" to="/"><canvas data-art="bird" />Little Bird</Link><div className="spacer" /><span className="sm mute">City Gate · Secure checkpoint</span></header>
      <canvas data-world="map" aria-hidden="true" />
      <div className="prototype-auth-shade" /><div className="scanlines" />
      <div className="prototype-auth-content"><aside><div className="panel-ornate"><canvas data-person="ben" data-scale="7" /></div><p className="xs gold">Officer Ben Carter</p><h2 className="d d-md">Identity checkpoint</h2><p>Your password is verified by FG01. Role and session state come only from the server.</p></aside>{children}</div>
    </main>
  );
}
```

---

## PrototypeLanding & LandingPage
- Files: `src/client/features/prototype/PrototypeLanding.tsx`, `src/client/features/auth/LandingPage.tsx`
- Renders: Unauthenticated entry landing page with Night City hero backdrop, "Operation 650" title, CTAs (`Join the operation`, `Continue mission`), and 3-column feature grid.

```tsx
// src/client/features/prototype/PrototypeLanding.tsx
import { Link } from "react-router";
import { usePrototypeArt } from "./use-prototype-art";

export function PrototypeLanding() {
  usePrototypeArt();
  return (
    <main className="prototype-screen prototype-landing" id="main">
      <header className="topnav">
        <div className="logo"><canvas data-art="bird" />Little Bird</div>
        <nav className="nav" aria-label="Introduction"><a href="#story">The story</a><a href="#how">How it works</a><a href="#levels">Levels</a></nav>
        <div className="spacer" />
        <Link className="cb sm" to="/login">Log in</Link><Link className="cb gold sm" to="/register">Sign up free</Link>
      </header>
      <section className="prototype-landing-hero" aria-labelledby="landing-title">
        <canvas data-world="map" aria-hidden="true" />
        <div className="prototype-landing-shade" />
        <div className="scanlines" />
        <div className="prototype-landing-copy">
          <p className="xs gold">Night City · 209X</p>
          <h1 className="d d-xl" id="landing-title">Operation 650</h1>
          <p>In Night City, the NEXUS rating decides who gets a job. You have no money and no connections—only a secret training programme. Reach <b className="gold">TOEIC 650</b> and the doors open.</p>
          <div className="hstack prototype-landing-actions"><Link className="cb gold" to="/register">Join the operation</Link><Link className="cb" to="/login">Continue mission</Link></div>
          <p className="sm mute">TOEIC Listening &amp; Reading · 10 levels · durable progress · server-graded missions</p>
        </div>
      </section>
      <section className="prototype-feature-grid" id="how" aria-label="How Little Bird works">
        <article className="card"><p className="xs mute">Area 1 · Training</p><h2 className="d d-sm">Seven Sectors</h2><p>Published FG04 lessons become server-backed gigs with saved answers and feedback.</p><span className="pill listen">Listening</span> <span className="pill read">Reading</span></article>
        <article className="card"><p className="xs mute">Area 2 · Identity</p><h2 className="d d-sm">Your Hero</h2><p>FG01 sessions and the FG03 profile follow you securely between devices.</p><span className="pill gold">Owner only</span></article>
        <article className="card"><p className="xs mute">Area 3 · Test</p><h2 className="d d-sm">NEXUS Diagnosis</h2><p>Placement answers are graded by the backend and projected into your Hero sheet.</p><span className="pill boss">Diagnosis</span></article>
      </section>
    </main>
  );
}
```

---

## Root HTML & Entry
- Files: `src/client/index.html`, `src/client/main.tsx`

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Little Bird · Operation 650</title>
    <link rel="preconnect" href="https://fonts.googleapis.com" />
    <link href="https://fonts.googleapis.com/css2?family=Jersey+10&family=Nunito:wght@400;700;800&family=VT323&display=swap" rel="stylesheet" />
    <link rel="stylesheet" href="/prototype/story.css" />
  </head>
  <body>
    <div id="root"></div>
    <script src="/prototype/city.js"></script>
    <script type="module" src="/main.tsx"></script>
  </body>
</html>
```

```tsx
// src/client/main.tsx
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app";
import "./styles.css";

const root = document.getElementById("root");
if (!root) throw new Error("Missing #root element");

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
```
