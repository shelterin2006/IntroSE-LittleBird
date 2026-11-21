# Feature Specification: FG03 Profile, Onboarding, and Diagnostic
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Owner:** Lê Trần Nguyên Ngọc (NGỌC) · **Created:** 2026-11-12 · **Status:** Draft

**Feature directory:** `003-fg03-profile-diagnostic` · **Git branch:** `docs/foundation-spec-plan`

**Input:** Initialize profile, onboarding, diagnostic assessment, and representative sample data.

## User Scenarios & Testing
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### User Story 1 — Set up a learner profile and goals (Priority: P1)

As a new learner, I can choose my display identity and save realistic learning goals.

**Why this priority:** The first journey needs a personal starting point.

**Independent Test:** Update a profile and goals, reload, and verify only that learner's saved values.

**Acceptance Scenarios:**

1. **Given** a signed-in learner, **when** a valid display name/avatar and goals are saved, **then** they persist after reload.
2. **Given** a target outside 10–990 or not a multiple of 5, daily minutes outside 5–180, or a disallowed avatar, **when** saving, **then** the invalid field is identified and completion is not falsely reported.
3. **Given** a different learner, **when** the original profile/goals are requested, **then** no data is disclosed or changed.

### User Story 2 — Establish a diagnostic starting point (Priority: P1)

As a learner, I can take a short Listening/Reading diagnostic and see internal starting-stage guidance.

**Why this priority:** The diagnostic connects goals with an understandable first learning step.

**Independent Test:** Complete the six-question sample diagnostic, reload its result, and compare correct/incorrect/unanswered responses with expected guidance.

**Acceptance Scenarios:**

1. **Given** an available diagnostic, **when** a learner begins and saves selections, **then** reload restores those selections without revealing correct answers.
2. **Given** a started diagnostic, **when** it is submitted, **then** the learner receives persisted overall and per-skill results, starting stage, weak skills, and a clear internal-guidance disclaimer.
3. **Given** a finished diagnostic, **when** submission is repeated, **then** the same stored result is returned and the original answers cannot change.
4. **Given** no current diagnostic, **when** opening the page, **then** a clear unavailable state is shown rather than an empty test or invented score.

### User Story 3 — Demonstrate realistic learner states (Priority: P2)

As a developer or reviewer, I can reproduce fresh, in-progress, and completed journeys with safe sample data.

**Why this priority:** Shared samples make parallel development and review reproducible.

**Independent Test:** Load sample data twice in a disposable environment and verify unchanged counts and known results.

**Acceptance Scenarios:**

1. **Given** an empty test environment, **when** sample initialization runs, **then** two lessons, six questions across both skills, and one diagnostic are available.
2. **Given** existing samples, **when** initialization is repeated, **then** duplicate identities/content are not created.
3. **Given** a production environment, **when** sample initialization is attempted, **then** it refuses before writing anything.

### Edge Cases

- Onboarding not saved, diagnostic not started, in-progress, and submitted are separate states.
- Zero questions or a missing skill blocks diagnostic publication; no divide-by-zero or invented skill accuracy.
- Exact 40%, 70%, and 60% boundaries use unrounded ratios.
- Missing/unplayable audio reports an actionable error; failed saves remain retryable.

## Requirements
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Functional Requirements

- **FR-001:** Allow only the current owner to view/update a 1–80-character display name, allowed avatar, and learning goals.
- **FR-002:** Persist target score 10–990 in steps of 5, daily study commitment 5–180 minutes, and an optional valid calendar exam date.
- **FR-003:** Track goal completion separately from diagnostic completion; neither diagnostic completion nor goal saving blocks access to sample lessons in this slice.
- **FR-004:** Provide a short diagnostic sampling both Listening and Reading; preserve saved selections across reload.
- **FR-005:** Calculate results from authoritative saved answers using the same grading rules as lessons; unanswered items are incorrect.
- **FR-006:** Display overall/per-skill correctness and weak skills with a versioned starting-stage rule, explicitly not an official TOEIC score.
- **FR-007:** Proposed v1 guidance: below 40% overall is `foundation`; 40% to below 70% is `developing`; at least 70% is `practice_ready`; skill accuracy below 60% identifies a weak skill.
- **FR-008:** Persist the exact guidance/scoring version so later rule changes cannot reinterpret an existing result.
- **FR-009:** Supply repeatable development/test samples: both roles, two lessons, six questions, one diagnostic, and fresh/in-progress/submitted scenarios, using original/licensed audio and no real private data.
- **FR-010:** Refuse sample initialization in production and never commit demo credentials.

### Key Entities

- **Profile:** Learner display name and chosen avatar.
- **Learning goals:** Target score, study time, optional exam date, and saved-completion state.
- **Diagnostic:** Versioned ordered questions across two skills.
- **Diagnostic result:** Persisted correctness, per-skill counts, starting stage, weak skills, and scoring-rule version.

## Success Criteria
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Measurable Outcomes

- **SC-001:** Every valid profile/goal scenario persists after reload; every invalid or cross-learner update is rejected without changing stored data.
- **SC-002:** All six diagnostic selections survive reload; submitted results exactly match the predetermined correct/incorrect/unanswered sample cases.
- **SC-003:** Every threshold-boundary case yields the documented guidance, with zero official-score claims.
- **SC-004:** Two sample initializations produce identical sample counts and expected results; every production initialization attempt writes zero records.

## Assumptions
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- This is canonical FG03 in the Constitution/Project Plan/Vision. The older proposal calls onboarding/diagnostic FG02 and profile FG03. Personalized planning, XP, streaks, full progress dashboards, and validated score prediction are excluded here.
- FG01 owns identity/initial profile creation; FG02 owns content validity; FG04 owns attempts, saved answers, and grading. This package owns diagnostic orchestration and placement, not a second grading engine.
- The six-question sample demonstrates integration, not representative coverage of TOEIC Parts 1–7.
- The v1 thresholds and input ranges are proposed Foundation defaults requiring human/content review, not educationally validated measurements.
