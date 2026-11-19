import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listLessons } from "./lesson-api";
import type { LessonSummary } from "./types";
import { usePrototypeArt } from "../prototype/use-prototype-art";

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; lessons: LessonSummary[]; total: number };

export function LessonList() {
  usePrototypeArt();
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
    <section className="gig-board" aria-labelledby="learner-lessons-heading">
      <div className="gig-board-hero">
        <canvas data-world="map" aria-hidden="true" />
        <div className="banner-shade" />
        <div className="gig-board-copy"><p className="xs gold">Night City · Training sectors</p><h1 className="d d-lg" id="learner-lessons-heading">Gig Board</h1><p>Each published FG04 lesson is a mission. Server-confirmed answers survive reloads and every submitted gig returns exact feedback.</p></div>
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
            <article className="lesson-card gig-card" key={lesson.id}>
              <div className="lesson-card-tags">
                <span className={`pill ${lesson.skill === "listening" ? "listen" : "read"}`}>{lesson.skill}</span>
                <span className="pill">Part {lesson.toeicPart}</span>
              </div>
              <p className="xs mute">Available gig · server version {lesson.version}</p>
              <h2 className="d d-md">{lesson.title}</h2>
              <p>{lesson.description}</p>
              <div className="lesson-card-footer">
                <span className="mono">+ evidence · saved progress</span>
                <Link className="cb gold" to={`/learn/lessons/${lesson.id}`}>Open gig</Link>
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  );
}
