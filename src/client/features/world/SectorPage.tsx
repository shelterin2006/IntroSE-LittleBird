import { useEffect, useState } from "react";
import { Link, useParams, useSearchParams } from "react-router";
import { describeError, request } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listPracticeSets, practiceStudyPath } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress, type LessonProgress } from "./progress-api";
import { readWorldState, type WorldZone } from "./world-api";
import { TILE, sectorForPart, sectorPath } from "./sectors";

type SectorLesson = Pick<LessonSummary, "id" | "title"> & Partial<Pick<LessonSummary, "description">> & {
  placementId: string;
  kind: "teaching" | "question" | "practice";
};
type Activity = { lessonId: string; placementId?: string; title: string; kind: "teaching" | "question" };

type Catalog<T> =
  | { status: "loading" }
  | { status: "ready"; items: T[] }
  | { status: "error"; message: string };

type State =
  | { status: "loading" }
  | { status: "unavailable" }
  | { status: "error"; message: string }
  | { status: "ready"; key: string; locationId: string; zones: WorldZone[]; practice: Catalog<SectorLesson>; progress: LearnerProgress; activities: Catalog<Activity> };

function GigStep({ index, lesson, progress, locationId }: {
  index: number;
  lesson: SectorLesson;
  progress?: LessonProgress;
  locationId: string;
}) {
  const lessonURL = lesson.kind === "practice"
    ? practiceStudyPath(locationId, lesson.placementId)
    : `/learn/lessons/${encodeURIComponent(lesson.id)}?${new URLSearchParams({ placementId: lesson.placementId })}`;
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
        {!active && (
          <Link className={`cb sm${done ? "" : " gold"}`} to={lessonURL}>
            {lesson.kind === "teaching" ? "Read" : done ? "Replay" : lesson.kind === "practice" ? "Start" : "Prepare"}
          </Link>
        )}
      </span>
    </li>
  );
}

export function SectorPage() {
  usePrototypeArt();
  const part = Number(useParams().part);
  const sector = sectorForPart(part);
  const [params] = useSearchParams();
  const linkedLocation = params.get("locationId");
  const requestKey = `${part}:${linkedLocation ?? ""}`;
  const [state, setState] = useState<State>({ status: "loading" });
  const [loadVersion, setLoadVersion] = useState(0);
  const [activitiesVersion, setActivitiesVersion] = useState(0);
  const [practiceVersion, setPracticeVersion] = useState(0);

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
        const progress = await readProgress();
        if (current) {
          setState({
            status: "ready", key: requestKey, locationId, zones, progress,
            practice: { status: "loading" }, activities: { status: "loading" },
          });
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
    function updateActivities(activities: Catalog<Activity>) {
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

  useEffect(() => {
    if (readyKey === undefined || locationId === undefined) return;
    let current = true;
    function updatePractice(practice: Catalog<SectorLesson>) {
      if (current) {
        setState((value) => value.status === "ready" && value.key === readyKey ? { ...value, practice } : value);
      }
    }
    updatePractice({ status: "loading" });
    void listPracticeSets(locationId).then(
      ({ data }) => updatePractice({ status: "ready", items: data
        .filter((lesson) => lesson.toeicPart === part)
        .map((lesson) => ({ ...lesson, kind: "practice" })) }),
      (error) => updatePractice({ status: "error", message: describeError(error) }),
    );
    return () => { current = false; };
  }, [readyKey, locationId, part, practiceVersion]);

  if (!sector) {
    return <StatusBanner kind="error">This sector does not exist. <Link to="/learn/map">Back to the map</Link></StatusBanner>;
  }
  if (state.status === "unavailable") {
    return <StatusBanner kind="error">This sector is not available. <Link to="/learn/map">Back to the map</Link></StatusBanner>;
  }
  const zoneName = ready && ready.zones.length > 1
    ? ready.zones.find((zone) => zone.locationId === ready.locationId)?.name ?? sector.name
    : sector.name;
  const activities = ready?.activities;
  const practiceCatalog = ready?.practice;
  const practice = practiceCatalog?.status === "ready" ? practiceCatalog.items : [];
  const practiceIds = new Set(practice.map((lesson) => lesson.id));
  const activityItems = activities?.status === "ready" ? activities.items : [];
  const placed: SectorLesson[] = activityItems.flatMap(({ lessonId, title, placementId, kind }) =>
    placementId && !practiceIds.has(lessonId) ? [{ id: lessonId, title, placementId, kind }] : []);
  const unplaced = activityItems.filter((item) => !item.placementId);
  const lessons = [...placed, ...practice];
  const catalogsLoaded = activities?.status === "ready" && practiceCatalog?.status === "ready";
  const empty = catalogsLoaded && lessons.length === 0;
  const byLesson = new Map(ready?.progress.lessons.map((item) => [item.lessonId, item]));
  const completed = lessons.filter((lesson) => (byLesson.get(lesson.id)?.submittedCount ?? 0) > 0).length;
  const checkingCatalogs = state.status === "loading" || activities?.status === "loading" || practiceCatalog?.status === "loading";
  const partProgress = ready?.progress.parts.find((item) => item.toeicPart === sector.part);
  const chipInstalled = partProgress?.chipInstalled ?? (partProgress?.accuracy != null);
  const skillClass = sector.skill === "listening" ? "listen" : "read";

  return (
    <section className="sector-page" aria-labelledby="sector-heading">
      <div className="crop sector-banner">
        <canvas data-world="map" aria-hidden="true" style={{ left: -Math.max(0, (sector.x + sector.w / 2) * TILE - 820), top: -(sector.y * TILE - 60) }} />
        <div className="banner-shade" />
        <div className="sector-banner-copy">
          <div className="hstack"><Link className="pill sector-map-link" to="/learn/map">← Map</Link><span className="pill">Part {sector.part}</span><span className={`pill ${skillClass}`}>{sector.skill}</span></div>
          <h1 className="d d-lg" id="sector-heading">{zoneName}</h1>
          <div className="hstack sector-host">
            <canvas data-person={sector.host} className="pbg" aria-hidden="true" />
            <p><b>Part {sector.part} · {sector.focus}.</b> {lessons.length ? <>Clear every gig here to install the <b className="gold">{sector.chip}</b> chip.</> : "Explore this open sector."}</p>
          </div>
        </div>
      </div>
      <div className="sector-layout">
        <div className="card sector-gigs">
          {ready && ready.zones.length > 1 && (
            <nav className="sector-zone-links" aria-label="Training zones">
              {ready.zones.map((zone) => (
                <Link key={zone.locationId} className="cb sm" aria-current={zone.locationId === ready.locationId ? "page" : undefined}
                  to={sectorPath(part, zone.locationId)}>{zone.name}</Link>
              ))}
            </nav>
          )}
          {state.status === "loading" && <StatusBanner kind="info">Loading gigs…</StatusBanner>}
          {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => setLoadVersion((version) => version + 1)}>Retry</button></StatusBanner>}
          {activities?.status === "loading" && <StatusBanner kind="info">Loading training activities…</StatusBanner>}
          {activities?.status === "error" && <StatusBanner kind="error">{activities.message} <button className="btn btn-small" onClick={() => setActivitiesVersion((version) => version + 1)}>Retry</button></StatusBanner>}
          {practiceCatalog?.status === "loading" && <StatusBanner kind="info">Loading practice sets…</StatusBanner>}
          {practiceCatalog?.status === "error" && <StatusBanner kind="error">{practiceCatalog.message} <button className="btn btn-small" onClick={() => setPracticeVersion((version) => version + 1)}>Retry practice</button></StatusBanner>}
          {ready && lessons.length > 0 && (
            <ol className="timeline" aria-label={`${zoneName} gigs`}>
              {lessons.map((lesson, index) => (
                <GigStep key={lesson.id} index={index} lesson={lesson} progress={byLesson.get(lesson.id)} locationId={ready.locationId} />
              ))}
            </ol>
          )}
          {unplaced.length > 0 && (
            <section className="sector-other-lessons" aria-labelledby="other-part-lessons">
              <div className="sector-library-head">
                <h2 className="hud-h" id="other-part-lessons">Part {part} Study Guides &amp; Lessons</h2>
                <p className="sm mute">Read the teaching notes and TOEIC tips first, then sharpen your skills with practice lessons.</p>
              </div>
              <ul className="sector-lesson-list">
                {unplaced.map((lesson) => {
                  const isTeaching = lesson.kind === "teaching";
                  const href = `/learn/lessons/${encodeURIComponent(lesson.lessonId)}`;
                  return (
                    <li key={lesson.lessonId} className={`sector-lesson-card${isTeaching ? " is-teaching" : ""}`}>
                      <div className="sector-lesson-meta">
                        <span className={`pill ${isTeaching ? "listen" : "read"}`}>
                          {isTeaching ? "Teaching & Tips" : "Practice Lesson"}
                        </span>
                        <Link className="sector-lesson-title" to={href}>{lesson.title}</Link>
                        <p className="sm mute">
                          {isTeaching
                            ? `Strategy guide & TOEIC Part ${part} tips — study at your own pace.`
                            : `Interactive TOEIC Part ${part} practice with detailed explanations after submission.`}
                        </p>
                      </div>
                      <Link className={`cb sm${isTeaching ? "" : " gold"}`} to={href}>
                        {isTeaching ? "Read Guide" : "Start Practice"}
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </section>
          )}
          {empty && unplaced.length === 0 && <div className="sector-empty">
            <p className="mute">{zoneName} is open. No practice sets are available here right now.</p>
            <Link className="cb" to="/learn/map" aria-label="Back to sectors">Back to sectors</Link>
          </div>}
        </div>
        <aside className="vstack sector-side">
          <div className="card">
            <h2 className="hud-h">Sector progress</h2>
            <div className="hstack sm">
              <span>Gigs cleared</span><span className="spacer" />
              <span className="mute">{catalogsLoaded ? `${completed} / ${lessons.length}` : checkingCatalogs ? "Checking…" : "Unavailable"}</span>
            </div>
            {catalogsLoaded && (
              <div className="meter green mt-1 mb-2"><i style={{ width: lessons.length ? `${(completed / lessons.length) * 100}%` : "0%" }} /></div>
            )}
            <div className="hstack sm"><span>Part {sector.part} accuracy</span><span className="spacer" /><span className="mute">{partProgress?.accuracy == null ? "no data yet" : `${partProgress.accuracy}% · ${partProgress.correctCount}/${partProgress.totalCount}`}</span></div>
            <div className={`meter ${sector.skill === "listening" ? "cyan" : "purple"} mt-1`}><i style={{ width: `${partProgress?.accuracy ?? 0}%` }} /></div>
          </div>
          <div className="card">
            <h2 className="hud-h">Cyberware chip</h2>
            <div className="hstack">
              <span className={!chipInstalled ? "locked-badge" : ""}><canvas data-art={sector.chipArt} aria-hidden="true" /></span>
              <div><b>{sector.chip}</b><p className="sm mute">{!chipInstalled ? empty ? "Not installed · no gigs available yet" : "Not installed · finish a gig here" : "Installed"}</p></div>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
