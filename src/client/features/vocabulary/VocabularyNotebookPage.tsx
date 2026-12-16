import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Link, useSearchParams } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { deleteVocabulary, getReviewQueue, getVocabularyDetail, listVocabulary } from "./api";
import type { VocabularyItem } from "./types";

type LoadState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; items: VocabularyItem[] };

type DetailState =
  | { status: "idle" }
  | { status: "loading"; vocabularyId: string }
  | { status: "error"; vocabularyId: string; message: string }
  | { status: "ready"; item: VocabularyItem };

export function VocabularyNotebookPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const activeQuery = searchParams.get("q")?.trim() ?? "";
  const selectedParam = searchParams.get("selected")?.trim() ?? "";

  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [queryInput, setQueryInput] = useState(activeQuery);
  const [detail, setDetail] = useState<DetailState>({ status: "idle" });
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [confirmDetailDelete, setConfirmDetailDelete] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [actionError, setActionError] = useState("");
  const [dueCount, setDueCount] = useState<number | null>(null);

  const loadDueCount = useCallback(async () => {
    try {
      const res = await getReviewQueue();
      if (res?.data && typeof res.data.dueCount === "number") {
        setDueCount(res.data.dueCount);
      }
    } catch {
      // Keep notebook list usable even if due count fetch fails transiently.
    }
  }, []);

  useEffect(() => {
    void loadDueCount();
  }, [loadDueCount]);

  useEffect(() => {
    setQueryInput(activeQuery);
  }, [activeQuery]);

  const loadList = useCallback(async (q: string) => {
    setState({ status: "loading" });
    setActionError("");
    try {
      const res = await listVocabulary(q ? { q } : undefined);
      setState({ status: "ready", items: res.data.items });
    } catch (error) {
      setState({ status: "error", message: describeError(error) });
    }
  }, []);

  useEffect(() => {
    void loadList(activeQuery);
  }, [activeQuery, loadList]);

  const fetchDetail = useCallback(async (vocabularyId: string) => {
    setDetail({ status: "loading", vocabularyId });
    setConfirmDetailDelete(false);
    setActionError("");
    try {
      const res = await getVocabularyDetail(vocabularyId);
      setDetail({ status: "ready", item: res.data });
    } catch (error) {
      setDetail({ status: "error", vocabularyId, message: describeError(error) });
    }
  }, []);

  useEffect(() => {
    if (!selectedParam) {
      setDetail({ status: "idle" });
      setConfirmDetailDelete(false);
      return;
    }
    void fetchDetail(selectedParam);
  }, [selectedParam, fetchDetail]);

  function selectWord(vocabularyId: string) {
    if (selectedParam === vocabularyId) {
      void fetchDetail(vocabularyId);
      return;
    }
    const next = new URLSearchParams(searchParams);
    next.set("selected", vocabularyId);
    setSearchParams(next);
  }

  function closeDetail() {
    setConfirmDetailDelete(false);
    if (selectedParam) {
      const next = new URLSearchParams(searchParams);
      next.delete("selected");
      setSearchParams(next);
    } else {
      setDetail({ status: "idle" });
    }
  }

  async function handleDelete(vocabularyId: string) {
    setDeletingId(vocabularyId);
    setActionError("");
    try {
      await deleteVocabulary(vocabularyId);
      setConfirmDeleteId(null);
      setConfirmDetailDelete(false);
      setState((prev) => {
        if (prev.status !== "ready") return prev;
        return { status: "ready", items: prev.items.filter((item) => item.vocabularyId !== vocabularyId) };
      });
      void loadDueCount();
      if (selectedParam === vocabularyId) {
        const next = new URLSearchParams(searchParams);
        next.delete("selected");
        setSearchParams(next, { replace: true });
      }
      setDetail((prev) => {
        if (prev.status === "ready" && prev.item.vocabularyId === vocabularyId) return { status: "idle" };
        if ((prev.status === "loading" || prev.status === "error") && prev.vocabularyId === vocabularyId) return { status: "idle" };
        return prev;
      });
    } catch (error) {
      setActionError(describeError(error));
    } finally {
      setDeletingId(null);
    }
  }

  function handleSearchSubmit(event: FormEvent) {
    event.preventDefault();
    const trimmed = queryInput.trim();
    const next = new URLSearchParams(searchParams);
    if (trimmed) {
      next.set("q", trimmed);
    } else {
      next.delete("q");
    }
    setSearchParams(next);
  }

  function clearSearch() {
    setQueryInput("");
    const next = new URLSearchParams(searchParams);
    next.delete("q");
    setSearchParams(next);
  }

  const selectedId =
    selectedParam ||
    (detail.status === "ready"
      ? detail.item.vocabularyId
      : detail.status === "loading" || detail.status === "error"
        ? detail.vocabularyId
        : null);

  return (
    <section className="vocab-page" aria-labelledby="vocab-notebook-heading">
      <header className="vocab-header card">
        <div>
          <p className="xs gold">MEMORY CHIP · PERSONAL VOCABULARY</p>
          <h1 className="d d-lg" id="vocab-notebook-heading">Memory Chip · Word Vault</h1>
          <p className="sm mute">
            Review words saved from your practice gigs and answer reviews, complete with Vietnamese meanings, personal notes, and original lesson context.
          </p>
          <div className="vocab-review-bar" style={{ display: "flex", alignItems: "center", gap: "0.75rem", marginTop: "0.85rem", flexWrap: "wrap" }}>
            <span className="pill" data-testid="vocab-due-badge" style={{ borderColor: "#00f0ff", color: "#00f0ff" }}>
              {dueCount === null ? "Checking due cards…" : `${dueCount} ${dueCount === 1 ? "word" : "words"} due for review`}
            </span>
            <Link className="btn btn-primary" to="/vocabulary/review">
              Start Review
            </Link>
          </div>
        </div>
        <form className="vocab-search" onSubmit={handleSearchSubmit} role="search" aria-label="Search saved vocabulary">
          <label className="visually-hidden" htmlFor="vocab-search-input">Search vocabulary</label>
          <input
            id="vocab-search-input"
            type="search"
            value={queryInput}
            onChange={(e) => setQueryInput(e.target.value)}
            placeholder="Filter by word, meaning, or note…"
          />
          <button className="cb sm" type="submit">Search</button>
          {activeQuery && <button className="cb sm" type="button" onClick={clearSearch}>Clear</button>}
        </form>
      </header>

      {actionError && (
        <StatusBanner kind="error">
          <p>{actionError}</p>
        </StatusBanner>
      )}

      {state.status === "loading" && (
        <StatusBanner kind="info">Loading your Vocabulary Notebook…</StatusBanner>
      )}

      {state.status === "error" && (
        <div className="vocab-state-card card" role="alert">
          <StatusBanner kind="error">
            <p>{state.message}</p>
            <button className="cb gold sm" type="button" onClick={() => void loadList(activeQuery)}>Retry</button>
          </StatusBanner>
        </div>
      )}

      {state.status === "ready" && state.items.length === 0 && (
        <div className="vocab-empty card">
          <p className="xs cyan">MEMORY CHIP EMPTY</p>
          <h2 className="d d-md">
            {activeQuery ? `No saved words match “${activeQuery}”` : "No saved words yet"}
          </h2>
          <p className="sm mute">
            {activeQuery
              ? "Try a different keyword or clear your search filter."
              : "Save unfamiliar words while practicing TOEIC lessons or reviewing your completed attempts to build your personal list."}
          </p>
          <div className="vocab-empty-actions">
            {activeQuery && <button className="cb sm" type="button" onClick={clearSearch}>Show all words</button>}
            <Link className="cb gold" to="/learn/map">Explore District Map</Link>
          </div>
        </div>
      )}

      {state.status === "ready" && state.items.length > 0 && (
        <div className="vocab-layout">
          <div className="vocab-list" role="list" aria-label="Saved vocabulary words">
            {state.items.map((item) => {
              const isSelected = selectedId === item.vocabularyId;
              const isConfirming = confirmDeleteId === item.vocabularyId;
              const isDeleting = deletingId === item.vocabularyId;
              const partClass = item.context && item.context.toeicPart <= 4
                ? "vocab-badge-listening"
                : "vocab-badge-reading";

              return (
                <article
                  key={item.vocabularyId}
                  role="listitem"
                  className={`vocab-card card${isSelected ? " is-selected" : ""}`}
                >
                  <div className="vocab-card-top">
                    <div className="vocab-word-group">
                      <h2 className="vocab-word">{item.word}</h2>
                      <span className="chip vocab-pos-chip">{item.partOfSpeech}</span>
                      {item.ipa && <span className="xs mute mono">{item.ipa}</span>}
                    </div>
                    {item.context && (
                      <span className={`chip ${partClass}`} title={item.context.lessonTitle}>
                        Part {item.context.toeicPart} · {item.context.lessonTitle}
                      </span>
                    )}
                  </div>

                  <p className="vocab-meaning">{item.meaningVi}</p>
                  {item.note && <p className="vocab-note sm mute">Note: {item.note}</p>}

                  <div className="vocab-card-actions">
                    <button
                      className="cb sm"
                      type="button"
                      onClick={() => selectWord(item.vocabularyId)}
                      aria-pressed={isSelected}
                    >
                      View Details
                    </button>

                    {!isConfirming ? (
                      <button
                        className="cb sm vocab-delete-btn"
                        type="button"
                        onClick={() => setConfirmDeleteId(item.vocabularyId)}
                        disabled={isDeleting}
                      >
                        Delete
                      </button>
                    ) : (
                      <div className="vocab-delete-confirm" role="group" aria-label={`Confirm delete ${item.word}`}>
                        <span className="xs vocab-danger-text">Remove?</span>
                        <button
                          className="cb sm vocab-delete-confirm-btn"
                          type="button"
                          disabled={isDeleting}
                          onClick={() => void handleDelete(item.vocabularyId)}
                        >
                          {isDeleting ? "Deleting…" : "Confirm Delete"}
                        </button>
                        <button
                          className="cb sm"
                          type="button"
                          disabled={isDeleting}
                          onClick={() => setConfirmDeleteId(null)}
                        >
                          Cancel
                        </button>
                      </div>
                    )}
                  </div>
                </article>
              );
            })}
          </div>

          <aside className="vocab-detail card" aria-label="Word details">
            {detail.status === "idle" && (
              <div className="vocab-detail-placeholder">
                <p className="xs cyan">WORD INSPECTOR</p>
                <h2 className="d d-sm">Select a saved word</h2>
                <p className="sm mute">
                  Choose any entry from your list to inspect its full source context sentence, lesson origin, and personal note.
                </p>
              </div>
            )}

            {detail.status === "loading" && (
              <StatusBanner kind="info">Loading word details…</StatusBanner>
            )}

            {detail.status === "error" && (
              <StatusBanner kind="error">
                <p>{detail.message}</p>
                <button className="cb sm" type="button" onClick={() => void fetchDetail(detail.vocabularyId)}>Retry</button>
              </StatusBanner>
            )}

            {detail.status === "ready" && (
              <div className="vocab-detail-body">
                <div className="vocab-detail-head">
                  <div>
                    <p className="xs gold">WORD DETAILS</p>
                    <h2 className="vocab-detail-word">{detail.item.word}</h2>
                    <div className="hstack vocab-detail-meta">
                      <span className="chip vocab-pos-chip">{detail.item.partOfSpeech}</span>
                      {detail.item.ipa && <span className="sm mute mono">{detail.item.ipa}</span>}
                    </div>
                  </div>
                  <button className="cb sm" type="button" onClick={closeDetail}>Close</button>
                </div>

                <dl className="vocab-detail-fields">
                  <div>
                    <dt>Vietnamese Meaning</dt>
                    <dd>{detail.item.meaningVi}</dd>
                  </div>
                  {detail.item.definitionEn && (
                    <div>
                      <dt>English Definition</dt>
                      <dd>{detail.item.definitionEn}</dd>
                    </div>
                  )}
                  <div>
                    <dt>Personal Note</dt>
                    <dd>{detail.item.note || <span className="mute">No personal note added.</span>}</dd>
                  </div>
                  {detail.item.context && (
                    <>
                      <div>
                        <dt>Source Context Sentence</dt>
                        <dd className="vocab-context-quote">“{detail.item.context.contextText}”</dd>
                      </div>
                      <div>
                        <dt>Lesson Source</dt>
                        <dd className="vocab-source-meta">
                          <span className={`chip ${detail.item.context.toeicPart <= 4 ? "vocab-badge-listening" : "vocab-badge-reading"}`}>
                            Part {detail.item.context.toeicPart}
                          </span>
                          <span>{detail.item.context.lessonTitle}</span>
                          {detail.item.context.lessonId && (
                            <Link to={`/learn/lessons/${detail.item.context.lessonId}`}>Open lesson</Link>
                          )}
                        </dd>
                      </div>
                    </>
                  )}
                </dl>

                <div className="vocab-card-actions vocab-detail-actions">
                  {!confirmDetailDelete ? (
                    <button
                      className="cb sm vocab-delete-btn"
                      type="button"
                      disabled={deletingId === detail.item.vocabularyId}
                      onClick={() => setConfirmDetailDelete(true)}
                    >
                      Delete Word
                    </button>
                  ) : (
                    <div className="vocab-delete-confirm" role="group" aria-label={`Confirm delete ${detail.item.word} from details`}>
                      <span className="xs vocab-danger-text">Remove from notebook?</span>
                      <button
                        className="cb sm vocab-delete-confirm-btn"
                        type="button"
                        disabled={deletingId === detail.item.vocabularyId}
                        onClick={() => void handleDelete(detail.item.vocabularyId)}
                      >
                        {deletingId === detail.item.vocabularyId ? "Deleting…" : "Confirm Delete"}
                      </button>
                      <button
                        className="cb sm"
                        type="button"
                        disabled={deletingId === detail.item.vocabularyId}
                        onClick={() => setConfirmDetailDelete(false)}
                      >
                        Cancel
                      </button>
                    </div>
                  )}
                </div>
              </div>
            )}
          </aside>
        </div>
      )}
    </section>
  );
}
