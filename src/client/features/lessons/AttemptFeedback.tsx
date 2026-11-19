import { QuestionGroup } from "./QuestionGroup";
import type { AttemptPublic, CategoryResult, PracticeScoreEstimate } from "./types";

function ResultTable({ title, rows, label }: { title: string; rows: CategoryResult[]; label: (row: CategoryResult) => string }) {
  if (rows.length === 0) return null;
  return (
    <section className="result-section">
      <h2>{title}</h2>
      <div className="result-table-wrap">
        <table className="table result-table">
          <thead><tr><th>Category</th><th>Correct</th><th>Incorrect</th><th>Unanswered</th><th>Accuracy</th></tr></thead>
          <tbody>{rows.map((row) => (
            <tr key={label(row)}>
              <th>{label(row)}</th>
              {row.assessmentStatus === "not_assessed"
                ? <td colSpan={4}>Not assessed</td>
                : <><td>{row.correctCount}/{row.totalCount}</td><td>{row.incorrectAnsweredCount}</td><td>{row.unansweredCount}</td><td>{row.accuracy == null ? "—" : `${row.accuracy}%`}</td></>}
            </tr>
          ))}</tbody>
        </table>
      </div>
    </section>
  );
}

function ScoreEstimate({ estimate }: { estimate?: PracticeScoreEstimate }) {
  if (!estimate) return null;
  return (
    <section className="score-estimate" aria-labelledby="estimate-heading">
      <p className="eyebrow">Reference only · not an official TOEIC score</p>
      <h2 id="estimate-heading">Practice score estimate</h2>
      {estimate.estimatedTotalScore !== undefined && <p className="estimate-total"><strong>{estimate.estimatedTotalScore}</strong> combined estimate</p>}
      <div className="estimate-grid">
        {estimate.skills.map((skill) => (
          <article key={skill.skill}>
            <h3>{skill.skill}</h3>
            {skill.status === "available" && skill.estimatedScore !== undefined
              ? <><p className="estimate-value">{skill.estimatedScore}</p><p>{skill.correctCount}/{skill.sampleCount} correct{skill.extrapolated ? " · short-sample extrapolation" : ""}</p></>
              : <p className="muted">Unavailable: {skill.unavailableReason || "no approved estimate"}</p>}
          </article>
        ))}
      </div>
      {estimate.unavailableReason && estimate.status !== "available" && <p className="muted">{estimate.unavailableReason}</p>}
      <p className="estimate-provenance mono">Method {estimate.methodVersion}{estimate.conversionTableVersion ? ` · table ${estimate.conversionTableVersion}` : ""}{estimate.policyVersion ? ` · policy ${estimate.policyVersion}` : ""}</p>
    </section>
  );
}

export function AttemptFeedback({ attempt }: { attempt: AttemptPublic }) {
  const result = attempt.result;
  if (!result) return <div className="banner banner-warning">The attempt is submitted, but its stored result is unavailable.</div>;
  return (
    <section aria-labelledby="feedback-heading">
      <div className="feedback-hero">
        <p className="eyebrow">Attempt complete</p>
        <h1 id="feedback-heading">Mission debrief</h1>
        <p className="feedback-score"><strong>{result.correctCount}</strong> of {result.totalCount} correct · {result.accuracy}% accuracy</p>
        <p>{result.incorrectAnsweredCount} incorrect · {result.unansweredCount} unanswered</p>
      </div>
      {result.startingStage && <section className="result-section"><h2>Diagnostic placement</h2><p>Starting stage: <strong>{result.startingStage.replaceAll("_", " ")}</strong></p><p>{result.weakSkills?.length ? `Focus skills: ${result.weakSkills.join(", ")}` : "No weak skill was identified."}</p><p className="muted mono">Scoring rule {result.scoringVersion}</p></section>}
      <ScoreEstimate estimate={result.practiceScoreEstimate} />
      <ResultTable title="By skill" rows={result.skillResults} label={(row) => row.skill ?? "Skill"} />
      <ResultTable title="By TOEIC part" rows={result.partResults} label={(row) => `Part ${row.toeicPart ?? ""}`} />
      <section className="result-section"><h2>Answer review</h2><p className="muted">Your original attempt content and stored feedback are shown below. Answers can no longer be changed.</p></section>
      {attempt.groups.map((group) => <QuestionGroup key={`${group.id}@${group.version}`} group={group} attemptId={attempt.id} feedback={result.feedback} disabled />)}
    </section>
  );
}
