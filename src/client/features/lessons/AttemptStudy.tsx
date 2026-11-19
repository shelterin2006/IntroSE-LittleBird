import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Link, useParams } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { getAttempt, submitAttempt } from "./lesson-api";
import { AttemptFeedback } from "./AttemptFeedback";
import { QuestionGroup } from "./QuestionGroup";
import type { AttemptPublic } from "./types";
import { useAttempt } from "./useAttempt";

type LoadState = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; attempt: AttemptPublic };

function StudyReady({ initial, onReload }: { initial: AttemptPublic; onReload: () => Promise<void> }) {
  const [attempt, setAttempt] = useState(initial);
  const [groupIndex, setGroupIndex] = useState(0);
  const [submitState, setSubmitState] = useState<"idle" | "submitting">("idle");
  const [message, setMessage] = useState("");
  const headingRef = useRef<HTMLHeadingElement>(null);
  const { answers, pendingCount, save, retry, flush } = useAttempt(attempt);
  const groups = useMemo(() => [...attempt.groups].sort((a, b) => a.position - b.position), [attempt.groups]);
  const current = groups[groupIndex];

  useEffect(() => setAttempt(initial), [initial]);
  useEffect(() => headingRef.current?.focus(), [groupIndex]);
  if (attempt.status === "submitted") return <AttemptFeedback attempt={attempt} />;
  if (!current) return <StatusBanner kind="error">This attempt has no question groups.</StatusBanner>;

  const questionTotal = groups.reduce((total, group) => total + group.questions.length, 0);
  const answered = Object.values(answers).filter((answer) => answer.confirmedOptionId).length;
  async function submit() {
    setSubmitState("submitting");
    setMessage("");
    if (!(await flush())) {
      setMessage("Some answers are not saved. Retry them before submitting.");
      setSubmitState("idle");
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
      setSubmitState("idle");
    }
  }

  return (
    <section>
      <div className="attempt-toolbar">
        <div><p className="xs gold">Active gig · autosaved evidence</p><h1 className="d d-md" tabIndex={-1} ref={headingRef}>Scene {groupIndex + 1} of {groups.length}</h1></div>
        <div className="attempt-progress" aria-live="polite"><strong>{answered}/{questionTotal}</strong> saved {pendingCount > 0 && <span>· {pendingCount} saving</span>}</div>
      </div>
      <nav className="group-navigation" aria-label="Question groups">
        {groups.map((group, index) => {
          const complete = group.questions.every((question) => answers[question.id]?.confirmedOptionId);
          return <button key={group.id} className={index === groupIndex ? "active" : ""} aria-current={index === groupIndex ? "step" : undefined} onClick={() => setGroupIndex(index)}><span>{index + 1}</span>{complete ? "Saved" : `Part ${group.toeicPart}`}</button>;
        })}
      </nav>
      {message && <StatusBanner kind="error">{message} <button className="btn btn-small" onClick={() => void onReload()}>Check server status</button></StatusBanner>}
      <QuestionGroup group={current} attemptId={attempt.id} answers={answers} playbackPolicy={attempt.playbackPolicy} onAnswer={save} onRetry={retry} />
      <div className="attempt-actions">
        <button className="btn" disabled={groupIndex === 0} onClick={() => setGroupIndex((value) => Math.max(0, value - 1))}>Previous group</button>
        {groupIndex < groups.length - 1
          ? <button className="btn btn-primary" onClick={() => setGroupIndex((value) => Math.min(groups.length - 1, value + 1))}>Next group</button>
          : <button className="cb gold" disabled={submitState === "submitting" || pendingCount > 0} onClick={() => void submit()}>{submitState === "submitting" ? "Submitting…" : "Complete gig"}</button>}
      </div>
    </section>
  );
}

export function AttemptStudy() {
  const { attemptId = "" } = useParams();
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      setState({ status: "ready", attempt: (await getAttempt(attemptId)).data });
    } catch (error) {
      const denied = error instanceof ApiError && error.status === 404;
      setState({ status: "error", message: denied ? "This attempt does not exist or belongs to another learner." : describeError(error) });
    }
  }, [attemptId]);
  useEffect(() => void load(), [load]);
  if (state.status === "loading") return <StatusBanner kind="info">Loading your saved attempt…</StatusBanner>;
  if (state.status === "error") return <><StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner><Link to="/learn/lessons">Return to training board</Link></>;
  return <StudyReady key={`${state.attempt.id}:${state.attempt.status}`} initial={state.attempt} onReload={load} />;
}
