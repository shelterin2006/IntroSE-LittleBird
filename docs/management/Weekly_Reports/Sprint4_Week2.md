# Sprint 4 Weekly Report - Week 2 (PA4-2026)

Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Lê Trần Nguyên Ngọc

=========== 03/12/2026, Sprint 4 - Sprint Review ===========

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
    - Managed Jira task tracking, Scrum minutes, blocker register, and Sprint 4 progress reviews (`D06`).
    - Completed FG04/FG03 Backend Lesson API integration (`T03`) and worked on FG08 Birdie AI feasibility/implementation (`T11`).
    - Drafted and aligned Software Architecture C4 Level 2 (Container Diagram) and Level 3 (Component Diagrams) against actual source code (`D05`).
    - Reassigned FG09 Spaced Review (`T07`, `U04`) to Ngoc to keep FG09 cohesive while focusing on Birdie AI and Sprint 4 integration.
  - To-do Tasks
    - Verify all merged PRs on `staging`/`main`, complete the PA4 submission checklist, compile the Sprint 4 contribution table, and finalize `AI-LOG.md` and `PA4-Group[GroupId].zip` packaging.
  - Issues/Obstacles
    - Encountered Git merge conflicts across shared files during multi-branch integration into `staging`.
    - Hit database migration CI guard failures (`scripts/check-repair-schema.sh` schema pin check) when integrating schema changes, requiring team alignment on migration versioning and CI pin updates.

- Le Tran Nguyen Ngoc
  - Completed tasks
    - Implemented FG09 Vocabulary Notebook end-to-end (`T06` Backend/DB, `U03` Frontend UI) using Spec Kit, including automated Go/Vitest tests and manual test cases.
    - Took over and completed FG09 Spaced Review backend and Flashcard/Review UI (`T07`, `U04`) as a unified FG09 update.
    - Resolved 5-file merge conflicts against `staging` and addressed all Technical Lead PR review findings (learner snapshot isolation, soft-delete migrations `0018`–`0019`, and server-side BR-004 enforcement).
    - Completed UI/display bug fixes (`U08`), PA4 Software Architecture Technology Inventory & C4 Level 1 System Context (`D04`), and prepared revised Use Cases & `Changes.md` (`D03`).
    - Compiled Sprint 4 Week 1 and Week 2 Weekly Reports.
  - To-do Tasks
    - Finalize PA4 `Changes.md` (if any remaining TA feedback items apply), verify attribution lines across all Markdown documents, and export all finalized `.md` files to `.pdf`.
  - Issues/Obstacles
    - Encountered merge conflicts with `staging`.
    - Blocked temporarily by the database migration CI guard (`scripts/check-repair-schema.sh` pinned to schema V6) after adding migrations `0018` and `0019`; resolved after team approval to upgrade the schema baseline to V7 and update the CI pin.

- Huynh Thanh Phuc
  - Completed tasks
    - Implemented FG05 Progress, EXP, Skills, and Level backend & UI (`T04`, `U02`), Study Recommendations (`T05`), FG06 World Unlock by Level backend (`T08`), and Onboarding UX Hints (`U09`).
    - Conducted technical code reviews across team PRs (including FG09, database migrations, and API contract compliance) and coordinated PR merges into `staging`.
  - To-do Tasks
    - Complete final PR merges into `staging` and the release merge into `main`, verify the integrated build with the team, and confirm the architecture diagrams match the final codebase.
  - Issues/Obstacles
    - Encountered merge conflicts while consolidating multiple concurrent feature branches into `staging`.
    - Hit the same database migration CI guard failures (`scripts/check-repair-schema.sh`) during schema updates and PR verification, requiring careful coordination of migration numbering and merge-commit strategy to preserve the CI pin.

- Ta Duc Dung
  - Completed tasks
    - Delivered UI–Tech Handoff inventory (`U11`) and standardized/imported real TOEIC lesson data into PostgreSQL (`T01`, `T02`).
    - Implemented FG04 Lesson UI/UX (`U01`) and FG06 Level-Based World Map UI (`U05`) synchronized with backend unlock states.
    - Supported UI cross-reviews and layout checks across merged feature branches.
  - To-do Tasks
    - Perform final desktop UI/UX verification (`1280×800`) on `staging`/`main` after all PRs are merged and resolve any minor visual regressions.
  - Issues/Obstacles
    - None

- Su Truong Giang
  - Completed tasks
    - Finalized Cross-FG API Contracts (`T12`) and configured staging routes/reverse proxy/CORS (`D01`).
    - Managed Build B3 QA verification (`D02`), executed E2E UI testing (`U10`), and drafted the Mermaid Deployment Diagram (`D07`) reflecting actual deployed infrastructure.
    - Progressed on FG07 Quest/Trial foundation (`T09`, `U06`) where capacity allowed.
  - To-do Tasks
    - Run final CI/CD, regression, and E2E checks on the integrated build (Build B4 / Release R3) after all PRs are merged.
    - Export the repository Git log and run final quality checks on the PA4 submission package.
  - Issues/Obstacles
    - Coordinated CI/CD verification and schema guard alignment while multiple PRs introduced database migrations simultaneously.

Decisions

- The Sprint Review selected **FG08 (Birdie AI Learning Assistant)** and **FG09 (Vocabulary Notebook and Spaced Review)** as the two full-stack groups for PA4 Section E. Sprint Planning had targeted FG05 and FG09. FG05 remains part of the sprint's implementation work.

Actions

- Complete final review, conflict resolution, and merging of all remaining Sprint 4 Pull Requests into `staging` (using merge commits where required to preserve the updated V7 schema guard pin), followed by release merge into `main`.
- Verify FG08 and FG09 end-to-end on the integrated build, and include the narrated demo and the Spec Kit artifacts and tests for both groups. Confirm that the C4 Levels 1–3 and Deployment Diagram match the merged source code.
- Finalize `Changes.md`, `AI-LOG.md`, Jira task statuses (all completed tasks moved to `Done` with screenshots), Git log export, and Markdown-to-PDF conversions for `PA4-Group[GroupId].zip`.

Summary of the meeting

- Conducted the Sprint 4 Review to consolidate all Week 1–2 deliverables, verify code quality, resolve cross-branch integration issues, and merge completed Pull Requests into `staging` and `main`.
- Addressed shared integration bottlenecks encountered by Ngoc, Phuc, and Than—specifically Git merge conflicts across shared frontend/router files and database migration CI guard failures (`scripts/check-repair-schema.sh`)—by approving the V7 migration baseline and standardizing the merge procedure.
- Reviewed the revised use cases, `Changes.md`, C4 Levels 1–3, and the Deployment Diagram. Confirmed FG08 and FG09 as the Section E submission scope and assigned final packaging, PDF export, and Git log tasks.
