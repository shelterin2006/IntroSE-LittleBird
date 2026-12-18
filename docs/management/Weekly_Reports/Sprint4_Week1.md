# Sprint 4 Weekly Report - Week 1 (PA4-2026)

Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Lê Trần Nguyên Ngọc

=========== 25/11/2026, Sprint 4 - Sprint Planning & Scrum Meeting 1 ===========

Team members present:

- Nguyen Diep Than
- Le Tran Nguyen Ngoc
- Huynh Thanh Phuc
- Ta Duc Dung
- Su Truong Giang

Team members absent:

- None

Status reports:

- Nguyen Diep Than
  - Completed tasks
    - Completed Sprint 3 (PA3-2026) Sprint Review, contribution table, AI Usage Report, and final submission packaging.
    - Analyzed PA4-2026 requirements and drafted the Sprint 4 Scrum 1 task breakdown and priorities.
  - To-do Tasks
    - **[D06 | P0] Scrum Master & Project Management:** Set up Jira tasks with assignees, reviewers, and due dates; maintain Scrum minutes, dependency/blocker register, `AI-LOG.md`, Weekly Reports, PA4 checklist, demo plan, and packaging.
    - **[T03 | P0] FG04/FG03 Backend Lesson API Integration:** Connect real lesson content (`GET`), answer submission, validation, feedback, and persisted attempts so the frontend no longer relies solely on mock data.
    - **[D05 | P0] PA4 Software Architecture (C4 Level 2 & Level 3):** Draft Mermaid C4 Level 2 (Container Diagram) and Level 3 (Component Diagrams for frontend and backend) with responsibilities, relationships, and protocols verified against actual source code.
    - **[T07 | P0 — Deferred/Stretch to Scrum 2 or PA5] FG09 Spaced Review (Backend):** Record recall feedback, calculate due dates, persist review history, and query due items (SRS rules documentation + API + tests).
    - **[U04 | P0 — Deferred/Stretch to Scrum 2 or PA5] FG09 Flashcard/Review (UI):** Build card flip, recall rating, next card flow, review due state, and next-schedule display.
    - **[T11 | P1 — Deferred/Stretch to Scrum 2 or PA5] FG08 Birdie AI Research:** Compare models/providers (context quality, latency, quota/cost, error handling), prototype post-submission explanation from lesson context, and verify answer blocking during assessments.
  - Issues/Obstacles
    - Need early alignment on Tech/UI contracts (`T12`, `U11`) so P0 tasks for FG05, FG09, and Build B3 (28/11) stay on schedule.

- Le Tran Nguyen Ngoc
  - Completed tasks
    - Completed PA3 Revised Vision Document, Use-Case Model, Use-Case Specifications, `Changes.md`, FG03 mock-driven onboarding implementation, and Sprint 3 Weekly Reports.
  - To-do Tasks
    - **[T06 | P0] FG09 Vocabulary Notebook (Backend):** Implement database schema, API, and persistence for saving, listing, and deleting words with lesson context, learner ownership enforcement, and duplicate prevention.
    - **[U03 | P0] FG09 Vocabulary Notebook (UI):** Build UI for saving words inside lessons, notebook list/detail views, lesson context display, delete action, and empty state backed by real database persistence.
    - **[U08 | P0] Cross-FG Display & UI Bug Fixes:** Resolve font rendering, Vietnamese diacritics, text overflow, long reading passages, desktop responsiveness, audio/transcript display, and layout/interaction bugs.
    - **[D03 | P0] Revised Use Cases & `Changes.md`:** Review PA3 TA feedback, revise Mermaid Use-Case Model and specifications, and document all modifications in PA4 `Changes.md`.
    - **[D04 | P0] PA4 Architecture Draft (Part B):** Draft the Technology Inventory and Mermaid C4 Level 1 (System Context Diagram).
    - **[T10 | P1 — Deferred/Stretch to Scrum 2 or PA5] FG10 Mock Exam Foundation (Backend):** Prepare schema, endpoints, and scaffold for question bank selection, attempt/session, timer policy, scoring contract, and hint-free review mode.
    - **[U07 | P1 — Deferred/Stretch to Scrum 2 or PA5] FG10 Mock Exam UI Scaffold:** Build timer, question navigation, progress indicator, submit confirmation, result page, and disabled Birdie AI during testing.
  - Issues/Obstacles
    - Waiting for PA3 TA feedback to finalize the feedback-resolution section of `D03` (revised Use Cases and `Changes.md`).

- Huynh Thanh Phuc
  - Completed tasks
    - Completed PA3 technical specifications, Foundation setup, FG01 Authentication & RBAC end-to-end implementation, and PA3 demo deliverables.
  - To-do Tasks
    - **Technical Lead Coordination:** Assign and track backend/technical tasks (`T01`–`T12`) on Jira and peer-review `T09` (FG07 Quest/Trial foundation).
    - **[T04 | P0] FG05 Progress, EXP, Skills & Level (Backend):** Persist lesson completions and attempt history, calculate EXP, level, and per-TOEIC-Part progress while preventing duplicate EXP awards (DB + API + tests).
    - **[U02 | P0] FG05 Hero Profile & Progress (UI):** Build UI displaying XP, level, skills, part-level progress, study history, and recommendations fetched from real APIs and updated after lessons.
    - **[T08 | P0] FG06 World Unlock by Level (Backend):** Align level thresholds, persist unlock states, enforce server-side denial for locked zones, and deliver world/zone contract + integration tests.
    - **[T05 | P1] FG05 Study Recommendations (Backend):** Define deterministic recommendation rules based on learner goals, Placement Test, and practice results, with API and test scenarios.
    - **[U09 | P1] Onboarding UX Hints:** Implement first-time usage hints for map, zone, lesson, progress, and notebook with skip/close options without obstructing core activities.
  - Issues/Obstacles
    - None

- Ta Duc Dung
  - Completed tasks
    - Completed PA3 UI/UX prototypes, assigned Use-Case Specifications, initial FG02 data foundation, and FG06 Featherport Map prototype.
  - To-do Tasks
    - **UI/UX Lead Coordination:** Assign and track frontend/UI tasks (`U01`–`U11`) on Jira.
    - **[U11 | P0] UI–Tech Handoff:** Deliver screen/component inventory, required endpoints, fields, and loading/error/empty/locked states; obtain confirmation from both leads prior to implementation.
    - **[T01 | P0] FG02/FG04 Lesson Data Standardization:** Standardize lesson data from Drive (lesson, question, answer, audio, TOEIC Part, media sources, and keys); deliver data dictionary, import mapping, and reviewed sample data.
    - **[T02 | P0] FG02/FG04 Lesson Database Import:** Write migration/seed/import scripts, validate duplicate IDs and missing audio/answers; deliver persisted readable data and import log.
    - **[U01 | P0] FG04 Lesson UI/UX:** Build Listening/Reading screens, audio playback, answer selection, feedback, and loading/empty/error states verified against real API data.
    - **[U05 | P0] FG06 Level-Based World Map (UI):** Implement locked/unlocked map/zone states, paths, click interactions, and locked-level handling synchronized with backend logic (`T08`).
  - Issues/Obstacles
    - None

- Su Truong Giang
  - Completed tasks
    - Completed PA3 CI/CD pipeline verification, Build B1 Smoke Tests, submission quality checks, and Git log export.
  - To-do Tasks
    - **[T12 | P0] Cross-FG API Contracts:** Finalize API endpoints, request/response payloads, error formats, user ownership rules, and `LessonCompleted` event; produce interface documentation reviewed by Tech and UI leads.
    - **[D01 | P0] DevOps Staging & Routing:** Configure routes/reverse proxy for new APIs, set up staging environment configuration, and verify HTTP/CORS/auth so endpoints are callable from the frontend.
    - **[D02 | P0] QA Build B3 & Testing:** Manage Build B3 (28/11), CI, smoke/integration/E2E tests; record tested commit, test results, defects, regression checklist, and screenshots.
    - **[U10 | P0] E2E UI Testing:** Execute end-to-end UI tests for `login → world → lesson → feedback → profile/notebook`, reload/persistence, unavailable API handling, and locked map states; log test evidence and defects.
    - **[T09 | P1] FG07 Quest/Trial Foundation (Backend — Reviewer: Phuc):** Build quest entities, checkpoints, reward/unlock logic, completion states, and idempotency (schema + API contract + scaffold).
    - **[U06 | P1] FG07 Quest UI:** Build quest list, checkpoints, completion status, and reward/unlock UI following agreed contracts/events.
    - **[D07 | P0 — Scrum 2] Deployment Diagram Draft:** Draft Mermaid Deployment Diagram covering infrastructure nodes, deployed containers, protocols, and actual environment (strictly reflecting deployed infrastructure only).
  - Issues/Obstacles
    - None

Actions

- Finalize Tech/UI contracts (`T12`, `U11`) and create all Scrum 1 tasks (`T01`–`T12`, `U01`–`U11`, `D01`–`D07`) on Jira with explicit assignees, peer reviewers, and due dates before implementation starts.
- Prioritize **FG05 (Personalized Study Plan & Progress Tracking)** and **FG09 (Vocabulary Notebook & Spaced Review)** as the two mandatory full-stack Functional Groups for PA4 using the Spec Kit workflow (complete Spec Kit Markdown files early to start implementation promptly).
- Complete real lesson data import (`T01`, `T02`) and API integration (`T03`, `T08`, `U01`, `U05`) to deliver the end-to-end core flow (`World → Lesson → Feedback → Progress/Notebook`) for **Build B3 on 28/11/2026**.
- Complete initial drafts of PA4 mandatory documentation and diagrams (Parts A, B, C, D: revised Use Cases + `Changes.md`, Technology Inventory, C4 Level 1/2/3, and Deployment Diagram) to refine in Scrum 2.
- Treat `P1` items and stretch goals (`FG07`, `FG10`, `FG08`, `T07`/`U04`) strictly as secondary capacity so they do not delay `P0` deliverables, Build B3 (28/11), Build B4 (expected 03/12), or Release R3 (04/12).

Summary of the meeting

- Conducted Sprint 4 Planning & Scrum Meeting 1 for PA4-2026 (Scrum 1 period: 22–28/11/2026; target Build B3: 28/11/2026).
- Agreed on PA4 acceptance priorities: two new full-stack Functional Groups (**FG05** and **FG09**) via Spec Kit, completion of the end-to-end `World → Lesson → Feedback → Progress/Notebook` flow with real persisted data, and all mandatory PA4 architecture/revision documents.
- Assigned all 30 Scrum 1 tasks across Tech (`T01`–`T12`), UI/UX (`U01`–`U11`), and DevOps/QA/Documentation (`D01`–`D07`) to the 5 team members with clear P0/P1 priorities and Scrum 1 exit checkpoints.
