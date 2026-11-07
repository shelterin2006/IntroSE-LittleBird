# Vision Document: Little Bird - English Learning Through a Virtual World
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

## 1. Introduction
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

The purpose of this document is to define the high-level scope, positioning, and foundational requirements for the "Little Bird" project, a web-based application for English
learning through a virtual world. This initial draft serves as the core requirements artifact for the PA2 Sprint. It provides a unified vision for the development team and
stakeholders, establishing the key features, AI integration, and non-functional constraints necessary to guide the system's architecture and design.

**References**

- Project background and scope: [`Project_Proposal.md`](Project_Proposal.md), [`Existing_App_Survey .md`](Existing_App_Survey%20.md), and [`plan.md`](plan.md). Final delivery requirements: [`PA5-2026.pdf`](PA5-2026.pdf), Section B.
- [R1] Uygun, E., & Cesur, K. (2025). [Teaching English for general purposes through a MOOC in higher education](https://doi.org/10.1007/s10639-024-12948-w). *Education and Information Technologies*, 30, 3389–3409.
- [R2] Palikot, E., Agrawal, K., Kanodia, A., et al. (2026). [Contests, gamification, and persistent engagement in educational technology](https://doi.org/10.1007/s11129-026-09311-3). *Quantitative Marketing and Economics*, 24, article 8.
- [R3] James, K. K., & Mayer, R. E. (2019). [Learning a second language by playing a game](https://doi.org/10.1002/acp.3492). *Applied Cognitive Psychology*, 33, 669–674.
- [R4] Kim, N.-Y. (2022). [AI-integrated mobile-assisted language learning: Is it an effective way of preparing for the TOEIC test in classroom environments?](https://db.koreascholar.com/Article/Detail/416360). *English Teaching*, 77(3), 79–102.

---

## 2. Positioning
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

### 2.1 Problem Statement
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Field | Description |
| :--- | :--- |
| **The problem of** | Low motivation, repetitive engagement, and lack of personalized feedback in traditional TOEIC test preparation. |
| **Affects** | Students and working professionals. |
| **The impact of which is** | Learners may struggle to sustain practice, identify what to study next, and progress toward their target TOEIC Listening & Reading score of 650. |
| **A successful solution would be** | A gamified web platform that integrates official TOEIC preparation materials into an interactive virtual world, augmented by an AI assistant for personalized tutoring. |

**Research context and limitations.** In one general-English MOOC, approximately 10% of initial participants completed both the course and its achievement tests [R1]. This
describes that particular free, non-credit course, not a dropout rate for TOEIC preparation or Little Bird. In a randomized trial of an English-learning app in India, a reading
contest with rankings and prizes increased the share of active users from 6.5% in the control group to 9.6% in the treatment group 12 weeks after the incentives ended [R2]. A
separate seven-session language-learning experiment found greater willingness to continue with a game-like app but no significant difference in achievement posttests [R3]. These
studies do not establish that Little Bird's world or quests will increase retention or daily logins; those outcomes require evaluation with its own users.

In a semester-long TOEIC preparation study, all three groups improved on Listening and Reading tests, including technology-assisted and teacher-led groups [R4]. Participants were not clearly randomly assigned, and the result does not establish that Little Bird causes a particular score increase or that users will reach 650. Little Bird's score target is therefore a learner goal, not a guaranteed outcome.

### 2.2 Product Position Statement
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Field | Description |
| :--- | :--- |
| **For** | Students and working professionals. |
| **Who** | Need to systematically improve their reading and listening skills to achieve a TOEIC LR 650 score. |
| **The Little Bird** | Is an educational web application. |
| **That** | Combines structured TOEIC learning workflows with a 2D interactive virtual world and contextual AI assistance. |
| **Unlike** | The alternatives surveyed by the team, including PREP, Study4, Quizlet, and Duolingo. |
| **Our product** | Focuses strictly on TOEIC preparation using ETS data sources (2017 - 2026) while integrating a gamified quest system and AI mistake explanations directly into the virtual environment. |

---

## 3. Stakeholder and User Descriptions
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

### 3.1 Stakeholder Summary
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Stakeholder | Interest and responsibility |
| :--- | :--- |
| **Learners** | Use the application to practice TOEIC Listening and Reading, understand feedback, and follow their progress toward a personal goal. |
| **Administrators / content curators** | Manage learning content and users, review questions and answer keys, and maintain content quality. |
| **Development team** | Design, implement, test, document, and deploy the application; maintain its usability, reliability, and security. |
| **Teaching team / project reviewers** | Review the project's assignment deliverables, provide feedback, and assess the demonstrated product. |

### 3.2 User Summary & User Environment
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

<table>
<thead>
<tr>
<th style="text-align:left">User role</th>
<th style="text-align:left">Characteristics and goals</th>
<th style="text-align:left">Environment</th>
</tr>
</thead>
<tbody>
<tr>
<td style="text-align:left"><strong>Learner</strong></td>
<td style="text-align:left">Primarily Vietnamese university students and early-career learners preparing for TOEIC Listening &amp; Reading, often with a target score of 650 and
varying starting levels or study availability. They use lessons, activities, feedback, and progress information to guide practice.</td>
<td style="text-align:left">A web browser with audio playback and an internet connection. The initial release prioritizes desktop browsers; access through modern browsers on
Windows, macOS, Android, and iOS is intended but device and browser support still requires validation.</td>
</tr>
<tr>
<td style="text-align:left"><strong>Administrator</strong></td>
<td style="text-align:left">An authorized team member or content curator who creates and maintains questions, answer keys, audio, lessons, zones, and quests. They need a clear
interface for reviewing and correcting learning materials.</td>
<td style="text-align:left">A protected web-based management interface, with desktop browsers prioritized for the initial release.</td>
</tr>
</tbody>
</table>

### 3.3 Key Stakeholder and User Needs
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Stakeholder / user | Key needs | Planned response |
| :--- | :--- | :--- |
| **Learner** | Understand where to begin, practice Listening and Reading, receive clear feedback, and follow progress within available study time. | Onboarding, TOEIC lessons, progress tracking, story-based activities, and contextual Birdie assistance. Diagnostic assessment, advanced personalization, vocabulary review, and mock exams are post-MVP capabilities described in Section 5. |
| **Administrator / content curator** | Add and correct learning materials, maintain answer keys and audio, and prevent unauthorized content changes. | Protected content-management functions and role-based access. |
| **Development team** | Integrate and maintain features, protect user data, and deliver a testable application with reliable content and media access. | Shared interfaces and review/testing practices; the technology stack and operational details remain subject to team decisions. |
| **Teaching team / project reviewers** | Evaluate the team's decisions, progress, working software, and supporting evidence. | Maintain the assignment documents, project records, builds, and demonstrations described in the Project Plan. |

These needs are project assumptions informed by the proposal and survey, not findings confirmed by a Little Bird user study. The product aims to support regular learning; it does not claim to prevent burnout or guarantee an examination score.

### 3.4 Alternatives and Competition
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

The team's [Existing App Survey](Existing_App_Survey%20.md) compared four products with different approaches to language learning and exam preparation. The table summarizes the survey's observations and the resulting design direction; it does not claim a proven advantage over these products.

| Surveyed alternative | Strength identified in the survey | Proposed direction for Little Bird |
| :--- | :--- | :--- |
| **PREP** | Score-oriented preparation, a learning roadmap, and AI-supported help. | Connect TOEIC lessons and feedback to story locations and quests. |
| **Study4** | TOEIC-style practice tests and answer review. | Connect skill-building activities to later timed practice and review. |
| **Quizlet** | Flashcards and vocabulary review. | Link saved vocabulary and review to the learner's activities and story context. |
| **Duolingo** | Short language-learning activities, a structured path, and gamification. | Apply a story-driven world and quests to TOEIC Listening and Reading preparation. |

Little Bird proposes to bring these ideas together in one learning journey with progress information and contextual assistance. Whether this combination improves engagement or learning outcomes remains to be evaluated. The survey is a record of the team's observations at the time of research; product features and pricing may change.

---

## 4. Product Overview
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

### 4.1 Product Perspective
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*
Little Bird is an independent, full-stack web application. It utilizes a React/TypeScript frontend to render the virtual world and UI, supported by a backend (Node.js/Golang/Python) and a PostgreSQL database. The system interfaces with an external AI API (for the Birdie Assistant) and leverages Firebase or custom servers for media and audio storage.

**System context.** The diagram shows external actors and services interacting with Little Bird. It describes the proposed system boundary; the AI provider and recovery delivery mechanism have not yet been selected.

```mermaid
flowchart LR
    L[Learner] -->|Goals, answers, and help requests| S[Little Bird web application]
    S -->|Lessons, feedback, and progress| L
    A[Administrator] -->|Manage users and learning content| S
    S -->|Management results and content status| A
    S -->|Permitted learning context and help request| AI[External AI service]
    AI -->|Generated learning assistance| S
    S -.->|Recovery message request, if external delivery is selected| R[Account recovery delivery service]
    R -.->|Recovery message| L
```

### 4.2 Assumptions and Dependencies
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*
* **API and Cloud Quotas:** The system's AI and hosting capabilities depend on the availability and free-tier limits of selected AI models, cloud hosting, and domain budgets.
* **Content Reliability:** The quality of the platform depends on the accurate extraction and formatting of ETS (2017 - 2026) learning materials.
* **Browser Capabilities:** The virtual world features (graphics, animations, and audio) assume users are operating on updated web browsers capable of rendering interactive environments without severe latency.

---

## 5. Product Features
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

### 5.1 Detailed Feature Descriptions
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

Functional-group IDs in this document follow Section 2.2 of `plan.md`. The original `Project_Proposal.md` uses a different numbering scheme, so cross-references to it should use the functional-group names.

The groups are ordered by the implementation priorities in the plan. **MVP** is an internal milestone covering Foundation and the MVP capabilities of FG01–FG08, including real
AI-powered Birdie assistance. **Planned final delivery** covers all ten groups, including the post-MVP diagnostic, advanced personalization, vocabulary review, and mock
examination: PA5 Section B requires all defined functional groups to be fully implemented. Post-MVP describes when work is prioritized, not an exemption from final delivery.

Extra world zones, Google sign-in, a public preview, additional content beyond the agreed baseline, and a full 200-question mock are uncommitted extensions. FG10 itself is planned
for final delivery, but its question count and full or partial format require a team decision and TA clarification where needed. The plan's Section 2.3.3 records representative
final-delivery behaviors, content decisions, and build targets; detailed scope and acceptance criteria remain to be agreed.

* **FG01 – Authentication and Role-Based Access:** Learners can register, log in, log out, and recover access to their accounts, while administrators access protected management functions. Authentication and role-based access are needed to protect personal progress and restrict administrative operations. Learners and administrators benefit from access appropriate to their roles.

* **FG02 – Administration and Learning Content Management:** Administrators manage users, questions, answer keys, audio, lessons, zones, and quest materials through protected
  operations. A maintained content foundation is needed to supply learning activities and correct inaccurate or defective materials. Administrators benefit from a structured way to
  curate content, and learners benefit from reviewed learning materials.

* **FG03 – Onboarding and Diagnostic Assessment:** New learners set their learning goal and available study time and create a learner profile. A later diagnostic samples Listening,
  Reading, and relevant fundamentals to suggest a starting stage and identify weak areas; its result is not an official TOEIC score. Onboarding is part of the MVP, while the
  diagnostic is post-MVP; together they help learners understand where to begin.

* **FG04 – TOEIC Listening and Reading Lessons:** Learners complete lessons and questions organized around Listening Parts 1–4 and Reading Parts 5–7, with appropriate audio or text, answer checks, feedback, and explanations. These activities provide the exam-focused practice at the center of the learning journey. Learners benefit from practicing relevant skills and understanding their mistakes.

* **FG05 – Personalized Study Plan and Progress Tracking:** The application records lesson completion and learning history and presents basic progress, XP, and a Hero profile.
  Broader study-plan recommendations and weak-area insights can use goals, diagnostic results, and performance to suggest what to study next. Basic progress is required for the
  MVP; advanced personalization is post-MVP and helps learners make informed study choices.

* **FG06 – Story-Driven Virtual World Exploration:** Learners navigate the Featherport map, visit learning locations, and interact with objects or characters that lead to activities. The world connects lessons to a story and gives learners a visible route through the material. Map navigation and interactions are required for the MVP, while additional zones can be added later.

* **FG07 – Quests, Scene Assessments, and Zone Trials:** Learners complete story-based quests and educational checkpoints that track progress, grant rewards, and unlock locations. These activities connect short-term goals to the skills practiced in lessons. Learners benefit from feedback and a visible sense of progression through the learning journey.

* **FG08 – Birdie AI Learning Assistant:** Birdie provides AI-powered contextual assistance, explains mistakes, and suggests targeted practice using available lesson and progress context. The assistant helps learners understand difficulties and choose relevant follow-up activities. Answer-revealing assistance is restricted during assessments, and real AI-powered support is required for the MVP.

* **FG09 – Vocabulary Notebook and Spaced Review:** Learners save vocabulary encountered in context and revisit it through recall-based review. Words can retain supporting context such as examples or pronunciation, while review history helps schedule further practice. This post-MVP group helps learners reinforce vocabulary beyond a single lesson.

* **FG10 – Tower Mock Examination:** Learners take timed TOEIC-style practice sessions, navigate questions, and review results and mistakes after completion. In-exam hints are
  disabled so that the session can serve as an assessment rather than assisted practice. This post-MVP group helps learners prepare under exam-like conditions; the final scope of a
  full or clearly labeled partial mock remains to be decided.
### 5.2 Learner Activity Diagram
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*
This workflow shows an ordinary lesson in the MVP. Birdie is optional for a particular attempt, and rewards depend on the relevant completion rules. Diagnostic assessment and mock exams are separate post-MVP workflows; restricted assessment modes do not permit answer-revealing help.

```mermaid
flowchart TD
    Start([Start]) --> Login[Register or log in]
    Login --> Valid{Authentication successful?}
    Valid -- No --> Retry[Show error or start account recovery]
    Retry --> Login
    Valid -- Yes --> Profile{Onboarding complete?}
    Profile -- No --> Setup[Set goal and study time; save profile]
    Setup --> Map[Open world map]
    Profile -- Yes --> Map
    Map --> Select[Select an available location or quest]
    Select --> Lesson[Open lesson and answer questions]
    Lesson --> Feedback[Check answers and show feedback]
    Feedback --> Help{Learner requests Birdie?}
    Help -- Yes --> Available{AI service available?}
    Available -- Yes --> Explain[Show contextual assistance]
    Available -- No --> Unavailable[Show service-unavailable notice]
    Explain --> Save[Save attempt and progress]
    Unavailable --> Save
    Help -- No --> Save
    Save --> Saved{Save successful?}
    Saved -- No --> SaveError[Show save error and offer retry]
    SaveError --> Save
    Saved -- Yes --> Complete{Quest completion conditions met?}
    Complete -- Yes --> Reward[Update quest and eligible rewards]
    Complete -- No --> Progress[Show saved progress]
    Reward --> Progress
    Progress --> Next{Continue learning?}
    Next -- Yes --> Map
    Next -- No --> End([End])
```

## 6. Non-Functional Requirements
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

The numerical targets below are proposed acceptance targets, not measured results. Before performance testing, the team must record the target deployment, browser and device, network conditions, data volume, test duration, and measurement tools so results can be reproduced.

* **Performance:** Under the documented test conditions, measure initial dashboard load and standard authenticated API requests; the proposed targets are an initial load under **2
  seconds** and API responses under **500 ms**. Test **100 concurrent users** performing representative map and lesson activities, recording response-time distribution, error rate,
  and resource usage. The team must agree on the percentile, acceptable error rate, and baseline workload before treating the concurrency target as a pass/fail gate; AI response
  times are measured separately.

* **Security and privacy:** Enforce role-based authorization on the server for every protected administrator operation and test that a learner cannot perform it. Protect
  authenticated sessions, validate inputs, use parameterized database queries, and test account recovery without exposing credentials. Keep secrets out of the repository and limit
  data sent to the AI service to the context needed for the permitted request.

* **Usability:** Use consistent navigation and visual components across the main screens. In a desktop acceptance test, a signed-in learner should be able to open an available lesson and view progress in at most **three clicks each** from the main dashboard; document the starting screen and count. Check that feedback, unavailable services, and save errors are understandable to participants.

* **Platform and compatibility:** Prioritize the initial desktop experience in current versions of Chrome, Edge, Firefox, and Safari where available. Record the operating system,
  browser version, viewport, audio playback, and outcome when testing sign-in, map navigation, lesson practice, and progress; Android and iOS browser support is an intended
  extension to validate, not an already verified release guarantee.

* **Reliability and recovery:** A failed save must be reported without showing the attempt as saved, and retrying completion must not duplicate quest rewards. Test that lessons remain usable when Birdie is unavailable where no AI response is required. Define and test a backup and restore procedure before release; the recovery time and data-loss targets remain to be agreed.

* **Maintainability and delivery:** Keep setup and deployment instructions current and use Conventional Commits. The planned CI checks should run linting and relevant automated
  tests for pull requests to `staging`, with review and release checks before promotion from `staging` to `main`; verify actual workflow and branch-protection settings before
  claiming enforcement. Exclude credentials and `.env` files from version control and verify the configured secret-scanning controls.
