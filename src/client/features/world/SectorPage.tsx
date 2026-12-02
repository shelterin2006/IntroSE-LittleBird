import { useCallback, useEffect, useState } from "react";
import { Link, useParams } from "react-router";
import { describeError, request } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listLessons } from "../lessons/lesson-api";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress, type LessonProgress } from "./progress-api";
import { TILE, sectorForPart } from "./sectors";

type SectorLesson = { id: string; title: string; description?: string; placementId?: string; teachingOnly?: boolean };
type Activity = { lessonId: string; placementId: string; title: string; kind: "teaching" | "question" };

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; lessons: SectorLesson[]; progress: LearnerProgress };

function GigStep({ index, lesson, progress }: {
  index: number;
  lesson: SectorLesson;
  progress?: LessonProgress;
}) {
  const lessonURL = `/learn/lessons/${encodeURIComponent(lesson.id)}${lesson.placementId ? "?" + new URLSearchParams({ placementId: lesson.placementId }) : ""}`;
  const done = (progress?.submittedCount ?? 0) > 0;
  const active = progress?.activeAttemptId ?? null;
  const best = done && progress?.bestTotalCount ? `Best ${progress.bestCorrectCount}/${progress.bestTotalCount}` : null;
  return (
    <li className="step">
      <div className={`dot${done ? " done" : active ? " now" : ""}`} aria-hidden="true">{done ? "✓" : index + 1}</div>
      <span className="sm mute">Gig {index + 1}</span>
      <span className="step-title">
        <b>{lesson.title}</b>
        {lesson.description && <span className="sm mute"> · {lesson.description}</span>}
        {best && <span className="sm green"> · {best}</span>}
      </span>
      <span className="step-actions">
        {active && <Link className="cb gold sm" to={`/learn/attempts/${active}`}>Continue</Link>}
        {!active && done && progress?.lastSubmittedAttemptId && <Link className="cb sm" to={`/learn/attempts/${progress.lastSubmittedAttemptId}`}>Review</Link>}
        {!active && <Link className={`cb sm${done ? "" : " gold"}`} to={lessonURL}>{lesson.teachingOnly ? "Read" : done ? "Replay" : "Prepare"}</Link>}
      </span>
    </li>
  );
}

export function SectorPage() {
  usePrototypeArt();
  const part = Number(useParams().part);
  const sector = sectorForPart(part);
  const [state, setState] = useState<State>({ status: "loading" });

  const load = useCallback(async () => {
    if (!sector) return;
    setState({ status: "loading" });
    try {
      const [lessons, placed, progress] = await Promise.all([
        listLessons(1, 100, sector.part),
        request<Activity[]>("GET", `/world/sectors/${sector.part}/activities`),
        readProgress(),
      ]);
      const placedIDs = new Set(placed.data.map((item) => item.lessonId));
      const activities: SectorLesson[] = placed.data.map((item) => ({
        id: item.lessonId, title: item.title, placementId: item.placementId, teachingOnly: item.kind === "teaching",
      }));
      setState({ status: "ready", lessons: [...activities, ...lessons.data.filter((lesson) => !placedIDs.has(lesson.id))], progress });
    } catch (error) {
      setState({ status: "error", message: describeError(error) });
    }
  }, [sector]);
  useEffect(() => void load(), [load]);

  if (!sector) {
    return <StatusBanner kind="error">This sector does not exist. <Link to="/learn/map">Back to the map</Link></StatusBanner>;
  }
  const ready = state.status === "ready" ? state : null;
  const byLesson = new Map(ready?.progress.lessons.map((item) => [item.lessonId, item]));
  const completed = ready ? ready.lessons.filter((lesson) => (byLesson.get(lesson.id)?.submittedCount ?? 0) > 0).length : 0;
  const partProgress = ready?.progress.parts.find((item) => item.toeicPart === sector.part);
  const skillClass = sector.skill === "listening" ? "listen" : "read";

  return (
    <section className="sector-page" aria-labelledby="sector-heading">
      <div className="crop sector-banner">
        <canvas data-world="map" aria-hidden="true" style={{ left: -Math.max(0, (sector.x + sector.w / 2) * TILE - 820), top: -(sector.y * TILE - 60) }} />
        <div className="banner-shade" />
        <div className="sector-banner-copy">
          <div className="hstack"><Link className="pill" to="/learn/map">← Map</Link><span className="pill">Part {sector.part}</span><span className={`pill ${skillClass}`}>{sector.skill}</span></div>
          <h1 className="d d-lg" id="sector-heading">{sector.name}</h1>
          <div className="hstack sector-host">
            <canvas data-person={sector.host} className="pbg" aria-hidden="true" />
            <p><b>Part {sector.part} · {sector.focus}.</b> Clear every gig here to install the <b className="gold">{sector.chip}</b> chip.</p>
          </div>
        </div>
      </div>
      <div className="sector-layout">
        <div className="card sector-gigs">
          {state.status === "loading" && <StatusBanner kind="info">Loading gigs…</StatusBanner>}
          {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner>}
          {ready && ready.lessons.length === 0 && <p className="mute">No gigs are published for Part {sector.part} yet.</p>}
          {ready && ready.lessons.length > 0 && (
            <ol className="timeline" aria-label={`${sector.name} gigs`}>
              {ready.lessons.map((lesson, index) => (
                <GigStep key={lesson.id} index={index} lesson={lesson} progress={byLesson.get(lesson.id)} />
              ))}
            </ol>
          )}
        </div>
        <aside className="vstack sector-side">
          <div className="card">
            <h2 className="hud-h">Sector progress</h2>
            <div className="hstack sm"><span>Gigs cleared</span><span className="spacer" /><span className="mute">{completed} / {ready?.lessons.length ?? 0}</span></div>
            <div className="meter green mt-1 mb-2"><i style={{ width: ready?.lessons.length ? `${(completed / ready.lessons.length) * 100}%` : "0%" }} /></div>
            <div className="hstack sm"><span>Part {sector.part} accuracy</span><span className="spacer" /><span className="mute">{partProgress?.accuracy == null ? "no data yet" : `${partProgress.accuracy}% · ${partProgress.correctCount}/${partProgress.totalCount}`}</span></div>
            <div className={`meter ${sector.skill === "listening" ? "cyan" : "purple"} mt-1`}><i style={{ width: `${partProgress?.accuracy ?? 0}%` }} /></div>
          </div>
          <div className="card">
            <h2 className="hud-h">Cyberware chip</h2>
            <div className="hstack">
              <span className={partProgress?.accuracy == null ? "locked-badge" : ""}><canvas data-art={sector.chipArt} aria-hidden="true" /></span>
              <div><b>{sector.chip}</b><p className="sm mute">{partProgress?.accuracy == null ? "Not installed · finish a gig here" : "Installed · tuned by your graded answers"}</p></div>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
