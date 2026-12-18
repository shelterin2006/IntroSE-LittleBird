import { useEffect, useRef, useState, type KeyboardEvent } from "react";

import { rememberPlay, wasPlayed } from "./listening-state";

export type PlaybackPolicy = "unlimited" | "restricted";

interface Props {
  src: string;
  label: string;
  policy?: PlaybackPolicy;
  playbackKey?: string;
}

type PlaybackState = "idle" | "playing" | "paused" | "ended" | "error";

function useAudioElement() {
  const ref = useRef<HTMLAudioElement>(null);
  useEffect(() => {
    const audio = ref.current;
    return () => {
      if (audio && !audio.paused) audio.pause();
    };
  }, []);
  return ref;
}

export function AudioPlayer({ src, label, policy = "unlimited", playbackKey }: Props) {
  return policy === "restricted"
    ? <RestrictedAudio key={playbackKey ?? src} src={src} label={label} playbackKey={playbackKey} />
    : <UnlimitedAudio src={src} label={label} />;
}

function RestrictedAudio({ src, label, playbackKey }: Props) {
  const audioRef = useAudioElement();
  const [state, setState] = useState<"ready" | "starting" | "played" | "ended" | "interrupted" | "error">(() => wasPlayed(playbackKey) ? "played" : "ready");
  const requested = useRef(false);
  const consumed = useRef(state === "played");
  const playbackTime = useRef(0);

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
      onEnded={() => {
        confirm();
        setState("ended");
      }}
      onTimeUpdate={({ currentTarget: audio }) => {
        if (!audio.seeking) playbackTime.current = audio.currentTime;
      }}
      onSeeking={({ currentTarget: audio }) => {
        if (Math.abs(audio.currentTime - playbackTime.current) > 0.01) audio.currentTime = playbackTime.current;
      }}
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
      state === "interrupted" ? "Playback was interrupted. You can continue answering." :
      state === "ended" ? "Playback finished. Replay is unavailable." : "Ready"}</span>
    <p className="audio-player-help">Replay is unavailable for this attempt.</p>
  </div>;
}

function UnlimitedAudio({ src, label }: Props) {
  const audioRef = useAudioElement();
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
