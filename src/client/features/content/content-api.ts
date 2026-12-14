import { request } from "../../shared/api";
import type { AuthoringQuestion, Lesson, LessonDetail, LessonStatus, LessonSummary, LessonWrite, QuestionWrite } from "./types";

const enc = encodeURIComponent;

export function listLessons(params: { page: number; pageSize: number; status?: LessonStatus }) {
  const query = new URLSearchParams({ page: String(params.page), pageSize: String(params.pageSize) });
  if (params.status) query.set("status", params.status);
  return request<LessonSummary[]>("GET", `/admin/lessons?${query.toString()}`);
}

export const getLesson = (id: string) => request<LessonDetail>("GET", `/admin/lessons/${enc(id)}`);
export const createLesson = (body: LessonWrite) => request<Lesson>("POST", "/admin/lessons", body);
export const updateLesson = (id: string, body: Partial<LessonWrite>) => request<Lesson>("PATCH", `/admin/lessons/${enc(id)}`, body);
export const deleteLesson = (id: string) => request<void>("DELETE", `/admin/lessons/${enc(id)}`);
export const createQuestion = (lessonId: string, body: QuestionWrite, baseRevision?: number) =>
  request<AuthoringQuestion>("POST", `/admin/lessons/${enc(lessonId)}/questions`, { ...body, baseRevision });
export const updateQuestion = (id: string, body: QuestionWrite, baseRevision?: number) =>
  request<AuthoringQuestion>("PATCH", `/admin/questions/${enc(id)}`, { ...body, baseRevision });
export const deleteQuestion = (id: string, baseRevision?: number) =>
  request<void>("DELETE", `/admin/questions/${enc(id)}${baseRevision === undefined ? "" : "?" + new URLSearchParams({ baseRevision: String(baseRevision) })}`);
export const publishLesson = (id: string) => request<Lesson>("POST", `/admin/lessons/${enc(id)}/publish`);
export const archiveLesson = (id: string) => request<Lesson>("POST", `/admin/lessons/${enc(id)}/archive`);

export interface TeachingDraft {
  id?: string;
  kind: string;
  title: string;
  body: string;
  position: number;
  displayPhase: "before" | "after" | "both";
}
export interface GroupResource { id: string; version: number; role: string; position: number }
export interface DraftGroup { id: string; version: number; toeicPart: number; format: string; questionIds: string[]; resources: GroupResource[]; questionVersion?: number }
export interface DraftDefinition { id: string; revision: number; composition: string; toeicPart: number; groups: DraftGroup[]; teachings: TeachingDraft[] }
export interface MediaCandidate { id: string; version: number; kind: string; role: string; description?: string }
export interface TrainingMap { id: string; title: string; slug: string; locations: { id: string; title: string }[] }

export const getDraftDefinition = (id: string) => request<DraftDefinition>("GET", `/admin/lessons/${enc(id)}/draft-definition`);
export const patchDraftDefinition = (id: string, baseRevision: number, changes: { groups?: DraftGroup[]; teachings?: TeachingDraft[] }) =>
  request<DraftDefinition>("PUT", `/admin/lessons/${enc(id)}/draft-definition`, { baseRevision, changes });
export const listDraftMedia = (id: string) => request<MediaCandidate[]>("GET", `/admin/lessons/${enc(id)}/media-candidates`);
export const listTrainingMaps = (toeicPart: number) => request<TrainingMap[]>("GET", `/admin/world/maps?toeicPart=${toeicPart}`);
export const publishLessonRevision = (id: string, baseRevision: number, mapId: string, locationId: string) =>
  request<{ lessonId: string; version: number }>("POST", `/admin/lessons/${enc(id)}/publish-revision`, { baseRevision, mapId, locationId });
