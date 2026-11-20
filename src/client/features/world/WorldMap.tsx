import { useCallback, useEffect, useState, type CSSProperties } from "react";
import { Link } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { listLessons } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress } from "./progress-api";
import { MAP_HEIGHT, MAP_WIDTH, NEXUS_TOWER, SECTORS, TILE, sectorForPart, sectorPath, type Sector } from "./sectors";

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; lessons: LessonSummary[]; progress: LearnerProgress };

interface SectorStatus {
  total: number;
  completed: number;
}

export function sectorStatuses(lessons: LessonSummary[], progress: LearnerProgress): Map<number, SectorStatus> {
  const submitted = new Set(progress.lessons.filter((item) => item.submittedCount > 0).map((item) => item.lessonId));
  const statuses = new Map<number, SectorStatus>(SECTORS.map((sector) => [sector.part, { total: 0, completed: 0 }]));
  for (const lesson of lessons) {
    const status = statuses.get(lesson.toeicPart);
    if (!status) continue;
    status.total += 1;
    if (submitted.has(lesson.id)) status.completed += 1;
  }
  return statuses;
}

/** The gig to show in the HUD: an unfinished attempt first, otherwise the first gig never submitted. */
export function currentGig(lessons: LessonSummary[], progress: LearnerProgress):
  { lesson: LessonSummary; attemptId: string | null } | null {
  const byId = new Map(lessons.map((lesson) => [lesson.id, lesson]));
  for (const item of progress.lessons) {
    const lesson = byId.get(item.lessonId);
    if (lesson && item.activeAttemptId) return { lesson, attemptId: item.activeAttemptId };
  }
  const submitted = new Set(progress.lessons.filter((item) => item.submittedCount > 0).map((item) => item.lessonId));
  const next = [...lessons].sort((a, b) => a.toeicPart - b.toeicPart).find((lesson) => !submitted.has(lesson.id));
  return next ? { lesson: next, attemptId: null } : null;
}

function tagStyle(x: number, y: number, w: number, neon: string): CSSProperties {
  return { left: (x + w / 2) * TILE, top: y * TILE + 4, ["--neon" as string]: neon };
}

function SectorTag({ sector, status, current }: { sector: Sector; status: SectorStatus; current: boolean }) {
  const done = status.total > 0 && status.completed === status.total;
  const label = `${sector.name}, Part ${sector.part} ${sector.focus}: ${status.total === 0 ? "no gigs yet" : `${status.completed} of ${status.total} gigs completed`}`;
  return (
    <>
      {current && <canvas className="marker" data-art="marker" aria-hidden="true" style={{ left: (sector.x + sector.w / 2) * TILE, top: sector.y * TILE - 40 }} />}
      <Link className={`zone-tag sector-link${status.total === 0 ? " is-empty" : ""}`} to={sectorPath(sector.part)} aria-label={label} style={tagStyle(sector.x, sector.y, sector.w, sector.neon)}>
        <span className="sector-tag">
          {sector.name}
          <span className="chip lv">P{sector.part}</span>
          {done && <span className="chip done">DONE</span>}
          {!done && status.total > 0 && <span className="chip count">{status.completed}/{status.total}</span>}
          {status.total === 0 && <span className="chip off">NO GIGS</span>}
        </span>
      </Link>
    </>
  );
}

export function WorldMap() {
  usePrototypeArt();
  const [state, setState] = useState<State>({ status: "loading" });
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      const [lessons, progress] = await Promise.all([listLessons(1, 100), readProgress()]);
      setState({ status: "ready", lessons: lessons.data, progress });
    } catch (error) {
      setState({ status: "error", message: describeError(error) });
    }
  }, []);
  useEffect(() => void load(), [load]);

  const ready = state.status === "ready" ? state : null;
  const statuses = ready ? sectorStatuses(ready.lessons, ready.progress) : null;
  const gig = ready ? currentGig(ready.lessons, ready.progress) : null;
  const gigSector = gig ? sectorForPart(gig.lesson.toeicPart) : undefined;
  const assessed = ready ? ready.progress.parts.filter((part) => part.accuracy !== null) : [];
  const weakest = [...assessed].sort((a, b) => (a.accuracy ?? 0) - (b.accuracy ?? 0))[0];
  const weakestSector = weakest ? sectorForPart(weakest.toeicPart) : undefined;
  const totalGigs = ready?.lessons.length ?? 0;
  const completedGigs = statuses ? [...statuses.values()].reduce((sum, item) => sum + item.completed, 0) : 0;

  return (
    <section className="world-map" aria-labelledby="world-map-heading">
      <h1 className="visually-hidden" id="world-map-heading">Night City training map</h1>
      <div className="world-map-viewport">
        <div className="world-map-world" style={{ width: MAP_WIDTH, height: MAP_HEIGHT }}>
          <canvas data-world="map" aria-hidden="true" />
          <Link className="zone-tag sector-link" to="/learn/diagnosis" aria-label="NEXUS Tower, diagnostic scan" style={tagStyle(NEXUS_TOWER.x, NEXUS_TOWER.y, NEXUS_TOWER.w, NEXUS_TOWER.neon)}>
            <span className="sector-tag">{NEXUS_TOWER.name}<span className="chip lv">SCAN</span></span>
          </Link>
          {statuses && SECTORS.map((sector) => (
            <SectorTag key={sector.part} sector={sector} status={statuses.get(sector.part)!} current={gigSector?.part === sector.part} />
          ))}
        </div>
      </div>
      <aside className="world-map-hud" aria-label="Mission status">
        {state.status === "loading" && <StatusBanner kind="info">Scanning Night City…</StatusBanner>}
        {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner>}
        {ready && (
          <>
            <div className="card">
              {gig && gigSector ? (
                <>
                  <div className="hstack"><span className="xs gold">{gig.attemptId ? "Current gig" : "Next gig"}</span><span className="spacer" /><span className={`pill ${gigSector.skill === "listening" ? "listen" : "read"}`}>Part {gigSector.part}</span></div>
                  <h2 className="d d-md hud-title">{gig.lesson.title}</h2>
                  <p className="sm mute">{gigSector.name} · {gigSector.focus}</p>
                  {gig.attemptId
                    ? <Link className="cb gold wide mt-2" to={`/learn/attempts/${gig.attemptId}`}>Continue</Link>
                    : <Link className="cb gold wide mt-2" to={sectorPath(gigSector.part)}>Go to {gigSector.name}</Link>}
                </>
              ) : (
                <>
                  <span className="xs gold">Gig board</span>
                  <h2 className="d d-md hud-title">{totalGigs === 0 ? "No gigs published" : "Every gig cleared"}</h2>
                  <p className="sm mute">{totalGigs === 0 ? "Ask a content operator to publish lessons." : "Replay any sector to raise your accuracy."}</p>
                </>
              )}
            </div>
            <div className="card">
              <h2 className="hud-h"><canvas data-person="rook" className="pbg" aria-hidden="true" />Rook's report</h2>
              <div className="hstack sm"><span>Gigs cleared</span><span className="spacer" /><b>{completedGigs}</b><span className="mute">/ {totalGigs}</span></div>
              <div className="meter green mt-1 mb-2"><i style={{ width: totalGigs ? `${(completedGigs / totalGigs) * 100}%` : "0%" }} /></div>
              <p className="sm">
                {weakest && weakestSector
                  ? <>Weakest part so far: <b>Part {weakest.toeicPart}</b> ({weakest.accuracy}% over {weakest.totalCount} answers). Train in <Link to={sectorPath(weakestSector.part)}>{weakestSector.name}</Link>.</>
                  : "Finish a gig and I will tell you where to train next."}
              </p>
            </div>
            <div className="card">
              <div className="hstack"><canvas data-art="tower" data-scale="3" aria-hidden="true" /><div><h2 className="d d-sm">NEXUS Tower</h2><p className="sm mute">Diagnostic scan and placement</p></div></div>
              <Link className="cb wide mt-2" to="/learn/diagnosis">Open NEXUS Scan</Link>
            </div>
          </>
        )}
      </aside>
    </section>
  );
}
