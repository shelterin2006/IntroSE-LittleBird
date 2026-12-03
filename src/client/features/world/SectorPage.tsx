import { useEffect, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { describeError, request } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listLessons, listPracticeSets, resolveTrainingZone, startPracticeSet } from "../lessons/lesson-api";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress, type LessonProgress } from "./progress-api";
import { TILE, sectorForPart } from "./sectors";

type SectorLesson = { id: string; title: string; description?: string; placementId?: string; teachingOnly?: boolean; locationId?: string };
type Activity = { lessonId: string; placementId: string; title: string; kind: "teaching" | "question" };

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; key: string; locationId: string | null; lessons: SectorLesson[]; progress: LearnerProgress };

function GigStep({ index, lesson, progress, starting, onStart }: {
  index: number;
  lesson: SectorLesson;
  progress?: LessonProgress;
  starting: boolean;
  onStart: (lesson: SectorLesson) => void;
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
        {!active && (lesson.locationId && lesson.placementId
          ? <button type="button" className={`cb sm${done ? "" : " gold"}`} disabled={starting} onClick={() => onStart(lesson)}>{done ? "Replay" : "Start"}</button>
          : <Link className={`cb sm${done ? "" : " gold"}`} to={lessonURL}>{lesson.teachingOnly ? "Read" : done ? "Replay" : "Prepare"}</Link>)}
      </span>
    </li>
  );
}

export function SectorPage() {
  usePrototypeArt();
  const navigate = useNavigate();
  const part = Number(useParams().part);
  const sector = sectorForPart(part);
  const [params] = useSearchParams();
  const linkedLocation = params.get("locationId");
  const requestKey = `${part}:${linkedLocation ?? ""}`;
  const [state, setState] = useState<State>({ status: "loading" });
  const [loadVersion, setLoadVersion] = useState(0);
  const [starting, setStarting] = useState(false);
  const [startError, setStartError] = useState("");

  useEffect(() => {
    if (!sector) return;
    let current = true;
    setState({ status: "loading" });
    async function load() {
      try {
        const locationId = linkedLocation ?? (await resolveTrainingZone("night-city", part)).data.locationId;
        const [lessons, placed, progress] = await Promise.all([
          locationId ? listPracticeSets(locationId) : listLessons(1, 100, part),
          request<Activity[]>("GET", `/world/sectors/${part}/activities`),
          readProgress(),
        ]);
        if (current) {
          const activities: SectorLesson[] = placed.data.map((item) => ({
            id: item.lessonId, title: item.title, placementId: item.placementId, teachingOnly: item.kind === "teaching",
          }));
          const practice = lessons.data.filter((lesson) => lesson.toeicPart === part).map((lesson) =>
            locationId && "placementId" in lesson ? { ...lesson, locationId } : lesson);
          const placedIDs = new Set(activities.map((item) => item.id));
          setState({ status: "ready", key: requestKey, locationId, lessons: [...activities, ...practice.filter((item) => !placedIDs.has(item.id))], progress });
        }
      } catch (error) {
        if (current) setState({ status: "error", message: describeError(error) });
      }
    }
    void load();
    return () => { current = false; };
  }, [sector, part, linkedLocation, requestKey, loadVersion]);

  async function start(lesson: SectorLesson) {
    if (!lesson.locationId || !lesson.placementId) return;
    setStarting(true);
    setStartError("");
    try {
      const attempt = (await startPracticeSet(lesson.locationId, lesson.placementId)).data;
      navigate(`/learn/attempts/${attempt.id}`);
    } catch (error) {
      setStartError(describeError(error));
      setStarting(false);
    }
  }

  if (!sector) {
    return <StatusBanner kind="error">This sector does not exist. <Link to="/learn/map">Back to the map</Link></StatusBanner>;
  }
  const ready = state.status === "ready" && state.key === requestKey ? state : null;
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
          {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => setLoadVersion((version) => version + 1)}>Retry</button></StatusBanner>}
          {startError && <StatusBanner kind="error">{startError}</StatusBanner>}
          {ready && ready.lessons.length === 0 && <p className="mute">{ready.locationId
            ? "No practice sets are available at your level in this zone."
            : `No gigs are published for Part ${sector.part} yet.`}</p>}
          {ready && ready.lessons.length > 0 && (
            <ol className="timeline" aria-label={`${sector.name} gigs`}>
              {ready.lessons.map((lesson, index) => (
                <GigStep key={lesson.id} index={index} lesson={lesson} progress={byLesson.get(lesson.id)} starting={starting} onStart={(item) => void start(item)} />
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
