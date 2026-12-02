import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { getLesson, startAttempt } from "./lesson-api";
import { QuestionGroup } from "./QuestionGroup";
import type { Lesson } from "./types";
import { SaveVocabularyModal } from "../vocabulary/SaveVocabularyModal";
import { canSaveVocabularyInContext } from "../vocabulary/validation";
import { sectorForPart, sectorPath } from "../world/sectors";

type LoadState = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; lesson: Lesson };

export function LessonStudy() {
  const { lessonId = "" } = useParams();
  const navigate = useNavigate();
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [starting, setStarting] = useState(false);
  const [startError, setStartError] = useState("");
  const [saveModalOpen, setSaveModalOpen] = useState(false);
  const [savedNotice, setSavedNotice] = useState("");
  const allowSaveVocab = canSaveVocabularyInContext("practice_lesson");
  const activeAttempt = sessionStorage.getItem(`littlebird:lesson:${lessonId}:attempt`);
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      setState({ status: "ready", lesson: (await getLesson(lessonId)).data });
    } catch (error) {
      setState({ status: "error", message: describeError(error) });
    }
  }, [lessonId]);
  useEffect(() => void load(), [load]);

  async function begin() {
    setStarting(true);
    setStartError("");
    try {
      const attempt = (await startAttempt(lessonId)).data;
      sessionStorage.setItem(`littlebird:lesson:${lessonId}:attempt`, attempt.id);
      navigate(`/learn/attempts/${attempt.id}`);
    } catch (error) {
      setStartError(describeError(error));
      setStarting(false);
    }
  }

  if (state.status === "loading") return <StatusBanner kind="info">Loading lesson…</StatusBanner>;
  if (state.status === "error") return <StatusBanner kind="error">{state.message} <button className="btn btn-small" onClick={() => void load()}>Retry</button></StatusBanner>;
  return (
    <section>
      <Link to={sectorPath(state.lesson.toeicPart)}>Back to {sectorForPart(state.lesson.toeicPart)?.name ?? "the map"}</Link>
      <div className="lesson-study-header">
        <div><p className="xs gold">Gig briefing · Part {state.lesson.toeicPart} · {state.lesson.skill}</p><h1 className="d d-lg">{state.lesson.title}</h1><p>{state.lesson.description}</p></div>
        <div className="actions lesson-start-actions">
          {allowSaveVocab && (
            <button className="cb sm" type="button" onClick={() => setSaveModalOpen(true)}>Save Word</button>
          )}
          {activeAttempt && <Link className="btn" to={`/learn/attempts/${activeAttempt}`}>Resume active attempt</Link>}
          <button className="cb gold" disabled={starting} onClick={() => void begin()}>{starting ? "Starting…" : "Accept gig"}</button>
        </div>
      </div>
      {savedNotice && <p className="vocab-saved-toast sm" role="status">{savedNotice}</p>}
      {startError && <StatusBanner kind="error">{startError}</StatusBanner>}
      <div className="preview-notice" role="note">Preview only. Start the attempt to load protected resources and save answers.</div>
      {state.lesson.groups.map((group) => <QuestionGroup key={`${group.id}@${group.version}`} group={group} disabled />)}
      {allowSaveVocab && (
        <SaveVocabularyModal
          open={saveModalOpen}
          prefill={{
            lessonId: state.lesson.id,
            sourceType: "lesson",
            lessonTitle: state.lesson.title,
            toeicPart: state.lesson.toeicPart,
            contextText: state.lesson.description || state.lesson.title,
          }}
          onClose={() => setSaveModalOpen(false)}
          onSaved={(item) => setSavedNotice(`Saved “${item.word}” to your Vocabulary Notebook.`)}
        />
      )}
    </section>
  );
}
