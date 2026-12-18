# Feature Specification: Generate and Manually Review Teaching Lessons (TASK-79)

**Feature Branch**: `feat/generate-teaching-lessons` *(planned branch from `staging`; not auto-created)*

**Created**: 2026-12-14

**Status**: Draft

**Jira**: [TASK-79](https://nguyendiepthan.atlassian.net/browse/TASK-79) (`S5 | P0 | Content | Generate and manually review teaching lessons`)

**Owner**: Huỳnh Thanh Phúc (`htphuc2413`) | **Reporter**: Diệp Thân Nguyễn

**Product Capability**: FG02 (Administration and Learning Content Management) & FG04 (TOEIC Listening and Reading Lessons)

**Input**: User description: "giai quyet TASK-79 — S5 | P0 | Content | Generate and manually review teaching lessons: Dùng script Python sinh 2–3 đề và teaching tương ứng cho vocabulary, reading, grammar; bổ sung tips phù hợp. Rà soát thủ công nội dung, đáp án và lời giải trước khi nhập dữ liệu. Không mở rộng thêm đợt user test (10 người hiện tại đủ theo cuộc họp). AC: dữ liệu hợp lệ, lesson hiển thị được, có checklist review. Mốc đề xuất: 13/12."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Generate Validated Teaching & Practice Lesson Packages (Priority: P1)

As a content contributor, I want to generate 2 to 3 structured TOEIC lesson packages covering **vocabulary**, **reading**, and **grammar**—each pairing practice questions with corresponding teaching explanations and targeted study tips—and automatically validate every package against content rules before manual review.

**Why this priority**: Generating well-structured, rule-compliant lesson packages is the prerequisite for both manual review and learner delivery; invalid or incomplete data cannot enter the platform.

**Independent Test**: Run the generation and validation workflow to produce 2–3 lesson packages covering vocabulary, reading, and grammar, and verify that every generated package passes all structural, completeness, and consistency checks with zero schema or business-rule errors.

**Acceptance Scenarios**:

1. **Given** the content-generation workflow is triggered for the Sprint 5 teaching-lesson scope, **When** it produces the target packages, **Then** 2 to 3 complete lesson sets are created covering vocabulary, reading, and grammar, and each set includes corresponding teaching sections, study tips, practice questions, answer keys, and explanations.
2. **Given** a generated lesson package, **When** automated content validation runs on it, **Then** every lesson has valid metadata (title, description, TOEIC Part 5–7, Reading skill, display order), every teaching section has valid identity, category/kind, title, body, display phase, and order, and every Reading Parts 5–7 question has 4 uniquely labeled options (`A`–`D`), exactly one valid correct answer belonging to that question, and a non-empty explanation.
3. **Given** a malformed package (such as missing explanation, duplicate option labels, invalid answer reference, empty teaching body, or mismatched skill/Part), **When** validation runs, **Then** the package is rejected with clear, item-level error messages and is blocked from import.

---

### User Story 2 - Manual Content Review & Sign-Off Checklist (Priority: P1)

As a content reviewer, I want to manually inspect every generated lesson's teaching content, tips, practice questions, answer keys, and explanations using a structured review checklist before importing the data, so that inaccurate answers, unclear explanations, or off-level content never reach learners.

**Why this priority**: Automated validation checks structure, not pedagogical accuracy. Manual review with a recorded checklist is an explicit TASK-79 acceptance criterion and protects learner trust.

**Independent Test**: Take the generated lesson packages, complete the manual review checklist across all lessons, questions, answers, explanations, and tips, fix any defects found, and verify that every package has an explicit approved status before import.

**Acceptance Scenarios**:

1. **Given** generated lesson packages awaiting review, **When** the reviewer inspects them against the review checklist, **Then** every lesson set is explicitly checked for content accuracy, grammatical/linguistic correctness, single unambiguous correct answer, clear explanation aligned with the answer key, and relevance of teaching sections and tips to the target TOEIC 650 level.
2. **Given** a defect is discovered during manual review (e.g., ambiguous distractor, incorrect answer key, or weak tip), **When** the reviewer records the finding and revises the package, **Then** the revised package is re-validated and re-checked before being marked approved for import.
3. **Given** a package has unresolved checklist failures or lacks reviewer sign-off, **When** import is attempted, **Then** the package remains unpublished (draft-only by default; publication is procedurally gated on completed checklist sign-off).

---

### User Story 3 - Import Approved Lessons & Verify Learner Display (Priority: P2)

As an administrator and learner, I want approved teaching lesson packages to be imported cleanly into the platform and displayed properly in the lesson experience—showing teaching modules, tips, and interactive practice questions without leaking answer keys prior to submission.

**Why this priority**: Validated and reviewed content delivers user value only when imported cleanly and rendered accurately in the learning experience for the Sprint 5 demo.

**Independent Test**: Import the reviewed and approved lesson packages into the platform, open each lesson as a learner, verify that teaching sections, tips, and practice questions render legibly and can be completed, and confirm that answer keys and explanations remain hidden until after submission.

**Acceptance Scenarios**:

1. **Given** manually approved and validated lesson packages, **When** an authorized administrator imports them into the platform, **Then** all 2–3 lesson sets are persisted atomically with their teachings, tips, questions, options, and explanations intact, and re-running the import does not create duplicate lessons, teachings, or questions.
2. **Given** the imported lessons are published, **When** a learner opens any of the vocabulary, reading, or grammar lessons, **Then** the teaching sections, tips, and practice questions display cleanly without layout breakage, missing text, or Vietnamese character corruption, and the learner can submit answers and view post-submission explanations.
3. **Given** a learner is viewing an unanswered practice question in an imported lesson, **When** the lesson is displayed before submission, **Then** the correct answer and explanation are not disclosed until the learner submits an answer.

---

### Edge Cases

- **Duplicate import / re-run**: Importing an already-imported lesson package must be idempotent or cleanly rejected without duplicating lessons, teaching blocks, or questions, and without corrupting existing learner attempts.
- **Empty or partial lesson**: A lesson missing both valid questions and valid teachings, or containing a question with fewer than 3 or more than 4 options, must fail validation before import.
- **Mismatched answer key**: A question whose designated correct answer does not match any of its own option labels must fail validation.
- **Skill / TOEIC Part mismatch**: Vocabulary, grammar, and reading lessons mapped to Reading Parts 5–7 must not be tagged with a Listening skill or Listening-only audio requirements.
- **Special characters and Vietnamese text**: Explanations and tips containing Vietnamese diacritics, quotation marks, or punctuation must survive generation, review, import, and learner rendering without encoding corruption.
- **Unauthorized import attempt**: A non-administrator attempting to import or publish lesson content must be denied without modifying stored content.
- **Partial import failure**: If one item in a lesson package fails validation during import, no partial or broken lesson may become visible to learners.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001 (Content Generation Coverage)**: The content-generation workflow MUST produce 2 to 3 complete TOEIC lesson packages covering **vocabulary**, **reading**, and **grammar**, where each package contains structured teaching content, practical study tips, and aligned practice questions.
- **FR-002 (Teaching & Tips Completeness)**: Every generated lesson package MUST include lesson-owned teaching entries with valid identity, category/kind, title, explanatory body, display phase, and display order, plus actionable TOEIC tips tailored to the lesson's focus area (vocabulary, grammar, or reading).
- **FR-003 (Question & Answer-Key Completeness)**: Every generated Reading Parts 5–7 practice question MUST be single-choice with 4 uniquely labeled options (`A`–`D`; 3-option questions only apply to Listening Part 2), exactly one designated correct answer belonging to that question, and a clear explanation justifying why the correct option is right (and addressing key distractors where helpful).
- **FR-004 (Automated Pre-Import Validation)**: The system MUST validate every lesson package before import against all domain business rules: required fields, unique lesson identifiers/slugs, TOEIC Part (5–7) and Reading skill consistency, teaching metadata/ordering rules, option count and uniqueness, valid single correct answer reference, and non-empty explanations. Invalid packages MUST be rejected with actionable error reports.
- **FR-005 (Manual Review Gate & Checklist)**: Every generated lesson package MUST undergo manual human review before import, documented in a structured review checklist covering: (a) content accuracy and TOEIC 650 level appropriateness, (b) teaching clarity and alignment with practice questions, (c) tips usefulness, (d) answer-key correctness, and (e) explanation clarity and Vietnamese/English language quality.
- **FR-006 (Safe, Atomic, Duplicate-Free Import)**: Importing approved lesson packages MUST persist each lesson, its teaching entries, tips, and questions atomically so no partially imported lesson is ever visible to learners, and MUST prevent duplicate entries if executed more than once.
- **FR-007 (Learner Display & Interaction)**: Published lessons imported through this workflow MUST render properly in the learner interface, displaying teaching modules, tips, and practice questions legibly (including Vietnamese diacritics) and supporting normal answer submission and post-submission explanation review.
- **FR-008 (Security & Access Control)**: Only authorized administrators or approved administrative import workflows MAY import or publish lesson content; learners MUST be denied authoring/import access and MUST NOT receive pre-submission answer keys or explanations.
- **FR-009 (Scope Boundary — User Testing)**: This feature MUST NOT add or require an additional user-testing round; the existing 10-participant user test cohort is sufficient per team agreement.

### Business Rules to Verify *(Constitution Core Principle II)*

All validation, transformation, and import business rules MUST have deterministic companion unit tests covering normal, boundary, and rejection/failure cases:

1. Lesson package schema and required-field validation (title, description, slug, TOEIC Part 5–7, Reading skill, ordering).
2. Teaching entry validation (non-empty identity, valid kind/category, non-empty title and body, valid display phase, deterministic non-conflicting order, tips presence).
3. Question validation (4 uniquely labeled options `A`–`D` for Reading Parts 5–7, distinct option text, exactly one correct answer belonging to the question, non-empty explanation).
4. Part/skill consistency validation (Reading Parts 5–7 paired with Reading skill).
5. Duplicate slug/position detection and idempotent or safely rejected re-import behavior.
6. Authorization and pre-submission answer-key redaction rules on learner-facing views.

### Security Requirements *(Constitution Core Principle I)*

- **Protected Data**: Answer keys, pre-submission explanations, and unpublished draft lesson packages.
- **Trust Boundaries**: (1) Generated/edited content files entering the validation and import pipeline; (2) Administrative import/publish boundary vs. learner read-only delivery boundary.
- **Applicable Threats**: Unreviewed or malformed content reaching learners; premature answer-key/explanation disclosure; unauthorized non-admin import or modification; injection or encoding corruption from untrusted text fields.
- **Required Controls & Acceptance Checks**:
  - Reject unvalidated or malformed packages before any data persistence occurs.
  - Enforce administrator authorization on any import/publish operation; verify learners are denied.
  - Verify learner-facing lesson payloads exclude pre-submission correct answers and explanations.
  - Keep any secrets or credentials out of generated content files, checklists, and tracked repository files.

### Key Entities *(include if feature involves data)*

- **Teaching Lesson Package**: A cohesive, publishable learning unit targeting vocabulary, grammar, or reading (TOEIC Parts 5–7), containing lesson metadata, teaching modules, study tips, and practice questions.
- **Teaching Module**: A lesson-owned instructional unit with identity, category/kind (e.g., vocabulary, grammar, reading strategy, tips), title, body content, display phase, and display order.
- **Study Tip**: Concise, actionable TOEIC test-taking or retention guidance attached to a lesson's teaching content to help learners apply concepts faster.
- **Practice Question**: A single-choice TOEIC exercise with prompt, optional reading passage, 3–4 uniquely labeled options, exactly one correct answer, and a post-submission explanation.
- **Manual Review Checklist**: A structured verification record capturing reviewer identity, review date, per-lesson/per-question inspection results (content, answer key, explanation, tips), issues fixed, and final import approval status.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001 (Content Completeness)**: 100% of the target 2–3 lesson packages covering vocabulary, reading, and grammar are generated with paired teaching modules, study tips, practice questions, answer keys, and explanations.
- **SC-002 (Validation Pass Rate)**: 100% of approved lesson packages pass automated content validation with zero structural, answer-key, or consistency errors, and 100% of intentionally invalid test fixtures are rejected before import.
- **SC-003 (Manual Review Coverage)**: 100% of lessons, teaching entries, tips, questions, answer keys, and explanations in the imported packages are manually reviewed and signed off in the review checklist prior to import, with zero unresolved critical content defects.
- **SC-004 (Display & Learner Usability)**: 100% of imported lessons open and render cleanly in the learner interface (teaching sections, tips, questions, and post-submission explanations visible with intact Vietnamese/English text) and complete a full practice submission without errors.
- **SC-005 (Security & Disclosure Compliance)**: 0 pre-submission answer keys or explanations are exposed in learner views, and 0 unauthorized non-administrator import/publish attempts succeed.

## Assumptions

- **Existing Platform Capabilities**: FG02 (content management rules for Mixed lessons containing both teachings and questions) and FG04 (learner lesson rendering and grading) provide the existing domain model and display surfaces that imported lessons must conform to.
- **Target Learner Level**: Generated vocabulary, grammar, and reading content targets Vietnamese students and early-career learners preparing for TOEIC 650 (Reading Parts 5–7), with explanations and tips written clearly for Vietnamese learners.
- **Generation Approach**: Per TASK-79, content creation uses an automated generation script followed by manual review; script architecture and import mechanics will be finalized during planning.
- **No Additional User Testing**: Per TASK-79 and team meeting agreement, no new user-testing round is planned or required; the existing 10 user-test participants are sufficient.
- **Delivery Timeline**: Target milestone noted in TASK-79 is 2026-12-13, supporting the Sprint 5 Final Product Demo on 2026-12-18.
