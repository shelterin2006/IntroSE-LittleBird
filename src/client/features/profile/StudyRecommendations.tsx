import { useEffect, useState } from "react";
import { Link, useLocation } from "react-router";
import { readRecommendations, type StudyRecommendation } from "../world/progress-api";

const actions: Record<StudyRecommendation["action"], string> = { resume: "Resume", start: "Start", review: "Review" };
const reasons: Record<StudyRecommendation["reason"], string> = {
  weak_practice_part: "You answered fewer than 60% correctly in recent practice.",
  placement_weak_skill: "Your placement identified this skill as an area to practise.",
  explore_unassessed_part: "You have no recent practice for this Part.",
  maintain_practice: "Keep practising this Part to maintain your progress.",
};

export function StudyRecommendations({ goalsUpdatedAt }: { goalsUpdatedAt: string | null }) {
  const location = useLocation();
  const [requestNumber, setRequestNumber] = useState(0);
  const [items, setItems] = useState<StudyRecommendation[] | "unavailable" | null>(null);

  useEffect(() => {
    let current = true;
    setItems(null);
    void readRecommendations().then(
      (result) => { if (current) setItems(result); },
      () => { if (current) setItems("unavailable"); },
    );
    return () => { current = false; };
  }, [goalsUpdatedAt, location.key, requestNumber]);

  return <section className="card" aria-labelledby="study-recommendations">
    <h2 className="hud-h" id="study-recommendations">Next Suggested Gigs</h2>
    {items === null && <p className="sm mute" role="status">Loading recommendations…</p>}
    {items === "unavailable" && <p role="alert">Study recommendations are unavailable.{" "}
      <button type="button" className="cb sm" onClick={() => setRequestNumber((value) => value + 1)}>Retry recommendations</button>
    </p>}
    {Array.isArray(items) && (items.length === 0
      ? <p className="sm mute">No study activities are available yet.</p>
      : <ol className="vstack study-recommendations-list">{items.map((item) => <li key={item.lessonId}>
          <Link to={item.action === "resume" && item.attemptId
            ? `/learn/attempts/${item.attemptId}` : `/learn/lessons/${item.lessonId}`}>
            {actions[item.action]}: {item.title}
          </Link>
          <p className="sm mute"><span className="study-recommendation-skill">Part {item.toeicPart} · {item.skill}</span><br />{reasons[item.reason]}</p>
        </li>)}</ol>)}
  </section>;
}
