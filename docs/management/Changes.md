# PA3 Revision History — Project Plan and Vision Document
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

This document explains what changed from the PA2 baselines, where each change appears in the PA3 documents, and what the revised text now says. Line numbers refer to the current Markdown files and may shift after further edits; section numbers and requirement IDs provide stable ways to locate the content. A planned feature or an unchecked deliverable is not evidence of implementation or acceptance. An empty PA2 cell identifies an inserted item with no equivalent in the PA2 document; summaries are paraphrases, not verbatim quotations.

## 1. Project Plan
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

### 1.1 Document version and revision status
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Document information, lines 12–14; Section 1.3, line 103.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| Version 0.4 dated 31 October 2026; draft for team review and subject to PA3 feedback. Section 1.3 described the initial planning purpose. | **Change:** Replaced version 0.4 dated 31 October 2026 and the draft status subject to PA3 feedback with version 0.5 dated 20 November 2026 and a PA3 revision status. Added a link to this change history and rewrote the document purpose around the revised plan. **Result:** The plan identifies itself as revised using teaching feedback, describes its scope and verification responsibilities, and remains pending team review and final submission checks. |

### 1.2 PA3 commitment and product MVP
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Section 2.2, lines 136–162; Sections 2.3.3 and 3.5.1, lines 336 and 604; roadmap at line 960.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| Foundation and FG01–FG08 formed the internal MVP; FG03 covered onboarding while diagnostic assessment was post-MVP. PA3 required at least one full-stack group, but no specific committed group was selected. | **Change:** Replaced the prior rule that excluded the diagnostic from the MVP. Identified FG04 — TOEIC Listening and Reading Lessons — as the one committed PA3 full-stack functional group, separate from the larger product MVP. **Result:** The product MVP consists of Foundation and core FG01–FG08, including FG03's 50-question Placement Test or immediate skip, and actual AI-powered FG08 assistance. Birdie is unavailable during active assessments and permitted explanations follow submission. FG09, FG10 and advanced personalized-plan generation are post-MVP; B5 is the target for the product MVP. The FG04 PA3 acceptance gate requires UI, API/business logic, database persistence and review. A prototype, fixture-only flow or frontend alone is insufficient. |
- **Cross-document follow-up:** The current Vision describes Placement and real AI but does not explicitly reproduce this complete MVP classification. Review Vision, Use Case and prototype coverage before submission.

### 1.3 PA3 deliverables and evidence
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Section 2.3.2, line 309; checklist begins at line 322.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
|  | **Change:** Added an explicit unchecked PA3 submission checklist and an instruction to record a file path, version, commit or accessible link as evidence. **Result:** The checklist covers the revised Project Plan and Vision, Mermaid Use-Case Diagram, a specification for every modeled use case, basic and alternative-flow screenshots, Spec Kit `specs`/`plans`/`tasks`, source without dependency/build directories, narrated YouTube demo, AI Usage Report, Weekly Report, Jira screenshots, Git log, Markdown/PDF and the shared `Changes.md`. Package naming, structure and deadline must be checked against the official instructions. |

### 1.4 Placement acceptance and terminology
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** FG03 acceptance row in Section 2.3.3, line 356; assumptions at line 377; weekly plan and dependencies at lines 1016 and 1080.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| FG03 acceptance called for onboarding and a diagnostic result; the number of reviewed Listening and Reading diagnostic questions remained to be agreed. | **Change:** Replaced the open-ended diagnostic content quantity with a 50-question Placement Test, its immediate skip and initial-result rules. Updated planning references to use Placement terminology while allowing `Diagnostic` in legacy code identifiers. **Result:** The planned FG03 acceptance evidence calls for reviewed Listening and Reading questions, answer keys and audio, plus verification of conversion and skip behavior. Placement results are internal guidance, not official TOEIC scores. |

### 1.5 Risk register
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Section 3.5.3, additional risk table beginning at line 856.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
|  | **Change:** Added delivery risks and a mitigation for each: overly broad use cases, missing alternative-flow screenshots, inconsistent Vision/Use Case/prototype, premature AI answer disclosure, AI cost or quota failure, missing audio or keys, Spec Kit/code mismatch, lack of persistence and inaccessible or late demo video. **Result:** The plan calls for flow-to-screen traceability, server-side AI restrictions, usage monitoring, content checks, artifact/code review, database save/read verification and an early video access check. Risk owners, priorities and status remain to be assigned in Jira. |

### 1.6 Roadmap, builds and release gates
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Sections 4.2–4.5, lines 960–1165; B2/B4 table near line 1115; R2/R3 near line 1134.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| The Sprint 3 team target and R2 scope included FG01–FG04 and FG06. Sprint 4 targeted FG05, FG07, FG09 and FG10; B5 targeted integrated FG08 AI and the final feature set. | **Change:** Replaced the previous five-FG PA3 team target in the roadmap and R2 scope with FG04 as the PA3 commitment and the remaining Sprint 3 work as internal goals. Updated the Sprint 4, B4 and R3 targets to prioritize FG05 and FG09 as two further full-stack groups, with FG07 and FG10 as stretch goals. **Result:** B2 calls for an FG04 UI → API/business logic → database check, persistence after reload or a new session, tested commit and defect evidence. B4 calls for FG05/FG09 full-stack verification. B5 retains the target of real FG08 AI and the integrated feature-complete candidate. All dates and release gates are targets, not evidence of a successful build or release. |

### 1.7 Ownership and Sprint 3
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Sections 4.6–4.7, lines 1170–1220.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| Section 4.6 listed proposed FG leads and reviewers; Section 4.7 contained proposed Scrum 1 and Scrum 2 individual assignments and targets. | **Change:** Replaced the old proposed FG ownership table with a Jira confirmation requirement. Added a Sprint 3 goal and a Scrum 1 assignment table based on `phancong.md` and the reviewed suggestion, along with Scrum 2 documentation, verification and package tasks. **Result:** The sprint goal lists FG01–FG04 and the prototype; FG04 is the PA3 commitment and FG06 integration is a stretch. Proposed assignments cover planning, Vision, use cases, prototype, Foundation, FG01–FG04, build/test, FG06 and the FG08 feasibility spike. Scrum 2 requires splitting/reviewing all use cases, an FR → use case → flow → screenshot matrix, screenshots for every use case, FG04 persistence evidence, reports, attribution, PDF and package checks. Owners, reviewers and due dates remain subject to Jira confirmation; no task is marked complete here. |

### 1.8 Sprint 4
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Section 4.8, line 1222.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
|  | **Change:** Added a Sprint 4 goal, week-by-week targets and backlog for PA4. **Result:** FG05 and FG09 are the proposed two additional full-stack groups beyond FG04. The work plan includes PA3 feedback and Use Case revisions; Mermaid C4 Level 1, Level 2 and separate frontend/backend Level 3 diagrams; deployment mapping; Spec Kit artifacts and generated tests; narrated demos and packaging. FG07/FG10 are stretch goals, and FG08 development continues toward B5. Confirm PA4 counting rules, scope and official deadline against `PA4-2026.pdf`; assignments remain unconfirmed. |

## 2. Vision Document
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

### 2.1 Introduction, stakeholders and needs
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Sections 1 and 3.2–3.3, lines 4, 71 and 98.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| The introduction presented the Vision as a product requirements reference. Learner needs listed onboarding, lessons and contextual assistance, with diagnostic assessment as post-MVP; administrator needs described account and content management. | **Change:** Identified the document as the PA3 revision, added TOEIC score-range references, and expanded the learner and administrator descriptions. **Result:** The learner journey includes a 50-question Placement Test and post-submission Birdie explanations. Administrator needs include protected account and learning-data management, lesson posting, managed media uploads, location assignment and validation. |

### 2.2 Product perspective and dependencies
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Sections 4.1–4.2, lines 129 and 151.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| The system perspective specified React/TypeScript and PostgreSQL, with Node.js, Go or Python as backend alternatives and Firebase or custom servers as media-storage alternatives. | **Change:** Replaced alternative backend/media descriptions with the documented React/TypeScript frontend, Go backend, PostgreSQL database and protected media services; revised the system context and shared Location dependency. **Result:** The Vision assigns ownership, metadata, content linkage and lifecycle authority to the database even when media binaries use approved object storage. FG02, FG04 and FG06 share the predefined Location catalog; associated TOEIC bands are internal estimates. |

### 2.3 Functional groups and boundaries
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Section 5.1, lines 164–189; detailed requirements in Sections 5.4.1–5.4.10, lines 253–449.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| Section 5.1 described ten functional groups and explicitly classified Foundation plus FG01–FG08 as the MVP; diagnostic, advanced personalization, FG09 and FG10 were post-MVP. | **Change:** Rewrote the ten functional-group descriptions and expanded them into individually identified requirements. The earlier explicit MVP/final-delivery classification in Section 5.1 was removed and a list of core-MVP non-goals was added. **Result:** Each group has a more specific responsibility and testable behaviors. The Vision lists advanced personalized-plan generation and several authoring/question-type extensions as non-goals, but it does not contain the complete MVP/post-MVP classification now stated in the Project Plan; reconcile the two documents before submission. |

### 2.4 FG01 — Authentication and access
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Feature overview at line 169; Section 5.4.1, line 253, especially FR-FG01-001–019.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| FG01 described registration, login, logout, account recovery and protected administrator functions at a high level. | **Change:** Expanded the previous high-level access description into registration, sign-in, session, logout, server-side role/ownership checks, rate limiting and account recovery requirements. **Result:** Self-registration creates a Learner, protected operations require verified authorization, learners are restricted to their own private data, and error states avoid false success or account disclosure. Account recovery remains identified in the Vision as outstanding in the current code slice; the requirement itself is not a completion claim. |

### 2.5 FG02 and FG04 — Data, authoring and lessons
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Feature descriptions at lines 171 and 175; Sections 5.4.2 and 5.4.4, lines 280 and 330.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| FG02 grouped protected management of users, questions, keys, audio, lessons, zones and quests; FG04 described learner lessons, answers, feedback and explanations. | **Change:** Separated protected account/content storage and validation in FG02 from user-facing lesson authoring and learning in FG04. Added managed Reading resources and Listening audio, question-to-Location assignment, content lifecycle and temporary Posting Session behavior. **Result:** Administrators can manage authorized account and content data but cannot directly edit learner scores or progress. Every question uses a predefined Location; confirmed exit discards the temporary posting session. Learners receive answer validation and permitted explanations after submission. Removed content cannot start new attempts, while needed historical records are retained. |

### 2.6 FG03 — Onboarding and Placement
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Feature description at line 173; terminology and conversion in Sections 5.2–5.3, lines 191–248; requirements FR-FG03-001–017 at line 307.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| FG03 included profile, goals and study time in the MVP; a later diagnostic would sample Listening and Reading to suggest a starting stage. The diagnostic was post-MVP. | **Change:** Replaced the broad diagnostic description with a 50-question Listening/Reading Placement Test or immediate skip, explicit conversion rules and target-score selection. **Result:** Initial EXP equals correct answers × 50, capped at 2,500 EXP and Lv6 for Placement. Skip immediately yields 0 correct, 0 EXP, Lv1 and New Arrival without a confirmation screen. Target scores range from 10 to 990 in increments of five; results and levels are internal guidance, not official TOEIC scores. |

### 2.7 FG05–FG07 — Progress, world and quests
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Feature descriptions at lines 177–181; Sections 5.4.5–5.4.7, lines 346–397.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| FG05 described basic progress, XP and a Hero profile; FG06 described world navigation and interactions; FG07 described quests, checkpoints, rewards and unlocks. | **Change:** Defined progression terminology and rules, Location ownership, linked activities, quest prerequisites, checkpoints, reward eligibility and duplicate prevention. **Result:** The learner sees history, Cumulative EXP, Journey Level, rank and Hero profile. FG06 owns the predefined Location catalog and map rendering; FG07 consumes activity results to update quest state and applies rewards/unlocks at most once. Advanced study-plan generation remains deferred in the feature overview. |

### 2.8 FG08 — Birdie AI
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Feature description at line 183; Section 5.4.8, lines 399–414, especially FR-FG08-002–010.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| FG08 required AI-powered contextual assistance, explanations and practice suggestions; answer-revealing help was restricted in assessments. The general reliability section called for lessons to remain usable when Birdie was unavailable. | **Change:** Specified real model-generated contextual help, mistake explanations and practice suggestions; added restrictions and unavailable-service behavior. **Result:** Birdie is unavailable during active Placement, lesson attempts, scene assessments, Zone Trials and Mock Tests; permitted explanations follow submission. Restricted contexts exclude locked answer keys. Timeout or quota failure shows an unavailable state while non-AI learning and saved progress remain usable; fixed notices and dictionary lookup do not require an AI call. |

### 2.9 FG09 and FG10 — Vocabulary and mock tests
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** FG09 overview at line 185; Sections 5.4.9–5.4.10, lines 416–449.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
| FG09 described saving vocabulary and later recall-based review. FG10 described timed practice, question navigation and review, with in-exam hints disabled; full or partial mock scope remained open. | **Change:** Separated saving vocabulary from reviewing it and specified contextual storage, recall history and scheduling. Expanded the mock test with coverage disclosure, timing, navigation, persistence, grading and review. **Result:** A learner may save without starting a review; repeat submissions must not duplicate review events. A partial mock must be labeled, active tests hide answer-revealing assistance, and submitted results are internal practice results. Full versus partial final mock coverage remains undecided. |

### 2.10 Terminology, progression and traceability
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Sections 5.2–5.6, lines 191–543.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
|  | **Insert:** Added a canonical glossary, ten-level progression and Placement conversion tables, atomic requirements and a requirement-to-use-case/UI-state summary. Initial/Cumulative EXP, Assigned/Journey Level and Posting Session have defined meanings; progression runs to 7,500 EXP, and requirement groups map to use cases and prototype states. |
| Section 5.2 contained a learner activity diagram for an ordinary lesson, with optional Birdie, save retry and conditional quest rewards. | **Change:** Revised and moved the learner activity diagram to Section 5.6. **Result:** It shows Placement/skip, conversion, target selection, post-submission Birdie, save retry and EXP eligibility. |

### 2.11 Non-functional requirements
*Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân*

**Location:** Sections 6.1–6.2, lines 547 and 561.

| PA2 — previous content | PA3 — revised content |
|:---|:---|
|  | **Insert:** Added eight identified UI/UX and accessibility requirements with verification methods. They specify readability, 4.5:1 contrast, keyboard access, non-color-only states, Vietnamese font support, failure recovery, desktop viewport checks and reduced distractions during tests. |
| Section 6 described proposed performance, security, usability, compatibility, reliability and maintainability targets, including server-side access checks and recovery from failed saves. | **Change:** Moved general quality requirements to Section 6.2 and expanded security, privacy and reliability. **Result:** The Vision covers protected uploads, permitted AI context and non-AI feedback when Birdie is unavailable; verification methods remain to be performed. |
