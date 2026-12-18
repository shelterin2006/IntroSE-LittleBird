import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Link, Navigate, useNavigate, useParams } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { useContentLanguage } from "../../shared/content-language";
import { isDialogBackdropClick } from "../../shared/dialog-backdrop";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { Question } from "../lessons/Question";
import { orderedGroupResources, ResourceView } from "../lessons/QuestionGroup";
import type { ItemFeedback, QuestionGroup } from "../lessons/types";
import * as api from "./api";
import { countdown, filterItems, numbersUnanswered, secondsLeft, type ReviewFilter } from "./state";
import "./mockexam.css";

const scope = (form: api.MockForm) => form.scope === "mock_full" ? "Full Mock Test" : "Partial Mock Test";
const itemsFor = (groups: QuestionGroup[]) => groups.flatMap((group) => group.questions.map((question) => ({ question, group })));

export function MockLobby() {
  const { lang } = useContentLanguage();
  const vi = lang === "vi";
  const [data, setData] = useState<api.MockLobbyData>();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [starting, setStarting] = useState(false);
  const navigate = useNavigate();
  const load = useCallback(async () => {
    setError(""); setLoading(true);
    try { setData((await api.lobby()).data); } catch (err) { setError(describeError(err)); }
    finally { setLoading(false); }
  }, []);
  useEffect(() => { void load(); }, [load]);
  const lockedByLevel = data?.unlocked === false;
  const reqLevel = data?.requiredLevel ?? 10;
  const curLevel = data?.level ?? 1;
  const curExp = data?.exp ?? 0;
  const reqExp = data?.requiredExp ?? 7500;
  async function start(formId: string) {
    setStarting(true); setError("");
    try {
      const { data: session } = await api.start(formId);
      navigate(`${api.attemptPath(session.id)}${session.status === "submitted" ? "/result" : ""}`);
    } catch (err) {
      if (err instanceof ApiError && err.code === "MOCK_ACTIVE" && err.fields.attemptId) navigate(api.attemptPath(err.fields.attemptId));
      else setError(describeError(err));
    } finally { setStarting(false); }
  }
  return <section className="mock-page">
    <header className="mock-panel mock-hero">
      <p className="xs mock-eyebrow">SIMULATION DECK · TIMED PRACTICE</p>
      <h1 className="d d-lg">Timed Mock Tests</h1>
      <p className="mock-lead">Timed TOEIC-style practice. These tests do not affect your placement.</p>
    </header>
    {error && <StatusBanner kind="error">
      <span>{error}</span>
      <button className="cb" onClick={() => void load()}>Retry</button>
    </StatusBanner>}
    {loading && <WorldLoadingScreen label="Loading mock tests…" />}
    {data?.active && <section className="mock-panel mock-active-notice" aria-labelledby="mock-active-title">
      <div><h2 id="mock-active-title">A Mock Test is in progress</h2>
        <p>Resume and submit your active test before starting another Mock Test.</p></div>
      <Link className="cb gold" to={api.attemptPath(data.active.id)}>Resume Active Test</Link>
    </section>}
    {lockedByLevel && !data?.active && <section className="mock-panel mock-active-notice" aria-labelledby="mock-level-lock-title">
      <div>
        <h2 id="mock-level-lock-title">{vi ? `Bài thi thử tính giờ mở khóa ở Cấp ${reqLevel}` : `Timed Mock Tests unlock at Level ${reqLevel}`}</h2>
        <p>{vi
          ? `Đạt Cấp ${reqLevel} (Night City Legend · ${reqExp} EXP) để mở khóa bài thi thử tính giờ. Tiến độ hiện tại: Lv ${curLevel} (${curExp} / ${reqExp} EXP).`
          : `Reach Level ${reqLevel} (Night City Legend · ${reqExp} EXP) to unlock Timed Mock Tests. Current progress: Lv ${curLevel} (${curExp} / ${reqExp} EXP).`}</p>
      </div>
      <Link className="cb gold" to="/learn/map">{vi ? "Luyện tập trên Bản đồ" : "Train in District Map"}</Link>
    </section>}
    {data?.forms.length === 0 && <div className="mock-panel mock-empty"><p>No published Mock Tests are available.</p></div>}
    <div className="mock-cards">{data?.forms.map((form) => {
      const startLocked = !!data.active || lockedByLevel;
      const lockHint = data.active
        ? "Submit your active test to unlock Start."
        : lockedByLevel
          ? (vi ? `Cần đạt Cấp ${reqLevel} để bắt đầu thi thử.` : `Reach Level ${reqLevel} to unlock Start.`)
          : undefined;
      return <article className={`mock-panel mock-card${data.active?.formId === form.id ? " mock-card-active" : ""}`} key={form.id}>
        <div className="mock-card-head">
          <span className={`pill ${form.scope === "mock_full" ? "gold" : "read"}`}>{scope(form)}</span>
          {data.active?.formId === form.id && <span className="pill listen">In Progress</span>}
        </div>
        <h2 className="d d-md">{form.title}</h2>
        <div className="mock-card-meta">
          <p className="mock-meta-row">{form.parts.some((p) => p <= 4) && "Listening "}{form.parts.some((p) => p >= 5) && "Reading "}· Parts {form.parts.join(", ")}</p>
          <p className="mock-meta-row mock-meta-stat">{form.questionCount} questions · Time limit {countdown(form.limitSeconds)}</p>
        </div>
        <div className="mock-card-foot">
          {data.active?.formId === form.id
            ? <Link className="cb gold" to={api.attemptPath(data.active.id)}>Resume Test</Link>
            : <><button className={`cb gold${startLocked ? " mock-start-locked" : ""}`} disabled={starting || startLocked}
                aria-describedby={lockHint ? `mock-locked-${form.id}` : undefined} onClick={() => void start(form.id)}>Start Mock Test</button>
              {lockHint && <p className="mock-lock-hint" id={`mock-locked-${form.id}`}>{lockHint}</p>}</>}
        </div>
      </article>;
    })}</div>
  </section>;
}

export function MockExam() {
  const { attemptId = "" } = useParams();
  return <ExamSession key={attemptId} id={attemptId} />;
}

function ExamSession({ id }: { id: string }) {
  const [session, setSession] = useState<api.MockSession>();
  const [seconds, setSeconds] = useState<number>();
  const [index, setIndex] = useState(0);
  const [error, setError] = useState("");
  const [pending, setPending] = useState<api.SaveInput>();
  const [busy, setBusy] = useState(false);
  const [warning, setWarning] = useState<number[] | null>(null);
  const anchor = useRef<{ remaining: number; sampled: number } | undefined>(undefined);
  const latest = useRef<api.MockSession | undefined>(undefined);
  const running = useRef(false);
  const expirySent = useRef(false);
  const dialog = useRef<HTMLDialogElement>(null);
  const mounted = useRef(false);
  const accept = useCallback((next: api.MockSession, restore: boolean) => {
    if (!mounted.current || latest.current?.status === "submitted") return;
    latest.current = next; setSession(next);
    if (next.status === "in_progress") {
      if (restore) setIndex(next.position);
      setPending((change) => {
        if (!change) return undefined;
        const answer = change.answer;
        const answerSaved = !answer || next.answers.some((saved) => saved.questionId === answer.questionId && saved.selectedOptionId === answer.selectedOptionId);
        return answerSaved && (change.position === undefined || next.position === change.position) ? undefined : change;
      });
      const remaining = Date.parse(next.deadlineAt) - Date.parse(next.serverNow);
      const sampled = performance.now();
      anchor.current = { remaining, sampled }; setSeconds(secondsLeft(remaining, 0));
    }
  }, []);
  const run = useCallback(async (operation: () => Promise<{ data: api.MockSession }>, restore = false) => {
    if (running.current) return false;
    running.current = true; setBusy(true); setError("");
    try { accept((await operation()).data, restore); return true; }
    catch (err) {
      if (err instanceof ApiError && err.code === "UNANSWERED_CHANGED") setWarning(err.fields.unanswered ? err.fields.unanswered.split(",").map(Number) : []);
      setError(describeError(err)); return false;
    } finally { running.current = false; if (mounted.current) setBusy(false); }
  }, [accept]);
  const reload = useCallback(() => run(() => api.read(id), true), [id, run]);
  useEffect(() => {
    mounted.current = true;
    void reload();
    const online = () => { void reload(); };
    window.addEventListener("online", online);
    return () => { mounted.current = false; window.removeEventListener("online", online); };
  }, [reload]);
  useEffect(() => {
    if (session?.status !== "in_progress") return;
    const tick = () => { if (anchor.current) setSeconds(secondsLeft(anchor.current.remaining, performance.now() - anchor.current.sampled)); };
    const timer = window.setInterval(tick, 200); return () => window.clearInterval(timer);
  }, [session?.status]);
  useEffect(() => {
    if (seconds !== 0 || session?.status !== "in_progress" || busy || expirySent.current) return;
    expirySent.current = true; setWarning(null);
    void run(() => api.submit(id, { expiry: true }));
  }, [busy, id, run, seconds, session?.status]);
  useEffect(() => {
    if (seconds !== 0) return;
    if (session?.status !== "in_progress") return;
    const timer = window.setInterval(() => { void reload(); }, 2000);
    return () => window.clearInterval(timer);
  }, [reload, seconds, session?.status]);
  useEffect(() => {
    const modal = dialog.current;
    if (warning !== null && seconds !== 0 && modal && !modal.open) modal.showModal();
    else if ((warning === null || seconds === 0) && modal?.open) modal.close();
  }, [seconds, warning]);
  const items = useMemo(() => session?.status === "in_progress" ? itemsFor(session.groups) : [], [session]);
  const questionNodes = useRef(new Map<number, HTMLDivElement>());
  const requestedFocus = useRef<number | null>(null);
  useEffect(() => {
    if (requestedFocus.current !== index) return;
    requestedFocus.current = null;
    questionNodes.current.get(index)?.focus();
  }, [index]);
  async function saveChange(input: api.SaveInput) {
    if (running.current || seconds === 0) return;
    setPending(input);
    if (await run(() => api.save(id, input))) setPending(undefined);
  }
  if (session?.status === "submitted") return <Navigate replace to={`${api.attemptPath(id)}/result`} />;
  if (!session) return <main id="main" className="mock-page">
    {error ? <StatusBanner kind="error">
      <span>{error}</span>
      <button onClick={() => void reload()}>Retry</button>
    </StatusBanner> : <WorldLoadingScreen label="Loading your Mock Test…" />}
    <Link to={api.mockLobbyPath}>Back to Mock Tests</Link>
  </main>;
  const saved = new Map(session.answers.map((answer) => [answer.questionId, answer.selectedOptionId]));
  const missing = numbersUnanswered(items.map(({ question }) => question.id), saved);
  const expired = seconds === 0;
  const step = items[index];
  const first = items.findIndex(({ group }) => group.id === step?.group.id);
  const last = first < 0 ? -1 : first + (step?.group.questions.length ?? 0) - 1;
  function jump(position: number) {
    if (position === index) { questionNodes.current.get(position)?.focus(); return; }
    requestedFocus.current = position;
    setIndex(position);
    void saveChange({ ...pending, position });
  }
  return <main id="main" className="mock-page mock-exam">
    <header className="mock-panel mock-exam-header"><div><h1>{session.form.title}</h1><p>{scope(session.form)}</p></div>
      <strong className="mock-clock" role="timer" aria-label="Time remaining">{countdown(seconds ?? 0)}</strong>
      <Link className="cb" to={api.mockLobbyPath}>Leave test</Link>
    </header>
    {expired && <StatusBanner kind="info">Time is up. Confirming submission with the server. Only saved answers will count.</StatusBanner>}
    {error && !warning && <StatusBanner kind="error">{error}</StatusBanner>}
    {pending && <p className="status-inline" role="status">
      <span>{busy ? "Saving…" : "A change is not saved."}</span>
      {!busy && !expired && <span className="inline-actions">
        <button className="cb" onClick={() => void saveChange(pending)}>Retry save</button>
        <button className="cb" onClick={() => setPending(undefined)}>Discard unsaved change</button>
      </span>}
    </p>}
    <div className="mock-layout"><aside className="mock-panel">
      <p id="mock-progress">{saved.size} / {items.length} answers saved</p>
      <progress aria-labelledby="mock-progress" max={items.length} value={saved.size} />
      <MockNavigator items={items} saved={saved} current={index} disabled={expired || busy} onJump={jump} />
    </aside>
    {step && <section className="mock-panel" key={step.group.id}>
      <h2>Part {step.group.toeicPart} · {first === last ? `Question ${first + 1}` : `Questions ${first + 1}–${last + 1}`}</h2>
      {step.group.instructions && <p>{step.group.instructions}</p>}
      {!expired && orderedGroupResources(step.group).map((resource) => <ResourceView key={`${resource.id}@${resource.version}`} resource={resource} attemptId={id} groupId={step.group.id} playbackPolicy="restricted" />)}
      {step.group.questions.map((question, offset) => {
        const position = first + offset;
        const unsaved = pending?.answer?.questionId === question.id ? pending.answer : undefined;
        const option = unsaved?.selectedOptionId ?? saved.get(question.id);
        return <div className="mock-exam-question" key={question.id} tabIndex={-1} ref={(node) => {
          if (node) questionNodes.current.set(position, node);
          else questionNodes.current.delete(position);
        }}>
          <Question question={question} displayNumber={position + 1}
            answer={option ? { selectedOptionId: option, status: unsaved ? "idle" : "confirmed" } : undefined}
            disabled={busy || expired || (!!pending?.answer && !unsaved)}
            onAnswer={(questionId, selectedOptionId) => void saveChange({ answer: { questionId, selectedOptionId }, position: index })} />
        </div>;
      })}
      <div className="mock-actions"><button className="cb" disabled={first <= 0 || busy || expired} onClick={() => {
        const previous = items[first - 1];
        if (previous) jump(items.findIndex(({ group }) => group.id === previous.group.id));
      }}>Previous</button><button className="cb" disabled={last >= items.length - 1 || busy || expired} onClick={() => jump(last + 1)}>Next</button><button className="cb gold" disabled={busy || expired} onClick={() => setWarning(missing)}>Submit Mock Test</button></div>
    </section>}</div>
    <dialog ref={dialog} className="mock-panel mock-dialog" aria-labelledby="mock-submit-title"
      onCancel={(event) => { event.preventDefault(); if (!running.current) setWarning(null); }}
      onClick={(event) => { if (!running.current && isDialogBackdropClick(event)) setWarning(null); }}
    >
      <h2 id="mock-submit-title">Submit Mock Test?</h2>
      {warning?.length ? <p>Unanswered questions ({warning.length}): {warning.join(", ")}</p> : <p>All questions have saved answers.</p>}
      {pending?.answer && <p>Unsaved changes will not count.</p>}
      {error && <p role="alert">{error}</p>}
      <div className="mock-actions"><button className="cb" onClick={() => { setWarning(null); setError(""); }}>Return to test</button><button className="cb gold" disabled={busy || expired} onClick={() => { void run(() => api.submit(id, { unanswered: warning ?? [] })); }}>Confirm submission</button></div>
    </dialog>
  </main>;
}

function MockNavigator({ items, saved, current, disabled, onJump }: {
  items: ReturnType<typeof itemsFor>;
  saved: ReadonlyMap<string, string>;
  current: number;
  disabled: boolean;
  onJump: (index: number) => void;
}) {
  const parts = new Map<number, Map<string, { index: number; answered: boolean }[]>>();
  items.forEach(({ question, group }, index) => {
    const groups = parts.get(question.toeicPart) ?? new Map<string, { index: number; answered: boolean }[]>();
    const entries = groups.get(group.id) ?? [];
    entries.push({ index, answered: saved.has(question.id) });
    groups.set(group.id, entries);
    parts.set(question.toeicPart, groups);
  });
  return <nav aria-label="Questions">
    <ul className="mock-nav-legend" aria-label="Question status legend">
      {(["Current", "Answered", "Unanswered"] as const).map((state) => <li key={state}>
        <span className="mock-nav-swatch" data-state={state.toLowerCase()} aria-hidden="true" />{state}
      </li>)}
    </ul>
    {[...parts].sort(([a], [b]) => a - b).map(([part, groups]) => {
      const entries = [...groups.values()].flat();
      return <section className="mock-nav-part" key={part} aria-labelledby={`mock-nav-part-${part}`}>
        <h3 id={`mock-nav-part-${part}`}>Part {part} <span>• {entries.filter(({ answered }) => answered).length}/{entries.length}</span></h3>
        <div className="mock-nav-grid">{[...groups].map(([id, members]) => <div key={id}
          className={members.length > 1 ? "mock-nav-cluster mock-nav-cluster-shared" : "mock-nav-cluster"}
          role={members.length > 1 ? "group" : undefined}
          aria-label={members.length > 1 ? `Shared stimulus: questions ${members.map(({ index }) => index + 1).join(", ")}` : undefined}>
          {members.map(({ index, answered }) => <button key={index} type="button" className="mock-nav-button"
            data-state={index === current ? "current" : answered ? "answered" : "unanswered"}
            aria-current={index === current ? "step" : undefined} aria-label={`Question ${index + 1}, ${answered ? "answered" : "unanswered"}`}
            disabled={disabled} onClick={() => onJump(index)}>{index + 1}</button>)}
        </div>)}</div>
      </section>;
    })}
  </nav>;
}

export function MockResultPage() {
  const { attemptId = "" } = useParams();
  return <ResultView key={attemptId} id={attemptId} />;
}

function ResultView({ id }: { id: string }) {
  const [result, setResult] = useState<api.MockResult>();
  const [error, setError] = useState("");
  const [filter, setFilter] = useState<ReviewFilter>("All");
  const load = useCallback(async () => {
    setError("");
    try { setResult((await api.result(id)).data); } catch (err) { setError(describeError(err)); }
  }, [id]);
  useEffect(() => { void load(); }, [load]);
  const items = useMemo(() => new Map(result ? itemsFor(result.groups).map(({ question }, index) => [question.id, { question, index }]) : []), [result]);
  if (!result) return <section className="mock-page">
    {error ? <StatusBanner kind="error">
      <span>{error}</span>
      <button onClick={() => void load()}>Retry</button>
    </StatusBanner> : <WorldLoadingScreen label="Loading your result…" />}
    <Link to={api.attemptPath(id)}>Check attempt status</Link>
  </section>;
  const { form, grade, scores } = result;
  const matches = filterItems(grade.feedback, filter);
  return <section className="mock-page">
    <Link to={api.mockLobbyPath}>Back to Mock Tests</Link><h1>{form.title} results</h1><p>{scope(form)} · Parts {form.parts.join(", ")}</p>
    <section className="mock-panel"><h2>Internal Practice Estimate</h2>
      {scores.status === "available" ? <p>Listening: {scores.listening} · Reading: {scores.reading} · Total: {scores.total}</p> : <p>Estimate unavailable for this form.</p>}
      <p>Correct: {grade.correctCount} · Incorrect: {grade.incorrectAnsweredCount} · Unanswered: {grade.unansweredCount}</p>
      <h3>Part accuracy</h3><ul>{grade.partResults.map((part) => <li key={part.toeicPart}>Part {part.toeicPart}: {part.accuracy}% ({part.correctCount}/{part.totalCount})</li>)}</ul>
    </section>
    <section aria-labelledby="mock-review"><h2 id="mock-review">Review questions</h2>
      <div className="mock-actions" aria-label="Review filters">{(["All", "Mistakes", "Unanswered"] as const).map((f) => <button key={f} className="cb" aria-pressed={filter === f} onClick={() => setFilter(f)}>{f}</button>)}</div>
      {matches.length === 0 && <p>No questions match this filter.</p>}
      {matches.map((item) => {
        const original = items.get(item.questionId);
        const options = original?.question.options ?? [];
        const label = (id: string) => { const option = options.find((candidate) => candidate.id === id); return option ? [option.label, option.text].filter(Boolean).join(" · ") : "Unavailable"; };
        return <article className="mock-panel" key={item.questionId}>
          <h3>Question {(original?.index ?? 0) + 1} · Part {item.toeicPart}</h3>
          {original?.question.prompt && <p>{original.question.prompt}</p>}
          <p>Your answer: {item.selectedOptionId ? label(item.selectedOptionId) : "Unanswered"}</p>
          <p>Correct answer: {label(item.correctOptionId)}</p><p>{item.explanation || "Static explanation unavailable."}</p>
          <BirdieAction attemptId={id} item={item} />
        </article>;
      })}
    </section>
  </section>;
}

function BirdieAction({ attemptId, item }: { attemptId: string; item: ItemFeedback }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function ask() {
    setBusy(true); setMessage("");
    try { setMessage((await api.birdie(attemptId, item.questionId)).data.explanation); }
    catch (err) { setMessage(describeError(err)); }
    finally { setBusy(false); }
  }
  return <><button className="cb" disabled={busy} onClick={() => void ask()}>Ask Birdie AI to Explain</button>{message && <p role="status">{message}</p>}</>;
}
