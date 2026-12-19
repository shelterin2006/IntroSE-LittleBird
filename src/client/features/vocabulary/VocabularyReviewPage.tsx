import { useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { describeError } from "../../shared/api";
import { localizedVocabCopy } from "../../shared/content-i18n";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { getReviewQueue, submitVocabularyReview } from "./api";
import type { ReviewCard, ReviewRating, ReviewResult } from "./types";

type QueueState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; items: ReviewCard[]; totalSavedCount: number };

interface RatingCounts {
  again: number;
  hard: number;
  good: number;
  easy: number;
}

interface ScheduleFeedback {
  word: string;
  summary: string;
}

interface PersistedReviewSummary {
  reviewedCount: number;
  ratingCounts: RatingCounts;
  lastScheduleFeedback: ScheduleFeedback | null;
  completedAt: string;
}

const REVIEW_SUMMARY_STORAGE_KEY = "littlebird:vocab-review-summary";

function isNonNegativeInt(value: unknown): value is number {
  return typeof value === "number" && Number.isInteger(value) && value >= 0;
}

function readStoredReviewSummary(): PersistedReviewSummary | null {
  try {
    const raw = sessionStorage.getItem(REVIEW_SUMMARY_STORAGE_KEY);
    if (!raw) return null;
    const parsed: unknown = JSON.parse(raw);
    if (!parsed || typeof parsed !== "object") return null;
    const candidate = parsed as Record<string, unknown>;
    const counts = candidate.ratingCounts as Record<string, unknown> | null | undefined;
    if (
      !isNonNegativeInt(candidate.reviewedCount) ||
      candidate.reviewedCount <= 0 ||
      !counts ||
      typeof counts !== "object" ||
      !isNonNegativeInt(counts.again) ||
      !isNonNegativeInt(counts.hard) ||
      !isNonNegativeInt(counts.good) ||
      !isNonNegativeInt(counts.easy) ||
      typeof candidate.completedAt !== "string" ||
      Number.isNaN(Date.parse(candidate.completedAt))
    ) {
      return null;
    }
    let feedback: ScheduleFeedback | null = null;
    if (candidate.lastScheduleFeedback !== null && candidate.lastScheduleFeedback !== undefined) {
      const fb = candidate.lastScheduleFeedback as Record<string, unknown>;
      if (typeof fb !== "object" || typeof fb.word !== "string" || typeof fb.summary !== "string") {
        return null;
      }
      feedback = { word: fb.word, summary: fb.summary };
    }
    return {
      reviewedCount: candidate.reviewedCount,
      ratingCounts: {
        again: counts.again,
        hard: counts.hard,
        good: counts.good,
        easy: counts.easy,
      },
      lastScheduleFeedback: feedback,
      completedAt: candidate.completedAt,
    };
  } catch {
    return null;
  }
}

function writeStoredReviewSummary(summary: PersistedReviewSummary): void {
  try {
    sessionStorage.setItem(REVIEW_SUMMARY_STORAGE_KEY, JSON.stringify(summary));
  } catch {
    // Storage can be disabled.
  }
}

function clearStoredReviewSummary(): void {
  try {
    sessionStorage.removeItem(REVIEW_SUMMARY_STORAGE_KEY);
  } catch {
    // Storage can be disabled.
  }
}

const RATING_OPTIONS: Array<{ rating: ReviewRating; label: string; hint: string }> = [
  { rating: "again", label: "Again", hint: "Re-learn (10m)" },
  { rating: "hard", label: "Hard", hint: "Shorter interval" },
  { rating: "good", label: "Good", hint: "Standard interval" },
  { rating: "easy", label: "Easy", hint: "Longer interval" },
];

function generateReviewEventId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, (c) => {
    const r = Math.floor(Math.random() * 16);
    const v = c === "x" ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}

function formatNextSchedule(result: ReviewResult): string {
  const dueDate = new Date(result.dueAt);
  const formattedDue = Number.isNaN(dueDate.getTime())
    ? result.dueAt
    : dueDate.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" });

  if (result.intervalDays <= 0) {
    return `Next review in 10 minutes (${formattedDue})`;
  }
  const dayLabel = result.intervalDays === 1 ? "1 day" : `${result.intervalDays} days`;
  return `Next review in ${dayLabel} (${formattedDue})`;
}

export function VocabularyReviewPage() {
  const { lang } = useContentLanguage();
  const copy = localizedVocabCopy(lang);
  const [queueState, setQueueState] = useState<QueueState>({ status: "loading" });
  const [currentIndex, setCurrentIndex] = useState(0);
  const [flipped, setFlipped] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string>("");
  const [failedRating, setFailedRating] = useState<ReviewRating | null>(null);
  const [lastScheduleFeedback, setLastScheduleFeedback] = useState<ScheduleFeedback | null>(null);
  const [reviewedCount, setReviewedCount] = useState(0);
  const [ratingCounts, setRatingCounts] = useState<RatingCounts>({ again: 0, hard: 0, good: 0, easy: 0 });
  const [restoredSummary, setRestoredSummary] = useState(false);

  // Stable per-card idempotency key; reused on Retry if a submission fails.
  const pendingEventIdRef = useRef<string | null>(null);

  const loadQueue = useCallback(async () => {
    setQueueState({ status: "loading" });
    setCurrentIndex(0);
    setFlipped(false);
    setSubmitError("");
    setFailedRating(null);
    setLastScheduleFeedback(null);
    setReviewedCount(0);
    setRatingCounts({ again: 0, hard: 0, good: 0, easy: 0 });
    setRestoredSummary(false);
    pendingEventIdRef.current = null;

    try {
      const res = await getReviewQueue();
      if (res.data.items.length > 0) {
        clearStoredReviewSummary();
      } else if (res.data.totalSavedCount > 0) {
        const stored = readStoredReviewSummary();
        if (stored) {
          setReviewedCount(stored.reviewedCount);
          setRatingCounts(stored.ratingCounts);
          setLastScheduleFeedback(stored.lastScheduleFeedback);
          setRestoredSummary(true);
        } else {
          clearStoredReviewSummary();
        }
      } else {
        clearStoredReviewSummary();
      }
      setQueueState({
        status: "ready",
        items: res.data.items,
        totalSavedCount: res.data.totalSavedCount,
      });
    } catch (error) {
      setQueueState({ status: "error", message: describeError(error) });
    }
  }, []);

  useEffect(() => {
    void loadQueue();
  }, [loadQueue]);

  async function submitRating(card: ReviewCard, rating: ReviewRating) {
    setSubmitting(true);
    setSubmitError("");
    setFailedRating(null);

    if (!pendingEventIdRef.current) {
      pendingEventIdRef.current = generateReviewEventId();
    }
    const reviewEventId = pendingEventIdRef.current;

    try {
      const res = await submitVocabularyReview(card.vocabularyId, {
        reviewEventId,
        rating,
      });
      pendingEventIdRef.current = null;
      const nextFeedback: ScheduleFeedback = {
        word: card.word,
        summary: formatNextSchedule(res.data),
      };
      const nextReviewedCount = reviewedCount + 1;
      const nextRatingCounts: RatingCounts = {
        ...ratingCounts,
        [rating]: ratingCounts[rating] + 1,
      };
      const nextIndex = currentIndex + 1;
      if (queueState.status === "ready" && queueState.items.length > 0 && nextIndex >= queueState.items.length) {
        writeStoredReviewSummary({
          reviewedCount: nextReviewedCount,
          ratingCounts: nextRatingCounts,
          lastScheduleFeedback: nextFeedback,
          completedAt: new Date().toISOString(),
        });
      }
      setLastScheduleFeedback(nextFeedback);
      setReviewedCount(nextReviewedCount);
      setRatingCounts(nextRatingCounts);
      setFlipped(false);
      setCurrentIndex(nextIndex);
    } catch (error) {
      // Preserve pendingEventIdRef so Retry reuses the exact same reviewEventId.
      setFailedRating(rating);
      setSubmitError(describeError(error));
    } finally {
      setSubmitting(false);
    }
  }

  const showSummary =
    queueState.status === "ready" &&
    ((queueState.items.length > 0 && currentIndex >= queueState.items.length) ||
      (queueState.items.length === 0 && restoredSummary && reviewedCount > 0));

  return (
    <section className="vocab-page" aria-labelledby="vocab-review-heading">
      <header className="vocab-header card">
        <div>
          <p className="xs gold">MEMORY CHIP · SPACED REVIEW</p>
          <h1 className="d d-lg" id="vocab-review-heading">Vocabulary Review</h1>
          <p className="sm mute">{copy.reviewLead}</p>
        </div>
        <div style={{ display: "flex", gap: "0.75rem", alignItems: "center" }}>
          <Link className="btn" to="/vocabulary" onClick={() => { if (showSummary) clearStoredReviewSummary(); }}>{copy.backToNotebook}</Link>
        </div>
      </header>

      {queueState.status === "loading" && (
        <WorldLoadingScreen label="Loading your due vocabulary cards…" />
      )}

      {queueState.status === "error" && (
        <StatusBanner kind="error">
          <p>{queueState.message}</p>
          <button className="btn" type="button" onClick={() => void loadQueue()}>
            Retry
          </button>
        </StatusBanner>
      )}

      {queueState.status === "ready" && queueState.items.length === 0 && !showSummary && (
        <div className="card" style={{ padding: "2rem", textAlign: "center" }} data-testid="vocab-review-empty">
          {queueState.totalSavedCount === 0 ? (
            <>
              <p className="xs gold">{copy.emptyChip}</p>
              <h2 className="d d-md" style={{ marginTop: "0.5rem" }}>{copy.noSavedWords}</h2>
              <p className="sm mute" style={{ margin: "0.75rem auto 1.25rem", maxWidth: "36rem" }}>
                {copy.emptyReviewDesc}
              </p>
              <div style={{ display: "flex", justifyContent: "center", gap: "0.75rem", flexWrap: "wrap" }}>
                <Link className="btn btn-primary" to="/learn/map">{copy.returnToLessons}</Link>
                <Link className="btn" to="/vocabulary">{copy.browseSaved}</Link>
              </div>
            </>
          ) : (
            <>
              <p className="xs" style={{ color: "#00f0ff" }}>{copy.queueComplete}</p>
              <h2 className="d d-md" style={{ marginTop: "0.5rem" }}>{copy.allCaughtUp}</h2>
              <p className="sm mute" style={{ margin: "0.75rem auto 1.25rem", maxWidth: "36rem" }}>
                You have {queueState.totalSavedCount} saved {queueState.totalSavedCount === 1 ? "word" : "words"} in your notebook and none are due right now.
              </p>
              <div style={{ display: "flex", justifyContent: "center", gap: "0.75rem", flexWrap: "wrap" }}>
                <Link className="btn btn-primary" to="/vocabulary">{copy.browseSaved}</Link>
                <Link className="btn" to="/learn/map">{copy.returnToLessons}</Link>
              </div>
            </>
          )}
        </div>
      )}

      {showSummary && (
        <div className="card" style={{ padding: "2rem" }} data-testid="vocab-review-summary">
          <p className="xs" style={{ color: "#00f0ff" }}>{copy.sessionComplete}</p>
          <h2 className="d d-md" style={{ marginTop: "0.5rem" }}>{copy.sessionSummary}</h2>
          <p className="sm mute" style={{ marginTop: "0.5rem" }}>
            You reviewed <strong>{reviewedCount}</strong> {reviewedCount === 1 ? "card" : "cards"} in this session.
          </p>

          {lastScheduleFeedback && (
            <div style={{ marginTop: "1rem" }}>
              <StatusBanner kind="info">
                <span>
                  <strong>{lastScheduleFeedback.word}:</strong> {lastScheduleFeedback.summary}
                </span>
              </StatusBanner>
            </div>
          )}

          <div
            style={{
              display: "grid",
              gridTemplateColumns: "repeat(auto-fit, minmax(120px, 1fr))",
              gap: "0.75rem",
              margin: "1.25rem 0",
            }}
          >
            <div className="card" style={{ padding: "0.85rem", textAlign: "center" }}>
              <div className="xs mute">{copy.again}</div>
              <div className="d d-md" data-testid="summary-again">{ratingCounts.again}</div>
            </div>
            <div className="card" style={{ padding: "0.85rem", textAlign: "center" }}>
              <div className="xs mute">{copy.hard}</div>
              <div className="d d-md" data-testid="summary-hard">{ratingCounts.hard}</div>
            </div>
            <div className="card" style={{ padding: "0.85rem", textAlign: "center" }}>
              <div className="xs mute">{copy.good}</div>
              <div className="d d-md" data-testid="summary-good">{ratingCounts.good}</div>
            </div>
            <div className="card" style={{ padding: "0.85rem", textAlign: "center" }}>
              <div className="xs mute">{copy.easy}</div>
              <div className="d d-md" data-testid="summary-easy">{ratingCounts.easy}</div>
            </div>
          </div>

          <div style={{ display: "flex", gap: "0.75rem", flexWrap: "wrap" }}>
            <Link className="btn btn-primary" to="/vocabulary" onClick={clearStoredReviewSummary}>{copy.backToNotebook}</Link>
            <Link className="btn" to="/learn/map" onClick={clearStoredReviewSummary}>{copy.returnToLessons}</Link>
          </div>
        </div>
      )}

      {queueState.status === "ready" && queueState.items.length > 0 && currentIndex < queueState.items.length && (() => {
        const card = queueState.items[currentIndex];
        if (!card) return null;
        return (
          <div style={{ display: "grid", gap: "1rem" }}>
            {lastScheduleFeedback && (
              <StatusBanner kind="info">
                <span data-testid="next-schedule-feedback">
                  <strong>{lastScheduleFeedback.word}:</strong> {lastScheduleFeedback.summary}
                </span>
              </StatusBanner>
            )}

            {submitError && (
              <StatusBanner kind="error">
                <p>{submitError}</p>
                {failedRating && (
                  <button
                    className="btn"
                    type="button"
                    disabled={submitting}
                    onClick={() => void submitRating(card, failedRating)}
                  >
                    Retry
                  </button>
                )}
              </StatusBanner>
            )}

            <article className="card" style={{ padding: "1.75rem" }} data-testid="vocab-flashcard">
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "1rem", flexWrap: "wrap", gap: "0.5rem" }}>
                <span className="xs gold">
                  CARD {currentIndex + 1} OF {queueState.items.length}
                </span>
                <span className="pill">{card.partOfSpeech}</span>
              </div>

              <h2 className="d-lg" style={{ marginBottom: "0.75rem" }}>{card.word}</h2>

              {card.context?.contextText && (
                <blockquote
                  className="sm mute"
                  style={{
                    borderLeft: "3px solid #00f0ff",
                    paddingLeft: "0.85rem",
                    margin: "0 0 1.25rem 0",
                  }}
                >
                  {card.context.contextText}
                </blockquote>
              )}

              {!flipped ? (
                <div style={{ marginTop: "1.5rem" }}>
                  <button
                    className="btn btn-primary"
                    type="button"
                    onClick={() => setFlipped(true)}
                  >
                    {copy.flipCard}
                  </button>
                </div>
              ) : (
                <div style={{ marginTop: "1.25rem", borderTop: "1px solid rgba(255,255,255,0.12)", paddingTop: "1.25rem" }} data-testid="vocab-flashcard-back">
                  <div style={{ marginBottom: "1rem" }}>
                    <p className="xs" style={{ color: "#00f0ff" }}>{copy.vietnameseMeaning}</p>
                    <p className="vocab-review-meaning" lang="vi" style={{ marginTop: "0.25rem" }}>{card.meaningVi}</p>
                  </div>

                  {card.ipa && (
                    <div style={{ marginBottom: "0.75rem" }}>
                      <p className="xs mute">IPA</p>
                      <p className="sm">{card.ipa}</p>
                    </div>
                  )}

                  {card.exampleEn && (
                    <div style={{ marginBottom: "0.75rem" }}>
                      <p className="xs mute">{copy.example}</p>
                      <p className="sm">{card.exampleEn}</p>
                      {card.exampleVi && <p className="xs mute">{card.exampleVi}</p>}
                    </div>
                  )}

                  {card.note && (
                    <div style={{ marginBottom: "1rem" }}>
                      <p className="xs mute">{copy.personalNote}</p>
                      <p className="sm">{card.note}</p>
                    </div>
                  )}

                  <div style={{ marginTop: "1.25rem" }}>
                    <p className="xs gold" style={{ marginBottom: "0.65rem" }}>{copy.recallPrompt}</p>
                    <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(120px, 1fr))", gap: "0.65rem" }}>
                      {RATING_OPTIONS.map((opt) => (
                        <button
                          key={opt.rating}
                          className={opt.rating === "good" ? "btn btn-primary" : "btn"}
                          type="button"
                          disabled={submitting}
                          onClick={() => void submitRating(card, opt.rating)}
                        >
                          <span>{opt.label}</span>
                        </button>
                      ))}
                    </div>
                  </div>
                </div>
              )}
            </article>
          </div>
        );
      })()}
    </section>
  );
}
