# Feature Specification: FG10 Timed Mock Test

**Feature Branch**: `feat/fg10-mock-exam`  
**Created**: 2026-12-13  
**Status**: Draft  
**Input**: FG10 timed TOEIC-style practice, server-enforced submission, and post-submission review.

## Scope & Terminology

A **Mock Test** is a standalone, timed TOEIC Listening and Reading practice assessment. A **Full Mock Test** (`mock_full`) has exactly 200 items and covers Listening Parts 1–4 and Reading Parts 5–7. A **Partial Mock Test** (`mock_partial`) has a nonempty subset of full-test coverage and fewer than 200 items; its exact Parts and item counts are defined by the published form. Neither mode is the onboarding **Placement Test**. A Mock Test does not assign a starting stage, fulfill onboarding, or write placement records. Placement attempts and results are not shown as Mock Tests. Official ETS scoring, placement changes, and in-test tutoring are out of scope.

## User Scenarios & Testing

### User Story 1 — UC-MCK-01 Take Mock Test (Priority: P1)

As a signed-in learner, I want to see what a Mock Test covers, answer it within its time limit, and have my work submitted even if I lose my connection.

**Why this priority**: A fair, resumable timed session is the core practice experience.

**Independent Test**: Start a published fixture from the lobby, save answers, refresh, and exercise both manual submission and server-side expiry in separate attempts without relying on item review.

**Preconditions and outcome**: The learner is authenticated and a valid published form is available, or the learner has an existing attempt to resume. Starting creates a timed `in_progress` attempt; manual confirmation or expiry leaves one immutable `submitted` attempt and one authoritative result.

**Acceptance Scenarios**:

1. **Given** published full and partial forms, **when** the learner opens `SCR-MCK-01`, **then** each form shows its scope, covered sections and Parts, exact item count, and time limit before starting.
2. **Given** an active attempt with acknowledged answers, **when** the learner refreshes or reconnects before expiry, **then** `SCR-MCK-02` restores those answers and navigation state with the original deadline and no duplicate attempt.
3. **Given** an attempt with unanswered items, **when** the learner opens `SCR-MCK-03`, **then** it shows the unanswered count and lets the learner return or confirm submission; the timer continues in the dialog.
4. **Given** a learner is offline or has closed the browser, **when** the server deadline arrives, **then** the server finalizes from saved answers without a browser request, and the next visit opens the submitted result rather than resuming the test.
5. **Given** an active attempt, **when** the learner navigates the test or tries to request Birdie help, **then** the test UI hides assistance and reward controls, and the server rejects Birdie requests without contacting the AI provider.

### User Story 2 — UC-MCK-02 Review Mock Test Result (Priority: P2)

As a learner, I want to understand my score and review missed or skipped questions without needing AI to read explanations.

**Why this priority**: A useful review turns a timed practice attempt into a study plan for the learner.

**Independent Test**: Open an owned, seeded `submitted` attempt containing correct, incorrect, and unanswered responses; verify the summary, filters, stored explanations, and optional post-submission Birdie action without taking a new test.

**Preconditions and outcome**: The learner owns the submitted attempt. Reviewing it does not alter the answers, grade, or placement state.

**Acceptance Scenarios**:

1. **Given** a submitted full mock with a supported scoring policy, **when** the learner opens `SCR-MCK-04`, **then** it shows Listening, Reading, the total under **Internal Practice Estimate**, and accuracy for each covered Part.
2. **Given** a partial mock without an applicable conversion, **when** the learner opens its result, **then** raw performance and covered-Part accuracy remain visible, the estimate is unavailable, and the result is not marked as a full mock.
3. **Given** a submitted attempt with incorrect and unanswered items, **when** the learner selects each filter in `SCR-MCK-05`, **then** only matching items appear, with the learner response (or “Unanswered”), the correct answer, and the stored static explanation; no AI request is made.
4. **Given** an owned submitted attempt, **when** the learner explicitly selects **Ask Birdie AI to Explain** on an item, **then** Birdie may receive the permitted item context. Opening the review or changing filters does not invoke Birdie.

### Edge Cases

- If connectivity drops, show save status and reconnect feedback. Do not present an unacknowledged answer as saved. Retry pending changes only while the server still accepts them; reconcile against server state on reconnect and explain when an unsaved change missed the deadline.
- At `deadline_at`, new answer changes are no longer eligible, even if the browser shows time remaining or a confirmation dialog is open. Manual submit, automatic submit, retries, and multiple tabs converge on the same final result.
- A blank submission is valid after manual confirmation or expiry: every item is unanswered and each covered Part has zero correct answers. Uncovered Parts are omitted or marked not covered, never shown as 0%.
- If a form is archived or changed after the attempt starts, the pinned content, answer key, and policies still govern that attempt and its review. Invalid or incomplete forms cannot be started.
- If a filter has no matches, show an empty state. If historical content lacks a static explanation, show that it is unavailable; do not substitute an automatic AI call. If Birdie is unavailable, static review still works.

## Requirements

### Functional Requirements

- **FR-001 — Lobby (`SCR-MCK-01`)**: The system MUST offer only eligible published `mock_full` and `mock_partial` forms and label them Full Mock Test or Partial Mock Test. It MUST show covered sections and Parts, actual item count, and time limit before the learner starts. An existing active mock MUST offer Resume with its original scope and deadline rather than create another active mock. The onboarding Placement Test MUST NOT appear in this lobby.
- **FR-002 — Start and timing policy**: The server MUST create a `lesson_attempts` record with `kind = 'test'` and a linked `assessment_attempt_details` record that pins the published manifest. It MUST persist a non-null `deadline_at` equal to the server start time plus the effective limit and an immutable `time_policy_snapshot` containing the effective duration and applicable timing rules. Timer policy or form edits MUST NOT change a started attempt. Time MUST NOT pause on refresh, disconnect, navigation, or opening a confirmation dialog.
- **FR-003 — Active test (`SCR-MCK-02`)**: The learner MUST be able to view question content, play Listening audio under the published test rules, select or change answers, and navigate by question with answered/unanswered status. The system MUST persist answers and resume position and restore the same attempt on refresh or reconnect. The displayed countdown MUST be synchronized to server time and the stored deadline; the browser clock MUST NOT authorize writes or extend time.
- **FR-004 — Manual submit (`SCR-MCK-03`)**: The system MUST use saved answer state to warn before manual submission when at least one question is unanswered, display the count, and offer return-to-test and confirm actions. The UI MUST resolve outstanding saves before presenting the saved count or clearly tell the learner which changes are not saved; it MUST NOT imply pending changes will be graded. If the saved unanswered count changes before confirmation is accepted, the learner MUST see the updated warning before manual submission, unless expiry has already taken precedence.
- **FR-005 — Expiry and finalization**: At or after `deadline_at` the server MUST reject answer mutations and automatically finalize the attempt without requiring a connected browser or learner confirmation. Only answers accepted and persisted by the server before the deadline may be graded. Manual and automatic finalization MUST be idempotent, produce one authoritative result, and prevent post-submission changes. After interruption, the server MUST recover overdue finalizations without reopening expired attempts or accepting late answers. A client returning during finalization MUST see a read-only finalizing state until the result is ready.
- **FR-006 — Scoring**: The server MUST grade against the pinned answer key through the shared attempt grading flow, with `attempt_results` as the source of truth. It MUST derive `assessment_score_summaries` from that result, not regrade independently. For each covered Part, persist in `attempt_results` correct, incorrect, unanswered, and total counts and accuracy (`correct / total × 100`); unanswered items count in the denominator. The Part breakdown MUST remain available even when scaled scoring is unavailable.
- **FR-007 — Score conversion and presentation**: Use the recorded `scoring_policy_version` and an approved conversion applicable to the form’s coverage. When available, compute Listening and Reading integers in 5–495 and their sum in 10–990; persist them in `listening_score`, `reading_score`, and `estimated_score` with `estimate_status = 'available'`. Otherwise record `estimate_status = 'unavailable'`, leave scaled fields empty, and show raw performance without extrapolating missing coverage. Only an eligible 200-item `mock_full` with an available estimate may have `qualifies_full_mock = true`. Every displayed scaled score MUST be labeled **Internal Practice Estimate**, never an official ETS score.
- **FR-008 — Distraction-free mode**: During an active Mock Test, including reconnect and submit confirmation, the UI MUST hide the Birdie AI widget, Save Vocabulary controls, and gamification popups. A pending popup from another feature MUST NOT interrupt the test. Timer, connectivity, and submission notices remain visible.
- **FR-009 — Anti-leak and AI gating**: The server MUST withhold `correct_answer`, `static_explanation`, correctness signals, and grading metadata from all learner-accessible active-test content and responses, including any shared content or cache path that could expose the same key material. The server MUST block new Birdie AI requests for the learner while a Mock Test is `in_progress`, including requests from another tab or screen; the block remains until finalization commits `submitted`. Birdie responses already in flight MUST NOT be surfaced in the active test UI.
- **FR-010 — Result summary (`SCR-MCK-04`)**: After submission, the owner MUST be able to reopen a read-only result that shows Full or Partial scope, covered Parts, raw correct/incorrect/unanswered totals, per-Part accuracy, and scaled scores or an explicit estimate-unavailable state.
- **FR-011 — Item review (`SCR-MCK-05`)**: The owner MUST be able to browse all items, filter **Mistakes** (answered incorrectly) or **Unanswered** (no saved answer), and see the original prompt, saved learner response if any, correct answer, and database-backed `static_explanation`. Loading and filtering review MUST NOT call AI. **Ask Birdie AI to Explain** MUST be enabled only for an owned `submitted` attempt and only when no Mock Test is active for that learner; requesting it MUST be a separate, explicit action.

### Key Entities

- **Published Mock Test form and manifest**: Form kind, ordered items, Parts, media, item count, and applicable timing and scoring policies. Must preserve the content used for grading and review of a started attempt.
- **`lesson_attempts` and saved responses**: Learner ownership, `kind = 'test'`, lifecycle (`in_progress` → `submitted`), saved answers, and resume state.
- **`assessment_attempt_details`**: One row per Mock Test attempt; links the published manifest and stores `deadline_at` and `time_policy_snapshot`.
- **`attempt_results` and `assessment_score_summaries`**: The former holds authoritative grading outcomes; the latter is the per-attempt derived projection of estimate status, scores, scoring-policy version, full-mock qualification, while the Part breakdown is persisted in the authoritative `attempt_results` payload and returned alongside the summary. No schema changes are required.

### Security & Verification

The browser, client clock, and client-supplied attempt, item, and answer identifiers are untrusted. The server is authoritative for ownership, state, deadlines, and grading. Protect answer keys and explanations before submission, private learner responses and results at all times, and AI provider credentials and learner private data across the provider boundary.

- **Ownership and input validation**: Deny by default unless the authenticated learner owns the attempt and the requested action is permitted in its current state. Validate item and answer membership against the pinned manifest. Use parameterized database access. Verify that unauthenticated and other-learner requests cannot read, change, submit, review, or send an attempt to Birdie, and out-of-form answers are rejected.
- **Disclosure and AI checks**: Verify active-test payloads, shared content paths, and cached responses reveal no protected fields or correctness indicators. Verify direct Birdie requests and requests from another tab during a mock produce no provider call. After submission, send only the item context needed for the requested explanation, never credentials or private learner data.
- **Integrity checks**: Verify a modified client clock or stale tab cannot extend time, answer changes at the deadline are rejected, and racing or repeated submissions do not change the persisted result or create duplicate summaries.
- **Test obligations**: New or changed business rules MUST have companion unit-test files, covering scoring and conversion fallback, ownership and state checks, deadline boundaries, filter semantics, and AI gating. Integration and UI tests MUST additionally cover refresh, offline expiry, disclosure, and the screen transitions.

## Success Criteria

- **SC-001**: All full and partial lobby fixtures show the exact coverage, item count, and time limit; no Placement Test fixture appears as a Mock Test.
- **SC-002**: Across refresh, reconnect, exact-deadline, and concurrent-submit scenarios, every acknowledged pre-deadline answer appears in the final result, zero late writes are accepted, and exactly one result and summary are recorded per submitted attempt. An offline expiry scenario finalizes without any client request.
- **SC-003**: All scored fixtures match the applicable conversion and Part breakdown; unavailable-policy fixtures show no scaled values. Every available scaled result carries the **Internal Practice Estimate** label.
- **SC-004**: No pre-submission learner response exposes answer keys or static explanations; no Birdie request initiated during the active mock reaches the AI provider; no distraction controls or popups appear in the active test flow.
- **SC-005**: Submitted review fixtures show exactly the expected mistake and unanswered sets, and opening results, filtering, and reading every static explanation result in zero AI calls.

## Assumptions & Dependencies

- FG10 is post-MVP. Release depends on reviewed published forms, answer keys, static explanations, and usable Listening media. Full forms require the complete 200-item coverage; partial forms are delivered as explicitly labeled subsets, not substitutes for full-mock eligibility.
- Timing limits and audio playback rules are published form policy, not learner-selected settings. Scale conversion data must be approved and versioned before estimates can be offered; missing conversion data does not prevent raw grading or review.
- Reuse project authentication, published manifests, and shared attempt grading. Implementation follows `requirements.txt`, the project constitution, and the frontend tech-stack decision; no new stack is required.
