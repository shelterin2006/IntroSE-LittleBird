import { useEffect, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { describeError, request } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listPracticeSets, resolveTrainingZone, startPracticeSet } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress, type LessonProgress } from "./progress-api";
import { readWorldState } from "./world-api";
import { TILE, sectorForPart } from "./sectors";

type SectorLesson = Partial<LessonSummary> & { id: string; title: string; placementId?: string; teachingOnly?: boolean };
type Activity = { lessonId: string; placementId: string; title: string; kind: "teaching" | "question" };

type State =
  | { status: "loading" }
  | { status: "unavailable" }
  | { status: "error"; message: string }
  | { status: "ready"; key: string; locationId: string | null; lessons: SectorLesson[]; progress: LearnerProgress };

function GigStep({ index, lesson, progress, starting, onStart }: {
  index: number;
  lesson: SectorLesson;
  progress?: LessonProgress;
  starting: boolean;
  onStart: (lessonId: string) => void;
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
        {!active && (lesson.teachingOnly
          ? <Link className="cb sm gold" to={lessonURL}>Read</Link>
          : <button className={`cb sm${done ? "" : " gold"}`} type="button" disabled={starting} onClick={() => onStart(lesson.id)}>{done ? "Replay" : "Start"}</button>)}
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
        const world = await readWorldState();
        const nightCity = world.maps.find((map) => map.id === "night-city");
        if (!nightCity?.unlocked || !nightCity.zones?.some((zone) => zone.toeicPart === part)) {
          if (current) setState({ status: "unavailable" });
          return;
        }
        const locationId = linkedLocation ?? (await resolveTrainingZone("night-city", part)).data.locationId;
        if (!locationId) {
          if (current) setState({ status: "unavailable" });
          return;
        }
        const [lessons, progress, activities] = await Promise.all([
          listPracticeSets(locationId),
          readProgress(),
          request<Activity[]>("GET", `/world/sectors/${part}/activities`).catch(() => ({ data: [] as Activity[] })),
        ]);
        if (current) {
          const practice = lessons.data.filter((lesson) => lesson.toeicPart === part);
          const teaching = activities.data.filter((item) => item.kind === "teaching" && !practice.some((lesson) => lesson.id === item.lessonId))
            .map((item) => ({ id: item.lessonId, title: item.title, placementId: item.placementId, teachingOnly: true }));
          setState({ status: "ready", key: requestKey, locationId, lessons: [...teaching, ...practice], progress });
        }
      } catch (error) {
        if (current) setState({ status: "error", message: describeError(error) });
      }
    }
    void load();
    return () => { current = false; };
  }, [sector, part, linkedLocation, requestKey, loadVersion]);

  async function start(lessonId: string) {
    const lesson = ready?.lessons.find((item) => item.id === lessonId);
    if (!ready || !lesson || !ready.locationId || !lesson.placementId) return;
    setStarting(true);
    setStartError("");
    try {
      const attempt = (await startPracticeSet(ready.locationId, lesson.placementId)).data;
      navigate(`/learn/attempts/${attempt.id}`);
    } catch (error) {
      setStartError(describeError(error));
      setStarting(false);
    }
  }

  if (!sector) {
    return <StatusBanner kind="error">This sector does not exist. <Link to="/learn/map">Back to the map</Link></StatusBanner>;
  }
  if (state.status === "unavailable") {
    return <StatusBanner kind="error">This sector is not available. <Link to="/learn/map">Back to the map</Link></StatusBanner>;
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
            <p><b>Part {sector.part} · {sector.focus}.</b> {ready?.lessons.length ? <>Clear every gig here to install the <b className="gold">{sector.chip}</b> chip.</> : "Explore this open sector."}</p>
          </div>
        </div>
      </div>
      {startError && <StatusBanner kind="error">{startError}</StatusBanner>}
      <div className="sector-layout">
        <div className="card sector-gigs">
          {state.status === "loading" && <StatusBanner kind="info">Loading gigs…</StatusBanner>}
          {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => setLoadVersion((version) => version + 1)}>Retry</button></StatusBanner>}
          {ready && ready.lessons.length === 0 && <div>
            <p className="mute">{sector.name} is open. No practice sets are available here right now.</p>
            <Link className="cb" to="/learn/map" aria-label="Back to sectors">Back to sectors</Link>
          </div>}
          {ready && ready.lessons.length > 0 && (
            <ol className="timeline" aria-label={`${sector.name} gigs`}>
              {ready.lessons.map((lesson, index) => (
                <GigStep key={lesson.id} index={index} lesson={lesson} progress={byLesson.get(lesson.id)} starting={starting} onStart={(id) => void start(id)} />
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
              <div><b>{sector.chip}</b><p className="sm mute">{partProgress?.accuracy == null ? ready?.lessons.length === 0 ? "Not installed · no gigs available yet" : "Not installed · finish a gig here" : "Installed · tuned by your graded answers"}</p></div>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
