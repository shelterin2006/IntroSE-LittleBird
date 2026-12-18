import { useState, type FormEvent } from "react";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import type { AdminQuest, QuestActivationEditor, QuestDefinition } from "./quest-activation-api";

const maxCheckpoints = 10;
const maxTitleLength = 200;

const copy = {
  en: {
    title: "Quest title",
    prerequisite: "Prerequisite lesson",
    activationScore: "Minimum correct answers to unlock (%)",
    checkpoints: "Checkpoints",
    checkpoint: "Checkpoint",
    checkpointTitle: "Checkpoint title",
    lesson: "Checkpoint lesson",
    passScore: "Minimum correct answers to pass (%)",
    replay: "Allow replay after completion",
    add: "Add checkpoint",
    remove: "Remove",
    up: "Move up",
    down: "Move down",
    reward: "Completion badge name (optional)",
    choose: "Choose a lesson",
    unavailable: "Unavailable lesson",
    invalidLessons: "Choose a different published lesson with graded questions for each activity.",
    order: "Learners complete checkpoints in this order.",
    save: "Save draft",
    publish: "Publish quest",
  },
  vi: {
    title: "Tên Quest",
    prerequisite: "Bài tiên quyết",
    activationScore: "Tỷ lệ đúng để mở Quest (%)",
    checkpoints: "Các chặng",
    checkpoint: "Chặng",
    checkpointTitle: "Tên chặng",
    lesson: "Bài học của chặng",
    passScore: "Tỷ lệ đúng để vượt chặng (%)",
    replay: "Cho phép chơi lại sau khi hoàn thành",
    add: "Thêm chặng",
    remove: "Xóa chặng",
    up: "Chuyển lên",
    down: "Chuyển xuống",
    reward: "Tên huy hiệu hoàn thành (không bắt buộc)",
    choose: "Chọn bài học",
    unavailable: "Bài học không khả dụng",
    invalidLessons: "Chọn một bài đã xuất bản có câu hỏi chấm điểm riêng cho mỗi hoạt động.",
    order: "Học viên hoàn thành các chặng theo thứ tự này.",
    save: "Lưu bản nháp",
    publish: "Xuất bản Quest",
  },
};

function newCheckpoint() {
  return { key: crypto.randomUUID(), title: "", lessonId: "", score: "100", replayAllowed: false };
}

function initialDraft(quest: AdminQuest | undefined) {
  return {
    title: quest?.questTitle ?? "",
    lessonId: quest?.rule?.lessonId ?? "",
    score: String(quest?.rule?.minimumCorrectPercent ?? 100),
    rewardTitle: quest?.rewardTitle ?? "",
    checkpoints: quest?.checkpoints.map((checkpoint, index) => ({
      key: String(index),
      title: checkpoint.title,
      lessonId: checkpoint.lessonId,
      score: String(checkpoint.minimumCorrectPercent),
      replayAllowed: checkpoint.replayAllowed,
    })) ?? [newCheckpoint()],
  };
}

type Draft = ReturnType<typeof initialDraft>;
type CheckpointDraft = Draft["checkpoints"][number];

function validScore(score: string, minimum: number) {
  const value = Number(score);
  return score !== "" && Number.isInteger(value) && value >= minimum && value <= 100;
}

interface Props {
  quest?: AdminQuest;
  lessons: QuestActivationEditor["lessons"];
  busy: boolean;
  blocked: boolean;
  onSave: (definition: QuestDefinition) => void;
  onPublish: () => void;
}

export function QuestDraftForm({ quest, lessons, busy, blocked, onSave, onPublish }: Props) {
  const labels = copy[useContentLanguage().lang];
  const [initial] = useState(() => initialDraft(quest));
  const [draft, setDraft] = useState(initial);
  const selected = [draft.lessonId, ...draft.checkpoints.map((checkpoint) => checkpoint.lessonId)];
  const chosen = selected.filter(Boolean);
  const validLessons = new Set(chosen).size === selected.length &&
    chosen.every((id) => lessons.some((lesson) => lesson.id === id));
  const unavailable = chosen.some((id) => !lessons.some((lesson) => lesson.id === id));
  const valid = validLessons && draft.title.trim() !== "" && validScore(draft.score, 0) &&
    draft.checkpoints.every((checkpoint) => checkpoint.title.trim() !== "" && validScore(checkpoint.score, 1));

  function updateCheckpoint(key: string, detail: Partial<CheckpointDraft>) {
    setDraft((current) => ({
      ...current,
      checkpoints: current.checkpoints.map((checkpoint) => checkpoint.key === key ? { ...checkpoint, ...detail } : checkpoint),
    }));
  }

  function moveCheckpoint(index: number, destination: number) {
    const checkpoints = [...draft.checkpoints];
    const [checkpoint] = checkpoints.splice(index, 1);
    if (!checkpoint) return;
    checkpoints.splice(destination, 0, checkpoint);
    setDraft({ ...draft, checkpoints });
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!valid || busy || blocked) return;
    onSave({
      title: draft.title.trim(),
      rule: { lessonId: draft.lessonId, minimumCorrectPercent: Number(draft.score) },
      rewardTitle: draft.rewardTitle.trim(),
      checkpoints: draft.checkpoints.map(({ title, lessonId, score, replayAllowed }) => ({
        title: title.trim(), lessonId, minimumCorrectPercent: Number(score), replayAllowed,
      })),
    });
  }

  function lessonField(id: string, label: string, value: string, onChange: (value: string) => void) {
    return (
      <div className="field">
        <label htmlFor={id}>{label}</label>
        <select id={id} required value={value} title={lessons.find((lesson) => lesson.id === value)?.slug} onChange={(event) => onChange(event.target.value)}>
          <option value="">{labels.choose}</option>
          {value && !lessons.some((lesson) => lesson.id === value) &&
            <option value={value} disabled>{labels.unavailable}</option>}
          {lessons.map((lesson) => (
            <option key={lesson.id} value={lesson.id} disabled={lesson.id !== value && chosen.includes(lesson.id)}>
              {lesson.title} · Part {lesson.part} · {lesson.slug}
            </option>
          ))}
        </select>
      </div>
    );
  }

  return (
    <form className="panel quest-draft-form" onSubmit={submit}>
      <fieldset disabled={busy || blocked}>
        <div className="actions quest-draft-actions">
          <button className={quest && draft === initial ? "btn" : "btn btn-primary"} type="submit"
            disabled={!valid || (draft === initial && !!quest)}>{labels.save}</button>
          {quest && (
            <button className={draft === initial ? "btn btn-primary" : "btn"} type="button"
              disabled={!valid || draft !== initial} onClick={onPublish}>{labels.publish}</button>
          )}
        </div>
        <label className="field">
          {labels.title}
          <input required maxLength={maxTitleLength} value={draft.title}
            onChange={(event) => setDraft({ ...draft, title: event.target.value })} />
        </label>
        <div className="quest-editor-fields">
          {lessonField("quest-draft-prerequisite", labels.prerequisite, draft.lessonId, (lessonId) => setDraft({ ...draft, lessonId }))}
          <label className="field">
            {labels.activationScore}
            <input required type="number" min="0" max="100" step="1" value={draft.score}
              onChange={(event) => setDraft({ ...draft, score: event.target.value })} />
          </label>
        </div>
        {lessons.length < 2 && <StatusBanner kind="info">{labels.invalidLessons}</StatusBanner>}
        {unavailable && <StatusBanner kind="warning">{labels.invalidLessons}</StatusBanner>}
        <h2>{labels.checkpoints}</h2>
        <p>{labels.order}</p>
        {draft.checkpoints.map((checkpoint, index) => (
          <fieldset className="quest-draft-checkpoint" key={checkpoint.key}>
            <legend>{labels.checkpoint} {index + 1}</legend>
            <label className="field">
              {labels.checkpointTitle}
              <input required maxLength={maxTitleLength} value={checkpoint.title}
                onChange={(event) => updateCheckpoint(checkpoint.key, { title: event.target.value })} />
            </label>
            <div className="quest-editor-fields">
              {lessonField(`quest-draft-lesson-${checkpoint.key}`, labels.lesson, checkpoint.lessonId,
                (lessonId) => updateCheckpoint(checkpoint.key, { lessonId }))}
              <label className="field">
                {labels.passScore}
                <input required type="number" min="1" max="100" step="1" value={checkpoint.score}
                  onChange={(event) => updateCheckpoint(checkpoint.key, { score: event.target.value })} />
              </label>
            </div>
            <label className="quest-replay-field">
              <input type="checkbox" checked={checkpoint.replayAllowed}
                onChange={(event) => updateCheckpoint(checkpoint.key, { replayAllowed: event.target.checked })} />
              {labels.replay}
            </label>
            <div className="actions">
              <button className="btn btn-small" type="button" disabled={index === 0}
                onClick={() => moveCheckpoint(index, index - 1)}>{labels.up}</button>
              <button className="btn btn-small" type="button" disabled={index === draft.checkpoints.length - 1}
                onClick={() => moveCheckpoint(index, index + 1)}>{labels.down}</button>
              <button className="btn btn-small" type="button" disabled={draft.checkpoints.length === 1}
                onClick={() => setDraft({ ...draft, checkpoints: draft.checkpoints.filter((item) => item.key !== checkpoint.key) })}>
                {labels.remove}
              </button>
            </div>
          </fieldset>
        ))}
        <button className="btn btn-small" type="button" disabled={draft.checkpoints.length >= maxCheckpoints}
          onClick={() => setDraft({ ...draft, checkpoints: [...draft.checkpoints, newCheckpoint()] })}>{labels.add}</button>
        <label className="field">
          {labels.reward}
          <input maxLength={maxTitleLength} value={draft.rewardTitle}
            onChange={(event) => setDraft({ ...draft, rewardTitle: event.target.value })} />
        </label>
      </fieldset>
    </form>
  );
}
