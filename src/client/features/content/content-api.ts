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
export const createQuestion = (lessonId: string, body: QuestionWrite) =>
  request<AuthoringQuestion>("POST", `/admin/lessons/${enc(lessonId)}/questions`, body);
export const updateQuestion = (id: string, body: QuestionWrite) => request<AuthoringQuestion>("PATCH", `/admin/questions/${enc(id)}`, body);
export const deleteQuestion = (id: string) => request<void>("DELETE", `/admin/questions/${enc(id)}`);
export const publishLesson = (id: string) => request<Lesson>("POST", `/admin/lessons/${enc(id)}/publish`);
export const archiveLesson = (id: string) => request<Lesson>("POST", `/admin/lessons/${enc(id)}/archive`);
