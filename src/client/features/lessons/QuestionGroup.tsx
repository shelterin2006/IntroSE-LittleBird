import { useEffect, useMemo, useRef, useState } from "react";
import { request, type RequestScope } from "../../shared/api";
import { AudioPlayer, type PlaybackPolicy } from "./AudioPlayer";
import { listeningKey } from "./listening-state";
import { ImageZoomDialog } from "./ImageZoomDialog";
import { Question } from "./Question";
import type { AnswerState, ItemFeedback, QuestionGroup as QuestionGroupType, ResourcePublic } from "./types";

interface ResourcePayload {
  data: { id: string; version: number; kind: ResourcePublic["kind"]; content: string };
}

export function orderedGroupResources(group: QuestionGroupType): ResourcePublic[] {
  // Part 6 (Text Completion) and Part 7 (Reading) imported from ETS scans include both
  // source-page images and extracted OCR text; prefer the images when present.
  const isReadingOrCloze = group.toeicPart === 6 || group.toeicPart === 7;
  const hasVisual = isReadingOrCloze && group.resources.some((r) => r.kind === "graphic" || r.kind === "photo");
  const visible = hasVisual
    ? group.resources.filter((r) => r.kind !== "passage" && r.kind !== "document")
    : group.resources;
  return [...visible].sort((a, b) => {
    if (group.toeicPart === 1 && a.kind !== b.kind) {
      if (a.kind === "photo") return -1;
      if (b.kind === "photo") return 1;
    }
    return a.order - b.order;
  });
}

function resourceURL(resource: ResourcePublic, attemptId?: string): string {
  const resolved = attemptId ? resource.accessRef.replace("{attemptId}", encodeURIComponent(attemptId)) : resource.accessRef;
  const separator = resolved.includes("?") ? "&" : "?";
  return `${resolved}${separator}version=${resource.version}`;
}

export function ResourceView({ resource, attemptId, groupId, playbackPolicy, preparedURL, createScope }: {
  resource: ResourcePublic;
  attemptId?: string;
  groupId?: string;
  preparedURL?: string;
  playbackPolicy: PlaybackPolicy;
  createScope?: () => RequestScope;
}) {
  const [revision, setRevision] = useState(0);
  const [state, setState] = useState<{ status: "loading" } | { status: "error" } | { status: "ready"; content: string }>({ status: "loading" });
  const url = resourceURL(resource, attemptId);
  const { id: resourceId, version } = resource;
  const fallback = resource.description ?? `${resource.kind} is available after the attempt starts.`;
  useEffect(() => {
    if (preparedURL) {
      setState({ status: "ready", content: preparedURL });
      return;
    }
    if (!attemptId) {
      setState({ status: "ready", content: fallback });
      return;
    }
    const controller = new AbortController();
    setState({ status: "loading" });
    if (createScope) {
      const parent = createScope();
      const scope = { signal: controller.signal, isCurrent: () => !controller.signal.aborted && parent.isCurrent() };
      const path = `/attempts/${encodeURIComponent(attemptId)}/resources/${encodeURIComponent(resourceId)}?version=${version}`;
      void request<ResourcePayload["data"]>("GET", path, undefined, scope).then((payload) => {
        if (scope.isCurrent()) setState({ status: "ready", content: payload.data.content });
      }, () => {
        if (scope.isCurrent()) setState({ status: "error" });
      });
      return () => controller.abort();
    }
    void fetch(url, { credentials: "include", headers: { Accept: "application/json" }, signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(`HTTP ${response.status}`);
        return response.json() as Promise<ResourcePayload>;
      })
      .then((payload) => { if (!controller.signal.aborted) setState({ status: "ready", content: payload.data.content }); })
      .catch((error: unknown) => {
        if (!controller.signal.aborted && !(error instanceof DOMException && error.name === "AbortError")) setState({ status: "error" });
      });
    return () => controller.abort();
  }, [attemptId, createScope, fallback, preparedURL, resourceId, revision, url, version]);

  if (state.status === "loading") return <div className="resource-state" role="status">Loading {resource.role}…</div>;
  if (state.status === "error") return <div className="resource-state resource-error status-inline" role="alert">
    <span>Could not load {resource.role}.</span>
    <button className="text-button" onClick={() => setRevision((value) => value + 1)}>Retry</button>
  </div>;
  const content = state.content;
  if (resource.kind === "audio") {
    const playable = /^(data:audio|blob:|https?:|\/)/.test(content);
    return (
      <div className="audio-resource">
        <span className="resource-label">Audio · {resource.role}</span>
        {playable ? <AudioPlayer src={content} label={resource.description || resource.role} policy={playbackPolicy} playbackKey={attemptId && groupId ? listeningKey(attemptId, groupId, resource.id, resource.version) : undefined} /> : attemptId && (
          <div className="resource-state resource-error status-inline" role="alert">
            <span>Audio is unavailable.</span>
            <button className="text-button" type="button" onClick={() => setRevision((value) => value + 1)}>Retry</button>
          </div>
        )}
      </div>
    );
  }
  if (resource.kind === "photo" || resource.kind === "graphic") {
    const viewable = /^(data:image|blob:|https?:|\/)/.test(content);
    return viewable
      ? <ImageZoomDialog src={content} label={resource.description || resource.role} onLoadError={() => setState({ status: "error" })} />
      : <div className="media-placeholder" role="img" aria-label={resource.description || resource.role}>{resource.description || resource.role}</div>;
  }
  return (
    <article className="passage-resource">
      <h3>{resource.description || resource.role}</h3>
      <p>{content}</p>
    </article>
  );
}

interface Props {
  group: QuestionGroupType;
  attemptId?: string;
  answers?: Record<string, AnswerState>;
  feedback?: ItemFeedback[];
  disabled?: boolean;
  playbackPolicy?: PlaybackPolicy;
  onAnswer?: (questionId: string, optionId: string) => void;
  onRetry?: (questionId: string) => void;
  createScope?: () => RequestScope;
}

export function QuestionGroup({ group, attemptId, answers = {}, feedback = [], disabled, playbackPolicy = "unlimited", onAnswer, onRetry, createScope }: Props) {
  const orderedResources = useMemo(() => orderedGroupResources(group), [group]);
  const orderedQuestions = useMemo(() => [...group.questions].sort((a, b) => a.position - b.position), [group.questions]);
  const heading = useRef(`group-${group.id}`);
  const reading = group.toeicPart === 6 || group.toeicPart === 7;
  return (
    <section className="question-group" data-toeic-part={group.toeicPart} aria-labelledby={heading.current}>
      <header className="question-group-header">
        <div><span className="eyebrow">Part {group.toeicPart}</span><h2 id={heading.current}>{group.format.replaceAll("_", " ")}</h2></div>
        <span className="pill">{orderedQuestions.length} question{orderedQuestions.length === 1 ? "" : "s"}</span>
      </header>
      {group.instructions && <p className="group-instructions">{group.instructions}</p>}
      {orderedResources.length > 0 && (
        <div className={`group-resources resources-${group.format.toLowerCase()}${reading ? " reading-pane" : ""}`}
          tabIndex={reading ? 0 : undefined} role={reading ? "region" : undefined}
          aria-label={reading ? "Reading materials" : undefined}>
          {orderedResources.map((resource) => <ResourceView key={`${resource.id}@${resource.version}`} resource={resource} attemptId={attemptId} groupId={group.id} playbackPolicy={playbackPolicy} createScope={createScope} />)}
        </div>
      )}
      <div className="group-questions">
        {orderedQuestions.map((question) => (
          <Question
            key={`${question.id}@${question.version}`}
            question={question}
            answer={answers[question.id]}
            feedback={feedback.find((item) => item.questionId === question.id)}
            disabled={disabled}
            onAnswer={onAnswer}
            onRetry={onRetry}
          />
        ))}
      </div>
    </section>
  );
}
