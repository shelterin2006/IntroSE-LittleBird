import { useCallback, useEffect, useLayoutEffect, useRef, useState, type CSSProperties } from "react";
import { Link, useNavigate } from "react-router";
import { describeError, type RequestScope } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import { BirdieWidget } from "../birdie/BirdieWidget";
import { listLessons, listPracticeSets } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress } from "./progress-api";
import { readWorldState, type WorldState } from "./world-api";
import { loadNightCity, speak, type NightCityApi, type NightCityWorld, type Talk, type WorldNpc } from "./night-city";
import { MAP_HEIGHT, MAP_WIDTH, NEXUS_TOWER, SECTORS, TILE, sectorForPart, sectorPath, type Sector } from "./sectors";

type ScopedLesson = LessonSummary & { locationId: string };

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; lessons: ScopedLesson[]; standalone: LessonSummary[]; progress: LearnerProgress; world: WorldState;
      gigsError: boolean; gigsLoading: boolean; gigsUnknown: number[] };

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
export function currentGig<T extends LessonSummary>(lessons: T[], progress: LearnerProgress):
  { lesson: T; attemptId: string | null } | null {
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

function SectorTag({ sector, status, current, unknown }: { sector: Sector; status: SectorStatus; current: boolean; unknown: boolean }) {
  const done = status.total > 0 && status.completed === status.total;
  const label = `${sector.name}, Part ${sector.part} ${sector.focus}: ${unknown ? "gig status unavailable" : status.total === 0 ? "no gigs yet" : `${status.completed} of ${status.total} gigs completed`}`;
  return (
    <>
      {current && <canvas className="marker" data-art="marker" aria-hidden="true" style={{ left: (sector.x + sector.w / 2) * TILE, top: sector.y * TILE - 40 }} />}
      <Link className={`zone-tag sector-link${status.total === 0 && !unknown ? " is-empty" : ""}`} to={sectorPath(sector.part)} aria-label={label} style={tagStyle(sector.x, sector.y, sector.w, sector.neon)}>
        <span className="sector-tag">
          {sector.name}
          <span className="chip lv">P{sector.part}</span>
          {done && <span className="chip done">DONE</span>}
          {!done && status.total > 0 && <span className="chip count">{status.completed}/{status.total}</span>}
          {unknown && <span className="chip off">GIGS ?</span>}
          {!unknown && status.total === 0 && <span className="chip off">NO GIGS</span>}
        </span>
      </Link>
    </>
  );
}

interface MapFacts {
  gig: { lesson: ScopedLesson; attemptId: string | null } | null;
  weakestPart: number | null;
}

/** People in the walkable city. They only talk about real gigs and progress. */
function cityPeople(talk: Talk, facts: () => MapFacts, go: (path: string) => void,
  toast: NightCityApi["toast"]): WorldNpc[] {
  const answered = new Set<string>();
  return [
    { key: "grace", name: "Grace Lee", at: [236, 111], async act() {
      const k = await talk("Grace Lee", "grace", ["Welcome to Corpo Plaza. Skyline Corp runs Part 6 here: memos and e-mails with missing words."],
        ["Open Corpo Plaza", "Not now"]);
      if (k === 0) go(sectorPath(6));
    } },
    { key: "rook", name: "Rook", at: [272, 111], async act() {
      const { gig, weakestPart } = facts();
      const weakSector = weakestPart ? sectorForPart(weakestPart) : undefined;
      const k = await talk("Rook", "rook", ["Evening, runner. My board shows every gig the content team has published.", "What do you need?"],
        [gig ? (gig.attemptId ? `Continue "${gig.lesson.title}"` : `Start "${gig.lesson.title}"`) : "What's on the board?", "Where should I train?", "See you later"]);
      if (k === 0) {
        if (!gig) await talk("Rook", "rook", ["Board's empty – every published gig is cleared, or none is published yet."]);
        else go(gig.attemptId ? `/learn/attempts/${gig.attemptId}` : sectorPath(gig.lesson.toeicPart, gig.lesson.locationId));
      }
      if (k === 1) {
        await talk("Rook", "rook", [weakSector
          ? `Your weakest part so far is Part ${weakestPart}. Train at <b>${weakSector.name}</b>.`
          : "Finish a gig first. Then I can tell you which part needs work."]);
      }
    } },
    { key: "p2", name: "Kira", at: [118, 111], async act() {
      if (answered.has("kira")) { await talk("Kira", "p2", ["Platform three, right? Thanks again!"]); return; }
      speak([["Where can I catch the night train?", 1.1]]);
      const k = await talk("Kira", "p2", ["Hey, quick question before my shift…", "<b>\"Where can I catch the night train?\"</b> <span class=\"mute\">(Part 2 · choose the best reply)</span>"],
        ["On platform three, across the avenue.", "Yes, I trained all night.", "At eleven forty-five."]);
      answered.add("kira");
      if (k === 0) { toast("Correct · Part 2 reply"); await talk("Kira", "p2", ["Perfect, thanks! You'd make a great dispatcher."]); }
      else await talk("Birdie", null, ["Not quite. The question starts with <b>WHERE</b>, so the answer must be a <b>place</b>. (B) repeats a similar sound – \"train / trained\" – a classic Part 2 trap."]);
    } },
    { key: "p3", name: "Jax", at: [128, 205], async act() {
      if (answered.has("jax")) { await talk("Jax", "p3", ["This drone flies better than my last one. Thanks to you!"]); return; }
      const k = await talk("Jax", "p3", ["Hold on, I've almost got this old drone working again.", "<b>Which sentence best describes him?</b> <span class=\"mute\">(Part 1 style)</span>"],
        ["He's repairing a machine.", "He's flying over the market.", "He's buying a new drone."]);
      answered.add("jax");
      if (k === 0) toast("Correct · Part 1 description");
      else await talk("Birdie", null, ["Look at what he is doing <b>now</b>: his hands are on the drone and he is fixing it – \"repairing a machine\"."]);
    } },
    { key: "p5", name: "Leo Martins", at: [60, 111], async act() {
      const k = await talk("Leo Martins", "p5", ["G'day! Noodles are <b>on special</b> tonight – half price after ten."], ["What does \"on special\" mean?", "No thanks, mate"]);
      if (k === 0) await talk("Leo Martins", "p5", ["\"On special\" means the price is lower than usual for a short time. You'll see it in TOEIC ads all the time!"]);
    } },
  ];
}

type CityMode = "loading" | "walk" | "static";

export function WorldMap({ enableDevQuests = false }: { enableDevQuests?: boolean } = {}) {
  const { sessionGeneration, isCurrentSession } = useAuth();
  return <WorldMapSession key={sessionGeneration} enableDevQuests={enableDevQuests}
    sessionGeneration={sessionGeneration} isCurrentSession={isCurrentSession} />;
}

function WorldMapSession({ enableDevQuests, sessionGeneration, isCurrentSession }: {
  enableDevQuests: boolean;
  sessionGeneration: number;
  isCurrentSession: (generation: number) => boolean;
}) {
  usePrototypeArt();
  const navigate = useNavigate();
  const [state, setState] = useState<State>({ status: "loading" });
  const [birdieOpen, setBirdieOpen] = useState(false);
  const [sectorsOpen, setSectorsOpen] = useState(true);
  const birdieDialog = useRef<HTMLDialogElement>(null);
  const birdieOpener = useRef<HTMLButtonElement>(null);
  const birdieVisible = useRef(false);
  const worldRef = useRef<NightCityWorld | null>(null);
  const openBirdie = useCallback(() => {
    if (birdieVisible.current) return;
    birdieVisible.current = true;
    worldRef.current?.pause();
    setBirdieOpen(true);
  }, []);
  const closeBirdie = () => {
    if (!birdieVisible.current) return;
    birdieVisible.current = false;
    if (birdieDialog.current?.open) birdieDialog.current.close();
    setBirdieOpen(false);
    if (worldRef.current) worldRef.current.resume();
    else birdieOpener.current?.focus();
  };
  useLayoutEffect(() => {
    if (birdieOpen && !birdieDialog.current?.open) birdieDialog.current?.showModal();
  }, [birdieOpen]);
  const [mode, setMode] = useState<CityMode>("loading");
  const [toasts, setToasts] = useState<{ id: number; text: string; kind?: string }[]>([]);
  const stageRef = useRef<HTMLDivElement>(null);
  const tagLayerRef = useRef<HTMLDivElement>(null);
  const factsRef = useRef<MapFacts>({ gig: null, weakestPart: null });
  const activeRead = useRef<AbortController | null>(null);
  const publishedPartsRef = useRef<Set<number>>(new Set());
  const loadGigs = useCallback(async (world: WorldState, scope: RequestScope) => {
    const zones = world.maps.find((map) => map.id === "night-city")?.zones ?? [];
    setState((current) => current.status === "ready" ? { ...current, gigsLoading: true } : current);
    const results = await Promise.all(zones.filter((zone) => zone.available).map(async (zone) => {
      try {
        const { data } = await listPracticeSets(zone.locationId, scope);
        const lessons = data.filter((lesson) => lesson.toeicPart === zone.toeicPart)
          .map((lesson) => ({ ...lesson, locationId: zone.locationId }));
        return { part: zone.toeicPart, lessons, failed: false };
      } catch {
        return { part: zone.toeicPart, lessons: [] as ScopedLesson[], failed: true };
      }
    }));
    if (!scope.isCurrent()) return;
    const failedParts = new Set(results.filter((result) => result.failed).map((result) => result.part));
    setState((current) => current.status === "ready"
      ? { ...current, lessons: [
          ...current.lessons.filter((lesson) => failedParts.has(lesson.toeicPart)),
          ...results.filter((result) => !failedParts.has(result.part)).flatMap((result) => result.lessons),
        ], gigsError: failedParts.size > 0, gigsLoading: false, gigsUnknown: [...failedParts] }
      : current);
  }, []);
  const beginRead = useCallback((): RequestScope | undefined => {
    if (!isCurrentSession(sessionGeneration)) return;
    activeRead.current?.abort();
    const controller = new AbortController();
    activeRead.current = controller;
    return {
      signal: controller.signal,
      isCurrent: () => activeRead.current === controller && !controller.signal.aborted && isCurrentSession(sessionGeneration),
    };
  }, [isCurrentSession, sessionGeneration]);
  const load = useCallback(async () => {
    const scope = beginRead();
    if (!scope) return;
    setState({ status: "loading" });
    try {
      const [standalone, progress, world] = await Promise.all([listLessons(1, 100, undefined, scope), readProgress(scope), readWorldState(scope)]);
      if (!scope.isCurrent()) return;
      const nightCity = world.maps.find((map) => map.id === "night-city");
      if (!nightCity?.unlocked) throw new Error("Night City is not available for this learner.");
      setState({ status: "ready", lessons: [], standalone: standalone.data, progress, world,
        gigsError: false, gigsLoading: true, gigsUnknown: (nightCity.zones ?? []).filter((zone) => zone.available).map((zone) => zone.toeicPart) });
      void loadGigs(world, scope);
    } catch (error) {
      if (scope.isCurrent()) setState({ status: "error", message: describeError(error) });
    }
  }, [beginRead, loadGigs]);
  // Invalidate the read as soon as Map leaves the committed route.
  useLayoutEffect(() => () => {
    activeRead.current?.abort();
    activeRead.current = null;
  }, []);
  useEffect(() => void load(), [load]);

  const ready = state.status === "ready" ? state : null;
  function retryGigs(world: WorldState) {
    const scope = beginRead();
    if (scope) void loadGigs(world, scope);
  }
  const publishedParts = new Set(ready?.world.maps.find((map) => map.id === "night-city")?.zones?.map((zone) => zone.toeicPart) ?? []);
  publishedPartsRef.current = publishedParts;
  const statuses = ready ? sectorStatuses(ready.lessons, ready.progress) : null;
  const gig = ready ? currentGig(ready.lessons, ready.progress) : null;
  const gigSector = gig ? sectorForPart(gig.lesson.toeicPart) : undefined;
  const assessed = ready ? ready.progress.parts.filter((part) => part.accuracy !== null && publishedParts.has(part.toeicPart)) : [];
  const weakest = [...assessed].sort((a, b) => (a.accuracy ?? 0) - (b.accuracy ?? 0))[0];
  const weakestSector = weakest ? sectorForPart(weakest.toeicPart) : undefined;
  const totalGigs = ready?.lessons.length ?? 0;
  const completedGigs = statuses ? [...statuses.values()].reduce((sum, item) => sum + item.completed, 0) : 0;
  factsRef.current = { gig, weakestPart: weakest?.toeicPart ?? null };

  // The walkable world (prototype game.js) owns the stage element; React owns the tags inside it.
  useEffect(() => {
    const stage = stageRef.current, tagLayer = tagLayerRef.current;
    if (!stage || !tagLayer) return;
    let world: NightCityWorld | null = null;
    let cancelled = false;
    let toastId = 0;
    const toast = (text: string, kind?: string) => {
      const id = ++toastId;
      setToasts((current) => [...current, { id, text, kind }]);
      window.setTimeout(() => setToasts((current) => current.filter((item) => item.id !== id)), 3200);
    };
    loadNightCity().then(() => {
      if (cancelled || !window.startNightCity) return;
      world = window.startNightCity(stage, {
        tagLayer, width: stage.clientWidth, height: stage.clientHeight, extras: false,
        npcs: ({ talk }) => cityPeople(talk, () => factsRef.current, (path) => {
          const part = Number(path.match(/^\/learn\/sectors\/(\d+)(?:\?|$)/)?.[1]);
          if (part && !publishedPartsRef.current.has(part)) toast("This sector is not available.", "lock");
          else navigate(path);
        }, toast),
        async birdie() { openBirdie(); },
        sectorAction(name) {
          const sector = SECTORS.find((item) => item.name === name);
          if (sector && publishedPartsRef.current.has(sector.part)) navigate(sectorPath(sector.part));
          else if (sector) toast(`${name} is not available.`, "lock");
          else if (name === NEXUS_TOWER.name) navigate("/learn/diagnosis");
          else toast(`${name} is not open yet.`, "lock");
        },
        isSectorAvailable(name) {
          const sector = SECTORS.find((item) => item.name === name);
          return !sector || publishedPartsRef.current.has(sector.part);
        },
        show: () => undefined,
        toast,
        say: speak,
      });
      worldRef.current = world;
      if (birdieVisible.current) world.pause();
      setMode("walk");
    }, () => {
      if (!cancelled) setMode("static");
    });
    return () => {
      cancelled = true;
      worldRef.current = null;
      world?.destroy();
    };
  }, [navigate, openBirdie]);

  const tags = (
    <>
      <Link className="zone-tag sector-link" to="/learn/diagnosis" aria-label="NEXUS Tower, diagnostic scan" style={tagStyle(NEXUS_TOWER.x, NEXUS_TOWER.y, NEXUS_TOWER.w, NEXUS_TOWER.neon)}>
        <span className="sector-tag">{NEXUS_TOWER.name}<span className="chip lv">SCAN</span></span>
      </Link>
      {statuses && SECTORS.filter((sector) => publishedParts.has(sector.part)).map((sector) => (
        <SectorTag key={sector.part} sector={sector} status={statuses.get(sector.part)!} current={gigSector?.part === sector.part}
          unknown={ready?.gigsUnknown.includes(sector.part) ?? false} />
      ))}
    </>
  );

  return (
    <section className="world-map" aria-labelledby="world-map-heading">
      <h1 className="visually-hidden" id="world-map-heading">Night City training map</h1>
      {ready && <nav className={`world-sector-index card${sectorsOpen ? "" : " is-collapsed"}`} aria-label="Night City sectors">
        <button
          type="button"
          className="sector-index-toggle"
          aria-expanded={sectorsOpen}
          aria-controls="open-sectors-list"
          onClick={() => setSectorsOpen((open) => !open)}
        >
          <span className="hud-h">Open Sectors</span>
          <span className="sector-index-right">
            <span className="pill listen">{publishedParts.size} Active</span>
            <span className="sector-chevron" aria-hidden="true">{sectorsOpen ? "▾" : "▸"}</span>
          </span>
        </button>
        {sectorsOpen && (
          <ul id="open-sectors-list">
            {SECTORS.filter((sector) => publishedParts.has(sector.part)).map((sector) => {
              const cleared = (ready.progress.parts.find((item) => item.toeicPart === sector.part)?.accuracy ?? null) !== null;
              return (
                <li key={sector.part}>
                  <Link className={`sector-quest-row${cleared ? " is-cleared" : ""}`} to={sectorPath(sector.part)}>
                    <div className="sector-quest-info">
                      <div className="sector-quest-top">
                        <span className={`pill ${sector.skill === "listening" ? "listen" : "read"}`}>P{sector.part}</span>
                        <b>{sector.name}</b>
                      </div>
                      <span className="xs mute">{sector.focus}</span>
                    </div>
                    <span className={`sector-quest-badge${cleared ? " is-done" : ""}`}>{cleared ? "Cleared" : "Available"}</span>
                  </Link>
                </li>
              );
            })}
          </ul>
        )}
      </nav>}
      {mode === "static" ? (
        <div className="world-map-viewport">
          <div className="world-map-world" style={{ width: MAP_WIDTH, height: MAP_HEIGHT }}>
            <canvas data-world="map" aria-hidden="true" />
            {tags}
          </div>
        </div>
      ) : (
        <div className="world-map-stage" ref={stageRef}>
          <div className="layer" ref={tagLayerRef}>{tags}</div>
          {mode === "loading" && <p className="world-map-loading">Loading Night City…</p>}
        </div>
      )}
      <div className="toasts" aria-live="polite">{toasts.map((item) => <div key={item.id} className={`toast${item.kind ? ` ${item.kind}` : ""}`}>{item.text}</div>)}</div>
      {birdieOpen && (
        <dialog ref={birdieDialog} aria-label="Chat with Birdie" className="birdie-map-dialog"
          onCancel={(event) => { event.preventDefault(); closeBirdie(); }} onClose={closeBirdie}>
          <BirdieWidget context={{ type: "FREE_CHAT" }} initiallyOpen onClose={closeBirdie} />
        </dialog>
      )}
      <aside className="world-map-hud" aria-label="Mission status">
        <button ref={birdieOpener} className="cb gold" type="button" onClick={openBirdie}>Ask Birdie{mode === "walk" ? " (B)" : ""}</button>
        {enableDevQuests && <div className="card"><Link className="cb gold wide" to="/learn/quests">Open quests</Link></div>}
        {state.status === "loading" && <StatusBanner kind="info">Scanning Night City…</StatusBanner>}
        {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner>}
        {ready?.gigsError && <StatusBanner kind="error">Some gig lists could not be loaded. <button className="btn btn-small" onClick={() => retryGigs(ready.world)}>Retry gigs</button></StatusBanner>}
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
                    : <Link className="cb gold wide mt-2" to={sectorPath(gigSector.part, gig.lesson.locationId)}>Go to {gigSector.name}</Link>}
                </>
              ) : (
                <>
                  <span className="xs gold">Gig board</span>
                  <h2 className="d d-md hud-title">{ready.gigsLoading ? "Loading gigs…" : ready.gigsError ? "Gig status unavailable" : totalGigs === 0 ? "No gigs available" : "Every gig cleared"}</h2>
                  <p className="sm mute">{ready.gigsLoading ? "Open sectors are ready to enter." : ready.gigsError ? "Some practice lists could not be checked. Open any sector or retry gigs." : totalGigs === 0 ? "All published sectors are open; practice may be added later." : "Replay any sector to raise your accuracy."}</p>
                </>
              )}
            </div>
            <div className="card">
              <h2 className="hud-h">World maps</h2>
              <p className="sm">Your level: {ready.world.level}</p>
              <ul className="vstack" aria-label="World map access">
                {ready.world.maps.map((map) => (
                  <li key={map.id} className="hstack sm">
                    <span>{map.name}</span><span className="spacer" />
                    <span className="mute">{map.unlocked ? `Open · Lv${map.requiredLevel}` : `Locked · Requires Lv${map.requiredLevel}`}</span>
                  </li>
                ))}
              </ul>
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
