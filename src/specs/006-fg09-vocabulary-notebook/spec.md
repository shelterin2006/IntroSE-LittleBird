# Feature Specification: FG09 Vocabulary Notebook (UC-VOC-01)

**Feature Branch**: `feat/fg09-vocabulary-notebook`

**Created**: 2026-12-02

**Status**: Draft

**Input**: User description: "Update `specs/006-fg09-vocabulary-notebook/spec.md` for FG09 Vocabulary Notebook (UC-VOC-01: Save Vocabulary & Manage Personal Vocabulary List), covering Backend (T06) and Frontend (U03): 1. Functional Scope: Learners can save an unfamiliar word/phrase during an eligible practice lesson (UC-LES-01) or post-submission attempt review (UC-LES-03), pre-filled with lesson context (lesson_id, lesson title, TOEIC part, source sentence/context) and static Vietnamese meaning/personal note. Save Vocabulary button/trigger MUST NOT appear during restricted assessments (Placement Test, Zone Trial, Mock Test). Learners can open the Vocabulary Notebook page to view their saved words (word, part of speech, Vietnamese meaning, personal note, lesson context badge), view full word details (including source context sentence and lesson source), and delete a word from their notebook. All save, list, detail, and delete operations must persist directly in PostgreSQL and remain accurate after a full page reload (F5). 2. Business Rules & Security: Learner Ownership: Derive user_id strictly from the authenticated server session principal (`auth.FromContext`); never accept user_id from client payloads. Every read and delete query must filter by `user_id`. Reasonable Deduplication: Normalize words via `lower(btrim(word))`. Prevent saving duplicate entries for the same learner and word sense (return `409 Conflict` with existing entry info if already saved). Static Data Only: Dictionary meanings and UI instructions use static or user-provided data; NEVER call External AI APIs. Required UI States: Loading, Error (with Retry), and Empty state (with CTA back to Map/Lessons)."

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

### Edge Cases

- **Whitespace and case variations on save**: Saving `"  Invoice  "` when `"invoice"` (same word sense) is already saved for the same learner must be detected as a duplicate and rejected with conflict information pointing to the existing entry.
- **Blank or invalid word input**: Submitting an empty or whitespace-only word/phrase must be rejected with a clear validation message.
- **Missing static dictionary meaning**: If a learner saves a word/phrase that has no pre-populated static Vietnamese meaning, the learner can still enter their own Vietnamese meaning or personal note without calling any external AI service.
- **Unauthenticated access**: An unauthenticated user attempting to save, list, view details of, or delete vocabulary entries must be rejected.
- **Client-supplied ownership spoofing**: If a client request includes a forged learner identifier belonging to another user, the system must ignore it and strictly apply the authenticated session's learner identity.
- **Restricted assessment enforcement**: Even if a learner is inside a Placement Test, Zone Trial, or Mock Test, the Save Vocabulary trigger must be completely absent from the UI, and saving from a restricted assessment context must not be permitted.
- **Deleting an already-deleted or non-existent entry**: Attempting to delete an entry that does not exist or belongs to another learner must return a clean not-found response without modifying other data.
- **Vietnamese diacritics and long notes**: Words, Vietnamese meanings, personal notes, and source context sentences containing Vietnamese UTF-8 characters must be stored and rendered accurately.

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

### Security & Privacy Requirements

- **SR-001 (Protected Data & Ownership)**: Personal vocabulary entries (including personal notes and lesson context) are private learner data. Every read, detail, and delete operation MUST be scoped to the authenticated learner's identity.
- **SR-002 (Trust Boundary & Identity Derivation)**: The server MUST derive the learner's identity strictly from the authenticated server session principal and MUST ignore or reject any learner/user identifier supplied in client request payloads or query parameters.
- **SR-003 (Default-Deny Access)**: Unauthenticated requests to any Vocabulary Notebook operation MUST be denied. Cross-learner read or delete attempts MUST fail without leaking whether another learner's entry exists.
- **SR-004 (Input Validation)**: All learner-supplied fields (word, part of speech, Vietnamese meaning, personal note, source context) MUST be validated at the server boundary for required presence and reasonable length bounds before persistence.

### Business Rules to Verify (Mandatory Unit & Integration Coverage)

- **BR-001**: Word normalization (trimming whitespace and case-folding) produces identical keys for equivalent word forms.
- **BR-002**: Duplicate detection for the same learner and word sense rejects creation with conflict metadata referencing the existing entry, while allowing different learners to save the same word independently.
- **BR-003**: Learner ownership enforcement ensures all list, detail, and delete operations filter strictly by the authenticated session's learner identity and cannot be bypassed via client payload fields.
- **BR-004**: Assessment-context eligibility rules allow the Save Vocabulary trigger only in eligible practice lessons (UC-LES-01) and post-submission practice reviews (UC-LES-03), and hide/block it in Placement Test, Zone Trial, and Mock Test.
- **BR-005**: UI state transitions accurately represent Loading, Error (with Retry), Empty (with Map/Lessons CTA), and populated list/detail/delete states without false-positive save feedback.

### Key Entities *(include if feature involves data)*

- **Vocabulary Entry**: Represents a single word or phrase saved by a learner in their personal notebook. Key attributes: unique entry identifier, owning learner identifier (derived from session), display word/phrase, normalized word key, word sense/part of speech, Vietnamese meaning (static or user-provided), optional personal note, source lesson identifier, source lesson title, TOEIC part, source context sentence, and creation timestamp.
- **Lesson Context**: Contextual metadata associated with where the learner encountered the word—lesson identifier, lesson title, TOEIC part, and source context sentence—used to pre-fill saves and render lesson context badges and detail views.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Learners can save an unfamiliar word from an eligible practice lesson or post-submission review in 3 clicks or fewer, with lesson context pre-filled automatically.
- **SC-002**: 100% of saved, viewed, and deleted vocabulary entries remain consistent and accurate after a full browser page reload.
- **SC-003**: 100% of duplicate save attempts for the same learner and word sense (including case and surrounding-whitespace variations) are prevented and return existing entry details without creating duplicate records.
- **SC-004**: 0% of restricted assessment screens (Placement Test, Zone Trial, Mock Test) display a Save Vocabulary button or trigger.
- **SC-005**: 100% of cross-learner read or delete attempts and unauthenticated requests are denied without exposing private learner data.
- **SC-006**: 0 external AI service calls are made during any Vocabulary Notebook save, lookup, list, detail, or delete workflow.
- **SC-007**: Learners can recover from transient load or save failures via the Error state's Retry action, and learners with zero saved words see the Empty state with a working link back to the Map/Lessons.

## Assumptions

- Existing session-based authentication (FG01) is in place and provides the authenticated learner principal on every protected request.
- Eligible practice lessons (UC-LES-01) and post-submission attempt reviews (UC-LES-03) expose lesson metadata (lesson identifier, title, TOEIC part) and sentence text to pre-fill the Save Vocabulary action.
- Spaced repetition review scheduling and flashcard quizzes (later FG09 increments) are out of scope for UC-VOC-01; this specification covers saving, listing, inspecting details, and deleting personal vocabulary entries.
- Desktop browsers (1024px width and above, targeting Chrome, Edge, Firefox, and Safari) are the primary supported layout, with Vietnamese-capable typography and accessible keyboard/focus support.
- Editing an existing saved entry's meaning or personal note after saving is out of scope for UC-VOC-01 unless added in a follow-up increment; learners can delete and re-save if needed.
