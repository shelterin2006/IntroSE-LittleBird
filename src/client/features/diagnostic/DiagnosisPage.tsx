import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { readProfile, type ProfileOverview } from "../profile/profile-api";
import { formatAccuracy } from "../profile/profile-validation";
import { usePrototypeArt } from "../prototype/use-prototype-art";

type State = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; profile: ProfileOverview };

export function DiagnosisPage() {
  usePrototypeArt();
  const [state, setState] = useState<State>({ status: "loading" });
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try { setState({ status: "ready", profile: await readProfile() }); }
    catch (error) { setState({ status: "error", message: describeError(error) }); }
  }, []);
  useEffect(() => { void load(); }, [load]);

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
          <p>The UI is connected to your durable FG03 result. A current reviewed diagnostic definition must be published before an attempt can start.</p>
          <StatusBanner kind="warning">No completed diagnostic attempt was found. Existing FG04 lesson gigs remain available while the diagnostic definition is prepared.</StatusBanner>
          <Link className="cb gold" to="/learn/lessons">Enter the training sectors</Link>
        </>}
      </div>
    </section>
  );
}
