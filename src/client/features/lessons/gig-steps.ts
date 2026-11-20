import type { QuestionGroup, QuestionPublic } from "./types";

export interface GigStep {
  group: QuestionGroup;
  question: QuestionPublic;
}

/** Flattens groups into the one-question-at-a-time order used by the gig scene and its review. */
export function gigSteps(groups: QuestionGroup[]): GigStep[] {
  return [...groups]
    .sort((a, b) => a.position - b.position)
    .flatMap((group) => [...group.questions].sort((a, b) => a.position - b.position).map((question) => ({ group, question })));
}
