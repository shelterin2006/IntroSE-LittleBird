import { request } from "../../shared/api";
import type { AttemptResult, QuestionGroup, SavedAnswer } from "../lessons/types";
import type { PlaybackPolicy } from "../lessons/AudioPlayer";

export interface MockForm {
  id: string;
  title: string;
  scope: "mock_full" | "mock_partial";
  parts: number[];
  questionCount: number;
  limitSeconds: number;
}

interface SessionBase {
  id: string;
  form: MockForm;
  deadlineAt: string;
  serverNow: string;
}
export interface ActiveSession extends SessionBase {
  status: "in_progress";
  groups: QuestionGroup[];
  answers: SavedAnswer[];
  position: number;
  playbackPolicy: PlaybackPolicy;
}
export type MockSession = ActiveSession | (SessionBase & { status: "submitted" });
export interface MockResult {
  form: MockForm;
  groups: QuestionGroup[];
  grade: AttemptResult;
  scores: { status: "available" | "unavailable"; listening?: number; reading?: number; total?: number };
}
export interface SaveInput { answer?: SavedAnswer; position?: number }
const api = "/mock-exams";
const session = (id: string) => `${api}/attempts/${encodeURIComponent(id)}`;
export interface MockLobbyData {
  forms: MockForm[];
  active: { id: string; formId: string } | null;
  level?: number;
  requiredLevel?: number;
  exp?: number;
  requiredExp?: number;
  unlocked?: boolean;
}
export const lobby = () => request<MockLobbyData>("GET", api);
export const start = (form: string) => request<MockSession>("POST", `${api}/${encodeURIComponent(form)}/attempts`);
export const read = (id: string) => request<MockSession>("GET", session(id));
export const save = (id: string, input: SaveInput) => request<MockSession>("PATCH", `${session(id)}/answers`, input);
export const submit = (id: string, input: { expiry: true } | { unanswered: number[] }) => request<MockSession>("POST", `${session(id)}/submit`, input);
export const result = (id: string) => request<MockResult>("GET", `${session(id)}/result`);
export const birdie = (id: string, questionId: string) => request<{ explanation: string }>("POST", `${session(id)}/birdie`, { questionId });
export const mockLobbyPath = "/learn/diagnosis?view=mock-tests";
export const mockPath = "/learn/mock-exams";
export const attemptPath = (id: string) => `${mockPath}/attempts/${encodeURIComponent(id)}`;
