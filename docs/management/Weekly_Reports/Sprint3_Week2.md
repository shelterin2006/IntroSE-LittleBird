# Sprint 3 Weekly Report - Week 2 (PA3-2026)

Performed by: Le Tran Nguyen Ngoc | Reviewed by: Nguyen Diep Than | Edited by: Le Tran Nguyen Ngoc

=========== 21/11/2026, Sprint 3 - Sprint Review ===========

Team members present:

- Nguyễn Diệp Thân
- Lê Trần Nguyên Ngọc
- Huỳnh Thanh Phúc
- Tạ Đức Dũng
- Sử Trường Giang

Team members absent:

- None

Status reports:

- Nguyễn Diệp Thân
  - Completed tasks
    - Managed Jira board, tracked Sprint 3 progress, and coordinated peer reviews.
    - Completed the Revised Project Plan (2nd Submission) based on PA2 TA feedback and documented updates in `Changes.md`.
    - Completed Use-Case Specifications and initial test scenarios for Authentication, Onboarding, and Placement Test.
    - Built initial interfaces for FG04 (Lessons, Questions, and Answer Validation) using Spec Kit.
    - Completed Proof-of-Concept feasibility evaluation for FG08 (Birdie AI Assistant).
  - To-do Tasks
    - Conduct final PA3 submission checklist verification and package `PA3-Group[GroupId].zip`.
    - Compile the Sprint 3 contribution table and finalize the AI Usage Report.
  - Issues/Obstacles
    - None

- Lê Trần Nguyên Ngọc
  - Completed tasks
    - Completed the Revised Vision Document (2nd Submission) with finalized Functional Requirement IDs (`FR-ACC-01` to `FR-PRG-03`) and logged changes in `Changes.md`.
    - Built the Use-Case Model (2 Mermaid diagrams with `<<include>>` / `<<extend>>` relationships) and Requirements-to-Use-Case Traceability Matrix.
    - Completed Use-Case Specifications for Administration/Content Management (`UC-ADM-01`, `UC-ADM-02`) and Lessons (`UC-LES-01` to `UC-LES-03`).
    - Implemented FG03 (Learner Profile, Study Time & Motivation Survey, and Placement Test with mock data) using Spec Kit, including unit tests, manual test cases, and a Pull Request to `staging`.
    - Compiled Sprint 3 Week 1 and Week 2 Weekly Reports.
  - To-do Tasks
    - Embed finalized UI Prototype screenshots into all Use-Case Specifications and export all Markdown documents to PDF.
    - Update `AI-LOG.md` with final Sprint 3 documentation and FG03 prompts.
  - Issues/Obstacles
    - FG03 currently relies on mock data and LocalStorage; full backend API integration is pending final merge of FG01 and FG05 into `staging`.

- Huỳnh Thanh Phúc
  - Completed tasks
    - Finalized technical specifications, shared data structures, and API contracts across FG01–FG04.
    - Coordinated Foundation setup (project structure, database schema, and backend setup).
    - Implemented core FG01 (Authentication and Role-Based Access Control) end-to-end foundation using Spec Kit.
  - To-do Tasks
    - Resolve remaining integration/merge issues for FG01 on `staging` and finalize the end-to-end demo build.
    - Record and upload the narrated YouTube demo video for the completed Functional Group.
  - Issues/Obstacles
    - Minor integration and merge delays on FG01/FG05 branches prior to `staging` merge.

- Tạ Đức Dũng
  - Completed tasks
    - Compiled the complete screen list and designed UI/UX prototypes covering Basic Flows and Alternative Flows for Learner and Administrator use cases.
    - Applied seminar UI/UX refinements (distraction-free test screens, 4 TOEIC question formats, and structured Map-to-Lesson links).
    - Completed Use-Case Specifications for World Exploration, Progress, Vocabulary, Quests, AI, and Mock Test.
    - Built initial data foundation for FG02 (Content Management) and continued FG06 (2D Featherport Map) development.
  - To-do Tasks
    - Deliver final exported UI Prototype screenshots (`SCR-ACC-01` to `SCR-SYS-01`) for embedding into `use_case_document.md`.
  - Issues/Obstacles
    - None

- Sử Trường Giang
  - Completed tasks
    - Verified build environment, GitHub Actions CI/CD pipeline, and Foundation setup.
    - Prepared and executed Build B1 Smoke Tests covering Authentication, Content Import, and API contracts; logged results on Jira.
  - To-do Tasks
    - Run final quality checks (Markdown formatting, Mermaid rendering, PDF exports, and exclusion of `node_modules/` or build artifacts).
    - Export the team's Git log for the PA3 submission package.
  - Issues/Obstacles
    - None

Actions

- Complete final cross-review of all PA3 deliverables (Revised Project Plan, Revised Vision Document, `Changes.md`, Use-Case Model, Use-Case Specifications with UI Prototypes, Spec Kit artifacts, and YouTube demo link) before the internal deadline.
- Resolve pending `staging` merges for FG01 and FG05 to support end-to-end integration.
- Export all Markdown files to PDF, export Git log, attach Jira screenshots, and verify `PA3-Group[GroupId].zip`.

Summary of the meeting

- Conducted the Sprint 3 Review to verify all Week 1 deliverables against the PA3-2026 checklist (55/90 points for Use-Case Model, Specifications & UI Prototypes; 20/90 points for Spec Kit end-to-end implementation).
- Confirmed alignment across the Revised Vision Document, Mermaid Use-Case Diagrams, 23 actor-goal Use Cases (+ 2 shared system sub-flows), and UI Prototypes following instructor seminar feedback.
- Reviewed FG03 (mock-driven onboarding) and FG01/Foundation progress, identified remaining integration items for `staging`, and assigned final packaging tasks (PDF export, Git log, demo video, and AI Usage Report).
