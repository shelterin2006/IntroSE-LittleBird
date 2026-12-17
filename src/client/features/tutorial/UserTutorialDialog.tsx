import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { isDialogBackdropClick } from "../../shared/dialog-backdrop";
import { PixelIcon } from "../world/art/PixelCanvas";
import {
  TUTORIAL_STEPS,
  clampStepIndex,
  isLastStep,
  nextStepIndex,
  prevStepIndex,
} from "./tutorial-state";
import styles from "./UserTutorialDialog.module.css";

interface Props {
  open: boolean;
  onComplete: () => void;
  onDismiss: () => void;
  onNavigate?: (route: string) => void;
}

export function UserTutorialDialog({ open, onComplete, onDismiss, onNavigate }: Props) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [stepIndex, setStepIndex] = useState(0);

  useEffect(() => {
    const modal = dialogRef.current;
    if (!modal) return;
    if (open) {
      setStepIndex(0);
      if (!modal.open) {
        if (typeof modal.showModal === "function") modal.showModal();
        else modal.setAttribute("open", "");
      }
    } else if (modal.open) {
      if (typeof modal.close === "function") modal.close();
      else modal.removeAttribute("open");
    }
  }, [open]);

  if (!open) return null;

  const safeIndex = clampStepIndex(stepIndex);
  const step = TUTORIAL_STEPS[safeIndex]!;
  const last = isLastStep(safeIndex);

  function handleKeyDown(event: KeyboardEvent<HTMLDialogElement>) {
    if (event.key === "ArrowRight") {
      event.preventDefault();
      setStepIndex((current) => nextStepIndex(current));
    } else if (event.key === "ArrowLeft") {
      event.preventDefault();
      setStepIndex((current) => prevStepIndex(current));
    }
  }

  return (
    <dialog
      ref={dialogRef}
      className={styles.dialog}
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
      <div className={styles.panel}>
        <header className={styles.header}>
          <div className={styles.headerLeft}>
            <div className={styles.iconBox} aria-hidden="true">
              <PixelIcon name={step.icon} scale={2} />
            </div>
            <div>
              <p className={styles.eyebrow}>{step.eyebrow}</p>
              <p className={styles.counter}>
                Step {safeIndex + 1} of {TUTORIAL_STEPS.length}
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
          {onNavigate && (
            <div className={styles.jumpRow}>
              <button
                type="button"
                className="cb sm"
                onClick={() => onNavigate(step.route)}
              >
                {step.ctaLabel}
              </button>
            </div>
          )}
        </div>

        <div className={styles.dots} role="group" aria-label="Tutorial steps">
          {TUTORIAL_STEPS.map((item, idx) => (
            <button
              key={item.id}
              type="button"
              className={`${styles.dot}${idx === safeIndex ? ` ${styles.dotActive}` : ""}`}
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
