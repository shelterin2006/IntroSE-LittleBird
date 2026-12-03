import { useEffect, useId, useRef, useState, type FormEvent } from "react";
import { ApiError, AUTH_UNAUTHORIZED_EVENT } from "../../shared/api";
import { askBirdie, readBirdieAvailability, type BirdieContext, type BirdieMessage, type BirdieRequest, type BirdieResponse } from "./birdie-api";
import styles from "./BirdieWidget.module.css";

const POLL_MS = 2000;
const POLICY_TIMEOUT_MS = 1000;
const FRESH_MS = 3000;
const FALLBACK_NOTICE = "Birdie hiện không khả dụng. Bạn vẫn có thể tiếp tục học hoặc xem lại bài.";
type Turn = { message: string; response?: BirdieResponse };

function notice(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === "ASSESSMENT_ACTIVE") return "Birdie tạm khóa khi bạn đang làm bài.";
    if (error.status === 401) return "Hãy đăng nhập lại để dùng Birdie.";
    if (error.status === 429) return "Đã chạm giới hạn Birdie. Hãy thử lại sau.";
    if (error.code === "INSUFFICIENT_CONTEXT") return "Câu này chưa có đủ bằng chứng để Birdie giải thích.";
    if (error.code === "INVALID_REQUEST") return "Hãy kiểm tra lại câu hỏi và bỏ thông tin riêng tư.";
  }
  return FALLBACK_NOTICE;
}

export function BirdieWidget({ context, initiallyOpen = false, onClose }: {
  context: BirdieContext;
  initiallyOpen?: boolean;
  onClose?: () => void;
}) {
  const key = context.type === "FREE_CHAT" ? context.type : `${context.attemptId}/${context.id}`;
  return <Conversation key={key} context={context} initiallyOpen={initiallyOpen} onClose={onClose} />;
}

function Conversation({ context, initiallyOpen, onClose }: {
  context: BirdieContext;
  initiallyOpen: boolean;
  onClose?: () => void;
}) {
  const [open, setOpen] = useState(initiallyOpen);
  const [ready, setReady] = useState(false);
  const [draft, setDraft] = useState("");
  const [turns, setTurns] = useState<Turn[]>([]);
  const [pending, setPending] = useState(false);
  const [status, setStatus] = useState("");
  const panelId = useId();
  const draftId = useId();
  const active = useRef<AbortController | null>(null);
  const freshAt = useRef<number | null>(null);
  const opener = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLElement>(null);
  const review = context.type === "QUESTION_REVIEW";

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
        const available = await readBirdieAvailability(controller.signal);
        if (disposed || check !== controller) return;
        if (!available || controller.signal.aborted) {
          clear(FALLBACK_NOTICE);
          return;
        }
        const recovered = freshAt.current === null;
        freshAt.current = started;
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
      clear("Hãy đăng nhập lại để dùng Birdie.");
      setOpen(false);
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
    if (!message || Array.from(message).length > 2000 || active.current || !ready ||
      freshAt.current === null || performance.now() - freshAt.current >= FRESH_MS) return;
    const history = turns.flatMap(({ message, response }): BirdieMessage[] => response ? [
      { role: "user", content: message },
      { role: "assistant", content: response.answer },
    ] : []).slice(-6);
    const action = (event.nativeEvent as SubmitEvent).submitter?.getAttribute("value");
    const req: BirdieRequest = action === "practice"
      ? { action: "SUGGEST_PRACTICE", context, message, history }
      : context.type === "QUESTION_REVIEW"
        ? { action: "EXPLAIN_MISTAKE", context, message, history }
        : { action: "EXPLAIN_CONTENT", context, message, history };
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
        active.current = null;
        setPending(false);
      }
    }
  }

  return (
    <div className={styles.widget}>
      {!initiallyOpen && <button ref={opener} type="button" className="cb gold sm" aria-controls={open ? panelId : undefined}
        aria-expanded={open} onClick={() => open ? close() : setOpen(true)}>Hỏi Birdie</button>}
      {open && <section ref={panel} id={panelId} className={styles.panel} aria-label="Birdie" tabIndex={-1}
        onKeyDown={(event) => { if (event.key === "Escape") close(); }}>
        <header className={styles.header}>
          <div><h3>Birdie</h3><span>{review ? "Giải thích câu đã nộp" : "Trợ lý TOEIC"}</span></div>
          <button type="button" className="cb sm" onClick={close}>Đóng</button>
        </header>
        <div className={styles.history} role="log" aria-label="Hội thoại Birdie">
          {turns.map(({ message, response }, index) => <div key={index} className={styles.turn}>
            <p className={styles.question}>{message}</p>
            {response && <div className={styles.answer}>
              <p>{response.answer}</p>
              {response.examples.map(({ english, vietnamese }, i) => <p key={i}><span lang="en">{english}</span><br />{vietnamese}</p>)}
              {response.recommendedLessonIds.length > 0 && <ul>
                {response.recommendedLessonIds.map((id, i) => <li key={id}><a href={`/learn/lessons/${encodeURIComponent(id)}`}>Bài luyện tập {i + 1}</a></li>)}
              </ul>}
            </div>}
          </div>)}
        </div>
        <p role="status" className={styles.status}>{status || (pending ? "Birdie đang trả lời…" : !ready ? "Đang kiểm tra quyền hỗ trợ…" : "")}</p>
        <form onSubmit={(event) => void send(event)}>
          <label htmlFor={draftId}>Câu hỏi cho Birdie</label>
          <textarea id={draftId} value={draft} maxLength={4000} disabled={!ready || pending}
            placeholder={review ? "Ví dụ: Vì sao đáp án này đúng?" : "Nhập hoặc dán từ, câu hoặc câu hỏi TOEIC"}
            onChange={(event) => setDraft(Array.from(event.target.value).slice(0, 2000).join(""))} />
          <div className={styles.actions}>
            <button className="cb gold sm" type="submit" value="explain" disabled={!ready || pending || !draft.trim()}>{review ? "Giải thích" : "Gửi câu hỏi"}</button>
            <button className="cb sm" type="submit" value="practice" disabled={!ready || pending || !draft.trim()}>Gợi ý luyện tập</button>
          </div>
        </form>
      </section>}
    </div>
  );
}
