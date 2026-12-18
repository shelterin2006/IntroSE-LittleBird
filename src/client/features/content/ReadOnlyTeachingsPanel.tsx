import { StatusBanner } from "../../shared/status-banner";
import type { LessonStatus, Teaching } from "./types";

const KIND_LABELS: Record<string, string> = {
  vocabulary: "Vocabulary",
  grammar: "Grammar",
  tips_tricks: "Tips & tricks",
  strategy: "Strategy",
  examples: "Examples",
};

const PHASE_LABELS: Record<string, string> = {
  before: "Before attempt",
  after: "After submission",
  both: "Before & after",
};

interface Props {
  status: Exclude<LessonStatus, "draft">;
  teachings: Teaching[];
  error?: string | null;
}

export function ReadOnlyTeachingsPanel({ status, teachings, error }: Props) {
  return (
    <section aria-labelledby="readonly-teachings-heading" className="panel">
      <div className="page-header">
        <h2 id="readonly-teachings-heading">Teachings ({teachings.length})</h2>
      </div>
      {error && <StatusBanner kind="error">{error}</StatusBanner>}
      <p className="muted">
        {status === "published"
          ? "Published teachings are read-only and active for learners and Birdie RAG. Archive this lesson to immediately remove these teachings from learners and Birdie RAG."
          : "Archived teachings are read-only and excluded from learners and Birdie RAG."}
      </p>
      {teachings.length === 0 && !error && (
        <div className="empty">
          <p>No teachings attached to this lesson.</p>
        </div>
      )}
      {teachings.length > 0 && (
        <ol className="teaching-list">
          {teachings.map((item) => (
            <li key={item.id} className="panel teaching-card">
              <div className="question-head">
                <strong>
                  {item.position}. {item.title}
                </strong>
                <span className="muted">
                  {KIND_LABELS[item.kind] ?? item.kind} · {PHASE_LABELS[item.displayPhase] ?? item.displayPhase}
                </span>
              </div>
              <p style={{ whiteSpace: "pre-wrap" }}>{item.body}</p>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}
