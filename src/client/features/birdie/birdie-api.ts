import { request } from "../../shared/api";

export type BirdieContext =
  | { type: "FREE_CHAT" }
  | { type: "QUESTION_REVIEW"; id: string; attemptId: string };

export type BirdieMessage = { role: "user" | "assistant"; content: string };

export type BirdieRequest = {
  message: string;
  history?: BirdieMessage[];
} & (
  | { action: "EXPLAIN_CONTENT"; context: Extract<BirdieContext, { type: "FREE_CHAT" }> }
  | { action: "EXPLAIN_MISTAKE"; context: Extract<BirdieContext, { type: "QUESTION_REVIEW" }> }
  | { action: "SUGGEST_PRACTICE"; context: BirdieContext }
);

export interface BirdieResponse {
  answer: string;
  examples: { english: string; vietnamese: string }[];
  keyTakeaway: string;
  relatedConcepts: string[];
  recommendedLessonIds: string[];
  evidenceRefs: string[];
  followUpQuestions: string[];
}

export async function readBirdieAvailability(signal?: AbortSignal): Promise<boolean> {
  const { data } = await request<{ available: boolean }>("GET", "/availability", undefined, {
    api: "birdie",
    signal,
  });
  return data.available === true;
}

export async function askBirdie(body: BirdieRequest, signal?: AbortSignal): Promise<BirdieResponse> {
  const { data } = await request<BirdieResponse>("POST", "/chat", body, { api: "birdie", signal });
  return data;
}
