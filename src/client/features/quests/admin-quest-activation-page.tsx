import { useEffect, useRef, useState, type FormEvent } from "react";
import { ApiError } from "../../shared/api";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { readQuestActivation, updateQuestActivation, type QuestActivationEditor } from "./quest-activation-api";
import { useQuestRequestScope } from "./use-quest-request-scope";

const copy = {
  en: {
    title: "Quest activation",
    loading: "Loading quest activation…",
    loadFailed: "Could not load the quest rule.",
    setup: "The quest catalog needs to be configured before you can edit its activation rule.",
    missing: "The current prerequisite is unavailable. Choose a published lesson with graded questions.",
    quest: "Quest",
    lesson: "Prerequisite lesson",
    choose: "Choose a lesson",
    minimum: "Minimum correct answers (%)",
    hint: "Learners unlock this quest automatically once a submitted result meets this score. Existing assignments stay active.",
    noLessons: "Publish a lesson with graded questions to make it available here.",
    reload: "Reload rule",
    save: "Save rule",
    saving: "Saving…",
    saved: "Quest rule saved.",
    conflict: "The rule changed while you were editing. Reload it before saving.",
    invalidLesson: "This lesson is no longer available. Reload the rule to see the current choices.",
    saveFailed: "Could not save the quest rule. Try again.",
  },
  vi: {
    title: "Điều kiện mở Quest",
    loading: "Đang tải điều kiện mở Quest…",
    loadFailed: "Không tải được điều kiện mở Quest.",
    setup: "Cần thiết lập Quest ban đầu trước khi chỉnh điều kiện mở.",
    missing: "Bài tiên quyết hiện tại đã ngừng khả dụng. Hãy chọn bài đã xuất bản có câu hỏi chấm điểm.",
    quest: "Quest",
    lesson: "Bài tiên quyết",
    choose: "Chọn bài học",
    minimum: "Tỷ lệ trả lời đúng tối thiểu (%)",
    hint: "Quest tự mở khi học viên nộp bài và đạt ngưỡng này. Quest đã được cấp vẫn tiếp tục.",
    noLessons: "Hãy xuất bản một bài có câu hỏi chấm điểm để chọn tại đây.",
    reload: "Tải lại điều kiện",
    save: "Lưu điều kiện",
    saving: "Đang lưu…",
    saved: "Đã lưu điều kiện mở Quest.",
    conflict: "Điều kiện đã thay đổi trong lúc bạn chỉnh sửa. Hãy tải lại trước khi lưu.",
    invalidLesson: "Bài học này đã ngừng khả dụng. Hãy tải lại để xem các lựa chọn hiện tại.",
    saveFailed: "Không lưu được điều kiện mở Quest. Hãy thử lại.",
  },
};

type EditorState =
  | { status: "loading" | "error" }
  | { status: "ready"; editor: QuestActivationEditor };

export function AdminQuestActivationPage() {
  const { sessionGeneration } = useAuth();
  return <ActivationEditor key={sessionGeneration} />;
}

function ActivationEditor() {
  const { lang } = useContentLanguage();
  const labels = copy[lang];
  const { createScope } = useQuestRequestScope("admin-quest-activation");
  const [version, setVersion] = useState(0);
  const [state, setState] = useState<EditorState>({ status: "loading" });
  const [questId, setQuestId] = useState("");
  const [draft, setDraft] = useState<{ lessonId?: string; score?: string }>({});
  const [notice, setNotice] = useState<"saved" | "conflict" | "invalidLesson" | "saveFailed">();
  const [saving, setSaving] = useState(false);
  const savePending = useRef(false);

  useEffect(() => {
    const scope = createScope();
    void readQuestActivation(scope).then((editor) => {
      if (!scope.isCurrent()) return;
      setState({ status: "ready", editor });
    }).catch(() => {
      if (scope.isCurrent()) setState({ status: "error" });
    });
  }, [createScope, version]);

  function reload() {
    setState({ status: "loading" });
    setNotice(undefined);
    setDraft({});
    setVersion((value) => value + 1);
  }

  const editor = state.status === "ready" ? state.editor : undefined;
  const selected = editor?.quests.find((quest) => quest.questId === questId) ?? editor?.quests[0];
  const lessons = editor?.lessons.filter((lesson) => !selected?.checkpointLessonIds.includes(lesson.id)) ?? [];
  const savedLesson = lessons.find((lesson) => lesson.id === selected?.rule.lessonId);
  const lessonId = draft.lessonId ?? savedLesson?.id ?? "";
  const score = draft.score ?? (selected ? String(selected.rule.minimumCorrectPercent) : "");

  function selectQuest(next: string) {
    setNotice(undefined);
    setDraft({});
    setQuestId(next);
  }

  const scoreValue = Number(score);
  const valid = lessonId !== "" && score !== "" && Number.isInteger(scoreValue) && scoreValue >= 0 && scoreValue <= 100;
  const requiresReload = notice === "conflict" || notice === "invalidLesson";

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!editor || !selected || !valid || savePending.current || requiresReload) return;
    const scope = createScope();
    if (!scope.isCurrent()) return;
    savePending.current = true;
    setSaving(true);
    setNotice(undefined);
    try {
      const rule = await updateQuestActivation(selected.questId, { lessonId, minimumCorrectPercent: scoreValue }, selected.rule, scope);
      if (!scope.isCurrent()) return;
      setState({ status: "ready", editor: { ...editor, quests: editor.quests.map((quest) =>
        quest.questId === selected.questId ? { ...quest, rule } : quest) } });
      setDraft({});
      setNotice("saved");
    } catch (error) {
      if (!scope.isCurrent()) return;
      setNotice(error instanceof ApiError && error.code === "QUEST_ACTIVATION_CHANGED" ? "conflict"
        : error instanceof ApiError && error.code === "INVALID_QUEST_LESSON" ? "invalidLesson" : "saveFailed");
    } finally {
      savePending.current = false;
      if (scope.isCurrent()) setSaving(false);
    }
  }

  return (
    <section className="admin-page" aria-labelledby="quest-activation-heading">
      <div className="admin-hero">
        <div>
          <h1 className="d d-lg" id="quest-activation-heading">{labels.title}</h1>
        </div>
      </div>
      {state.status === "loading" && <WorldLoadingScreen label={labels.loading} />}
      {state.status === "error" && (
        <StatusBanner kind="error">
          <p>{labels.loadFailed}</p>
          <button className="btn btn-small" type="button" onClick={reload}>{labels.reload}</button>
        </StatusBanner>
      )}
      {state.status === "ready" && !selected && <StatusBanner kind="info">{labels.setup}</StatusBanner>}
      {selected && (
        <form className="panel" onSubmit={(event) => void save(event)}>
          <div className="field">
            <label htmlFor="quest-activation-sample">{labels.quest}</label>
            <select id="quest-activation-sample" value={selected.questId} disabled={saving}
              onChange={(event) => selectQuest(event.target.value)}>
              {editor?.quests.map((quest) => <option key={quest.questId} value={quest.questId}>{quest.questTitle}</option>)}
            </select>
          </div>
          <p id="quest-activation-hint">{labels.hint}</p>
          {lessons.length === 0 && <StatusBanner kind="warning">{labels.noLessons}</StatusBanner>}
          {lessons.length > 0 && !savedLesson && (
            <StatusBanner kind="warning">{labels.missing}</StatusBanner>
          )}
          <div className="field">
            <label htmlFor="quest-prerequisite-lesson">{labels.lesson}</label>
            <select id="quest-prerequisite-lesson" required disabled={saving} value={lessonId}
              onChange={(event) => { setDraft({ ...draft, lessonId: event.target.value }); if (notice === "saved") setNotice(undefined); }}>
              <option value="" disabled>{labels.choose}</option>
              {lessons.map((lesson) => (
                <option key={lesson.id} value={lesson.id}>{lesson.title} · Part {lesson.part} · {lesson.slug}</option>
              ))}
            </select>
          </div>
          <div className="field">
            <label htmlFor="quest-minimum-score">{labels.minimum}</label>
            <input id="quest-minimum-score" type="number" min="0" max="100" step="1" required disabled={saving} value={score}
              aria-describedby="quest-activation-hint"
              onChange={(event) => { setDraft({ ...draft, score: event.target.value }); if (notice === "saved") setNotice(undefined); }} />
          </div>
          <div className="actions">
            <button className="btn btn-primary" type="submit" disabled={!valid || saving || requiresReload}>
              {saving ? labels.saving : labels.save}
            </button>
            {requiresReload && <button className="btn" type="button" onClick={reload}>{labels.reload}</button>}
          </div>
          {notice && <StatusBanner kind={notice === "saved" ? "info" : "error"}>{labels[notice]}</StatusBanner>}
        </form>
      )}
    </section>
  );
}
