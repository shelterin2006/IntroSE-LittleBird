import { Link } from "react-router";

export function LandingPage() {
  return (
    <main className="landing-page" id="main">
      <div className="landing-overlay" />
      <section className="landing-content" aria-labelledby="landing-title">
        <p className="eyebrow">Night City · Operation 650</p>
        <h1 id="landing-title">Build your TOEIC journey with Little Bird</h1>
        <p>
          Create your learner profile, discover published missions, save every confirmed answer,
          and continue from any signed-in session.
        </p>
        <div className="actions landing-actions">
          <Link className="btn btn-primary" to="/register">Join the operation</Link>
          <Link className="btn" to="/login">Log in</Link>
          <a className="btn" href="/prototype/story.html?play#landing">View design story</a>
        </div>
      </section>
    </main>
  );
}
