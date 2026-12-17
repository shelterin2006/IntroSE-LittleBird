// Mirrors src/specs/002-fg02-content-management/contracts/http.md (admin authoring DTOs).

export type LessonStatus = "draft" | "published" | "archived";
export type Skill = "listening" | "reading";

export interface Lesson {
  id: string;
  slug: string;
  title: string;
  description: string;
  toeicPart: number;
  skill: Skill;
  status: LessonStatus;
  version: number;
  createdBy: string;
  publishedAt?: string;
  archivedAt?: string;
  createdAt: string;
  updatedAt: string;
}

export interface LessonSummary extends Lesson {
  questionCount: number;
}

export interface Option {
  id: string;
  label: string;
  text: string;
}

export interface AuthoringQuestion {
  id: string;
  lessonId: string;
  prompt: string;
  type: "single_choice";
  position: number;
  passage?: string;
  audioUrl?: string;
  explanation: string;
  options: Option[];
  correctOptionId: string;
  correctOptionLabel: string;
  createdAt: string;
  updatedAt: string;
}

export type TeachingKind = "vocabulary" | "grammar" | "tips_tricks" | "strategy" | "examples";
export type TeachingDisplayPhase = "before" | "after" | "both";

export interface Teaching {
  id: string;
  lessonId: string;
  kind: TeachingKind | string;
  title: string;
  body: string;
  displayPhase: TeachingDisplayPhase;
  position: number;
}

export type MediaUploadRole = "photo" | "audio" | "graphic";

export interface LessonDetail extends Lesson {
  questions: AuthoringQuestion[];
  draftRevision?: number;
}

export interface LessonWrite {
  slug: string;
  title: string;
  description: string;
  toeicPart: number;
  skill: Skill;
}

export interface OptionWrite {
  label: string;
  text: string;
}

export interface QuestionWrite {
  prompt: string;
  position: number;
  type: "single_choice";
  options: OptionWrite[];
  correctOptionLabel: string;
  explanation: string;
  audioUrl?: string;
  passage?: string;
}

export const OPTION_LABELS = ["A", "B", "C", "D"] as const;

export const LESSON_STATUSES: LessonStatus[] = ["draft", "published", "archived"];

/** Parts 1–4 are Listening, Parts 5–7 are Reading. */
export function expectedSkill(part: number): Skill {
  return part <= 4 ? "listening" : "reading";
}
