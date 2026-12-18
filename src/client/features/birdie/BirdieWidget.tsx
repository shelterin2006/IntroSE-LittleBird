import { useEffect, useEffectEvent, useId, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { ApiError, AUTH_UNAUTHORIZED_EVENT } from "../../shared/api";
import { PixelIcon } from "../world/art/PixelCanvas";
import { askBirdie, readBirdieStatus, type BirdieQuota, type BirdieContext, type BirdieMessage, type BirdieRequest, type BirdieResponse } from "./birdie-api";
import styles from "./BirdieWidget.module.css";

const POLL_MS = 2000;
const POLICY_TIMEOUT_MS = 1000;
const FRESH_MS = 3000;
const FALLBACK_NOTICE = "Birdie is unavailable right now. You can still study or review your answers.";
type Turn = { message: string; response?: BirdieResponse };

function notice(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === "ASSESSMENT_ACTIVE") return "Birdie is unavailable during an active attempt.";
    if (error.status === 401) return "Sign in again to use Birdie.";
    if (error.code === "LEARNER_TOKEN_LIMIT") return "Your daily Birdie token budget is used up.";
    if (error.status === 429) return "Birdie has reached its usage limit. Try again later.";
    if (error.code === "INSUFFICIENT_CONTEXT") return "Birdie found no matching source. Try a more specific TOEIC topic.";
    if (error.code === "INVALID_PROMPT") return "Nội dung câu hỏi không hợp lệ.";
    if (error.code === "INVALID_REQUEST") return "Check your question and remove any private information.";
  }
  return FALLBACK_NOTICE;
}

export function BirdieWidget({ context, initiallyOpen = false, onClose }: {
  context: BirdieContext;
  initiallyOpen?: boolean;
  onClose?: () => void;
}) {
  const key = JSON.stringify(context);
  return <Conversation key={key} context={context} initiallyOpen={initiallyOpen} onClose={onClose} />;
}

function Conversation({ context, initiallyOpen, onClose }: {
  context: BirdieContext;
  initiallyOpen: boolean;
  onClose?: () => void;
}) {
  const [open, setOpen] = useState(initiallyOpen);
  const [quota, setQuota] = useState<BirdieQuota>();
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
  const historyRef = useRef<HTMLDivElement>(null);
  const review = context.type === "QUESTION_REVIEW";

  useEffect(() => {
    const el = historyRef.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [turns, pending]);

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
        const available = availability.available && availability.knowledgeAvailable === true;
        if (disposed || check !== controller) return;
        if (!available || controller.signal.aborted) {
          clear(FALLBACK_NOTICE);
          return;
        }
        const recovered = freshAt.current === null;
        freshAt.current = started;
        setQuota(availability.quota);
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
      freshAt.current = null;
      if (document.visibilityState === "hidden") return;
      // Re-verify availability on tab return without wiping chat; poll() calls clear() if restricted.
      setReady(false);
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
    const req: BirdieRequest = { action: "EXPLAIN_WITH_SOURCES", context, message, history };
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
        setStatus(notice(error));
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

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) {
      event.preventDefault();
      event.currentTarget.form?.requestSubmit();
    }
  }

  return (
    <div className={styles.widget}>
      {!initiallyOpen && <button ref={opener} type="button" className="cb gold sm" aria-controls={open ? panelId : undefined}
        aria-expanded={open} onClick={() => open ? close() : setOpen(true)}>{open ? "Close Birdie" : "Ask Birdie"}</button>}
      {open && <section ref={panel} id={panelId} className={styles.panel} aria-label="Birdie" tabIndex={-1}
        onKeyDown={(event) => {
          if (event.key === "Escape") {
            event.preventDefault();
            close();
          }
        }}>
        <header className={styles.header}>
          <div className={styles.identity}>
            <div className={styles.avatar} aria-hidden="true">
              <PixelIcon name="bird" scale={2} />
            </div>
            <div>
              <div className={styles.titleRow}>
                <h3>Birdie</h3>
                <span className={`${styles.dot} ${pending ? styles.dotBusy : ready ? styles.dotOnline : ""}`} aria-hidden="true" />
              </div>
              <span className={styles.subtitle}>{review ? "Submitted answer review" : "Scout Drone · TOEIC Tutor"}</span>
            </div>
          </div>
          <button type="button" className="cb sm" onClick={close}>Close</button>
        </header>
        {quota && quota.limitTokens > 0 && <div className={styles.quota}>
          <label htmlFor={quotaId}>Birdie Battery <strong>{(quota.remainingTokens * 100 / quota.limitTokens).toFixed(1).replace(/\.0$/, "")}% remaining</strong></label>
          <progress id={quotaId} value={quota.remainingTokens} max={quota.limitTokens} />
          <small>{quota.remainingTokens} of {quota.limitTokens} output tokens left. Resets at midnight UTC. Shared limits may apply sooner.</small>
        </div>}
        <div ref={historyRef} className={styles.history} role="log" aria-label="Birdie conversation">
          {turns.length === 0 && ready && (
            <div className={styles.empty}>
              <strong>{review ? "Need help understanding this question?" : "Birdie is online."}</strong>
              {review
                ? "Ask why the keyed option works, or ask for a quick grammar breakdown."
                : "Ask about TOEIC grammar, vocabulary, or paste a sentence you want explained."}
            </div>
          )}
          {turns.map(({ message, response }, index) => <div key={index} className={styles.turn}>
            <p className={styles.question}>{message}</p>
            {response && <div className={styles.answer}>
              {response.mode === "llm" && <p className={`${styles.modeBadge} ${styles.modeLlm}`}>LLM mode · Ngoài nguồn bài học</p>}
              {response.mode === "rag" && <p className={`${styles.modeBadge} ${styles.modeRag}`}>RAG · Từ nguồn bài học</p>}
              <p>{response.answer}</p>
              {response.examples.length > 0 && (
                <div className={styles.examples}>
                  {response.examples.map(({ english, vietnamese }, i) => (
                    <p key={i} className={styles.example}><span lang="en">{english}</span><br />{vietnamese}</p>
                  ))}
                </div>
              )}
              {response.sources && response.sources.length > 0 && (
                <div className={styles.sourcesBlock}>
                  <p className={styles.sourcesLabel}>Sources</p>
                  <ul className={styles.sourcesList} aria-label="Sources">
                    {response.sources.map(({ id, title }) => <li key={id}>{title}</li>)}
                  </ul>
                </div>
              )}
            </div>}
          </div>)}
        </div>
        <p role="status" className={styles.status}>{status || (pending ? "Birdie is replying…" : !ready ? "Checking availability…" : "")}</p>
        <form className={styles.composer} onSubmit={(event) => void send(event)}>
          <label htmlFor={draftId}>Question for Birdie</label>
          <textarea id={draftId} value={draft} maxLength={4000} disabled={!ready || pending}
            placeholder={review ? "Example: Why is this answer correct?" : "Type or paste a TOEIC word, sentence, or question"}
            onKeyDown={handleKeyDown}
            onChange={(event) => setDraft(Array.from(event.target.value).slice(0, 2000).join(""))} />
          <div className={styles.actions}>
            <span className={styles.hint}>Enter to send · Shift+Enter for new line</span>
            <button className="cb gold sm" type="submit" disabled={!ready || pending || quotaExhausted || !draft.trim()}>Ask Birdie</button>
          </div>
        </form>
      </section>}
    </div>
  );
}
