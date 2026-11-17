import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner, type BannerKind } from "../../shared/status-banner";
import { archiveLesson, deleteLesson, deleteQuestion, getLesson, publishLesson } from "./content-api";
import { LessonForm } from "./lesson-form";
import { QuestionForm } from "./question-form";
import { SkillBadge, StatusBadge } from "./status-badge";
import type { AuthoringQuestion, LessonDetail } from "./types";

type LoadState = { status: "loading" } | { status: "error"; message: string; notFound: boolean } | { status: "ready"; lesson: LessonDetail };

const FIELD_NAMES: Record<string, string> = {
  options: "Options",
  correctOptionLabel: "Correct answer",
  explanation: "Explanation",
  audioUrl: "Audio",
  skill: "Skill",
  questions: "Questions",
};

/** Splits publication errors into lesson-level messages and per-question messages (by index). */
function splitPublishErrors(fields: Record<string, string>) {
  const lesson: string[] = [];
  const byQuestion = new Map<number, string[]>();
  for (const [key, message] of Object.entries(fields)) {
    const match = /^questions\[(\d+)\]\.(\w+)$/.exec(key);
    if (match) {
      const index = Number(match[1]);
      const list = byQuestion.get(index) ?? [];
      list.push(`${FIELD_NAMES[match[2] ?? ""] ?? match[2]}: ${message}`);
      byQuestion.set(index, list);
    } else {
      lesson.push(`${FIELD_NAMES[key] ?? key}: ${message}`);
    }
  }
  return { lesson, byQuestion };
}

export function LessonEditorPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [editing, setEditing] = useState<string | null>(null);
  const [publishErrors, setPublishErrors] = useState<Record<string, string>>({});
  const [notice, setNotice] = useState<{ kind: BannerKind; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      const result = await getLesson(id);
      setState({ status: "ready", lesson: result.data });
    } catch (err) {
      setState({ status: "error", message: describeError(err), notFound: err instanceof ApiError && err.status === 404 });
    }
  }, [id]);

  useEffect(() => {
    setState({ status: "loading" });
    void load();
  }, [load]);

  async function run(action: () => Promise<unknown>, success: string) {
    setBusy(true);
    setNotice(null);
    try {
      await action();
      setNotice({ kind: "success", text: success });
      await load();
      return true;
    } catch (err) {
      if (err instanceof ApiError && err.code === "PUBLICATION_INVALID") setPublishErrors(err.fields);
      setNotice({ kind: "error", text: describeError(err) });
      return false;
    } finally {
      setBusy(false);
    }
  }

  if (state.status === "loading") return <StatusBanner kind="info">Loading lesson…</StatusBanner>;
  if (state.status === "error") {
    return (
      <section>
        <p>
          <Link to="/admin/lessons">← All lessons</Link>
        </p>
        <StatusBanner kind="error">{state.notFound ? "This lesson does not exist or was deleted." : state.message}</StatusBanner>
        {!state.notFound && (
          <button type="button" className="btn" onClick={() => void load()}>
            Try again
          </button>
        )}
      </section>
    );
  }

  const lesson = state.lesson;
  const isDraft = lesson.status === "draft";
  const nextPosition = lesson.questions.reduce((max, q) => Math.max(max, q.position), 0) + 1;
  const errors = splitPublishErrors(publishErrors);

  async function onPublish() {
    if (!window.confirm(`Publish "${lesson.title}"? Published content can no longer be edited.`)) return;
    setPublishErrors({});
    await run(() => publishLesson(lesson.id), "Lesson published. Learners can now discover it.");
  }

  async function onArchive() {
    if (!window.confirm(`Archive "${lesson.title}"? Learners cannot start it anymore; existing attempts keep working.`)) return;
    await run(() => archiveLesson(lesson.id), "Lesson archived.");
  }

  async function onDeleteLesson() {
    if (!window.confirm(`Delete the draft "${lesson.title}" and all its questions? This cannot be undone.`)) return;
    setBusy(true);
    try {
      await deleteLesson(lesson.id);
      navigate("/admin/lessons", { replace: true });
    } catch (err) {
      setNotice({ kind: "error", text: describeError(err) });
      setBusy(false);
    }
  }

  async function onDeleteQuestion(question: AuthoringQuestion) {
    if (!window.confirm(`Delete question ${question.position}?`)) return;
    await run(() => deleteQuestion(question.id), "Question deleted.");
  }

  async function onQuestionSaved() {
    setEditing(null);
    setPublishErrors({});
    setNotice({ kind: "success", text: "Question saved." });
    await load();
  }

  return (
    <section aria-labelledby="lesson-heading">
      <p>
        <Link to="/admin/lessons">← All lessons</Link>
      </p>
      <div className="page-header">
        <div>
          <h1 id="lesson-heading">{lesson.title}</h1>
          <p className="muted">
            <StatusBadge status={lesson.status} /> <SkillBadge skill={lesson.skill} /> Part {lesson.toeicPart} · v{lesson.version} ·{" "}
            <span className="mono">{lesson.slug}</span>
          </p>
        </div>
        <div className="actions">
          {isDraft && (
            <>
              <button type="button" className="btn btn-primary" onClick={() => void onPublish()} disabled={busy || editing !== null}>
                Publish
              </button>
              <button type="button" className="btn btn-danger" onClick={() => void onDeleteLesson()} disabled={busy}>
                Delete draft
              </button>
            </>
          )}
          {lesson.status === "published" && (
            <button type="button" className="btn" onClick={() => void onArchive()} disabled={busy}>
              Archive
            </button>
          )}
        </div>
      </div>

      {notice && <StatusBanner kind={notice.kind}>{notice.text}</StatusBanner>}
      {errors.lesson.length > 0 && (
        <StatusBanner kind="warning">
          <ul className="error-list">
            {errors.lesson.map((m) => (
              <li key={m}>{m}</li>
            ))}
          </ul>
        </StatusBanner>
      )}
      {!isDraft && (
        <StatusBanner kind="info">
          {lesson.status === "published"
            ? "Published content cannot be edited. Create a new draft to replace it."
            : "This lesson is archived. Learners cannot start it; existing attempts keep their original content."}
        </StatusBanner>
      )}

      <LessonForm
        key={lesson.updatedAt}
        lesson={lesson}
        readOnly={!isDraft}
        onSaved={() => {
          setPublishErrors({});
          void load();
        }}
      />

      <div className="page-header">
        <h2>Questions ({lesson.questions.length})</h2>
        {isDraft && editing === null && (
          <button type="button" className="btn btn-primary" onClick={() => setEditing("new")}>
            Add question
          </button>
        )}
      </div>

      {editing === "new" && (
        <QuestionForm
          lessonId={lesson.id}
          skill={lesson.skill}
          defaultPosition={nextPosition}
          onSaved={() => void onQuestionSaved()}
          onCancel={() => setEditing(null)}
        />
      )}

      {lesson.questions.length === 0 && editing !== "new" && (
        <div className="empty panel">
          <p>No questions yet. A lesson needs at least one question before it can be published.</p>
        </div>
      )}

      <ol className="question-list">
        {lesson.questions.map((question, index) => {
          const problems = errors.byQuestion.get(index);
          if (editing === question.id) {
            return (
              <li key={question.id}>
                <QuestionForm
                  lessonId={lesson.id}
                  skill={lesson.skill}
                  question={question}
                  defaultPosition={question.position}
                  onSaved={() => void onQuestionSaved()}
                  onCancel={() => setEditing(null)}
                />
              </li>
            );
          }
          return (
            <li key={question.id} className={`panel question-card${problems ? " question-invalid" : ""}`}>
              <div className="question-head">
                <strong>Question {question.position}</strong>
                {isDraft && editing === null && (
                  <span className="actions actions-inline">
                    <button type="button" className="btn btn-small" onClick={() => setEditing(question.id)}>
                      Edit
                    </button>
                    <button type="button" className="btn btn-small btn-danger" onClick={() => void onDeleteQuestion(question)} disabled={busy}>
                      Delete
                    </button>
                  </span>
                )}
              </div>
              {problems && (
                <ul className="error-list" role="alert">
                  {problems.map((m) => (
                    <li key={m}>{m}</li>
                  ))}
                </ul>
              )}
              {question.audioUrl && (
                <audio className="audio-preview" controls preload="none" src={question.audioUrl}>
                  Your browser cannot play this audio.
                </audio>
              )}
              <p className="prompt">{question.prompt}</p>
              {question.passage && <p className="passage">{question.passage}</p>}
              <ul className="option-list">
                {question.options.map((option) => (
                  <li key={option.id} className={option.id === question.correctOptionId ? "correct" : undefined}>
                    <span className="option-label">{option.label}</span> {option.text}
                    {option.id === question.correctOptionId && <span className="badge badge-correct">Correct</span>}
                  </li>
                ))}
              </ul>
              <p className="muted">
                <strong>Explanation:</strong> {question.explanation}
              </p>
            </li>
          );
        })}
      </ol>
    </section>
  );
}
