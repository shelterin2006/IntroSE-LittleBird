import { useEffect, useState } from "react";
import { Link, useParams, useSearchParams } from "react-router";
import { ApiError, describeError, request } from "../../shared/api";
import { localizedPartFocus, localizedSectorCopy } from "../../shared/content-i18n";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { listPracticeSets, practiceStudyPath } from "../lessons/lesson-api";
import type { LessonSummary } from "../lessons/types";
import { CharacterPortrait, MapBackdrop, PixelIcon } from "./art/PixelCanvas";
import { getMapDefinition } from "./maps/registry";
import { readProgress, type LearnerProgress, type LessonProgress } from "./progress-api";
import { CANONICAL_PARTS, TILE, canonicalPartMeta, sectorPath } from "./sectors";
import { readWorldState, type WorldMapState, type WorldZone } from "./world-api";
import { selectRelevantUnplacedActivities } from "./sector-teachings";
import { WorldLoadingScreen } from "./WorldLoadingScreen";

type SectorLesson = Pick<LessonSummary, "id" | "title"> &
  Partial<Pick<LessonSummary, "description">> & {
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
  | { status: "locked"; message: string }
  | { status: "error"; message: string }
  | {
      status: "ready";
      key: string;
      mapId: string;
      mapName: string;
      locationId: string;
      zones: WorldZone[];
      practice: Catalog<SectorLesson>;
      progress: LearnerProgress;
      activities: Catalog<Activity>;
    };

function GigStep({
  index,
  lesson,
  progress,
  locationId,
  mapId,
  multiZone = false,
}: {
  index: number;
  lesson: SectorLesson;
  progress?: LessonProgress;
  locationId: string;
  mapId?: string;
  multiZone?: boolean;
}) {
  const lessonParams = new URLSearchParams({ placementId: lesson.placementId });
  if (mapId) lessonParams.set("mapId", mapId);
  if (mapId || multiZone) lessonParams.set("locationId", locationId);
  const lessonURL =
    lesson.kind === "practice"
      ? practiceStudyPath(locationId, lesson.placementId)
      : `/learn/lessons/${encodeURIComponent(lesson.id)}?${lessonParams}`;
  const done = (progress?.submittedCount ?? 0) > 0;
  const active = progress?.activeAttemptId ?? null;
  const best = done && progress?.bestTotalCount ? `Best ${progress.bestCorrectCount}/${progress.bestTotalCount}` : null;
  return (
    <li className="step">
      <div className={`dot${done ? " done" : active ? " now" : ""}`} aria-hidden="true">
        {done ? "✓" : index + 1}
      </div>
      <span className="sm mute">Gig {index + 1}</span>
      <span className="step-title">
        <b>{lesson.title}</b>
        {lesson.description && <span className="sm mute"> · {lesson.description}</span>}
        {best && <span className="sm green"> · {best}</span>}
      </span>
      <span className="step-actions">
        {active && (
          <Link className="cb gold sm" to={`/learn/attempts/${active}`}>
            Continue
          </Link>
        )}
        {!active && done && progress?.lastSubmittedAttemptId && (
          <Link className="cb sm" to={`/learn/attempts/${progress.lastSubmittedAttemptId}`}>
            Review
          </Link>
        )}
        {!active && (
          <Link className={`cb sm${done ? "" : " gold"}`} to={lessonURL}>
            {lesson.kind === "teaching"
              ? "Read"
              : done
                ? "Replay"
                : lesson.kind === "practice"
                  ? "Start"
                  : "Prepare"}
          </Link>
        )}
      </span>
    </li>
  );
}

function isMapLockedError(error: unknown): error is ApiError {
  return error instanceof ApiError && (error.code === "MAP_LOCKED" || error.status === 403);
}

function resolveZone(
  maps: WorldMapState[],
  part: number,
  requestedMapId: string | null,
  linkedLocation: string | null,
):
  | { kind: "ready"; map: WorldMapState; zones: WorldZone[]; selected: WorldZone }
  | { kind: "locked"; message: string }
  | { kind: "unavailable" } {
  if (requestedMapId !== null) {
    const map = maps.find((item) => item.id === requestedMapId);
    if (!map) return { kind: "unavailable" };
    if (!map.unlocked) {
      return {
        kind: "locked",
        message: `NEXUS LOCK · ${map.name} requires Lv ${map.requiredLevel}.`,
      };
    }
    const zones = (map.zones ?? []).filter((zone) => zone.toeicPart === part);
    const selected =
      linkedLocation === null ? zones[0] : zones.find((zone) => zone.locationId === linkedLocation);
    if (!selected?.locationId) return { kind: "unavailable" };
    return { kind: "ready", map, zones, selected };
  }

  if (linkedLocation !== null) {
    for (const map of maps) {
      if (!map.unlocked) continue;
      const zones = (map.zones ?? []).filter((zone) => zone.toeicPart === part);
      const selected = zones.find((zone) => zone.locationId === linkedLocation);
      if (selected?.locationId) {
        return { kind: "ready", map, zones, selected };
      }
    }
    const lockedMap = maps.find(
      (item) => !item.unlocked && item.zones?.some((zone) => zone.locationId === linkedLocation),
    );
    if (lockedMap) {
      return {
        kind: "locked",
        message: `NEXUS LOCK · ${lockedMap.name} requires Lv ${lockedMap.requiredLevel}.`,
      };
    }
    return { kind: "unavailable" };
  }

  const nightCity = maps.find((map) => map.id === "night-city");
  if (!nightCity) return { kind: "unavailable" };
  if (!nightCity.unlocked) {
    return {
      kind: "locked",
      message: `NEXUS LOCK · ${nightCity.name} requires Lv ${nightCity.requiredLevel}.`,
    };
  }
  const zones = (nightCity.zones ?? []).filter((zone) => zone.toeicPart === part);
  const selected = zones[0];
  if (!selected?.locationId) return { kind: "unavailable" };
  return { kind: "ready", map: nightCity, zones, selected };
}

export function SectorPage() {
  const part = Number(useParams().part);
  const { lang } = useContentLanguage();
  const canonical = canonicalPartMeta(part) ?? CANONICAL_PARTS.find((item) => item.part === part);
  const [params] = useSearchParams();
  const requestedMapId = params.get("mapId");
  const linkedLocation = params.get("locationId");
  const requestKey = `${part}:${requestedMapId ?? ""}:${linkedLocation ?? ""}`;
  const [state, setState] = useState<State>({ status: "loading" });
  const [loadVersion, setLoadVersion] = useState(0);
  const [activitiesVersion, setActivitiesVersion] = useState(0);
  const [practiceVersion, setPracticeVersion] = useState(0);

  useEffect(() => {
    if (!canonical) return;
    let current = true;
    const controller = new AbortController();
    const scope = {
      signal: controller.signal,
      isCurrent: () => current && !controller.signal.aborted,
    };
    setState({ status: "loading" });
    async function load() {
      try {
        const world = await readWorldState(scope);
        const resolved = resolveZone(world.maps, part, requestedMapId, linkedLocation);
        if (!current) return;
        if (resolved.kind === "locked") {
          setState({ status: "locked", message: resolved.message });
          return;
        }
        if (resolved.kind === "unavailable") {
          setState({ status: "unavailable" });
          return;
        }
        const progress = await readProgress(scope);
        if (current) {
          setState({
            status: "ready",
            key: requestKey,
            mapId: resolved.map.id,
            mapName: resolved.map.name,
            locationId: resolved.selected.locationId,
            zones: resolved.zones,
            progress,
            practice: { status: "loading" },
            activities: { status: "loading" },
          });
        }
      } catch (error) {
        if (!current) return;
        if (isMapLockedError(error)) {
          setState({ status: "locked", message: error.message || "This map requires a higher level." });
          return;
        }
        setState({ status: "error", message: describeError(error) });
      }
    }
    void load();
    return () => {
      current = false;
      controller.abort();
    };
  }, [canonical, part, requestedMapId, linkedLocation, requestKey, loadVersion]);

  const ready = state.status === "ready" && state.key === requestKey ? state : null;
  const readyKey = ready?.key;
  const locationId = ready?.locationId;

  useEffect(() => {
    if (readyKey === undefined || locationId === undefined) return;
    let current = true;
    const controller = new AbortController();
    const scope = {
      signal: controller.signal,
      isCurrent: () => current && !controller.signal.aborted,
    };
    function updateActivities(activities: Catalog<Activity>) {
      if (current) {
        setState((value) =>
          value.status === "ready" && value.key === readyKey ? { ...value, activities } : value,
        );
      }
    }
    setState((value) =>
      value.status === "ready" && value.key === readyKey && value.activities.status !== "ready"
        ? { ...value, activities: { status: "loading" } }
        : value,
    );
    const query = new URLSearchParams({ locationId });
    void request<Activity[]>("GET", `/world/sectors/${part}/activities?${query}`, undefined, scope).then(
      ({ data }) => updateActivities({ status: "ready", items: data }),
      (error) => {
        if (!current) return;
        if (isMapLockedError(error)) {
          setState({ status: "locked", message: error.message || "This map requires a higher level." });
          return;
        }
        updateActivities({ status: "error", message: describeError(error) });
      },
    );
    return () => {
      current = false;
      controller.abort();
    };
  }, [readyKey, locationId, part, activitiesVersion, lang]);

  useEffect(() => {
    if (readyKey === undefined || locationId === undefined) return;
    let current = true;
    const controller = new AbortController();
    const scope = {
      signal: controller.signal,
      isCurrent: () => current && !controller.signal.aborted,
    };
    function updatePractice(practice: Catalog<SectorLesson>) {
      if (current) {
        setState((value) =>
          value.status === "ready" && value.key === readyKey ? { ...value, practice } : value,
        );
      }
    }
    setState((value) =>
      value.status === "ready" && value.key === readyKey && value.practice.status !== "ready"
        ? { ...value, practice: { status: "loading" } }
        : value,
    );
    void listPracticeSets(locationId, scope).then(
      ({ data }) =>
        updatePractice({
          status: "ready",
          items: data
            .filter((lesson) => lesson.toeicPart === part)
            .map((lesson) => ({ ...lesson, kind: "practice" })),
        }),
      (error) => {
        if (!current) return;
        if (isMapLockedError(error)) {
          setState({ status: "locked", message: error.message || "This map requires a higher level." });
          return;
        }
        updatePractice({ status: "error", message: describeError(error) });
      },
    );
    return () => {
      current = false;
      controller.abort();
    };
  }, [readyKey, locationId, part, practiceVersion, lang]);

  if (!canonical) {
    return (
      <StatusBanner kind="error">
        This sector does not exist. <Link to="/learn/map">Back to the map</Link>
      </StatusBanner>
    );
  }
  if (state.status === "locked") {
    return (
      <StatusBanner kind="error">
        {state.message} <Link to="/learn/map">Back to the map</Link>
      </StatusBanner>
    );
  }
  if (state.status === "unavailable") {
    return (
      <StatusBanner kind="error">
        This sector is not available. <Link to="/learn/map">Back to the map</Link>
      </StatusBanner>
    );
  }

  const containingMapId = ready?.mapId ?? requestedMapId ?? "night-city";
  const resolvedMapDef = ready?.mapId
    ? getMapDefinition(ready.mapId)
    : requestedMapId
      ? getMapDefinition(requestedMapId)
      : undefined;
  const districtName = ready?.mapName?.trim() || resolvedMapDef?.name?.trim() || "District Map";
  const mapDef = getMapDefinition(containingMapId) ?? getMapDefinition("night-city")!;
  const zoneDef = mapDef.zones.find((item) => item.part === canonical.part)!;
  const selectedZone = ready?.zones.find((zone) => zone.locationId === ready.locationId);
  const zoneName =
    ready && ready.zones.length > 1
      ? (selectedZone?.name ?? zoneDef.title)
      : zoneDef.title;

  const mapBackPath =
    mapDef.id === "night-city" ? "/learn/map" : `/learn/map/${encodeURIComponent(mapDef.id)}`;
  const activeQueryMapId = mapDef.id === "night-city" ? undefined : mapDef.id;

  const activities = ready?.activities;
  const practiceCatalog = ready?.practice;
  const practice = practiceCatalog?.status === "ready" ? practiceCatalog.items : [];
  const practiceIds = new Set(practice.map((lesson) => lesson.id));
  const activityItems = activities?.status === "ready" ? activities.items : [];
  const placed: SectorLesson[] = activityItems.flatMap(({ lessonId, title, placementId, kind }) =>
    placementId && !practiceIds.has(lessonId) ? [{ id: lessonId, title, placementId, kind }] : [],
  );
  const lessons = [...placed, ...practice];
  const unplaced = selectRelevantUnplacedActivities(
    activityItems.filter((item) => !item.placementId),
    lessons,
  );
  const catalogsLoaded = activities?.status === "ready" && practiceCatalog?.status === "ready";
  const empty = catalogsLoaded && lessons.length === 0;
  const byLesson = new Map(ready?.progress.lessons.map((item) => [item.lessonId, item]));
  const completed = lessons.filter((lesson) => (byLesson.get(lesson.id)?.submittedCount ?? 0) > 0).length;
  const checkingCatalogs =
    state.status === "loading" ||
    activities?.status === "loading" ||
    practiceCatalog?.status === "loading";
  const partProgress = ready?.progress.parts.find((item) => item.toeicPart === canonical.part);
  const skillClass = canonical.skill === "listening" ? "listen" : "read";
  const sectorCopy = localizedSectorCopy(canonical.part, lang);

  return (
    <section className="sector-page" aria-labelledby="sector-heading">
      {state.status === "loading" && <WorldLoadingScreen label={`Entering ${zoneName}…`} />}
      <div className="crop sector-banner">
        <MapBackdrop
          mapId={mapDef.id}
          mode="map"
          aria-hidden="true"
          data-map-id={mapDef.id}
          style={{
            left: -Math.max(0, (zoneDef.x + zoneDef.w / 2) * TILE - 820),
            top: -Math.max(0, zoneDef.y * TILE - 60),
          }}
        />
        <div className="banner-shade" />
        <div className="sector-banner-copy">
          <div className="hstack">
            <Link className="pill sector-map-link" to={mapBackPath}>
              ← {districtName}
            </Link>
            <span className="pill">{sectorCopy.partBadge}</span>
            <span className={`pill ${skillClass}`}>{canonical.skill === "listening" ? sectorCopy.listening : sectorCopy.reading}</span>
          </div>
          <h1 className="d d-lg" id="sector-heading">
            {zoneName}
          </h1>
          <div className="hstack sector-host">
            <CharacterPortrait
              who={canonical.host}
              className="pbg"
              aria-hidden="true"
              data-host={canonical.host}
            />
            <p>
              <b>
                {sectorCopy.partBadge} · {localizedPartFocus(canonical.part, canonical.focus, lang)}.
              </b>{" "}
              {lessons.length ? (
                <>
                  {sectorCopy.clearEveryGigPrefix}<b className="gold">{canonical.chip}</b>{sectorCopy.clearEveryGigSuffix}
                </>
              ) : (
                sectorCopy.exploreOpenSector
              )}
            </p>
          </div>
        </div>
      </div>
      <div className="sector-layout">
        <div className="card sector-gigs">
          {ready && ready.zones.length > 1 && (
            <nav className="sector-zone-links" aria-label="Training zones">
              {ready.zones.map((zone) => (
                <Link
                  key={zone.locationId}
                  className="cb sm"
                  aria-current={zone.locationId === ready.locationId ? "page" : undefined}
                  to={sectorPath(part, zone.locationId, activeQueryMapId)}
                >
                  {zone.name}
                </Link>
              ))}
            </nav>
          )}
          {state.status === "loading" && <StatusBanner kind="info">Loading gigs…</StatusBanner>}
          {state.status === "error" && (
            <StatusBanner kind="error">
              <span>{state.message}</span>
              <button
                className="btn btn-small"
                onClick={() => setLoadVersion((version) => version + 1)}
              >
                Retry
              </button>
            </StatusBanner>
          )}
          {activities?.status === "loading" && (
            <StatusBanner kind="info">Loading training activities…</StatusBanner>
          )}
          {activities?.status === "error" && (
            <StatusBanner kind="error">
              <span>{activities.message}</span>
              <button
                className="btn btn-small"
                onClick={() => setActivitiesVersion((version) => version + 1)}
              >
                Retry
              </button>
            </StatusBanner>
          )}
          {practiceCatalog?.status === "loading" && (
            <StatusBanner kind="info">Loading practice sets…</StatusBanner>
          )}
          {practiceCatalog?.status === "error" && (
            <StatusBanner kind="error">
              <span>{practiceCatalog.message}</span>
              <button
                className="btn btn-small"
                onClick={() => setPracticeVersion((version) => version + 1)}
              >
                Retry practice
              </button>
            </StatusBanner>
          )}
          {ready && lessons.length > 0 && (
            <ol className="timeline" aria-label={`${zoneName} gigs`}>
              {lessons.map((lesson, index) => (
                <GigStep
                  key={lesson.id}
                  index={index}
                  lesson={lesson}
                  progress={byLesson.get(lesson.id)}
                  locationId={ready.locationId}
                  mapId={activeQueryMapId}
                  multiZone={ready.zones.length > 1}
                />
              ))}
            </ol>
          )}
          {unplaced.length > 0 && (() => {
            const copy = localizedSectorCopy(part, lang);
            return (
              <section className="sector-other-lessons" aria-labelledby="other-part-lessons">
                <div className="sector-library-head">
                  <h2 className="hud-h" id="other-part-lessons">{copy.studyGuidesHeading}</h2>
                  <p className="sm mute">{copy.studyGuidesIntro}</p>
                </div>
                <ul className="sector-lesson-list">
                  {unplaced.map((lesson) => {
                    const isTeaching = lesson.kind === "teaching";
                    const href = `/learn/lessons/${encodeURIComponent(lesson.lessonId)}`;
                    return (
                      <li key={lesson.lessonId} className={`sector-lesson-card${isTeaching ? " is-teaching" : ""}`}>
                        <div className="sector-lesson-meta">
                          <span className={`pill ${isTeaching ? "listen" : "read"}`}>
                            {isTeaching ? copy.teachingPill : copy.practicePill}
                          </span>
                          <Link className="sector-lesson-title" to={href}>{lesson.title}</Link>
                          <p className="sm mute">
                            {isTeaching ? copy.teachingSubtitle : copy.practiceSubtitle}
                          </p>
                        </div>
                        <Link className={`cb sm${isTeaching ? "" : " gold"}`} to={href}>
                          {isTeaching ? copy.readGuide : copy.startPractice}
                        </Link>
                      </li>
                    );
                  })}
                </ul>
              </section>
            );
          })()}
          {empty && unplaced.length === 0 && (
            <div className="sector-empty">
              <p className="mute">
                {zoneName}{sectorCopy.emptySuffix}
              </p>
              <Link className="cb" to={mapBackPath} aria-label={`${sectorCopy.backToPrefix}${districtName}`}>
                {sectorCopy.backToPrefix}{districtName}
              </Link>
            </div>
          )}
        </div>
        <aside className="vstack sector-side">
          <div className="card">
            <h2 className="hud-h">{sectorCopy.sectorClearance}</h2>
            <div className="hstack sm">
              <span>{sectorCopy.gigsCleared}</span>
              <span className="spacer" />
              <span className="mute">
                {catalogsLoaded
                  ? `${completed} / ${lessons.length}`
                  : checkingCatalogs
                    ? sectorCopy.checking
                    : sectorCopy.unavailable}
              </span>
            </div>
            {catalogsLoaded && (
              <div className="meter green mt-1 mb-2">
                <i style={{ width: lessons.length ? `${(completed / lessons.length) * 100}%` : "0%" }} />
              </div>
            )}
            <div className="hstack sm">
              <span>{sectorCopy.partAccuracy}</span>
              <span className="spacer" />
              <span className="mute">
                {partProgress?.accuracy == null
                  ? sectorCopy.noDataYet
                  : `${partProgress.accuracy}% · ${partProgress.correctCount}/${partProgress.totalCount}`}
              </span>
            </div>
            <div className={`meter ${canonical.skill === "listening" ? "cyan" : "purple"} mt-1`}>
              <i style={{ width: `${partProgress?.accuracy ?? 0}%` }} />
            </div>
          </div>
          <div className="card">
            <h2 className="hud-h">{sectorCopy.cyberwareChip}</h2>
            <div className="hstack">
              <span className={partProgress?.accuracy == null ? "locked-badge" : ""}>
                <PixelIcon name={canonical.chipArt} aria-hidden="true" />
              </span>
              <div>
                <b>{canonical.chip}</b>
                <p className="sm mute">
                  {partProgress?.accuracy == null
                    ? empty
                      ? sectorCopy.chipEmpty
                      : sectorCopy.chipLocked
                    : sectorCopy.chipInstalled}
                </p>
              </div>
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
