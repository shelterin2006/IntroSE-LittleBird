import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { readProfile, type ProfileOverview } from "../profile/profile-api";
import { formatAccuracy } from "../profile/profile-validation";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { listLessons, prepareNexus, startPreparedNexus, startSampleDiagnostic } from "../lessons/lesson-api";

import { prepareMedia, releaseMedia, type Preparation, type ReadyMedia } from "../lessons/media-readiness";

type State = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; profile: ProfileOverview };

export function DiagnosisPage() {
  usePrototypeArt();
  const navigate = useNavigate();
  const [state, setState] = useState<State>({ status: "loading" });
  const [startState, setStartState] = useState<{ pending: boolean; error: string | null }>({ pending: false, error: null });
  const cache = useRef(new Map<string, ReadyMedia>());
  const controller = useRef<AbortController | undefined>(undefined);
  const [prepared, setPrepared] = useState<Preparation>();
  const [preparing, setPreparing] = useState(false);
  const [preparationError, setPreparationError] = useState("");
  const [mediaProgress, setMediaProgress] = useState({ loaded: 0, total: 0 });
  useEffect(() => {
    const owned = cache.current;
    return () => {
      controller.current?.abort();
      releaseMedia(owned);
    };
  }, []);

  async function prepareDefault() {
    controller.current?.abort();
    const run = new AbortController();
    controller.current = run;
    setPreparing(true);
    setPrepared(undefined);
    setPreparationError("");
    setMediaProgress({ loaded: 0, total: 0 });
    try {
      const { data } = await prepareNexus();
      run.signal.throwIfAborted();
      if (data.target.kind !== "diagnostic" || data.activityKind !== "diagnostic") throw new Error("Invalid assessment preparation.");
      await prepareMedia(data.resources, data.limits, cache.current, run.signal, (loaded, total) => setMediaProgress({ loaded, total }));
      if (!run.signal.aborted) setPrepared(data);
    } catch (error) {
      if (!run.signal.aborted) setPreparationError(describeError(error));
    } finally {
      if (!run.signal.aborted) setPreparing(false);
    }
  }

  async function startDefault() {
    if (!prepared || startState.pending) return;
    if (prepared.resources.some(({ expiresAt }) => expiresAt !== undefined && !(Date.parse(expiresAt) > Date.now()))) {
      setPrepared(undefined);
      setPreparationError("Media authorization expired. Prepare the assessment again.");
      return;
    }
    setStartState({ pending: true, error: null });
    try {
      const { data } = await startPreparedNexus(prepared.target.id, prepared.target.version);
      navigate(`/learn/attempts/${data.id}`);
    } catch (error) {
      if (error instanceof ApiError && error.code === "STALE_VERSION") {
        setPrepared(undefined);
        releaseMedia(cache.current);
      }
      setStartState({ pending: false, error: describeError(error) });
    }
  }

  const load = useCallback(async () => {
    setState({ status: "loading" });
    try { setState({ status: "ready", profile: await readProfile() }); }
    catch (error) { setState({ status: "error", message: describeError(error) }); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  const startScan = useCallback(async () => {
    setStartState({ pending: true, error: null });
    try {
      const lessons = (await listLessons(1, 100)).data;
      const listening = lessons.find((lesson) => !lesson.teachingOnly && lesson.skill === "listening");
      const reading = lessons.find((lesson) => !lesson.teachingOnly && lesson.skill === "reading");
      if (!listening || !reading) throw new Error("The sample scan needs one published Listening lesson and one published Reading lesson.");
      const attempt = (await startSampleDiagnostic(listening.id, reading.id)).data;
      navigate(`/learn/attempts/${attempt.id}`);
    } catch (error) {
      setStartState({ pending: false, error: describeError(error) });
    }
  }, [navigate]);

  if (state.status === "loading") return <StatusBanner kind="info">Connecting to the City Gate…</StatusBanner>;
  if (state.status === "error") return <StatusBanner kind="error">{state.message} <button className="cb sm" onClick={() => void load()}>Retry</button></StatusBanner>;
  const result = state.profile.diagnostic;
  return (
    <section className="diagnosis-screen">
      <div className="diagnosis-officer card">
        <div className="panel-ornate diagnosis-portrait"><canvas data-person="ben" data-scale="7" /></div>
        <p className="xs gold">City Gate · NEXUS intake</p><h1 className="d d-lg">Diagnosis Scan</h1>
        <p>Officer Ben checks Listening and Reading evidence. Answers are saved by FG04 and placement is calculated by the FG03 adapter on the server.</p>
        <div className="vstack sm diagnosis-rules"><span><b>Listening</b> · restricted playback</span><span><b>Reading</b> · immutable question membership</span><span><b>Result</b> · server-authoritative only</span></div>
      </div>
      <div className="diagnosis-console panel">
        {result.status === "submitted" ? <>
          <p className="xs green">SCAN COMPLETE</p><h2 className="d d-md">NEXUS evidence verified</h2>
          <div className="diagnosis-score"><strong>{formatAccuracy(result.accuracy)}</strong><span>{result.correctCount} / {result.totalCount} correct</span></div>
          <div className="result-section"><h3>Starting stage</h3><p className="d d-sm gold">{result.startingStage?.replaceAll("_", " ")}</p><p>Focus: {result.weakSkills.length ? result.weakSkills.join(", ") : "no weak skill identified"}</p><p className="mono muted">Scoring rule {result.scoringVersion}</p></div>
          <Link className="cb gold" to="/learn/profile">Open Hero sheet</Link>
        </> : <>
          <p className="xs gold">SCAN REQUIRED</p><h2 className="d d-md">Your first NEXUS rating</h2>
          <p>This sample composes published Listening and Reading lessons into a real diagnostic attempt. FG03 calculates the placement after submission.</p>
          <StatusBanner kind="warning">No completed diagnostic attempt was found. Start the sample scan to create a real FG03 diagnostic attempt.</StatusBanner>
          <div className="actions">
            <button className="cb gold" type="button" disabled={preparing || startState.pending} onClick={() => void prepareDefault()}>
              {preparing ? "Preparing media..." : prepared ? "Refresh NEXUS" : "Prepare NEXUS"}
            </button>
            <button className="cb" type="button" disabled={!prepared || preparing || startState.pending} onClick={() => void startDefault()}>Start NEXUS</button>
          </div>
          {preparing && mediaProgress.total > 0 && <p role="status">{mediaProgress.loaded} of {mediaProgress.total} media ready</p>}
          {preparationError && <StatusBanner kind="error">{preparationError}</StatusBanner>}
          {startState.error && <StatusBanner kind="error">{startState.error}</StatusBanner>}
          <button className="cb gold" type="button" disabled={startState.pending} onClick={() => void startScan()}>
            {startState.pending ? "Preparing NEXUS scan..." : "Enter the training sectors"}
          </button>
          <Link className="cb" to="/learn/map">Return to map</Link>
        </>}
      </div>
    </section>
  );
}
