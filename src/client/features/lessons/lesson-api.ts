import type { Preparation } from "./media-readiness";
import { request, type RequestScope } from "../../shared/api";
import type { AttemptPublic, AttemptResult, Lesson, LessonSummary, SavedAnswer } from "./types";

const enc = encodeURIComponent;

export function listLessons(page = 1, pageSize = 20, toeicPart?: number, scope?: RequestScope) {
  const query = new URLSearchParams({ page: String(page), pageSize: String(pageSize) });
  if (toeicPart) query.set("toeicPart", String(toeicPart));
  return request<LessonSummary[]>("GET", `/lessons?${query.toString()}`, undefined, scope);
}

export const getLesson = (lessonId: string, placementId?: string, scope?: RequestScope) =>
  request<Lesson>("GET", `/lessons/${enc(lessonId)}${placementId ? "?" + new URLSearchParams({ placementId }) : ""}`, undefined, scope);
export const startAttempt = (lessonId: string, scope?: RequestScope) => request<AttemptPublic>("POST", `/lessons/${enc(lessonId)}/attempts`, {}, scope);
export const resolveTrainingZone = (mapSlug: string, part: number) =>
  request<{ locationId: string | null }>("GET", `/maps/${enc(mapSlug)}/training-zones/${part}`);
export type PracticePlacement = LessonSummary & { placementId: string };
const practicePath = (locationId: string) => `/map-locations/${enc(locationId)}/practice-sets`;
export const listPracticeSets = (locationId: string, scope?: RequestScope) =>
  request<PracticePlacement[]>("GET", practicePath(locationId), undefined, scope);
const practicePlacementPath = (locationId: string, placementId: string) => `${practicePath(locationId)}/${enc(placementId)}`;
export const getPracticeSet = (locationId: string, placementId: string) =>
  request<Lesson>("GET", practicePlacementPath(locationId, placementId));
export const preparePracticeSet = (locationId: string, placementId: string) =>
  request<Preparation>("GET", `${practicePlacementPath(locationId, placementId)}/preflight`);
export const startPreparedPracticeSet = (locationId: string, placementId: string, targetId: string, version: number, scope?: RequestScope) =>
  request<AttemptPublic>("POST", `${practicePlacementPath(locationId, placementId)}/prepared-attempts`, { targetId, version }, scope);
export const practiceStudyPath = (locationId: string, placementId: string) => `/learn/practice-sets/${enc(locationId)}/${enc(placementId)}`;
export const startSampleDiagnostic = (listeningLessonId: string, readingLessonId: string) =>
  request<AttemptPublic>("POST", "/diagnostics/sample/attempts", { listeningLessonId, readingLessonId });
export const getAttempt = (attemptId: string, scope?: RequestScope) => request<AttemptPublic>("GET", `/attempts/${enc(attemptId)}`, undefined, scope);
export const readAttemptReward = (attemptId: string, scope?: RequestScope) =>
  request<{ attemptId: string; expAwarded: number }>("GET", `/attempts/${enc(attemptId)}/reward`, undefined, scope);
export const saveAnswer = (attemptId: string, questionId: string, selectedOptionId: string, scope?: RequestScope) =>
  request<SavedAnswer>("PUT", `/attempts/${enc(attemptId)}/answers/${enc(questionId)}`, { selectedOptionId }, scope);
export const submitAttempt = (attemptId: string, scope?: RequestScope) => request<AttemptResult>("POST", `/attempts/${enc(attemptId)}/submit`, {}, scope);

export const prepareLesson = (lessonId: string, placementId?: string) =>
  request<Preparation>("GET", `/lessons/${enc(lessonId)}/preflight${placementId ? "?" + new URLSearchParams({ placementId }) : ""}`);
export const startPreparedLesson = (lessonId: string, version: number, placementId?: string, scope?: RequestScope) =>
  request<AttemptPublic>("POST", `/lessons/${enc(lessonId)}/prepared-attempts`, { targetId: lessonId, version, placementId }, scope);

export const prepareNexus = () => request<Preparation>("GET", "/diagnostics/nexus/preflight");
export const startPreparedNexus = (targetId: string, version: number) =>
  request<AttemptPublic>("POST", "/diagnostics/nexus/attempts", { targetId, version });
