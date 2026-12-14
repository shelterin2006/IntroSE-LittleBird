# LITTLE BIRD TOEIC JOURNEY

> **Project Plan — Initial Draft (PA2-2026)**

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

| Document information | Details |
| :--- | :--- |
| **Project** | Little Bird TOEIC Journey — A Story-Driven Virtual World for TOEIC Listening and Reading Preparation |
| **Team** | Little Bird |
| **Course** | CS300 / CSC13002 — Introduction to Software Engineering |
| **Version** | 0.4 — 31 October 2026 (FG06/FG02 early start in PA2 Week 2) |
| **Status** | Draft for team review; subject to PA3 feedback |

> **Submission reminder:** The *Performed by / Reviewed by / Edited by* fields currently marked **TBD** must be replaced with the actual contributor names before submission. The
Project Plan now includes a provisional five-sprint roadmap, an early development window in PA2 Week 2, the subsequent five-week functional-group schedule, and a build/testing
plan. Official deadlines and approved Jira tasks take precedence over provisional dates or owners.

---

## Table of Contents

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

- [LITTLE BIRD TOEIC JOURNEY](#little-bird-toeic-journey)
  - [Table of Contents](#table-of-contents)
  - [1. Introduction](#1-introduction)
    - [1.1. Project Background](#11-project-background)
    - [1.2. Project Purpose](#12-project-purpose)
    - [1.3. Document Purpose and Revision Status](#13-document-purpose-and-revision-status)
  - [2. Project Overview](#2-project-overview)
    - [2.1. Project Goals](#21-project-goals)
    - [2.2. Project Scope](#22-project-scope)
    - [2.3. Project Deliverables](#23-project-deliverables)
      - [2.3.1. Deliverables by Project Assignment](#231-deliverables-by-project-assignment)
      - [2.3.2. Recurring Evidence and Submission Requirements](#232-recurring-evidence-and-submission-requirements)
      - [2.3.3. MVP Milestone and Final-Scope Dependency](#233-mvp-milestone-and-final-scope-dependency)
    - [2.4. Assumptions and Constraints](#24-assumptions-and-constraints)
    - [2.5. External Dependencies](#25-external-dependencies)
  - [3. Project Organization](#3-project-organization)
    - [3.1. Team Structure](#31-team-structure)
    - [3.2. Roles and Responsibilities](#32-roles-and-responsibilities)
    - [3.3. Task Assignment and Peer Review](#33-task-assignment-and-peer-review)
    - [3.4. Communication and Collaboration](#34-communication-and-collaboration)
    - [3.5. Risk Management](#35-risk-management)
      - [3.5.1. Risk Management Approach](#351-risk-management-approach)
      - [3.5.2. Risk Identification and Assessment](#352-risk-identification-and-assessment)
      - [3.5.3. Risk Register](#353-risk-register)
      - [3.5.4. Mitigation and Contingency Plans](#354-mitigation-and-contingency-plans)
      - [3.5.5. Risk Monitoring and Review](#355-risk-monitoring-and-review)
  - [4. Project Plan](#4-project-plan)
    - [4.1. Development Process (Scrum)](#41-development-process-scrum)
    - [4.2. Project Roadmap and Milestones](#42-project-roadmap-and-milestones)
      - [4.2.1. Overall Sprint Roadmap](#421-overall-sprint-roadmap)
      - [4.2.2. Five-Week Functional Group Development Window](#422-five-week-functional-group-development-window)
      - [4.2.4. Key Project Milestones](#424-key-project-milestones)
    - [4.3. Weekly Implementation and Acceptance Plan](#43-weekly-implementation-and-acceptance-plan)
    - [4.4. Functional Dependencies and Parallel Work](#44-functional-dependencies-and-parallel-work)
    - [4.5. Planned Builds, Testing, and Release Gates](#45-planned-builds-testing-and-release-gates)
      - [4.5.1. Proposed Staging-to-Main Release Schedule](#451-proposed-staging-to-main-release-schedule)
      - [4.5.2. Release Requirements](#452-release-requirements)
    - [4.6. Proposed FG Ownership, Review, and Jira Alignment](#46-proposed-fg-ownership-review-and-jira-alignment)
    - [4.7. Sprint 3 Individual Work Plan](#47-sprint-3-individual-work-plan)
      - [Scrum 1 - Foundation and first drafts (Nov 8 - 14)](#scrum-1---foundation-and-first-drafts-nov-8---14)
      - [Scrum 2 - Integration, acceptance and PA3 submission (Nov 15-21)](#scrum-2---integration-acceptance-and-pa3-submission-nov-15-21)

---

## 1. Introduction

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

**Little Bird TOEIC Journey** is a browser-based English learning application designed to support Vietnamese university students and early-career learners preparing for a target score of 650 in the TOEIC Listening & Reading test. Rather than presenting practice questions as unrelated exercises, the application connects learning activities through a story-driven, two-dimensional world.

Learners follow a connected journey: set a learning goal, complete an initial assessment, explore learning locations, undertake TOEIC-focused lessons and quests, review feedback,
and monitor their progress. Administrators manage learning materials and support content quality. The proposed **Birdie AI Learning Assistant** offers contextual explanations and
practice suggestions, subject to restrictions during assessments.

The project is developed by a five-member student team using Scrum and the working rules established in the *Team Contract*. The team will prioritize a working end-to-end learning journey before expanding its coverage. The initial plan is intentionally provisional: scope and technical choices that remain undecided will be reviewed as the project progresses.

### 1.1. Project Background

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

Learners preparing for TOEIC Listening & Reading may struggle to identify their starting level, choose suitable exercises, and maintain a regular study routine. Existing practice
formats provide useful content, but a collection of questions does not necessarily offer an engaging or clearly connected learning path. These are needs identified in the project
proposal for further investigation, **not outcomes already confirmed by a user study**.

The team's initial surveys considered PREP, Quizlet, Study4, and Duolingo. Little Bird's proposed differentiation is to combine assessment, TOEIC practice, story-based exploration,
vocabulary review, progress tracking, and contextual AI assistance into one learning experience. The educational benefit and user engagement of this combination will need to be
evaluated; they are not assumed to be proven advantages. The long-term objective is to motivate learners to continue along their TOEIC learning paths.

### 1.2. Project Purpose

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The project aims to build a usable web application in which learning activities are presented as purposeful steps in a story. The two primary user roles are **Learners**, who complete activities and track their development, and **Administrators**, who curate learning content and maintain its quality.

The 2D virtual world is a learning interface, not a standalone entertainment game. The product supports TOEIC preparation but does not guarantee a particular examination score or claim that an internal diagnostic or mock result is an official TOEIC score.

### 1.3. Document Purpose and Revision Status

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

This document establishes the project's initial goals, boundaries, expected outputs, organization, and working practices. It provides a common planning reference for the team and a basis for the more detailed sprint roadmap, task assignments, build schedule, and risk register to be developed in subsequent sections.

**Source documents:**

- `Project_Proposal.md` — project motivation, target users, ten functional groups, proposed learning journey, and initial delivery approach.
- `Team_Contract.md` — team membership, agreed responsibilities, Scrum cadence, communication, task management, review, and decision-making rules.

## 2. Project Overview

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

Little Bird is planned as a web-based application with a story-oriented learning environment. Its design connects assessment and progress tracking with TOEIC Listening and Reading lessons, vocabulary review, mock practice, and AI-supported explanations. The team plans to develop the experience incrementally, beginning with one complete learning path rather than building every world location at once.

### 2.1. Project Goals

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The project has the following goals:

1. **Provide a clear entry point.** Let new learners set a target and available study time, complete a diagnostic assessment, and identify an initial learning stage and weak areas.
2. **Support TOEIC-focused practice.** Organize learning materials around Listening Parts 1–4 and Reading Parts 5–7, with questions, feedback, explanations, and supporting vocabulary or grammar.
3. **Connect practice to a motivating journey.** Use a virtual world, its locations, characters, quests, and educational checkpoints to give learning activities a meaningful sequence.
4. **Make progress understandable.** Present practice history, part-level strengths, achievements, vocabulary review, and suggestions for what to study next.
5. **Offer contextual AI learning support.** Use Birdie to explain vocabulary or mistakes and suggest relevant practice without revealing answers when assistance is restricted by an assessment mode.
6. **Support content maintenance.** Give administrators a way to curate learning content, question keys, audio materials, and associated world or quest content.
7. **Deliver and evaluate a working learner journey.** Demonstrate the main flow in a browser and assess usability, content clarity, progress feedback, and Birdie's relevance and accuracy.

These are **project intentions and evaluation targets**, not claims that the system is already implemented or that learners will achieve a score of 650.

### 2.2. Project Scope

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

**Product scope.** The current proposal contains ten functional groups. They describe the planned product capabilities; the exact amount of content implemented for each group will be refined through feasibility assessment and sprint planning.

**Functional-group numbering.** IDs follow implementation priority: **FG01–FG08 contain the mandatory MVP capabilities; FG09–FG10 are post-MVP and planned for final delivery**.
Within the MVP, shared foundations precede the features that build on them. Foundation (schema, contracts, project setup, and CI/CD) remains a separate technical work package, not
an additional functional group. Broader capabilities within an MVP group remain post-MVP where explicitly stated. These IDs replace the proposal's original numbering in this plan;
use functional-group names when cross-referencing source documents that retain the original IDs.

| ID | Functional group | Priority / MVP boundary | Planned capability |
| --- | --- | --- | --- |
| FG01 | Authentication and Role-Based Access | Must — authentication and roles | Learner registration, login/logout, account recovery, and protected administrator functions. |
| FG02 | Administration and Learning Content Management | Must — content foundation | Management of users, questions, answer keys, audio, lessons, zones, and quest materials. |
| FG03 | Onboarding and Diagnostic Assessment | MVP — onboarding; diagnostic post-MVP, planned for final delivery | Learner goals, available study time, newcomer profile, and an initial Listening/Reading assessment. |
| FG04 | TOEIC Listening and Reading Lessons | Must — lesson practice | Lessons and question practice covering the conventions of Listening Parts 1–4 and Reading Parts 5–7. |
| FG05 | Personalized Study Plan and Progress Tracking | MVP — basic progress; advanced personalization post-MVP, planned for final delivery | Recommended activities, weak-area insights, Hero profile, XP, streaks, and progress information. |
| FG06 | Story-Driven Virtual World Exploration | Must — map and interactions; extra zones post-MVP | Exploration of locations associated with educational objectives, quests, and unlock conditions. |
| FG07 | Quests, Scene Assessments, and Zone Trials | Must — quest system | Story-based learning scenes, educational checkpoints, feedback, and progress updates. |
| FG08 | Birdie AI Learning Assistant | Must — real AI assistance | Contextual explanations, mistake support, and targeted practice suggestions with assessment-mode restrictions. |
| FG09 | Vocabulary Notebook and Spaced Review | Post-MVP; planned for final delivery | Vocabulary saved in learning context and revisited through recall-based review. |
| FG10 | Tower Mock Examination | Post-MVP; planned for final delivery | Timed TOEIC-style practice, score breakdown, and mistake review without in-exam hints. |

**Confirmed MVP implementation focus.** The team will complete **nine Must work packages** (Foundation plus FG01–FG08), covering the exact coded capabilities and dependencies
recorded in Section 3.5.1. **Birdie AI (FG08) is required for the MVP** and must provide real AI-powered contextual assistance, mistake explanations, and practice suggestions.
**FG03 MVP scope is onboarding (goals, study time, learner profile); diagnostic assessment is part of the broader product vision, not this agreed MVP list.** FG09 spaced review,
FG10 mock examination, broader diagnostic/personalization, and extra world content are not required to mark the agreed MVP complete. MVP progress is evaluated by completion of
these coding work packages; integration and release checks remain separate quality gates.

**Scope boundaries and unresolved choices.**

- The product is a **web application**; a separate native desktop or mobile app is not part of the stated proposal.
- The first release **prioritizes desktop browsers** for consistency of the 2D world. The proposal also identifies modern browsers on Windows, macOS, Android, and iOS as intended access environments; detailed browser/device support must be validated.
- Google sign-in and a public preview were described as **optional extensions**, not first-release commitments.
- The **number of fully implemented world zones** is not yet confirmed.
- The Old Clock Tower mock examination is represented in the concept as a complete 200-question exam, but the team has **not decided** whether the first release will contain the full exam or a clearly labeled partial mock.
- Technical architecture, technology stack, content quantities, and AI integration details are **pending team decisions**; they are not fixed by the two source documents.

### 2.3. Project Deliverables

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The following deliverables are derived from **PA2-2026, PA3-2026, PA4-2026, and PA5-2026**, together with the team's PA1 proposal and survey. This is a **planned delivery inventory**, not a claim that the artifacts have already been completed. The detailed sprint allocations, owners, due dates, and build schedule will be maintained in **Section 4** and Jira.

#### 2.3.1. Deliverables by Project Assignment

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

<table>
<thead>
<tr>
<th>Sprint / PA</th>
<th>Deliverable</th>
<th>Required content and submission evidence</th>
</tr>
</thead>
<tbody>
<tr>
<td><strong>Sprint 1 — PA1</strong></td>
<td>Project Proposal and Existing Application Survey</td>
<td>Project background, goals, proposed functional groups, product concept, and research/comparison of existing applications; retain the submitted PA1 documents for later
revisions.</td>
</tr>
<tr>
<td><strong>Sprint 1 — PA1</strong></td>
<td>Team and Development Process Documents</td>
<td>Team Contract, agreed responsibilities, Git/Jira collaboration process, initial repository history and supporting PA1 records.</td>
</tr>
<tr>
<td><strong>Sprint 2 — PA2</strong></td>
<td>Initial Project Plan</td>
<td>Project introduction and overview; goals, scope, assumptions, deliverables; team organization and risk management; five-Sprint Scrum schedule, detailed upcoming-sprint tasks,
and planned builds for testing.</td>
</tr>
<tr>
<td><strong>Sprint 2 — PA2</strong></td>
<td>Initial Vision Document</td>
<td>Problem and product position statements; stakeholders, users, environment and needs; competitors; product features and one or two Mermaid user-workflow diagrams; measurable
non-functional requirements where possible.</td>
</tr>
<tr>
<td><strong>Sprint 2 — PA2</strong></td>
<td>Spec Kit Initialization and Training Evidence</td>
<td>Spec Kit initialized in the repository with generated artifacts under <code>/src</code>, including <code>constitution.md</code> and other initialization Markdown files;
evidence that <strong>each team member</strong> completed the required training.</td>
</tr>
<tr>
<td><strong>Sprint 3 — PA3</strong></td>
<td>Revised Project Plan and Revised Vision Document</td>
<td>Updated second submissions incorporating PA2 TA feedback, schedule changes, functional and non-functional requirements, competitors, and user environments. Submit a
<strong>single PA3 <code>Changes.md</code></strong> with separate sections listing revisions to each document.</td>
</tr>
<tr>
<td><strong>Sprint 3 — PA3</strong></td>
<td>Use-Case Model</td>
<td>One or more <strong>Mermaid use-case diagrams</strong> containing actors, use cases, and applicable include/extend/generalization relationships; diagrams must cover <strong>all
functional requirements in the Vision Document</strong>.</td>
</tr>
<tr>
<td><strong>Sprint 3 — PA3</strong></td>
<td>Use-Case Specifications and UI Prototypes</td>
<td>A specification <strong>for every modeled use case</strong>, including ID/name, actors, description, preconditions, step-by-step basic flow, <strong>all alternative
flows</strong>, postconditions, and special requirements where applicable. Include prototype screenshots <strong>for each use case</strong>, showing screens for its basic and
alternative flows.</td>
</tr>
<tr>
<td><strong>Sprint 3 — PA3</strong></td>
<td>First Full-Stack Functional Group</td>
<td><strong>One functional group</strong> implemented end-to-end using Spec Kit (frontend UI, API/business logic, and persistent data). Submit complete source code, generated Spec
Kit specifications/plans/tasks, and a <strong>narrated demo video</strong> uploaded to YouTube (Unlisted/Public) with the link. Review/refinement of Spec Kit-generated tests is not
yet required.</td>
</tr>
<tr>
<td><strong>Sprint 4 — PA4</strong></td>
<td>Revised Use-Case Model and Specifications</td>
<td>Revise the use-case model and specifications based on PA3 TA feedback and align them with the Vision Document and implemented behavior. Submit a <strong>single PA4
<code>Changes.md</code></strong> documenting revisions, with separate sections for each affected document.</td>
</tr>
<tr>
<td><strong>Sprint 4 — PA4</strong></td>
<td>Software Architecture Documentation</td>
<td>Specify the actual frontend, backend, database and external technologies. Include a <strong>C4 Level 1 System Context</strong> diagram with explanation; a <strong>C4 Level 2
Container</strong> diagram with technologies, responsibilities and communication; and <strong>C4 Level 3 Component</strong> diagrams for both frontend and backend with component
responsibilities and relationships. All diagrams use Mermaid and <strong>must match the actual code</strong>.</td>
</tr>
<tr>
<td><strong>Sprint 4 — PA4</strong></td>
<td>Deployment Documentation</td>
<td>Mermaid deployment diagram mapping the Level 2 containers to actual or planned deployment nodes; document each node's infrastructure, deployed containers/components and
communication protocols. If deployed locally, show separate logical nodes as instructed.</td>
</tr>
<tr>
<td><strong>Sprint 4 — PA4</strong></td>
<td>Two Additional Full-Stack Functional Groups</td>
<td>Implement <strong>two more functional groups</strong> end-to-end using the Spec Kit workflow (frontend, backend, persistence). Submit narrated YouTube demo videos/links,
complete source code, Spec Kit specifications/plans/tasks, and <strong>generated test cases</strong>; complete review and refinement of these generated tests is deferred to
PA5.</td>
</tr>
<tr>
<td><strong>Sprint 5 — PA5</strong></td>
<td>Test Plan and Functional Test Case Suite</td>
<td>Document test objectives/scope, features, environment/tools, schedule/responsibilities, and entry/exit criteria. Select <strong>at least 5 use cases</strong> and design
<strong>at least 10 tests for each</strong> (<strong>minimum 50 test cases</strong>); include correctness testing for AI-powered features. Review and refine the Spec Kit-generated
tests from PA3/PA4 and add missing edge cases and coverage.</td>
</tr>
<tr>
<td><strong>Sprint 5 — PA5</strong></td>
<td>Test Execution Results and Bug Report</td>
<td>Execute <strong>all designed test cases</strong> and record test ID, execution date, Pass/Fail, and actual result. Record defects discovered <strong>including those already
fixed</strong>; link every failed test to at least one bug report containing ID, reproduction steps, expected/actual results, severity, and status. Include per-feature test totals,
passes, and failures.</td>
</tr>
<tr>
<td><strong>Sprint 5 — PA5</strong></td>
<td>Final Implemented Product and Live Demo</td>
<td>Deliver a fully functional product covering <strong>all functional groups defined for the project</strong>, implemented through Spec Kit. Conduct an approximately
<strong>15-minute demo without slides</strong>: 1–2 minute introduction, 10–12 minute working demo of <strong>2–3 key end-to-end user workflows</strong>, and 2–3 minute
technical/architecture and Spec Kit overview. <strong>Every team member participates</strong> and presents at least one part.</td>
</tr>
<tr>
<td><strong>Sprint 5 — PA5</strong></td>
<td>Reflective Report</td>
<td>Discuss team outcomes and challenges, benefits/limitations of Spec Kit, contribution and limitations of AI coding tools, actionable feedback on the course SDLC, and a
<strong>3–5 sentence individual reflection from every member</strong>.</td>
</tr>
<tr>
<td><strong>Sprint 5 — PA5</strong></td>
<td>Consolidated Final Submission</td>
<td>Submit final, mutually consistent versions of <strong>all PA1–PA5 documents</strong>, complete source code, <strong>all Spec Kit artifacts</strong> (specifications, plans,
tasks and generated tests), test documents/results/bug reports, and project-wide AI usage reporting, packaged as <code>PA5-Group[GroupId].zip</code>.</td>
</tr>
</tbody>
</table>

#### 2.3.2. Recurring Evidence and Submission Requirements

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

Across the relevant PA submissions, the team must maintain:

- **AI Usage Reports:** Declare AI usage each sprint and provide detailed logs whenever AI tools are used; consolidate usage evidence in the final package.
- **Weekly/Scrum Reports:** Record Sprint Planning, Scrum meetings, and Sprint Review in accordance with the separate *WeeklyReports* instructions, including screenshots of Jira assignments and progress.
- **Source Control and Reviews:** Keep demonstrable Git commits, reviewed pull requests, traceable task completion, and repository evidence; submit a Git log (screenshot or export).
- **Documentation Formats:** Write documents in **English Markdown**, use **Mermaid** for diagrams, and place *Performed by / Reviewed by / Edited by* immediately after every section header. Submit the original `.md` files and their PDF exports as required.
- **Submission Packaging:** Follow each PA's `PA[Number]-Group[GroupId].zip` naming convention; exclude dependencies and generated build folders such as `node_modules`, `venv`, and build artifacts from submitted source code.
- **Build and Testing Evidence:** Retain reproducible staging/integration builds, test results, demo links, and identified limitations. The number and timing of builds must be specified in Section 4 and kept consistent with Jira rather than inferred here.

#### 2.3.3. MVP Milestone and Final-Scope Dependency

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

**Team-defined MVP milestone:** Prioritize **Foundation plus the MVP capabilities of FG01–FG08** (nine implementation work packages), including real AI-powered Birdie assistance. This is an internal milestone and does not replace the final course delivery obligation.

**Planned final delivery:** [PA5-2026, Section B](PA5-2026.pdf) requires all functional groups defined in the project to be fully implemented. The final product is therefore
planned to cover **all ten groups**, including the FG03 diagnostic, FG05 advanced personalization, FG09 spaced review, and FG10 mock examination. These capabilities remain outside
the MVP definition, but are scheduled in parallel and completed by Sprint 4, potentially before the MVP milestone is reached when FG08 is completed. PA5 also requires a working
demo of all key features and at least 2–3 complete workflows. Post-MVP is a scope classification, not a requirement to postpone work or an exemption from final delivery.

**Uncommitted extensions:** Extra world zones, Google sign-in, a public preview, additional content beyond the agreed baseline, and a full 200-question mock are not confirmed
commitments. FG10 itself remains part of the planned final product. The team must decide the number and coverage of questions and whether a partial mock fulfills the intended
requirements, record the decision, and seek TA clarification where needed; PA5 does not explicitly settle that question.

**Final delivery acceptance baseline:** The following are proposed minimum observable behaviors, not proof of completion or approval to omit other agreed requirements. Before
implementation, the team must record the actual content quantities, detailed acceptance criteria, and evidence in Jira and align them with the Vision and use-case specifications.
B-numbers refer to Section 4.5; B5 is the target for final integration and B6 for release verification.

| FG | Minimum behavior to demonstrate and verify | Representative content / data to prepare | Planned build |
| --- | --- | --- | --- |
| **FG01** | Register, log in/out, recover access, and enforce learner/admin permissions. | Learner and admin test accounts; recovery delivery configuration. | B2, regression B6 |
| **FG02** | Authorized administrator manages users and learning content; unauthorized changes are rejected. | Reviewed questions, keys, audio, lessons, and world/quest records. | B2, regression B6 |
| **FG03** | Save profile and study goals; run diagnostic and present an initial result. | Reviewed Listening and Reading diagnostic items; quantity to be agreed. | B2, regression B6 |
| **FG04** | Complete Listening and Reading practice with answer validation and feedback. | Reviewed examples for Parts 1–7, including usable audio; quantities to be agreed. | B2, regression B6 |
| **FG05** | Persist and display progress and provide study recommendations based on available results and goals. | Representative learner attempts, progress, and recommendation scenarios. | B3 basic progress; B4 full scope |
| **FG06** | Navigate an interactive map and open actual learning activities. | At least one usable location with linked learning content; wider zone count to be agreed. | B2, regression B6 |
| **FG07** | Complete a quest and checkpoint, update progress, and apply eligible rewards/unlocks without duplication. | A linked quest, lesson, completion rule, and reward/unlock data. | B4, regression B6 |
| **FG08** | Generate contextual help, mistake explanations, and practice suggestions; enforce assessment restrictions. | Representative question and attempt contexts; configured AI service and test cases. | B5, regression B6 |
| **FG09** | Save contextual vocabulary and record recall for later spaced review. | Representative vocabulary with context and review history. | B3 notebook; B4 full scope |
| **FG10** | Run a timed mock, navigate and submit answers, disable in-exam hints, and review results. | Reviewed question/audio bank and agreed coverage; full vs. partial exam unresolved. | B4 full scope |

Passing a representative scenario alone is not proof that an entire FG meets its specifications. Final acceptance also requires the agreed feature-level checks, integrated flows, and PA5 test evidence.

**Implementation milestones:** PA3 requires **one full-stack functional group** and PA4 requires **two additional full-stack functional groups**, while PA5 expects the final committed feature set and tested demonstration. The group assignments and dates for these milestones are to be established in Jira and Section 4; this section does not assume which specific groups have already been completed.

All deliverables above remain **planned** until verified by actual files, repository history, reviewed Jira tasks, test execution evidence, and relevant demonstration records.

### 2.4. Assumptions and Constraints

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

**Planning assumptions** (to be checked during development):

- The target audience remains Vietnamese university students and early-career learners working toward a TOEIC Listening & Reading target of 650.
- An initial diagnostic and a learner's study availability can inform a starting path; the diagnostic does not produce an official TOEIC score.
- Learning material, audio, answer keys, and associated explanations will need to be obtained or created, checked for correctness, and used with appropriate rights.
- The learning experience can be demonstrated by completing one coherent path before the rest of the world is expanded.
- Any AI-generated explanations and recommendations will need human review and testing for accuracy and suitability.

**Confirmed constraints from the proposal and contract:**

- **Team capacity:** Five members; all participate as full-stack developers while coordinating specialist lead responsibilities.
- **Development process:** Scrum, with approximately 2 weeks per sprint in the provisional academic schedule; the contract allows approximately 2–3 weeks depending on course timing.
- **Academic schedule:** Official deadlines are set on Moodle. The team establishes an internal deadline **24 hours before** the official deadline and reserves time for review, export, and packaging.
- **Project form:** A web application with a story-driven 2D world as a learning interface, not a standalone entertainment game.
- **Documentation:** Project documents are written in English Markdown, use Mermaid for applicable diagrams, carry contribution attribution, and are exported to PDF when submitted.
- **Quality control:** Each task has a single owner and a separate reviewer. Changes follow the contract's review and merge rules.
- **Credentials and privacy:** Secrets must not be committed to Git or included in AI prompts; the contract requires local environment secrets to be excluded from version control.

**Still to be decided:** Specific frontend/backend/database technologies, hosting arrangements, individual Jira assignments for the proposed sprint allocations, the quantity of
educational content, Birdie's AI provider/model and implementation details, and the final post-MVP mock-exam coverage. These decisions should be recorded through the group's
decision-making process rather than treated as established facts.

### 2.5. External Dependencies

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The following dependencies influence planning. They are requirements or potential dependencies identified from the sources, **not assertions that external integrations are already available**.

| Dependency | Why it matters | Current handling |
| --- | --- | --- |
| Course announcements and TA feedback | Determine assignment deadlines, required outputs, and revisions. | Check official Moodle instructions. |
| Learning content and audio assets | TOEIC-focused lessons and diagnostic/mock activities require accurate questions, explanations, and sound materials. | Research sources and usage rights; confirm content availability before scheduling large-scale content work. |
| Visual and narrative assets | Featherport scenes, interfaces, and quests depend on suitable designs and graphics. | Coordinate with the Survey/UI/UX lead; confirm the source and rights for chosen assets. |
| AI service or model selection | Birdie's implementation depends on technical feasibility, cost/access conditions, and response quality. | Technical choice is pending; validate feasibility before making delivery commitments. |
| Development and collaboration services | GitHub, Jira, Figma, Google Meet, and communication channels support source control, planning, design, and meetings. | Use the workflows defined in the Group Formation Contract. |
| Browser and device capabilities | The 2D world and lesson interfaces must work in the intended operating environment. | Prioritize the desktop browser experience initially; test other targeted environments based on the approved test plan. |

---

## 3. Project Organization

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The project is managed by five students with defined coordination responsibilities and shared implementation responsibilities. Lead titles indicate ownership of coordination within an area; they do **not** excuse any member from coding, testing, or documentation. Work ownership and progress are recorded in Jira, and approved changes are maintained in the team's GitHub repository.

### 3.1. Team Structure

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The roster below follows the Group Formation Contract. The student-ID discrepancy for Tạ Đức Dũng between the contract (24127171) and the proposal (24127347) requires confirmation before submission.

| Member | Student ID | Team role | Shared responsibility |
| --- | --- | --- | --- |
| Nguyễn Diệp Thân | 24127120 | Group Leader / Scrum Master | Full-stack development, testing, documentation, and coordination. |
| Sử Trường Giang | 24127005 | DevOps / Tester / Quality Lead | Full-stack development, testing, documentation, and quality coordination. |
| Lê Trần Nguyên Ngọc | 24127090 | Proposal / Documentation Lead | Full-stack development, testing, documentation, and document coordination. |
| Huỳnh Thanh Phúc | 24127105 | Technical Lead | Full-stack development, testing, documentation, and technical coordination. |
| Tạ Đức Dũng | 24127171 | Survey / UI/UX Lead | Full-stack development, testing, documentation, and UX coordination. |

All members are expected to work across frontend and backend activities. The contract also sets the expectation that each member owns **at least two functional groups** end to end. The actual mapping of FG01–FG10 to individuals has not been provided in the two source documents and will be determined through team planning and Jira assignment.

### 3.2. Roles and Responsibilities

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

| Role | Coordination responsibilities |
| --- | --- |
| **Group Leader / Scrum Master — Nguyễn Diệp Thân** | Coordinate Scrum events and assignment planning; monitor sprint progress and communication; compile contribution evidence; facilitate decisions, risk escalation, and recovery when work is delayed. |
| **DevOps / Tester / Quality Lead — Sử Trường Giang** | Coordinate repository/tooling quality practices, shared linting/formatting and automated checks when established; maintain the test plan and test reports with input from the team; support integration and quality reviews. |
| **Proposal / Documentation Lead — Lê Trần Nguyên Ngọc** | Coordinate the completeness, clarity, consistency, and review of project documents and submissions; ensure documentation follows agreed English Markdown standards. |
| **Technical Lead — Huỳnh Thanh Phúc** | Propose technical stack and architectural options for group decisions; coordinate implementation decisions and consistency; resolve technical deadlocks according to the contract. |
| **Survey / UI/UX Lead — Tạ Đức Dũng** | Coordinate user/product survey input, UX concepts, Figma designs, and the consistency of interfaces with the proposed learner journey. |

**Responsibilities shared by every member** include owning assigned functional-group work from specification to implementation, performing basic self-tests, updating Jira, contributing personal commits and pull requests, writing assigned weekly-report content, attending sprint events, maintaining AI usage evidence, reviewing teammates' work, and reporting risks early.

**Decision authority:** Individual contributors decide small implementation details within their own task. Scope, technology stack, architecture, database design, UI patterns, and
other group-level choices require discussion and consensus or a majority vote. At least four of five members must participate in group decisions. The Technical Lead resolves
technical deadlocks; the Leader/Scrum Master resolves other deadlocks, as provided by the contract. Important technical decisions are recorded in the repository.

### 3.3. Task Assignment and Peer Review

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

**Task ownership and Jira tracking.** All project activities—including implementation, testing, documentation, design, DevOps configuration, and self-training—must be registered in
Jira before work begins. Each task has exactly one owner, a different member assigned to review it, a due date, and traceable completion evidence. Large activities are divided into
smaller tasks with individual owners. The relevant area lead coordinates task quality, while the Scrum Master monitors sprint progress and dependencies.

The Jira lifecycle remains **`To Do → In Progress → Review → Done`**. Members update task status when the work actually changes state, not retrospectively. Jira records creation, assignment, and completion dates; relevant pull requests reference their Jira tasks. Sprint and weekly reports include Jira screenshots documenting assignment and progress.

**Branching and integration workflow (team-selected).** The team has selected a two-environment workflow in which code is integrated and tested through `staging` before a release into `main`:

| Criterion | Merge into `staging` | Merge into `main` |
| :--- | :--- | :--- |
| **Purpose** | Integrate individual tasks and test their combined behavior in the staging environment. | Publish a verified, production-ready release. |
| **Source branch** | A short-lived task branch created from the latest `staging`, such as `feat/login-form` or `docs/project-plan`. | **Only `staging`**, after staging verification and release approval. |
| **Scope** | One focused Jira task, including relevant code, tests and documentation. | The agreed release milestone, with the complete difference between `staging` and `main` reviewed. |
| **Review** | At least one team member other than the PR author approves the changes. | At least one member other than the PR author approves the release PR and its supporting evidence. |
| **Testing** | Run local tests and pass the configured required PR checks; verify integration after deployment to staging. | Verify the exact release candidate through applicable acceptance, integration and regression checks; resolve release blockers before merging. |
| **PR evidence** | Jira reference, description of what changed and why, local test results and required documentation updates. | Milestone, included changes, tested commit/build, test results, known issues and recovery plan. |
| **Direct pushes** | **Not allowed.** Changes enter through approved pull requests with passing required checks. | **Not allowed.** Changes enter through approved release pull requests from `staging`. |
| **After merge** | Delete the task branch, deploy to staging and record integration results; track defects in Jira. | Deploy to production and run smoke tests; follow the recovery procedure if verification fails. |
| **Deployment proposal** | Docker image published to GHCR and deployed to the staging service on VPS port **8401**. | Verified release image deployed to the production service on VPS port **8400**. |

The deployment pipeline and automated checks remain planned controls until implemented and verified. Jira completion follows the Definition of Done and contract alignment described below.

Task branch names follow **`<type>/<short-description>`**, where `<type>` is one of `feat`, `fix`, `docs`, `refactor`, `test`, or `chore` (for example, `feat/login-form` or
`docs/project-plan`). Branch naming will be checked automatically; nonconforming branch names are intended to fail the pull-request check. Members create small, focused commits
under their personal GitHub accounts, using **Conventional Commits**, for example `feat(auth): add login validation`.

The intended integration path is:

```mermaid
flowchart LR
    A[Create task branch from staging] --> B[Implement and run local tests]
    B --> C[PR to staging]
    C --> D[Peer review and CI checks]
    D --> E{Approved and checks pass?}
    E -- No --> B
    E -- Yes --> F[Merge to staging]
    F --> G[Deploy staging and perform integration tests]
    G --> H{Release accepted?}
    H -- No --> I[Log bugs in Jira and fix in task branches]
    I --> C
    H -- Yes --> J[PR from staging to main]
    J --> K[Approval and release checks]
    K --> L[Merge to main and deploy production]
```

**Pull-request submission and review.** Each pull request must be limited to a focused task and include the Jira reference, a description of what changed and why, local test
evidence, and any required documentation updates. PR titles follow a Conventional Commits format such as `feat: add login page`, `fix(auth): correct token refresh`, or
`docs: update project plan`. Automated PR-title linting is planned to reject titles that do not follow the chosen convention.

Every pull request—code or documentation—requires approval from **at least one team member other than its author**. The team uses round-robin cross-review and cross-testing so that
review responsibilities are distributed. Reviewers respond within **48 hours** or notify the group and nominate a replacement. Reviewers verify task requirements, readability,
relevant tests, secrets handling, and documentation consistency. Feedback is resolved in the pull request; unresolved discussions follow the contract's review-disagreement and
decision-making rules.

**Automated quality and security gates (planned CI/CD).** The DevOps/Testing team proposes the following checks as pull-request gates once the corresponding GitHub workflows are implemented and enabled:

| Check | Purpose | Intended result |
| --- | --- | --- |
| Branch-name validation | Verify the required task-branch prefixes. | Block a nonconforming task branch from merging. |
| PR-title lint | Enforce Conventional Commits titles. | Block an invalid PR title from merging. |
| Super-Linter and project linters | Detect supported syntax, formatting, and style issues. | Report actionable failures for correction before merge. |
| Gitleaks | Detect potentially committed credentials or tokens. | Stop the merge until findings are resolved; exposed credentials must be revoked or rotated. |
| Trivy | Check applicable source/dependencies, images, or configurations for known security issues. | Report findings and apply the team's agreed severity threshold before merge. |
| Automated tests | Run the configured unit/integration tests and other applicable checks. | Require the relevant tests to pass before merge. |
| PR Labeler | Label pull requests by changed paths and/or branch type, such as `frontend`, `backend`, `docker`, `ci/cd`, and `target:staging`. | Help reviewers identify scope; labels do **not** replace required approvals or checks. |

The checks above are **planned controls**, not a claim that the workflows are already installed or operational. Exact tooling, failure thresholds, and branch protection settings must be verified in the GitHub repository before being represented as active enforcement.

**Build, deployment, and environment verification (DevOps proposal).** After an approved merge into `staging`, the proposed pipeline builds a Docker image, publishes it to **GitHub
Container Registry (GHCR)**, and updates the staging service on a VPS through a secure SSH-based deployment process. Following staging tests and an approved `staging → main`
release pull request, the corresponding production image is deployed. The proposed service ports are **8401 for Staging** and **8400 for Production**. Credentials must be stored as
protected deployment secrets rather than committed to the repository.

The team aims to minimize deployment interruption, but **zero-downtime deployment is not guaranteed by Docker and SSH alone**; that outcome depends on the final container replacement, health-check, and traffic-switching design. The build count, testing dates, release readiness criteria, and operational details will be finalized in **Section 4.5 — Build and Testing Plan** and aligned with Jira.

**Definition of Done and contract alignment.** Until the Group Formation Contract is formally amended, its existing Definition of Done remains authoritative: a task is `Done` only
when (1) the work meets task and assignment requirements, (2) a different member has reviewed it, (3) relevant tests pass and documentation is updated, and (4) the change has
reached `main` and Jira is updated. **This fourth rule conflicts with the new staging-first workflow**, where a completed development task may wait in `staging` for a later
release.

The proposed amendment is to distinguish **task completion** from **production release**: a development task becomes `Done` after an approved PR is merged into `staging`, relevant
CI checks pass, required staging verification is recorded, and Jira is updated; promotion from `staging` to `main` is then tracked as a separate release activity. This amendment
**requires a team decision and an update to the Group Formation Contract** under its agreed change-control process. Until that approval, the team must not silently replace the
contract's `main`-merge requirement.

Contribution is assessed through completed, reviewed work and verifiable Jira, GitHub, and test evidence—not commit counts or lines of code alone. A member at risk of missing a task deadline must report the issue as soon as it becomes known and at least **24 hours before the due date**; any reassignment is recorded in Jira before the replacement work begins.

### 3.4. Communication and Collaboration

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

**Regular communication.** The Group Formation Contract establishes two online meetings each week:

| Arrangement | Agreed rule |
| --- | --- |
| Weekly meeting frequency | **Twice per week** |
| Wednesday meeting | **20:00–22:00** |
| Sunday meeting | **20:00–22:00** |
| Meeting venue | **Google Meet** |
| Primary notification channel | **Discord** |
| Additional contact channels | **Messenger, Zalo, mobile phone** |
| Standard absence or schedule-change notice | **At least 24 hours in advance** |
| Emergency notice | **At least 6 hours in advance**, or as soon as possible |
| Response expectation during a sprint | Acknowledge notices; no response for over **24 hours** is handled under the contract. |

Members who cannot attend post a notice in the group chat, explain the reason, and summarize the status of their current work. Members are required to acknowledge notifications. If a member does not respond, the Leader or designated coordinator attempts direct contact and follows the contract's escalation procedure if necessary.

**Scrum collaboration.** The weekly meeting slots are used for the following events as each PA/sprint progresses:

| Event | Timing | Expected outcome |
| --- | --- | --- |
| Scrum Meeting 1 | Approximately one week into the sprint | Report completed work, next steps, obstacles, and any needed reprioritization. |
| Scrum Meeting 2 | At least three days before the internal deadline | Recheck status and blockers; decide whether optional content must be reduced to protect required deliverables. |
| Sprint Review | After deliverables are ready and before the official deadline | Check assignment requirements, perform a brief retrospective, compile contribution evidence, and review the contract. |
| Sprint Planning | Meeting after the next PA is released | Understand requirements, create and assign Jira tasks, set internal deadlines, and identify known unavailability. |

The contract requires attendance at all four events. Meeting outcomes are recorded in weekly reports following the course's *WeeklyReports* instructions. The official submission
deadlines are obtained from Moodle, and the team sets the internal deadline **24 hours earlier**. The final 48 hours before the official deadline are reserved for internal
submission activities, with the final 24 hours dedicated to review, PDF export, Git log export, and packaging.

**Daily collaboration and shared artifacts.**

- **Jira** is the source of task ownership, status, and sprint progress. Assigned work must be logged before implementation begins.
- **GitHub** holds source code and project documents in one private repository. Branches and pull requests are the standard way to submit, review, and integrate changes.
- **Documentation** is written in English Markdown, with Mermaid diagrams where appropriate and attribution recorded after section headings. Documents are exported to PDF for submission.
- **AI-assisted work** must be understood, verified, tested, logged, and peer-reviewed; confidential information and credentials must not be included in prompts.

**Collaboration decisions and blockers.** Team-wide decisions are recorded in meeting minutes, and significant technical decisions are documented under
`/docs/analysis-and-design/`. When a task is blocked, the team first offers support or reallocates work. If a sprint remains at risk, it reduces lower-priority optional work using
**Must / Should / Could** priorities while keeping mandatory assignment deliverables and submission requirements intact. Unresolved conflicts follow the contract's
direct-discussion, mediation, group-decision, and TA/instructor escalation process.

---

### 3.5. Risk Management

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The Little Bird team manages project risks with the immediate objective of delivering its **agreed Minimum Viable Product (MVP)** before expanding toward the full
ten-functional-group product vision. This section uses the MVP boundaries confirmed by the team, the dependencies in its implementation order, and the delivery process in
`plan(2).md`. Ratings and risk-owner assignments below are provisional planning recommendations; they are not records of incidents that have already occurred.

#### 3.5.1. Risk Management Approach

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

Risk management follows **Identify → Assess → Prioritize → Mitigate → Monitor → Respond → Review**. Risks may be raised by any team member during Sprint Planning, Scrum meetings,
pull-request review, testing, or Sprint Review. The proposed risk owner monitors warning signs and coordinates a response; **each resulting Jira task is assigned to one performer
and reviewed by another member**. High-priority risks should be assigned preventive tasks before their dependencies become blockers.

**MVP completion definition.** The team's agreed scope is expressed in **nine mandatory implementation work packages: Foundation plus eight functional groups**. MVP progress is
measured by the number of these work packages whose listed coding capabilities have been completed and reviewed, **not** by completing the entire product proposal or demonstrating
learner score improvements. Integration and release tests verify product quality separately; a passing CI pipeline alone is not evidence that all required capabilities have been
implemented.

| Order | Mandatory MVP work package | Required coded capabilities | Dependencies |
| --- | --- | --- | --- |
| **1** | **Foundation** | Database schema, API contracts, project structure, CI/CD | None |
| **2** | **FG01 — Authentication** | Register, Login, Logout, Role-Based Access (**delayed**) | Foundation |
| **3** | **FG02 — Content Foundation** | Question Bank, Lesson Model, Audio/Media Storage, Content Import | Foundation; FG01 for protected administrator integration |
| **4** | **FG03 — Onboarding** | Goal Selection, Study Time, Learner Profile | FG01 |
| **5** | **FG04 — TOEIC Lessons** | Lesson Player, Listening/Reading Questions, Answer Validation, Feedback | FG02 Content Foundation |
| **6** | **FG05 — Progress Tracking** | Lesson Completion, XP, Learning History, Basic Hero Profile | FG01, FG04 |
| **7** | **FG06 — Virtual World** | Featherport Map, Location Navigation, Interactive Objects | Foundation world data model; FG04 integration when opening lessons |
| **8** | **FG07 — Quest System** | Quest Assignment, Quest Completion, Rewards, Zone Unlock | FG04, FG05, FG06 |
| **9** | **FG08 — Birdie AI Assistant** | **AI-powered** Contextual Assistance, Mistake Explanation, Practice Suggestions | FG04, FG05; FG03 for deeper personalization |

This is a dependency-respecting planning order, not a requirement to implement every package serially. FG02 schema/import tasks and an FG06 standalone world prototype may begin in
**PA2 Week 2** once minimal data contracts are agreed, even though FG01 starts in PA3. FG01 and the continuation of FG02 can proceed in parallel after shared Foundation work; FG03
follows FG01, and FG04 follows stable FG02 content contracts. The administrator interface for FG02 also requires FG01 role-based access before integration, even when content
storage and import are developed independently. Prioritize FG01–FG08 while allowing scheduled FG09 and FG10 work in parallel when capacity and dependencies permit, without delaying
the MVP or final delivery. FG09 can reuse FG04 learning context and learner ownership from FG01; FG10 can reuse FG02 question/audio content, FG04 answer validation, and FG05
attempt/progress records. Neither is a prerequisite for the MVP; both are planned for final delivery.

**Boundary clarification:** The MVP includes the specified **FG03 onboarding capabilities**, but not the broader diagnostic assessment promised by the full proposal. It includes an
**AI-powered FG08**, not a static FAQ or rule-only tutor. FG09 Spaced Review, FG10 Full Mock Examination, broader personalization, additional world zones, and other proposal
elements are **post-MVP unless the team explicitly adds them to the MVP baseline**. Reducing content quantity or visual effects does not authorize removal of a listed Must
capability.

**Scope-change rule:** When threatened, the team first defers uncommitted extensions, reduces nonessential polish, and reassigns tasks; it may reschedule post-MVP work only if
final delivery remains feasible. Reducing content volume must preserve agreed feature requirements. Any proposed change to the final functional scope must be recorded, aligned
across documents, and clarified with the TA where needed; post-MVP status alone is not permission to remove a group. The selected development path is **task branch → staging →
main**. The team does not treat a green CI status as proof of functional completeness; staging checks and feature-specific evidence are needed before release.

#### 3.5.2. Risk Identification and Assessment

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

The team considers **people and schedule**, **dependency and architecture**, **educational content**, **virtual-world and quest integration**, **AI reliability and correctness**, **security and quality**, and **delivery/compliance**.

| Rating | Likelihood | Impact |
| --- | --- | --- |
| **Low (1)** | Unlikely under current assumptions | Limited rework, no meaningful impact on required functionality |
| **Medium (2)** | Plausible because of an existing dependency or technical uncertainty | May delay an activity, cause rework, or reduce optional polish |
| **High (3)** | Likely without preventive action or supported by a strong warning sign | May block a Must package, compromise correctness/security, or threaten a release or PA submission |

**Priority score = Likelihood × Impact**: **Critical = 9; High = 6; Medium = 3–4; Low = 1–2**. These are *ordinal planning scores*, not measured probabilities. Ratings should be rechecked after actual implementation and testing evidence is available.

**Key dependency concentration:** Foundation enables FG01/FG02 and the world data model; FG01 enables FG03 and protects FG02 administrator actions; FG02 enables FG04; FG01 and FG04
enable FG05; FG04 links lessons into FG06; FG04, FG05, and FG06 enable FG07; and **FG04 and FG05 enable Birdie AI (FG08)**, with FG03 available for deeper personalization. The
marked FG01 delay and the FG04/FG05 integration path therefore deserve specific early-warning checks. The final model/provider, code-level completion criteria, and exact CI
implementation must be validated in Jira and the repository rather than assumed complete.

#### 3.5.3. Risk Register

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

<table>
<thead>
<tr>
<th>Risk ID</th>
<th>Description</th>
<th>Likelihood</th>
<th>Impact</th>
<th>Priority</th>
<th>Mitigation</th>
<th>Contingency</th>
<th>Risk Owner (proposed)</th>
<th>Trigger / Early Warning</th>
</tr>
</thead>
<tbody>
<tr>
<td><strong>R01</strong></td>
<td><strong>Member absence or slow peer review</strong> delays assigned Must work and dependent PRs.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Record availability, use small Jira tasks and handover notes, and name a separate reviewer for each task.</td>
<td>Reassign blocked tasks and reviewers in Jira, redistribute workload, and use the agreed escalation process.</td>
<td><strong>Thân — Scrum Master</strong></td>
<td>A Must task is forecast to miss its due date; a review exceeds the team's 48-hour response expectation; no response for more than 24 hours in a sprint.</td>
</tr>
<tr>
<td><strong>R02</strong></td>
<td><strong>MVP scope creep</strong>: final-scope work, extra worlds or polish consume capacity needed for the nine MVP packages.</td>
<td>H (3)</td>
<td>H (3)</td>
<td><strong>Critical (9)</strong></td>
<td>Maintain an MVP checklist and a separate final-delivery backlog; estimate effort and track blockers for both.</td>
<td>Defer uncommitted extensions, reschedule final-scope work without losing the PA5 target, and reduce nonessential polish; <strong>do not cut FG08 AI or another required
capability</strong>.</td>
<td><strong>Thân — Scrum Master</strong></td>
<td>Lower-priority work delays an incomplete MVP package; a milestone is missed; either backlog stops progressing.</td>
</tr>
<tr>
<td><strong>R03</strong></td>
<td><strong>Incomplete Foundation or inconsistent API/data contracts</strong> force changes across Authentication, Content, Lessons and Progress.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Review schema, data ownership, API contracts and project structure before parallel implementation; implement small contract tests.</td>
<td>Stabilize the shared contract, update consumers through focused Jira tasks, and delay dependent work until interfaces match.</td>
<td><strong>Phúc — Technical Lead</strong></td>
<td>Dependent work begins without approved schema/API examples; two modules disagree on required field names or response format.</td>
</tr>
<tr>
<td><strong>R04</strong></td>
<td><strong>Delayed FG01 Authentication</strong> blocks FG05 progress ownership and FG03 profile integration; role checks may remain incomplete.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Define the account/user-ID contract early; use test fixtures or isolated mock authentication only during development; reserve an explicit integration task.</td>
<td>Reprioritize FG01 implementation and integration; keep unfinished modules in development and <strong>do not count mocked auth as completed FG01</strong>.</td>
<td><strong>Phúc — Technical Lead</strong></td>
<td>FG05/FG03 integration is ready but Register, Login, Logout or server-side Role-Based Access is missing.</td>
</tr>
<tr>
<td><strong>R05</strong></td>
<td><strong>Insufficient, incorrect or unlicensed question/audio/media content</strong> blocks FG02 import and FG04 listening/reading activities.</td>
<td>H (3)</td>
<td>H (3)</td>
<td><strong>Critical (9)</strong></td>
<td>Inventory original/permitted assets with source, rights, answer key and explanation; test content-import and audio playback with representative data.</td>
<td>Replace disputed/unusable materials with authored or properly licensed alternatives; reduce content volume while preserving Listening and Reading functionality.</td>
<td><strong>Ngọc — Documentation Lead, proposed content coordinator</strong></td>
<td>Required media cannot be legally used, fails import/playback, or a lesson lacks validated question/answer material.</td>
</tr>
<tr>
<td><strong>R06</strong></td>
<td><strong>Faulty answer validation or educational feedback</strong> reports incorrect results and undermines FG04, FG05 and Birdie explanations.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Review answer keys and explanations; unit-test scoring and question types; store trustworthy attempt results for dependent features.</td>
<td>Remove or correct invalid items, repair the scorer, and recalculate affected results when feasible before release.</td>
<td><strong>Phúc — Technical Lead</strong></td>
<td>A reviewed question is incorrectly scored or a displayed feedback message contradicts the answer key.</td>
</tr>
<tr>
<td><strong>R07</strong></td>
<td><strong>Broken integration or persistence</strong> produces inconsistent lesson completion, XP, quest rewards or zone unlock across FG04/FG05/FG06/FG07.</td>
<td>H (3)</td>
<td>H (3)</td>
<td><strong>Critical (9)</strong></td>
<td>Agree on shared progress/quest events and transaction rules; use representative integration tests and controlled sample records.</td>
<td>Block release of the broken path, fix data mapping and idempotency, and restore a verified build; keep all Must functions in scope.</td>
<td><strong>Phúc — Technical Lead</strong></td>
<td>Completing a lesson does not persist progress; rewards duplicate; a quest unlocks incorrectly or fails to unlock.</td>
</tr>
<tr>
<td><strong>R08</strong></td>
<td><strong>2D map performance or interaction complexity</strong> delays FG06 navigation and links from world objects to lessons.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Prototype a lightweight, reusable map with clickable objects and lesson links; benchmark on target desktop browsers.</td>
<td>Reduce animation/asset complexity or use an HTML/CSS/SVG interactive map <strong>while retaining map, location navigation, and interactive objects</strong>.</td>
<td><strong>Dũng — UI/UX Lead</strong></td>
<td>World navigation cannot open a lesson or main interactions fail on a supported browser.</td>
</tr>
<tr>
<td><strong>R09</strong></td>
<td><strong>Birdie AI provider/model failure, quota, latency or cost</strong> prevents the mandatory AI functionality of FG08.</td>
<td>H (3)</td>
<td>H (3)</td>
<td><strong>Critical (9)</strong></td>
<td>Run an early API/model proof of concept; budget usage; implement timeouts, retries, provider abstraction and a validated alternate AI model if feasible.</td>
<td>Switch to a <strong>previously tested AI model/provider</strong> (or a validated local model). If all AI paths fail, keep lessons available but <strong>mark FG08 incomplete and
the MVP not yet accepted</strong> until AI is restored.</td>
<td><strong>Phúc — Technical Lead</strong></td>
<td>AI requests repeatedly fail or exceed agreed latency/cost thresholds; contextual explanations or suggestions cannot be generated.</td>
</tr>
<tr>
<td><strong>R10</strong></td>
<td><strong>Birdie gives irrelevant, incorrect or answer-revealing assistance</strong>, harming learner trust or assessment integrity.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Provide verified lesson context and attempt history; test all three AI abilities; enforce assessment-mode access rules on the server, not only in prompts.</td>
<td>Restrict affected AI actions, revise context/policy and retest; use another functioning AI configuration if necessary. <strong>Do not substitute static hints as proof of AI
completion.</strong></td>
<td><strong>Phúc — Technical Lead</strong></td>
<td>Birdie hallucinates a rule on a curated test set, leaks locked answers, or fails a required contextual-assistance scenario.</td>
</tr>
<tr>
<td><strong>R11</strong></td>
<td><strong>Late FG03 onboarding integration</strong> causes missing study goals, study time or learner profiles, or blocks AI deep-personalization work.</td>
<td>M (2)</td>
<td>M (2)</td>
<td><strong>Medium (4)</strong></td>
<td>Define profile fields and save/update contracts early; schedule FG03 after FG01 and verify persistence before deeper personalization; keep FG08's baseline context tied to
FG04/FG05.</td>
<td>Implement a minimal goal/time/profile form backed by real persisted data; defer <em>deeper personalization</em>, not required onboarding.</td>
<td><strong>Phúc — Technical Lead</strong></td>
<td>FG03 cannot store/retrieve goal, study time or profile when it enters the integration stage.</td>
</tr>
<tr>
<td><strong>R12</strong></td>
<td><strong>Green CI/build but incomplete or broken Must functionality</strong> creates false MVP-completion claims.</td>
<td>H (3)</td>
<td>H (3)</td>
<td><strong>Critical (9)</strong></td>
<td>Track each required coded capability against Jira/PR evidence; run unit/integration tests and feature demonstrations; use browser checks to validate staging integration
separately.</td>
<td>Hold <code>staging → main</code>, fix failed functions, and correct the MVP completion count; do not equate build success with feature completion.</td>
<td><strong>Giang — DevOps / Quality Lead</strong></td>
<td>CI passes but a Must capability is absent, not integrated, or fails its acceptance scenario.</td>
</tr>
<tr>
<td><strong>R13</strong></td>
<td><strong>Authorization failures, leaked credentials or unsafe AI data flow</strong> expose learner records or content-management controls.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Apply server-side roles and ownership rules, protect <code>.env</code>/CI secrets, scan dependencies and prevent personal data from entering prompts unnecessarily.</td>
<td>Rotate compromised keys, disable affected endpoints, patch authorization and retest before deployment.</td>
<td><strong>Giang — DevOps / Quality Lead</strong></td>
<td>A learner can access admin actions or another user's data, or a secret appears in the repository/logs.</td>
</tr>
<tr>
<td><strong>R14</strong></td>
<td><strong>Staging, container or demo deployment failure</strong> blocks integrated verification or final presentation.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Verify the proposed Docker/GHCR/VPS pipeline incrementally; preserve tagged known-good images and a documented local launch path.</td>
<td>Roll back to the last verified version, repair staging, or run the known-good local build for the demo with all Must capabilities.</td>
<td><strong>Giang — DevOps / Quality Lead</strong></td>
<td>Build cannot deploy/start, staging smoke checks fail, or the live demo environment becomes unavailable.</td>
</tr>
<tr>
<td><strong>R15</strong></td>
<td><strong>Missing PA2/PA3 evidence</strong> (Spec Kit, AI usage log, weekly reports, Jira screenshots, Markdown/PDF or Git history) threatens assessment.</td>
<td>M (2)</td>
<td>H (3)</td>
<td><strong>High (6)</strong></td>
<td>Maintain an assignment checklist in Jira; collect evidence continuously; perform an independent document/package review before the internal deadline.</td>
<td>Pause nonessential polish, recover missing mandatory evidence and verify the final package before submission.</td>
<td><strong>Ngọc — Documentation Lead</strong></td>
<td>A required artifact or proof of completion is missing at the internal review checkpoint.</td>
</tr>
</tbody>
</table>

**Initial critical risks:** R02 (MVP scope creep), R05 (learning content), R07 (integration/persistence), R09 (mandatory AI availability), and R12 (false completion confidence). These ratings are proposed priorities and should be revisited after an actual sprint assessment.

#### 3.5.4. Mitigation and Contingency Plans

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

The table above gives a preventive action, response action, responsible lead and activation trigger for **every** risk. The following operational rules address the most important dependencies.

**A. Preserve the full Must list and final scope (R02–R04).** The MVP target is **9/9 completed implementation packages**, including Foundation and FG01–FG08. Each completed
package needs traceable implemented code, peer review and feature-specific checks. Diagnostic assessment, spaced review, advanced personalization and FG10 are outside the MVP
baseline but are planned for Sprint 3–4, potentially before FG08 completes the MVP. Extra zones remain uncommitted. The team may reduce nonessential content or animations only
while preserving agreed requirements for all final-scope groups.

**B. Treat Authentication as an integration dependency despite its delayed schedule (R03–R04).** Develop FG02/FG04 using test fixtures where independent. Build other features
against an agreed user-ID and permission contract, but distinguish temporary test authentication from completed FG01. Before counting FG05 and FG03 as integrated, confirm they work
with real registered/login users and authorization rules.

**C. Protect content, scoring, and saved state (R05–R07).** Test question import and audio storage before scaling content creation. Require answer-key checks and test at least the flows of submitting a Listening/Reading response, receiving feedback, recording lesson completion, awarding XP, and unlocking the correct zone. Use explicit rules to prevent duplicate XP on repeated requests or reloads.

**D. Maintain real AI as a mandatory FG08 implementation (R09–R10).** Birdie must produce model-generated, context-aware responses for **all three required capabilities**: (1)
contextual assistance, (2) mistake explanation, and (3) practice suggestions. An initial implementation can use FG04 question/lesson context and FG05 attempt/progress data; FG03
information can enrich personalization later. Recommended failover sequence:

1. Primary AI provider/model with bounded timeout, limited retries and usage monitoring.
2. A **second pre-integrated and tested AI provider/model**, selected based on available cost, credentials, latency and response quality; alternatively, a local open-weight model **only if demonstrated feasible on actual project hardware**.
3. If both AI routes fail at runtime, show a temporary service-unavailable notice while preserving non-AI lessons and progress. This is **incident containment, not an accepted MVP fallback**: FG08 remains incomplete/unavailable and the team must restore actual AI before declaring the full MVP finished.

Curated explanations may supplement AI responses for accuracy, but a hardcoded script, FAQ, or rule-only tutor **does not satisfy FG08**. Prevent answer leakage by limiting the information and tools available during restricted question/assessment states; test this policy in addition to prompt behavior.

**E. Simplify the world implementation without deleting FG06 (R08).** Develop the independent FG06 map/navigation prototype in **PA2 Week 2**, then connect it to actual FG04
lessons in **PA3 Week 2**. If heavy rendering threatens delivery, implement the Featherport Map using HTML/CSS/SVG or another lightweight browser technology. Preserve **location
navigation, interactive objects and opening FG04 learning content from those objects**. Drop nonessential animation, complex movement and large asset sets first; a plain question
list without a world map does not meet the confirmed Must definition.

**F. Separate feature completion from release readiness (R12–R14).** Each work package has a coded-capability checklist and review evidence. The build pipeline answers *can the
project build and satisfy configured checks?* Staging integration tests answer *do the connected modules work together?* These checks do not change the team's feature-count-based
MVP scope, but prevent marking broken or incomplete features as finished. Before promotion from `staging` to `main`, verify representative end-to-end functionality and keep a
rollback path. The specific test framework and pass thresholds remain implementation choices, not confirmed tools.

**G. Protect mandatory assignment evidence (R15).** Create one Jira ticket and reviewer per report or mandatory artifact; retain AI logs, Spec Kit training evidence, pull-request records, task screenshots and Markdown/PDF versions. Review the risk register at Scrum meetings and revise it after TA feedback.

#### 3.5.5. Risk Monitoring and Review

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

| Event / Checkpoint | What to monitor | Evidence / Decision |
| --- | --- | --- |
| **Sprint Planning** | Agree on the nine Must implementation packages, assignments, dependency dates and critical-risk owners. | Jira package checklist and risk register; each task has one performer, a separate reviewer and due date. |
| **Scrum Meeting 1** | Track **completed MVP packages / 9**, the PA2 W2 FG06/FG02 early-start handoff, FG01 delay, FG02/FG04 content readiness, and Birdie AI proof-of-concept status. | Updated Jira progress and risk triggers recorded in meeting minutes. |
| **Scrum Meeting 2** | Review threatened MVP and final-delivery dates and activate recovery before the submission buffer. | Reassignments, revised schedules for final-scope work, deferred uncommitted extensions, and an updated risk register. |
| **Per PR and staging build** | Verify implemented capabilities, review/CI results, API/data compatibility, content playback, saved progress and all three Birdie AI actions. | PR links, test evidence and build ID; release blockers tracked in Jira. |
| **Before `staging → main`** | Check that Must functionality required for the release is integrated, significant known failures are fixed, and a recoverable version exists. | Staging acceptance record, risk decisions, deployment/rollback evidence. |
| **Sprint Review and PA3** | Review realized risks, mitigations, MVP implementation count and TA feedback. | Revised section 3.5, Jira history and weekly report. |

The Scrum Master maintains the register and coordinates escalation. A risk owner reports activation of a trigger, assigns corrective work through Jira and obtains an independent review. **No fixed date or completion claim has been invented:** final build dates, AI models, hosting readiness and measured acceptance results must be supplied by the relevant implementation and testing records.

**Source alignment:** `plan(2).md` (scope, dependencies, five-member organization and staging workflow); `Project_Proposal.md` (broader FG01–FG10 product concept and learner outcomes); `PA2-2026.pdf` (at least three risks and mitigation strategies). The nine-package MVP list and the requirement to retain AI come from the team's latest confirmed decisions.

## 4. Project Plan

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

This section defines the development process, sprint-level roadmap, five-week implementation schedule, functional dependencies, proposed task ownership, and build/testing
checkpoints for **Little Bird TOEIC Journey**. The plan uses the same five Project Assignments (PA1–PA5), with **early independent implementation of FG06 and, if feasible, FG02
during Week 2 of Sprint 2 (Nov 1–7)**, followed by the same five-week primary implementation window: **Sprint 3 (two weeks), Sprint 4 (two weeks), and Week 1 of Sprint 5 (one
week)**. The last week of Sprint 5 is reserved primarily for system verification, defect correction, final demonstrations, and submission.

**Planning boundary.** PA1 and PA2 retain their existing schedule, mandatory focus, and assignment deliverables; **only optional, parallel coding work has been added to PA2 Week
2**. These early tasks must not displace the required PA2 Project Plan, Vision Document, Spec Kit setup/training, or reporting. The dates below are internal planning targets, not
verified Moodle deadlines. Functional-group codes follow **Section 2.2 of this Plan**, which deliberately renumbers the original Project Proposal groups. In particular, **FG02 =
Administration/Content**, **FG04 = TOEIC Lessons**, **FG06 = Virtual World**, and **FG08 = Birdie AI** in this document. The team must use one numbering scheme consistently in
Jira, Spec Kit, the Vision Document, and diagrams.

### 4.1. Development Process (Scrum)

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

The team adopts **Scrum** as the delivery process and uses **Specification-Driven Development (SDD)** with GitHub Spec Kit for each implemented functional group. Five approximately two-week sprints correspond to PA1–PA5. Each sprint produces verifiable documentation, software, testing evidence, or a combination of these artifacts.

| Scrum activity | Practice | Expected evidence |
| :--- | :--- | :--- |
| **Scrum Meeting 1** | Check progress, blockers, dependent tasks, and emerging risks approximately one week into the sprint. | Weekly report, updated Jira board, decisions/actions. |
| **Scrum Meeting 2** | Resolve blockers and reduce nonessential scope before the submission buffer. | Updated task priorities, risk responses, integration status. |
| **Sprint Review and Retrospective** | Demonstrate actual output, review assignment deliverables, and improve team processes. | Demo/build evidence, acceptance notes, retrospective and contribution summary. |
| **Sprint Planning** | Define sprint goals, break work into Jira tasks, assign one performer and a separate reviewer, record dependencies and due dates for the next sprint. | Sprint Backlog, task ownership, due dates, capacity agreement for the next sprint. |

**Implementation standards.** Work proceeds through Spec Kit specifications, plans, tasks, implementation, local tests, peer review, and recorded integration. Jira follows
`To Do → In Progress → Review → Done`. Short-lived task branches, conventional commit messages, reviewed pull requests, and automated CI checks are used for source changes. Section
3.3 proposes the integration path **task branch → staging → main**; this is a *proposed amendment* to the current Team Contract's `main`-merge Definition of Done and must not be
treated as formally approved until the contract is updated. Until then, the existing contract remains authoritative.

All five members participate in full-stack coding, testing, documentation, and reviews. Implementation can proceed concurrently **only after common entity definitions, database migrations, API contracts, and interface responsibilities are agreed upon**. A passing build or a mock-only screen does not count as an end-to-end completed functional group.

### 4.2. Project Roadmap and Milestones

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

#### 4.2.1. Overall Sprint Roadmap

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

| Sprint | Proposed duration | Primary focus | Planned milestone and assignment deliverables |
| :--- | :--- | :--- | :--- |
| **Sprint 1 — PA1** | **Oct 12–24, 2026** | Project Initiation & Feasibility | Project proposal, existing application survey, team contract, development tools and workflow setup. |
| **Sprint 2 — PA2** | **Oct 25–Nov 7, 2026** | Project Planning & Requirements Definition | Required PA2 deliverables unchanged: initial Project Plan, Vision Document, Spec Kit initialization and training. Parallel early implementation in Week 2 (Nov 1–7): FG06 interactive map/navigation prototype; FG02 content data contracts, sample import and admin UI scaffold if capacity permits. |
| **Sprint 3 — PA3** | **Nov 8–21, 2026** | Detailed Requirements & First Working Features | Target full acceptance of FG01, FG02, FG03 including diagnostic, FG04, and FG06 integrated with lessons; prepare the PA3 requirements, prototypes, Spec Kit artifacts, and narrated demo. At least one full-stack FG is the course milestone. |
| **Sprint 4 — PA4** | **Nov 22–Dec 5, 2026** | Architecture & Parallel Feature Delivery | Target full acceptance of FG05 including recommendations, FG07, FG09 including spaced review, and FG10 with agreed mock coverage. Develop FG08 in parallel; prepare architecture, revised use cases, demos, and test artifacts. At least two additional full-stack FGs are the course milestone. |
| **Sprint 5 — PA5** | **Dec 6–19, 2026** | Finish AI, Integrate, Test & Deliver | **Dec 6–12:** complete and integrate FG08, with all other FG scope targeted complete by Sprint 4; establish the feature-complete candidate. **Dec 13–19:** execute and refine final tests, repair defects, stabilize, demonstrate and submit. |

#### 4.2.2. Five-Week Functional Group Development Window

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

**Early-start prerequisite (Sprint 2, Week 2 — Nov 1–7):** Begin **FG06 — Story-Driven Virtual World Exploration** ahead of Sprint 3 by implementing the Featherport map, basic
location navigation, clickable/interactive objects, and a standalone browser preview against fixture lesson IDs. In parallel, start **FG02 — Administration and Learning Content
Management** *only where feasible*: agree on question/lesson/audio/zone schemas, seed sample content, prototype an importer or content API, and scaffold the admin interface without
protected operations. Both groups require a minimal agreed project structure and data contracts; other team members continue mandatory PA2 documents and Spec Kit activities. FG06
is not yet an end-to-end integrated FG until real FG04 lesson routes work; FG02 is not complete until authenticated admin operations and persistence pass review.

The early-start work does **not** add a sixth week to the five-week Sprint 3–5 implementation window. It creates a head start, allowing Sprint 3 to focus on authentication, lessons, integration, and the PA3 use-case deliverables.

Each row is one development week. The groups **on the same row can be developed in parallel** if their contracts are ready. A group may begin as a scaffold or service in an earlier week and reach full-stack acceptance in a later week; the schedule distinguishes these cases.

| Development week | Sprint / dates | Functional groups and parallel activities | Target outcome at the end of the week |
| :---: | :--- | :--- | :--- |
| **Week 1** | **Sprint 3 — Nov 8–14** | FG01/FG02/FG04 foundations and shared contracts; start FG03 onboarding and diagnostic against reviewed sample content and fixture scoring; run the FG08 provider feasibility spike. | Auth and content contracts, diagnostic rules/content draft, lesson practice skeleton and prototype map ready for integration; begin PA3 specifications and test design. |
| **Week 2** | **Sprint 3 — Nov 15–21** | Complete and integrate FG01, FG02, FG03 including diagnostic, FG04, and FG06 with real lesson routes. Freeze the R2 candidate for B2 on Nov 19 and target release on Nov 20 if gates pass. | Five FG acceptance targets including saved diagnostic results; at least one full-stack FG and required PA3 documents, Spec Kit evidence and narrated demo. |
| **Week 3** | **Sprint 4 — Nov 22–28** | Develop FG05 progress and recommendations, FG09 notebook and spaced-review scheduling; begin FG07 and FG10 against agreed contracts; develop FG08 in parallel. | B3 verifies progress, saved words and initial review scheduling; draft PA4 architecture and begin reviewing PA5 test cases. |
| **Week 4** | **Sprint 4 — Nov 29–Dec 5** | Finish FG05, FG07, FG09 and FG10 to their agreed full acceptance scope; continue FG08 implementation and FG06 regression. Freeze B4 on Dec 3 and target R3 on Dec 4 if gates pass. | All four targeted FGs reviewed and tested end to end; at least two additional full-stack FGs and PA4 architecture, revised use cases and demos. |
| **Week 5** | **Sprint 5 — Dec 6–12** | Finish FG08 and integrate its context, mistake explanations, suggestions and assessment restrictions with previously completed FGs. Fix integration defects and finalize the test suite. | B5 feature-complete candidate for all FG01–FG10, including real AI; review all acceptance evidence and outstanding defects. |

**Week 6 (Sprint 5 — Dec 13–19) is not part of the five-week development window.** It is the planned hardening, regression, user-workflow testing, final demo, and packaging period. Critical defects may still require code changes; the team should avoid new optional features after the Week 5 feature-freeze checkpoint.

**MVP and final scope:** Foundation plus the MVP capabilities of FG01–FG08 form the internal MVP baseline. Diagnostic assessment, advanced personalization, FG09, and FG10 are
post-MVP but planned for final delivery alongside the other groups, as detailed in Section 2.3.3. The final breadth of a mock exam (200 questions or a clearly labeled partial mock)
remains subject to team decision and TA clarification where needed; do not advertise an unimplemented full exam.

#### 4.2.4. Key Project Milestones

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

| Milestone | Proposed target date | Acceptance condition |
| :--- | :--- | :--- |
| **M1 — Project Foundation Established** | **Oct 24, 2026** | PA1 project scope, product direction, team agreement, and development workflow established. **Unchanged.** |
| **M2 — Requirements Baseline Established** | **Nov 7, 2026** | **Mandatory PA2 milestone unchanged:** initial Project Plan and Vision Document prepared; Spec Kit initialized. **Optional early engineering evidence:** FG06 interactive map/navigation preview; FG02 data model/sample content import if feasible. |
| **M3 — PA3 Functional Demonstration** | **Nov 20, 2026** | Team target: FG01–FG04 and FG06 accepted, including FG03 diagnostic; course milestone: at least **one** full-stack FG with PA3 documentation, Spec Kit and narrated demo. |
| **M4 — PA4 Architecture and Feature Gate** | **Dec 4, 2026** | Team target: FG05, FG07, FG09 and FG10 accepted against their agreed full scope; course milestone: at least **three** full-stack FGs cumulatively, including two additional PA4 groups, with architecture and deployment documentation matching code. |
| **M5 — Functional Freeze (FG01–FG10)** | **Dec 12, 2026** | All ten committed functional groups have demonstrable, reviewable flows; required MVP features include working Birdie AI. Outstanding defects are triaged for Week 6. |
| **M6 — Final Testing and Release Evidence** | **Dec 19, 2026** | Planned test suite executed and recorded, defects documented, final demo ready, and PA5 package assembled. |

### 4.3. Weekly Implementation and Acceptance Plan

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

Implementation tasks listed below are **planning units**, not substitutes for Jira issues. Each must be split into measurable, individually owned tasks with a separate reviewer and due date. The FG acceptance targets cover meaningful frontend UI, backend/business rules, persistent data where applicable, and basic tests.

<table>
<thead>
<tr>
<th style="text-align:left">Week</th>
<th style="text-align:left">Primary implementation targets</th>
<th style="text-align:left">Acceptance evidence / non-code work</th>
</tr>
</thead>
<tbody>
<tr>
<td style="text-align:left"><strong>PA2/W2 — Nov 1–7</strong></td>
<td style="text-align:left"><strong>FG06 (early start):</strong> implement a navigable Featherport map, clickable learning locations, interactive objects and route placeholders
with fixture data. <strong>FG02 (if feasible):</strong> define and prototype question/lesson/audio/content schemas, sample import and admin UI shell. Keep PA2 documents and Spec
Kit training as first priority.</td>
<td style="text-align:left">Browser preview of FG06 map/navigation and example interactions; optional schema/sample import evidence for FG02. <strong>Not yet full-stack FG
acceptance</strong>; early work is traceable in Jira and PRs.</td>
</tr>
<tr>
<td style="text-align:left"><strong>W1 — Nov 8–14</strong></td>
<td style="text-align:left">Foundation and FG01/FG02/FG04 contracts; start FG03 onboarding and diagnostic in parallel using reviewed sample questions and fixture scoring; run FG08
feasibility proof.</td>
<td style="text-align:left">B1 auth/content and diagnostic-contract checks; PA3 use-case drafts, mock-content scope and initial test cases.</td>
</tr>
<tr>
<td style="text-align:left"><strong>W2 — Nov 15–21</strong></td>
<td style="text-align:left">Complete FG01/FG02/FG04; integrate FG03 onboarding and diagnostic, including persistent results; connect FG06 to real lesson routes.</td>
<td style="text-align:left">B2 on Nov 19 and R2 target Nov 20; review all five FG checklists, learner/admin flows and diagnostic results; deliver PA3 requirements, Spec Kit records
and demo.</td>
</tr>
<tr>
<td style="text-align:left"><strong>W3 — Nov 22–28</strong></td>
<td style="text-align:left">Implement FG05 progress/recommendations and FG09 notebook/spaced review; start FG07 and FG10 against shared contracts; develop FG08 in parallel.</td>
<td style="text-align:left">B3 integration checks; PA4 architecture drafts and reviewed test cases covering normal and failure paths.</td>
</tr>
<tr>
<td style="text-align:left"><strong>W4 — Nov 29–Dec 5</strong></td>
<td style="text-align:left">Complete and integrate FG05, FG07, FG09 and FG10; continue FG08 development.</td>
<td style="text-align:left">B4 on Dec 3 and R3 target Dec 4; verify full agreed scopes, reward idempotency, recall scheduling, timed mock and PA4 deliverables.</td>
</tr>
<tr>
<td style="text-align:left"><strong>W5 — Dec 6–12</strong></td>
<td style="text-align:left">Finish FG08 AI-powered context help, mistake explanations, recommendations and restrictions; fix cross-FG integration defects and finalize test
design.</td>
<td style="text-align:left">B5 feature-complete candidate, full learner/admin workflows, all ten FG acceptance checklists and known-issue register.</td>
</tr>
<tr>
<td style="text-align:left"><strong>W6 — Dec 13–19</strong></td>
<td style="text-align:left">No new planned FG. Repair defects, rerun affected and full regression suites, and prepare demo/deployment recovery path.</td>
<td style="text-align:left"><strong>PA5:</strong> test plan; at least <strong>5 use cases × 10 test cases</strong> (50 total), execution logs, bug reports (including fixed bugs),
AI correctness/security checks, live demo, reflections, complete archive.</td>
</tr>
</tbody>
</table>

**Incremental scope rule.** FG06 begins in PA2 and integrates with FG04 in Sprint 3; FG02 can begin independently in PA2. Prototypes, fixture-only screens and the FG08 feasibility
spike do **not** count as completed full-stack FGs. FG03 requires both onboarding and diagnostic by the Sprint 3 acceptance target; FG05 requires basic progress and agreed
recommendations by the Sprint 4 target. All completion targets remain contingent on implementation, independent review and applicable tests.

### 4.4. Functional Dependencies and Parallel Work

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

The following dependencies explain why groups share some development weeks but should not be integrated in arbitrary order.

| Functional group | Needed before full integration | Parallel implementation guidance |
| :--- | :--- | :--- |
| **FG01 — Authentication** | Foundation user/role schema | Can progress beside FG02 content modeling and FG06 visual work. |
| **FG02 — Administration/Content** | Agreed data contracts (PA2 W2); FG01 roles for protected administration | **Start PA2 W2** with schema/content samples/import tooling where feasible; complete backend and protected UI in PA3 W1–W2 after FG01 integration. |
| **FG03 — Onboarding/Diagnostic** | FG01 for learner identity; FG02/FG04 question and scoring services for diagnostic | Start profile and diagnostic against fixtures in Sprint 3 W1; integrate real identity, content and scoring by B2. |
| **FG04 — TOEIC Lessons** | FG02 content/question/audio schemas | Use stable content contracts and fixture data until the full admin UI is ready. |
| **FG05 — Study Plan/Progress** | FG01 ownership; FG04 saved results; FG03 goals for richer recommendations | Develop progress UI and storage while FG06/FG09 teams build independent interfaces. |
| **FG06 — Virtual World** | Simple world/location schema and fixture lesson IDs for PA2 prototype; real FG04 routes for full integration | **Start PA2 W2** with map, navigation and clickable objects; connect to real FG04 lessons in **PA3 W2** and verify persistence and access before marking complete. |
| **FG07 — Quests/Trials** | FG04 lesson result, FG05 progress, FG06 zone/navigation | Develop quest rules against documented events; integrate only after source data is consistent. |
| **FG08 — Birdie AI** | FG04 question context and FG05 attempt history; FG03 for deeper personalization | Run a provider spike in W1, develop in Sprint 4, and complete full-stack integration by B5. |
| **FG09 — Vocabulary/Spaced Review** | FG01 user ownership and FG04 contextual vocabulary | Notebook work can parallel FG05/FG06; real review scheduling requires stored review events. |
| **FG10 — Tower Mock Exam** | FG02 bank/audio; FG04 response/scoring; FG05 result history where shared | Mock UI and timer can progress in parallel with FG07, but final scoring uses the same verified rules. |

```mermaid
flowchart TD
    F[Foundation: Schema and API contracts] --> A[FG01 Authentication]
    F --> C[FG02 early schema and import - PA2 W2]
    F --> W[FG06 early world prototype - PA2 W2]
    A --> O[FG03 Onboarding]
    A --> C
    C --> L[FG04 TOEIC Lessons]
    L --> D[FG03 Diagnostic]
    O --> D
    L --> P[FG05 Progress and Study Plan]
    A --> P
    L --> W
    L --> V[FG09 Vocabulary Review]
    P --> Q[FG07 Quests and Trials]
    W --> Q
    L --> Q
    C --> X[FG10 Mock Examination]
    L --> X
    P --> B[FG08 Birdie AI]
    L --> B
```

**Integration checkpoints:** Confirm user/role ownership before saving personal progress; use the same question, answer-validation and attempt contracts across lessons,
diagnostics, quests, and exams; store rewards/unlocks idempotently; verify no direct answer disclosure by Birdie during restricted assessments. When shared contracts change,
affected owners should coordinate changes in Jira and PR review instead of making incompatible updates independently.

### 4.5. Planned Builds, Testing, and Release Gates

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

PA2 requires a defined **number and timing of builds for testing**. The team proposes **seven testing checkpoints (B0–B6)**: one **early PA2 prototype preview (B0)** and six
subsequent integration/release-candidate builds, one per remaining development/testing week. B0 is a **prototype smoke build, not evidence of a completed full-stack FG**. These are
**planned dates**, not evidence of existing builds or deployments.

| Build | Target date | Planned coverage | Verification gate |
| :--- | :--- | :--- | :--- |
| **B0 — PA2 Early Prototype Preview** | **Nov 7** | **FG06** standalone navigable map, interactive objects, placeholder lesson links; **FG02** sample content schema/import where feasible. | Browser interaction smoke test, fixture navigation, optional import checks; PA2 mandatory documentation remains the release priority. |
| **B1 — Foundation Build** | **Nov 14** | Core schema/auth contracts, seed content and FG02 content API from early PA2 work; FG04 fixture-based lesson player; retained FG06 map shell. | Build/lint checks, auth smoke test, question/media import and practice-contract tests. |
| **B2 — PA3 Release Candidate** | **Nov 19** | FG01, FG02, FG03 including diagnostic, FG04, and FG06 connected to real lesson routes. | Acceptance, authorization, diagnostic scoring/persistence, login → world → lesson feedback; candidate for R2 after review. |
| **B3 — Learning Integration Build** | **Nov 28** | FG05 progress/recommendation work and FG09 notebook/review scheduling in progress; FG07/FG10 and FG08 under development. | World → lesson → attempt → profile/notebook integration tests; review state and contract checks. |
| **B4 — PA4 Release Candidate** | **Dec 3** | Complete FG05, FG07, FG09 and FG10 against agreed scope, with previously completed groups. | Recommendation, quest/reward, spaced review and timed mock end-to-end tests; candidate for R3 after review. |
| **B5 — Feature-Complete Candidate** | **Dec 12** | All ten FGs, with FG08 completed and integrated against groups accepted in earlier sprints. | End-to-end learner and admin paths, AI contextual correctness, exam answer-leak restrictions, backlog sign-off. |
| **B6 — Final Release Candidate** | **Dec 17** | Stable product with bug fixes and final test artifacts. | Complete regression, known-defect decisions, demo rehearsal, startup/deployment/rollback readiness. |

**Testing approach:** Developers add relevant unit and integration tests and manual acceptance scenarios. Begin designing and reviewing PA5 test cases and generated tests in
Sprints 3–4; finish and execute the suite on the final candidate in Sprint 5, then rerun affected cases after fixes. The suite covers at least five use cases with ten tests each
(minimum 50), including AI correctness, access control, restricted hints, and failure scenarios. Record test ID, date, actual outcome and Pass/Fail; link failures to bug reports
and retain defects already fixed, as required by PA5.

**Release process:** Task branches follow the staging-first rules in `Github_workflow_contract_override_other_docs.md`; the separate Definition of Done issue remains subject to the
Team Contract as explained in Section 3.3. Run smoke and integration tests against `staging` before an approved `staging → main` release. Keep at least one verified runnable build
or documented local fallback for the final live demonstration. Changes after Dec 12 should primarily address defects, content correctness, or required missing acceptance
criteria—not broaden scope.

#### 4.5.1. Proposed Staging-to-Main Release Schedule

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

The release milestones use version labels to communicate product maturity, from an experimental preview to the final release. These are **provisional internal targets**, subject to team confirmation in Jira and the release requirements in Section 4.5.2. R1-R4 are retained below as references to the earlier milestone names. A version label alone does not establish feature completion or release readiness.

- **v0.1.0-alpha (World preview)** - Target: **Nov 7, 2026** (R1 / PA2).
  - **Scope:** Experimental world prototype containing FG06 map/navigation and interactions, demonstrated in B0.
  - **Conditions:** Merge into `main` only if the team agrees to publish a preview. Label or hide fixture content and unfinished links. The prototype does **not** count as completed FG06; otherwise retain it as a `staging` preview.

- **v0.5.0-beta (Core learning journey)** - Target: **Nov 20, 2026** (R2 / PA3), after B2.
  - **Scope:** Core learning beta with completed FG06 and FG01, FG02, FG03 including diagnostic assessment, and FG04.
  - **Conditions:** Verify roles, content, saved learner profile and diagnostic results, and real map-to-lesson navigation with feedback. All five functional groups must meet their agreed acceptance criteria, with reviewed full-stack evidence, before they are counted as complete and the release is promoted from `staging` to `main`.

- **v0.8.0-rc (Learning and assessment)** - Target: **Dec 4, 2026** (R3 / PA4), after B4.
  - **Scope:** Release candidate adding FG05 including recommendations, FG07 quests/trials, FG09 including spaced review, and FG10 with agreed mock-exam coverage.
  - **Conditions:** Verify progress and recommendations, quest/reward rules, vocabulary review scheduling, and timed mock scoring and review. Each scheduled group must satisfy its agreed full acceptance criteria; partial implementations do not count as completed groups. Promote only after the applicable release gates pass.

- **v1.0.0 (Final release)** - Target: **Dec 17, 2026** (R4 / PA5), after B5 and B6.
  - **Scope:** Final version completing real AI assistance in FG08 and integrating all agreed FG01-FG10 capabilities.
  - **Conditions:** Verify real AI support, assessment-mode restrictions, full regression testing, PA5 test evidence and demo readiness before approving the tested release candidate for merge from `staging` into `main`.

#### 4.5.2. Release Requirements

Performed by: Nguyễn Diệp Thân | Reviewed by: Sử Trường Giang | Edited by: Nguyễn Diệp Thân

The team checks and records the following criteria for each release from `staging` to `main`:

| Criterion | Before merging | Evidence or follow-up |
| :--- | :--- | :--- |
| **Scope and readiness** | Confirm that all features and tasks in the agreed milestone satisfy their acceptance criteria and have review and testing evidence. Inspect the complete difference between `staging` and `main`, including changes outside the milestone; remove unfinished work or make it safe and verify it. | Record the approved release scope and acceptance evidence. |
| **Tested version** | Record the exact `staging` commit and deployed build. Run applicable build and configured CI checks, feature acceptance, integration and regression tests on that version. | If the candidate changes, repeat affected verification and confirm that the tested commit is the one promoted. |
| **Release blockers** | Hold the release for known failures affecting critical user flows, data integrity, authorization or exposed secrets. | Record other known defects in Jira with their impact and owner; document any accepted remaining risk in the release decision. |
| **Deployment and recovery** | Verify configuration, content and database migrations. Review database rollback or restoration separately when migrations change data. | Record the current production version, deployment procedure, backup and recovery steps. |
| **Review and decision** | Obtain approval from at least one member other than the PR author. DevOps/Quality is proposed to confirm testing; the Technical Lead or Scrum Master is proposed to coordinate the release decision, subject to team agreement. | Include the milestone, changes, tested commit/build, test evidence, known issues and recovery plan in the PR. |
| **After merge** | Verify the actual production deployment with a release-appropriate smoke test, including startup and applicable sign-in and key user flows. | If verification fails, follow the documented recovery procedure and record the incident and follow-up work. |

Neither a successful build nor a green CI status alone proves functional completeness. These requirements apply to the entire version promoted, not just the features named in the release table. Until the Team Contract's Definition of Done is formally amended, its existing `main`-merge requirement for marking tasks Done remains in effect.

### 4.6. Proposed FG Ownership, Review, and Jira Alignment

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

The following distribution is a **suggestion for Sprint Planning, not an already approved assignment**. Moving FG06/FG02 into PA2 Week 2 requires assigning their individual Jira
tasks and reviewers during PA2, without compromising mandatory PA2 deliverables. Each proposed primary reviewer differs from the lead. The current proposed leads are unevenly
distributed and do not yet demonstrate the contract's expectation that each member owns at least two functional groups; Sprint 3 concentrates FG01–FG04 under one lead. The team
must review capacity, rebalance or formally agree ownership under the contract, and assign individual tasks and independent reviewers in Jira before work begins. Split each FG into
frontend, backend, content, data, tests and documentation tasks while retaining an accountable lead.

| FG | Proposed lead | Proposed primary reviewer | Primary completion target |
| :--- | :--- | :--- | :--- |
| **FG01 — Authentication/RBAC** | Huỳnh Thanh Phúc | Sử Trường Giang | **Nov 19 — B2 full acceptance**; auth contract target Nov 14 |
| **FG02 — Administration/Content** | Huỳnh Thanh Phúc | Nguyễn Diệp Thân | **Nov 19 — B2 full acceptance**; Nov 7 prototype if feasible |
| **FG03 — Onboarding/Diagnostic** | Huỳnh Thanh Phúc | Nguyễn Diệp Thân | **Nov 19 — B2 full acceptance including diagnostic** |
| **FG04 — TOEIC Lessons** | Huỳnh Thanh Phúc | Sử Trường Giang | **Nov 19 — B2 full acceptance** |
| **FG05 — Study Plan/Progress** | Nguyễn Diệp Thân | Lê Trần Nguyên Ngọc | **Dec 3 — B4 full acceptance including recommendations** |
| **FG06 — Virtual World** | Tạ Đức Dũng | Huỳnh Thanh Phúc | **Nov 7 — prototype; Nov 19 — B2 integrated acceptance** |
| **FG07 — Quests/Trials** | Huỳnh Thanh Phúc | Tạ Đức Dũng | **Dec 3 — B4 full acceptance** |
| **FG08 — Birdie AI** | Nguyễn Diệp Thân | Huỳnh Thanh Phúc | **Dec 12 — B5**; proof in W1, development in Sprint 4 |
| **FG09 — Vocabulary/Spaced Review** | Lê Trần Nguyên Ngọc | Tạ Đức Dũng | **Dec 3 — B4 full acceptance including spaced review** |
| **FG10 — Tower Mock Examination** | Nguyễn Diệp Thân | Huỳnh Thanh Phúc | **Dec 3 — B4 full acceptance to agreed mock scope** |

The **Foundation** work package (minimal project/data contracts available before PA2 early prototypes; full schema/API/CI environment completed in PA3 W1) is proposed for
coordination by the Technical Lead and DevOps/Quality Lead, with individually assigned Jira issues and independent reviewers; it is **not an eleventh functional group**.
Documentation, content research, architecture diagrams, test cases, training, meeting reports, demo recording and packaging likewise require Jira tasks and reviewers in addition to
the FG development tasks. All owners are provisional until team approval.

**Planning control:** At Sprint Planning, replace proposed FG ownership with actual Jira assignees; confirm available effort against PA3/PA4 document requirements; record specific
task due dates before each build gate. At Scrum meetings, track completed full-stack FGs, outstanding integration dependencies, defect severity, and build readiness. If capacity
slips, prioritize the committed MVP and essential PA deliverables, escalate any proposed removal of FG09/FG10 against the PA5 scope obligation, and update the Vision/use-case scope
only through explicit team and TA-approved decisions.

### 4.7. Sprint 3 Individual Work Plan

Performed by: Nguyễn Diệp Thân | Reviewed by: Lê Trần Nguyên Ngọc | Edited by: Nguyễn Diệp Thân

*Proposed assignments for Sprint Planning; owners, reviewers and dates require team confirmation in Jira.* The two Scrum periods below organize the work around the meetings, not
two separate sprints. Each row describes an individually owned planning unit; split it into Jira issues as needed, each with one owner, a different reviewer, a due date and
evidence. FG leads in Section 4.6 remain accountable for their groups while other members own the specific contributions assigned here. Confirm capacity and rebalance at Sprint
Planning without treating the five-FG team target as the course minimum: PA3 requires at least one completed full-stack FG.

#### Scrum 1 - Foundation and first drafts (Nov 8 - 14)

**Checkpoint:** Scrum Meeting 1 around Nov 14; assess B1, blockers, shared contracts and the readiness of PA3 drafts. Dates below are proposed internal targets.

| Owner | Individual work and expected evidence | Reviewer | Target |
| :--- | :--- | :--- | :--- |
| Nguyễn Diệp Thân | Run Sprint Planning and record assignments, dependencies and risks in Jira; review PA2 feedback and draft the Project Plan revisions and its section of the shared PA3 `Changes.md`. | Lê Trần Nguyên Ngọc | Nov 13 |
| Nguyễn Diệp Thân | Run the FG08 provider feasibility spike using sample lesson context; record provider options, constraints, result and next steps without counting it as a completed FG. | Huỳnh Thanh Phúc | Nov 14 |
| Huỳnh Thanh Phúc | Coordinate Foundation and FG01-FG04 contracts; implement the FG01 identity/role foundation and draft the FG02 content, FG03 profile/diagnostic and FG04 lesson/scoring interfaces with sample data and Spec Kit artifacts. | Sử Trường Giang | Nov 14 |
| Sử Trường Giang | Set up or verify build, CI and test environment with the Technical Lead; prepare B1 smoke checks for authentication, content import and lesson contracts, recording results and defects. | Huỳnh Thanh Phúc | Nov 14 |
| Sử Trường Giang | Draft use-case specifications for authentication, onboarding and diagnostic, including basic and alternative flows; prepare initial access-control and diagnostic test scenarios. | Lê Trần Nguyên Ngọc | Nov 14 |
| Lê Trần Nguyên Ngọc | Coordinate Vision revisions from PA2 feedback, including requirements, competitors and user environments; draft its section of the shared `Changes.md` and a requirements-to-use-case coverage matrix. | Nguyễn Diệp Thân | Nov 13 |
| Lê Trần Nguyên Ngọc | Draft Mermaid use-case model and specifications for administration/content and lessons, including actors, preconditions, postconditions and alternative flows; identify remaining use cases across all Vision requirements. | Huỳnh Thanh Phúc | Nov 14 |
| Tạ Đức Dũng | Continue FG06 map and navigation from the PA2 preview; document fixture lesson IDs and the integration handoff for FG04. | Huỳnh Thanh Phúc | Nov 14 |
| Tạ Đức Dũng | Prepare UI prototypes and a screen inventory for learner, admin and alternative flows; draft specifications for world exploration and remaining assigned use cases in the coverage matrix. | Lê Trần Nguyên Ngọc | Nov 14 |

#### Scrum 2 - Integration, acceptance and PA3 submission (Nov 15-21)

**Checkpoint:** Hold Scrum Meeting 2 by Nov 17, at least three days before the Nov 20 internal milestone, to resolve blockers and confirm the B2 scope. Freeze the B2 candidate on Nov 19; target R2 on Nov 20 only if its release gates pass. Complete submission and Sprint Review by Nov 21, subject to the official deadline.

| Owner | Individual work and expected evidence | Reviewer | Target |
| :--- | :--- | :--- | :--- |
| Nguyễn Diệp Thân | Integrate PA2 feedback into the Project Plan, finalize its revision entries in the single `Changes.md`, and reconcile dates, risks and FG status with Jira. | Lê Trần Nguyên Ngọc | Nov 18 |
| Nguyễn Diệp Thân | Coordinate B2 readiness, Scrum Meeting 2 and release decision; assemble the PA3 package and demo link, verify submission evidence, and record Sprint Review and follow-up actions. | Sử Trường Giang | Nov 21 |
| Huỳnh Thanh Phúc | Lead completion and integration of FG01-FG04: protected admin/content operations, learner onboarding and persistent diagnostic results, and lesson practice with feedback; provide Spec Kit specifications, plans, tasks and reviewable PRs. | Sử Trường Giang | Nov 19 |
| Sử Trường Giang | Run B2 build and acceptance checks for authorization, content, diagnostic scoring/persistence and the login - world - lesson flow; record tested version, results and defects, and verify fixes. | Nguyễn Diệp Thân | Nov 19 |
| Sử Trường Giang | Complete and review authentication, onboarding and diagnostic use-case specifications and their alternative flows; expand initial test scenarios for normal and failure paths. | Lê Trần Nguyên Ngọc | Nov 18 |
| Lê Trần Nguyên Ngọc | Finalize the Vision and its revision entries in `Changes.md`; reconcile every Vision functional requirement with the Mermaid use-case model and ensure each modeled use case has a complete specification. | Nguyễn Diệp Thân | Nov 18 |
| Lê Trần Nguyên Ngọc | Integrate and review all use-case specifications and prototype references; check actors, relationships, basic/alternative flows and document consistency before packaging. | Sử Trường Giang | Nov 19 |
| Tạ Đức Dũng | Connect FG06 locations to real FG04 lesson routes and verify navigation, access and relevant persistence with the FG leads; supply integration evidence and fixes. | Huỳnh Thanh Phúc | Nov 19 |
| Tạ Đức Dũng | Complete prototype screenshots for every modeled use case, covering basic and alternative flows; link them to specifications and prepare the visual sequence for the narrated demo. | Lê Trần Nguyên Ngọc | Nov 19 |
| Huỳnh Thanh Phúc | Prepare and narrate the end-to-end demonstration of at least one accepted full-stack FG, showing UI, business logic and persistent data; upload the video and provide its link for the PA3 package. | Nguyễn Diệp Thân | Nov 20 |

At both checkpoints, the Scrum Master records completed work, next steps, blockers and decisions in the weekly report. If the five-FG internal target is at risk, protect the
required PA3 documents and at least one accepted full-stack FG, make remaining work visible in Jira, and agree any schedule or scope changes with the team and TA where required. A
prototype or fixture-only flow is not full-stack acceptance.
