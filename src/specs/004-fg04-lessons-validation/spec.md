# Feature Specification: FG04 Lessons, Questions, and Answer Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Owner:** Nguyễn Diệp Thân (THÂN) · **Created:** 2026-11-12 · **Status:** Draft

**Feature directory:** `004-fg04-lessons-validation` · **Git branch:** `docs/foundation-spec-plan`

**Input:** Build learner-facing lesson/question interfaces and shared authoritative answer validation.

## User Scenarios & Testing
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### User Story 1 — Open and study published lessons (Priority: P1)

As a learner, I can find a published lesson and use its reading/audio material and single-choice questions.

**Why this priority:** It is the smallest usable learning slice.

**Independent Test:** Browse both seeded lessons and open their question text and playable Listening audio.

**Acceptance Scenarios:**

1. **Given** published lessons, **when** browsing by TOEIC part, **then** matching lessons appear in a stable order; drafts and archived lessons do not appear.
2. **Given** an available lesson, **when** it opens, **then** ordered prompts/options and audio/passage are shown without answer keys or explanations.
3. **Given** no matching lesson or failed audio loading, **when** the page renders, **then** it shows an understandable empty/error state with a retry path where applicable.

### User Story 2 — Save and resume answers (Priority: P1)

As a learner, I can select an answer, leave, and resume without losing confirmed saves.

**Why this priority:** A disrupted session must not silently lose learning input.

**Independent Test:** Save selections, reload the attempt, and compare the confirmed answers.

**Acceptance Scenarios:**

1. **Given** an active attempt, **when** a valid option is saved, **then** reload shows the saved selection.
2. **Given** an option or question outside that attempt, **when** saving, **then** the request is rejected with no change.
3. **Given** another learner's attempt, **when** reading or writing it, **then** no content, answers, or results are disclosed or changed.
4. **Given** a network failure during save, **when** the interface reports the outcome, **then** it does not display a confirmed save and supports safe retry.

### User Story 3 — Submit and understand feedback (Priority: P1)

As a learner, I can submit once logically and receive trustworthy correctness and explanations.

**Why this priority:** The same grading behavior must serve lessons and diagnostics.

**Independent Test:** Submit known correct, incorrect, and unanswered cases, repeat submission, and reload the stored result.

**Acceptance Scenarios:**

1. **Given** saved selections, **when** submitted, **then** every item is graded from authoritative answers, unanswered items count as incorrect, and explanations become available.
2. **Given** simultaneous or repeated submission, **when** both finish, **then** only one final result exists and both receive that same result.
3. **Given** a submitted attempt, **when** answers are changed, **then** changes are refused.
4. **Given** an existing attempt on archived material, **when** resumed and submitted, **then** it uses its original question set and version.

### Edge Cases

- Zero-item material cannot start an attempt.
- Client-supplied correctness, score, explanation, or answer-key values are rejected.
- An answer save racing with submission is either included before finalization or rejected after it; the stored result stays consistent.
- Archival racing with attempt creation must not create an attempt with incomplete membership.

## Requirements
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Functional Requirements

- **FR-001:** List only published lessons, filter by TOEIC part, and display ordered single-choice questions and available text/audio.
- **FR-002:** Withhold correct options, correctness flags, and explanations until submission; never trust learner-supplied grades.
- **FR-003:** Establish immutable question membership/version for each started attempt and preserve confirmed saved selections across reload.
- **FR-004:** Accept a saved answer only from the owner, for a question in that attempt, and for an option belonging to that question.
- **FR-005:** Grade correct, incorrect, and unanswered items deterministically, including exactly one outcome for every attempt item.
- **FR-006:** Finalize submission atomically; repeated/concurrent submission returns the original persisted result and completed attempts reject further writes.
- **FR-007:** Show correctness counts, percentage accuracy, and item-level explanations after submission.
- **FR-008:** Use the same grading behavior for lesson and diagnostic attempts; diagnostic starting-stage guidance belongs to FG03.
- **FR-009:** Preserve existing attempt access after content archival while refusing new starts on unavailable material.
- **FR-010:** Provide loading, empty, denied, invalid-input, failed-save/retry, and submitted states with keyboard-operable choices and visible focus.

### Key Entities

- **Published lesson/question:** Learner-safe material without premature grading information.
- **Attempt:** Learner, target, fixed question membership/version, lifecycle, and submitted result.
- **Saved answer:** One learner selection for one item, editable only before submission.
- **Feedback:** Correctness, correct choice, and explanation released after submission.

## Success Criteria
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Measurable Outcomes

- **SC-001:** Learners complete the sample Listening and Reading lesson journeys, including confirmed save, reload, submission, and feedback.
- **SC-002:** Every grading test produces exactly the expected correct/total counts, including unanswered items; lesson and diagnostic grading agree on identical inputs.
- **SC-003:** All repeated/concurrent-submit cases produce one final result, and all post-submission edits are refused.
- **SC-004:** Zero private attempt disclosures or pre-submission answer-key/explanation disclosures occur in the access/disclosure matrix.

## Assumptions
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- This is canonical FG04 in the Constitution/Project Plan/Vision. The older proposal calls lessons FG05 and world exploration FG04; this slice does not implement the world.
- FG01 supplies identity; FG02 supplies immutable published content; FG03 adds diagnostic placement to shared grading results.
- Multiple attempts per lesson are permitted; replaying submission is not starting a new attempt.
- Timed exams, full TOEIC coverage, XP/rewards, AI hints, free-text grading, and quest progression are excluded.
