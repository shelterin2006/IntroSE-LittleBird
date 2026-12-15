import { useCallback, useEffect, useLayoutEffect, useRef, useState, type CSSProperties } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { describeError, request, type RequestScope } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import { BirdieWidget } from "../birdie/BirdieWidget";
import { listPracticeSets } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { readProgress, type LearnerProgress } from "./progress-api";
import { readWorldState, selectMap, type WorldState, type WorldZone } from "./world-api";
import { loadNightCity, speak, type CityDoor, type NightCityApi, type NightCityWorld, type Talk, type WorldNpc, type WorldSpawn } from "./night-city";
import { MAP_HEIGHT, MAP_WIDTH, NEXUS_TOWER, SECTORS, TILE, sectorForPart, sectorPath, type Sector } from "./sectors";
import { WorldLoadingScreen } from "./WorldLoadingScreen";

const RETURN_SPAWN_KEY = "littlebird:world-spawn";

function readReturnSpawn(): WorldSpawn | undefined {
  try {
    const raw = sessionStorage.getItem(RETURN_SPAWN_KEY);
    if (!raw) return undefined;
    const parsed: unknown = JSON.parse(raw);
    if (!parsed || typeof parsed !== "object") return undefined;
    const { kind, part, at } = parsed as Record<string, unknown>;
    const spawn: WorldSpawn = {};
    if (typeof kind === "string" && kind) spawn.kind = kind;
    if (typeof part === "number" && Number.isInteger(part)) spawn.part = part;
    if (Array.isArray(at) && at.length === 2 && typeof at[0] === "number" && typeof at[1] === "number" && Number.isFinite(at[0]) && Number.isFinite(at[1])) {
      spawn.at = [at[0], at[1]];
    }
    return spawn.kind || spawn.part || spawn.at ? spawn : undefined;
  } catch {
    return undefined;
  }
}

function writeReturnSpawn(spawn: WorldSpawn): void {
  try {
    sessionStorage.setItem(RETURN_SPAWN_KEY, JSON.stringify(spawn));
  } catch {
    // Ignore storage unavailability in restricted contexts.
  }
}

/** A gig in one training zone of the shown map: a placed lesson or a practice set. */
type ZoneGig = Pick<LessonSummary, "id" | "title" | "toeicPart"> & { locationId: string };
type PlacedActivity = { lessonId: string; placementId?: string; title: string };

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; lessons: ZoneGig[]; progress: LearnerProgress; world: WorldState;
      gigsError: boolean; gigsLoading: boolean; gigsUnknown: number[] };

interface SectorStatus {
  total: number;
  completed: number;
}

export function sectorStatuses(lessons: Pick<LessonSummary, "id" | "toeicPart">[], progress: LearnerProgress): Map<number, SectorStatus> {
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
export function currentGig<T extends Pick<LessonSummary, "id" | "toeicPart">>(lessons: T[], progress: LearnerProgress):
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

/** A building tag. The slot (position, colour) comes from the Part; name and link from the map's zone. */
function SectorTag({ sector, zone, status, current, unknown, onEnter }: { sector: Sector; zone: WorldZone; status: SectorStatus; current: boolean; unknown: boolean; onEnter: () => void }) {
  const done = status.total > 0 && status.completed === status.total;
  const label = `${zone.name}, Part ${sector.part} ${sector.focus}: ${unknown ? "gig status unavailable" : status.total === 0 ? "no gigs yet" : `${status.completed} of ${status.total} gigs completed`}`;
  return (
    <>
      {current && <canvas className="marker" data-art="marker" aria-hidden="true" style={{ left: (sector.x + sector.w / 2) * TILE, top: sector.y * TILE - 40 }} />}
      <Link className={`zone-tag sector-link${status.total === 0 && !unknown ? " is-empty" : ""}`} to={sectorPath(sector.part, zone.locationId)} aria-label={label} style={tagStyle(sector.x, sector.y, sector.w, sector.neon)} onClick={onEnter}>
        <span className="sector-tag">
          {zone.name}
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
  gig: { lesson: ZoneGig; attemptId: string | null } | null;
  weakestPart: number | null;
  /** The shown map's training zone for a Part. */
  zone: (part: number) => WorldZone | undefined;
}

/** People in the walkable city. They only talk about real gigs and progress. */
function cityPeople(talk: Talk, facts: () => MapFacts, go: (path: string) => void,
  toast: NightCityApi["toast"]): WorldNpc[] {
  const answered = new Set<string>();
  return [
    { key: "grace", name: "Grace Lee", at: [236, 111], async act() {
      const zone = facts().zone(6);
      if (!zone) { await talk("Grace Lee", "grace", ["Part 6 training is closed on this map for now."]); return; }
      const k = await talk("Grace Lee", "grace", [`Welcome to ${zone.name}. Skyline Corp runs Part 6 here: memos and e-mails with missing words.`],
        [`Open ${zone.name}`, "Not now"]);
      if (k === 0) go(sectorPath(6, zone.locationId));
    } },
    { key: "rook", name: "Rook", at: [272, 111], async act() {
      const { gig, weakestPart, zone } = facts();
      const weakZone = weakestPart ? zone(weakestPart) : undefined;
      const k = await talk("Rook", "rook", ["Evening, runner. My board shows every gig the content team has published.", "What do you need?"],
        [gig ? (gig.attemptId ? `Continue "${gig.lesson.title}"` : `Start "${gig.lesson.title}"`) : "What's on the board?", "Where should I train?", "See you later"]);
      if (k === 0) {
        if (!gig) await talk("Rook", "rook", ["Board's empty – every published gig is cleared, or none is published yet."]);
        else go(gig.attemptId ? `/learn/attempts/${gig.attemptId}` : sectorPath(gig.lesson.toeicPart, gig.lesson.locationId));
      }
      if (k === 1) {
        await talk("Rook", "rook", [weakZone
          ? `Your weakest part so far is Part ${weakestPart}. Train at <b>${weakZone.name}</b>.`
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
  const [params, setParams] = useSearchParams();
  const requestedMap = params.get("map");
  const [state, setState] = useState<State>({ status: "loading" });
  const [birdieOpen, setBirdieOpen] = useState(false);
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
  const factsRef = useRef<MapFacts>({ gig: null, weakestPart: null, zone: () => undefined });
  const activeRead = useRef<AbortController | null>(null);
  const zonesRef = useRef<Map<number, WorldZone>>(new Map());
  /** Placed lessons and practice sets of every open zone on the shown map. */
  const loadGigs = useCallback(async (zones: WorldZone[], scope: RequestScope) => {
    const open = zones.filter((zone) => zone.available);
    setState((current) => current.status === "ready"
      ? { ...current, lessons: [], gigsLoading: true, gigsError: false, gigsUnknown: open.map((zone) => zone.toeicPart) }
      : current);
    const results = await Promise.all(open.map(async (zone) => {
      try {
        const query = new URLSearchParams({ locationId: zone.locationId });
        const [activities, practice] = await Promise.all([
          request<PlacedActivity[]>("GET", `/world/sectors/${zone.toeicPart}/activities?${query}`, undefined, scope),
          listPracticeSets(zone.locationId, scope),
        ]);
        const sets = practice.data.filter((lesson) => lesson.toeicPart === zone.toeicPart);
        const setIds = new Set(sets.map((lesson) => lesson.id));
        const placed = activities.data.filter((item) => item.placementId && !setIds.has(item.lessonId))
          .map((item) => ({ id: item.lessonId, title: item.title, toeicPart: zone.toeicPart }));
        const lessons: ZoneGig[] = [...placed, ...sets].map((lesson) => ({
          id: lesson.id, title: lesson.title, toeicPart: lesson.toeicPart, locationId: zone.locationId,
        }));
        return { part: zone.toeicPart, lessons, failed: false };
      } catch {
        return { part: zone.toeicPart, lessons: [] as ZoneGig[], failed: true };
      }
    }));
    if (!scope.isCurrent()) return;
    const failedParts = results.filter((result) => result.failed).map((result) => result.part);
    setState((current) => current.status === "ready"
      ? { ...current, lessons: results.flatMap((result) => result.lessons),
          gigsError: failedParts.length > 0, gigsLoading: false, gigsUnknown: failedParts }
      : current);
  }, []);
  // The world read and the shown map's gig reads are separate scopes: switching maps replaces only
  // the gig reads, while a new world read (retry, learner switch) replaces both.
  const gigRead = useRef<AbortController | null>(null);
  const beginScope = useCallback((slot: { current: AbortController | null }): RequestScope | undefined => {
    if (!isCurrentSession(sessionGeneration)) return;
    slot.current?.abort();
    const controller = new AbortController();
    slot.current = controller;
    return {
      signal: controller.signal,
      isCurrent: () => slot.current === controller && !controller.signal.aborted && isCurrentSession(sessionGeneration),
    };
  }, [isCurrentSession, sessionGeneration]);
  const load = useCallback(async () => {
    const scope = beginScope(activeRead);
    if (!scope) return;
    gigRead.current?.abort();
    setState({ status: "loading" });
    try {
      const [progress, world] = await Promise.all([readProgress(scope), readWorldState(scope)]);
      if (!scope.isCurrent()) return;
      if (!world.maps.some((map) => map.unlocked)) throw new Error("No world map is available for this learner.");
      setState({ status: "ready", lessons: [], progress, world, gigsError: false, gigsLoading: true, gigsUnknown: [] });
    } catch (error) {
      if (scope.isCurrent()) setState({ status: "error", message: describeError(error) });
    }
  }, [beginScope]);
  // Invalidate the reads as soon as Map leaves the committed route.
  useLayoutEffect(() => () => {
    activeRead.current?.abort();
    activeRead.current = null;
    gigRead.current?.abort();
    gigRead.current = null;
  }, []);
  useEffect(() => void load(), [load]);

  const ready = state.status === "ready" ? state : null;
  const shownMap = ready ? selectMap(ready.world, requestedMap) : undefined;
  const zones = shownMap?.zones;
  // Switching maps keeps the learner's progress; only the shown map's gig lists are read again.
  useEffect(() => {
    if (!zones) return;
    const scope = beginScope(gigRead);
    if (scope) void loadGigs(zones, scope);
  }, [zones, beginScope, loadGigs]);
  function retryGigs() {
    const scope = beginScope(gigRead);
    if (scope && zones) void loadGigs(zones, scope);
  }
  const zoneByPart = new Map<number, WorldZone>();
  for (const zone of zones ?? []) if (!zoneByPart.has(zone.toeicPart)) zoneByPart.set(zone.toeicPart, zone);
  zonesRef.current = zoneByPart;
  const mapName = shownMap?.name ?? "Night City";
  const statuses = ready ? sectorStatuses(ready.lessons, ready.progress) : null;
  const gig = ready ? currentGig(ready.lessons, ready.progress) : null;
  const gigSector = gig ? sectorForPart(gig.lesson.toeicPart) : undefined;
  const gigZone = gig ? zones?.find((zone) => zone.locationId === gig.lesson.locationId) : undefined;
  const assessed = ready ? ready.progress.parts.filter((part) => part.accuracy !== null && zoneByPart.has(part.toeicPart)) : [];
  const weakest = [...assessed].sort((a, b) => (a.accuracy ?? 0) - (b.accuracy ?? 0))[0];
  const weakestZone = weakest ? zoneByPart.get(weakest.toeicPart) : undefined;
  const totalGigs = ready?.lessons.length ?? 0;
  const completedGigs = statuses ? [...statuses.values()].reduce((sum, item) => sum + item.completed, 0) : 0;
  factsRef.current = { gig, weakestPart: weakest?.toeicPart ?? null, zone: (part) => zonesRef.current.get(part) };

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
    // Doors and NPCs resolve a building by its Part on the shown map, never by a fixed building name.
    const doorZone = (door: CityDoor) => door.part ? zonesRef.current.get(door.part) : undefined;
    loadNightCity().then(() => {
      if (cancelled || !window.startNightCity) return;
      world = window.startNightCity(stage, {
        tagLayer, width: stage.clientWidth, height: stage.clientHeight, extras: false,
        spawnAt: readReturnSpawn(),
        onReady() {
          if (!cancelled) setMode("walk");
        },
        npcs: ({ talk }) => cityPeople(talk, () => factsRef.current, (path) => {
          const part = Number(path.match(/^\/learn\/sectors\/(\d+)(?:\?|$)/)?.[1]);
          if (part && !zonesRef.current.has(part)) toast("This sector is not available.", "lock");
          else {
            if (part) writeReturnSpawn({ part });
            navigate(path);
          }
        }, toast),
        async birdie() { openBirdie(); },
        sectorAction(_name, door, at) {
          const zone = doorZone(door);
          const saved: WorldSpawn = { kind: door.kind, ...(door.part ? { part: door.part } : {}), ...(at ? { at } : {}) };
          if (door.kind === "simroom") { writeReturnSpawn(saved); navigate("/vocabulary"); }
          else if (door.kind === "tower") { writeReturnSpawn(saved); navigate("/learn/diagnosis"); }
          else if (zone) { writeReturnSpawn(saved); navigate(sectorPath(zone.toeicPart, zone.locationId)); }
          else toast(`Part ${door.part ?? "?"} training is not available on this map.`, "lock");
        },
        doorLabel(door) {
          if (door.kind === "simroom") return "Enter the Sim Room (Words)";
          if (door.kind === "tower") return NEXUS_TOWER.name;
          const zone = doorZone(door);
          return zone ? `Enter ${zone.name}` : `Part ${door.part ?? "?"} is unavailable`;
        },
        show: () => undefined,
        toast,
        say: speak,
      });
      worldRef.current = world;
      if (birdieVisible.current) world.pause();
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
      <Link className="zone-tag sector-link" to="/learn/diagnosis" aria-label="NEXUS Tower, diagnostic scan" style={tagStyle(NEXUS_TOWER.x, NEXUS_TOWER.y, NEXUS_TOWER.w, NEXUS_TOWER.neon)} onClick={() => writeReturnSpawn({ kind: "tower" })}>
        <span className="sector-tag">{NEXUS_TOWER.name}<span className="chip lv">SCAN</span></span>
      </Link>
      {statuses && SECTORS.flatMap((sector) => {
        const zone = zoneByPart.get(sector.part);
        return zone ? [<SectorTag key={sector.part} sector={sector} zone={zone} status={statuses.get(sector.part)!}
          current={gig?.lesson.locationId === zone.locationId} unknown={ready?.gigsUnknown.includes(sector.part) ?? false}
          onEnter={() => writeReturnSpawn({ part: sector.part })} />] : [];
      })}
    </>
  );

  return (
    <section className="world-map" aria-labelledby="world-map-heading" data-map={shownMap?.id}>
      <h1 className="visually-hidden" id="world-map-heading">{mapName} training map</h1>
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
        </div>
      )}
      {(mode === "loading" || state.status === "loading") && <WorldLoadingScreen label={`Loading ${mapName}…`} />}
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
        {state.status === "loading" && <StatusBanner kind="info">Scanning the city…</StatusBanner>}
        {state.status === "error" && <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner>}
        {ready?.gigsError && <StatusBanner kind="error">Some gig lists could not be loaded. <button className="btn btn-small" onClick={retryGigs}>Retry gigs</button></StatusBanner>}
        {ready && shownMap && (
          <>
            <div className="card">
              {gig && gigSector && gigZone ? (
                <>
                  <div className="hstack"><span className="xs gold">{gig.attemptId ? "Current gig" : "Next gig"}</span><span className="spacer" /><span className={`pill ${gigSector.skill === "listening" ? "listen" : "read"}`}>Part {gigSector.part}</span></div>
                  <h2 className="d d-md hud-title">{gig.lesson.title}</h2>
                  <p className="sm mute">{gigZone.name} · {gigSector.focus}</p>
                  {gig.attemptId
                    ? <Link className="cb gold wide mt-2" to={`/learn/attempts/${gig.attemptId}`}>Continue</Link>
                    : <Link className="cb gold wide mt-2" to={sectorPath(gigSector.part, gigZone.locationId)} onClick={() => writeReturnSpawn({ part: gigSector.part })}>Go to {gigZone.name}</Link>}
                </>
              ) : (
                <>
                  <span className="xs gold">Gig board</span>
                  <h2 className="d d-md hud-title">{ready.gigsLoading ? "Loading gigs…" : ready.gigsError ? "Gig status unavailable" : totalGigs === 0 ? "No gigs available" : "Every gig cleared"}</h2>
                  <p className="sm mute">{ready.gigsLoading ? "Open sectors are ready to enter." : ready.gigsError ? "Some practice lists could not be checked. Open any sector or retry gigs." : totalGigs === 0 ? "All published sectors are open; practice may be added later." : "Replay any sector to raise your accuracy."}</p>
                </>
              )}
            </div>
            <nav className="card world-map-switch" aria-label="World maps">
              <div className="hstack"><h2 className="hud-h">{shownMap.name}</h2><span className="spacer" /><span className="pill">Your level: {ready.world.level}</span></div>
              <ul>
                {ready.world.maps.map((map) => (
                  <li key={map.id}>
                    {map.unlocked
                      ? <button type="button" className="cb sm" aria-pressed={map.id === shownMap.id}
                          onClick={() => setParams({ map: map.id }, { replace: true })}>{map.name}</button>
                      : <span className="cb sm locked" aria-disabled="true">{map.name}</span>}
                    <span className="xs mute">{map.unlocked ? `Lv${map.requiredLevel}+` : `Requires Lv${map.requiredLevel}`}</span>
                  </li>
                ))}
              </ul>
            </nav>
            <div className="card">
              <h2 className="hud-h"><canvas data-person="rook" className="pbg" aria-hidden="true" />Rook's report</h2>
              <div className="hstack sm"><span>Gigs cleared</span><span className="spacer" /><b>{completedGigs}</b><span className="mute">/ {totalGigs}</span></div>
              <div className="meter green mt-1 mb-2"><i style={{ width: totalGigs ? `${(completedGigs / totalGigs) * 100}%` : "0%" }} /></div>
              <p className="sm">
                {weakest && weakestZone
                  ? <>Weakest part so far: <b>Part {weakest.toeicPart}</b> ({weakest.accuracy}% over {weakest.totalCount} answers). Train in <Link to={sectorPath(weakest.toeicPart, weakestZone.locationId)} onClick={() => writeReturnSpawn({ part: weakest.toeicPart })}>{weakestZone.name}</Link>.</>
                  : "Finish a gig and I will tell you where to train next."}
              </p>
            </div>
            <div className="card">
              <div className="hstack"><canvas data-art="tower" data-scale="3" aria-hidden="true" /><div><h2 className="d d-sm">NEXUS Tower</h2><p className="sm mute">Diagnostic scan and placement</p></div></div>
              <Link className="cb wide mt-2" to="/learn/diagnosis" onClick={() => writeReturnSpawn({ kind: "tower" })}>Open NEXUS Scan</Link>
            </div>
          </>
        )}
      </aside>
    </section>
  );
}
