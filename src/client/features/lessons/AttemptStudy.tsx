import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Link, useLocation, useNavigate, useParams } from "react-router";
import { ApiError, describeError, type RequestScope } from "../../shared/api";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { CharacterPortrait, MapBackdrop, PixelIcon } from "../world/art/PixelCanvas";
import { clearQuestSubmitHint, questReturnPath, readQuestSubmitHint, storeQuestSubmitHint } from "../quests/quest-activity-reference";
import { submitDevQuest } from "../quests/quest-api";
import { QUEST_ATTEMPT_UNAVAILABLE, QuestAttemptVerificationError, readQuestAttemptReference, verifyQuestAttempt } from "../quests/quest-attempt-route";
import type { QuestAttemptContext } from "../quests/quest-contract-v0";
import { useQuestRequestScope } from "../quests/use-quest-request-scope";
import { DIRECTIONS, formatLabel, sectorForPart, sectorPath } from "../world/sectors";
import { getAttempt, getLesson, practiceStudyPath, submitAttempt } from "./lesson-api";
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
import { LessonTutorialDialog } from "./LessonTutorialDialog";

type LoadState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; attempt: AttemptPublic; binding?: QuestAttemptContext };

interface GigMeta {
  title: string;
  description: string;
}

function gigContext(attempt: AttemptPublic, steps: GigStep[], fromTower = false) {
  const part = steps[0]?.group.toeicPart ?? 0;
  const sector = sectorForPart(part);
  if (attempt.kind === "diagnostic") return { sector, place: "NEXUS Tower", exit: "/learn/diagnosis", host: "ben" as const };
  if (fromTower) return { sector, place: "NEXUS Tower", exit: "/learn/tower", host: "ben" as const };
  const zone = attempt.practicePlacement?.locationId;
  const exit = sector ? sectorPath(sector.part, zone) : "/learn/map";
  return { sector, place: sector?.name ?? "Night City", exit, host: sector?.host ?? ("rook" as const) };
}

interface GigSceneProps {
  initial: AttemptPublic;
  meta: GigMeta | null;
  media?: Map<string, ReadyMedia>;
  onBindingUnavailable: () => void;
  binding?: QuestAttemptContext;
  sessionSignal?: AbortSignal;
  createScope?: () => RequestScope;
}

function questAttemptUnavailable(error: unknown) {
  return error instanceof QuestAttemptVerificationError || (error instanceof ApiError && [403, 404].includes(error.status));
}

function attemptIndexKey(attemptId: string): string {
  return `littlebird:attempt-index:${attemptId}`;
}

function readStoredAttemptIndex(attemptId: string, stepCount: number): number {
  if (stepCount <= 0) return 0;
  try {
    const raw = sessionStorage.getItem(attemptIndexKey(attemptId));
    if (raw === null || !/^\d+$/.test(raw)) return 0;
    const parsed = Number.parseInt(raw, 10);
    if (!Number.isFinite(parsed) || parsed < 0) return 0;
    return Math.min(parsed, stepCount - 1);
  } catch {
    return 0;
  }
}

function writeStoredAttemptIndex(attemptId: string, index: number): void {
  try {
    sessionStorage.setItem(attemptIndexKey(attemptId), String(index));
  } catch {
    // Storage can be disabled.
  }
}

function clearStoredAttemptIndex(attemptId: string): void {
  try {
    sessionStorage.removeItem(attemptIndexKey(attemptId));
  } catch {
    // Storage can be disabled.
  }
}

function GigScene({ initial, meta, media, onBindingUnavailable, binding, sessionSignal, createScope }: GigSceneProps) {
  const navigate = useNavigate();
  const location = useLocation();
  const fromTower = !binding && (location.state as { from?: string } | null)?.from === "tower";
  const { lang } = useContentLanguage();
  const [attempt, setAttempt] = useState(initial);
  const [tutorialOpen, setTutorialOpen] = useState(false);
  const [index, setIndex] = useState(() =>
    initial.status === "in_progress" ? readStoredAttemptIndex(initial.id, gigSteps(initial.groups).length) : 0,
  );
  const [choices, setChoices] = useState<Record<string, string>>({});
  const [skipped, setSkipped] = useState<Record<string, boolean>>({});
  const [submitting, setSubmitting] = useState(false);
  const [message, setMessage] = useState("");
  const [savePrefill, setSavePrefill] = useState<VocabularyPrefill | null>(null);
  const [savedNotice, setSavedNotice] = useState("");
  const [submissionHint, setSubmissionHint] = useState(() =>
    Boolean(binding && initial.status === "in_progress" && (binding.submitPending || readQuestSubmitHint(sessionSignal, binding))));
  const [recoveryAllowed, setRecoveryAllowed] = useState(false);
  const [checking, setChecking] = useState(false);
  const submittingRef = useRef(false);
  const [uncertainSubmission, setUncertainSubmission] = useState(false);
  const questionRef = useRef<HTMLDivElement>(null);
  const allowSaveVocab = canSaveVocabularyInContext(attempt.kind === "lesson" ? "practice_lesson" : "placement_test");
  const { answers, pendingCount, save, retry, flush } = useAttempt(attempt, createScope);
  const steps = useMemo(() => gigSteps(attempt.groups), [attempt.groups]);
  const context = gigContext(attempt, steps, fromTower);
  const title = attempt.practicePlacement?.title ?? meta?.title ?? (attempt.kind === "diagnostic" ? "NEXUS intake scan" : "Gig");
  const returnToQuests = lang === "vi" ? "Về danh sách quest" : "Return to quests";
  let exit = context.exit;
  if (binding) {
    exit = attempt.status === "submitted" || submissionHint ? questReturnPath(binding, true) : "/learn/quests";
  }

  useEffect(() => setAttempt(initial), [initial]);
  useEffect(() => questionRef.current?.focus(), [index]);
  useEffect(() => {
    if (attempt.status === "submitted") {
      clearStoredAttemptIndex(attempt.id);
      return;
    }
    if (steps.length > 0) {
      writeStoredAttemptIndex(attempt.id, Math.min(Math.max(index, 0), steps.length - 1));
    }
  }, [attempt.id, attempt.status, index, steps.length]);
  useEffect(() => {
    if (attempt.status === "submitted" && media) releaseAttemptMedia(attempt.id);
  }, [attempt.status, attempt.id, media]);
  function leave() {
    if (window.confirm("Leave this attempt? Confirmed answers will be available when you return.")) {
      navigate(exit);
    }
  }

  if (attempt.status === "submitted") {
    return (
      <div className="gig-result-screen">
        <AttemptFeedback attempt={attempt} title={title} place={context.place} createScope={binding ? createScope : undefined} actions={
          <>
            {binding ? (
              <>
                <Link className="cb gold" to="/learn/quests">{returnToQuests}</Link>
                <Link className="cb" to={exit}>{lang === "vi" ? "Kiểm tra tiến độ quest" : "Check quest progress"}</Link>
              </>
            ) : <Link className="cb" to={exit}>Back to {context.place}</Link>}
            {attempt.kind === "lesson" && !binding && (attempt.practicePlacement
              ? <Link className="cb gold" to={practiceStudyPath(attempt.practicePlacement.locationId, attempt.practicePlacement.placementId)}>Replay gig</Link>
              : <Link className="cb gold" to={`/learn/lessons/${encodeURIComponent(attempt.targetId)}`}>Replay gig</Link>)}
          </>
        } />
        {binding && !attempt.result && <Link to={exit}>{returnToQuests}</Link>}
        {message && <StatusBanner kind="error">{message}</StatusBanner>}
      </div>
    );
  }
  const step = steps[index];
  if (!step) return <StatusBanner kind="error">This attempt has no questions. <Link to={exit}>{binding ? returnToQuests : "Leave"}</Link></StatusBanner>;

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
  const interactionDisabled = submitting || submissionHint;
  const resources = orderedGroupResources(group);
  const reading = group.toeicPart === 6 || group.toeicPart === 7;
  const visibleSteps = group.toeicPart === 3 || group.toeicPart === 4
    ? steps.filter((item) => item.group.id === group.id)
    : [step];

  function lock() {
    if (binding && (submitting || submissionHint)) return;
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

  async function readBoundAttempt(scope: RequestScope) {
    if (!binding) throw new QuestAttemptVerificationError();
    const { data } = await getAttempt(attempt.id, scope);
    verifyQuestAttempt(data, binding);
    if (scope.isCurrent() && data.status === "submitted") clearQuestSubmitHint(sessionSignal, binding);
    return data;
  }

  async function checkBoundAttempt() {
    const scope = createScope?.();
    if (!scope?.isCurrent() || checking || submittingRef.current) return;
    setChecking(true);
    setRecoveryAllowed(false);
    try {
      const recovered = await readBoundAttempt(scope);
      if (!scope.isCurrent()) return;
      setAttempt(recovered);
      setRecoveryAllowed(recovered.status === "in_progress");
      setMessage("");
    } catch (error) {
      if (!scope.isCurrent()) return;
      if (questAttemptUnavailable(error)) onBindingUnavailable();
      else setMessage("Could not verify the submission. Try checking again.");
    } finally {
      if (scope.isCurrent()) setChecking(false);
    }
  }

  async function submit() {
    const scope = createScope?.();
    if (submittingRef.current || checking || (scope && !scope.isCurrent()) || (binding && submissionHint && !recoveryAllowed)) return;
    submittingRef.current = true;
    setSubmitting(true);
    setMessage("");
    try {
      const saved = await flush();
      if (scope && !scope.isCurrent()) return;
      if (!saved) {
        setMessage("Some answers are not saved. Retry them before submitting.");
        return;
      }
      if (binding && scope) {
        storeQuestSubmitHint(sessionSignal, binding);
        setSubmissionHint(true);
        setRecoveryAllowed(false);
        const status = await submitDevQuest(binding, scope);
        if (!scope.isCurrent() || status === "pending") return;
        const recovered = await readBoundAttempt(scope);
        if (scope.isCurrent()) {
          if (recovered.status === "submitted") clearStoredAttemptIndex(attempt.id);
          setAttempt(recovered);
        }
        return;
      }
      const result = (await (scope ? submitAttempt(attempt.id, scope) : submitAttempt(attempt.id))).data;
      if (scope && !scope.isCurrent()) return;
      clearStoredAttemptIndex(attempt.id);
      setAttempt({ ...attempt, status: "submitted", submittedAt: new Date().toISOString(), result });
    } catch (error) {
      if (scope && !scope.isCurrent()) return;
      if (binding) {
        if (questAttemptUnavailable(error)) onBindingUnavailable();
        else setMessage("Could not verify the submission. Check server status or return to quests.");
        return;
      }
      if (error instanceof ApiError && error.isNetwork) {
        try {
          const recovered = (await (scope ? getAttempt(attempt.id, scope) : getAttempt(attempt.id))).data;
          if (scope && !scope.isCurrent()) return;
          if (recovered.status === "submitted") {
            setAttempt(recovered);
            return;
          }
        } catch {
          // Preserve the original uncertain-network message below.
        }
        if (scope && !scope.isCurrent()) return;
        setMessage("Submission status is uncertain. Reconnect and use “Check server status” before trying again.");
        setUncertainSubmission(true);
      } else {
        setMessage(describeError(error));
      }
    } finally {
      submittingRef.current = false;
      if (!scope || scope.isCurrent()) setSubmitting(false);
    }
  }

  async function checkStatus() {
    const scope = createScope?.();
    if (scope && !scope.isCurrent()) return;
    try {
      const { data } = await (scope ? getAttempt(attempt.id, scope) : getAttempt(attempt.id));
      if (scope && !scope.isCurrent()) return;
      setUncertainSubmission(false);
      if (data.status === "submitted") setAttempt(data);
      else setMessage("The attempt is still open. You can continue or submit again.");
    } catch (error) {
      if (!scope || scope.isCurrent()) setMessage(describeError(error));
    }
  }

  return (
    <div className="gig-scene">
      <header className="topnav gig-topnav">
        {binding ? (
          <Link className="logo" to={exit} aria-label="Go back to quests"><PixelIcon name="bird" aria-hidden="true" /></Link>
        ) : (
          <button type="button" className="logo text-button" onClick={leave} aria-label={`Back to ${context.place}`}><PixelIcon name="bird" aria-hidden="true" /></button>
        )}
        <div className="crumb">{context.place} / <b>{title}</b></div>
        <div className="meter green gig-meter" role="progressbar" aria-label="Answers saved" aria-valuemin={0} aria-valuemax={steps.length} aria-valuenow={savedCount}>
          <i style={{ width: `${(savedCount / steps.length) * 100}%` }} />
        </div>
        <span className="sm mute" aria-live="polite">Q {index + 1} / {steps.length}{pendingCount > 0 ? " · saving…" : ""}</span>
        {failedCount > 0 && <span role="status">{failedCount} unsaved {failedCount === 1 ? "answer" : "answers"}</span>}
        <span className="spacer" />
        {attempt.kind === "lesson" && (
          <button type="button" className="cb sm" onClick={() => setTutorialOpen(true)}>
            {lang === "vi" ? "Hướng dẫn" : "Tutorial"}
          </button>
        )}
        {binding ? <Link className="cb sm" to={exit}>{returnToQuests}</Link> :
          <button type="button" className="cb sm" onClick={leave}>Leave</button>}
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
            <MapBackdrop mapId="night-city" mode="scene" aria-hidden="true" />
            <div className="gig-world-shade" />
            <div className="hud-glass gig-panel">
              <div className="gig-portrait"><CharacterPortrait who={context.host} scale={6} aria-hidden="true" /></div>
              <div className="gig-speaker"><span className="ribbon"><span>{context.place.toUpperCase()}</span></span></div>
              <p key={group.id} className="gig-line" tabIndex={0}>“{group.instructions || DIRECTIONS[group.format]}”</p>
            </div>
          </div>
          <div className="gig-question" data-toeic-part={group.toeicPart}>
            {message && <StatusBanner kind={uncertainSubmission ? "warning" : "info"}>
              <span>{message}</span>
              {uncertainSubmission && <button className="btn btn-small" type="button" onClick={() => void checkStatus()}>Check server status</button>}
            </StatusBanner>}
            {binding && submissionHint && (
              <StatusBanner kind="warning">
                <span>Submission confirmation is pending.</span>
                <button className="btn btn-small" type="button" disabled={checking || submitting} onClick={() => void checkBoundAttempt()}>Check server status</button>
              </StatusBanner>
            )}
            {resources.length > 0 && (
              <div key={reading ? group.id : undefined}
                className={`group-resources resources-${group.format.toLowerCase()}${reading ? " reading-pane" : ""}`}
                tabIndex={reading ? 0 : undefined} role={reading ? "region" : undefined}
                aria-label={reading ? "Reading materials" : undefined}>
                {resources.map((resource) => <ResourceView key={`${resource.id}@${resource.version}`} resource={resource} attemptId={attempt.id} groupId={group.id} playbackPolicy={attempt.playbackPolicy} createScope={binding ? createScope : undefined} preparedURL={media?.get(mediaKey(resource.id, resource.version))?.objectURL} />)}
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
                      disabled={interactionDisabled}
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
        <div className="gig-bottom-context">
          <div className="gig-bottom-title">{title}</div>
          <div className="xs mute">{context.place} · Part {group.toeicPart}</div>
        </div>
        <button className="cb sm" type="button" disabled={index === 0} onClick={() => setIndex(index - 1)}>Previous</button>
        {!currentLocked && <button className="cb gold" type="button" disabled={interactionDisabled} onClick={lock}>Lock answer</button>}
        {!currentLocked && !selected && !isLast && <button className="cb" type="button" disabled={interactionDisabled} onClick={() => setIndex(index + 1)}>Skip question</button>}
        {currentLocked && !isLast && <button className="cb" type="button" onClick={() => setIndex(index + 1)}>Next</button>}
        {isLast && currentLocked && !submissionHint && (
          <button className="cb gold" type="button" disabled={submitting || pendingCount > 0 || uncertainSubmission} onClick={() => void submit()}>
            {submitting ? "Submitting…" : unanswered > 0 ? `Submit gig (${unanswered} unanswered)` : "Submit gig"}
          </button>
        )}
        {binding && submissionHint && recoveryAllowed && (
          <button className="cb gold" type="button" disabled={checking || submitting} onClick={() => void submit()}>Retry submission</button>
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
      <LessonTutorialDialog open={tutorialOpen} onClose={() => setTutorialOpen(false)} />
    </div>
  );
}

function AttemptStudyScreen({ attemptId, search, sessionSignal, createScope }: {
  attemptId: string;
  search?: string;
  sessionSignal?: AbortSignal;
  createScope?: () => RequestScope;
}) {
  const [media] = useState(() => takeMedia(attemptId));
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [meta, setMeta] = useState<GigMeta | null>(null);
  const loadSequence = useRef(0);
  const verifiedBinding = useRef<QuestAttemptContext | undefined>(undefined);
  const load = useCallback(async () => {
    const sessionScope = createScope?.();
    const sequence = ++loadSequence.current;
    const scope = sessionScope && {
      signal: sessionScope.signal,
      isCurrent: () => loadSequence.current === sequence && sessionScope.isCurrent(),
    };
    if (scope && !scope.isCurrent()) return;
    setState({ status: "loading" });
    try {
      const requested = scope ? readQuestAttemptReference(attemptId, search ?? "") : undefined;
      const expected = verifiedBinding.current ?? requested;
      const attempt = (await (scope ? getAttempt(attemptId, scope) : getAttempt(attemptId))).data;
      if (scope && !scope.isCurrent()) return;
      const binding = scope && (expected || attempt?.questContext !== undefined)
        ? verifyQuestAttempt(attempt, expected ?? { attemptId })
        : undefined;
      if (binding) {
        verifiedBinding.current = binding;
        if (attempt.status === "submitted") clearQuestSubmitHint(sessionSignal, binding);
      }
      setState({ status: "ready", attempt, binding });
      setMeta(null);
      if (attempt.kind === "lesson" && !attempt.practicePlacement) {
        // Titles are presentation only; an archived lesson still leaves its attempt playable.
        const metadata = scope ? getLesson(attempt.targetId, undefined, scope) : getLesson(attempt.targetId);
        void metadata.then((lesson) => {
          if (!scope || scope.isCurrent()) setMeta({ title: lesson.data.title, description: lesson.data.description });
        }, () => {
          if (!scope || scope.isCurrent()) setMeta(null);
        });
      }
    } catch (error) {
      if (scope && !scope.isCurrent()) return;
      const denied = error instanceof ApiError && error.status === 404;
      const message = error instanceof QuestAttemptVerificationError ? error.message
        : denied ? "This attempt does not exist or belongs to another learner." : describeError(error);
      setState({ status: "error", message });
    }
  }, [attemptId, createScope, search, sessionSignal]);
  useEffect(() => void load(), [load]);
  useEffect(() => {
    takeMedia(attemptId);
    return () => { if (media) releaseAttemptMedia(attemptId); };
  }, [attemptId, media]);
  if (state.status === "loading") return <main className="app-main" id="main"><WorldLoadingScreen label="Loading your saved attempt…" /></main>;
  if (state.status === "error") return <main className="app-main" id="main">
    <StatusBanner kind="error">
      <span>{state.message}</span>
      <button className="btn btn-small" onClick={() => void load()}>Retry</button>
    </StatusBanner>
    <Link to="/learn/map">Return to the map</Link>
  </main>;
  return <main id="main"><GigScene key={`${state.attempt.id}:${state.attempt.status}`} initial={state.attempt} meta={meta} media={media}
    onBindingUnavailable={() => setState({ status: "error", message: QUEST_ATTEMPT_UNAVAILABLE })}
    binding={state.binding} sessionSignal={sessionSignal} createScope={createScope} /></main>;
}

function DevAttemptStudy({ attemptId }: { attemptId: string }) {
  const { key, search } = useLocation();
  const reference = JSON.stringify([attemptId, search, key]);
  const { sessionGeneration, sessionSignal, createScope } = useQuestRequestScope(reference);
  return <AttemptStudyScreen key={JSON.stringify([sessionGeneration, reference])} attemptId={attemptId}
    search={search} sessionSignal={sessionSignal} createScope={createScope} />;
}

export function AttemptStudy({ enableDevQuests = false }: { enableDevQuests?: boolean } = {}) {
  const { attemptId = "" } = useParams();
  return enableDevQuests ? <DevAttemptStudy attemptId={attemptId} /> : <AttemptStudyScreen key={attemptId} attemptId={attemptId} />;
}
