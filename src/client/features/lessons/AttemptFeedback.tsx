import { useEffect, useState, type MouseEventHandler, type ReactNode } from "react";
import { Link } from "react-router";
import type { RequestScope } from "../../shared/api";
import { localizedSectorCopy } from "../../shared/content-i18n";
import { useContentLanguage } from "../../shared/content-language";
import { BirdieWidget } from "../birdie/BirdieWidget";
import { MapBackdrop, PixelIcon } from "../world/art/PixelCanvas";
import { QuestionGroup } from "./QuestionGroup";
import { gigSteps } from "./gig-steps";
import { readAttemptReward } from "./lesson-api";
import type { AttemptPublic, CategoryResult, ItemFeedback, PracticeScoreEstimate } from "./types";
import { SaveVocabularyModal } from "../vocabulary/SaveVocabularyModal";
import { extractSelectionContext } from "../vocabulary/selection-context";
import type { VocabularyPrefill } from "../vocabulary/types";
import { canSaveVocabularyInContext } from "../vocabulary/validation";

function ResultTable({ title, rows, label }: { title: string; rows: CategoryResult[]; label: (row: CategoryResult) => string }) {
  if (rows.length === 0) return null;
  return (
    <section className="result-section">
      <h2 className="hud-h">{title}</h2>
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
  const unavailableReason = estimate.unavailableReason;
  const uniformlyUnavailable = unavailableReason && estimate.estimatedTotalScore === undefined &&
    estimate.skills.every((skill) => skill.status !== "available" && skill.unavailableReason === unavailableReason);
  return (
    <section className="score-estimate" aria-labelledby="estimate-heading">
      <p className="eyebrow">Reference only · not an official TOEIC score</p>
      <h2 className="hud-h" id="estimate-heading">Practice score estimate</h2>
      {estimate.estimatedTotalScore !== undefined && <p className="estimate-total"><strong>{estimate.estimatedTotalScore}</strong> combined estimate</p>}
      {uniformlyUnavailable
        ? <p className="muted">Unavailable: {unavailableReason}</p>
        : <>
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
          {unavailableReason && estimate.status !== "available" && <p className="muted">{unavailableReason}</p>}
        </>}
      <p className="estimate-provenance mono">Method {estimate.methodVersion}{estimate.conversionTableVersion ? ` · table ${estimate.conversionTableVersion}` : ""}{estimate.policyVersion ? ` · policy ${estimate.policyVersion}` : ""}</p>
    </section>
  );
}

/** Three stars for 90%+, two for 60%+, one for any correct answer. */
export function starCount(accuracy: number, correctCount: number): number {
  if (accuracy >= 90) return 3;
  if (accuracy >= 60) return 2;
  return correctCount > 0 ? 1 : 0;
}

function ReviewItem({ number, prompt, options, item, onAsk, onSaveWord }: {
  number: number;
  prompt: string;
  options: { id: string; label: string; text?: string }[];
  item: ItemFeedback;
  onAsk?: MouseEventHandler<HTMLButtonElement>;
  onSaveWord?: () => void;
}) {
  const { lang } = useContentLanguage();
  const copy = localizedSectorCopy(item.toeicPart, lang);
  const selected = options.find((option) => option.id === item.selectedOptionId);
  const correct = options.find((option) => option.id === item.correctOptionId);
  const optionText = (option?: { label: string; text?: string }) => (option ? `(${option.label})${option.text ? ` ${option.text}` : ""}` : "—");
  return (
    <details className="review-item" open={!item.isCorrect}>
      <summary className={`opt ${item.isCorrect ? "ok" : "bad"}`}>
        <span className="k">{selected?.label ?? "–"}</span>
        <span><b>Q{number}.</b> {prompt} <span className="mute">
          {item.outcome === "correct" ? `Correct: ${optionText(correct)}` : `You: ${item.outcome === "unanswered" ? "no answer" : optionText(selected)} · Correct: ${optionText(correct)}`}
        </span></span>
        <span className={`mark ${item.isCorrect ? "ok" : "bad"}`} aria-label={item.isCorrect ? "Correct" : item.outcome === "unanswered" ? "Unanswered" : "Incorrect"}>{item.isCorrect ? "+" : "x"}</span>
      </summary>
      <div className="tip">
        <p>{item.explanation}</p>
        {item.evidence && <p><strong>{copy.evidenceLabel}</strong> {item.evidence}</p>}
        {onAsk && <button className="cb sm" type="button" onClick={onAsk}>Ask Birdie about question {number}</button>}
        {onSaveWord && (
          <div className="vocab-trigger-bar">
            <button className="cb sm" type="button" onClick={onSaveWord}>Save Word</button>
          </div>
        )}
      </div>
    </details>
  );
}

interface Props {
  attempt: AttemptPublic;
  title?: string;
  place?: string;
  actions?: ReactNode;
  createScope?: () => RequestScope;
}

function RewardReceipt({ attemptId, createScope }: { attemptId: string; createScope?: () => RequestScope }) {
  const [retry, setRetry] = useState(0);
  const [receipt, setReceipt] = useState<number | "unavailable" | null>(null);

  useEffect(() => {
    let current = true;
    const scope = createScope?.();
    if (scope && !scope.isCurrent()) return;
    const reward = scope ? readAttemptReward(attemptId, scope) : readAttemptReward(attemptId);
    void reward.then(
      ({ data }) => { if (current && (!scope || scope.isCurrent())) setReceipt(data.expAwarded); },
      () => { if (current && (!scope || scope.isCurrent())) setReceipt("unavailable"); },
    );
    return () => { current = false; };
  }, [attemptId, createScope, retry]);

  return <div className="result-section">
    {receipt === "unavailable"
      ? <p className="status-inline" role="alert"><span>Reward unavailable.</span><button type="button" className="cb sm" onClick={() => {
          setReceipt(null);
          setRetry((value) => value + 1);
        }}>Retry reward</button></p>
      : <p role="status">{receipt === null ? "Loading reward…" : <strong className="gold">+{receipt} EXP</strong>}</p>}
    <Link className="cb sm" to="/learn/profile">Open Hero Sheet</Link>
  </div>;
}

export function AttemptFeedback({ attempt, title, place, actions, createScope }: Props) {
  const [showMaterials, setShowMaterials] = useState(false);
  const [selected, setSelected] = useState<{ attemptId: string; questionId: string; opener: HTMLButtonElement } | null>(null);
  const canAsk = attempt.status === "submitted" && attempt.questContext === undefined &&
    (attempt.kind === "lesson" || attempt.kind === "diagnostic" || attempt.kind === "test");
  const [savePrefill, setSavePrefill] = useState<VocabularyPrefill | null>(null);
  const [savedNotice, setSavedNotice] = useState("");
  const result = attempt.result;
  if (!result) return <div className="banner banner-warning">The attempt is submitted, but its stored result is unavailable.</div>;
  const stars = starCount(result.accuracy, result.correctCount);
  const feedbackById = new Map(result.feedback.map((item) => [item.questionId, item]));
  const steps = gigSteps(attempt.groups);
  const diagnostic = attempt.kind === "diagnostic";
  const allowSaveVocab = canSaveVocabularyInContext(attempt.kind === "lesson" ? "attempt_review" : "placement_test");
  return (
    <section className="gig-result" aria-labelledby="feedback-heading">
      <div className="gig-result-backdrop" aria-hidden="true"><MapBackdrop mapId="night-city" mode="scene" aria-hidden="true" /></div>
      <div className="gig-result-grid">
        <article className="card gig-result-summary">
          <p className="xs gold center">{place ?? "Night City"}{title ? ` · ${title}` : ""}</p>
          <h1 className="d d-lg center" id="feedback-heading">{diagnostic ? "Scan complete!" : "Gig complete!"}</h1>
          <div className="hstack result-stars" role="img" aria-label={`${stars} of 3 stars`}>
            {[0, 1, 2].map((slot) => <PixelIcon key={slot} name={slot < stars ? "star" : "starEmpty"} scale={6} aria-hidden="true" />)}
          </div>
          <p className="d d-sm center feedback-score"><strong>{result.correctCount}</strong> / {result.totalCount} correct · {result.accuracy}%</p>
          <p className="sm mute center">{result.incorrectAnsweredCount} incorrect · {result.unansweredCount} unanswered</p>
          {!diagnostic && <RewardReceipt key={attempt.id} attemptId={attempt.id} createScope={createScope} />}
          {actions && <div className="hstack result-actions">{actions}</div>}
          {result.startingStage && (
            <section className="result-section">
              <h2 className="hud-h">Diagnostic placement</h2>
              <p>Starting stage: <strong>{result.startingStage.replaceAll("_", " ")}</strong></p>
              <p>{result.weakSkills?.length ? `Focus skills: ${result.weakSkills.join(", ")}` : "No weak skill was identified."}</p>
              <p className="muted mono">Scoring rule {result.scoringVersion}</p>
            </section>
          )}
        </article>
        <article className="card gig-result-review" aria-labelledby="review-heading">
          <div className="hstack"><h2 className="d d-md" id="review-heading">Debrief · Answer Review</h2><span className="spacer" />
            <button className="cb sm" type="button" aria-expanded={showMaterials} onClick={() => setShowMaterials((value) => !value)}>{showMaterials ? "Hide materials" : "Show materials"}</button>
          </div>
          <p className="sm mute">Answers are final. Open a question to read its stored explanation.</p>
          {savedNotice && <p className="vocab-saved-toast sm" role="status">{savedNotice}</p>}
          <div className="review-list">
            {steps.map(({ question }, index) => {
              const item = feedbackById.get(question.id);
              const questionPrompt = question.prompt || `Part ${question.toeicPart} question`;
              return item && (
                <ReviewItem
                  key={question.id}
                  number={index + 1}
                  prompt={questionPrompt}
                  options={question.options}
                  item={item}
                  onAsk={canAsk ? (event) => setSelected({
                    attemptId: attempt.id, questionId: question.id, opener: event.currentTarget,
                  }) : undefined}
                  onSaveWord={allowSaveVocab ? () => {
                    const { word, sentence } = extractSelectionContext();
                    setSavePrefill({
                      word,
                      attemptId: attempt.id,
                      lessonId: attempt.targetId,
                      questionId: item.questionId,
                      sourceType: "question",
                      lessonTitle: title || place || "Practice Lesson",
                      toeicPart: item.toeicPart,
                      contextText: sentence || item.evidence || questionPrompt,
                    });
                  } : undefined}
                />
              );
            })}
          </div>
          {canAsk && selected?.attemptId === attempt.id && feedbackById.has(selected.questionId) && (
            <BirdieWidget
              key={`${attempt.id}:${selected.questionId}`}
              initiallyOpen
              context={{ type: "QUESTION_REVIEW", attemptId: attempt.id, id: selected.questionId }}
              onClose={() => {
                setSelected(null);
                const details = selected.opener.closest("details");
                if (details && !details.open) details.open = true;
                selected.opener.focus();
              }}
            />
          )}
          {showMaterials && attempt.groups.map((group) => <QuestionGroup key={`${group.id}@${group.version}`} group={group} attemptId={attempt.id} feedback={result.feedback} disabled createScope={createScope} />)}
        </article>
        {(result.practiceScoreEstimate || result.skillResults.length > 0 || result.partResults.length > 0) && (
          <details className="card gig-result-breakdown" open={diagnostic}>
            <summary className="hud-h">Score breakdown</summary>
            <ScoreEstimate estimate={result.practiceScoreEstimate} />
            <ResultTable title="By skill" rows={result.skillResults} label={(row) => row.skill ?? "Skill"} />
            <ResultTable title="By TOEIC part" rows={result.partResults} label={(row) => `Part ${row.toeicPart ?? ""}`} />
          </details>
        )}
      </div>
      {allowSaveVocab && savePrefill && (
        <SaveVocabularyModal
          open={true}
          prefill={savePrefill}
          onClose={() => setSavePrefill(null)}
          onSaved={(saved) => setSavedNotice(`Saved “${saved.word}” to your Vocabulary Notebook.`)}
        />
      )}
    </section>
  );
}
