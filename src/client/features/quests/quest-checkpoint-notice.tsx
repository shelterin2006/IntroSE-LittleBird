import { useEffect, useState } from "react";
import { Link } from "react-router";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { isQuestCheckpointLesson } from "./quest-activation-api";
import { useQuestRequestScope } from "./use-quest-request-scope";

export function QuestCheckpointNotice({ lessonId }: { lessonId: string }) {
  const { lang } = useContentLanguage();
  const { createScope } = useQuestRequestScope(lessonId);
  const [checkpoint, setCheckpoint] = useState(false);

  useEffect(() => {
    const scope = createScope();
    void isQuestCheckpointLesson(lessonId, scope).then((result) => {
      if (scope.isCurrent()) setCheckpoint(result);
    }).catch(() => {
      if (scope.isCurrent()) setCheckpoint(false);
    });
  }, [createScope, lessonId]);

  if (!checkpoint) return null;
  return (
    <StatusBanner kind="info">
      <p>{lang === "vi"
        ? "Bài này có trong Quest của bạn. Hãy mở bài từ trang Quest để được tính checkpoint."
        : "This lesson is in one of your quests. Open it from Quests to earn checkpoint credit."}</p>
      <Link className="btn btn-small" to="/learn/quests">{lang === "vi" ? "Mở Quest" : "Open Quests"}</Link>
    </StatusBanner>
  );
}
