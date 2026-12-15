import { request } from "../../shared/api";

export type BirdieContext =
  | { type: "FREE_CHAT" }
  | { type: "QUESTION_REVIEW"; id: string; attemptId: string };

export type BirdieSourceContext =
  | { type: "LESSON_TEACHING"; id: string }
  | Extract<BirdieContext, { type: "QUESTION_REVIEW" }>;

export type BirdieMessage = { role: "user" | "assistant"; content: string };

export type BirdieRequest = {
  message: string;
  history?: BirdieMessage[];
} & (
  | { action: "EXPLAIN_CONTENT"; context: Extract<BirdieContext, { type: "FREE_CHAT" }> }
  | { action: "EXPLAIN_WITH_SOURCES"; context: BirdieSourceContext }
  | { action: "EXPLAIN_MISTAKE"; context: Extract<BirdieContext, { type: "QUESTION_REVIEW" }> }
);

export interface BirdieResponse {
  answer: string;
  examples: { english: string; vietnamese: string }[];
  keyTakeaway: string;
  relatedConcepts: string[];
  evidenceRefs: string[];
  sources?: { id: string; title: string }[];
  followUpQuestions: string[];
}

export interface BirdieQuota { limitTokens: number; remainingTokens: number; resetsAt: string }
export interface BirdieAvailability { available: boolean; quota?: BirdieQuota; knowledgeAvailable?: boolean }

export async function readBirdieStatus(signal?: AbortSignal): Promise<BirdieAvailability> {
  const { data } = await request<BirdieAvailability>("GET", "/availability", undefined, { api: "birdie", signal });
  return data;
}
export async function readBirdieAvailability(signal?: AbortSignal): Promise<boolean> {
  return (await readBirdieStatus(signal)).available === true;
}

export async function askBirdie(body: BirdieRequest, signal?: AbortSignal): Promise<BirdieResponse> {
  const { data } = await request<BirdieResponse>("POST", "/chat", body, { api: "birdie", signal });
  return data;
}
