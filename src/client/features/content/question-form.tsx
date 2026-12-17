import { useRef, useState, type FormEvent } from "react";
import { ApiError, describeError } from "../../shared/api";
import { describedBy, Field, useFocusFirstError } from "../../shared/field";
import { StatusBanner } from "../../shared/status-banner";
import { createQuestion, updateQuestion } from "./content-api";
import { OPTION_LABELS, type AuthoringQuestion, type OptionWrite, type QuestionWrite, type Skill } from "./types";

interface Props {
  lessonId: string;
  baseRevision?: number;
  skill: Skill;
  toeicPart?: number;
  /** Present when editing. */
  question?: AuthoringQuestion;
  defaultPosition: number;
  /** Field errors to show immediately, e.g. from a rejected publication. */
  initialErrors?: Record<string, string>;
  onSaved: (question: AuthoringQuestion) => void;
  onCancel: () => void;
}

interface FormValues {
  prompt: string;
  position: string;
  options: OptionWrite[];
  correctOptionLabel: string;
  explanation: string;
  audioUrl: string;
  passage: string;
}

function defaultOptionCount(toeicPart?: number): number {
  if (toeicPart === undefined || toeicPart === 2) return 3;
  return 4;
}

function initialValues(question: AuthoringQuestion | undefined, defaultPosition: number, toeicPart?: number): FormValues {
  if (question) {
    return {
      prompt: question.prompt,
      position: String(question.position),
      options: question.options.map((o) => ({ label: o.label, text: o.text })),
      correctOptionLabel: question.correctOptionLabel,
      explanation: question.explanation,
      audioUrl: question.audioUrl ?? "",
      passage: question.passage ?? "",
    };
  }
  return {
    prompt: "",
    position: String(defaultPosition),
    options: OPTION_LABELS.slice(0, defaultOptionCount(toeicPart)).map((label) => ({ label, text: "" })),
    correctOptionLabel: "",
    explanation: "",
    audioUrl: "",
    passage: "",
  };
}

export function QuestionForm({ lessonId, baseRevision, skill, toeicPart, question, defaultPosition, initialErrors, onSaved, onCancel }: Props) {
  const [values, setValues] = useState<FormValues>(() => initialValues(question, defaultPosition, toeicPart));
  const [errors, setErrors] = useState<Record<string, string>>(() => initialErrors ?? {});
  const [message, setMessage] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const formRef = useRef<HTMLFormElement>(null);
  useFocusFirstError(formRef, errors);

  const prefix = question ? `question-${question.id}` : "new-question";
  const listening = skill === "listening";

  const set = <K extends keyof FormValues>(key: K, value: FormValues[K]) => setValues((v) => ({ ...v, [key]: value }));
  const setOptionText = (index: number, text: string) =>
    setValues((v) => ({ ...v, options: v.options.map((o, i) => (i === index ? { ...o, text } : o)) }));

  function addOption() {
    setValues((v) => {
      const label = OPTION_LABELS[v.options.length];
      return label ? { ...v, options: [...v.options, { label, text: "" }] } : v;
    });
  }

  function removeLastOption() {
    setValues((v) => {
      if (v.options.length <= 3) return v;
      const removed = v.options[v.options.length - 1];
      return {
        ...v,
        options: v.options.slice(0, -1),
        correctOptionLabel: removed && removed.label === v.correctOptionLabel ? "" : v.correctOptionLabel,
      };
    });
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (saving) return;
    const body: QuestionWrite = {
      prompt: values.prompt,
      position: Number.parseInt(values.position, 10) || 0,
      type: "single_choice",
      options: values.options,
      correctOptionLabel: values.correctOptionLabel,
      explanation: values.explanation,
      audioUrl: values.audioUrl.trim() || undefined,
      // Listening questions have no passage field; never resend a hidden old value.
      passage: !listening && values.passage.trim() ? values.passage : undefined,
    };
    setSaving(true);
    setMessage(null);
    try {
      const result = question ? await updateQuestion(question.id, body, baseRevision) : await createQuestion(lessonId, body, baseRevision);
      setErrors({});
      onSaved(result.data);
    } catch (err) {
      // Keep every typed value so the administrator can correct and retry.
      setErrors(err instanceof ApiError ? err.fields : {});
      setMessage(describeError(err));
    } finally {
      setSaving(false);
    }
  }

  const optionsError = errors.options ?? errors.correctOptionLabel;
  // Errors without a dedicated field (for example "type" or an option label) are listed in the banner.
  const shownKeys = new Set(["position", "audioUrl", "prompt", "passage", "options", "correctOptionLabel", "explanation"]);
  const otherErrors = Object.entries(errors).filter(([key]) => !shownKeys.has(key) && !/^options\[\d+\]\.text$/.test(key));

  return (
    <form ref={formRef} className="panel form question-form" onSubmit={submit} noValidate aria-busy={saving}>
      <h3>{question ? `Edit question ${question.position}` : "New question"}</h3>
      {message && <StatusBanner kind="error">{message}</StatusBanner>}
      {otherErrors.length > 0 && (
        <StatusBanner kind="error">
          <ul className="error-list">
            {otherErrors.map(([key, text]) => (
              <li key={key}>
                {key}: {text}
              </li>
            ))}
          </ul>
        </StatusBanner>
      )}
      <fieldset disabled={saving}>
        <div className="grid-2">
          <Field id={`${prefix}-position`} label="Position" error={errors.position}>
            <input
              {...describedBy(`${prefix}-position`, errors.position)}
              type="number"
              min={1}
              value={values.position}
              onChange={(e) => set("position", e.target.value)}
            />
          </Field>
          <Field
            id={`${prefix}-audio`}
            label={listening ? "Audio URL (required for Listening)" : "Audio URL (optional)"}
            error={errors.audioUrl}
            hint="An approved HTTPS origin or a /media/fixtures/… path"
          >
            <input
              {...describedBy(`${prefix}-audio`, errors.audioUrl, "hint")}
              value={values.audioUrl}
              maxLength={2048}
              placeholder="/media/fixtures/part2-q1.wav"
              onChange={(e) => set("audioUrl", e.target.value)}
            />
          </Field>
        </div>
        {values.audioUrl.trim().startsWith("/media/fixtures/") && (
          <audio className="audio-preview" controls preload="none" src={values.audioUrl.trim()}>
            Your browser cannot play this audio.
          </audio>
        )}
        <Field id={`${prefix}-prompt`} label="Prompt" error={errors.prompt}>
          <textarea
            {...describedBy(`${prefix}-prompt`, errors.prompt)}
            value={values.prompt}
            rows={2}
            maxLength={20000}
            onChange={(e) => set("prompt", e.target.value)}
          />
        </Field>
        {!listening && (
          <Field id={`${prefix}-passage`} label="Passage (optional)" error={errors.passage}>
            <textarea
              {...describedBy(`${prefix}-passage`, errors.passage)}
              value={values.passage}
              rows={4}
              maxLength={20000}
              onChange={(e) => set("passage", e.target.value)}
            />
          </Field>
        )}

        <fieldset className="options" aria-describedby={optionsError ? `${prefix}-options-error` : undefined}>
          <legend>
            Options — select the correct answer
            {toeicPart !== undefined &&
              (toeicPart === 2 ? " (Part 2 requires 3 options A–C)" : ` (Part ${toeicPart} requires 4 options A–D)`)}
          </legend>
          {values.options.map((option, index) => {
            const textKey = `options[${index}].text`;
            const id = `${prefix}-option-${option.label}`;
            return (
              <div className={`option-row${errors[textKey] ? " field-invalid" : ""}`} key={option.label}>
                <input
                  type="radio"
                  name={`${prefix}-correct`}
                  id={`${id}-correct`}
                  checked={values.correctOptionLabel === option.label}
                  onChange={() => set("correctOptionLabel", option.label)}
                  aria-label={`Option ${option.label} is correct`}
                  aria-invalid={index === 0 && optionsError ? true : undefined}
                />
                <label className="option-label" htmlFor={id}>
                  {option.label}
                </label>
                <input
                  {...describedBy(id, errors[textKey])}
                  value={option.text}
                  maxLength={2000}
                  onChange={(e) => setOptionText(index, e.target.value)}
                />
                {errors[textKey] && (
                  <p className="field-error" id={`${id}-error`}>
                    {errors[textKey]}
                  </p>
                )}
              </div>
            );
          })}
          {optionsError && (
            <p className="field-error" id={`${prefix}-options-error`}>
              {optionsError}
            </p>
          )}
          <div className="actions actions-inline">
            <button type="button" className="btn btn-small" onClick={addOption} disabled={values.options.length >= 4}>
              Add option D
            </button>
            <button type="button" className="btn btn-small" onClick={removeLastOption} disabled={values.options.length <= 3}>
              Remove option D
            </button>
          </div>
        </fieldset>

        <Field id={`${prefix}-explanation`} label="Explanation (shown to learners after they submit)" error={errors.explanation}>
          <textarea
            {...describedBy(`${prefix}-explanation`, errors.explanation)}
            value={values.explanation}
            rows={3}
            maxLength={10000}
            onChange={(e) => set("explanation", e.target.value)}
          />
        </Field>
      </fieldset>
      <div className="actions">
        <button type="submit" className="btn btn-primary" disabled={saving}>
          {saving ? "Saving…" : "Save question"}
        </button>
        <button type="button" className="btn" onClick={onCancel} disabled={saving}>
          Cancel
        </button>
      </div>
    </form>
  );
}
