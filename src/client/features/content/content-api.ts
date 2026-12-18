import { ApiError, AUTH_UNAUTHORIZED_EVENT, request, type ApiResult } from "../../shared/api";
import type { AuthoringQuestion, Lesson, LessonDetail, LessonStatus, LessonSummary, LessonWrite, MediaUploadRole, QuestionWrite, Teaching } from "./types";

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

export const listLessonTeachings = (lessonId: string) =>
  request<Teaching[]>("GET", `/admin/lessons/${enc(lessonId)}/teachings`);
export const deleteTeaching = (lessonId: string, teachingId: string, baseRevision?: number) =>
  request<void>(
    "DELETE",
    `/admin/lessons/${enc(lessonId)}/teachings/${enc(teachingId)}${baseRevision === undefined ? "" : "?" + new URLSearchParams({ baseRevision: String(baseRevision) })}`,
  );
export async function uploadDraftMedia(
  lessonId: string,
  file: File,
  role: MediaUploadRole,
  description?: string,
): Promise<ApiResult<MediaCandidate>> {
  const form = new FormData();
  form.append("file", file);
  form.append("role", role);
  if (description && description.trim() !== "") {
    form.append("description", description.trim());
  }
  let response: Response;
  try {
    response = await fetch(`/api/v1/admin/lessons/${enc(lessonId)}/media-assets`, {
      method: "POST",
      credentials: "include",
      headers: { Accept: "application/json" },
      body: form,
    });
  } catch {
    throw new ApiError(0, "NETWORK_ERROR", "Cannot reach the server. Check your connection and try again. Your input has been kept.");
  }
  let json: unknown;
  try {
    json = await response.json();
  } catch {
    throw new ApiError(response.status >= 500 ? 0 : response.status, "NETWORK_ERROR", "Cannot reach the server. Check your connection and try again. Your input has been kept.");
  }
  if (!response.ok) {
    const err = (json as { error?: { code?: string; message?: string; fields?: Record<string, string>; requestId?: string } } | null)?.error;
    if (response.status === 401 && typeof window !== "undefined") {
      window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT));
    }
    throw new ApiError(
      response.status,
      err?.code ?? `HTTP_${response.status}`,
      err?.message ?? "Could not upload media.",
      err?.fields ?? {},
      err?.requestId,
    );
  }
  return json as ApiResult<MediaCandidate>;
}
export const getDraftDefinition = (id: string) => request<DraftDefinition>("GET", `/admin/lessons/${enc(id)}/draft-definition`);
export const patchDraftDefinition = (id: string, baseRevision: number, changes: { groups?: DraftGroup[]; teachings?: TeachingDraft[] }) =>
  request<DraftDefinition>("PUT", `/admin/lessons/${enc(id)}/draft-definition`, { baseRevision, changes });
export const listDraftMedia = (id: string) => request<MediaCandidate[]>("GET", `/admin/lessons/${enc(id)}/media-candidates`);
export const listTrainingMaps = (toeicPart: number) => request<TrainingMap[]>("GET", `/admin/world/maps?toeicPart=${toeicPart}`);
export const publishLessonRevision = (id: string, baseRevision: number, mapId: string, locationId: string) =>
  request<{ lessonId: string; version: number }>("POST", `/admin/lessons/${enc(id)}/publish-revision`, { baseRevision, mapId, locationId });
