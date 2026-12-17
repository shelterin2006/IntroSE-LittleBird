export type Skill = "listening" | "reading";
export type QuestionFormat =
  | "PHOTO_DESCRIPTION"
  | "QUESTION_RESPONSE"
  | "CONVERSATION"
  | "SHORT_TALK"
  | "SENTENCE_COMPLETION"
  | "TEXT_COMPLETION"
  | "SINGLE_PASSAGE"
  | "DOUBLE_PASSAGE"
  | "TRIPLE_PASSAGE";

export interface VersionRef {
  id: string;
  version: number;
}

export interface LessonSummary extends VersionRef {
  teachingOnly?: boolean;
  title: string;
  description: string;
  toeicPart: number;
  skill: Skill;
}

export interface ResourcePublic extends VersionRef {
  kind: "audio" | "photo" | "graphic" | "passage" | "document";
  role: string;
  order: number;
  accessRef: string;
  description?: string;
}

export interface OptionPublic {
  id: string;
  label: "A" | "B" | "C" | "D";
  text?: string;
}

export interface QuestionPublic extends VersionRef {
  groupId: string;
  position: number;
  skill: Skill;
  toeicPart: number;
  format: QuestionFormat;
  answerType: "SINGLE_CHOICE";
  level: number;
  levelName: string;
  topic: string;
  skillTags: string[];
  options: OptionPublic[];
  resourceRefs: VersionRef[];
  prompt?: string;
  instructions?: string;
  blankRef?: string;
  insertionPositions?: string[];
}

export interface QuestionGroup extends VersionRef {
  toeicPart: number;
  format: QuestionFormat;
  convention: "standard" | "instructional_subset";
  position: number;
  instructions?: string;
  resources: ResourcePublic[];
  questions: QuestionPublic[];
  sourceGroup?: VersionRef;
}

export interface Teaching {
  id: string;
  kind: string;
  title: string;
  body: string;
  position: number;
  displayPhase: "before" | "after" | "both";
}

/** The teaching-only lesson linked to a gig, shown on the gig's briefing page. */
export interface LessonTutorial {
  id: string;
  title: string;
  description: string;
  teachings: Teaching[];
}

export interface Lesson extends LessonSummary {
  teachings?: Teaching[];
  groups: QuestionGroup[];
  tutorial?: LessonTutorial;
}

export interface SavedAnswer {
  questionId: string;
  selectedOptionId: string;
}

export interface CategoryResult {
  skill?: Skill;
  toeicPart?: number;
  assessmentStatus: "assessed" | "not_assessed";
  totalCount: number;
  correctCount: number;
  incorrectAnsweredCount: number;
  unansweredCount: number;
  accuracy: number | null;
}

export interface ItemFeedback {
  questionId: string;
  questionVersion: number;
  groupId: string;
  groupVersion: number;
  skill: Skill;
  toeicPart: number;
  selectedOptionId: string | null;
  correctOptionId: string;
  isCorrect: boolean;
  outcome: "correct" | "incorrect_answered" | "unanswered";
  explanation: string;
  reviewResourceRefs: VersionRef[];
  evidence?: string;
}

export interface SkillEstimate {
  skill: Skill;
  status: "available" | "not_available";
  sampleCount: number;
  correctCount: number;
  raw100?: number;
  estimatedScore?: number;
  extrapolated: boolean;
  unavailableReason?: string;
}

export interface PracticeScoreEstimate {
  status: "available" | "partially_available" | "not_available";
  methodVersion: string;
  testFormId?: string;
  conversionTableVersion?: string;
  policyVersion?: string;
  skills: SkillEstimate[];
  estimatedTotalScore?: number;
  unavailableReason?: string;
}

export interface AttemptResult {
  schemaVersion: number;
  attemptId: string;
  totalCount: number;
  correctCount: number;
  incorrectAnsweredCount: number;
  unansweredCount: number;
  accuracy: number;
  skillResults: CategoryResult[];
  partResults: CategoryResult[];
  feedback: ItemFeedback[];
  practiceScoreEstimate?: PracticeScoreEstimate;
  startingStage?: "foundation" | "developing" | "practice_ready";
  weakSkills?: Skill[];
  scoringVersion?: string;
}

export interface AttemptPublic {
  practicePlacement?: { locationId: string; placementId: string; title: string };
  id: string;
  kind: "lesson" | "diagnostic";
  targetId: string;
  contentVersion: number;
  playbackPolicy: "unlimited" | "restricted";
  status: "in_progress" | "submitted";
  groups: QuestionGroup[];
  answers: SavedAnswer[];
  startedAt: string;
  submittedAt: string | null;
  result?: AttemptResult;
  questContext?: unknown;
}

export type SaveStatus = "idle" | "saving" | "confirmed" | "failed";

export interface AnswerState {
  selectedOptionId?: string;
  confirmedOptionId?: string;
  status: SaveStatus;
  message?: string;
}
