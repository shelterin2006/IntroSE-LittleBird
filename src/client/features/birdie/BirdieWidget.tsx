import { useEffect, useEffectEvent, useId, useRef, useState, type FormEvent } from "react";
import { ApiError, AUTH_UNAUTHORIZED_EVENT } from "../../shared/api";
import { askBirdie, readBirdieStatus, type BirdieQuota, type BirdieContext, type BirdieSourceContext, type BirdieMessage, type BirdieRequest, type BirdieResponse } from "./birdie-api";
import styles from "./BirdieWidget.module.css";

const POLL_MS = 2000;
const POLICY_TIMEOUT_MS = 1000;
const FRESH_MS = 3000;
const FALLBACK_NOTICE = "Birdie is unavailable right now. You can still study or review your answers.";
type Turn = { message: string; response?: BirdieResponse };

function notice(error: unknown, withSources = false) {
  if (error instanceof ApiError) {
    if (error.code === "ASSESSMENT_ACTIVE") return "Birdie is unavailable during an active attempt.";
    if (error.status === 401) return "Sign in again to use Birdie.";
    if (error.code === "LEARNER_TOKEN_LIMIT") return "Your daily Birdie token budget is used up.";
    if (error.status === 429) return "Birdie has reached its usage limit. Try again later.";
    if (error.code === "INSUFFICIENT_CONTEXT") return withSources
      ? "Birdie found no matching source. Try a more specific TOEIC topic or send a regular question."
      : "Birdie needs more evidence to explain this question.";
    if (error.code === "INVALID_REQUEST") return "Check your question and remove any private information.";
  }
  return FALLBACK_NOTICE;
}

export function BirdieWidget({ context, sourcesContext, initiallyOpen = false, onClose }: {
  context: BirdieContext;
  sourcesContext?: BirdieSourceContext;
  initiallyOpen?: boolean;
  onClose?: () => void;
}) {
  const key = context.type === "FREE_CHAT" ? context.type : `${context.attemptId}/${context.id}`;
  return <Conversation key={`${key}:${sourcesContext?.type ?? ""}:${sourcesContext?.id ?? ""}`} context={context} sourcesContext={sourcesContext} initiallyOpen={initiallyOpen} onClose={onClose} />;
}

function Conversation({ context, sourcesContext, initiallyOpen, onClose }: {
  context: BirdieContext;
  sourcesContext?: BirdieSourceContext;
  initiallyOpen: boolean;
  onClose?: () => void;
}) {
  const [open, setOpen] = useState(initiallyOpen);
  const [quota, setQuota] = useState<BirdieQuota>();
  const [knowledgeAvailable, setKnowledgeAvailable] = useState(false);
  const [ready, setReady] = useState(false);
  const [draft, setDraft] = useState("");
  const [turns, setTurns] = useState<Turn[]>([]);
  const [pending, setPending] = useState(false);
  const [status, setStatus] = useState("");
  const panelId = useId();
  const draftId = useId();
  const quotaId = useId();
  const quotaExhausted = quota?.remainingTokens === 0;
  const active = useRef<AbortController | null>(null);
  const freshAt = useRef<number | null>(null);
  const opener = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLElement>(null);
  const review = context.type === "QUESTION_REVIEW";

  const notifyClose = useEffectEvent(() => onClose?.());
  useEffect(() => {
    if (!open) return;
    let disposed = false;
    let check: AbortController | null = null;
    let timeout: ReturnType<typeof setTimeout> | undefined;
    let expiry: ReturnType<typeof setTimeout> | undefined;
    const clear = (nextStatus: string) => {
      freshAt.current = null;
      active.current?.abort();
      active.current = null;
      setReady(false);
      setPending(false);
      setTurns([]);
      setQuota(undefined);
      setKnowledgeAvailable(false);
      setDraft("");
      setStatus(nextStatus);
    };
    const cancelCheck = () => {
      check?.abort();
      check = null;
      clearTimeout(timeout);
      clearTimeout(expiry);
    };
    const poll = async () => {
      if (disposed || check || document.visibilityState === "hidden") return;
      const started = performance.now();
      const controller = new AbortController();
      check = controller;
      timeout = setTimeout(() => controller.abort(), POLICY_TIMEOUT_MS);
      try {
        const availability = await readBirdieStatus(controller.signal);
        const available = availability.available;
        if (disposed || check !== controller) return;
        if (!available || controller.signal.aborted) {
          clear(FALLBACK_NOTICE);
          return;
        }
        const recovered = freshAt.current === null;
        freshAt.current = started;
        setQuota(availability.quota);
        setKnowledgeAvailable(availability.knowledgeAvailable === true);
        setReady(true);
        if (recovered) setStatus("");
        clearTimeout(expiry);
        expiry = setTimeout(() => clear(FALLBACK_NOTICE), Math.max(0, FRESH_MS - (performance.now() - started)));
      } catch (error) {
        if (!disposed && check === controller) clear(notice(error));
      } finally {
        if (check === controller) {
          clearTimeout(timeout);
          check = null;
        }
      }
    };
    const resume = () => {
      cancelCheck();
      clear("");
      void poll();
    };
    const signOut = () => {
      cancelCheck();
      clear("Sign in again to use Birdie.");
      setOpen(false);
      notifyClose();
    };
    panel.current?.focus();
    void poll();
    const interval = setInterval(() => void poll(), POLL_MS);
    document.addEventListener("visibilitychange", resume);
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, signOut);
    return () => {
      disposed = true;
      cancelCheck();
      clearInterval(interval);
      active.current?.abort();
      active.current = null;
      freshAt.current = null;
      document.removeEventListener("visibilitychange", resume);
      window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, signOut);
    };
  }, [open]);

  function close() {
    active.current?.abort();
    active.current = null;
    freshAt.current = null;
    setTurns([]);
    setDraft("");
    setStatus("");
    setPending(false);
    setReady(false);
    setKnowledgeAvailable(false);
    setOpen(false);
    opener.current?.focus();
    onClose?.();
  }

  async function send(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const message = draft.trim();
    if (!message || Array.from(message).length > 2000 || active.current || !ready || quotaExhausted ||
      freshAt.current === null || performance.now() - freshAt.current >= FRESH_MS) return;
    const history = turns.flatMap(({ message, response }): BirdieMessage[] => response ? [
      { role: "user", content: message },
      { role: "assistant", content: response.answer },
    ] : []).slice(-6);
    const action = (event.nativeEvent as SubmitEvent).submitter?.getAttribute("value");
    let req: BirdieRequest;
    if (action === "sources") {
      if (!knowledgeAvailable || !sourcesContext) return;
      req = { action: "EXPLAIN_WITH_SOURCES", context: sourcesContext, message, history };
    } else {
      req = context.type === "QUESTION_REVIEW"
        ? { action: "EXPLAIN_MISTAKE", context, message, history }
        : { action: "EXPLAIN_CONTENT", context, message, history };
    }
    const controller = new AbortController();
    active.current = controller;
    setTurns((previous) => [...previous.slice(-3), { message }]);
    setPending(true);
    setDraft("");
    setStatus("");
    try {
      const response = await askBirdie(req, controller.signal);
      if (active.current === controller && !controller.signal.aborted) {
        setTurns((previous) => previous.map((turn, i) => i === previous.length - 1 ? { ...turn, response } : turn));
      }
    } catch (error) {
      if (!controller.signal.aborted && active.current === controller) {
        if (error instanceof ApiError && (error.code === "ASSESSMENT_ACTIVE" || error.code === "POLICY_UNAVAILABLE" || error.status === 401)) {
          freshAt.current = null;
          setReady(false);
          setTurns([]);
          setDraft("");
        }
        setStatus(notice(error, req.action === "EXPLAIN_WITH_SOURCES"));
      }
    } finally {
      if (active.current === controller) {
        try {
          const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(POLICY_TIMEOUT_MS)]);
          const availability = await readBirdieStatus(signal);
          if (active.current === controller && !controller.signal.aborted) setQuota(availability.quota);
        } catch { /* Regular policy polling handles unavailable state. */ }
        if (active.current === controller) {
          active.current = null;
          setPending(false);
        }
      }
    }
  }

  return (
    <div className={styles.widget}>
      {!initiallyOpen && <button ref={opener} type="button" className="cb gold sm" aria-controls={open ? panelId : undefined}
        aria-expanded={open} onClick={() => open ? close() : setOpen(true)}>Ask Birdie</button>}
      {open && <section ref={panel} id={panelId} className={styles.panel} aria-label="Birdie" tabIndex={-1}
        onKeyDown={(event) => {
          if (event.key === "Escape") {
            event.preventDefault();
            close();
          }
        }}>
        <header className={styles.header}>
          <div><h3>Birdie</h3><span>{review ? "Submitted answer review" : "TOEIC tutor"}</span></div>
          <button type="button" className="cb sm" onClick={close}>Close</button>
        </header>
        {quota && quota.limitTokens > 0 && <div className={styles.quota}>
          <label htmlFor={quotaId}>Daily AI budget <strong>{(quota.remainingTokens * 100 / quota.limitTokens).toFixed(1).replace(/\.0$/, "")}% remaining</strong></label>
          <progress id={quotaId} value={quota.remainingTokens} max={quota.limitTokens} />
          <small>{quota.remainingTokens} of {quota.limitTokens} output tokens left. Resets at midnight UTC. Shared limits may apply sooner.</small>
        </div>}
        <div className={styles.history} role="log" aria-label="Birdie conversation">
          {turns.map(({ message, response }, index) => <div key={index} className={styles.turn}>
            <p className={styles.question}>{message}</p>
            {response && <div className={styles.answer}>
              <p>{response.answer}</p>
              {response.examples.map(({ english, vietnamese }, i) => <p key={i}><span lang="en">{english}</span><br />{vietnamese}</p>)}
              {response.sources && response.sources.length > 0 && <>
                <p>Sources</p>
                <ul aria-label="Sources">
                  {response.sources.map(({id, title}) => <li key={id}>{title}</li>)}
                </ul>
              </>}
            </div>}
          </div>)}
        </div>
        <p role="status" className={styles.status}>{status || (pending ? "Birdie is replying…" : !ready ? "Checking availability…" : "")}</p>
        <form onSubmit={(event) => void send(event)}>
          <label htmlFor={draftId}>Question for Birdie</label>
          <textarea id={draftId} value={draft} maxLength={4000} disabled={!ready || pending}
            placeholder={review ? "Example: Why is this answer correct?" : "Type or paste a TOEIC word, sentence, or question"}
            onChange={(event) => setDraft(Array.from(event.target.value).slice(0, 2000).join(""))} />
          <div className={styles.actions}>
            <button className="cb gold sm" type="submit" value="explain" disabled={!ready || pending || quotaExhausted || !draft.trim()}>{review ? "Explain answer" : "Send question"}</button>
            {knowledgeAvailable && sourcesContext && <button className="cb sm" type="submit" value="sources" disabled={!ready || pending || quotaExhausted || !draft.trim()}>Ask with sources</button>}
          </div>
        </form>
      </section>}
    </div>
  );
}
