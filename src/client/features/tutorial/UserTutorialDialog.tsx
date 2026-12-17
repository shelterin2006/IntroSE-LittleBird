import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { isDialogBackdropClick } from "../../shared/dialog-backdrop";
import { PixelIcon } from "../world/art/PixelCanvas";
import {
  TUTORIAL_STEPS,
  clampStepIndex,
  isLastStep,
  nextStepIndex,
  prevStepIndex,
  recordKeyTested,
} from "./tutorial-state";
import styles from "./UserTutorialDialog.module.css";

interface SpotlightRect {
  top: number;
  left: number;
  width: number;
  height: number;
  onRight: boolean;
}

interface Props {
  open: boolean;
  onComplete: () => void;
  onDismiss: () => void;
  onNavigate?: (route: string) => void;
  onPreview?: (route: string) => void;
}

export function UserTutorialDialog({ open, onComplete, onDismiss, onNavigate, onPreview }: Props) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [stepIndex, setStepIndex] = useState(0);
  const [visited, setVisited] = useState<Set<string>>(() => new Set([TUTORIAL_STEPS[0]!.id]));
  const [testedKeys, setTestedKeys] = useState<Set<string>>(() => new Set());
  const [spotlight, setSpotlight] = useState<SpotlightRect | null>(null);

  useEffect(() => {
    const modal = dialogRef.current;
    if (!modal) return;
    if (open) {
      setStepIndex(0);
      setVisited(new Set([TUTORIAL_STEPS[0]!.id]));
      setTestedKeys(new Set());
      if (!modal.open) {
        if (typeof modal.showModal === "function") modal.showModal();
        else modal.setAttribute("open", "");
      }
    } else if (modal.open) {
      if (typeof modal.close === "function") modal.close();
      else modal.removeAttribute("open");
    }
  }, [open]);

  const safeIndex = clampStepIndex(stepIndex);
  const step = TUTORIAL_STEPS[safeIndex]!;
  const last = isLastStep(safeIndex);

  useEffect(() => {
    if (!open) return;
    setVisited((previous) => {
      if (previous.has(step.id)) return previous;
      const next = new Set(previous);
      next.add(step.id);
      return next;
    });
  }, [open, step.id]);

  useEffect(() => {
    if (!open || !step.targetSelector) {
      setSpotlight(null);
      return;
    }
    const selector = step.targetSelector;
    const measure = () => {
      const target = document.querySelector(selector);
      if (!target) {
        setSpotlight(null);
        return;
      }
      const rect = target.getBoundingClientRect();
      if (rect.width <= 0 || rect.height <= 0) {
        setSpotlight(null);
        return;
      }
      const vw = window.innerWidth || 1280;
      setSpotlight({
        top: Math.max(2, rect.top - 4),
        left: Math.max(2, rect.left - 6),
        width: rect.width + 12,
        height: rect.height + 8,
        onRight: rect.left > vw * 0.55,
      });
    };
    const initialTarget = document.querySelector(selector);
    if (initialTarget && typeof initialTarget.scrollIntoView === "function") {
      initialTarget.scrollIntoView({ block: "nearest" });
    }
    measure();
    window.addEventListener("resize", measure);
    window.addEventListener("scroll", measure, true);
    return () => {
      window.removeEventListener("resize", measure);
      window.removeEventListener("scroll", measure, true);
    };
  }, [open, step.targetSelector]);

  if (!open) return null;

  function testKey(key: string) {
    if (!step.interactiveKeys) return;
    setTestedKeys((current) => recordKeyTested(current, key, step.interactiveKeys!));
  }

  function handleKeyDown(event: KeyboardEvent<HTMLDialogElement>) {
    if (event.key === "ArrowRight") {
      event.preventDefault();
      setStepIndex((current) => nextStepIndex(current));
    } else if (event.key === "ArrowLeft") {
      event.preventDefault();
      setStepIndex((current) => prevStepIndex(current));
    } else if (step.interactiveKeys) {
      testKey(event.key);
    }
  }

  const controlsVerified = Boolean(step.interactiveKeys && testedKeys.size >= 2);

  return (
    <dialog
      ref={dialogRef}
      className={`${styles.dialog}${spotlight?.onRight ? ` ${styles.dialogLeft}` : ""}`}
      aria-labelledby="user-tutorial-title"
      onCancel={(event) => {
        event.preventDefault();
        onDismiss();
      }}
      onClick={(event) => {
        if (isDialogBackdropClick(event)) onDismiss();
      }}
      onKeyDown={handleKeyDown}
    >
      {spotlight && (
        <div
          className={styles.spotlight}
          style={{
            top: `${spotlight.top}px`,
            left: `${spotlight.left}px`,
            width: `${spotlight.width}px`,
            height: `${spotlight.height}px`,
          }}
          aria-hidden="true"
        >
          {step.targetLabel && (
            <span className={`${styles.spotlightTag}${spotlight.onRight ? ` ${styles.spotlightTagRight}` : ""}`}>
              ▲ {step.targetLabel}
            </span>
          )}
        </div>
      )}

      <div className={styles.panel}>
        <header className={styles.header}>
          <div className={styles.headerLeft}>
            <div className={styles.iconBox} aria-hidden="true">
              <PixelIcon name={step.icon} scale={2} />
            </div>
            <div>
              <p className={styles.eyebrow}>{step.eyebrow}</p>
              <p className={styles.counter}>
                Step {safeIndex + 1} of {TUTORIAL_STEPS.length} · {visited.size}/{TUTORIAL_STEPS.length} explored
              </p>
            </div>
          </div>
          <button type="button" className="cb sm" onClick={onDismiss}>
            Close
          </button>
        </header>

        <div className={styles.body}>
          <h2 id="user-tutorial-title" className={styles.title}>
            {step.title}
          </h2>
          <p className={styles.summary}>{step.summary}</p>
          <ul className={styles.tips}>
            {step.tips.map((tip) => (
              <li key={tip}>{tip}</li>
            ))}
          </ul>

          {step.interactiveKeys && (
            <div className={styles.tryBox} aria-label="Interactive controls check">
              <div className={styles.tryHead}>
                <span className={styles.tryLabel}>Try controls now</span>
                <span className={controlsVerified ? styles.tryDone : styles.tryHint}>
                  {controlsVerified ? "Controls verified! Ready to roam." : "Press or click W / A / S / D / E"}
                </span>
              </div>
              <div className={styles.keyRow}>
                {step.interactiveKeys.map((key) => {
                  const active = testedKeys.has(key);
                  return (
                    <button
                      key={key}
                      type="button"
                      className={`${styles.keycap}${active ? ` ${styles.keycapActive}` : ""}`}
                      aria-pressed={active}
                      onClick={() => testKey(key)}
                    >
                      {key}
                    </button>
                  );
                })}
              </div>
            </div>
          )}

          {(onNavigate || onPreview) && (
            <div className={styles.jumpRow}>
              {onPreview && (
                <button
                  type="button"
                  className="cb sm"
                  onClick={() => onPreview(step.route)}
                >
                  Preview in background
                </button>
              )}
              {onNavigate && (
                <button
                  type="button"
                  className="cb sm"
                  onClick={() => onNavigate(step.route)}
                >
                  {step.ctaLabel}
                </button>
              )}
            </div>
          )}
        </div>

        <div className={styles.dots} role="group" aria-label="Tutorial steps">
          {TUTORIAL_STEPS.map((item, idx) => (
            <button
              key={item.id}
              type="button"
              className={`${styles.dot}${idx === safeIndex ? ` ${styles.dotActive}` : visited.has(item.id) ? ` ${styles.dotVisited}` : ""}`}
              aria-label={`Go to step ${idx + 1}: ${item.title}`}
              aria-current={idx === safeIndex ? "step" : undefined}
              onClick={() => setStepIndex(idx)}
            />
          ))}
        </div>

        <footer className={styles.footer}>
          <button type="button" className="text-button" onClick={onDismiss}>
            Skip tutorial
          </button>
          <div className={styles.navActions}>
            <button
              type="button"
              className="cb sm"
              disabled={safeIndex === 0}
              onClick={() => setStepIndex((current) => prevStepIndex(current))}
            >
              Back
            </button>
            {last ? (
              <button type="button" className="cb gold sm" onClick={onComplete}>
                Finish
              </button>
            ) : (
              <button
                type="button"
                className="cb gold sm"
                onClick={() => setStepIndex((current) => nextStepIndex(current))}
              >
                Next
              </button>
            )}
          </div>
        </footer>
      </div>
    </dialog>
  );
}
