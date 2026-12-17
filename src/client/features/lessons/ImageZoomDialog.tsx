import { useRef } from "react";
import { isDialogBackdropClick } from "../../shared/dialog-backdrop";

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
    <dialog ref={dialog} className="lesson-zoom-dialog" aria-label={label}
      onCancel={(event) => {
        event.preventDefault();
        close();
      }}
      onClick={(event) => { if (isDialogBackdropClick(event)) close(); }}
    >
      <button type="button" className="btn btn-small" onClick={close}>Close image</button>
      <img src={src} alt={label} />
    </dialog>
  </>;
}
