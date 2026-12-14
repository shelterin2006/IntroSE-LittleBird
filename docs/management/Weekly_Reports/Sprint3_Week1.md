# Sprint 3 Weekly Report - Week 1 (PA3-2026)

Performed by: Le Tran Nguyen Ngoc | Reviewed by: Nguyen Diep Than | Edited by: Le Tran Nguyen Ngoc

=========== 10/11/2026, Sprint 3 - Sprint Planning & Scrum Meeting 1 ===========

Team members present:

- Nguyễn Diệp Thân
- Lê Trần Nguyên Ngọc
- Huỳnh Thanh Phúc
- Tạ Đức Dũng
- Huỳnh Thanh Phúc

Team members absent:

- None

Status reports:

- Nguyễn Diệp Thân
  - Completed tasks
    - Completed PA2 Sprint Review, final packaging, and submission.
    - Completed Spec Kit training and review.
    - Analyzed PA3-2026 requirements and drafted the Sprint 3 Scrum 1 task breakdown.
  - To-do Tasks
    - Organize Sprint 3 Planning, create and assign all Scrum 1 tasks on Jira, and track TA feedback/risks.
    - Revise the Project Plan based on PA2 TA feedback and document changes in `Changes.md`.
    - Write Use-Case Specifications (Basic & Alternative Flows) and initial test scenarios for Authentication, Onboarding, and Placement/Diagnostic Assessment.
    - Implement interfaces for FG04 (Lessons, Questions, and Answer Validation) using Spec Kit.
    - Conduct Proof-of-Concept feasibility testing for FG08 (Birdie AI Assistant) to evaluate model performance, limits, and API costs.
  - Issues/Obstacles
    - Need team alignment on 6 open design decisions from seminar feedback (score bands, recommendation logic, map structure, question types, AI scope, and onboarding order) before finalizing specs.

- Lê Trần Nguyên Ngọc
  - Completed tasks
    - Completed Sprint 2 Weekly Reports and PA2 Vision Document submission.
    - Completed Spec Kit training and review.
  - To-do Tasks
    - Revise the Vision Document based on PA2 TA feedback and seminar comments (FRs, NFRs, Competitors, User Environments) and log all updates in `Changes.md`.
    - Build the Requirements-to-Use-Case Coverage Matrix and draft the Mermaid Use-Case Diagrams (incorporating seminar feedback: merging Manage Account/User, separating Save & Review, clarifying Placement Test, and restricting AI to post-submission).
    - Write Use-Case Specifications for Administration/Content Management and Lessons.
    - Initialize FG03 (Learner Profile, Onboarding, and Diagnostic/Placement Assessment with mock data) using Spec Kit.
    - Compile and format the Sprint 3 Week 1 Weekly Report.
  - Issues/Obstacles
    - Need finalized Functional Requirement IDs and team decisions on onboarding flow order to complete the Vision Document and FG03 Spec Kit artifacts.

- Huỳnh Thanh Phúc
  - Completed tasks
    - Completed initial system prototype and PA2 technical deliverables.
    - Completed Spec Kit training and review.
  - To-do Tasks
    - Finalize technical specifications, shared data structures, and API contracts across FG01–FG04, and prepare Spec Kit artifacts.
    - Coordinate Foundation setup (project structure, database schema, and API contracts).
    - Implement FG01 (Authentication and Role-Based Access Control) foundation using Spec Kit.
  - Issues/Obstacles
    - None

- Tạ Đức Dũng
  - Completed tasks
    - Completed initial UI prototype and PA2 design assets.
    - Completed Spec Kit training and review.
  - To-do Tasks
    - Compile the required screen list and design UI/UX prototypes for Learner and Administrator flows, including Alternative Flows.
    - Refine UI/UX based on seminar feedback: keep assessment screens distraction-free, design interfaces for 4 TOEIC question types (Multiple Choice, Fill in the Blanks, Error Identification, Matching), and clarify Map-to-Lesson links.
    - Write Use-Case Specifications for World Exploration and remaining assigned Use Cases, linked to UI prototype screens.
    - Build data foundation and interfaces for FG02 (Content Management).
    - Continue developing FG06 (2D Featherport World Map, navigation, basic interactions, and fixture lesson IDs).
  - Issues/Obstacles
    - None

- Sử Trường Giang
  - Completed tasks
    - Installed and configured Spec Kit in the group's private Git repository.
    - Completed Spec Kit training and review.
  - To-do Tasks
    - Set up and verify the build environment and CI/CD pipeline.
    - Coordinate with the Technical Lead to verify the Foundation setup.
    - Prepare and execute Build B1 Smoke Tests covering Authentication, Content Import, and Lesson/API Contracts, and log test results/bugs on Jira.
  - Issues/Obstacles
    - None

Actions

- Finalize the 6 open design decisions derived from the seminar feedback (score bands, lesson recommendation rules, map-building structure, question formats, AI post-submission boundary, and onboarding sequence).
- Ensure all Scrum 1 tasks are created on Jira with clear assignees, peer reviewers, and deadlines.
- Maintain a single shared `Changes.md` file covering revisions to both the Project Plan and Vision Document.
- Prioritize completing at least one Functional Group end-to-end using Spec Kit (Frontend, Backend, Database) for PA3 while building parallel foundations for FG01–FG04 and FG06.

Summary of the meeting

- Reviewed Sprint 2 (PA2) outcomes and analyzed all PA3-2026 requirements and grading weights (prioritizing Use-Case Model, Specifications & UI Prototype at 55/90 points and end-to-end Spec Kit implementation at 20/90 points).
- Consolidated instructor seminar feedback across 5 key areas: Use-Case restructuring (merging account/user management without admin score editing, separating Save and Review), detailed Manage Content inputs and score-band classification, distraction-free UI with 4 TOEIC question formats, strictly post-submission Birdie AI scope (no AI API calls for static tasks), and consistent Placement Test vs. Mock Test terminology.
- Distributed Week 1 (Scrum 1) No-Code documentation/design tasks and Code foundation/Spec Kit tasks across all 5 members with assigned reviewers and deadlines.

## Jira Board Screenshots

Performed by: Le Tran Nguyen Ngoc | Reviewed by: Nguyen Diep Than | Edited by: Le Tran Nguyen Ngoc

- [Sprint 3 Jira task evidence](Jira_tasks_evidences.png)
