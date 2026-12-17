# Feature Specification: Interactive User Tutorial (TASK-93)

**Feature Branch**: `feat/task-93-user-tutorial`  
**Jira Task**: `TASK-93` (`S5 | P0 | UI | Add tutorial for user`)  
**Owner**: `htphuc2413`  
**Created**: 2026-12-17  
**Status**: Ready for Planning  
**Input**: Jira `TASK-93` — "S5 | P0 | UI | Add tutorial for user" (Sprint 5 P0 UI deliverable for Final Product Demo).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - First-Visit Guided Walkthrough for New Learners (Priority: P1)

When a newly signed-in learner enters the main learning workspace for the first time, an interactive step-by-step tutorial opens automatically to introduce Little Bird's core features (District Map controls, Seven Sectors & TOEIC Parts 1–7 gigs, NEXUS Scan & Timed Mock Tests, Memory Chip vocabulary review, and Birdie AI + Hero Sheet).

**Why this priority**: First-time learners landing on the 2D Night City map need immediate, clear guidance on how to move, open lessons, take assessments, and use Birdie without guessing.

**Independent Test**: Sign in as a learner with no saved tutorial status and navigate to `/learn/map`. Verify the tutorial modal opens automatically at Step 1 of 5, allows stepping through all 5 steps (`Next` / `Back` / step indicators / keyboard arrows), and saves completion when clicking `Finish` so reloading or navigating does not re-open it automatically.

**Acceptance Scenarios**:

1. **Given** a signed-in learner with no recorded tutorial completion or dismissal on `/learn/map`, **When** the learner workspace loads, **Then** the interactive tutorial modal opens automatically at Step 1 of 5.
2. **Given** the tutorial modal is open on Step 1, **When** the learner clicks `Next` (or presses `ArrowRight`) through Steps 2–5 and clicks `Finish`, **Then** the modal closes and records the learner's tutorial as completed so it does not auto-open on subsequent visits.
3. **Given** the tutorial modal is open on any step, **When** the learner clicks `Skip`, presses `Escape`, or clicks the modal backdrop, **Then** the modal closes and records the tutorial as dismissed so it does not interrupt future visits.
4. **Given** a learner is on the onboarding flow (`/learn/onboarding`) or an active exam attempt (`/learn/attempts/:id`, `/learn/mock-exams/attempts/:id`), **When** the page loads, **Then** the tutorial NEVER auto-opens.
5. **Given** an administrator (`admin`) is signed in on `/admin/*`, **When** the admin workspace loads, **Then** the learner tutorial never opens and its trigger control is hidden.

---

### User Story 2 - Replay Tutorial Anytime from Navigation Header (Priority: P1)

Any signed-in learner can reopen and replay the interactive tutorial at any time from a dedicated `Tutorial` control in the main navigation bar, even after previously completing or skipping it.

**Why this priority**: Learners who skipped the walkthrough on first visit—or presenters demonstrating the app—need a single-click way to revisit controls and feature guidance.

**Independent Test**: Mark the tutorial as completed for a learner, navigate to any learner page (e.g., `/learn/map`, `/learn/diagnosis`, `/vocabulary`, `/learn/profile`), click `Tutorial` in the header, and verify the modal opens cleanly at Step 1.

**Acceptance Scenarios**:

1. **Given** a learner who already completed or skipped the tutorial, **When** they click `Tutorial` in the main header, **Then** the tutorial modal opens starting at Step 1 of 5.
2. **Given** the learner opens the tutorial manually and clicks a step's quick-jump destination button (e.g., `Open District Map`, `Open NEXUS Scan`, `Open Word Vault`, `Open Hero Sheet`), **Then** the modal closes cleanly and navigates to that destination.

---

### User Story 3 - Per-Account Persistence & Resilient Storage Handling (Priority: P2)

Tutorial completion/dismissal status is scoped per learner account in browser storage so two learners sharing a browser each receive their own first-visit walkthrough, and unavailable or corrupted storage degrades gracefully without crashing.

**Why this priority**: Shared demo machines and classroom computers frequently switch between multiple learner accounts.

**Independent Test**: Complete the tutorial as Learner A, sign in as Learner B in the same browser, and verify Learner B still sees the first-visit tutorial while Learner A does not. Simulate storage throwing an exception or returning corrupted JSON and verify the tutorial still opens and closes safely.

**Acceptance Scenarios**:

1. **Given** Learner A completed the tutorial, **When** Learner B signs in on the same browser, **Then** Learner B's tutorial status is independent and auto-opens once.
2. **Given** browser storage is unavailable (private mode / quota error) or contains invalid data, **When** the tutorial state is read or written, **Then** no unhandled error occurs and the learner can still open, navigate, and close the tutorial normally.

---

### Edge Cases

- Rapidly clicking `Next` past the final step or `Back` before Step 1 MUST clamp safely within `[0, totalSteps - 1]`.
- Pressing `ArrowRight` / `ArrowLeft` navigates steps when the dialog is open without leaking key events to underlying canvas controls while focused in the dialog.
- Clicking inside the dialog content MUST NOT dismiss the modal; only clicking the backdrop outside the dialog bounds, clicking `Skip`/`Close`/`Finish`, or pressing `Escape` closes it.
- Viewing on `1024px`–`1280px` desktop viewports and narrow mobile viewports MUST keep all tutorial content readable with internal scrolling if needed and zero horizontal overflow.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a 5-step interactive tutorial covering Little Bird's primary learner journeys: (1) District Map & movement controls, (2) Seven Sectors & TOEIC Parts 1–7 gigs, (3) NEXUS Scan, Tower & Timed Mock Tests, (4) Memory Chip · Word Vault & flashcard review, and (5) Birdie AI Tutor & Hero Sheet.
- **FR-002**: System MUST auto-open the tutorial once per learner account when the learner visits an eligible learner workspace route (excluding `/learn/onboarding` and active exam attempts) and has no saved `completed` or `dismissed` status.
- **FR-003**: System MUST provide a persistent `Tutorial` button in the learner navigation header so learners can reopen the walkthrough from Step 1 at any time.
- **FR-004**: System MUST hide both the auto-open behavior and the `Tutorial` trigger for non-learner roles (such as `admin`).
- **FR-005**: System MUST support step navigation via `Next`, `Back`, clickable step indicators, and keyboard `ArrowLeft`/`ArrowRight`, plus dismissal via `Skip`, `Finish`, `Close`, `Escape`, and backdrop click.
- **FR-006**: System MUST allow optional quick-jump navigation from tutorial steps to their corresponding learner routes, closing the tutorial cleanly upon navigation.
- **FR-007**: System MUST persist completion/dismissal status per learner ID in client-side storage without storing PII (no email, name, or credentials) and handle storage errors gracefully.

### Security & Privacy Requirements

- **SR-001 (Role Boundary)**: Tutorial controls and auto-open logic MUST only activate for authenticated `learner` sessions; `admin` and unauthenticated users MUST NOT see or trigger learner tutorial navigation.
- **SR-002 (Assessment Integrity)**: Tutorial MUST NEVER auto-open during active exam or timed mock test attempts (`/learn/attempts/*`, `/learn/mock-exams/attempts/*`).
- **SR-003 (Data Minimization)**: Client-side persistence MUST store only an opaque learner ID key suffix and a non-sensitive status token (`"completed"` or `"dismissed"`). No personal data, tokens, or secrets may be stored.

### Key Entities

- **TutorialStep**: Ordered walkthrough step with `id`, `eyebrow`, `title`, `summary`, `tips[]`, visual badge (`icon` or `portrait`), and optional quick-jump `ctaLabel` + `route`.
- **TutorialStatus**: Per-learner persistence state (`"unseen" | "completed" | "dismissed"`) stored under a versioned per-user key.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A new learner landing on `/learn/map` sees the guided tutorial automatically within 1 render frame and can complete all 5 steps in under 60 seconds.
- **SC-002**: Any learner can reopen the tutorial in 1 click from the top navigation bar across all learner shell pages.
- **SC-003**: Tutorial dismissal/completion persists reliably across reloads for the same learner while remaining isolated from other accounts on the same browser.
- **SC-004**: Zero regressions in existing learner, quest, diagnostic, vocabulary, mock exam, and admin flows (100% existing client tests pass alongside new tutorial unit tests).

## Assumptions

- Client-side per-user persistence (`localStorage` keyed by `user.id`) is sufficient for Sprint 5 without adding a new backend database migration or API endpoint.
- Copy uses clear English matching the existing Little Bird cyberpunk UI vocabulary (`District Map`, `Seven Sectors`, `NEXUS Scan`, `Timed Mock Tests`, `Word Vault`, `Birdie`, `Hero Sheet`).
