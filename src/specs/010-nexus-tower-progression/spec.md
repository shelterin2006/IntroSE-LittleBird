# Feature Specification: Minimal NEXUS Tower Progression (TASK-80)

**Feature Branch**: `feat/nexus-tower-progression` *(planned branch from `staging`; not auto-created)*

**Created**: 2026-12-14

**Status**: Draft

**Jira**: [TASK-80](https://nguyendiepthan.atlassian.net/browse/TASK-80) (`S5 | P1 | Tech | Implement minimal Next Tower progression`)

**Owner**: Huỳnh Thanh Phúc (`htphuc2413`) | **Reporter**: Diệp Thân Nguyễn

**Product Capability**: FG10 (Tower Mock Examination) with FG03 (NEXUS Diagnostic Scan) & FG05 (Level Progression)

**Input**: User description: "thuc hien speckit-specify cho task80 luon — S5 | P1 | Tech | Implement minimal Next Tower progression: Sau scan/hội thoại, chuyển sang luyện đề dạng leo tháp; mở khóa test theo level. Phối hợp Dũng để dùng cùng quy tắc level/map; chốt ngưỡng cụ thể trước triển khai vì biên bản chỉ nêu ví dụ. AC: luồng chuyển hoạt động, khóa/mở đúng rule và giữ tiến trình; không over-engineer. Mốc đề xuất: 13/12."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Post-Scan & Dialogue Transition to NEXUS Tower (Priority: P1)

As a learner who has completed the NEXUS diagnostic scan (or onboarding dialogue), I want a clear, working transition into the NEXUS Tower progression view so I can immediately see my starting tower floor and begin climbing through level-gated practice tests.

**Why this priority**: The transition from scan/dialogue into the Tower is the primary entry journey defined in TASK-80; without it, learners hit a dead end after completing their diagnostic scan.

**Independent Test**: Complete (or load an account with a completed) NEXUS diagnostic scan, trigger the transition action from the post-scan/dialogue screen, and confirm the learner lands on the NEXUS Tower view showing their current level and available tower floors.

**Acceptance Scenarios**:

1. **Given** a learner has completed the NEXUS diagnostic scan or introductory dialogue, **When** they select the transition action to enter NEXUS Tower, **Then** they are taken directly to the NEXUS Tower progression view showing their current learner level and ordered tower floors.
2. **Given** a learner has not yet completed the initial diagnostic scan, **When** they visit the NEXUS Tower entry point, **Then** the system clearly guides them to complete the diagnostic scan first (or shows locked/baseline state per scan status) without crashing or showing a broken screen.
3. **Given** a returning learner who already completed the scan, **When** they open NEXUS Tower from the world navigation, **Then** they land directly on the Tower progression view without having to repeat the diagnostic scan or onboarding dialogue.

---

### User Story 2 - Level-Gated Tower Floor Unlocking (Priority: P1)

As a learner climbing NEXUS Tower, I want tower tests/floors to unlock strictly according to the platform's shared learner level progression rule (Levels 1–10, aligned with world map unlocks), so I always know which floor I can challenge now and what level is required for higher floors.

**Why this priority**: Accurate lock/unlock enforcement aligned with the shared level/map rule is a core TASK-80 acceptance criterion and ensures fair, consistent progression across the entire platform.

**Independent Test**: View the Tower as learners at different levels (e.g., Level 1 vs. higher levels), verify unlocked floors can be started, confirm locked floors display their required level and refuse start attempts (including direct navigation), and confirm leveling up unlocks the corresponding floor automatically.

**Acceptance Scenarios**:

1. **Given** a learner at Level 1, **When** they view NEXUS Tower, **Then** every floor whose required level is `<= 1` is shown as **Unlocked** and can be started, while every floor with a higher required level is shown as **Locked** with its exact required level clearly displayed (e.g., `Requires Lv 3`).
2. **Given** a learner attempts to start a locked Tower floor (via UI or direct request), **When** the system evaluates access against the learner's authoritative level, **Then** the start is denied with a clear message stating the required level, and no attempt is created.
3. **Given** a learner earns experience elsewhere in the platform and reaches the required level for a locked Tower floor, **When** they return to NEXUS Tower, **Then** that floor is automatically shown as **Unlocked** using the same shared level calculation as world map unlocks.

---

### User Story 3 - Persistent Tower Climb Progress (Priority: P2)

As a learner working through NEXUS Tower tests, I want my progress on each floor (in-progress attempt, completed status, and best internal score) to be saved reliably across page reloads and sessions, so I never lose my climb progress.

**Why this priority**: Retaining progress across sessions is an explicit TASK-80 acceptance criterion and makes the Tower climb meaningful without over-engineering extra gamification layers.

**Independent Test**: Start a Tower floor test, reload the page and confirm the in-progress attempt can be resumed; submit the test, reload the page and confirm the floor displays as cleared with its saved internal score/result while preserving unlocked state.

**Acceptance Scenarios**:

1. **Given** a learner has started an unlocked Tower floor test and leaves or refreshes the page before submitting, **When** they return to NEXUS Tower, **Then** that floor shows **In Progress** and provides a **Continue / Resume** action that restores their active attempt.
2. **Given** a learner submits a Tower floor test, **When** grading finishes and they return to NEXUS Tower (or refresh the page), **Then** the floor displays **Cleared** along with their saved internal result (e.g., correct count / percentage), and the progress persists across sessions.
3. **Given** a learner replays a previously cleared Tower floor, **When** they complete the replay, **Then** their cleared status is preserved and their best recorded result is never downgraded by a lower replay score.

---

### Edge Cases

- **Direct URL / bypassed start on locked floor**: A learner navigating directly to a locked floor's start action must be denied by authoritative level validation with zero attempt creation.
- **Level boundary off-by-one**: A learner at `requiredLevel - 1` must remain locked; a learner at exactly `requiredLevel` must be unlocked.
- **Double-submit / retry on floor start or completion**: Retrying start on an active floor resumes the existing active attempt rather than creating duplicate concurrent attempts; retrying submission does not duplicate completion rewards or corrupt saved best scores.
- **Unavailable or archived floor content**: If a floor's underlying test is archived or unavailable, existing completed history for that floor remains viewable while new starts are cleanly rejected with a clear status message.
- **No over-engineering boundary**: Features outside minimal Tower progression (leaderboards, seasonal resets, complex boss mechanics, custom currency, or separate XP systems) are explicitly excluded.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001 (Post-Scan / Dialogue Transition)**: After completing the NEXUS diagnostic scan or introductory dialogue, the system MUST provide a clear, working transition into the NEXUS Tower progression view without requiring extra setup steps.
- **FR-002 (Shared Level Rule Alignment)**: Tower floor unlock eligibility MUST use the exact same authoritative learner level (`1`–`10`) and experience-to-level thresholds used by world map unlocks (coordinated with the FG05/world-map progression rule), with zero duplicated or divergent level formulas.
- **FR-003 (Fixed Floor & Level Threshold Schedule)**: NEXUS Tower MUST present an ordered 3-floor progression using the shared learner level scale (`Lv 1–10`):
  - **Floor 1 (Entry Drill)**: unlocks at **Level 1** (`requiredLevel = 1`).
  - **Floor 2 (Mid-Tier Mock)**: unlocks at **Level 3** (`requiredLevel = 3`).
  - **Floor 3 (Tower Trial)**: unlocks at **Level 5** (`requiredLevel = 5`).
- **FR-004 (Authoritative Lock/Unlock Enforcement)**: Every Tower floor MUST display a clear state (`Locked`, `Unlocked`, `In Progress`, `Cleared`) and its required level; attempting to start any floor where `learner.level < floor.requiredLevel` MUST be denied authoritatively before creating an attempt.
- **FR-005 (Persistent Climb Progress)**: For each learner and Tower floor, the system MUST persist active attempt state, cleared status, and best internal score across page reloads and sessions, allowing learners to resume active attempts or replay cleared floors without losing prior best results.
- **FR-006 (Minimal, Non-Over-Engineered Experience)**: The Tower progression interface MUST remain minimal and focused—displaying learner level, ordered floors with lock/progress indicators, and direct Start/Continue/Review/Replay actions—reusing existing test-taking and grading flows without adding unrelated gamification systems.
- **FR-007 (Assessment Integrity & Framing)**: Tower practice/mock results MUST be presented as internal learning results (never guaranteed official TOEIC scores), pre-submission answer keys and explanations MUST remain hidden, and AI assistance MUST respect restricted assessment rules (no answer disclosure during active Tower tests).

### Business Rules to Verify *(Constitution Core Principle II)*

All Tower progression and access business rules MUST have deterministic companion unit tests covering normal, boundary, and rejection/failure cases:

1. Shared level-threshold evaluation (`learner.level < requiredLevel` → locked/denied; `learner.level == requiredLevel` → unlocked; `learner.level > requiredLevel` → unlocked).
2. Floor state derivation (`Locked`, `Unlocked`, `In Progress`, `Cleared`) from authoritative learner level and persisted attempt history.
3. Best-score retention rule on replay (higher score updates best; lower replay score preserves previous best; cleared status never reverts).
4. Post-scan transition eligibility and returning-learner direct entry behavior.
5. Authorization & access-denial checks (unauthenticated user denied; locked-floor start denied; cross-learner attempt access denied).

### Security Requirements *(Constitution Core Principle I)*

- **Protected Data**: Learner attempt records, progress/level state, pre-submission answer keys, and explanations.
- **Trust Boundaries**: (1) Learner client requests to view Tower state or start a Tower floor vs. authoritative backend progression/authorization boundary; (2) Cross-learner ownership boundary on attempts and progress.
- **Applicable Threats**: Bypassing level locks via direct API/URL calls; viewing another learner's Tower progress or attempts; pre-submission answer-key/explanation leakage; duplicate reward/attempt creation on retry.
- **Required Controls & Acceptance Checks**:
  - Enforce authentication and learner-role authorization on all Tower progression and start operations; deny unauthenticated or unauthorized access by default.
  - Enforce `learner.level >= floor.requiredLevel` authoritatively on the backend (never rely solely on disabled UI buttons).
  - Verify learner A cannot read, resume, or submit learner B's Tower attempts.
  - Verify pre-submission payloads omit answer keys and explanations, and restricted Birdie hint mode applies during active Tower tests.

### Key Entities *(include if feature involves data)*

- **Tower Floor**: An ordered milestone in NEXUS Tower with floor number, title, description, required learner level (`1`–`10`), and linked published assessment/test.
- **Learner Tower Progress**: Per-learner, per-floor status derived from persisted level and attempts: lock status (`Locked` / `Unlocked`), active attempt reference (`In Progress`), completion flag (`Cleared`), and best internal score.
- **Tower Attempt**: An instance of a learner taking an unlocked Tower floor test, tracking in-progress answers, submission status, and internal grading outcome.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001 (Transition Flow)**: 100% of test learners who finish the NEXUS diagnostic scan/dialogue can transition into NEXUS Tower in 1 click and see their current level and floor list without errors.
- **SC-002 (Lock/Unlock Accuracy)**: 100% of level-boundary test cases (`level = required - 1`, `required`, `required + 1`) enforce the exact shared level/map rule on both UI display and authoritative start validation, with 0 unauthorized starts on locked floors.
- **SC-003 (Progress Persistence)**: 100% of active and completed Tower floor attempts retain their status (`In Progress` / `Cleared`) and best internal score across page reloads and re-logins.
- **SC-004 (Minimal Scope Discipline)**: Tower progression delivers the complete scan → Tower → unlocked test → saved progress journey reusing existing level and assessment infrastructure with 0 over-engineered out-of-scope features.
- **SC-005 (Security & Assessment Integrity)**: 0 locked-floor bypasses, 0 cross-learner data exposures, and 0 pre-submission answer-key leaks across automated and manual security checks.

## Assumptions

- **Shared Level System**: The existing 10-level learner progression (`Lv 1–10`, computed from persisted EXP in FG05 and used by world map unlocks in TASK-47) is the single source of truth for Tower unlock eligibility.
- **Existing Assessment/Attempt Delivery**: Tower floors reuse the platform's existing published assessment/lesson delivery and grading flows rather than introducing a separate exam engine.
- **Desktop Priority**: Target usability follows the Constitution's desktop baseline (`1280×800` down to `1024px` without horizontal scroll, keyboard-accessible controls, visible focus, and state indicators beyond color).
- **Delivery Timeline**: Target milestone noted in TASK-80 is 2026-12-13, supporting Sprint 5 completion and Final Product Demo on 2026-12-18.
