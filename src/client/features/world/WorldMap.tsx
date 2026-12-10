import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { describeError, type RequestScope } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import { BirdieWidget } from "../birdie/BirdieWidget";
import { listLessons } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { CharacterPortrait, MapBackdrop, PixelIcon } from "./art/PixelCanvas";
import { MapSwitcherBar } from "./components/MapSwitcherBar";
import { SectorTagLayer, type SectorStatus } from "./components/SectorTagLayer";
import { WorldAtlasModal } from "./components/WorldAtlasModal";
import type { Talk, WorldEngineApi, WorldEngineInstance, WorldNpc } from "./engine/WorldGameEngine";
import { getMapDefinition } from "./maps/registry";
import type { MapDefinition, MapZoneDef } from "./maps/types";
import { readProgress, type LearnerProgress } from "./progress-api";
import { MAP_HEIGHT, MAP_WIDTH, findServerZone, formatNexusLockMessage, sectorPath } from "./sectors";
import { readMapGigs, readWorldState, type MapGig, type WorldMapState, type WorldState, type WorldZone } from "./world-api";

const ACTIVE_MAP_STORAGE_KEY = "littlebird:active-map";

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "unknown"; mapId: string; world: WorldState }
  | {
      status: "locked";
      mapDef: MapDefinition;
      serverMap: WorldMapState;
      progress: LearnerProgress;
      world: WorldState;
    }
  | {
      status: "ready";
      activeMap: MapDefinition;
      serverMap: WorldMapState;
      gigs: MapGig[];
      standalone: LessonSummary[];
      progress: LearnerProgress;
      world: WorldState;
      gigsError: boolean;
      gigsLoading: boolean;
      gigsUnknown: number[];
    };

export function sectorStatuses(gigs: MapGig[], progress: LearnerProgress, mapDef: MapDefinition): Map<number, SectorStatus> {
  const submitted = new Set(progress.lessons.filter((item) => item.submittedCount > 0).map((item) => item.lessonId));
  const statuses = new Map<number, SectorStatus>(mapDef.zones.map((zone) => [zone.part, { total: 0, completed: 0 }]));
  for (const gig of gigs) {
    const status = statuses.get(gig.toeicPart);
    if (!status) continue;
    status.total += 1;
    if (submitted.has(gig.lessonId)) status.completed += 1;
  }
  return statuses;
}

/** The gig to show in the HUD: an unfinished attempt first, otherwise the first gig never submitted. */
export function currentGig(gigs: MapGig[], progress: LearnerProgress): { gig: MapGig; attemptId: string | null } | null {
  const byLessonId = new Map<string, MapGig>();
  for (const gig of gigs) {
    if (!byLessonId.has(gig.lessonId)) byLessonId.set(gig.lessonId, gig);
  }
  for (const item of progress.lessons) {
    const gig = byLessonId.get(item.lessonId);
    if (gig && item.activeAttemptId) return { gig, attemptId: item.activeAttemptId };
  }
  const submitted = new Set(progress.lessons.filter((item) => item.submittedCount > 0).map((item) => item.lessonId));
  const next = [...gigs].sort((a, b) => a.toeicPart - b.toeicPart).find((gig) => !submitted.has(gig.lessonId));
  return next ? { gig: next, attemptId: null } : null;
}

interface MapFacts {
  gig: { gig: MapGig; attemptId: string | null } | null;
  weakestPart: number | null;
}

/** Builds map-appropriate NPCs: Night City keeps Grace/Rook/Kira/Jax/Leo; Lv 2..10 use mapDef.npcs with dynamic Rook. */
function buildMapNpcs(
  mapDef: MapDefinition,
  talk: Talk,
  facts: () => MapFacts,
  go: (path: string) => void,
  toast: WorldEngineApi["toast"],
  speakLines: WorldEngineApi["say"],
): WorldNpc[] {
  const completedQuizzes = new Set<string>();
  const mapQueryId = mapDef.id === "night-city" ? undefined : mapDef.id;

  return mapDef.npcs.map((npc) => ({
    key: npc.key,
    name: npc.name,
    at: [npc.at[0], npc.at[1]],
    async act() {
      if (npc.role === "rook") {
        const { gig, weakestPart } = facts();
        const weakZone = weakestPart ? mapDef.zones.find((z) => z.part === weakestPart) : undefined;
        const choice = await talk(
          npc.name,
          "rook",
          [...npc.lines],
          [
            gig
              ? gig.attemptId
                ? `Continue "${gig.gig.title}"`
                : `Start "${gig.gig.title}"`
              : "What's on the board?",
            "Where should I train?",
            "See you later",
          ],
        );
        if (choice === 0) {
          if (!gig) {
            await talk(npc.name, "rook", ["Board's empty – every published gig is cleared, or none is published yet."]);
          } else {
            go(
              gig.attemptId
                ? `/learn/attempts/${gig.attemptId}`
                : sectorPath(gig.gig.toeicPart, gig.gig.locationId, mapQueryId),
            );
          }
        } else if (choice === 1) {
          await talk(npc.name, "rook", [
            weakZone
              ? `Your weakest part so far is Part ${weakestPart}. Train at <b>${weakZone.title}</b>.`
              : "Finish a gig first. Then I can tell you which part needs work.",
          ]);
        }
        return;
      }

      if (npc.miniQuiz) {
        const quiz = npc.miniQuiz;
        if (completedQuizzes.has(npc.id)) {
          await talk(npc.name, npc.key, [quiz.correctReply]);
          return;
        }
        if (quiz.speak && quiz.speak.length > 0) {
          speakLines(quiz.speak.map(([line, rate]) => (rate === undefined ? [line] : [line, rate])));
        }
        const chosen = await talk(npc.name, npc.key, [...npc.lines], [...quiz.choices]);
        if (chosen < 0) return;
        completedQuizzes.add(npc.id);
        if (chosen === quiz.correctIndex) {
          toast(quiz.toastMessage);
          await talk(npc.name, npc.key, [quiz.correctReply]);
        } else {
          await talk("Birdie", null, [quiz.wrongReply]);
        }
        return;
      }

      if (npc.choices && npc.choices.length > 0) {
        const chosen = await talk(npc.name, npc.key, [...npc.lines], [...npc.choices]);
        if (chosen !== 0) return;
        if (npc.linkedPart) {
          const linkedZone = mapDef.zones.find((z) => z.part === npc.linkedPart);
          if (linkedZone) {
            go(sectorPath(linkedZone.part, undefined, mapQueryId));
            return;
          }
        }
        if (npc.reply) {
          await talk(npc.name, npc.key, [npc.reply]);
        }
        return;
      }

      await talk(npc.name, npc.key, [...npc.lines]);
    },
  }));
}

function readStoredMapId(): string | null {
  try {
    return sessionStorage.getItem(ACTIVE_MAP_STORAGE_KEY);
  } catch {
    return null;
  }
}

function writeStoredMapId(mapId: string): void {
  try {
    sessionStorage.setItem(ACTIVE_MAP_STORAGE_KEY, mapId);
  } catch {
    // Ignore storage unavailability in restricted contexts.
  }
}

type CityMode = "loading" | "walk" | "static";

export function WorldMap({ enableDevQuests = false }: { enableDevQuests?: boolean } = {}) {
  const { sessionGeneration, isCurrentSession } = useAuth();
  return (
    <WorldMapSession
      key={sessionGeneration}
      enableDevQuests={enableDevQuests}
      sessionGeneration={sessionGeneration}
      isCurrentSession={isCurrentSession}
    />
  );
}

function WorldMapSession({
  enableDevQuests,
  sessionGeneration,
  isCurrentSession,
}: {
  enableDevQuests: boolean;
  sessionGeneration: number;
  isCurrentSession: (generation: number) => boolean;
}) {
  const navigate = useNavigate();
  const { mapId: routeMapId } = useParams<{ mapId?: string }>();
  const [state, setState] = useState<State>({ status: "loading" });
  const [atlasOpen, setAtlasOpen] = useState(false);
  const atlasOpenRef = useRef(false);
  const [birdieOpen, setBirdieOpen] = useState(false);
  const birdieDialog = useRef<HTMLDialogElement>(null);
  const birdieOpener = useRef<HTMLButtonElement>(null);
  const birdieVisible = useRef(false);
  const worldRef = useRef<WorldEngineInstance | null>(null);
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
    if (worldRef.current) {
      if (!atlasOpenRef.current) worldRef.current.resume();
    } else {
      birdieOpener.current?.focus();
    }
  };
  const openAtlas = useCallback(() => {
    if (atlasOpenRef.current) return;
    atlasOpenRef.current = true;
    worldRef.current?.pause();
    setAtlasOpen(true);
  }, []);
  const closeAtlas = useCallback((resume = true) => {
    if (!atlasOpenRef.current) return;
    atlasOpenRef.current = false;
    setAtlasOpen(false);
    if (resume && !birdieVisible.current) {
      worldRef.current?.resume();
    }
  }, []);
  useLayoutEffect(() => {
    if (birdieOpen && !birdieDialog.current?.open) birdieDialog.current?.showModal();
  }, [birdieOpen]);

  const [engineState, setEngineState] = useState<{ mapId: string | null; mode: CityMode }>({
    mapId: null,
    mode: "loading",
  });
  const [toasts, setToasts] = useState<{ id: number; text: string; kind?: string }[]>([]);
  const toastCounter = useRef(0);
  const toastTimers = useRef<number[]>([]);
  useEffect(() => {
    const timers = toastTimers.current;
    return () => {
      for (const id of timers) window.clearTimeout(id);
    };
  }, []);

  const pushToast = useCallback((text: string, kind?: string) => {
    const id = ++toastCounter.current;
    setToasts((current) => [...current, { id, text, kind }]);
    const timer = window.setTimeout(() => {
      setToasts((current) => current.filter((item) => item.id !== id));
    }, 3200);
    toastTimers.current.push(timer);
  }, []);

  const stageRef = useRef<HTMLDivElement>(null);
  const tagLayerRef = useRef<HTMLDivElement>(null);
  const factsRef = useRef<MapFacts>({ gig: null, weakestPart: null });
  const activeRead = useRef<AbortController | null>(null);
  const publishedPartsRef = useRef<Set<number>>(new Set());
  const serverZonesRef = useRef<WorldZone[]>([]);
  const cachedDataRef = useRef<{
    world: WorldState;
    progress: LearnerProgress;
    standalone: LessonSummary[] | null;
  } | null>(null);

  const beginRead = useCallback((): RequestScope | undefined => {
    if (!isCurrentSession(sessionGeneration)) return;
    activeRead.current?.abort();
    const controller = new AbortController();
    activeRead.current = controller;
    return {
      signal: controller.signal,
      isCurrent: () =>
        activeRead.current === controller &&
        !controller.signal.aborted &&
        isCurrentSession(sessionGeneration),
    };
  }, [isCurrentSession, sessionGeneration]);

  const loadGigs = useCallback(async (mapId: string, serverMap: WorldMapState, scope: RequestScope) => {
    const availableParts = (serverMap.zones ?? [])
      .filter((zone) => zone.available)
      .map((zone) => zone.toeicPart);
    if (availableParts.length === 0) {
      setState((current) =>
        current.status === "ready" && current.activeMap.id === mapId
          ? { ...current, gigs: [], gigsError: false, gigsLoading: false, gigsUnknown: [] }
          : current,
      );
      return;
    }
    setState((current) =>
      current.status === "ready" && current.activeMap.id === mapId
        ? { ...current, gigsLoading: true }
        : current,
    );
    try {
      const gigs = await readMapGigs(mapId, scope);
      if (!scope.isCurrent()) return;
      setState((current) =>
        current.status === "ready" && current.activeMap.id === mapId
          ? { ...current, gigs, gigsError: false, gigsLoading: false, gigsUnknown: [] }
          : current,
      );
    } catch {
      if (!scope.isCurrent()) return;
      setState((current) =>
        current.status === "ready" && current.activeMap.id === mapId
          ? {
              ...current,
              gigsError: true,
              gigsLoading: false,
              gigsUnknown: availableParts,
            }
          : current,
      );
    }
  }, []);

  const activateTargetMap = useCallback(
    async (
      targetRouteMapId: string | undefined,
      world: WorldState,
      progress: LearnerProgress,
      standalone: LessonSummary[] | null,
      scope: RequestScope,
    ) => {
      if (!scope.isCurrent()) return;

      let resolvedDef: MapDefinition;
      let resolvedServer: WorldMapState;

      if (targetRouteMapId !== undefined) {
        const mapDef = getMapDefinition(targetRouteMapId);
        const serverMap = world.maps.find((m) => m.id === targetRouteMapId);
        if (!mapDef || !serverMap) {
          setState({ status: "unknown", mapId: targetRouteMapId, world });
          return;
        }
        if (!serverMap.unlocked) {
          setState({ status: "locked", mapDef, serverMap, progress, world });
          return;
        }
        resolvedDef = mapDef;
        resolvedServer = serverMap;
      } else {
        const storedId = readStoredMapId();
        const storedDef = storedId ? getMapDefinition(storedId) : undefined;
        const storedServer = storedId
          ? world.maps.find((m) => m.id === storedId && m.unlocked)
          : undefined;
        const nightCityDef = getMapDefinition("night-city")!;
        const nightCityServer = world.maps.find((m) => m.id === "night-city");
        if (storedDef && storedServer) {
          resolvedDef = storedDef;
          resolvedServer = storedServer;
        } else {
          if (!nightCityServer?.unlocked) {
            throw new Error("Night City is not available for this learner.");
          }
          resolvedDef = nightCityDef;
          resolvedServer = nightCityServer;
        }
      }

      writeStoredMapId(resolvedDef.id);
      let lv1Lessons = standalone;
      if (resolvedDef.requiredLevel === 1 && lv1Lessons === null) {
        try {
          lv1Lessons = (await listLessons(1, 100, undefined, scope)).data;
        } catch (error) {
          if (scope.isCurrent()) setState({ status: "error", message: describeError(error) });
          return;
        }
        if (!scope.isCurrent()) return;
        if (cachedDataRef.current) cachedDataRef.current.standalone = lv1Lessons;
      }

      const availableParts = (resolvedServer.zones ?? [])
        .filter((zone) => zone.available)
        .map((zone) => zone.toeicPart);
      setState({
        status: "ready",
        activeMap: resolvedDef,
        serverMap: resolvedServer,
        gigs: [],
        standalone: resolvedDef.requiredLevel === 1 ? (lv1Lessons ?? []) : [],
        progress,
        world,
        gigsError: false,
        gigsLoading: availableParts.length > 0,
        gigsUnknown: availableParts,
      });
      void loadGigs(resolvedDef.id, resolvedServer, scope);
    },
    [loadGigs],
  );

  const load = useCallback(
    async (targetMapId: string | undefined) => {
      const scope = beginRead();
      if (!scope) return;

      if (cachedDataRef.current) {
        const { world, progress, standalone } = cachedDataRef.current;
        try {
          await activateTargetMap(targetMapId, world, progress, standalone, scope);
        } catch (error) {
          if (scope.isCurrent()) setState({ status: "error", message: describeError(error) });
        }
        return;
      }

      setState({ status: "loading" });
      try {
        if (targetMapId !== undefined && !getMapDefinition(targetMapId)) {
          const world = await readWorldState(scope);
          if (!scope.isCurrent()) return;
          setState({ status: "unknown", mapId: targetMapId, world });
          return;
        }

        const candidateId = targetMapId ?? readStoredMapId() ?? "night-city";
        const candidateDef = getMapDefinition(candidateId);
        const shouldFetchLessons = !candidateDef || candidateDef.requiredLevel === 1;

        const [lessonsResult, progress, world] = await Promise.all([
          shouldFetchLessons ? listLessons(1, 100, undefined, scope) : Promise.resolve(null),
          readProgress(scope),
          readWorldState(scope),
        ]);
        if (!scope.isCurrent()) return;

        const standalone = lessonsResult ? lessonsResult.data : null;
        cachedDataRef.current = { world, progress, standalone };
        await activateTargetMap(targetMapId, world, progress, standalone, scope);
      } catch (error) {
        if (scope.isCurrent()) setState({ status: "error", message: describeError(error) });
      }
    },
    [activateTargetMap, beginRead],
  );

  // Invalidate the read as soon as Map leaves the committed route.
  useLayoutEffect(
    () => () => {
      activeRead.current?.abort();
      activeRead.current = null;
    },
    [],
  );

  useEffect(() => {
    atlasOpenRef.current = false;
    setAtlasOpen(false);
    void load(routeMapId);
  }, [load, routeMapId]);

  const retryLoad = useCallback(() => {
    cachedDataRef.current = null;
    void load(routeMapId);
  }, [load, routeMapId]);

  const ready = state.status === "ready" ? state : null;
  function retryGigs(activeMap: MapDefinition, serverMap: WorldMapState) {
    const scope = beginRead();
    if (scope) void loadGigs(activeMap.id, serverMap, scope);
  }

  const serverZones = ready?.serverMap.zones ?? [];
  const publishedParts = new Set(serverZones.map((zone) => zone.toeicPart));
  publishedPartsRef.current = publishedParts;
  serverZonesRef.current = serverZones;

  const statuses = ready ? sectorStatuses(ready.gigs, ready.progress, ready.activeMap) : null;
  const gig = ready ? currentGig(ready.gigs, ready.progress) : null;
  const gigZone: MapZoneDef | undefined =
    ready && gig ? ready.activeMap.zones.find((z) => z.part === gig.gig.toeicPart) : undefined;
  const assessed = ready
    ? ready.progress.parts.filter((part) => part.accuracy !== null && publishedParts.has(part.toeicPart))
    : [];
  const weakest = [...assessed].sort((a, b) => (a.accuracy ?? 0) - (b.accuracy ?? 0))[0];
  const weakestZone: MapZoneDef | undefined =
    ready && weakest ? ready.activeMap.zones.find((z) => z.part === weakest.toeicPart) : undefined;
  const totalGigs = ready?.gigs.length ?? 0;
  const completedGigs = statuses ? [...statuses.values()].reduce((sum, item) => sum + item.completed, 0) : 0;
  factsRef.current = { gig, weakestPart: weakest?.toeicPart ?? null };

  const activeUnlockedMapId = ready?.activeMap.id ?? null;
  const mode: CityMode =
    activeUnlockedMapId && engineState.mapId === activeUnlockedMapId ? engineState.mode : "loading";

  // Mount Phaser 4 WorldGameEngine ONLY when the requested map is verified unlocked.
  useEffect(() => {
    if (!activeUnlockedMapId) {
      setEngineState((current) =>
        current.mapId === null && current.mode === "loading" ? current : { mapId: null, mode: "loading" },
      );
      return;
    }
    const stage = stageRef.current;
    const tagLayer = tagLayerRef.current;
    if (!stage || !tagLayer) return;

    const mapDef = getMapDefinition(activeUnlockedMapId);
    if (!mapDef) {
      setEngineState({ mapId: activeUnlockedMapId, mode: "static" });
      return;
    }

    let world: WorldEngineInstance | null = null;
    let cancelled = false;
    setEngineState((current) =>
      current.mapId === activeUnlockedMapId && current.mode === "loading"
        ? current
        : { mapId: activeUnlockedMapId, mode: "loading" },
    );

    const mapQueryId = mapDef.id === "night-city" ? undefined : mapDef.id;
    import("./engine/WorldGameEngine")
      .then(({ startWorldGame, speak }) => {
        if (cancelled) return;
        world = startWorldGame(stage, mapDef, {
          tagLayer,
          width: stage.clientWidth,
          height: stage.clientHeight,
          npcs: ({ talk }) =>
            buildMapNpcs(
              mapDef,
              talk,
              () => factsRef.current,
              (path) => {
                const part = Number(path.match(/^\/learn\/sectors\/(\d+)(?:\?|$)/)?.[1]);
                if (part && !publishedPartsRef.current.has(part)) {
                  pushToast("This sector is not available.", "lock");
                } else {
                  navigate(path);
                }
              },
              pushToast,
              speak,
            ),
          async birdie() {
            openBirdie();
          },
          zoneAction(zoneSlug) {
            const zone = mapDef.zones.find((item) => item.slug === zoneSlug);
            if (zone && publishedPartsRef.current.has(zone.part)) {
              const serverZone = findServerZone(serverZonesRef.current, zone.slug, zone.part);
              navigate(
                sectorPath(
                  zone.part,
                  mapDef.id === "night-city" ? undefined : serverZone?.locationId,
                  mapQueryId,
                ),
              );
            } else if (zone) {
              pushToast(`${zone.title} is not available.`, "lock");
            } else {
              pushToast("This sector is not open yet.", "lock");
            }
          },
          nexusAction() {
            navigate("/learn/diagnosis");
          },
          isZoneAvailable(zoneSlug) {
            const zone = mapDef.zones.find((item) => item.slug === zoneSlug);
            return !zone || publishedPartsRef.current.has(zone.part);
          },
          toast: pushToast,
          say: speak,
        });
        worldRef.current = world;
        if (birdieVisible.current || atlasOpenRef.current) world.pause();
        setEngineState({ mapId: activeUnlockedMapId, mode: "walk" });
      })
      .catch(() => {
        if (!cancelled) setEngineState({ mapId: activeUnlockedMapId, mode: "static" });
      });

    return () => {
      cancelled = true;
      worldRef.current = null;
      world?.destroy();
    };
  }, [activeUnlockedMapId, navigate, openBirdie, pushToast]);

  const selectMap = useCallback(
    (targetMapId: string) => {
      const sameMap = targetMapId === activeUnlockedMapId;
      closeAtlas(sameMap);
      if (!sameMap) {
        navigate(`/learn/map/${encodeURIComponent(targetMapId)}`);
      }
    },
    [activeUnlockedMapId, closeAtlas, navigate],
  );

  const showLockedToast = useCallback(
    (
      mapName: string,
      requiredLevel: number,
      requiredExp: number | null | undefined,
      learnerLevel: number,
      totalExp: number,
    ) => {
      pushToast(formatNexusLockMessage(mapName, requiredLevel, requiredExp, learnerLevel, totalExp), "lock");
    },
    [pushToast],
  );

  if (state.status === "unknown") {
    return (
      <section className="world-map world-map-guard" aria-labelledby="world-map-heading">
        <h1 className="visually-hidden" id="world-map-heading">
          Unknown district
        </h1>
        <div className="world-guard-panel">
          <StatusBanner kind="error">
            District "{state.mapId}" was not found. <Link to="/learn/map">Return to Night City</Link>
          </StatusBanner>
        </div>
      </section>
    );
  }

  if (state.status === "locked") {
    const firstUnlocked =
      state.world.maps.find((m) => m.unlocked && getMapDefinition(m.id)) ??
      state.world.maps.find((m) => m.unlocked);
    const fallbackId = firstUnlocked?.id ?? "night-city";
    const fallbackName = firstUnlocked?.name ?? "Night City";
    const totalExp = state.progress.totalExp ?? 0;
    const minExp = state.mapDef.minExp;
    const pct = minExp > 0 ? Math.min(100, Math.max(0, Math.round((totalExp / minExp) * 100))) : 0;

    return (
      <section className="world-map world-lock-screen" aria-labelledby="world-map-heading">
        <h1 className="visually-hidden" id="world-map-heading">
          {state.mapDef.name} training map
        </h1>
        <MapBackdrop
          mapId={state.mapDef.id}
          mode="map"
          aria-hidden="true"
          className="world-lock-backdrop"
          data-map-id={state.mapDef.id}
        />
        <div className="world-lock-scrim" aria-hidden="true" />
        <MapSwitcherBar
          world={state.world}
          activeMap={state.mapDef}
          totalExp={totalExp}
          onSelectMap={selectMap}
          onOpenAtlas={openAtlas}
        />
        <div className="world-lock-card hud-glass" role="region" aria-label="Locked district">
          <div className="lock-ribbon">
            <span>NEXUS LOCK · LV {state.mapDef.requiredLevel} REQUIRED</span>
          </div>
          <h2 className="d d-lg">{state.mapDef.name}</h2>
          <p className="sm mute">
            {state.mapDef.rankName} · {state.mapDef.subtitle}
          </p>
          <div
            className="meter mt-2 mb-1"
            role="progressbar"
            aria-label="Unlock EXP progress"
            aria-valuemin={0}
            aria-valuemax={minExp}
            aria-valuenow={Math.min(totalExp, minExp)}
          >
            <i style={{ width: `${pct}%` }} />
          </div>
          <p className="sm">
            <b>
              {totalExp} / {minExp} EXP
            </b>{" "}
            <span className="mute">
              · You are Lv {state.progress.level} (need {Math.max(0, minExp - totalExp)} more EXP)
            </span>
          </p>
          <div className="world-lock-actions">
            <Link className="cb gold" to={`/learn/map/${encodeURIComponent(fallbackId)}`}>
              Return to {fallbackName}
            </Link>
            <button type="button" className="cb" onClick={openAtlas}>
              World Atlas (10 Maps)
            </button>
          </div>
        </div>
        <div className="toasts" aria-live="polite">
          {toasts.map((item) => (
            <div key={item.id} className={`toast${item.kind ? ` ${item.kind}` : ""}`}>
              {item.text}
            </div>
          ))}
        </div>
        <WorldAtlasModal
          open={atlasOpen}
          world={state.world}
          activeMapId={state.mapDef.id}
          learnerLevel={state.progress.level}
          levelName={state.progress.levelName ?? "Runner"}
          totalExp={totalExp}
          activeMapCompletedGigs={0}
          activeMapTotalGigs={0}
          onEnterMap={selectMap}
          onLockedAttempt={(map) =>
            showLockedToast(map.name, map.requiredLevel, map.minExp, state.progress.level, totalExp)
          }
          onClose={() => closeAtlas(true)}
        />
      </section>
    );
  }

  const candidateId = routeMapId ?? readStoredMapId() ?? "night-city";
  const candidateDef = getMapDefinition(candidateId) ?? getMapDefinition("night-city")!;
  const headingMapName = ready ? ready.activeMap.name : candidateDef.name;
  const activeQueryMapId = ready && ready.activeMap.id !== "night-city" ? ready.activeMap.id : undefined;

  const tags = ready ? (
    <SectorTagLayer
      mapDef={ready.activeMap}
      serverZones={serverZones}
      statuses={statuses}
      currentPart={gigZone?.part ?? null}
      gigsUnknown={ready.gigsUnknown}
    />
  ) : null;

  const weakestServerZone =
    ready && weakestZone
      ? findServerZone(serverZones, weakestZone.slug, weakestZone.part)
      : undefined;

  return (
    <section className="world-map" aria-labelledby="world-map-heading">
      <h1 className="visually-hidden" id="world-map-heading">
        {headingMapName} training map
      </h1>

      {ready && (
        <MapSwitcherBar
          world={ready.world}
          activeMap={ready.activeMap}
          totalExp={ready.progress.totalExp ?? 0}
          onSelectMap={selectMap}
          onOpenAtlas={openAtlas}
        />
      )}

      {ready && (
        <nav className="world-sector-index card" aria-label={`${ready.activeMap.name} sectors`}>
          <h2 className="hud-h">{ready.activeMap.name} · Open sectors</h2>
          <ul>
            {ready.activeMap.zones
              .filter((zone) => publishedParts.has(zone.part))
              .map((zone) => {
                const serverZone = findServerZone(serverZones, zone.slug, zone.part);
                return (
                  <li key={zone.slug}>
                    <Link
                      to={sectorPath(
                        zone.part,
                        ready.activeMap.id === "night-city" ? undefined : serverZone?.locationId,
                        activeQueryMapId,
                      )}
                    >
                      <b>
                        Part {zone.part} · {zone.title}
                      </b>
                      <span>Open</span>
                    </Link>
                  </li>
                );
              })}
          </ul>
        </nav>
      )}

      {mode === "static" && ready ? (
        <div className="world-map-viewport">
          <div className="world-map-world" style={{ width: MAP_WIDTH, height: MAP_HEIGHT }}>
            <MapBackdrop mapId={ready.activeMap.id} mode="map" aria-hidden="true" data-map-id={ready.activeMap.id} />
            {tags}
          </div>
        </div>
      ) : (
        <div className="world-map-stage" ref={stageRef}>
          <div className="layer" ref={tagLayerRef}>
            {tags}
          </div>
          {mode === "loading" && ready && (
            <p className="world-map-loading">Loading {ready.activeMap.name}…</p>
          )}
        </div>
      )}

      <div className="toasts" aria-live="polite">
        {toasts.map((item) => (
          <div key={item.id} className={`toast${item.kind ? ` ${item.kind}` : ""}`}>
            {item.text}
          </div>
        ))}
      </div>

      {birdieOpen && (
        <dialog
          ref={birdieDialog}
          aria-label="Chat with Birdie"
          className="birdie-map-dialog"
          onCancel={(event) => {
            event.preventDefault();
            closeBirdie();
          }}
          onClose={closeBirdie}
        >
          <BirdieWidget context={{ type: "FREE_CHAT" }} initiallyOpen onClose={closeBirdie} />
        </dialog>
      )}

      <aside className="world-map-hud" aria-label="Mission status">
        <button ref={birdieOpener} className="cb gold" type="button" onClick={openBirdie}>
          Ask Birdie{mode === "walk" ? " (B)" : ""}
        </button>
        {enableDevQuests && (
          <div className="card">
            <Link className="cb gold wide" to="/learn/quests">
              Open quests
            </Link>
          </div>
        )}
        {state.status === "loading" && <StatusBanner kind="info">Scanning {candidateDef.name}…</StatusBanner>}
        {state.status === "error" && (
          <StatusBanner kind="error">
            {state.message}{" "}
            <button className="btn btn-small" onClick={retryLoad}>
              Retry
            </button>
          </StatusBanner>
        )}
        {ready?.gigsError && (
          <StatusBanner kind="error">
            Some gig lists could not be loaded.{" "}
            <button className="btn btn-small" onClick={() => retryGigs(ready.activeMap, ready.serverMap)}>
              Retry gigs
            </button>
          </StatusBanner>
        )}
        {ready && (
          <>
            <div className="card">
              {gig && gigZone ? (
                <>
                  <div className="hstack">
                    <span className="xs gold">
                      {gig.attemptId ? "Current gig" : `Next gig · ${ready.activeMap.name}`}
                    </span>
                    <span className="spacer" />
                    <span className={`pill ${gigZone.skill === "listening" ? "listen" : "read"}`}>
                      Part {gigZone.part}
                    </span>
                  </div>
                  <h2 className="d d-md hud-title">{gig.gig.title}</h2>
                  <p className="sm mute">
                    {gigZone.title} · {gigZone.focus}
                  </p>
                  {gig.attemptId ? (
                    <Link className="cb gold wide mt-2" to={`/learn/attempts/${gig.attemptId}`}>
                      Continue
                    </Link>
                  ) : (
                    <Link
                      className="cb gold wide mt-2"
                      to={sectorPath(gigZone.part, gig.gig.locationId, activeQueryMapId)}
                    >
                      Go to {gigZone.title}
                    </Link>
                  )}
                </>
              ) : (
                <>
                  <span className="xs gold">Gig board · {ready.activeMap.name}</span>
                  <h2 className="d d-md hud-title">
                    {ready.gigsLoading
                      ? "Loading gigs…"
                      : ready.gigsError
                        ? "Gig status unavailable"
                        : totalGigs === 0
                          ? "No gigs available"
                          : "Every gig cleared"}
                  </h2>
                  <p className="sm mute">
                    {ready.gigsLoading
                      ? "Open sectors are ready to enter."
                      : ready.gigsError
                        ? "Some practice lists could not be checked. Open any sector or retry gigs."
                        : totalGigs === 0
                          ? "All published sectors are open; practice may be added later."
                          : "Replay any sector to raise your accuracy."}
                  </p>
                </>
              )}
            </div>

            <div className="card">
              <div className="hstack">
                <h2 className="hud-h">World maps</h2>
                <span className="spacer" />
                <button type="button" className="cb sm" onClick={openAtlas}>
                  Atlas
                </button>
              </div>
              <p className="sm">Your level: {ready.world.level}</p>
              <ul className="vstack world-maps-list" aria-label="World map access">
                {ready.world.maps.map((map) => {
                  const isCurrent = map.id === ready.activeMap.id;
                  const mapDef = getMapDefinition(map.id);
                  const totalExp = ready.progress.totalExp ?? 0;
                  const learnerLv = ready.progress.level ?? ready.world.level;
                  const requiredExp =
                    mapDef?.minExp ??
                    (map.requiredLevel === learnerLv + 1 ? ready.progress.nextLevelExp : undefined);

                  return (
                    <li
                      key={map.id}
                      className={`world-map-row${isCurrent ? " is-current" : !map.unlocked ? " is-locked" : ""}`}
                    >
                      {isCurrent ? (
                        <div className="hstack sm world-map-row-inner">
                          <span>{map.name}</span>
                          <span className="spacer" />
                          <span className="gold">Current · Lv{map.requiredLevel}</span>
                        </div>
                      ) : map.unlocked ? (
                        <Link
                          className="hstack sm world-map-row-btn"
                          to={`/learn/map/${encodeURIComponent(map.id)}`}
                        >
                          <span>{map.name}</span>
                          <span className="spacer" />
                          <span className="green">Open · Lv{map.requiredLevel}</span>
                        </Link>
                      ) : (
                        <button
                          type="button"
                          className="hstack sm world-map-row-btn"
                          onClick={() =>
                            showLockedToast(map.name, map.requiredLevel, requiredExp, learnerLv, totalExp)
                          }
                        >
                          <span>{map.name}</span>
                          <span className="spacer" />
                          <span className="mute">Locked · Requires Lv{map.requiredLevel}</span>
                        </button>
                      )}
                    </li>
                  );
                })}
              </ul>
            </div>

            {ready.activeMap.requiredLevel === 1 && ready.standalone.length > 0 && (
              <div className="card">
                <h2 className="hud-h">Other lessons</h2>
                <ul className="vstack">
                  {ready.standalone.map((lesson) => (
                    <li key={lesson.id}>
                      <Link to={`/learn/lessons/${encodeURIComponent(lesson.id)}`}>{lesson.title}</Link>
                    </li>
                  ))}
                </ul>
              </div>
            )}

            <div className="card">
              <h2 className="hud-h">
                <CharacterPortrait who="rook" className="pbg" aria-hidden="true" />
                Rook's report
              </h2>
              <p className="xs mute mb-1">Scoped to {ready.activeMap.name}</p>
              <div className="hstack sm">
                <span>Gigs cleared</span>
                <span className="spacer" />
                <b>{completedGigs}</b>
                <span className="mute">/ {totalGigs}</span>
              </div>
              <div className="meter green mt-1 mb-2">
                <i style={{ width: totalGigs ? `${(completedGigs / totalGigs) * 100}%` : "0%" }} />
              </div>
              <p className="sm">
                {weakest && weakestZone ? (
                  <>
                    Weakest part so far: <b>Part {weakest.toeicPart}</b> ({weakest.accuracy}% over{" "}
                    {weakest.totalCount} answers). Train in{" "}
                    <Link
                      to={sectorPath(
                        weakestZone.part,
                        ready.activeMap.id === "night-city" ? undefined : weakestServerZone?.locationId,
                        activeQueryMapId,
                      )}
                    >
                      {weakestZone.title}
                    </Link>
                    .
                  </>
                ) : (
                  "Finish a gig and I will tell you where to train next."
                )}
              </p>
            </div>

            <div className="card">
              <div className="hstack">
                <PixelIcon name="tower" scale={3} aria-hidden="true" />
                <div>
                  <h2 className="d d-sm">{ready.activeMap.nexusLandmark.name}</h2>
                  <p className="sm mute">Diagnostic scan and placement</p>
                </div>
              </div>
              <Link className="cb wide mt-2" to="/learn/diagnosis">
                Open NEXUS Scan
              </Link>
            </div>
          </>
        )}
      </aside>

      {ready && (
        <WorldAtlasModal
          open={atlasOpen}
          world={ready.world}
          activeMapId={ready.activeMap.id}
          learnerLevel={ready.progress.level ?? ready.world.level}
          levelName={ready.progress.levelName ?? ready.activeMap.rankName}
          totalExp={ready.progress.totalExp ?? 0}
          activeMapCompletedGigs={completedGigs}
          activeMapTotalGigs={totalGigs}
          onEnterMap={selectMap}
          onLockedAttempt={(map) =>
            showLockedToast(
              map.name,
              map.requiredLevel,
              map.minExp,
              ready.progress.level ?? ready.world.level,
              ready.progress.totalExp ?? 0,
            )
          }
          onClose={() => closeAtlas(true)}
        />
      )}
    </section>
  );
}
