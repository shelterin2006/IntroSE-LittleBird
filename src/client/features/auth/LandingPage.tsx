import { Link } from "react-router";
import { MapBackdrop, PixelIcon } from "../world/art/PixelCanvas";

export function LandingPage() {
  return (
    <main className="app-screen landing-shell" id="main">
      <header className="topnav">
        <div className="logo">
          <PixelIcon name="bird" aria-hidden="true" />
          Little Bird
        </div>
        <nav className="nav" aria-label="Introduction">
          <a href="#story">The story</a>
          <a href="#how">How it works</a>
          <a href="#levels">Levels</a>
        </nav>
        <div className="spacer" />
        <Link className="cb sm" to="/login">Log in</Link>
        <Link className="cb gold sm" to="/register">Sign up free</Link>
      </header>
      <section className="landing-hero" id="story" aria-labelledby="landing-title">
        <MapBackdrop mapId="night-city" mode="map" aria-hidden="true" />
        <div className="landing-shade" />
        <div className="scanlines" />
        <div className="landing-copy">
          <p className="xs gold">Night City · 209X</p>
          <h1 className="d d-xl" id="landing-title">Operation 650</h1>
          <p>
            In Night City, the NEXUS rating decides who gets a job. You have no money and no
            connections—only a secret training programme. Reach <b className="gold">TOEIC 650</b>{" "}
            and the doors open.
          </p>
          <div className="hstack landing-hero-actions">
            <Link className="cb gold" to="/register">Join the operation</Link>
            <Link className="cb" to="/login">Continue mission</Link>
          </div>
          <p className="sm mute">
            TOEIC Listening &amp; Reading · 10 levels · durable progress · server-graded missions
          </p>
        </div>
      </section>
      <section className="landing-feature-grid" id="how" aria-label="How Little Bird works">
        <article className="card" id="levels">
          <p className="xs mute">Area 1 · Training</p>
          <h2 className="d d-sm">Seven Sectors</h2>
          <p>Published FG04 lessons become server-backed gigs with saved answers and feedback.</p>
          <span className="pill listen">Listening</span>{" "}
          <span className="pill read">Reading</span>
        </article>
        <article className="card">
          <p className="xs mute">Area 2 · Identity</p>
          <h2 className="d d-sm">Your Hero</h2>
          <p>FG01 sessions and the FG03 profile follow you securely between devices.</p>
          <span className="pill gold">Owner only</span>
        </article>
        <article className="card">
          <p className="xs mute">Area 3 · NEXUS Scan</p>
          <h2 className="d d-sm">NEXUS Diagnosis</h2>
          <p>Placement answers are graded by the backend and projected into your Hero sheet.</p>
          <span className="pill boss">Diagnosis</span>
        </article>
      </section>
    </main>
  );
}
