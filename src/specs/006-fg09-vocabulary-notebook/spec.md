# Feature Specification: FG09 Vocabulary Notebook & Spaced Review (UC-VOC-01 & UC-VOC-02)

**Feature Branch**: `feat/fg09-vocabulary-notebook`

**Created**: 2026-12-02

**Updated**: 2026-12-03

**Status**: Draft

**Input**: User description (UC-VOC-01): "Update `specs/006-fg09-vocabulary-notebook/spec.md` for FG09 Vocabulary Notebook (UC-VOC-01: Save Vocabulary & Manage Personal Vocabulary List), covering Backend (T06) and Frontend (U03): 1. Functional Scope: Learners can save an unfamiliar word/phrase during an eligible practice lesson (UC-LES-01) or post-submission attempt review (UC-LES-03), pre-filled with lesson context (lesson_id, lesson title, TOEIC part, source sentence/context) and static Vietnamese meaning/personal note. Save Vocabulary button/trigger MUST NOT appear during restricted assessments (Placement Test, Zone Trial, Mock Test). Learners can open the Vocabulary Notebook page to view their saved words (word, part of speech, Vietnamese meaning, personal note, lesson context badge), view full word details (including source context sentence and lesson source), and delete a word from their notebook. All save, list, detail, and delete operations must persist directly in PostgreSQL and remain accurate after a full page reload (F5). 2. Business Rules & Security: Learner Ownership: Derive user_id strictly from the authenticated server session principal (`auth.FromContext`); never accept user_id from client payloads. Every read and delete query must filter by `user_id`. Reasonable Deduplication: Normalize words via `lower(btrim(word))`. Prevent saving duplicate entries for the same learner and word sense (return `409 Conflict` with existing entry info if already saved). Static Data Only: Dictionary meanings and UI instructions use static or user-provided data; NEVER call External AI APIs. Required UI States: Loading, Error (with Retry), and Empty state (with CTA back to Map/Lessons)."

**Extension Input (UC-VOC-02)**: "Extend `specs/006-fg09-vocabulary-notebook/spec.md` to add `UC-VOC-02 — Review Saved Vocabulary` (FG09 Spaced Review: Backend T07 + Frontend U04) alongside the existing `UC-VOC-01` requirements without breaking any `UC-VOC-01` behavior: 1. Functional Scope (T07 & U04): Review Due State on `/vocabulary` with due count and 'Start Review'; Due Queue of active (non-soft-deleted) cards for authenticated learner where `due_at <= now()` ordered by earliest `due_at` first; Flashcard Flip & Recall Rating (front: word/lemma + optional source context snippet, hiding meaning; back: Vietnamese meaning, IPA, example sentence, personal note, 4 recall ratings `Again`, `Hard`, `Good`, `Easy`); Submit Rating & Next Schedule (deterministic SRS update of state, ease_factor, interval_days, repetitions, lapses, due_at, append immutable review history event, display updated next review schedule, advance to next card); Session Summary & Empty/Alternative States (completion summary with total reviewed and rating breakdown + navigation back to Notebook/Lessons; empty queue 2a 'No saved words yet' or 'All caught up for today' with CTA; missing optional fields 3a; interrupted session 4a preserving submitted ratings; save failure 5a with error banner and Retry without advancing). 2. Business Rules & Security: Deterministic SRS only (no external AI APIs, independent of FG08 Birdie AI); Strict Ownership (`auth.FromContext`, reject unauthenticated `401`, never expose/update others' cards `404`); Idempotent Review Submission (`reviewEventId` UUID stored as `vocabulary_review_events.id`, retries must not double-apply SRS updates or duplicate history); Soft-Delete Integrity (soft-deleted cards excluded from due queues and cannot be reviewed `404`, while existing `vocabulary_review_events` remain intact)."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Save Unfamiliar Vocabulary During Practice or Review (Priority: P1)

As a learner studying an eligible TOEIC practice lesson (UC-LES-01) or reviewing a completed practice attempt (UC-LES-03), I want to save an unfamiliar English word or phrase into my personal Vocabulary Notebook with its lesson context and Vietnamese meaning pre-filled, so that I can build a personalized study list without interrupting my lesson flow.

**Why this priority**: Capturing vocabulary in context is the entry point of the Vocabulary Notebook feature; without saving words from practice and review, the notebook has no learner-curated content.

**Independent Test**: Can be fully tested by signing in as a learner, opening an eligible practice lesson or post-submission attempt review, triggering "Save Vocabulary" on a word/phrase, confirming pre-filled lesson context and static Vietnamese meaning (plus optional personal note), saving it, and verifying the saved entry persists after a full page reload.

**Acceptance Scenarios**:

1. **Given** an authenticated learner is viewing an eligible practice lesson (UC-LES-01), **When** the learner selects an unfamiliar word or phrase and activates the "Save Vocabulary" trigger, **Then** a save form opens pre-filled with the word/phrase, static Vietnamese meaning (when available), part of speech, lesson identifier, lesson title, TOEIC part, and source context sentence, and allows adding or editing a personal note before confirming.
2. **Given** an authenticated learner is viewing a post-submission attempt review (UC-LES-03) for an eligible practice lesson, **When** the learner activates the "Save Vocabulary" trigger for a word or phrase from the reviewed content, **Then** the word is saved with its full lesson context and remains persisted after a full page reload.
3. **Given** a learner has already saved a word/phrase for the same word sense (matching after trimming surrounding whitespace and ignoring letter case), **When** the learner attempts to save that same word/phrase again, **Then** the system prevents creating a duplicate entry, informs the learner that the word is already in their notebook, and surfaces information about the existing saved entry.
4. **Given** an authenticated learner is taking a restricted assessment (Placement Test, Zone Trial, or Mock Test), **When** the assessment screen renders, **Then** no "Save Vocabulary" button or trigger is displayed anywhere in the assessment interface.

---

### User Story 2 - Browse and Inspect Personal Vocabulary Notebook (Priority: P1)

As a learner, I want to open my Vocabulary Notebook page to see all my saved words with their key study information and inspect full details for any word, so that I can review meanings, personal notes, and the exact lesson context where I encountered each word.

**Why this priority**: Viewing and inspecting saved entries is the core study value of the notebook and pairs directly with saving to form a complete MVP.

**Independent Test**: Can be fully tested by navigating to the Vocabulary Notebook page as a learner with saved words, verifying each entry displays word, part of speech, Vietnamese meaning, personal note, and lesson context badge, opening an entry's detail view to inspect the full source context sentence and lesson source, and refreshing the page to confirm accuracy.

**Acceptance Scenarios**:

1. **Given** an authenticated learner has one or more saved vocabulary entries, **When** the learner opens the Vocabulary Notebook page, **Then** the page displays a list of the learner's own saved entries, each showing the word/phrase, part of speech, Vietnamese meaning, personal note (if present), and a lesson context badge (lesson title and TOEIC part).
2. **Given** the learner is viewing their Vocabulary Notebook list, **When** the learner selects a saved vocabulary entry, **Then** a detail view displays the full word information including the word/phrase, part of speech, Vietnamese meaning, personal note, full source context sentence, and lesson source metadata.
3. **Given** the learner reloads the browser page (full reload) while on the Vocabulary Notebook page, **When** the page finishes loading, **Then** the displayed list and selected word details match the durably persisted state.
4. **Given** the learner has no saved vocabulary entries, **When** the learner opens the Vocabulary Notebook page, **Then** an empty state is shown with a clear explanation and a call-to-action button navigating back to the Map or Lessons.

---

### User Story 3 - Delete Saved Vocabulary Entry (Priority: P2)

As a learner, I want to remove a word I have mastered or saved by mistake from my Vocabulary Notebook, so that my personal list stays focused on vocabulary I still need to review.

**Why this priority**: Managing and pruning saved words keeps the notebook useful over time, though learners can still gain initial value from saving and viewing first.

**Independent Test**: Can be fully tested by opening the Vocabulary Notebook with at least one saved word, deleting a word, confirming it disappears from the list, and performing a full page reload to verify the deletion persisted.

**Acceptance Scenarios**:

1. **Given** an authenticated learner is viewing their Vocabulary Notebook (list or detail view), **When** the learner deletes a saved vocabulary entry and confirms the action, **Then** the entry is permanently removed from the learner's notebook and no longer appears in the list.
2. **Given** a learner deletes their last remaining vocabulary entry, **When** the deletion completes, **Then** the Vocabulary Notebook transitions cleanly to the empty state with the call-to-action back to Map/Lessons.
3. **Given** a learner has deleted a vocabulary entry, **When** the learner performs a full page reload, **Then** the deleted entry does not reappear.

---

### User Story 4 - Resilient UI States and Strict Learner Isolation (Priority: P2)

As a learner, I want clear loading, error recovery, and empty states in the Vocabulary Notebook, and assurance that only I can view or delete my saved words, so that the experience is reliable and private.

**Why this priority**: Predictable error recovery and strict ownership enforcement are mandatory for production readiness and compliance with security-first standards.

**Independent Test**: Can be fully tested by simulating slow responses (verifying loading indicator), failed requests (verifying error state with working Retry button), and cross-user access attempts (verifying Learner B cannot view or delete Learner A's saved words).

**Acceptance Scenarios**:

1. **Given** the Vocabulary Notebook is fetching saved entries, **When** the request is in progress, **Then** a visible loading state is displayed.
2. **Given** fetching or mutating Vocabulary Notebook data fails due to a transient error, **When** the failure occurs, **Then** a clear error state is displayed with a Retry action that re-attempts the operation without losing user context, and failed saves are never shown as successful.
3. **Given** Learner A has saved a vocabulary entry, **When** Learner B attempts to list, view details of, or delete Learner A's entry, **Then** the system denies access or reports the entry as not found without disclosing Learner A's data.

---

### User Story 5 - Launch Spaced Review Session for Due Vocabulary (Priority: P1, UC-VOC-02)

As a learner visiting my Vocabulary Notebook, I want to see how many of my saved words are currently due for review and start a focused flashcard review session ordered by the earliest due cards first, so that I review the most overdue vocabulary at the right time.

**Why this priority**: Surfacing due counts and loading an accurate, learner-scoped due queue is the entry point for spaced-repetition review (UC-VOC-02).

**Independent Test**: Can be fully tested by signing in as a learner with a mix of due, not-yet-due, and deleted vocabulary cards, opening the Vocabulary Notebook page, verifying the displayed due-for-review count matches only active due cards, clicking "Start Review", and confirming cards are presented in earliest-due-first order.

**Acceptance Scenarios**:

1. **Given** an authenticated learner opens the Vocabulary Notebook page and has active saved words whose next due time is at or before the current time, **When** the page loads, **Then** the page displays the exact due-for-review count and an enabled "Start Review" entry point.
2. **Given** the learner activates "Start Review", **When** the review queue loads, **Then** only active (non-deleted) vocabulary cards owned by the authenticated learner that are currently due are included, ordered from earliest due timestamp to latest.
3. **Given** the learner has no saved vocabulary words at all, **When** the learner opens the review view or checks the review state (`2a`), **Then** the system displays a clear "No saved words yet" empty state with a call-to-action to return to lessons.
4. **Given** the learner has saved vocabulary words but none are currently due for review, **When** the learner opens the review view (`2a`), **Then** the system displays a clear "All caught up for today" empty state with calls-to-action to browse saved words or return to lessons.

---

### User Story 6 - Review Flashcards, Rate Recall, and Update Spaced Schedule (Priority: P1, UC-VOC-02)

As a learner in an active review session, I want to see one flashcard at a time with its meaning hidden until I flip it, rate how well I recalled the word (`Again`, `Hard`, `Good`, or `Easy`), and immediately see the updated next review schedule before moving to the next card, so that my recall is actively tested and my review intervals adapt deterministically.

**Why this priority**: The flip-and-rate loop with deterministic spaced-repetition scheduling is the core pedagogical value of UC-VOC-02.

**Independent Test**: Can be fully tested by starting a review session with due cards, confirming the card front hides the Vietnamese meaning, flipping to reveal the back and all four rating buttons, submitting each rating type, verifying the updated next review schedule is displayed and persisted in the primary data store along with an immutable review history event, and advancing through the queue.

**Acceptance Scenarios**:

1. **Given** a learner is viewing the front of a due flashcard, **When** the card renders, **Then** it displays the word/lemma and optional source context snippet while hiding the Vietnamese meaning and rating controls.
2. **Given** the learner flips or reveals the flashcard, **When** the back of the card renders, **Then** it displays the Vietnamese meaning, IPA pronunciation (when available), example sentence (when available), personal note (when available), and the four recall rating buttons: `Again`, `Hard`, `Good`, and `Easy`.
3. **Given** a due card is missing optional fields such as source context snippet, IPA pronunciation, or audio (`3a`), **When** the card is presented and flipped, **Then** the card renders cleanly without layout breakage or errors and remains fully reviewable.
4. **Given** the learner selects a recall rating (`Again`, `Hard`, `Good`, or `Easy`), **When** the rating is submitted, **Then** the server deterministically computes and persists the updated spaced-repetition schedule (learning state, ease factor, interval in days, repetition count, lapse count, and next due timestamp), appends an immutable review history event, displays the updated next review schedule (e.g., next interval or due date) to the learner, and advances to the next due card.
5. **Given** the learner submits a recall rating for the final due card in the session, **When** the submission succeeds, **Then** the system displays a session completion summary showing the total number of cards reviewed and the breakdown by rating (`Again`, `Hard`, `Good`, `Easy`), with navigation back to the Vocabulary Notebook or Lessons.

---

### User Story 7 - Resilient, Idempotent, and Isolated Review Sessions (Priority: P2, UC-VOC-02)

As a learner reviewing vocabulary, I want interrupted sessions to preserve my completed reviews, failed rating submissions to let me retry safely without double-counting, and my review queue and history to remain strictly private and consistent with deleted words, so that my study progress is never lost or corrupted.

**Why this priority**: Reliability under network failures, page reloads, duplicate retries, and strict learner isolation is essential for production data integrity and security compliance.

**Independent Test**: Can be fully tested by refreshing mid-session to confirm already-rated cards do not reappear while unreviewed cards remain due, simulating a failed rating submission and clicking Retry (verifying idempotency with the same submission identifier), attempting cross-learner or soft-deleted card reviews, and verifying all review operations make zero external AI calls.

**Acceptance Scenarios**:

1. **Given** a learner has rated some cards in a review session and leaves or refreshes the page mid-session (`4a`), **When** the learner returns to the Vocabulary Notebook or resumes review, **Then** all already-submitted ratings remain persisted and only the unreviewed due cards remain in the due queue.
2. **Given** submitting a recall rating fails due to a transient error (`5a`), **When** the failure occurs, **Then** the interface displays an error banner with a "Retry" button, does NOT advance to the next card, and does NOT claim the review was saved.
3. **Given** a rating submission is retried with the same client-generated review submission identifier after a transient error or duplicate request, **When** the server processes the retry, **Then** the server treats the submission idempotently—neither double-applying the spaced-repetition schedule update nor creating a duplicate review history event.
4. **Given** a vocabulary card has been deleted (soft-deleted) or belongs to another learner, **When** a request attempts to load it in a due queue or submit a review rating for it, **Then** the card is excluded from due queues and the review submission is rejected as not found, while any previously recorded review history events remain intact.

---

### Edge Cases

- **Whitespace and case variations on save**: Saving `"  Invoice  "` when `"invoice"` (same word sense) is already saved for the same learner must be detected as a duplicate and rejected with conflict information pointing to the existing entry.
- **Blank or invalid word input**: Submitting an empty or whitespace-only word/phrase must be rejected with a clear validation message.
- **Missing static dictionary meaning**: If a learner saves a word/phrase that has no pre-populated static Vietnamese meaning, the learner can still enter their own Vietnamese meaning or personal note without calling any external AI service.
- **Unauthenticated access**: An unauthenticated user attempting to save, list, view details of, or delete vocabulary entries must be rejected.
- **Client-supplied ownership spoofing**: If a client request includes a forged learner identifier belonging to another user, the system must ignore it and strictly apply the authenticated session's learner identity.
- **Restricted assessment enforcement**: Even if a learner is inside a Placement Test, Zone Trial, or Mock Test, the Save Vocabulary trigger must be completely absent from the UI, and saving from a restricted assessment context must not be permitted.
- **Deleting an already-deleted or non-existent entry**: Attempting to delete an entry that does not exist or belongs to another learner must return a clean not-found response without modifying other data.
- **Vietnamese diacritics and long notes**: Words, Vietnamese meanings, personal notes, and source context sentences containing Vietnamese UTF-8 characters must be stored and rendered accurately.
- **Duplicate/retried review submission**: Submitting a rating twice with the same client-generated review event identifier (e.g., double-click or network retry after timeout) must return a consistent result without applying the spaced-repetition calculation twice or inserting duplicate review history records.
- **Reviewing a soft-deleted or non-existent card**: Attempting to submit a review rating for a card that was soft-deleted (e.g., deleted in another tab) or does not exist must be rejected as not found without altering existing review history.
- **Unauthenticated or cross-learner review**: Unauthenticated requests to fetch the due queue or submit a review rating must be denied; attempts by Learner B to submit a review rating for Learner A's card must be rejected as not found without leaking card existence or mutating Learner A's schedule.
- **Invalid recall rating value**: Submitting a rating outside the four valid options (`Again`, `Hard`, `Good`, `Easy`) or missing/malformed review submission identifier must be rejected at the server boundary.
- **Cards due at exact current timestamp**: A card whose next due timestamp equals the current time (`due_at <= now()`) must be included in the due queue.
- **Missing optional flashcard fields**: Cards lacking IPA pronunciation, source context snippet, example sentence, personal note, or audio must still render cleanly on both front and back without blocking review.
- **Mid-session interruption**: Navigating away or refreshing after rating `k` of `N` due cards must preserve the `k` completed ratings and show the remaining `N - k` due cards upon return.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow an authenticated learner to save an unfamiliar English word or phrase during an eligible practice lesson (UC-LES-01) or during a post-submission attempt review (UC-LES-03).
- **FR-002**: When saving a word from an eligible lesson or attempt review, the system MUST pre-fill available lesson context—lesson identifier, lesson title, TOEIC part, and source context sentence—along with any static Vietnamese meaning and part of speech, while allowing the learner to add or edit a personal note.
- **FR-003**: System MUST NOT display any "Save Vocabulary" button or trigger during restricted assessments, specifically Placement Test, Zone Trial, and Mock Test.
- **FR-004**: System MUST normalize words by trimming leading and trailing whitespace and folding to lowercase for deduplication, and MUST prevent saving duplicate entries for the same learner and word sense; when a duplicate is detected, the system MUST reject the save as a conflict and return details of the existing saved entry.
- **FR-005**: System MUST provide a Vocabulary Notebook page where an authenticated learner can view their saved vocabulary list, displaying for each entry: word/phrase, part of speech, Vietnamese meaning, personal note, and lesson context badge.
- **FR-006**: System MUST allow a learner to view full details for any saved vocabulary entry, including the word/phrase, part of speech, Vietnamese meaning, personal note, full source context sentence, and lesson source information.
- **FR-007**: System MUST allow a learner to delete any of their own saved vocabulary entries from their Vocabulary Notebook.
- **FR-008**: All save, list, detail, and delete operations MUST persist durably in the system's primary data store so that the Vocabulary Notebook state remains accurate after a full page reload.
- **FR-009**: Dictionary meanings, part-of-speech hints, and UI instructions MUST use static or user-provided data only; the feature MUST NEVER invoke external AI services.
- **FR-010**: The Vocabulary Notebook UI MUST implement explicit Loading, Error (with a functional Retry control), and Empty (with a call-to-action returning to the Map or Lessons) states, and MUST never display a failed save or delete as successful.
- **FR-011**: On the Vocabulary Notebook page, the system MUST display the authenticated learner's current due-for-review count and provide a "Start Review" entry point for launching a spaced review session (UC-VOC-02).
- **FR-012**: System MUST load the due review queue containing only active (non-soft-deleted) vocabulary cards belonging to the authenticated learner whose next due timestamp is at or before the current time, ordered by earliest due timestamp first.
- **FR-013**: During a review session, the system MUST present one due flashcard at a time: the front MUST show the word/lemma and optional source context snippet while hiding the meaning; flipping/revealing the back MUST show the Vietnamese meaning, IPA pronunciation (when available), example sentence (when available), personal note (when available), and four recall rating actions (`Again`, `Hard`, `Good`, `Easy`).
- **FR-014**: Submitting a recall rating MUST deterministically compute and persist the card's updated spaced-repetition schedule (learning state, ease factor, interval in days, repetitions, lapses, and next due timestamp), append an immutable review history event, display the updated next review schedule (e.g., next interval or due date) to the learner, and advance to the next card.
- **FR-015**: When all due cards in the review session have been rated, the system MUST display a completion summary showing the total reviewed count and the rating breakdown across `Again`, `Hard`, `Good`, and `Easy`, with navigation back to the Vocabulary Notebook or Lessons.
- **FR-016**: When the learner has no saved words or no words currently due (`2a`), the review view MUST display a clear empty state ("No saved words yet" or "All caught up for today") with a call-to-action to browse saved words or return to lessons.
- **FR-017**: Cards missing optional fields such as source context snippet, IPA pronunciation, or audio (`3a`) MUST render cleanly and remain reviewable.
- **FR-018**: Leaving or refreshing mid-session (`4a`) MUST preserve all already-submitted ratings in the primary data store while unreviewed cards remain in the due queue.
- **FR-019**: If a rating submission fails (`5a`), the system MUST display an error banner with a functional "Retry" button and MUST NOT advance to the next card or claim the review was saved.
- **FR-020**: Spaced-repetition scheduling MUST be deterministic server-side business logic and MUST NEVER invoke external AI services; FG09 spaced review MUST remain independent of Birdie AI (FG08).
- **FR-021**: Every review submission MUST include a client-generated unique review event identifier persisted as the immutable review history event's identifier; retrying the same identifier MUST be idempotent and MUST NOT double-apply spaced-repetition updates or duplicate review history.
- **FR-022**: Soft-deleted vocabulary entries MUST be excluded from due queues and MUST NOT be reviewable, while previously recorded review history events for those entries MUST remain intact.

### Security & Privacy Requirements

- **SR-001 (Protected Data & Ownership)**: Personal vocabulary entries (including personal notes, lesson context, spaced-repetition schedules, and review history events) are private learner data. Every read, detail, delete, due-queue, and review-submission operation MUST be scoped to the authenticated learner's identity.
- **SR-002 (Trust Boundary & Identity Derivation)**: The server MUST derive the learner's identity strictly from the authenticated server session principal and MUST ignore or reject any learner/user identifier supplied in client request payloads or query parameters.
- **SR-003 (Default-Deny Access)**: Unauthenticated requests to any Vocabulary Notebook or Spaced Review operation MUST be denied. Cross-learner read, delete, or review-submission attempts MUST fail as not found without leaking whether another learner's entry exists.
- **SR-004 (Input Validation)**: All learner-supplied fields (word, part of speech, Vietnamese meaning, personal note, source context, recall rating, and review submission identifier) MUST be validated at the server boundary for required presence, allowed enum values, valid identifier format, and reasonable length bounds before persistence.
- **SR-005 (Soft-Delete & Idempotency Integrity)**: Review submissions against soft-deleted cards MUST be rejected as not found without mutating schedule state or appending review history. Duplicate submissions carrying an already-processed review event identifier MUST NOT double-apply schedule transitions or create duplicate review events.

### Business Rules to Verify (Mandatory Unit & Integration Coverage)

- **BR-001**: Word normalization (trimming whitespace and case-folding) produces identical keys for equivalent word forms.
- **BR-002**: Duplicate detection for the same learner and word sense rejects creation with conflict metadata referencing the existing entry, while allowing different learners to save the same word independently.
- **BR-003**: Learner ownership enforcement ensures all list, detail, and delete operations filter strictly by the authenticated session's learner identity and cannot be bypassed via client payload fields.
- **BR-004**: Assessment-context eligibility rules allow the Save Vocabulary trigger only in eligible practice lessons (UC-LES-01) and post-submission practice reviews (UC-LES-03), and hide/block it in Placement Test, Zone Trial, and Mock Test.
- **BR-005**: UI state transitions accurately represent Loading, Error (with Retry), Empty (with Map/Lessons CTA), and populated list/detail/delete states without false-positive save feedback.
- **BR-006**: Deterministic spaced-repetition scheduling computes repeatable updates to learning state, ease factor, interval in days, repetitions, lapses, and next due timestamp for each of the four recall ratings (`Again`, `Hard`, `Good`, `Easy`) without external AI dependencies.
- **BR-007**: Due queue selection returns only active (non-soft-deleted) entries owned by the authenticated learner with `due_at <= now()`, ordered by earliest due timestamp first.
- **BR-008**: Idempotent review submission ensures that re-submitting the same client-generated review event identifier does not double-apply schedule updates or duplicate review history events.
- **BR-009**: Soft-delete integrity excludes soft-deleted entries from due queues and rejects review submissions for them as not found while preserving existing immutable review history events.
- **BR-010**: Review session UI state transitions enforce front-before-back flip, handle missing optional fields cleanly, preserve submitted ratings across mid-session reload, display error banner with Retry without advancing on save failure, and display accurate completion summaries and empty states (`No saved words yet` / `All caught up for today`).

### Key Entities *(include if feature involves data)*

- **Vocabulary Entry**: Represents a single word or phrase saved by a learner in their personal notebook. Key attributes: unique entry identifier, owning learner identifier (derived from session), display word/phrase, normalized word key, word sense/part of speech, Vietnamese meaning (static or user-provided), optional IPA pronunciation, optional audio reference, optional example sentence, optional personal note, source lesson identifier, source lesson title, TOEIC part, source context sentence, spaced-repetition schedule fields (learning state, ease factor, interval in days, repetitions, lapses, next due timestamp), soft-delete timestamp (when deleted), and creation timestamp.
- **Lesson Context**: Contextual metadata associated with where the learner encountered the word—lesson identifier, lesson title, TOEIC part, and source context sentence—used to pre-fill saves and render lesson context badges and detail views.
- **Vocabulary Review Event**: Represents an immutable historical record of a single flashcard recall rating submitted by a learner. Key attributes: client-generated unique review event identifier (used for idempotency), owning learner identifier, vocabulary entry identifier, submitted recall rating (`Again`, `Hard`, `Good`, `Easy`), resulting schedule snapshot (interval/due date), and review timestamp. Remains intact even if the parent vocabulary entry is later soft-deleted.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Learners can save an unfamiliar word from an eligible practice lesson or post-submission review in 3 clicks or fewer, with lesson context pre-filled automatically.
- **SC-002**: 100% of saved, viewed, and deleted vocabulary entries remain consistent and accurate after a full browser page reload.
- **SC-003**: 100% of duplicate save attempts for the same learner and word sense (including case and surrounding-whitespace variations) are prevented and return existing entry details without creating duplicate records.
- **SC-004**: 0% of restricted assessment screens (Placement Test, Zone Trial, Mock Test) display a Save Vocabulary button or trigger.
- **SC-005**: 100% of cross-learner read or delete attempts and unauthenticated requests are denied without exposing private learner data.
- **SC-006**: 0 external AI service calls are made during any Vocabulary Notebook save, lookup, list, detail, or delete workflow.
- **SC-007**: Learners can recover from transient load or save failures via the Error state's Retry action, and learners with zero saved words see the Empty state with a working link back to the Map/Lessons.
- **SC-008**: 100% of due review queues contain only active (non-soft-deleted) vocabulary cards belonging to the authenticated learner with due timestamp at or before the current time, ordered by earliest due timestamp first.
- **SC-009**: 100% of recall rating submissions (`Again`, `Hard`, `Good`, `Easy`) produce deterministic spaced-repetition schedule updates, persist an immutable review history event, display the updated next review schedule, and remain persisted after a full page reload or mid-session interruption.
- **SC-010**: 100% of retried review submissions carrying an already-processed review event identifier are handled idempotently with zero duplicate schedule applications and zero duplicate review history events.
- **SC-011**: 100% of failed rating submissions display an error banner with a working Retry control without advancing the flashcard or falsely claiming the rating was saved.
- **SC-012**: 0 external AI service calls are made during any spaced review queue load, schedule calculation, or rating submission workflow, and review remains fully operational even if Birdie AI (FG08) is unavailable.

## Assumptions

- Existing session-based authentication (FG01) is in place and provides the authenticated learner principal on every protected request.
- Eligible practice lessons (UC-LES-01) and post-submission attempt reviews (UC-LES-03) expose lesson metadata (lesson identifier, title, TOEIC part) and sentence text to pre-fill the Save Vocabulary action.
- Newly saved vocabulary entries are initialized with a default spaced-repetition schedule (e.g., initial learning state and immediate or initial due timestamp) so learners can begin reviewing saved words without manual scheduling setup.
- Spaced-repetition scheduling uses a deterministic SM-2-style algorithm executed solely on the server; exact interval constants and ease-factor bounds will be finalized in the implementation plan and covered by deterministic unit tests.
- Deleting a vocabulary entry in UC-VOC-01 performs a soft delete so it disappears from the learner's active notebook and due review queues while preserving existing immutable review history events for UC-VOC-02.
- Desktop browsers (1024px width and above, targeting Chrome, Edge, Firefox, and Safari) are the primary supported layout, with Vietnamese-capable typography and accessible keyboard/focus support.
- Editing an existing saved entry's meaning or personal note after saving remains out of scope unless added in a follow-up increment; learners can delete and re-save if needed.
