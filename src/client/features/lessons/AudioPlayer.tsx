import { useRef, useState, type KeyboardEvent } from "react";

export type PlaybackPolicy = "unlimited" | "restricted";

interface Props {
  src: string;
  label: string;
  policy?: PlaybackPolicy;
}

type PlaybackState = "idle" | "playing" | "paused" | "ended" | "error";

export function AudioPlayer({ src, label, policy = "unlimited" }: Props) {
  const audioRef = useRef<HTMLAudioElement>(null);
  const [state, setState] = useState<PlaybackState>("idle");
  const restricted = policy === "restricted";
  const hasStarted = state !== "idle" && state !== "error";

  async function play() {
    const audio = audioRef.current;
    if (!audio || (restricted && state === "ended")) return;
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
    if (!audio || restricted) return;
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
    if (event.key.toLowerCase() === "r" && !restricted && hasStarted) {
      event.preventDefault();
      void replay();
    }
  }

  const primaryLabel = state === "playing" ? "Pause audio" : state === "paused" ? "Resume audio" : "Play audio";
  const primaryDisabled = restricted && state === "ended";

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
          : <button className="btn btn-small" type="button" disabled={primaryDisabled} onClick={state === "playing" ? pause : () => void play()}>{primaryLabel}</button>}
        {!restricted && hasStarted && <button className="text-button" type="button" onClick={() => void replay()}>Replay</button>}
        <span className="audio-player-status" aria-live="polite">
          {state === "idle" && "Ready"}
          {state === "playing" && "Playing"}
          {state === "paused" && "Paused"}
          {state === "ended" && (restricted ? "Playback complete" : "Finished")}
          {state === "error" && "Audio could not be played"}
        </span>
      </div>
      <p className="audio-player-help">
        Space: play or pause{restricted ? ". Replay is unavailable for this attempt." : "; R: replay."}
      </p>
    </div>
  );
}
