import { useEffect, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { describeError, request } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listPracticeSets, startPracticeSet } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress, type LessonProgress } from "./progress-api";
import { readWorldState, type WorldZone } from "./world-api";
import { TILE, sectorForPart } from "./sectors";

type SectorLesson = Pick<LessonSummary, "id" | "title"> & Partial<Pick<LessonSummary, "description">> & {
  placementId: string;
  kind: "teaching" | "question" | "practice";
};
type Activity = { lessonId: string; placementId: string; title: string; kind: "teaching" | "question" };

type Activities =
  | { status: "loading" }
  | { status: "ready"; items: Activity[] }
  | { status: "error"; message: string };

type State =
  | { status: "loading" }
  | { status: "unavailable" }
  | { status: "error"; message: string }
  | { status: "ready"; key: string; locationId: string; zones: WorldZone[]; practice: SectorLesson[]; progress: LearnerProgress; activities: Activities };

function GigStep({ index, lesson, progress, starting, onStart }: {
  index: number;
  lesson: SectorLesson;
  progress?: LessonProgress;
  starting: boolean;
  onStart: (placementId: string) => void;
}) {
  const lessonURL = `/learn/lessons/${encodeURIComponent(lesson.id)}?${new URLSearchParams({ placementId: lesson.placementId })}`;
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
        {!active && (lesson.kind === "practice"
          ? <button className={`cb sm${done ? "" : " gold"}`} type="button" disabled={starting} onClick={() => onStart(lesson.placementId)}>{done ? "Replay" : "Start"}</button>
          : <Link className={`cb sm${done ? "" : " gold"}`} to={lessonURL}>{lesson.kind === "teaching" ? "Read" : done ? "Replay" : "Prepare"}</Link>)}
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
  const [activitiesVersion, setActivitiesVersion] = useState(0);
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
        const zones = nightCity?.unlocked ? (nightCity.zones ?? []).filter((zone) => zone.toeicPart === part) : [];
        const selected = linkedLocation === null ? zones[0] : zones.find((zone) => zone.locationId === linkedLocation);
        const locationId = selected?.locationId;
        if (!locationId) {
          if (current) setState({ status: "unavailable" });
          return;
        }
        const [lessons, progress] = await Promise.all([listPracticeSets(locationId), readProgress()]);
        if (current) {
          const practice: SectorLesson[] = lessons.data
            .filter((lesson) => lesson.toeicPart === part)
            .map((lesson) => ({ ...lesson, kind: "practice" }));
          setState({ status: "ready", key: requestKey, locationId, zones, practice, progress, activities: { status: "loading" } });
        }
      } catch (error) {
        if (current) setState({ status: "error", message: describeError(error) });
      }
    }
    void load();
    return () => { current = false; };
  }, [sector, part, linkedLocation, requestKey, loadVersion]);

  const ready = state.status === "ready" && state.key === requestKey ? state : null;
  const readyKey = ready?.key;
  const locationId = ready?.locationId;
  useEffect(() => {
    if (readyKey === undefined || locationId === undefined) return;
    let current = true;
    function updateActivities(activities: Activities) {
      if (current) {
        setState((value) => value.status === "ready" && value.key === readyKey ? { ...value, activities } : value);
      }
    }
    updateActivities({ status: "loading" });
    const query = new URLSearchParams({ locationId });
    void request<Activity[]>("GET", `/world/sectors/${part}/activities?${query}`).then(
      ({ data }) => updateActivities({ status: "ready", items: data }),
      (error) => updateActivities({ status: "error", message: describeError(error) }),
    );
    return () => { current = false; };
  }, [readyKey, locationId, part, activitiesVersion]);

  async function start(placementId: string) {
    if (!ready) return;
    setStarting(true);
    setStartError("");
    try {
      const attempt = (await startPracticeSet(ready.locationId, placementId)).data;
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
  const activities = ready?.activities;
  const practice = ready?.practice ?? [];
  const practiceIds = new Set(practice.map((lesson) => lesson.id));
  const placed: SectorLesson[] = activities?.status === "ready"
    ? activities.items.filter((item) => !practiceIds.has(item.lessonId)).map((item) => ({
        id: item.lessonId, title: item.title, placementId: item.placementId, kind: item.kind,
      }))
    : [];
  const lessons = [...placed, ...practice];
  const empty = activities?.status === "ready" && lessons.length === 0;
  const byLesson = new Map(ready?.progress.lessons.map((item) => [item.lessonId, item]));
  const completed = lessons.filter((lesson) => (byLesson.get(lesson.id)?.submittedCount ?? 0) > 0).length;
  const checkingActivities = state.status === "loading" || activities?.status === "loading";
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
            <p><b>Part {sector.part} · {sector.focus}.</b> {lessons.length ? <>Clear every gig here to install the <b className="gold">{sector.chip}</b> chip.</> : "Explore this open sector."}</p>
          </div>
        </div>
      </div>
      {startError && <StatusBanner kind="error">{startError}</StatusBanner>}
      <div className="sector-layout">
        <div className="card sector-gigs">
          {ready && ready.zones.length > 1 && (
            <nav className="sector-zone-links" aria-label="Training zones">
              {ready.zones.map((zone) => (
                <Link key={zone.locationId} className="cb sm" aria-current={zone.locationId === ready.locationId ? "page" : undefined}
                  to={`/learn/sectors/${part}?${new URLSearchParams({ locationId: zone.locationId })}`}>{zone.name}</Link>
              ))}
            </nav>
          )}
          {state.status === "loading" && <StatusBanner kind="info">Loading gigs…</StatusBanner>}
          {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => setLoadVersion((version) => version + 1)}>Retry</button></StatusBanner>}
          {activities?.status === "loading" && <StatusBanner kind="info">Loading training activities…</StatusBanner>}
          {activities?.status === "error" && <StatusBanner kind="error">{activities.message} <button className="btn btn-small" onClick={() => setActivitiesVersion((version) => version + 1)}>Retry</button></StatusBanner>}
          {empty && <div>
            <p className="mute">{sector.name} is open. No practice sets are available here right now.</p>
            <Link className="cb" to="/learn/map" aria-label="Back to sectors">Back to sectors</Link>
          </div>}
          {lessons.length > 0 && (
            <ol className="timeline" aria-label={`${sector.name} gigs`}>
              {lessons.map((lesson, index) => (
                <GigStep key={lesson.id} index={index} lesson={lesson} progress={byLesson.get(lesson.id)} starting={starting} onStart={(placementId) => void start(placementId)} />
              ))}
            </ol>
          )}
        </div>
        <aside className="vstack sector-side">
          <div className="card">
            <h2 className="hud-h">Sector progress</h2>
            <div className="hstack sm">
              <span>Gigs cleared</span><span className="spacer" />
              <span className="mute">{activities?.status === "ready" ? `${completed} / ${lessons.length}` : checkingActivities ? "Checking…" : "Unavailable"}</span>
            </div>
            {activities?.status === "ready" && (
              <div className="meter green mt-1 mb-2"><i style={{ width: lessons.length ? `${(completed / lessons.length) * 100}%` : "0%" }} /></div>
            )}
            <div className="hstack sm"><span>Part {sector.part} accuracy</span><span className="spacer" /><span className="mute">{partProgress?.accuracy == null ? "no data yet" : `${partProgress.accuracy}% · ${partProgress.correctCount}/${partProgress.totalCount}`}</span></div>
            <div className={`meter ${sector.skill === "listening" ? "cyan" : "purple"} mt-1`}><i style={{ width: `${partProgress?.accuracy ?? 0}%` }} /></div>
          </div>
          <div className="card">
            <h2 className="hud-h">Cyberware chip</h2>
            <div className="hstack">
              <span className={partProgress?.accuracy == null ? "locked-badge" : ""}><canvas data-art={sector.chipArt} aria-hidden="true" /></span>
              <div><b>{sector.chip}</b><p className="sm mute">{partProgress?.accuracy == null ? empty ? "Not installed · no gigs available yet" : "Not installed · finish a gig here" : "Installed · tuned by your graded answers"}</p></div>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
