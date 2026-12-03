import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { DIRECTIONS, formatLabel, sectorForPart, sectorPath } from "../world/sectors";
import { getAttempt, getLesson, startAttempt, startPracticeSet, submitAttempt } from "./lesson-api";
import { AttemptFeedback } from "./AttemptFeedback";
import { gigSteps, type GigStep } from "./gig-steps";
import { orderedGroupResources, ResourceView } from "./QuestionGroup";
import { Question } from "./Question";
import type { AttemptPublic, QuestionPublic } from "./types";
import { useAttempt } from "./useAttempt";
import { SaveVocabularyModal } from "../vocabulary/SaveVocabularyModal";
import { extractSelectionContext } from "../vocabulary/selection-context";
import type { VocabularyPrefill } from "../vocabulary/types";
import { canSaveVocabularyInContext } from "../vocabulary/validation";
import { mediaKey, releaseAttemptMedia, takeMedia } from "./prepared-attempt-media";
import type { ReadyMedia } from "./media-readiness";

type LoadState = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; attempt: AttemptPublic };

interface GigMeta {
  title: string;
  description: string;
}

function gigContext(attempt: AttemptPublic, steps: GigStep[]) {
  const part = steps[0]?.group.toeicPart ?? 0;
  const sector = sectorForPart(part);
  if (attempt.kind === "diagnostic") return { sector, place: "NEXUS Tower", exit: "/learn/diagnosis", host: "ben" };
  const zone = attempt.practicePlacement?.locationId;
  const exit = sector ? sectorPath(sector.part) + (zone ? `?locationId=${encodeURIComponent(zone)}` : "") : "/learn/map";
  return { sector, place: sector?.name ?? "Night City", exit, host: sector?.host ?? "rook" };
}

function GigScene({ initial, meta, media }: { initial: AttemptPublic; meta: GigMeta | null; media?: Map<string, ReadyMedia> }) {
  usePrototypeArt();
  const navigate = useNavigate();
  const [attempt, setAttempt] = useState(initial);
  const [index, setIndex] = useState(0);
  const [choices, setChoices] = useState<Record<string, string>>({});
  const [skipped, setSkipped] = useState<Record<string, boolean>>({});
  const [submitting, setSubmitting] = useState(false);
  const [replaying, setReplaying] = useState(false);
  const [message, setMessage] = useState("");
  const [savePrefill, setSavePrefill] = useState<VocabularyPrefill | null>(null);
  const [savedNotice, setSavedNotice] = useState("");
  const [uncertainSubmission, setUncertainSubmission] = useState(false);
  const questionRef = useRef<HTMLDivElement>(null);
  const allowSaveVocab = canSaveVocabularyInContext(attempt.kind === "lesson" ? "practice_lesson" : "placement_test");
  const { answers, pendingCount, save, retry, flush } = useAttempt(attempt);
  const steps = useMemo(() => gigSteps(attempt.groups), [attempt.groups]);
  const context = gigContext(attempt, steps);
  const title = attempt.practicePlacement?.title ?? meta?.title ?? (attempt.kind === "diagnostic" ? "NEXUS intake scan" : "Gig");
  function leave() {
    if (window.confirm("Leave this attempt? Confirmed answers will be available when you return.")) navigate(context.exit);
  }

  useEffect(() => setAttempt(initial), [initial]);
  useEffect(() => questionRef.current?.focus(), [index]);
  useEffect(() => {
    if (attempt.status === "submitted" && media) releaseAttemptMedia(attempt.id);
  }, [attempt.status, attempt.id, media]);

  async function replay() {
    setReplaying(true);
    try {
      const placement = attempt.practicePlacement;
      const next = (await (placement
        ? startPracticeSet(placement.locationId, placement.placementId)
        : startAttempt(attempt.targetId))).data;
      navigate(`/learn/attempts/${next.id}`);
    } catch (error) {
      setMessage(describeError(error));
      setReplaying(false);
    }
  }

  if (attempt.status === "submitted") {
    return (
      <div className="gig-result-screen">
        <AttemptFeedback attempt={attempt} title={title} place={context.place} actions={
          <>
            <Link className="cb" to={context.exit}>Back to {context.place}</Link>
            {attempt.kind === "lesson" && (attempt.practicePlacement
              ? <button className="cb gold" type="button" disabled={replaying} onClick={() => void replay()}>{replaying ? "Starting…" : "Replay gig"}</button>
              : <Link className="cb gold" to={`/learn/lessons/${encodeURIComponent(attempt.targetId)}`}>Replay gig</Link>)}
          </>
        } />
        {message && <StatusBanner kind="error">{message}</StatusBanner>}
      </div>
    );
  }
  const step = steps[index];
  if (!step) return <StatusBanner kind="error">This attempt has no questions. <Link to={context.exit}>Leave</Link></StatusBanner>;

  const { group, question } = step;
  const answer = answers[question.id];
  const selected = choices[question.id] ?? answer?.selectedOptionId;
  const locked = (q: QuestionPublic) => answers[q.id]?.status === "confirmed";
  const lockedCount = steps.filter((item) => locked(item.question)).length;
  const savedCount = steps.filter(({ question: item }) => answers[item.id]?.confirmedOptionId !== undefined).length;
  const failedCount = Object.values(answers).filter(({ status }) => status === "failed").length;
  const currentLocked = choices[question.id] === undefined && (locked(question) || answer?.status === "saving" || skipped[question.id]);
  const isLast = index === steps.length - 1;
  const unanswered = steps.length - lockedCount;
  const resources = orderedGroupResources(group);
  const visibleSteps = group.toeicPart === 3 || group.toeicPart === 4
    ? steps.filter((item) => item.group.id === group.id)
    : [step];

  function lock() {
    const visibleIds = new Set(visibleSteps.map((item) => item.question.id));
    for (const item of visibleSteps) {
      const id = item.question.id;
      const option = choices[id] ?? answers[id]?.selectedOptionId;
      if (option && (choices[id] !== undefined || answers[id]?.status !== "confirmed")) save(id, option);
      if (!option) setSkipped((current) => ({ ...current, [id]: true }));
    }
    setChoices((current) => Object.fromEntries(Object.entries(current).filter(([id]) => !visibleIds.has(id))));
    if (!isLast) setIndex(index + 1);
  }

  async function submit() {
    setSubmitting(true);
    setMessage("");
    if (!(await flush())) {
      setMessage("Some answers are not saved. Retry them before submitting.");
      setSubmitting(false);
      return;
    }
    try {
      const result = (await submitAttempt(attempt.id)).data;
      setAttempt({ ...attempt, status: "submitted", submittedAt: new Date().toISOString(), result });
    } catch (error) {
      if (error instanceof ApiError && error.isNetwork) {
        try {
          const recovered = (await getAttempt(attempt.id)).data;
          if (recovered.status === "submitted") {
            setAttempt(recovered);
            return;
          }
        } catch {
          // Preserve the original uncertain-network message below.
        }
        setMessage("Submission status is uncertain. Reconnect and use “Check server status” before trying again.");
        setUncertainSubmission(true);
      } else {
        setMessage(describeError(error));
      }
      setSubmitting(false);
    }
  }

  async function checkStatus() {
    try {
      const { data } = await getAttempt(attempt.id);
      setUncertainSubmission(false);
      if (data.status === "submitted") setAttempt(data);
      else setMessage("The attempt is still open. You can continue or submit again.");
    } catch (error) {
      setMessage(describeError(error));
    }
  }

  return (
    <div className="gig-scene">
      <header className="topnav gig-topnav">
        <button type="button" className="logo text-button" onClick={leave} aria-label={`Back to ${context.place}`}><canvas data-art="bird" aria-hidden="true" /></button>
        <div className="crumb">{context.place} / <b>{title}</b></div>
        <div className="meter green gig-meter" role="progressbar" aria-label="Answers saved" aria-valuemin={0} aria-valuemax={steps.length} aria-valuenow={savedCount}>
          <i style={{ width: `${(savedCount / steps.length) * 100}%` }} />
        </div>
        <span className="sm mute" aria-live="polite">Q {index + 1} / {steps.length}{pendingCount > 0 ? " · saving…" : ""}</span>
        {failedCount > 0 && <span role="status">{failedCount} unsaved {failedCount === 1 ? "answer" : "answers"}</span>}
        <span className="spacer" />
        <button type="button" className="cb sm" onClick={leave}>Leave</button>
      </header>
      <div className="gig-split">
        <aside className="pane" aria-label="Gig briefing">
          <div className="pane-h">{attempt.kind === "diagnostic" ? "Diagnostic scan" : `Part ${group.toeicPart} gig`}</div>
          <div className="pane-b">
            <h1 className="d d-md gig-title">{title}</h1>
            <p className="gig-format green"># Part {group.toeicPart} · {formatLabel(group.format)}</p>
            {meta?.description && <p className="sm">{meta.description}</p>}
          </div>
          <div className="pane-h">Your task</div>
          <div className="pane-b vstack sm">
            <div className="hstack"><span className={`box${savedCount === steps.length ? " on" : ""}`} aria-hidden="true" />Answers saved <span className="mute" aria-live="polite">({savedCount} / {steps.length})</span></div>
            <div className="hstack"><span className="box" aria-hidden="true" />Submit the gig for grading</div>
          </div>
          <div className="pane-h">Questions</div>
          <div className="pane-b">
            <nav className="qgrid" aria-label="Questions">
              {steps.map((item, position) => (
                <button key={item.question.id} type="button" className={`${locked(item.question) ? "a" : ""}${position === index ? " c" : ""}`}
                  aria-current={position === index ? "step" : undefined} aria-label={`Question ${position + 1}${locked(item.question) ? ", locked" : ""}`}
                  onClick={() => setIndex(position)}>{position + 1}</button>
              ))}
            </nav>
          </div>
        </aside>
        <div className="gig-stage">
          <div className="crop gig-world">
            <canvas data-world="scene" aria-hidden="true" />
            <div className="gig-world-shade" />
            <div className="hud-glass gig-dialog">
              <div className="gig-portrait"><canvas data-person={context.host} data-scale="6" aria-hidden="true" /></div>
              <div className="gig-speaker"><span className="ribbon"><span>{context.place.toUpperCase()}</span></span></div>
              <p className="gig-line">“{group.instructions || DIRECTIONS[group.format]}”</p>
            </div>
          </div>
          <div className="gig-question" data-toeic-part={group.toeicPart}>
            {message && <StatusBanner kind={uncertainSubmission ? "warning" : "info"}>{message} {uncertainSubmission &&
              <button className="btn btn-small" type="button" onClick={() => void checkStatus()}>Check server status</button>}</StatusBanner>}
            {resources.length > 0 && (
              <div className={`group-resources resources-${group.format.toLowerCase()}`}>
                {resources.map((resource) => <ResourceView key={`${resource.id}@${resource.version}`} resource={resource} attemptId={attempt.id} groupId={group.id} playbackPolicy={attempt.playbackPolicy} preparedURL={media?.get(mediaKey(resource.id, resource.version))?.objectURL} />)}
              </div>
            )}
            <div className="gig-items">
              {visibleSteps.map((item) => {
                const itemIndex = steps.indexOf(item);
                const itemId = item.question.id;
                const saved = answers[itemId];
                const draft = choices[itemId];
                const isSelectedItem = itemIndex === index;
                return (
                  <div key={itemId} tabIndex={-1} ref={isSelectedItem ? questionRef : undefined}>
                    <Question
                      question={item.question}
                      displayNumber={itemIndex + 1}
                      answer={draft === undefined ? saved : { selectedOptionId: draft, status: "idle" }}
                      disabled={submitting}
                      onAnswer={(questionId, optionId) => {
                        setChoices((current) => ({ ...current, [questionId]: optionId }));
                        setSkipped((current) => ({ ...current, [questionId]: false }));
                        setIndex(itemIndex);
                      }}
                      onRetry={retry}
                    />
                    {allowSaveVocab && isSelectedItem && (
                      <div className="vocab-trigger-bar">
                        <button
                          className="cb sm"
                          type="button"
                          onClick={() => {
                            const { word, sentence } = extractSelectionContext();
                            setSavePrefill({
                              word,
                              attemptId: attempt.id,
                              lessonId: attempt.targetId,
                              questionId: item.question.id,
                              sourceType: "question",
                              lessonTitle: title,
                              toeicPart: group.toeicPart,
                              contextText: sentence || item.question.prompt || item.question.instructions || "",
                            });
                          }}
                        >
                          Save Word
                        </button>
                        {savedNotice && <span className="vocab-saved-toast xs" role="status">{savedNotice}</span>}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      </div>
      <footer className="bottombar">
        <div><div className="gig-bottom-title">{title}</div><div className="xs mute">{context.place} · Part {group.toeicPart}</div></div>
        <span className="spacer" />
        <button className="cb sm" type="button" disabled={index === 0} onClick={() => setIndex(index - 1)}>Previous</button>
        {!currentLocked && <button className="cb gold" type="button" disabled={submitting} onClick={lock}>Lock answer</button>}
        {!currentLocked && !selected && !isLast && <button className="cb" type="button" disabled={submitting} onClick={() => setIndex(index + 1)}>Skip question</button>}
        {currentLocked && !isLast && <button className="cb" type="button" onClick={() => setIndex(index + 1)}>Next</button>}
        {isLast && currentLocked && (
          <button className="cb gold" type="button" disabled={submitting || pendingCount > 0 || uncertainSubmission} onClick={() => void submit()}>
            {submitting ? "Submitting…" : unanswered > 0 ? `Submit gig (${unanswered} unanswered)` : "Submit gig"}
          </button>
        )}
      </footer>
      {allowSaveVocab && savePrefill && (
        <SaveVocabularyModal
          open={true}
          prefill={savePrefill}
          onClose={() => setSavePrefill(null)}
          onSaved={(item) => setSavedNotice(`Saved “${item.word}” to Vocabulary Notebook.`)}
        />
      )}
    </div>
  );
}

export function AttemptStudy() {
  const { attemptId = "" } = useParams();
  const [media] = useState(() => takeMedia(attemptId));
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [meta, setMeta] = useState<GigMeta | null>(null);
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      const attempt = (await getAttempt(attemptId)).data;
      setState({ status: "ready", attempt });
      setMeta(null);
      if (attempt.kind === "lesson" && !attempt.practicePlacement) {
        // Titles are presentation only; an archived lesson still leaves its attempt playable.
        getLesson(attempt.targetId).then((lesson) => setMeta({ title: lesson.data.title, description: lesson.data.description }), () => setMeta(null));
      }
    } catch (error) {
      const denied = error instanceof ApiError && error.status === 404;
      setState({ status: "error", message: denied ? "This attempt does not exist or belongs to another learner." : describeError(error) });
    }
  }, [attemptId]);
  useEffect(() => void load(), [load]);
  useEffect(() => {
    takeMedia(attemptId);
    return () => { if (media) releaseAttemptMedia(attemptId); };
  }, [attemptId, media]);
  if (state.status === "loading") return <main className="app-main" id="main"><StatusBanner kind="info">Loading your saved attempt…</StatusBanner></main>;
  if (state.status === "error") return <main className="app-main" id="main"><StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner><Link to="/learn/map">Return to the map</Link></main>;
  return <main id="main"><GigScene key={`${state.attempt.id}:${state.attempt.status}`} initial={state.attempt} meta={meta} media={media} /></main>;
}
