import { Link } from "react-router";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { ApiError } from "../../shared/api";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { changeQuestStatus, readQuestActivation, saveQuestDraft, updateQuestActivation,
  type QuestActivationEditor, type QuestDefinition } from "./quest-activation-api";
import { QuestDraftForm } from "./quest-draft-form";
import "./quest-admin.css";
import { useQuestRequestScope } from "./use-quest-request-scope";

const copy = {
  en: {
    title: "Manage quests",
    loading: "Loading quests…",
    loadFailed: "Could not load quests.",
    setup: "No quests have been created yet.",
    create: "New quest",
    cancel: "Cancel",
    status: { draft: "Draft", published: "Published", archived: "Archived" },
    checkpoints: "Checkpoints",
    openLesson: "Open lesson",
    pass: (score: number) => `Pass score: ${score}%`,
    replay: "Replay allowed",
    noReplay: "Replay disabled",
    part: "Part",
    version: "Version",
    badge: "Completion badge",
    archive: "Archive quest",
    confirmArchive: "Archive this quest? Learners who already have it can still complete it.",
    draftSaved: "Quest draft saved.",
    published: "Quest published.",
    archived: "Quest archived.",
    missing: "The current prerequisite is unavailable. Choose a published lesson with graded questions.",
    quest: "Quest",
    lesson: "Prerequisite lesson",
    choose: "Choose a lesson",
    minimum: "Minimum correct answers (%)",
    hint: "Learners unlock this quest automatically once a submitted result meets this score. Existing assignments stay active.",
    noLessons: "Publish a lesson with graded questions to make it available here.",
    reload: "Reload quests",
    save: "Save rule",
    saving: "Saving…",
    saved: "Quest rule saved.",
    conflict: "The quest changed while you were editing. Reload it before saving.",
    invalidLesson: "A lesson is no longer available. Reload quests to see the current choices.",
    saveFailed: "Could not save the quest. Try again.",
  },
  vi: {
    title: "Quản lý Quest",
    loading: "Đang tải điều kiện mở Quest…",
    loadFailed: "Không tải được điều kiện mở Quest.",
    setup: "Chưa có Quest nào.",
    create: "Tạo Quest",
    cancel: "Hủy",
    status: { draft: "Bản nháp", published: "Đã xuất bản", archived: "Đã lưu trữ" },
    checkpoints: "Các chặng",
    openLesson: "Mở bài học",
    pass: (score: number) => `Điểm đạt: ${score}%`,
    replay: "Cho phép chơi lại",
    noReplay: "Không cho làm lại sau khi qua chặng",
    part: "Part",
    version: "Phiên bản",
    badge: "Huy hiệu hoàn thành",
    archive: "Lưu trữ Quest",
    confirmArchive: "Lưu trữ Quest này? Học viên đã nhận vẫn có thể hoàn thành.",
    draftSaved: "Đã lưu bản nháp Quest.",
    published: "Đã xuất bản Quest.",
    archived: "Đã lưu trữ Quest.",
    missing: "Bài tiên quyết hiện tại đã ngừng khả dụng. Hãy chọn bài đã xuất bản có câu hỏi chấm điểm.",
    quest: "Quest",
    lesson: "Bài tiên quyết",
    choose: "Chọn bài học",
    minimum: "Tỷ lệ trả lời đúng tối thiểu (%)",
    hint: "Quest tự mở khi học viên nộp bài và đạt ngưỡng này. Quest đã được cấp vẫn tiếp tục.",
    noLessons: "Hãy xuất bản một bài có câu hỏi chấm điểm để chọn tại đây.",
    reload: "Tải lại Quest",
    save: "Lưu điều kiện",
    saving: "Đang lưu…",
    saved: "Đã lưu điều kiện mở Quest.",
    conflict: "Điều kiện đã thay đổi trong lúc bạn chỉnh sửa. Hãy tải lại trước khi lưu.",
    invalidLesson: "Bài học này đã ngừng khả dụng. Hãy tải lại để xem các lựa chọn hiện tại.",
    saveFailed: "Không lưu được điều kiện mở Quest. Hãy thử lại.",
  },
};

type SuccessNotice = "saved" | "draftSaved" | "published" | "archived";
type Notice = SuccessNotice | "conflict" | "invalidLesson" | "saveFailed";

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
  const [notice, setNotice] = useState<Notice>();
  const [newQuestId, setNewQuestId] = useState("");
  const [confirmArchive, setConfirmArchive] = useState(false);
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

  function reload(nextNotice?: SuccessNotice) {
    setState({ status: "loading" });
    setNotice(nextNotice);
    setConfirmArchive(false);
    setDraft({});
    setVersion((value) => value + 1);
  }

  const editor = state.status === "ready" ? state.editor : undefined;
  const selected = newQuestId ? undefined : editor?.quests.find((quest) => quest.questId === questId) ?? editor?.quests[0];
  const lessons = editor?.lessons.filter((lesson) => !selected?.checkpointLessonIds.includes(lesson.id)) ?? [];
  const savedLesson = lessons.find((lesson) => lesson.id === selected?.rule?.lessonId);
  const lessonId = draft.lessonId ?? savedLesson?.id ?? "";
  const score = draft.score ?? (selected?.rule ? String(selected.rule.minimumCorrectPercent) : "");

  function selectQuest(next: string) {
    setNotice(undefined);
    setDraft({});
    setQuestId(next);
    setNewQuestId("");
    setConfirmArchive(false);
  }

  const scoreValue = Number(score);
  const valid = lessonId !== "" && score !== "" && Number.isInteger(scoreValue) && scoreValue >= 0 && scoreValue <= 100;
  const requiresReload = notice === "conflict" || notice === "invalidLesson";

  async function mutate(write: (scope: ReturnType<typeof createScope>) => Promise<void>) {
    if (savePending.current || requiresReload) return;
    const scope = createScope();
    if (!scope.isCurrent()) return;
    savePending.current = true;
    setSaving(true);
    setNotice(undefined);
    try {
      await write(scope);
    } catch (error) {
      if (!scope.isCurrent()) return;
      if (error instanceof ApiError && (error.status === 409 || error.status === 404)) {
        setNotice("conflict");
      } else {
        setNotice(error instanceof ApiError && error.code === "INVALID_QUEST_LESSON" ? "invalidLesson" : "saveFailed");
      }
    } finally {
      savePending.current = false;
      if (scope.isCurrent()) setSaving(false);
    }
  }

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!editor || !selected || !valid) return;
    void mutate(async (scope) => {
      const rule = await updateQuestActivation(selected, { lessonId, minimumCorrectPercent: scoreValue }, scope);
      if (!scope.isCurrent()) return;
      setState({ status: "ready", editor: { ...editor, quests: editor.quests.map((quest) =>
        quest.questId === selected.questId ? { ...quest, rule, version: quest.version + 1 } : quest) } });
      setDraft({});
      setNotice("saved");
    });
  }

  function saveDraft(definition: QuestDefinition) {
    const id = selected?.questId ?? newQuestId;
    void mutate(async (scope) => {
      await saveQuestDraft(id, definition, selected, scope);
      if (!scope.isCurrent()) return;
      selectQuest(id);
      reload("draftSaved");
    });
  }

  function changeStatus(action: "publish" | "archive") {
    if (!selected) return;
    void mutate(async (scope) => {
      await changeQuestStatus(selected, action, scope);
      if (!scope.isCurrent()) return;
      reload(action === "publish" ? "published" : "archived");
    });
  }

  const success = notice === "saved" || notice === "draftSaved" || notice === "published" || notice === "archived";

  return (
    <section className="admin-page" aria-labelledby="quest-activation-heading">
      <div className="admin-hero">
        <h1 className="d d-lg" id="quest-activation-heading">{labels.title}</h1>
        {editor && (newQuestId ? (
          <button className="btn" type="button" disabled={saving} onClick={() => selectQuest(questId)}>{labels.cancel}</button>
        ) : (
          <button className="btn btn-primary" type="button" disabled={saving}
            onClick={() => { selectQuest(questId); setNewQuestId(crypto.randomUUID()); }}>{labels.create}</button>
        ))}
      </div>
      {state.status === "loading" && <WorldLoadingScreen label={labels.loading} />}
      {state.status === "error" && (
        <StatusBanner kind="error">
          <p>{labels.loadFailed}</p>
          <button className="btn btn-small" type="button" onClick={() => reload()}>{labels.reload}</button>
        </StatusBanner>
      )}
      {editor && !newQuestId && (
        <div className="panel">
          {selected ? (
            <div className="field">
              <label htmlFor="quest-activation-sample">{labels.quest}</label>
              <select id="quest-activation-sample" value={selected.questId} disabled={saving}
                onChange={(event) => selectQuest(event.target.value)}>
                {editor.quests.map((quest) => (
                  <option key={quest.questId} value={quest.questId}>{quest.questTitle} · {labels.status[quest.status]}</option>
                ))}
              </select>
            </div>
          ) : <p>{labels.setup}</p>}
        </div>
      )}
      {notice && <StatusBanner kind={success ? "info" : "error"}>
        {labels[notice]}
        {requiresReload && <button className="btn btn-small" type="button" onClick={() => reload()}>{labels.reload}</button>}
      </StatusBanner>}
      {editor && (newQuestId || selected?.status === "draft") && (
        <QuestDraftForm key={selected?.questId ?? newQuestId} quest={selected} lessons={editor.lessons}
          busy={saving} blocked={requiresReload} onSave={saveDraft} onPublish={() => changeStatus("publish")} />
      )}
      {selected?.status === "published" && (
        <form className="panel" onSubmit={save}>
          <p id="quest-activation-hint">{labels.hint}</p>
          {lessons.length === 0 && <StatusBanner kind="warning">{labels.noLessons}</StatusBanner>}
          {lessons.length > 0 && selected.rule && !savedLesson && (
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
          </div>
        </form>
      )}
      {selected && selected.status !== "draft" && (
        <section className="panel" aria-labelledby="quest-checkpoints-heading">
          <h2 id="quest-checkpoints-heading">{labels.checkpoints}</h2>
          <ol className="quest-admin-checkpoints">{selected.checkpoints.map((checkpoint) => (
            <li key={checkpoint.lessonId}>
              <h3>{checkpoint.title}</h3>
              <p><Link to={`/admin/lessons/${encodeURIComponent(checkpoint.lessonId)}`}>
                {checkpoint.lesson?.title ?? labels.openLesson}
              </Link></p>
              {checkpoint.lesson && (
                <p className="muted">
                  {labels.part} {checkpoint.lesson.part} · {labels.version} {checkpoint.lesson.version} · {labels.status[checkpoint.lesson.status]}
                  <br /><code>{checkpoint.lesson.slug}</code>
                </p>
              )}
              <p>{labels.pass(checkpoint.minimumCorrectPercent)} · {checkpoint.replayAllowed ? labels.replay : labels.noReplay}</p>
            </li>
          ))}</ol>
          {selected.rewardTitle && <p>{labels.badge} · {selected.rewardTitle}</p>}
          {selected.status === "published" && (
            <div className="actions">
              {confirmArchive ? (
                <>
                  <p>{labels.confirmArchive}</p>
                  <button className="btn" type="button" disabled={saving || requiresReload}
                    onClick={() => changeStatus("archive")}>{labels.archive}</button>
                  <button className="btn" type="button" disabled={saving}
                    onClick={() => setConfirmArchive(false)}>{labels.cancel}</button>
                </>
              ) : (
                <button className="btn" type="button" disabled={saving || requiresReload}
                  onClick={() => setConfirmArchive(true)}>{labels.archive}</button>
              )}
            </div>
          )}
        </section>
      )}
    </section>
  );
}
