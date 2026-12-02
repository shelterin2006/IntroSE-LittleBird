import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { DIRECTIONS, formatLabel, sectorForPart, sectorPath } from "../world/sectors";
import { getAttempt, getLesson, startAttempt, submitAttempt } from "./lesson-api";
import { AttemptFeedback } from "./AttemptFeedback";
import { gigSteps, type GigStep } from "./gig-steps";
import { ResourceView } from "./QuestionGroup";
import type { AttemptPublic, QuestionPublic } from "./types";
import { useAttempt } from "./useAttempt";
import { SaveVocabularyModal } from "../vocabulary/SaveVocabularyModal";
import type { VocabularyPrefill } from "../vocabulary/types";
import { canSaveVocabularyInContext } from "../vocabulary/validation";

type LoadState = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; attempt: AttemptPublic };

interface GigMeta {
  title: string;
  description: string;
}

function gigContext(attempt: AttemptPublic, steps: GigStep[]) {
  const part = steps[0]?.group.toeicPart ?? 0;
  const sector = sectorForPart(part);
  if (attempt.kind === "diagnostic") return { sector, place: "NEXUS Tower", exit: "/learn/diagnosis", host: "ben" };
  return { sector, place: sector?.name ?? "Night City", exit: sector ? sectorPath(sector.part) : "/learn/map", host: sector?.host ?? "rook" };
}

function GigScene({ initial, meta, onReload }: { initial: AttemptPublic; meta: GigMeta | null; onReload: () => Promise<void> }) {
  usePrototypeArt();
  const navigate = useNavigate();
  const [attempt, setAttempt] = useState(initial);
  const [index, setIndex] = useState(0);
  const [choices, setChoices] = useState<Record<string, string>>({});
  const [submitting, setSubmitting] = useState(false);
  const [replaying, setReplaying] = useState(false);
  const [message, setMessage] = useState("");
  const [savePrefill, setSavePrefill] = useState<VocabularyPrefill | null>(null);
  const [savedNotice, setSavedNotice] = useState("");
  const questionRef = useRef<HTMLHeadingElement>(null);
  const allowSaveVocab = canSaveVocabularyInContext(attempt.kind === "lesson" ? "practice_lesson" : "placement_test");
  const { answers, pendingCount, save, retry, flush } = useAttempt(attempt);
  const steps = useMemo(() => gigSteps(attempt.groups), [attempt.groups]);
  const context = gigContext(attempt, steps);
  const title = meta?.title ?? (attempt.kind === "diagnostic" ? "NEXUS intake scan" : "Gig");

  useEffect(() => setAttempt(initial), [initial]);
  useEffect(() => questionRef.current?.focus(), [index]);

  async function replay() {
    setReplaying(true);
    try {
      const next = (await startAttempt(attempt.targetId)).data;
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
            {attempt.kind === "lesson" && <button className="cb gold" type="button" disabled={replaying} onClick={() => void replay()}>{replaying ? "Starting…" : "Replay gig"}</button>}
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
  const locked = (q: QuestionPublic) => Boolean(answers[q.id]?.confirmedOptionId) || answers[q.id]?.status === "saving";
  const lockedCount = steps.filter((item) => locked(item.question)).length;
  const currentLocked = locked(question) && (choices[question.id] === undefined || choices[question.id] === answer?.selectedOptionId);
  const isLast = index === steps.length - 1;
  const unanswered = steps.length - lockedCount;
  const resources = [...group.resources].sort((a, b) => a.order - b.order);
  const prompt = question.prompt || (question.toeicPart <= 2 ? "Listen, then choose the best answer." : "Choose the best answer.");

  function lock() {
    if (!selected) return;
    save(question.id, selected);
    setChoices(({ [question.id]: _, ...rest }) => rest);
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
      } else {
        setMessage(describeError(error));
      }
      setSubmitting(false);
    }
  }

  return (
    <div className="gig-scene">
      <header className="topnav gig-topnav">
        <Link className="logo" to={context.exit} aria-label={`Back to ${context.place}`}><canvas data-art="bird" aria-hidden="true" /></Link>
        <div className="crumb">{context.place} / <b>{title}</b></div>
        <div className="meter green gig-meter" role="progressbar" aria-label="Answers locked" aria-valuemin={0} aria-valuemax={steps.length} aria-valuenow={lockedCount}>
          <i style={{ width: `${(lockedCount / steps.length) * 100}%` }} />
        </div>
        <span className="sm mute" aria-live="polite">Q {index + 1} / {steps.length}{pendingCount > 0 ? " · saving…" : ""}</span>
        <span className="spacer" />
        <Link className="cb sm" to={context.exit}>Esc · Leave</Link>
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
            <div className="hstack"><span className={`box${unanswered === 0 ? " on" : ""}`} aria-hidden="true" />Lock {steps.length} answer{steps.length === 1 ? "" : "s"} <span className="mute">({lockedCount} / {steps.length})</span></div>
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
          <div className="gig-question">
            {message && <StatusBanner kind="error">{message} <button className="btn btn-small" onClick={() => void onReload()}>Check server status</button></StatusBanner>}
            {resources.length > 0 && (
              <div className={`group-resources resources-${group.format.toLowerCase()}`}>
                {resources.map((resource) => <ResourceView key={`${resource.id}@${resource.version}`} resource={resource} attemptId={attempt.id} playbackPolicy={attempt.playbackPolicy} />)}
              </div>
            )}
            <h2 className="gig-q" id={`question-${question.id}`} tabIndex={-1} ref={questionRef}>
              <span className="d d-sm gold">Q{index + 1}</span>
              <span>{prompt}{question.blankRef && <span className="blank-marker" aria-label={`Blank ${question.blankRef}`}> ___ </span>}</span>
            </h2>
            {allowSaveVocab && (
              <div className="vocab-trigger-bar">
                <button
                  className="cb sm"
                  type="button"
                  onClick={() => {
                    const selectedText = typeof window !== "undefined" ? window.getSelection()?.toString().trim() : "";
                    setSavePrefill({
                      word: selectedText || undefined,
                      lessonId: attempt.targetId,
                      questionId: question.id,
                      sourceType: "question",
                      lessonTitle: title,
                      toeicPart: group.toeicPart,
                      contextText: prompt,
                    });
                  }}
                >
                  Save Word
                </button>
                {savedNotice && <span className="vocab-saved-toast xs" role="status">{savedNotice}</span>}
              </div>
            )}
            {question.instructions && <p className="sm mute">{question.instructions}</p>}
            <div role="radiogroup" aria-labelledby={`question-${question.id}`}>
              {question.options.map((option) => (
                <button key={option.id} type="button" role="radio" aria-checked={selected === option.id}
                  className={`opt${selected === option.id ? " sel" : ""}`} onClick={() => setChoices((current) => ({ ...current, [question.id]: option.id }))}>
                  <span className="k">{option.label}</span><span>{option.text ?? ""}</span>
                </button>
              ))}
            </div>
            {answer && (
              <div className={`save-state save-${answer.status}`} role="status" aria-live="polite">
                {answer.status === "saving" && "Saving…"}
                {answer.status === "confirmed" && "Locked and saved"}
                {answer.status === "failed" && <><span>{answer.message ?? "Not saved."}</span> <button className="text-button" type="button" onClick={() => retry(question.id)}>Retry save</button></>}
              </div>
            )}
          </div>
        </div>
      </div>
      <footer className="bottombar">
        <div><div className="gig-bottom-title">{title}</div><div className="xs mute">{context.place} · Part {group.toeicPart}</div></div>
        <span className="spacer" />
        <button className="cb sm" type="button" disabled={index === 0} onClick={() => setIndex(index - 1)}>Previous</button>
        {!currentLocked && <button className="cb gold" type="button" disabled={!selected} onClick={lock}>Lock answer</button>}
        {currentLocked && !isLast && <button className="cb" type="button" onClick={() => setIndex(index + 1)}>Next</button>}
        {isLast && currentLocked && (
          <button className="cb gold" type="button" disabled={submitting || pendingCount > 0} onClick={() => void submit()}>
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
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [meta, setMeta] = useState<GigMeta | null>(null);
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      const attempt = (await getAttempt(attemptId)).data;
      setState({ status: "ready", attempt });
      if (attempt.kind === "lesson") {
        // Titles are presentation only; an archived lesson still leaves its attempt playable.
        getLesson(attempt.targetId).then((lesson) => setMeta({ title: lesson.data.title, description: lesson.data.description }), () => setMeta(null));
      }
    } catch (error) {
      const denied = error instanceof ApiError && error.status === 404;
      setState({ status: "error", message: denied ? "This attempt does not exist or belongs to another learner." : describeError(error) });
    }
  }, [attemptId]);
  useEffect(() => void load(), [load]);
  if (state.status === "loading") return <main className="app-main" id="main"><StatusBanner kind="info">Loading your saved attempt…</StatusBanner></main>;
  if (state.status === "error") return <main className="app-main" id="main"><StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner><Link to="/learn/map">Return to the map</Link></main>;
  return <main id="main"><GigScene key={`${state.attempt.id}:${state.attempt.status}`} initial={state.attempt} meta={meta} onReload={load} /></main>;
}
