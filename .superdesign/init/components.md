# Shared UI Components (`src/client/`)

Framework: **React 19.3.1 + Vite 8.3.6 + TypeScript 6.0.3 (strict) + React Router 8.5.1 + Phaser 4.2.1**
Component library: **Custom cyberpunk/pixel-art CSS primitives** (`src/client/styles.css`, `src/client/public/prototype/story.css`, CSS Modules for `BirdieWidget`). No Tailwind, no shadcn/ui, no Next.js.

---

## StatusBanner
- Path: `src/client/shared/status-banner.tsx`
- Description: Accessible inline status/alert banner for loading, success, warning, and error states.
- Key props: `kind: "info" | "success" | "error" | "warning"`, `children: ReactNode`

```tsx
import type { ReactNode } from "react";

export type BannerKind = "info" | "success" | "error" | "warning";

interface Props {
  kind: BannerKind;
  children: ReactNode;
}

/** Announces loading, success, warning and error states to assistive technology. */
export function StatusBanner({ kind, children }: Props) {
  const role = kind === "error" ? "alert" : "status";
  return (
    <div className={`banner banner-${kind}`} role={role}>
      {children}
    </div>
  );
}
```

---

## Field, describedBy, useFocusFirstError
- Path: `src/client/shared/field.tsx`
- Description: Form field wrapper linking `<label>`, hint, validation error, and focus-on-first-error helpers.
- Key props: `id: string`, `label: string`, `error?: string`, `hint?: string`, `children: ReactNode`

```tsx
import { useEffect, type ReactNode, type RefObject } from "react";

interface FieldProps {
  id: string;
  label: string;
  error?: string;
  hint?: string;
  children: ReactNode;
}

/** Label + control + hint + error. The control gets its accessibility attributes from describedBy(). */
export function Field({ id, label, error, hint, children }: FieldProps) {
  return (
    <div className={`field${error ? " field-invalid" : ""}`}>
      <label htmlFor={id}>{label}</label>
      {children}
      {hint && (
        <p className="field-hint" id={`${id}-hint`}>
          {hint}
        </p>
      )}
      {error && (
        <p className="field-error" id={`${id}-error`}>
          {error}
        </p>
      )}
    </div>
  );
}

/** Accessibility attributes for a control rendered inside <Field>. */
export function describedBy(id: string, error?: string, hint?: string) {
  const ids = [hint ? `${id}-hint` : "", error ? `${id}-error` : ""].filter(Boolean).join(" ");
  return { id, "aria-invalid": error ? true : undefined, "aria-describedby": ids || undefined };
}

/** Moves focus to the first invalid control after a failed submit. */
export function useFocusFirstError(formRef: RefObject<HTMLElement | null>, errors: Record<string, string>) {
  useEffect(() => {
    if (Object.keys(errors).length === 0) return;
    const first = formRef.current?.querySelector<HTMLElement>('[aria-invalid="true"]');
    first?.focus();
  }, [errors, formRef]);
}
```

---

## Route Guards (`RequireRole`, `PublicOnly`)
- Path: `src/client/shared/route-guards.tsx`
- Description: Auth/role-aware route wrappers redirecting anonymous or mismatched-role users.
- Key props: `role: UserRole` (`"learner" | "admin"`)

```tsx
import { Navigate, Outlet, useLocation } from "react-router";
import { defaultPathForRole, safeReturnPath } from "../features/auth/auth-validation";
import { useAuth } from "../features/auth/auth-context";
import type { UserRole } from "../features/auth/auth-api";
import { StatusBanner } from "./status-banner";

function AuthResolution() {
  const auth = useAuth();
  if (auth.status === "loading") return <StatusBanner kind="info">Restoring your session…</StatusBanner>;
  if (auth.status === "error") {
    return (
      <StatusBanner kind="error">
        <p>{auth.error}</p>
        <button className="btn btn-small" type="button" onClick={() => void auth.refresh()}>Retry</button>
      </StatusBanner>
    );
  }
  return null;
}

export function RequireRole({ role }: { role: UserRole }) {
  const auth = useAuth();
  const location = useLocation();
  if (auth.status === "loading" || auth.status === "error") return <AuthResolution />;
  if (auth.status === "anonymous" || !auth.user) {
    const from = safeReturnPath(`${location.pathname}${location.search}${location.hash}`);
    return <Navigate to="/login" replace state={{ from }} />;
  }
  if (auth.user.role !== role) return <Navigate to={defaultPathForRole(auth.user.role)} replace />;
  return <Outlet />;
}

export function PublicOnly() {
  const auth = useAuth();
  const location = useLocation();
  if (auth.status === "loading" || auth.status === "error") return <AuthResolution />;
  if (auth.status === "authenticated" && auth.user) {
    const state = location.state as { from?: unknown } | null;
    const from = safeReturnPath(state?.from);
    const destination = from?.startsWith(auth.user.role === "learner" ? "/learn/" : "/admin/") ? from : defaultPathForRole(auth.user.role);
    return <Navigate to={destination} replace />;
  }
  return <Outlet />;
}
```

---

## StatusBadge & SkillBadge
- Path: `src/client/features/content/status-badge.tsx`
- Description: Status pill (`draft`/`published`/`archived`) and TOEIC skill pill (`listening`/`reading`).
- Key props: `status: LessonStatus`, `skill: Skill`

```tsx
import type { LessonStatus, Skill } from "./types";

const STATUS_TEXT: Record<LessonStatus, string> = { draft: "Draft", published: "Published", archived: "Archived" };

export function StatusBadge({ status }: { status: LessonStatus }) {
  return <span className={`badge badge-${status}`}>{STATUS_TEXT[status]}</span>;
}

export function SkillBadge({ skill }: { skill: Skill }) {
  return <span className={`badge badge-${skill}`}>{skill === "listening" ? "Listening" : "Reading"}</span>;
}
```

---

## ImageZoomDialog
- Path: `src/client/features/lessons/ImageZoomDialog.tsx`
- Description: Click-to-zoom accessible modal preview for TOEIC Part 1/reading images.
- Key props: `src: string`, `label: string`, `onLoadError?: () => void`

```tsx
import { useRef } from "react";

export function ImageZoomDialog({ src, label, onLoadError }: { src: string; label: string; onLoadError?: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  function close() {
    dialog.current?.close();
    trigger.current?.focus();
  }
  return <>
    <button ref={trigger} type="button" className="lesson-zoom-trigger" aria-label={"Zoom " + label} onClick={() => dialog.current?.showModal()}>
      <img className="question-media" src={src} alt={label} onError={onLoadError} />
    </button>
    <dialog ref={dialog} className="lesson-zoom-dialog" aria-label={label} onCancel={(event) => {
      event.preventDefault();
      close();
    }}>
      <button type="button" className="btn btn-small" onClick={close}>Close image</button>
      <img src={src} alt={label} />
    </dialog>
  </>;
}
```

---

## AudioPlayer
- Path: `src/client/features/lessons/AudioPlayer.tsx`
- Description: Dual-mode TOEIC audio player supporting `unlimited` practice playback and single-play `restricted` exam playback.
- Key props: `src: string`, `label: string`, `policy?: "unlimited" | "restricted"`, `playbackKey?: string`

```tsx
import { useRef, useState, type KeyboardEvent } from "react";

import { rememberPlay, wasPlayed } from "./listening-state";

export type PlaybackPolicy = "unlimited" | "restricted";

interface Props {
  src: string;
  label: string;
  policy?: PlaybackPolicy;
  playbackKey?: string;
}

type PlaybackState = "idle" | "playing" | "paused" | "ended" | "error";

export function AudioPlayer({ src, label, policy = "unlimited", playbackKey }: Props) {
  return policy === "restricted"
    ? <RestrictedAudio key={playbackKey ?? src} src={src} label={label} playbackKey={playbackKey} />
    : <UnlimitedAudio src={src} label={label} />;
}

function RestrictedAudio({ src, label, playbackKey }: Props) {
  const audioRef = useRef<HTMLAudioElement>(null);
  const [state, setState] = useState<"ready" | "starting" | "played" | "interrupted" | "error">(() => wasPlayed(playbackKey) ? "played" : "ready");
  const requested = useRef(false);
  const consumed = useRef(state === "played");

  function confirm() {
    if (!requested.current || consumed.current) return;
    consumed.current = true;
    rememberPlay(playbackKey);
    setState("played");
  }

  async function play() {
    const audio = audioRef.current;
    if (!audio || requested.current || consumed.current) return;
    requested.current = true;
    if (state === "error") audio.load();
    setState("starting");
    try {
      await audio.play();
      confirm();
    } catch {
      if (!consumed.current) {
        requested.current = false;
        setState("error");
      }
    }
  }

  return <div className="audio-player" role="group" aria-label={label}>
    <audio ref={audioRef} src={src} preload="metadata" onPlaying={confirm}
      onPause={(event) => {
        if (consumed.current && !event.currentTarget.ended) setState("interrupted");
      }}
      onError={() => {
        if (consumed.current) {
          setState("interrupted");
        } else {
          requested.current = false;
          setState("error");
        }
      }} />
    {!consumed.current && <button className="btn btn-small" type="button" aria-label={state === "error" ? "Retry audio" : "Play audio"}
      disabled={state === "starting"} onClick={() => void play()}>
      <span aria-hidden="true">&#9654;</span>
    </button>}
    <span role="status">{state === "error" ? "Audio could not be played" :
      state === "starting" ? "Starting audio" : state === "played" ? "Playback used" :
      state === "interrupted" ? "Playback was interrupted. You can continue answering." : "Ready"}</span>
    <p className="audio-player-help">Replay is unavailable for this attempt.</p>
  </div>;
}

function UnlimitedAudio({ src, label }: Props) {
  const audioRef = useRef<HTMLAudioElement>(null);
  const [state, setState] = useState<PlaybackState>("idle");
  const hasStarted = state !== "idle" && state !== "error";

  async function play() {
    const audio = audioRef.current;
    if (!audio) return;
    try {
      await audio.play();
      setState("playing");
    } catch {
      setState("error");
    }
  }

  function pause() {
    audioRef.current?.pause();
    setState("paused");
  }

  async function replay() {
    const audio = audioRef.current;
    if (!audio) return;
    audio.currentTime = 0;
    await play();
  }

  function retry() {
    const audio = audioRef.current;
    if (!audio) return;
    audio.load();
    setState("idle");
  }

  function handleKeyboard(event: KeyboardEvent<HTMLDivElement>) {
    if (event.target !== event.currentTarget) return;
    if (event.key === " ") {
      event.preventDefault();
      if (state === "playing") pause(); else void play();
    }
    if (event.key.toLowerCase() === "r" && hasStarted) {
      event.preventDefault();
      void replay();
    }
  }

  const primaryLabel = state === "playing" ? "Pause audio" : state === "paused" ? "Resume audio" : "Play audio";

  return (
    <div className="audio-player" role="group" aria-label={label} tabIndex={0} onKeyDown={handleKeyboard}>
      <audio
        ref={audioRef}
        preload="metadata"
        src={src}
        controlsList="nodownload noplaybackrate"
        onPlay={() => setState("playing")}
        onPause={() => setState((current) => current === "ended" ? current : "paused")}
        onEnded={() => setState("ended")}
        onError={() => setState("error")}
      >
        Your browser does not support audio playback.
      </audio>
      <div className="audio-player-controls">
        {state === "error"
          ? <button className="btn btn-small" type="button" onClick={retry}>Retry audio</button>
          : <button className="btn btn-small" type="button" onClick={state === "playing" ? pause : () => void play()}>{primaryLabel}</button>}
        {hasStarted && <button className="text-button" type="button" onClick={() => void replay()}>Replay</button>}
        <span className="audio-player-status" aria-live="polite">
          {state === "idle" && "Ready"}
          {state === "playing" && "Playing"}
          {state === "paused" && "Paused"}
          {state === "ended" && "Finished"}
          {state === "error" && "Audio could not be played"}
        </span>
      </div>
      <p className="audio-player-help">
        Space: play or pause. R: replay.
      </p>
    </div>
  );
}
```

---

## BirdieWidget
- Path: `src/client/features/birdie/BirdieWidget.tsx` (+ `BirdieWidget.module.css`)
- Description: AI tutor drawer/panel with quota display, availability polling, and explain/practice actions.
- Key props: `context: BirdieContext`, `initiallyOpen?: boolean`, `onClose?: () => void`

```tsx
import { useEffect, useEffectEvent, useId, useRef, useState, type FormEvent } from "react";
import { ApiError, AUTH_UNAUTHORIZED_EVENT } from "../../shared/api";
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
    if (error.status === 429) return "Birdie has reached its usage limit. Try again later.";
    if (error.code === "INSUFFICIENT_CONTEXT") return "Birdie needs more evidence to explain this question.";
    if (error.code === "INVALID_REQUEST") return "Check your question and remove any private information.";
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
  const [quota, setQuota] = useState<BirdieQuota>();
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
        const available = availability.available;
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
        {quota && <p className={styles.quota}>AI calls remaining today: <strong>{quota.remaining} / {quota.limit}</strong><br /><small>Resets at midnight UTC. Fallback uses an additional call. Provider limits may apply sooner.</small></p>}
        <div className={styles.history} role="log" aria-label="Birdie conversation">
          {turns.map(({ message, response }, index) => <div key={index} className={styles.turn}>
            <p className={styles.question}>{message}</p>
            {response && <div className={styles.answer}>
              <p>{response.answer}</p>
              {response.examples.map(({ english, vietnamese }, i) => <p key={i}><span lang="en">{english}</span><br />{vietnamese}</p>)}
              {response.recommendedLessonIds.length > 0 && <ul>
                {response.recommendedLessonIds.map((id, i) => <li key={id}><a href={`/learn/lessons/${encodeURIComponent(id)}`}>Practice lesson {i + 1}</a></li>)}
              </ul>}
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
            <button className="cb gold sm" type="submit" value="explain" disabled={!ready || pending || !draft.trim()}>{review ? "Explain answer" : "Send question"}</button>
            <button className="cb sm" type="submit" value="practice" disabled={!ready || pending || !draft.trim()}>Suggest practice</button>
          </div>
        </form>
      </section>}
    </div>
  );
}
```

---

## CharacterPicker
- Path: `src/client/features/profile/CharacterPicker.tsx`
- Description: Radio-card grid selector for learner avatar assets.
- Key props: `assets: CharacterAsset[]`, `selectedId: string | null`, `onSelect(id: string | null): void`

```tsx
import type { CharacterAsset } from "./profile-api";

export function CharacterPicker({ assets, selectedId, onSelect }: {
  assets: CharacterAsset[];
  selectedId: string | null;
  onSelect(id: string | null): void;
}) {
  if (assets.length === 0) return <p className="muted">No reviewed character images are available yet.</p>;
  return (
    <fieldset className="character-picker">
      <legend>Character image</legend>
      <label className={selectedId === null ? "character-card selected" : "character-card"}>
        <input type="radio" name="character" checked={selectedId === null} onChange={() => onSelect(null)} />
        <span className="character-placeholder" aria-hidden="true">—</span><strong>No character</strong>
      </label>
      {assets.map((asset) => (
        <label className={selectedId === asset.id ? "character-card selected" : "character-card"} key={asset.id}>
          <input type="radio" name="character" checked={selectedId === asset.id} onChange={() => onSelect(asset.id)} />
          <img src={asset.imageUrl} alt={asset.altText} width={asset.width} height={asset.height} />
          <strong>{asset.displayName}</strong>
        </label>
      ))}
    </fieldset>
  );
}
```

---

## StudyRecommendations
- Path: `src/client/features/profile/StudyRecommendations.tsx`
- Description: Card rendering rule-based next study recommendations fetched from `/progress/me/recommendations`.
- Key props: `goalsUpdatedAt: string | null`

```tsx
import { useEffect, useState } from "react";
import { Link, useLocation } from "react-router";
import { readRecommendations, type StudyRecommendation } from "../world/progress-api";

const actions: Record<StudyRecommendation["action"], string> = { resume: "Resume", start: "Start", review: "Review" };
const reasons: Record<StudyRecommendation["reason"], string> = {
  weak_practice_part: "You answered fewer than 60% correctly in recent practice.",
  placement_weak_skill: "Your placement identified this skill as an area to practise.",
  explore_unassessed_part: "You have no recent practice for this Part.",
  maintain_practice: "Keep practising this Part to maintain your progress.",
};

export function StudyRecommendations({ goalsUpdatedAt }: { goalsUpdatedAt: string | null }) {
  const location = useLocation();
  const [requestNumber, setRequestNumber] = useState(0);
  const [items, setItems] = useState<StudyRecommendation[] | "unavailable" | null>(null);

  useEffect(() => {
    let current = true;
    setItems(null);
    void readRecommendations().then(
      (result) => { if (current) setItems(result); },
      () => { if (current) setItems("unavailable"); },
    );
    return () => { current = false; };
  }, [goalsUpdatedAt, location.key, requestNumber]);

  return <section className="card" aria-labelledby="study-recommendations">
    <h2 className="hud-h" id="study-recommendations">Recommended next</h2>
    {items === null && <p className="sm mute" role="status">Loading recommendations…</p>}
    {items === "unavailable" && <p role="alert">Study recommendations are unavailable.{" "}
      <button type="button" className="cb sm" onClick={() => setRequestNumber((value) => value + 1)}>Retry recommendations</button>
    </p>}
    {Array.isArray(items) && (items.length === 0
      ? <p className="sm mute">No study activities are available yet.</p>
      : <ol className="vstack study-recommendations-list">{items.map((item) => <li key={item.lessonId}>
          <Link to={item.action === "resume" && item.attemptId
            ? `/learn/attempts/${item.attemptId}` : `/learn/lessons/${item.lessonId}`}>
            {actions[item.action]}: {item.title}
          </Link>
          <p className="sm mute"><span className="study-recommendation-skill">Part {item.toeicPart} · {item.skill}</span><br />{reasons[item.reason]}</p>
        </li>)}</ol>)}
  </section>;
}
```
