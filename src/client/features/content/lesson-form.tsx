import { useEffect, useRef, useState, type FormEvent } from "react";
import { ApiError, describeError } from "../../shared/api";
import { describedBy, Field, useFocusFirstError } from "../../shared/field";
import { StatusBanner } from "../../shared/status-banner";
import { createLesson, updateLesson } from "./content-api";
import { expectedSkill, type Lesson, type LessonWrite, type Skill } from "./types";

interface Props {
  /** Present when editing an existing lesson. */
  lesson?: Lesson;
  readOnly?: boolean;
  onSaved: (lesson: Lesson) => void;
  onCancel?: () => void;
  /** Reports whether the form holds changes that are not saved yet. */
  onDirtyChange?: (dirty: boolean) => void;
}

const EMPTY: LessonWrite = { slug: "", title: "", description: "", toeicPart: 5, skill: "reading" };

function toWrite(lesson: Lesson | undefined): LessonWrite {
  return lesson
    ? { slug: lesson.slug, title: lesson.title, description: lesson.description, toeicPart: lesson.toeicPart, skill: lesson.skill }
    : EMPTY;
}

function sameValues(a: LessonWrite, b: LessonWrite) {
  return a.slug === b.slug && a.title === b.title && a.description === b.description && a.toeicPart === b.toeicPart && a.skill === b.skill;
}

export function LessonForm({ lesson, readOnly = false, onSaved, onCancel, onDirtyChange }: Props) {
  const [values, setValues] = useState<LessonWrite>(() => toWrite(lesson));
  const saved = toWrite(lesson);
  const dirty = !readOnly && !sameValues(values, saved);
  useEffect(() => {
    onDirtyChange?.(dirty);
  }, [dirty, onDirtyChange]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [message, setMessage] = useState<{ kind: "error" | "success"; text: string } | null>(null);
  const [saving, setSaving] = useState(false);
  const formRef = useRef<HTMLFormElement>(null);
  useFocusFirstError(formRef, errors);

  const set = <K extends keyof LessonWrite>(key: K, value: LessonWrite[K]) => setValues((v) => ({ ...v, [key]: value }));
  const prefix = lesson ? `lesson-${lesson.id}` : "new-lesson";
  const mismatch = values.skill !== expectedSkill(values.toeicPart);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (readOnly || saving) return;
    setSaving(true);
    setMessage(null);
    try {
      const result = lesson ? await updateLesson(lesson.id, values) : await createLesson(values);
      setValues(toWrite(result.data));
      setErrors({});
      setMessage({ kind: "success", text: lesson ? "Lesson details saved." : "Draft lesson created." });
      onSaved(result.data);
    } catch (err) {
      // Keep every typed value so the administrator can correct and retry.
      setErrors(err instanceof ApiError ? err.fields : {});
      setMessage({ kind: "error", text: describeError(err) });
    } finally {
      setSaving(false);
    }
  }

  return (
    <form ref={formRef} className="panel form" onSubmit={submit} noValidate aria-busy={saving}>
      <h2>{lesson ? "Lesson details" : "New draft lesson"}</h2>
      {message && <StatusBanner kind={message.kind}>{message.text}</StatusBanner>}
      <fieldset disabled={readOnly || saving}>
        <div className="grid-2">
          <Field id={`${prefix}-title`} label="Title" error={errors.title}>
            <input
              {...describedBy(`${prefix}-title`, errors.title)}
              value={values.title}
              maxLength={200}
              onChange={(e) => set("title", e.target.value)}
              required
            />
          </Field>
          <Field
            id={`${prefix}-slug`}
            label="Slug"
            error={errors.slug}
            hint="Lowercase letters, digits and hyphens, e.g. reading-part5-basics"
          >
            <input
              {...describedBy(`${prefix}-slug`, errors.slug, "hint")}
              value={values.slug}
              maxLength={100}
              onChange={(e) => set("slug", e.target.value)}
              required
            />
          </Field>
          <Field id={`${prefix}-part`} label="TOEIC part" error={errors.toeicPart}>
            <select
              {...describedBy(`${prefix}-part`, errors.toeicPart)}
              value={values.toeicPart}
              onChange={(e) => {
                const part = Number(e.target.value);
                setValues((v) => ({ ...v, toeicPart: part, skill: expectedSkill(part) }));
              }}
            >
              {[1, 2, 3, 4, 5, 6, 7].map((part) => (
                <option key={part} value={part}>
                  Part {part} ({part <= 4 ? "Listening" : "Reading"})
                </option>
              ))}
            </select>
          </Field>
          <Field
            id={`${prefix}-skill`}
            label="Skill"
            error={errors.skill}
            hint={mismatch ? "This skill does not match the part; publication will be rejected." : undefined}
          >
            <select
              {...describedBy(`${prefix}-skill`, errors.skill, mismatch ? "hint" : undefined)}
              value={values.skill}
              onChange={(e) => set("skill", e.target.value as Skill)}
            >
              <option value="listening">Listening</option>
              <option value="reading">Reading</option>
            </select>
          </Field>
        </div>
        <Field id={`${prefix}-description`} label="Description (optional)" error={errors.description}>
          <textarea
            {...describedBy(`${prefix}-description`, errors.description)}
            value={values.description}
            maxLength={4000}
            rows={3}
            onChange={(e) => set("description", e.target.value)}
          />
        </Field>
      </fieldset>
      {!readOnly && (
        <div className="actions">
          <button type="submit" className="btn btn-primary" disabled={saving}>
            {saving ? "Saving…" : lesson ? "Save details" : "Create draft"}
          </button>
          {onCancel && (
            <button type="button" className="btn" onClick={onCancel} disabled={saving}>
              Cancel
            </button>
          )}
        </div>
      )}
    </form>
  );
}
