import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { readTower, startTowerFloor, type TowerFloor, type TowerState } from "./tower-api";

type State =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; tower: TowerState };

function statusLabel(floor: TowerFloor): string {
  switch (floor.status) {
    case "cleared":
      return "Floor Cleared";
    case "in_progress":
      return "Active Run";
    case "available":
      return "Access Granted";
    default:
      return `Locked · Requires Lv ${floor.requiredLevel}`;
  }
}

export function TowerPage() {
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
      navigate(`/learn/attempts/${encodeURIComponent(result.attemptId)}`);
    } catch (error) {
      setStartError(error instanceof ApiError && error.code === "FLOOR_LOCKED" ? error.message : describeError(error));
      setStartingFloor(null);
    }
  }

  return (
    <section className="tower-page" aria-labelledby="tower-heading">
      <div className="tower-header card">
        <div className="hstack">
          <Link className="pill" to="/learn/map">← District Map</Link>
          <span className="pill read">NEXUS Tower</span>
          {state.status === "ready" && (
            <span className="pill listen">Your Level: Lv {state.tower.level} ({state.tower.exp} EXP)</span>
          )}
        </div>
        <h1 className="d d-lg" id="tower-heading">NEXUS Tower Progression</h1>
        <p className="sm mute">
          Climb level-gated practice floors using the same learner level rule as Night City maps.
          Results are internal practice scores, not guaranteed official TOEIC outcomes.
        </p>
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
                Diagnostic scan not completed yet.{" "}
                <Link to="/learn/diagnosis">Complete NEXUS Diagnosis Scan</Link> to record your starting stage, or start Floor 1 below.
              </span>
            </StatusBanner>
          )}
          <ol className="tower-floors" aria-label="NEXUS Tower floors">
            {state.tower.floors.map((floor) => {
              const busy = startingFloor === floor.floor;
              const bestText = floor.bestTotalCount
                ? `Best internal score: ${floor.bestCorrectCount ?? 0}/${floor.bestTotalCount}`
                : null;
              return (
                <li key={floor.floor} className={`card tower-floor is-${floor.status}`}>
                  <div className="tower-floor-info">
                    <div className="hstack">
                      <span className="pill">Floor {floor.floor}</span>
                      <span className="pill">{`Requires Lv ${floor.requiredLevel}`}</span>
                      <span className={`tower-status is-${floor.status}`}>{statusLabel(floor)}</span>
                    </div>
                    <h2 className="d d-md">{floor.title}</h2>
                    <p className="sm mute">{floor.description}</p>
                    {floor.lessonTitle && <p className="xs mute">Floor Challenge: {floor.lessonTitle}</p>}
                    {bestText && <p className="sm green">{bestText}</p>}
                  </div>
                  <div className="tower-floor-actions">
                    {!floor.unlocked && (
                      <button className="cb sm" type="button" disabled>
                        Locked (Lv {floor.requiredLevel})
                      </button>
                    )}
                    {floor.unlocked && floor.status === "in_progress" && floor.activeAttemptId && (
                      <Link className="cb gold sm" to={`/learn/attempts/${encodeURIComponent(floor.activeAttemptId)}`}>
                        Continue Floor
                      </Link>
                    )}
                    {floor.unlocked && floor.status === "cleared" && (
                      <>
                        {floor.lastSubmittedAttemptId && (
                          <Link className="cb sm" to={`/learn/attempts/${encodeURIComponent(floor.lastSubmittedAttemptId)}`}>
                            Review
                          </Link>
                        )}
                        <button
                          className="cb gold sm"
                          type="button"
                          disabled={busy || !floor.lessonId}
                          onClick={() => void handleStart(floor)}
                        >
                          {busy ? "Starting…" : "Replay"}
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
                        {busy ? "Starting…" : floor.lessonId ? "Start Floor" : "Unavailable"}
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
