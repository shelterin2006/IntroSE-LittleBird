import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner, type BannerKind } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { AdminLessonTutorialDialog } from "./AdminLessonTutorialDialog";
import { archiveLesson, deleteLesson, deleteQuestion, getLesson, listLessonTeachings } from "./content-api";
import { DraftPublicationPanel } from "./DraftPublicationPanel";
import { LessonForm } from "./lesson-form";
import { QuestionForm } from "./question-form";
import { ReadOnlyTeachingsPanel } from "./ReadOnlyTeachingsPanel";
import { SkillBadge, StatusBadge } from "./status-badge";
import type { AuthoringQuestion, LessonDetail, Teaching } from "./types";

type LoadState = { status: "loading" } | { status: "error"; message: string; notFound: boolean } | { status: "ready"; lesson: LessonDetail };

const FIELD_NAMES: Record<string, string> = {
  options: "Options",
  correctOptionLabel: "Correct answer",
  correctOptionId: "Correct answer",
  explanation: "Explanation",
  audioUrl: "Audio",
  skill: "Skill",
  questions: "Questions",
  resources: "Resources",
  prompt: "Prompt",
  blankRef: "Blank mapping",
  speakerCount: "Speaker count",
};

function formatPublishFieldKey(key: string): string {
  const groupQuestion = /^groups\[(\d+)\]\.questions\[(\d+)\](?:\.(.+))?$/.exec(key);
  if (groupQuestion) {
    const gNum = Number(groupQuestion[1]) + 1;
    const qNum = Number(groupQuestion[2]) + 1;
    const tail = groupQuestion[3];
    return tail ? `Group ${gNum} · Question ${qNum} · ${FIELD_NAMES[tail] ?? tail}` : `Group ${gNum} · Question ${qNum}`;
  }
  const groupField = /^groups\[(\d+)\]\.(.+)$/.exec(key);
  if (groupField) {
    const gNum = Number(groupField[1]) + 1;
    const tail = groupField[2] ?? "";
    return `Group ${gNum} · ${FIELD_NAMES[tail] ?? tail}`;
  }
  return FIELD_NAMES[key] ?? key;
}

interface PublishErrors {
  lesson: string[];
  /** Field errors per question id, keyed like the question form fields. */
  byQuestion: Map<string, Record<string, string>>;
}

const NO_PUBLISH_ERRORS: PublishErrors = { lesson: [], byQuestion: new Map() };

/**
 * Maps publication errors ("questions[i].field", indexed in position order) onto the question ids of
 * the lesson snapshot that was published, so later list changes cannot shift them onto other cards.
 */
function mapPublishErrors(fields: Record<string, string>, questions: AuthoringQuestion[]): PublishErrors {
  const lesson: string[] = [];
  const byQuestion = new Map<string, Record<string, string>>();
  for (const [key, message] of Object.entries(fields)) {
    const match = /^questions\[(\d+)\]\.(\w+)$/.exec(key);
    const question = match ? questions[Number(match[1])] : undefined;
    if (match && question) {
      const field = match[2] ?? "";
      byQuestion.set(question.id, { ...byQuestion.get(question.id), [field]: message });
    } else {
      lesson.push(`${formatPublishFieldKey(key)}: ${message}`);
    }
  }
  return { lesson, byQuestion };
}

/** Remounts the editor per lesson id so state never leaks between lessons. */
export function LessonEditorRoute() {
  const { id = "" } = useParams();
  return <LessonEditorPage key={id} id={id} />;
}

type EditorStep = "details" | "questions" | "teaching-media" | "groups-publish";

function LessonEditorPage({ id }: { id: string }) {
  const { lang } = useContentLanguage();
  const navigate = useNavigate();
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [teachings, setTeachings] = useState<Teaching[]>([]);
  const [teachingsError, setTeachingsError] = useState<string | null>(null);
  const [editing, setEditing] = useState<string | null>(null);
  const [activeStep, setActiveStep] = useState<EditorStep>("details");
  const [tutorialOpen, setTutorialOpen] = useState(false);
  const [publishErrors, setPublishErrors] = useState<PublishErrors>(NO_PUBLISH_ERRORS);
  const [notice, setNotice] = useState<{ kind: BannerKind; text: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const [lessonDirty, setLessonDirty] = useState(false);
  const requestSeq = useRef(0);
  const loadedOnce = useRef(false);
  const noticeRef = useRef<HTMLDivElement>(null);

  /** Loads the lesson. After the first success, a failed reload keeps the page and reports a notice. */
  const load = useCallback(async () => {
    const seq = ++requestSeq.current;
    try {
      const result = await getLesson(id);
      if (seq !== requestSeq.current) return;
      loadedOnce.current = true;
      setState({ status: "ready", lesson: result.data });
      if (result.data.status !== "draft") {
        try {
          const teachingResult = await listLessonTeachings(id);
          if (seq !== requestSeq.current) return;
          setTeachings(teachingResult.data);
          setTeachingsError(null);
        } catch (teachingErr) {
          if (seq !== requestSeq.current) return;
          setTeachings([]);
          setTeachingsError(describeError(teachingErr));
        }
      } else {
        setTeachings([]);
        setTeachingsError(null);
      }
      const ids = new Set(result.data.questions.map((q) => q.id));
      setEditing((current) => (current && current !== "new" && !ids.has(current) ? null : current));
    } catch (err) {
      if (seq !== requestSeq.current) return;
      if (loadedOnce.current) {
        setNotice({ kind: "error", text: `Could not refresh the lesson. ${describeError(err)}` });
      } else {
        setState({ status: "error", message: describeError(err), notFound: err instanceof ApiError && err.status === 404 });
      }
    }
  }, [id]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (notice?.kind === "error" || notice?.kind === "warning") noticeRef.current?.focus();
  }, [notice]);

  async function run(action: () => Promise<unknown>, success: string, onError?: (err: unknown) => void) {
    setBusy(true);
    setNotice(null);
    try {
      await action();
      setNotice({ kind: "success", text: success });
      await load();
    } catch (err) {
      onError?.(err);
      setNotice({ kind: "error", text: describeError(err) });
    } finally {
      setBusy(false);
    }
  }

  if (state.status === "loading") return <WorldLoadingScreen label="Loading lesson…" />;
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
    setPublishErrors(NO_PUBLISH_ERRORS);
    await run(() => deleteQuestion(question.id, lesson.draftRevision), "Question deleted.");
  }

  async function onQuestionSaved() {
    setEditing(null);
    setPublishErrors(NO_PUBLISH_ERRORS);
    setNotice({ kind: "success", text: "Question saved." });
    await load();
  }

  const isVi = lang === "vi";
  const steps: { id: EditorStep; num: number; label: string }[] = isDraft
    ? [
        { id: "details", num: 1, label: isVi ? "Thông tin bài học" : "Lesson info" },
        { id: "questions", num: 2, label: isVi ? `Câu hỏi (${lesson.questions.length})` : `Questions (${lesson.questions.length})` },
        { id: "teaching-media", num: 3, label: isVi ? "Bài giảng & Media" : "Teaching & media" },
        { id: "groups-publish", num: 4, label: isVi ? "Nhóm & Xuất bản" : "Groups & publish" },
      ]
    : [
        { id: "details", num: 1, label: isVi ? "Thông tin bài học" : "Lesson info" },
        { id: "questions", num: 2, label: isVi ? `Câu hỏi (${lesson.questions.length})` : `Questions (${lesson.questions.length})` },
        { id: "teaching-media", num: 3, label: isVi ? `Bài giảng (${teachings.length})` : `Teachings (${teachings.length})` },
      ];
  const currentStepIdx = Math.max(0, steps.findIndex((s) => s.id === activeStep));
  const resolvedStep = steps[currentStepIdx]?.id ?? "details";
  const prevStep = currentStepIdx > 0 ? steps[currentStepIdx - 1] : undefined;
  const nextStep = currentStepIdx < steps.length - 1 ? steps[currentStepIdx + 1] : undefined;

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
          <button type="button" className="btn" onClick={() => setTutorialOpen(true)}>
            {isVi ? "Hướng dẫn tạo bài" : "Authoring guide"}
          </button>
          {isDraft && (
            <>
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
      {isDraft && lessonDirty && (
        <p className="field-hint" id="publish-blocked">
          Save or undo the lesson detail changes before publishing.
        </p>
      )}

      <div ref={noticeRef} tabIndex={-1}>
        {notice && <StatusBanner kind={notice.kind}>{notice.text}</StatusBanner>}
        {publishErrors.lesson.length > 0 && (
          <StatusBanner kind="warning">
            <ul className="error-list">
              {publishErrors.lesson.map((m) => (
                <li key={m}>{m}</li>
              ))}
            </ul>
          </StatusBanner>
        )}
      </div>
      {!isDraft && (
        <StatusBanner kind="info">
          {lesson.status === "published"
            ? "Published content cannot be edited. Create a new draft to replace it."
            : "This lesson is archived. Learners cannot start it; existing attempts keep their original content."}
        </StatusBanner>
      )}

      <nav className="authoring-steps" role="tablist" aria-label={isVi ? "Các bước tạo bài học" : "Lesson authoring steps"}>
        {steps.map((step) => {
          const isActive = step.id === resolvedStep;
          return (
            <button
              key={step.id}
              type="button"
              role="tab"
              aria-selected={isActive}
              className={`authoring-step-tab${isActive ? " is-active" : ""}`}
              onClick={() => setActiveStep(step.id)}
            >
              <span className="authoring-step-num">{step.num}</span>
              <span>{step.label}</span>
            </button>
          );
        })}
      </nav>

      <div className={`authoring-step-panel${resolvedStep === "details" ? "" : " authoring-step-hidden"}`}>
        <LessonForm
          lesson={lesson}
          readOnly={!isDraft}
          onDirtyChange={setLessonDirty}
          onSaved={() => {
            setPublishErrors(NO_PUBLISH_ERRORS);
            void load();
          }}
        />
      </div>

      <div className={`authoring-step-panel${resolvedStep === "questions" ? "" : " authoring-step-hidden"}`}>
        <div className="page-header">
          <h2>Questions ({lesson.questions.length})</h2>
          {isDraft && editing === null && (
            <button type="button" className="btn btn-primary" onClick={() => setEditing("new")} disabled={busy}>
              Add question
            </button>
          )}
        </div>

        {editing === "new" && (
          <QuestionForm
            lessonId={lesson.id}
            baseRevision={lesson.draftRevision}
            skill={lesson.skill}
            toeicPart={lesson.toeicPart}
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
          {lesson.questions.map((question) => {
            const problems = publishErrors.byQuestion.get(question.id);
            if (editing === question.id) {
              return (
                <li key={question.id}>
                  <QuestionForm
                    lessonId={lesson.id}
                    baseRevision={lesson.draftRevision}
                    skill={lesson.skill}
                    toeicPart={lesson.toeicPart}
                    question={question}
                    defaultPosition={question.position}
                    initialErrors={problems}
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
                      <button type="button" className="btn btn-small" onClick={() => setEditing(question.id)} disabled={busy}>
                        Edit
                      </button>
                      <button type="button" className="btn btn-small btn-danger" onClick={() => void onDeleteQuestion(question)} disabled={busy}>
                        Delete
                      </button>
                    </span>
                  )}
                </div>
                {problems && (
                  <ul className="error-list">
                    {Object.entries(problems).map(([field, message]) => (
                      <li key={field}>
                        {FIELD_NAMES[field] ?? field}: {message}
                      </li>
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
      </div>

      {lesson.status === "draft" ? (
        <div
          className={`authoring-step-panel${
            resolvedStep === "teaching-media" || resolvedStep === "groups-publish" ? "" : " authoring-step-hidden"
          }`}
        >
          <DraftPublicationPanel
            key={lesson.draftRevision}
            id={lesson.id}
            questions={lesson.questions}
            activeSection={resolvedStep === "groups-publish" ? "groups-publish" : "teaching-media"}
            onDraftSaved={async (message) => {
              setPublishErrors(NO_PUBLISH_ERRORS);
              if (message) setNotice({ kind: "success", text: message });
              await load();
            }}
            onPublished={async () => {
              setPublishErrors(NO_PUBLISH_ERRORS);
              setNotice({ kind: "success", text: "Lesson published." });
              await load();
            }}
            onPublishError={(failure) => {
              if (failure instanceof ApiError && failure.code === "PUBLICATION_INVALID") {
                setPublishErrors(mapPublishErrors(failure.fields, lesson.questions));
              }
            }}
            disabled={busy || lessonDirty || editing !== null}
          />
        </div>
      ) : (
        <div className={`authoring-step-panel${resolvedStep === "teaching-media" ? "" : " authoring-step-hidden"}`}>
          <ReadOnlyTeachingsPanel status={lesson.status} teachings={teachings} error={teachingsError} />
        </div>
      )}

      <div className="authoring-step-nav">
        {prevStep ? (
          <button type="button" className="btn" onClick={() => setActiveStep(prevStep.id)}>
            ← {prevStep.num}. {prevStep.label}
          </button>
        ) : (
          <span />
        )}
        {nextStep && (
          <button type="button" className="btn btn-primary" onClick={() => setActiveStep(nextStep.id)}>
            {nextStep.num}. {nextStep.label} →
          </button>
        )}
      </div>

      <AdminLessonTutorialDialog open={tutorialOpen} onClose={() => setTutorialOpen(false)} />
    </section>
  );
}
