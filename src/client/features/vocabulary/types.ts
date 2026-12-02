export type VocabularySourceType = "lesson" | "question" | "teaching";

/** Contexts where the Save Vocabulary trigger may be evaluated. */
export type LearningContextKind =
  | "practice_lesson"
  | "attempt_review"
  | "placement_test"
  | "diagnostic"
  | "zone_trial"
  | "mock_test";

export interface VocabularyContextInput {
  attemptId?: string;
  lessonId?: string;
  questionId?: string;
  teachingId?: string;
  sourceType?: VocabularySourceType;
  contextText: string;
  lessonTitle: string;
  toeicPart: number;
}

export interface SaveVocabularyInput {
  word: string;
  partOfSpeech: string;
  senseKey?: string;
  meaningVi: string;
  definitionEn?: string;
  ipa?: string;
  exampleEn?: string;
  exampleVi?: string;
  note?: string;
  context?: VocabularyContextInput;
}

export interface VocabularyContext {
  id: string;
  lessonId?: string;
  questionId?: string;
  teachingId?: string;
  sourceType: VocabularySourceType;
  contextText: string;
  lessonTitle: string;
  toeicPart: number;
  createdAt: string;
}

export interface VocabularyItem {
  vocabularyId: string;
  word: string;
  normalizedWord: string;
  partOfSpeech: string;
  senseKey: string;
  meaningVi: string;
  definitionEn: string;
  ipa: string;
  exampleEn: string;
  exampleVi: string;
  note: string;
  state: string;
  savedAt: string;
  context?: VocabularyContext;
}

export interface VocabularyListResponse {
  items: VocabularyItem[];
}

export interface VocabularyPrefill {
  word?: string;
  partOfSpeech?: string;
  meaningVi?: string;
  ipa?: string;
  definitionEn?: string;
  attemptId?: string;
  lessonId?: string;
  questionId?: string;
  sourceType?: VocabularySourceType;
  lessonTitle: string;
  toeicPart: number;
  contextText: string;
}
