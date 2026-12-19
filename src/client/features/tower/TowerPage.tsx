import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { localizedNexusCopy } from "../../shared/content-i18n";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { readTower, startTowerFloor, type TowerFloor, type TowerState } from "./tower-api";

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; tower: TowerState };

function statusLabel(floor: TowerFloor, copy: ReturnType<typeof localizedNexusCopy>): string {
  switch (floor.status) {
    case "cleared":
      return copy.floorCleared;
    case "in_progress":
      return copy.activeRun;
    case "available":
      return copy.accessGranted;
    default:
      return `${copy.lockedReqPrefix}${floor.requiredLevel}`;
  }
}

export function TowerPage() {
  const { lang } = useContentLanguage();
  const copy = localizedNexusCopy(lang);
  const navigate = useNavigate();
  const [state, setState] = useState<State>({ status: "loading" });
  const [startingFloor, setStartingFloor] = useState<number | null>(null);
  const [startError, setStartError] = useState<string | null>(null);

  const load = useCallback(async (signal?: AbortSignal) => {
    setState({ status: "loading" });
    setStartError(null);
    try {
      const tower = await readTower(signal);
      if (!signal?.aborted) setState({ status: "ready", tower });
    } catch (error) {
      if (!signal?.aborted) setState({ status: "error", message: describeError(error) });
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    void load(controller.signal);
    return () => controller.abort();
  }, [load]);

  async function handleStart(floor: TowerFloor) {
    if (!floor.unlocked || startingFloor !== null) return;
    setStartingFloor(floor.floor);
    setStartError(null);
    try {
      const result = await startTowerFloor(floor.floor);
      navigate(`/learn/attempts/${encodeURIComponent(result.attemptId)}`, { state: { from: "tower" } });
    } catch (error) {
      setStartError(error instanceof ApiError && error.code === "FLOOR_LOCKED" ? error.message : describeError(error));
      setStartingFloor(null);
    }
  }

  return (
    <section className="tower-page" aria-labelledby="tower-heading">
      <div className="tower-header card">
        <div className="hstack">
          <Link className="pill" to="/learn/map">{copy.towerBack}</Link>
          <span className="pill read">NEXUS Tower</span>
          {state.status === "ready" && (
            <span className="pill listen">{copy.yourLevelPrefix}{state.tower.level} ({state.tower.exp} EXP)</span>
          )}
        </div>
        <h1 className="d d-lg" id="tower-heading">{copy.towerHeading}</h1>
        <p className="sm mute">{copy.towerDesc}</p>
      </div>

      {state.status === "loading" && <WorldLoadingScreen label="Loading NEXUS Tower floors…" />}
      {state.status === "error" && (
        <StatusBanner kind="error">
          <span>{state.message}</span>
          <button className="btn btn-small" type="button" onClick={() => void load()}>Retry</button>
        </StatusBanner>
      )}
      {startError && <StatusBanner kind="error">{startError}</StatusBanner>}

      {state.status === "ready" && (
        <>
          {!state.tower.scanComplete && (
            <StatusBanner kind="info">
              <span>
                {copy.towerScanNoticePrefix}
                <Link to="/learn/diagnosis">{copy.towerScanLink}</Link>{copy.towerScanNoticeSuffix}
              </span>
            </StatusBanner>
          )}
          <ol className="tower-floors" aria-label="NEXUS Tower floors">
            {state.tower.floors.map((floor) => {
              const busy = startingFloor === floor.floor;
              const bestText = floor.bestTotalCount
                ? `${copy.bestScorePrefix}${floor.bestCorrectCount ?? 0}/${floor.bestTotalCount}`
                : null;
              return (
                <li key={floor.floor} className={`card tower-floor is-${floor.status}`}>
                  <div className="tower-floor-info">
                    <div className="hstack">
                      <span className="pill">{copy.floorPrefix}{floor.floor}</span>
                      <span className="pill">{`${copy.requiresLvPrefix}${floor.requiredLevel}`}</span>
                      <span className={`tower-status is-${floor.status}`}>{statusLabel(floor, copy)}</span>
                    </div>
                    <h2 className="d d-md">{floor.title}</h2>
                    <p className="sm mute">{floor.description}</p>
                    {floor.lessonTitle && <p className="xs mute">{copy.floorChallengePrefix}{floor.lessonTitle}</p>}
                    {bestText && <p className="sm green">{bestText}</p>}
                  </div>
                  <div className="tower-floor-actions">
                    {!floor.unlocked && (
                      <button className="cb sm" type="button" disabled>
                        {copy.lockedBtnPrefix}{floor.requiredLevel})
                      </button>
                    )}
                    {floor.unlocked && floor.status === "in_progress" && floor.activeAttemptId && (
                      <Link className="cb gold sm" to={`/learn/attempts/${encodeURIComponent(floor.activeAttemptId)}`} state={{ from: "tower" }}>
                        {copy.continueFloor}
                      </Link>
                    )}
                    {floor.unlocked && floor.status === "cleared" && (
                      <>
                        {floor.lastSubmittedAttemptId && (
                          <Link className="cb sm" to={`/learn/attempts/${encodeURIComponent(floor.lastSubmittedAttemptId)}`} state={{ from: "tower" }}>
                            {copy.review}
                          </Link>
                        )}
                        <button
                          className="cb gold sm"
                          type="button"
                          disabled={busy || !floor.lessonId}
                          onClick={() => void handleStart(floor)}
                        >
                          {busy ? copy.starting : copy.replay}
                        </button>
                      </>
                    )}
                    {floor.unlocked && floor.status === "available" && (
                      <button
                        className="cb gold sm"
                        type="button"
                        disabled={busy || !floor.lessonId}
                        onClick={() => void handleStart(floor)}
                      >
                        {busy ? copy.starting : floor.lessonId ? copy.startFloor : copy.unavailable}
                      </button>
                    )}
                  </div>
                </li>
              );
            })}
          </ol>
        </>
      )}
    </section>
  );
}
