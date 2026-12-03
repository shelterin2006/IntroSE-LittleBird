import type { LearningContextKind, SaveVocabularyInput } from "./types";

const ELIGIBLE_CONTEXTS: ReadonlySet<LearningContextKind> = new Set([
  "practice_lesson",
  "attempt_review",
]);

/**
 * Business rule BR-004: Save Vocabulary is permitted ONLY during eligible practice lessons
 * (UC-LES-01) and post-submission practice attempt reviews (UC-LES-03). It MUST NOT appear
 * during restricted assessments (Placement Test / diagnostic, Zone Trial, Mock Test).
 */
export function canSaveVocabularyInContext(kind: LearningContextKind): boolean {
  return ELIGIBLE_CONTEXTS.has(kind);
}

/** Normalizes a word identically to the server's lower(btrim(word)) rule. */
export function normalizeWord(raw: string): string {
  return raw.trim().toLowerCase();
}

export function validateSaveVocabularyForm(input: SaveVocabularyInput): Record<string, string> {
  const errors: Record<string, string> = {};

  const word = input.word.trim();
  if (!word) {
    errors.word = "Please enter a word or phrase.";
  } else if (word.length > 200) {
    errors.word = "Word must be at most 200 characters.";
  }

  const pos = input.partOfSpeech.trim();
  if (!pos) {
    errors.partOfSpeech = "Please select a part of speech.";
  } else if (pos.length > 50) {
    errors.partOfSpeech = "Part of speech must be at most 50 characters.";
  }

  const meaningVi = input.meaningVi.trim();
  if (!meaningVi) {
    errors.meaningVi = "Please provide a Vietnamese meaning.";
  } else if (meaningVi.length > 2000) {
    errors.meaningVi = "Vietnamese meaning must be at most 2000 characters.";
  }

  if (input.note && input.note.trim().length > 2000) {
    errors.note = "Personal note must be at most 2000 characters.";
  }

  if (input.context) {
    if (!input.context.contextText.trim()) {
      errors.contextText = "Source sentence cannot be empty.";
    }
    if (!input.context.lessonTitle.trim()) {
      errors.lessonTitle = "Lesson title cannot be empty.";
    }
    if (input.context.toeicPart < 1 || input.context.toeicPart > 7) {
      errors.toeicPart = "TOEIC part must be between 1 and 7.";
    }
  }

  return errors;
}
