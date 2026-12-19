import { useCallback, useEffect, useRef, useState, type MouseEvent } from "react";
import { Link, useNavigate } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { localizedNexusCopy } from "../../shared/content-i18n";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { saveOnboarding } from "../onboarding/onboarding-api";
import { readProfile, type ProfileOverview } from "../profile/profile-api";
import { formatAccuracy } from "../profile/profile-validation";
import { CharacterPortrait } from "../world/art/PixelCanvas";
import { listLessons, prepareNexus, startPreparedNexus, startSampleDiagnostic } from "../lessons/lesson-api";

import { prepareMedia, releaseMedia, type Preparation, type ReadyMedia } from "../lessons/media-readiness";
import { handOffMedia } from "../lessons/prepared-attempt-media";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";

type State = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; profile: ProfileOverview };

export function DiagnosisPage() {
  const { lang } = useContentLanguage();
  const copy = localizedNexusCopy(lang);
  const navigate = useNavigate();
  const [state, setState] = useState<State>({ status: "loading" });
  const [startState, setStartState] = useState<{ pending: boolean; error: string | null }>({ pending: false, error: null });
  const cache = useRef(new Map<string, ReadyMedia>());
  const controller = useRef<AbortController | undefined>(undefined);
  const [prepared, setPrepared] = useState<Preparation>();
  const [preparing, setPreparing] = useState(false);
  const [preparationError, setPreparationError] = useState("");
  const [mediaProgress, setMediaProgress] = useState({ loaded: 0, total: 0 });
  const [deferring, setDeferring] = useState(false);
  useEffect(() => {
    const owned = cache.current;
    return () => {
      controller.current?.abort();
      if (cache.current === owned) releaseMedia(owned);
    };
  }, []);

  async function prepareDefault() {
    controller.current?.abort();
    const run = new AbortController();
    controller.current = run;
    setPreparing(true);
    setPrepared(undefined);
    setPreparationError("");
    setStartState({ pending: false, error: null });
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
      handOffMedia(data.id, cache.current);
      cache.current = new Map();
      navigate(`/learn/attempts/${data.id}`);
    } catch (error) {
      if (error instanceof ApiError && error.code === "STALE_VERSION") {
        setPrepared(undefined);
        releaseMedia(cache.current);
      }
      setStartState({ pending: false, error: error instanceof ApiError && error.code === "STALE_VERSION"
        ? "The assessment changed. Prepare the current version to continue."
        : describeError(error) });
    }
  }

  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      setState({ status: "ready", profile: await readProfile() });
    }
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

  const deferToMap = useCallback(async (event: MouseEvent<HTMLAnchorElement>) => {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    if (state.status !== "ready") return;
    const goals = state.profile.goals;
    if (!goals || goals.assessmentSkipped) return;
    event.preventDefault();
    if (deferring) return;
    setDeferring(true);
    try {
      await saveOnboarding({
        dailyStudyMinutes: goals.dailyStudyMinutes,
        learningMotivation: goals.learningMotivation,
        targetScore: goals.targetScore,
        examDate: goals.examDate ?? undefined,
        assessmentSkipped: true,
      });
    } catch {
      // Do not trap the learner if persisting the defer state fails.
    } finally {
      setDeferring(false);
      navigate("/learn/map");
    }
  }, [deferring, navigate, state]);

  if (state.status === "loading") return <WorldLoadingScreen label="Entering NEXUS Tower…" />;
  if (state.status === "error") return <StatusBanner kind="error">
    <span>{state.message}</span>
    <button className="cb sm" onClick={() => void load()}>Retry</button>
  </StatusBanner>;
  const result = state.profile.nexusDiagnostic;
  const activeAttempt = result?.activeAttempt ?? state.profile.diagnostic.activeAttempt;
  const deferred = Boolean(state.profile.goals?.assessmentSkipped);
  return (
    <section className="diagnosis-screen">
      {preparing && <div className="media-wait" role="status" aria-live="polite">
        <div className="media-wait-panel panel"><span className="media-wait-spinner" aria-hidden="true" />
          <h2>Preparing NEXUS</h2><p>{mediaProgress.total ? `Checking media: ${mediaProgress.loaded} of ${mediaProgress.total} ready` : "Loading assessment media..."}</p>
        </div>
      </div>}
      <div className="diagnosis-officer card">
        <div className="panel-ornate diagnosis-portrait"><CharacterPortrait who="ben" scale={7} aria-hidden="true" /></div>
        <p className="xs gold">{copy.cityGateEyebrow}</p><h1 className="d d-lg">{copy.diagnosisScan}</h1>
        <p>{copy.diagnosisIntro}</p>
      </div>
      <div className="diagnosis-console panel">
        {result?.status === "submitted" ? <>
          <p className="xs green">{copy.scanComplete}</p><h2 className="d d-md">{copy.evidenceVerified}</h2>
          <div className="diagnosis-score"><strong>{formatAccuracy(result.accuracy)}</strong><span>{result.correctCount} / {result.totalCount}{copy.correctSuffix}</span></div>
          <div className="result-section"><h3>{copy.startingStage}</h3><p className="d d-sm gold">{result.startingStage?.replaceAll("_", " ")}</p><p>{copy.focusPrefix}{result.weakSkills.length ? result.weakSkills.join(", ") : copy.noWeakSkill}</p><p className="mono muted">{copy.scoringRulePrefix}{result.scoringVersion}</p></div>
          <div className="inline-actions">
            <Link className="cb gold" to="/learn/tower">{copy.enterNexusTower}</Link>
            <Link className="cb" to="/learn/profile">{copy.openHeroSheet}</Link>
            <Link className="cb" to="/learn/map">{copy.openDistrictMap}</Link>
          </div>
        </> : activeAttempt ? <>
          <p className="xs gold">{copy.scanInProgress}</p><h2 className="d d-md">{copy.resumeRating}</h2>
          <p>{copy.inProgressDiagnostic}</p>
          <div className="actions">
            <Link className="cb gold" to={`/learn/attempts/${encodeURIComponent(activeAttempt.id)}`}>{copy.resumeNexus}</Link>
          </div>
          <div className="inline-actions">
            <Link className="cb" to="/learn/map" onClick={(event) => void deferToMap(event)}>{copy.returnToMap}</Link>
          </div>
        </> : <>
          <p className="xs gold">{deferred ? copy.scanDeferred : copy.scanRequired}</p><h2 className="d d-md">{copy.firstRating}</h2>
          <p>{copy.noCompletedDiagnostic}</p>
          {deferred && <p className="diagnosis-status" role="status">{copy.deferredNotice}</p>}
          <div className="actions">
            <button className="cb gold" type="button" disabled={preparing || startState.pending || deferring} onClick={() => void prepareDefault()}>
              {preparing ? copy.preparingMedia : prepared ? copy.refreshNexus : copy.prepareNexus}
            </button>
            <button className="cb" type="button" disabled={!prepared || preparing || startState.pending || deferring} onClick={() => void startDefault()}>{copy.startNexus}</button>
          </div>
          {preparing && mediaProgress.total > 0 && <p className="diagnosis-status" role="status">{mediaProgress.loaded} of {mediaProgress.total} media ready</p>}
          {prepared && <p className="diagnosis-status" role="status">{prepared.questionCount !== undefined && `${prepared.questionCount}${copy.questionsSuffix}`}{copy.readyToStart}</p>}
          {preparationError && <StatusBanner kind="error">{preparationError}</StatusBanner>}
          {startState.error && <StatusBanner kind="error">{startState.error}</StatusBanner>}
          <div className="inline-actions">
            <button className="cb" type="button" disabled={preparing || startState.pending || deferring} onClick={() => void startScan()}>
              {copy.openLegacySample}
            </button>
            <Link className="cb" to="/learn/map" onClick={(event) => void deferToMap(event)}>{copy.returnToMap}</Link>
          </div>
        </>}
      </div>
    </section>
  );
}
