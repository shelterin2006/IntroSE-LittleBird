import { useEffect, useState } from "react";
import { Link } from "react-router";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { readQuestRequirements, type QuestRequirement, type QuestRequirementList } from "./quest-activation-api";
import { useQuestRequestScope } from "./use-quest-request-scope";

const copy = {
  en: {
    heading: "Quests to unlock",
    loading: "Checking quest requirements…",
    failed: "Could not check the quest requirements.",
    empty: "No quests are currently available.",
    minimum: (percent: number) => `Score at least ${percent}% on the prerequisite lesson.`,
    unsubmitted: "Submit a graded attempt to unlock this quest.",
    best: (correct: number, total: number) => `Your best result is ${correct}/${total} correct (${Math.floor(correct * 100 / total)}%).`,
    waiting: "You met the requirement. The quest is being unlocked.",
    inaccessible: "The prerequisite lesson is currently unavailable to you.",
    open: "Open prerequisite lesson",
    check: "Check quest status",
  },
  vi: {
    heading: "Quest chưa mở",
    loading: "Đang kiểm tra điều kiện mở Quest…",
    failed: "Không kiểm tra được điều kiện mở Quest.",
    empty: "Hiện chưa có Quest.",
    minimum: (percent: number) => `Đạt ít nhất ${percent}% câu đúng ở bài tiên quyết.`,
    unsubmitted: "Nộp một lượt làm bài có chấm điểm để mở Quest này.",
    best: (correct: number, total: number) => `Kết quả tốt nhất của bạn là ${correct}/${total} câu đúng (${Math.floor(correct * 100 / total)}%).`,
    waiting: "Bạn đã đủ điều kiện. Hệ thống đang mở Quest.",
    inaccessible: "Bạn chưa thể mở bài tiên quyết này.",
    open: "Mở bài tiên quyết",
    check: "Kiểm tra trạng thái Quest",
  },
};

export function QuestPrerequisite({ onRefresh, knownQuestIds }: { onRefresh: () => void; knownQuestIds: readonly string[] }) {
  const { lang } = useContentLanguage();
  const labels = copy[lang];
  const { createScope } = useQuestRequestScope("quest-prerequisite");
  const [state, setState] = useState<QuestRequirementList | "error">();

  useEffect(() => {
    const scope = createScope();
    void readQuestRequirements(scope).then((requirement) => {
      if (scope.isCurrent()) setState(requirement);
    }).catch(() => {
      if (scope.isCurrent()) setState("error");
    });
  }, [createScope]);

  const needsRefresh = state && state !== "error" && state.assignedQuestIds.some((id) => !knownQuestIds.includes(id));
  useEffect(() => {
    if (needsRefresh) onRefresh();
  }, [needsRefresh, onRefresh]);

  if (state === undefined || needsRefresh) return <p role="status">{labels.loading}</p>;
  const check = <button className="btn btn-small" type="button" onClick={onRefresh}>{labels.check}</button>;
  if (state === "error") return <StatusBanner kind="error"><p>{labels.failed}</p>{check}</StatusBanner>;
  if (state.requirements.length === 0) return knownQuestIds.length === 0 ? <><p>{labels.empty}</p>{check}</> : null;

  return (
    <section aria-labelledby="quest-requirements-heading">
      <h2 id="quest-requirements-heading">{labels.heading}</h2>
      <ul className="quest-list">
        {state.requirements.map((requirement) => <li key={requirement.questId}><PrerequisiteCard requirement={requirement} labels={labels} /></li>)}
      </ul>
      <div className="actions quest-actions">{check}</div>
    </section>
  );
}

function PrerequisiteCard({ requirement, labels }: { requirement: QuestRequirement; labels: typeof copy.en }) {
  const { lesson, bestScore, minimumCorrectPercent, questTitle, qualified } = requirement;
  return (
    <article className="panel quest-card" aria-label={questTitle}>
      <header className="quest-item-header"><h3>{questTitle}</h3></header>
      {lesson && <p>{lesson.title}</p>}
      <p>{labels.minimum(minimumCorrectPercent)}</p>
      <p>{bestScore ? labels.best(bestScore.correctCount, bestScore.totalCount) : labels.unsubmitted}</p>
      {qualified ? <p role="status">{labels.waiting}</p> : !lesson && <p>{labels.inaccessible}</p>}
      {lesson && !qualified && (
        <div className="actions actions-inline quest-actions">
          <Link className="btn btn-small btn-primary" to={`/learn/lessons/${encodeURIComponent(lesson.id)}`}>{labels.open}</Link>
        </div>
      )}
    </article>
  );
}
