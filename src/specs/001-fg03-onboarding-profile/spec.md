# Feature Specification: FG03 - Learner Onboarding and Diagnostic Assessment
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

**Feature Branch**: `feat/fg03-onboarding-profile`

**Created**: 2026-11-18 · **Updated**: 2026-11-19

**Status**: Draft

**Input**: User description: "Khởi tạo Profile, Onboarding và Diagnostic Assessment với dữ liệu mẫu, bổ sung Daily Study Commitment và Learning Motivation"

## User Scenarios & Testing *(mandatory)*
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

### User Story 1 - Initial Profile Setup & Study Preferences (Priority: P1)

As a newly registered learner, I want to set up my basic profile (Display Name, Occupation) and select my Daily Study Commitment and Learning Motivation so that the system can personalize my learning journey, establish achievable daily pacing, and tailor future Birdie AI encouragement.

**Why this priority**: Essential for establishing learner identity, motivation context, and daily commitment within the system and the Featherport virtual world before any learning or diagnostic evaluation begins.

**Independent Test**: Can be fully tested by loading the Welcome / Profile Setup screen, entering Display Name and Occupation, selecting Daily Study Commitment (e.g., 15 mins, 30 mins, 45 mins, 60+ mins/day) and Learning Motivation (e.g., University Graduation, Job Application, Career Promotion, Self-Improvement), and verifying all selected data is validated and saved in the onboarding state.

**Acceptance Scenarios**:

1. **Given** a new user logging in for the first time, **When** the Profile Setup screen renders, **Then** the user is prompted to enter a Display Name and Occupation, and select their Daily Study Commitment (options: 15 mins, 30 mins, 45 mins, 60+ mins/day) and Learning Motivation (options: University Graduation, Job Application, Career Promotion, Self-Improvement).
2. **Given** the user is on the profile setup screen, **When** they attempt to click "Next" without entering a Display Name, **Then** the system displays a validation error and prevents progression.
3. **Given** the user is on the profile setup screen, **When** they do not select a Daily Study Commitment or Learning Motivation, **Then** the system requires a valid selection (or applies clearly marked defaults) before allowing progression to the next step.
4. **Given** a learner selects "30 mins/day" as their commitment and "Job Application" as their motivation, **When** they click "Next", **Then** the system records these selections in the profile draft and advances to the Diagnostic Assessment (or Skip Assessment flow).

---

### User Story 2 - Diagnostic Assessment with Mock Data & Disabled AI (Priority: P1)

As a learner, I want to take a short placement test upon onboarding so that the system can accurately determine my current TOEIC level and suggest an appropriate target score in a focused, distraction-free environment without AI assistance.

**Why this priority**: Core requirement of FG03 to evaluate the user's initial capability and route them to the correct difficulty level (e.g., `<300`, 300-400, 400-500, 500-650, 650+) on the game map. AI must be strictly disabled to ensure an honest diagnostic baseline.

**Independent Test**: Can be fully tested by loading the mock JSON test data, answering questions in the distraction-free quiz UI, verifying Birdie AI remains completely hidden and disabled throughout, and viewing the calculated score and suggested Target Score.

**Acceptance Scenarios**:

1. **Given** the user has completed the profile setup, **When** they proceed to the assessment, **Then** the system loads a distraction-free test UI displaying questions from the mock JSON data.
2. **Given** the user is taking the assessment, **When** they view any question or test screen, **Then** the Birdie AI Assistant widget is strictly disabled and hidden from the interface to prevent assistance and ensure an accurate diagnostic evaluation.
3. **Given** the user is taking the assessment, **When** they submit their final answer, **Then** the system calculates the score locally, assigns an evaluated proficiency tier, and transitions to Goal Selection displaying a suggested Target Score (e.g., TOEIC LR 650).
4. **Given** the user reaches Goal Selection, **When** the screen renders, **Then** the system displays their evaluated level, recommended target score, previously selected Daily Study Commitment, and Learning Motivation, allowing the learner to review and confirm their goals.

---

### User Story 3 - Abandoned Test Recovery (Priority: P2)

As a learner who accidentally closed the browser during the placement test, I want the system to remember my progress and profile draft so that I don't have to restart the test or re-enter my profile information and study preferences.

**Why this priority**: Prevents user frustration and drop-off during the crucial onboarding phase.

**Independent Test**: Can be tested by selecting an answer, refreshing the page, and verifying the test resumes at the last answered question with the profile draft (Display Name, Occupation, Daily Study Commitment, Learning Motivation) intact.

**Acceptance Scenarios**:

1. **Given** the user is halfway through the diagnostic assessment, **When** they close or refresh the browser, **Then** their current question index, answers, and profile draft (including Daily Study Commitment and Learning Motivation) are saved to LocalStorage.
2. **Given** the user returns to the application with an incomplete test, **When** they reload the page, **Then** they are immediately redirected back to the ongoing assessment with their profile preferences intact before accessing the main Map.

---

### User Story 4 - Skip Assessment for Absolute Beginners (Alternative Flow) (Priority: P2)

As an absolute beginner with little or no prior TOEIC experience, I want to click a "Skip Assessment" button to bypass the diagnostic test and start directly at the lowest proficiency level (`<300`) while confirming my Target Score, Daily Study Commitment, and Learning Motivation so that I can avoid frustration and begin learning right away.

**Why this priority**: Prevents early drop-off and anxiety for absolute beginners who already know they need to start from foundational lessons.

**Independent Test**: Can be fully tested by completing Profile Setup, clicking "Skip Assessment", and verifying the test is bypassed, the starting proficiency tier is set to `<300`, and the learner is routed directly to Goal Selection with their Daily Study Commitment and Learning Motivation preserved.

**Acceptance Scenarios**:

1. **Given** a new learner who has completed Profile Setup (or is viewing the diagnostic assessment), **When** they click **"Skip Assessment"**, **Then** the system bypasses all diagnostic test questions without requiring answers, assigns the lowest proficiency tier (`<300`), and transitions directly to Goal Selection.
2. **Given** a learner who bypassed the assessment via **"Skip Assessment"**, **When** the Goal Selection screen renders, **Then** the system clearly displays `<300` as their starting level, suggests an appropriate entry-level Target Score, displays their selected Daily Study Commitment and Learning Motivation, and allows them to confirm their goal to complete onboarding (`is_new_user = false`).
3. **Given** a learner who already started the diagnostic assessment and then chooses **"Skip Assessment"**, **When** they confirm skipping, **Then** any saved in-progress assessment state is cleared so reloading does not return them to the bypassed test, while their profile preferences (Daily Study Commitment, Learning Motivation) remain preserved.

---

### Edge Cases

- What happens when the user scores exactly 0% or 100% on the mock test? The system defaults them to the lowest (`<300`) or highest available tier respectively, ensuring the Target Score and Goal Setting UI does not break.
- How does system handle missing audio files in the mock data for Listening questions? The UI will display a fallback "Audio unavailable" message and allow skipping the question to prevent blocking the flow.
- What happens if a learner clicks **"Skip Assessment"** accidentally? The action is styled as a secondary choice (not the primary call-to-action) and asks for brief confirmation that they want to start at the `<300` beginner tier before bypassing the test.
- What happens if a learner clicks **"Skip Assessment"** after answering some questions? Partial answers are discarded, any saved in-progress assessment state is cleared, and the learner is assigned the `<300` starting tier directly.
- What happens if a learner wants to adjust their Daily Study Commitment or Learning Motivation during Goal Setting? The Goal Setting step allows reviewing and modifying Daily Study Commitment and Learning Motivation before final profile confirmation.
- Can Birdie AI be accessed via keyboard shortcuts, URL parameters, or floating widgets during the Diagnostic Assessment? No. Birdie AI MUST remain strictly disabled and inaccessible until the diagnostic assessment is finished or skipped and the learner completes onboarding.

## Requirements *(mandatory)*
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

### Functional Requirements

- **FR-001**: System MUST allow users to input and save their Display Name and Occupation during Profile Setup.
- **FR-002**: System MUST allow users to select their **Daily Study Commitment** from predefined options (15 mins/day, 30 mins/day, 45 mins/day, 60+ mins/day) during Profile Setup / Goal Setting.
- **FR-003**: System MUST allow users to select their primary **Learning Motivation** (University Graduation, Job Application, Career Promotion, Self-Improvement) during Profile Setup / Goal Setting to provide context for future Birdie AI encouragement.
- **FR-004**: System MUST present the Placement Test immediately after profile setup, while providing an explicit **"Skip Assessment"** alternative flow for absolute beginners.
- **FR-005**: System MUST load test questions (Listening and Reading) from a static mock JSON structure.
- **FR-006**: System MUST strictly disable and hide the Birdie AI Assistant and all gamification distractions throughout the Placement Test to ensure distraction-free and independent evaluation.
- **FR-007**: System MUST calculate the starting proficiency level locally (or assign `<300` when skipped) and recommend an appropriate target TOEIC score.
- **FR-008**: System MUST allow learners to review and confirm their complete goal package (Target Score, Daily Study Commitment, Learning Motivation) on the Goal Selection screen prior to completing onboarding.
- **FR-009**: System MUST persist the user's onboarding completion status (`is_new_user = false`) and complete profile (including Daily Study Commitment and Learning Motivation) to the application state/database upon final confirmation.
- **FR-010**: System MUST allow absolute beginners to click **"Skip Assessment"** to bypass the diagnostic test, assign the lowest proficiency tier (`<300`), clear any incomplete test progress, and route directly to Goal Selection while retaining their selected Daily Study Commitment and Learning Motivation.

### Key Entities *(include if feature involves data)*
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

- **Learner Profile**: Represents the user's personalized onboarding data:
  - `displayName`: string — Learner's chosen identity.
  - `occupation`: string — Current role or occupation.
  - `dailyStudyTime` / `dailyStudyCommitment`: string — Available daily study time commitment (15 mins, 30 mins, 45 mins, 60+ mins/day).
  - `learningMotivation`: string — Primary reason for taking TOEIC (University Graduation, Job Application, Career Promotion, Self-Improvement) to provide context for future Birdie AI encouragement.
  - `currentLevel` / `evaluatedBand`: string — Evaluated score band (e.g., `<300`, `300-400`, `400-500`, `500-650`, `650+`).
  - `targetScore`: number — Selected target TOEIC score (e.g., 450, 650, 800).
  - `assessmentSkipped`: boolean — Flag indicating whether the diagnostic test was bypassed via the Skip Assessment flow.
  - `is_new_user`: boolean — Onboarding status flag (`true` during onboarding, set to `false` upon final goal confirmation).
  - `completedAt`: string (timestamp) — Completion timestamp of onboarding.
- **Diagnostic Assessment (Mock)**: A JSON structure containing `assessment_id`, `total_questions`, `questions` (with `id`, `skill`, `part`, `audio_url`, `text`, `options`, `correct_answer`).
- **Birdie AI Context (Future Interaction Context)**: Profile metadata (Learning Motivation, Daily Study Commitment, Target Score, Proficiency Level) stored to personalize future Birdie AI cheer messages, study reminders, and milestone celebrations after onboarding. Strictly deactivated during the Diagnostic Assessment.

## Success Criteria *(mandatory)*
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

### Measurable Outcomes

- **SC-001**: Users can complete Profile Setup (including Daily Study Commitment and Learning Motivation selection) and Goal Selection in under 2 minutes.
- **SC-002**: 100% of successfully completed onboarding profiles capture valid Daily Study Commitment and Learning Motivation values alongside Display Name and Target Score.
- **SC-003**: The frontend correctly calculates the mock test score and assigns the correct proficiency tier 100% of the time without backend dependency.
- **SC-004**: The UI maintains a distraction-free layout with Birdie AI strictly 100% disabled and hidden during all Diagnostic Assessment screens.
- **SC-005**: Absolute beginners choosing **"Skip Assessment"** can bypass the diagnostic test, receive the `<300` starting tier, and confirm their Target Score and study preferences in under 1 minute without encountering any blocked step.

## Assumptions
Performed by: AI-assisted draft | Reviewed by: Pending peer review | Edited by: AI-assisted draft

- The project's UI design system (colors `#07060f`, `#fcee0a`, cut corners) is already defined and available for implementation.
- Predefined Daily Study Commitment choices are 15 mins/day, 30 mins/day, 45 mins/day, and 60+ mins/day.
- Predefined Learning Motivation choices are University Graduation, Job Application, Career Promotion, and Self-Improvement.
- Birdie AI features (encouragement, chat, nudges) are scheduled for subsequent functional groups/sprints; during FG03 onboarding and diagnostic testing, Birdie AI is strictly disabled.
- The backend API for saving the final user profile will be ready for integration in the next sprint; until then, LocalStorage and console logs serve as proof of completion.
- The mock JSON data will not exceed 5-10 questions to keep the demo quick and manageable.
- Learners who choose **"Skip Assessment"** are assigned the lowest tier (`<300`) with an entry-level recommended Target Score (such as 450) and may still choose any available Target Score before completing onboarding.
