import type { Preparation } from "./media-readiness";
import { request } from "../../shared/api";
import type { AttemptPublic, AttemptResult, Lesson, LessonSummary, SavedAnswer } from "./types";

const enc = encodeURIComponent;

export function listLessons(page = 1, pageSize = 20, toeicPart?: number) {
  const query = new URLSearchParams({ page: String(page), pageSize: String(pageSize) });
  if (toeicPart) query.set("toeicPart", String(toeicPart));
  return request<LessonSummary[]>("GET", `/lessons?${query.toString()}`);
}

export const getLesson = (lessonId: string, placementId?: string) =>
  request<Lesson>("GET", `/lessons/${enc(lessonId)}${placementId ? "?" + new URLSearchParams({ placementId }) : ""}`);
export const startAttempt = (lessonId: string) => request<AttemptPublic>("POST", `/lessons/${enc(lessonId)}/attempts`, {});
export const resolveTrainingZone = (mapSlug: string, part: number) =>
  request<{ locationId: string | null }>("GET", `/maps/${enc(mapSlug)}/training-zones/${part}`);
export type PracticePlacement = LessonSummary & { placementId: string };
const practicePath = (locationId: string) => `/map-locations/${enc(locationId)}/practice-sets`;
export const listPracticeSets = (locationId: string) => request<PracticePlacement[]>("GET", practicePath(locationId));
export const startPracticeSet = (locationId: string, placementId: string) =>
  request<AttemptPublic>("POST", `${practicePath(locationId)}/${enc(placementId)}/attempts`, {});
export const startSampleDiagnostic = (listeningLessonId: string, readingLessonId: string) =>
  request<AttemptPublic>("POST", "/diagnostics/sample/attempts", { listeningLessonId, readingLessonId });
export const getAttempt = (attemptId: string) => request<AttemptPublic>("GET", `/attempts/${enc(attemptId)}`);
export const readAttemptReward = (attemptId: string) =>
  request<{ attemptId: string; expAwarded: number }>("GET", `/attempts/${enc(attemptId)}/reward`);
export const saveAnswer = (attemptId: string, questionId: string, selectedOptionId: string) =>
  request<SavedAnswer>("PUT", `/attempts/${enc(attemptId)}/answers/${enc(questionId)}`, { selectedOptionId });
export const submitAttempt = (attemptId: string) => request<AttemptResult>("POST", `/attempts/${enc(attemptId)}/submit`, {});

export const prepareLesson = (lessonId: string, placementId?: string) =>
  request<Preparation>("GET", `/lessons/${enc(lessonId)}/preflight${placementId ? "?" + new URLSearchParams({ placementId }) : ""}`);
export const startPreparedLesson = (lessonId: string, version: number, placementId?: string) =>
  request<AttemptPublic>("POST", `/lessons/${enc(lessonId)}/prepared-attempts`, { targetId: lessonId, version, placementId });

export const prepareNexus = () => request<Preparation>("GET", "/diagnostics/nexus/preflight");
export const startPreparedNexus = (targetId: string, version: number) =>
  request<AttemptPublic>("POST", "/diagnostics/nexus/attempts", { targetId, version });
