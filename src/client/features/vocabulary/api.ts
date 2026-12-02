import { request, type ApiResult } from "../../shared/api";
import type { SaveVocabularyInput, VocabularyItem, VocabularyListResponse } from "./types";

export function saveVocabulary(input: SaveVocabularyInput): Promise<ApiResult<VocabularyItem>> {
  return request<VocabularyItem>("POST", "/vocabulary", input);
}

export function listVocabulary(filters?: { lessonId?: string; q?: string }): Promise<ApiResult<VocabularyListResponse>> {
  const params = new URLSearchParams();
  if (filters?.lessonId) params.set("lesson_id", filters.lessonId);
  if (filters?.q?.trim()) params.set("q", filters.q.trim());
  const suffix = params.toString() ? `?${params.toString()}` : "";
  return request<VocabularyListResponse>("GET", `/vocabulary${suffix}`);
}

export function getVocabularyDetail(vocabularyId: string): Promise<ApiResult<VocabularyItem>> {
  return request<VocabularyItem>("GET", `/vocabulary/${encodeURIComponent(vocabularyId)}`);
}

export function deleteVocabulary(vocabularyId: string): Promise<ApiResult<void>> {
  return request<void>("DELETE", `/vocabulary/${encodeURIComponent(vocabularyId)}`);
}
