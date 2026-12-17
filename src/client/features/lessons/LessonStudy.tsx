import { BirdieWidget } from "../birdie/BirdieWidget";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router";
import { ApiError, describeError, type RequestScope } from "../../shared/api";
import { localizedTeachingKindLabel } from "../../shared/content-i18n";
import { useContentLanguage, type ContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { getLesson, getPracticeSet, prepareLesson, preparePracticeSet, startPreparedLesson, startPreparedPracticeSet } from "./lesson-api";
import { QuestionGroup } from "./QuestionGroup";
import { prepareMedia, releaseMedia, type Preparation, type ReadyMedia } from "./media-readiness";
import { handOffMedia } from "./prepared-attempt-media";
import type { Lesson, Teaching } from "./types";
import { SaveVocabularyModal } from "../vocabulary/SaveVocabularyModal";
import { canSaveVocabularyInContext } from "../vocabulary/validation";
import { QuestCheckpointNotice } from "../quests/quest-checkpoint-notice";
import { getMapDefinition } from "../world/maps/registry";
import { sectorForPart, sectorPath } from "../world/sectors";

type LoadState = { status: "loading" } | { status: "error"; message: string } | { status: "ready"; lesson: Lesson };

function TeachingStack({ teachings, lang, heading: Heading }: { teachings: Teaching[]; lang: ContentLanguage; heading: "h2" | "h3" }) {
  return (
    <div className="teaching-stack">
      {teachings.map((section) => (
        <article key={section.id} className={`card teaching-card${section.kind === "tips_tricks" ? " is-tips" : ""}`}>
          <span className={`pill ${section.kind === "tips_tricks" ? "gold" : "listen"}`}>{localizedTeachingKindLabel(section.kind, lang)}</span>
          <Heading>{section.title}</Heading>
          <p style={{ whiteSpace: "pre-wrap" }}>{section.body}</p>
        </article>
      ))}
    </div>
  );
}

export function LessonStudy({ enableQuestNotice = false }: { enableQuestNotice?: boolean } = {}) {
  const { pathname, search } = useLocation();
  return <LessonBriefing key={pathname + search} enableQuestNotice={enableQuestNotice} />;
}

function LessonBriefing({ enableQuestNotice }: { enableQuestNotice: boolean }) {
  const { lessonId = "", locationId, practicePlacementId } = useParams();
  const { lang } = useContentLanguage();
  const navigate = useNavigate();
  const [query] = useSearchParams();
  const placementId = query.get("placementId") ?? undefined;
  const backMapId = query.get("mapId") ?? undefined;
  const backLocationId = locationId ?? query.get("locationId") ?? undefined;
  const cache = useRef(new Map<string, ReadyMedia>());
  const startScope = useRef<RequestScope>(null);
  useLayoutEffect(() => {
    const controller = new AbortController();
    startScope.current = { signal: controller.signal, isCurrent: () => !controller.signal.aborted };
    return () => controller.abort();
  }, []);
  const [prepared, setPrepared] = useState<Preparation>();
  const [preparationError, setPreparationError] = useState("");
  const [progress, setProgress] = useState({ loaded: 0, total: 0 });
  const [retry, setRetry] = useState(0);
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [starting, setStarting] = useState(false);
  const [startError, setStartError] = useState("");
  const [saveModalOpen, setSaveModalOpen] = useState(false);
  const [savedNotice, setSavedNotice] = useState("");
  const allowSaveVocab = canSaveVocabularyInContext("practice_lesson");
  const attemptKey = `littlebird:lesson:${lessonId}:attempt`;
  const activeAttempt = practicePlacementId ? null : sessionStorage.getItem(attemptKey);
  const load = useCallback(async () => {
    setState((current) => (current.status === "ready" ? current : { status: "loading" }));
    try {
      const { data: lesson } = await (locationId && practicePlacementId
        ? getPracticeSet(locationId, practicePlacementId)
        : getLesson(lessonId, placementId));
      setState({ status: "ready", lesson });
    } catch (error) {
      setState({ status: "error", message: describeError(error) });
    }
  }, [lessonId, placementId, locationId, practicePlacementId, lang]);
  useEffect(() => void load(), [load]);

  const targetId = state.status === "ready" ? state.lesson.id : undefined;
  const version = state.status === "ready" && state.lesson.groups.length > 0 ? state.lesson.version : undefined;

  useEffect(() => {
    const resources = cache.current;
    return () => { if (cache.current === resources) releaseMedia(resources); };
  }, [version]);

  useEffect(() => {
    setPrepared(undefined);
    setPreparationError("");
    setProgress({ loaded: 0, total: 0 });
    if (version === undefined || targetId === undefined) return;
    const controller = new AbortController();
    const signal = controller.signal;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const preparation = locationId && practicePlacementId
      ? preparePracticeSet(locationId, practicePlacementId)
      : prepareLesson(lessonId, placementId);
    void preparation.then(async ({ data }) => {
      signal.throwIfAborted();
      if (data.target.kind !== "lesson" || data.target.id !== targetId || data.target.version !== version || data.activityKind !== "question") {
        throw new ApiError(409, "STALE_VERSION", "The lesson changed. Refresh before starting.");
      }
      await prepareMedia(data.resources, data.limits, cache.current, signal, (loaded, total) => setProgress({ loaded, total }));
      signal.throwIfAborted();
      setPrepared(data);
      const expiration = Math.min(...data.resources.map(({ expiresAt }) => expiresAt ? Date.parse(expiresAt) : Infinity));
      if (Number.isFinite(expiration)) {
        timer = setTimeout(() => {
          setPrepared(undefined);
          setPreparationError("Media authorization expired. Retry preparation.");
        }, Math.max(0, expiration - Date.now()));
      }
    }).catch((error: unknown) => {
      if (!signal.aborted) setPreparationError(describeError(error));
    });
    return () => {
      controller.abort();
      if (timer !== undefined) clearTimeout(timer);
    };
  }, [lessonId, placementId, locationId, practicePlacementId, targetId, version, retry]);

  async function begin() {
    const scope = startScope.current;
    if (!scope?.isCurrent() || starting || !prepared || prepared.target.id !== targetId || prepared.target.version !== version) return;
    if (prepared.resources.some(({ expiresAt }) => expiresAt !== undefined && !(Date.parse(expiresAt) > Date.now()))) {
      setPrepared(undefined);
      setPreparationError("Media authorization expired. Retry preparation.");
      return;
    }
    setStarting(true);
    setStartError("");
    try {
      const { data: attempt } = await (locationId && practicePlacementId
        ? startPreparedPracticeSet(locationId, practicePlacementId, prepared.target.id, prepared.target.version, scope)
        : startPreparedLesson(lessonId, prepared.target.version, placementId, scope));
      if (!scope.isCurrent()) return;
      if (!practicePlacementId) sessionStorage.setItem(attemptKey, attempt.id);
      handOffMedia(attempt.id, cache.current);
      cache.current = new Map();
      navigate(`/learn/attempts/${attempt.id}`);
    } catch (error) {
      if (!scope.isCurrent()) return;
      setStartError(describeError(error));
      if (error instanceof ApiError && error.code === "STALE_VERSION") {
        setPrepared(undefined);
        void load();
      }
      setStarting(false);
    }
  }

  if (state.status === "loading") return <WorldLoadingScreen label="Loading gig briefing…" />;
  if (state.status === "error") return <StatusBanner kind="error">
    <span>{state.message}</span>
    <button className="btn btn-small" onClick={() => void load()}>Retry</button>
  </StatusBanner>;
  const districtZoneTitle = backMapId
    ? getMapDefinition(backMapId)?.zones.find((zone) => zone.part === state.lesson.toeicPart)?.title
    : undefined;
  const backLabel = districtZoneTitle ?? sectorForPart(state.lesson.toeicPart)?.name ?? "the map";
  return (
    <section>
      <Link to={sectorPath(state.lesson.toeicPart, backLocationId, backMapId)}>Back to {backLabel}</Link>
      {enableQuestNotice && lessonId && <QuestCheckpointNotice lessonId={lessonId} />}
      <div className="lesson-study-header">
        <div><p className="xs gold">Gig briefing · Part {state.lesson.toeicPart} · {state.lesson.skill}</p><h1 className="d d-lg">{state.lesson.title}</h1><p>{state.lesson.description}</p></div>
        {(allowSaveVocab || state.lesson.groups.length > 0) && (
          <div className="actions lesson-start-actions">
            {allowSaveVocab && (
              <button className="cb sm" type="button" onClick={() => setSaveModalOpen(true)}>Save Word</button>
            )}
            {state.lesson.groups.length > 0 && (
              <>
                {activeAttempt && <Link className="btn" to={`/learn/attempts/${activeAttempt}`}>Resume active attempt</Link>}
                <button className="cb gold" disabled={starting || !prepared} onClick={() => void begin()}>{starting ? "Starting…" : "Accept gig"}</button>
              </>
            )}
          </div>
        )}
      </div>
      {savedNotice && <p className="vocab-saved-toast sm" role="status">{savedNotice}</p>}
      {version !== undefined && preparationError && <StatusBanner kind="error">
        <span>{preparationError}</span>
        <div className="inline-actions">
          <button type="button" onClick={() => setRetry((value) => value + 1)}>Retry preparation</button>
          <button type="button" onClick={() => void load()}>Refresh lesson</button>
        </div>
      </StatusBanner>}
      {version !== undefined && !prepared && !preparationError &&
        <div className="media-wait" role="status" aria-live="polite">
          <div className="media-wait-panel panel"><span className="media-wait-spinner" aria-hidden="true" />
            <h2>Preparing your gig</h2><p>{progress.total ? `Checking media: ${progress.loaded} of ${progress.total} ready` : "Loading lesson media..."}</p>
          </div>
        </div>}
      {startError && <StatusBanner kind="error">{startError}</StatusBanner>}
      {!starting && <BirdieWidget key={state.lesson.id} context={{ type: "LESSON_TEACHING", id: state.lesson.id }} />}
      {state.lesson.tutorial && (
        <section className="lesson-tutorial" aria-labelledby="lesson-tutorial-heading">
          <p className="xs gold">{lang === "vi" ? "Đọc trước khi nhận gig" : "Read before you accept the gig"}</p>
          <h2 className="d" id="lesson-tutorial-heading">{state.lesson.tutorial.title}</h2>
          {state.lesson.tutorial.description && <p>{state.lesson.tutorial.description}</p>}
          <TeachingStack teachings={state.lesson.tutorial.teachings} lang={lang} heading="h3" />
        </section>
      )}
      {state.lesson.teachings && state.lesson.teachings.length > 0 && (
        <TeachingStack teachings={state.lesson.teachings} lang={lang} heading="h2" />
      )}
      {state.lesson.groups.length > 0 && <div className="preview-notice" role="note">Preview only. Start the attempt to load protected resources and save answers.</div>}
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
