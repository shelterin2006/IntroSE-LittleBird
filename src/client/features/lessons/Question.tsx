import type { AnswerState, ItemFeedback, QuestionPublic } from "./types";

interface Props {
  question: QuestionPublic;
  answer?: AnswerState;
  feedback?: ItemFeedback;
  disabled?: boolean;
  onAnswer?: (questionId: string, optionId: string) => void;
  onRetry?: (questionId: string) => void;
  displayNumber?: number;
}

export function Question({ question, answer, feedback, disabled = false, onAnswer, onRetry, displayNumber = question.position }: Props) {
  const selected = answer?.selectedOptionId ?? feedback?.selectedOptionId ?? undefined;
  const labelId = `question-${question.id}`;
  return (
    <fieldset className={`learner-question ${feedback ? `feedback-${feedback.outcome}` : ""}`} disabled={disabled}>
      <legend id={labelId}>
        <span className="question-number">{displayNumber}</span>
        <span>
          {question.prompt || (question.toeicPart <= 2 ? "Listen, then choose the best answer." : "Choose the best answer.")}
          {question.blankRef && <span className="blank-marker" aria-label={`Blank ${question.blankRef}`}> ___ </span>}
        </span>
      </legend>
      {question.instructions && <p className="muted">{question.instructions}</p>}
      {question.insertionPositions && (
        <div className="insertion-markers" aria-label="Available sentence insertion positions">
          {question.insertionPositions.map((position) => <span key={position}>[{position}]</span>)}
        </div>
      )}
      <div className="learner-options" role="radiogroup" aria-labelledby={labelId}>
        {question.options.map((option) => {
          const correct = feedback?.correctOptionId === option.id;
          const wrongSelection = feedback && selected === option.id && !correct;
          return (
            <label className={`learner-option ${correct ? "is-correct" : ""} ${wrongSelection ? "is-wrong" : ""}`} key={option.id}>
              <input
                type="radio"
                name={`answer-${question.id}`}
                value={option.id}
                checked={selected === option.id}
                onChange={() => onAnswer?.(question.id, option.id)}
              />
              <span className="option-key">{option.label}</span>
              {option.text && <span>{option.text}</span>}
              {correct && <span className="answer-mark">Correct</span>}
              {wrongSelection && <span className="answer-mark">Your answer</span>}
            </label>
          );
        })}
      </div>
      {!feedback && answer && (
        <div className={`save-state save-${answer.status}`} role="status" aria-live="polite">
          {answer.status === "saving" && "Saving…"}
          {answer.status === "confirmed" && "Saved"}
          {answer.status === "failed" && (
            <div className="status-inline">
              <span>{answer.message ?? "Not saved."}</span>
              <button className="text-button" type="button" onClick={() => onRetry?.(question.id)}>Retry save</button>
            </div>
          )}
        </div>
      )}
      {feedback && (
        <div className="feedback-explanation">
          <strong>{feedback.outcome === "correct" ? "Correct" : feedback.outcome === "unanswered" ? "Unanswered" : "Review this answer"}</strong>
          <p>{feedback.explanation}</p>
          {feedback.evidence && <p><strong>Evidence:</strong> {feedback.evidence}</p>}
        </div>
      )}
    </fieldset>
  );
}
