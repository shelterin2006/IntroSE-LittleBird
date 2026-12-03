# Feature Specification: FG02 Content Management Foundation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Owner:** Tạ Đức Dũng (DŨNG) · **Created:** 2026-11-12 · **Status:** Draft

**Feature directory:** `002-fg02-content-management` · **Git branch:** `docs/foundation-spec-plan`

**Input:** Establish content data, authoring interfaces, and controlled publication for the Foundation learning journey.

## User Scenarios & Testing
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### User Story 1 — Author learning content (Priority: P1)

As an administrator, I can create and revise draft lessons and single-choice questions.

**Why this priority:** The diagnostic and learner interfaces need consistently structured content.

**Independent Test:** Create a draft containing a valid question, reload it, edit it, and confirm saved values.

**Acceptance Scenarios:**

1. **Given** an administrator, **when** a lesson is created, **then** it is a draft and is absent from learner discovery.
2. **Given** a draft question, **when** 3 or 4 options, one correct answer, and an explanation are saved, **then** authoring reload preserves the complete question.
3. **Given** a failed save, **when** the form reports the error, **then** entered values remain retryable and no success is shown.

### User Story 2 — Publish valid material (Priority: P1)

As an administrator, I can publish complete, consistent material for learners.

**Why this priority:** Incomplete or leaked assessment material undermines learning and grading.

**Independent Test:** Attempt to publish invalid material, correct it, publish it, and inspect it as a learner.

**Acceptance Scenarios:**

1. **Given** an empty lesson, missing correct answer, incompatible skill/part, or Listening item without audio, **when** publishing is requested, **then** publication is rejected with actionable feedback.
2. **Given** valid content, **when** publication succeeds, **then** learners can discover it without receiving correct answers or explanations before submission.
3. **Given** a learner, **when** any authoring action is attempted, **then** it is denied.

### User Story 3 — Retire content without corrupting history (Priority: P2)

As an administrator, I can archive published material and prepare replacements safely.

**Why this priority:** Learning history must remain interpretable when content is corrected.

**Independent Test:** Start a learner attempt, archive its lesson, and confirm the existing attempt can still finish.

**Acceptance Scenarios:**

1. **Given** published content, **when** direct editing or deletion is attempted, **then** it is refused; a replacement must be a new draft/version.
2. **Given** archived content, **when** learners browse or start new attempts, **then** it is unavailable, but previous attempts retain their original material and results.
3. **Given** an unreferenced draft, **when** it is deleted, **then** it is removed; referenced drafts cannot be deleted.

### Edge Cases

- Duplicate slug or question position is rejected without partial changes.
- A correct option from another question is rejected.
- Duplicate option labels, fewer than 3 or more than 4 options, or missing explanations block publication.
- Archival concurrent with attempt creation produces either a valid established attempt or a clear rejection, never a partial attempt.

## Requirements
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Functional Requirements

- **FR-001:** Provide administrator lists/forms to create, read, revise, and delete eligible draft lessons and questions.
- **FR-002:** Store title, description, TOEIC part 1–7, skill, ordering, options, correct answer, and explanation.
- **FR-003:** Support only single-choice questions with 3 or 4 uniquely labeled options and exactly one correct answer belonging to the question.
- **FR-004:** A draft lesson may publish when it has at least one valid question or at least one valid lesson-owned teaching and every included collection meets its applicable validation and publication rules. Question-only, Teaching-only and valid Mixed lessons are eligible; an empty lesson is not. Coexistence alone is not an error. Preserve lesson Part/skill consistency. When questions exist, validate their options, correct answers, Part-specific audio and resources; Listening Parts 1–4 require applicable audio and Reading Parts 5–7 use the Reading skill. When teachings exist, validate their identity, kind, title, body, display phase and order. Admin authorization, draft-only editing, immutable published history, protected learner data and transactional publication remain required.
- **FR-005:** Limit authoring and answer-key access to administrators; learner views exclude unpublished material and pre-submission answers/explanations.
- **FR-006:** Make published content immutable; replacements receive distinct identities/versions. Archive rather than delete referenced content.
- **FR-007:** Preserve existing attempts across archival and reject new starts on archived material.
- **FR-008:** Display loading, empty, validation, permission, network-failure, and success states without losing unsaved form input.

### Key Entities

- **Lesson:** Versioned, ordered learning material with a skill, TOEIC part, and publication lifecycle.
- **Question:** Prompt, optional audio/passage, ordered choices, explanation, and exactly one correct answer.
- **Answer key:** Restricted grading information, not part of the learner's unanswered question.

## Success Criteria
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Measurable Outcomes

- **SC-001:** An administrator completes draft creation, revision, valid publication, and archival for both a sample Listening and Reading lesson.
- **SC-002:** All invalid-publication scenarios are rejected; zero partially published lessons are visible.
- **SC-003:** Learners cannot perform any authoring action or see any pre-submission answer key in the access/disclosure test matrix.
- **SC-004:** Every existing-attempt archival scenario preserves original question content and deterministic results.

## Assumptions
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- This is canonical FG02 in the Constitution/Project Plan/Vision. The older proposal calls content administration FG10; use capability names when cross-referencing it.
- FG01 provides authorization; FG04 owns learner delivery and grading. FG03 supplies reviewed sample content using these same rules.
- Production file uploads, bulk imports, AI content generation, vocabulary authoring, and world/quest authoring are excluded.
- Audio uses an approved original/licensed fixture; accepted media URLs and text lengths must be fixed in reviewed contracts before implementation.
