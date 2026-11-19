import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listLessons } from "./lesson-api";
import type { LessonSummary } from "./types";

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; lessons: LessonSummary[]; total: number };

export function LessonList() {
  const [part, setPart] = useState(0);
  const [state, setState] = useState<State>({ status: "loading" });
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      const result = await listLessons(1, 100, part || undefined);
      setState({ status: "ready", lessons: result.data, total: result.meta?.total ?? result.data.length });
    } catch (error) {
      setState({ status: "error", message: describeError(error) });
    }
  }, [part]);

  useEffect(() => void load(), [load]);

  return (
    <section aria-labelledby="learner-lessons-heading">
      <div className="learner-hero">
        <p className="eyebrow">Night City training board</p>
        <h1 id="learner-lessons-heading">Choose your next lesson</h1>
        <p>Practice every TOEIC Listening and Reading format. Your answers are saved only after the server confirms them.</p>
      </div>
      <div className="toolbar panel">
        <label htmlFor="lesson-part">TOEIC part</label>
        <select id="lesson-part" value={part} onChange={(event) => setPart(Number(event.target.value))}>
          <option value={0}>All parts</option>
          {[1, 2, 3, 4, 5, 6, 7].map((value) => <option key={value} value={value}>Part {value}</option>)}
        </select>
        {state.status === "ready" && <span className="muted" aria-live="polite">{state.total} available</span>}
      </div>
      {state.status === "loading" && <StatusBanner kind="info">Loading the training board…</StatusBanner>}
      {state.status === "error" && (
        <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner>
      )}
      {state.status === "ready" && state.lessons.length === 0 && <div className="panel empty"><p>No published lessons match this part.</p></div>}
      {state.status === "ready" && (
        <div className="lesson-grid">
          {state.lessons.map((lesson) => (
            <article className="lesson-card" key={lesson.id}>
              <div className="lesson-card-tags">
                <span className={`badge badge-${lesson.skill}`}>{lesson.skill}</span>
                <span className="pill">Part {lesson.toeicPart}</span>
              </div>
              <h2>{lesson.title}</h2>
              <p>{lesson.description}</p>
              <div className="lesson-card-footer">
                <span className="mono">v{lesson.version}</span>
                <Link className="btn btn-primary" to={`/learn/lessons/${lesson.id}`}>Open lesson</Link>
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  );
}
