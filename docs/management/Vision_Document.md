# Vision Document: Little Bird - English Learning Through a Virtual World
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

## 1. Introduction
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

The purpose of this document is to define the high-level scope, positioning, and foundational requirements for the "Little Bird" project, a web-based application for English
learning through a virtual world. This revised PA3 edition incorporates teaching feedback, the current Project Plan, implemented source-code evidence, and approved product rules. It provides a unified vision for the development team and
stakeholders, establishing the key features, AI integration, and non-functional constraints necessary to guide the system's architecture and design.

**References**

- Project background and scope: [Project Proposal](source/docs/analysis-and-design/Project_Proposal.pdf), [Existing App Survey](source/docs/analysis-and-design/Existing_App_Survey%20.pdf), and [Project Plan](Project_Plan_new.md). Final delivery requirements: [`PA5-2026.pdf`](PA5-2026.pdf), Section B.
- [R1] Uygun, E., & Cesur, K. (2025). [Teaching English for general purposes through a MOOC in higher education](https://doi.org/10.1007/s10639-024-12948-w). *Education and Information Technologies*, 30, 3389–3409.
- [R2] Palikot, E., Agrawal, K., Kanodia, A., et al. (2026). [Contests, gamification, and persistent engagement in educational technology](https://doi.org/10.1007/s11129-026-09311-3). *Quantitative Marketing and Economics*, 24, article 8.
- [R3] James, K. K., & Mayer, R. E. (2019). [Learning a second language by playing a game](https://doi.org/10.1002/acp.3492). *Applied Cognitive Psychology*, 33, 669–674.
- [R4] Kim, N.-Y. (2022). [AI-integrated mobile-assisted language learning: Is it an effective way of preparing for the TOEIC test in classroom environments?](https://db.koreascholar.com/Article/Detail/416360). *English Teaching*, 77(3), 79–102.
- [R5] ETS. [TOEIC Listening & Reading frequently asked questions](https://www.ets.org/toeic/about/faq/product-specific-faq/toeic-listening-reading.html). The Listening and Reading sections are each scored from 5–495, for a total of 10–990.
- [R6] ETS. [Mapping the TOEIC Tests on the CEFR](https://www.ets.org/pdfs/toeic/toeic-mapping-cefr-reference.pdf). TOEIC Listening and Reading scores are reported in five-point increments.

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
<td style="text-align:left">An authorized team member or content curator who manages accounts and learning data, and uses the FG04 authoring workflow to compose and post lessons. They need protected account controls, reliable content/media storage, manual question-to-location assignment, and clear validation feedback.</td>
<td style="text-align:left">A protected web-based management interface, with desktop browsers prioritized for the initial release.</td>
</tr>
</tbody>
</table>

### 3.3 Key Stakeholder and User Needs
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Stakeholder / user | Key needs | Planned response |
| :--- | :--- | :--- |
| **Learner** | Establish an entry level, practice Listening and Reading, receive clear feedback, and follow progress within available study time. | Onboarding, a 50-question Placement Test, TOEIC lessons, progress tracking, story-based activities, and post-submission Birdie explanations. |
| **Administrator / content curator** | Manage accounts, compose and post lessons, upload Reading/Listening resources, assign questions to locations, maintain answer keys, and prevent unauthorized changes. | Protected FG02 account/data management and the FG04 lesson-authoring workflow. |
| **Development team** | Integrate and maintain features, protect user data, and deliver a testable application with reliable content and media access. | Shared interfaces and review/testing practices; the technology stack and operational details remain subject to team decisions. |
| **Teaching team / project reviewers** | Evaluate the team's decisions, progress, working software, and supporting evidence. | Maintain the assignment documents, project records, builds, and demonstrations described in the Project Plan. |

These needs are project assumptions informed by the proposal and survey, not findings confirmed by a Little Bird user study. The product aims to support regular learning; it does not claim to prevent burnout or guarantee an examination score.

### 3.4 Alternatives and Competition
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

The team's [Existing App Survey](source/docs/analysis-and-design/Existing_App_Survey%20.pdf) compared four products with different approaches to language learning and exam preparation. The table summarizes the survey's observations and the resulting design direction; it does not claim a proven advantage over these products.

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
Little Bird is an independent, full-stack web application. The current implementation uses React/TypeScript for the web interfaces, a Go backend, and PostgreSQL for persistent data. Uploaded Reading resources and Listening audio are managed by protected system services; the database remains authoritative for ownership, metadata, content linkage, and lifecycle even if binary files use approved object storage. The system also interfaces with an external AI API for post-submission Birdie explanations.

**System context.** The diagram shows external actors and services interacting with Little Bird. It describes the proposed system boundary; the AI provider and recovery delivery mechanism have not yet been selected.

```mermaid
flowchart TB
    Learner[Learner]
    Administrator[Administrator]
    Application[Little Bird Application]
    AI[External AI Service]
    Recovery[Account Recovery Service]

    Learner --> Application
    Administrator --> Application
    Application --> AI
    AI --> Application
    Application --> Recovery
    Recovery --> Learner
```

### 4.2 Assumptions and Dependencies
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*
* **API and Cloud Quotas:** The system's AI and hosting capabilities depend on the availability and free-tier limits of selected AI models, cloud hosting, and domain budgets.
* **Content Reliability:** The quality of the platform depends on the accurate extraction and formatting of ETS (2017 - 2026) learning materials.
* **Browser Capabilities:** The virtual world features (graphics, animations, and audio) assume users are operating on updated web browsers capable of rendering interactive environments without severe latency.
* **Shared Location Catalog:** FG02 stores question-to-location references, FG04 uses them during authoring and learning, and FG06 supplies the predefined World Map Location catalog. Location authoring is not part of FG02 or FG04.
* **Progression Estimates:** Level-associated TOEIC bands are internal curriculum targets, not official scores or validated predictions.

---

## 5. Product Features
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

### 5.1 Detailed Feature Descriptions
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

Functional-group IDs follow the revised Project Plan. The original proposal used different numbering; cross-references to older artifacts should use capability names.

* **FG01 – Authentication and Role-Based Access:** Learners register, log in, log out, and recover access. Administrators use protected management functions. Server-side authorization separates learner-owned data from administrative operations.

* **FG02 – Account and Learning Data Management:** FG02 provides protected management and persistence for accounts and learning data. Administrators can inspect accounts, manage roles and lock status, and manage stored lesson/question records without editing learner scores or progress. FG02 stores lesson structures, answer keys, uploaded Reading and Listening resources, question-to-location assignments, lifecycle state, and historical records. User-facing lesson authoring and learning belong to FG04.

* **FG03 – Learner Onboarding and Placement:** A signed-in learner creates a profile, selects a study commitment and motivation, and completes or skips a 50-question Placement Test before confirming a Target TOEIC L&R Score. Correct answers produce Initial EXP using `correct × 50`, assigning Lv1–Lv6. Skip immediately produces 0 correct, 0 Initial EXP, Lv1, and New Arrival without a confirmation or separate skip state. These values are internal guidance, not official TOEIC results.

* **FG04 – Lesson Authoring and TOEIC Learning:** FG04 owns both user-facing workflows around lessons. Administrators use a temporary Posting Menu to compose lessons, upload Reading/Listening resources through FG02, manually assign each question to a predefined FG06 Location, and post validated content. Confirmed exit discards the temporary session. Learners open available lessons from the map, answer and submit questions, and view feedback only after submission.

* **FG05 – Progress Tracking:** The system records completion and learning history and presents Cumulative EXP, Journey Level, rank, and a Hero profile. The progression contains ten levels from 0 to 7,500 EXP. Content at or below the learner's Assigned Level remains reviewable but does not grant progression EXP; eligible higher-level content uses the ordinary reward rule. Advanced study-plan generation is deferred.

* **FG06 – Story-Driven Virtual World Exploration:** Learners navigate the world map and visit predefined Locations that present questions, lessons, quests, or trials. FG06 owns the Location catalog and map rendering; FG02 stores validated references and FG04 uses them.

* **FG07 – Quests, Scene Assessments, and Zone Trials:** Learners complete story-based objectives and educational checkpoints that may grant eligible rewards and unlock content. Reward updates must be idempotent.

* **FG08 – Birdie AI Learning Assistant:** Birdie provides contextual answer explanations after the related attempt is submitted. Birdie is unavailable while a Placement Test, lesson attempt, trial, or Mock Test is active. Dictionary lookup, instructions, and fixed notices use static data or ordinary system logic rather than AI calls.

* **FG09 – Vocabulary Notebook and Spaced Review:** Learners save vocabulary separately from reviewing it. Saved words retain useful context; review history may schedule later recall practice.

* **FG10 – Tower Mock Examination:** Learners take timed TOEIC-style practice, navigate questions, and review results after submission. Birdie and answer-revealing assistance are disabled during the active test. A partial mock must be labeled with its actual coverage.

Core-MVP non-goals include Fill in the Blanks, Error Identification, Matching, location authoring inside FG02/FG04, quest/NPC authoring through the lesson editor, bulk import through the Administrator UI, AI-generated questions, and advanced personalized-plan generation. They require separate approval before becoming commitments.

### 5.2 Canonical Product Terminology
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Term | Canonical meaning |
|:---|:---|
| **Target TOEIC L&R Score** | A learner-selected goal on the 10–990 TOEIC L&R scale in five-point increments [R5][R6]. It is not a guaranteed result. |
| **Placement Test** | The 50-question initial Listening/Reading assessment; `Diagnostic` may remain in internal code identifiers and `NEXUS Intake Scan` may remain as the story label. |
| **Placement Result** | Correct answers out of 50. Skip is treated as 0 correct; progression does not need a separate skipped/completed branch. |
| **Initial EXP** | Placement EXP calculated as `correct answers × 50`, from 0 to 2,500. |
| **Assigned Level** | The learner's entry level derived from Initial EXP. Placement assigns Lv1–Lv6 only. |
| **Journey Level** | The current level in the ten-level Little Bird progression. |
| **Cumulative EXP** | Total progression EXP from 0 to 7,500, including Initial EXP and later eligible rewards. |
| **Rank Title** | The story title associated with a Journey Level, from New Arrival to Edgerunner. |
| **Lesson Posting Session** | A temporary FG04 authoring workflow. Confirmed exit discards the lesson, questions, and temporary uploads; it is not resumable. |
| **Posted Lesson** | A validated lesson stored by FG02 and exposed through FG04 at the Locations assigned to its questions until Administrator removal. |
| **Removed Lesson** | Content unavailable for new attempts but retained internally when learner history references it. |
| **Reading Resource / Listening Audio** | Administrator-uploaded managed media. FG02 stores ownership, metadata, linkage, and lifecycle; the application does not rely on arbitrary Administrator-entered URLs. |
| **Single-Choice Question** | The supported question type: 3–4 ordered options and exactly one correct option. |
| **Birdie Explanation** | AI-generated contextual explanation available only after submission. |

Story labels must be paired with plain learning terms on first use, for example `Placement Test (NEXUS Intake Scan)`, `Lesson (Gig)`, and `Mock Test (NEXUS Tower)`.

### 5.3 TOEIC 650 Progression and Placement Rules
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

#### 5.3.1 Ten-Level Progression
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Level | Rank Title | Skills and Knowledge Scope | Internal Target TOEIC Band | EXP Range | EXP to Level Up |
|:---|:---|:---|:---|:---|:---|
| **Lv1** | **New Arrival** | Basic vocabulary, pronouns, verbs, and simple sentences | 100–180 | 0–199 | +200 |
| **Lv2** | **Street Kid** | Basic grammar, Q&A patterns, and Listening Part 1 | 185–250 | 200–499 | +300 |
| **Lv3** | **Mercenary** | Parts of speech, verb tenses, prepositions, and Listening Part 2 | 255–320 | 500–999 | +500 |
| **Lv4** | **Afterlife Regular** | Incomplete sentences (Part 5) and short paragraphs | 325–380 | 1,000–1,699 | +700 |
| **Lv5** | **Netrunner** | Keyword spotting, core grammar, and basic reading comprehension | 385–440 | 1,700–2,499 | +800 |
| **Lv6** | **Solo** | Listening Parts 3–4 main ideas and Reading Parts 6–7 single passages | 445–500 | 2,500–3,499 | +1,000 |
| **Lv7** | **Techie** | Detailed Listening Parts 3–4 and intermediate Parts 5–6 vocabulary | 505–540 | 3,500–4,499 | +1,000 |
| **Lv8** | **Fixer** | Time management, skimming, and scanning double passages in Part 7 | 545–580 | 4,500–5,499 | +1,000 |
| **Lv9** | **Night City Legend** | Common traps in Parts 2–3 and basic inference in Part 7 | 585–620 | 5,500–6,499 | +1,000 |
| **Lv10** | **Edgerunner** | 650+ mastery under exam pressure | 625–650+ | 6,500–7,500 | 7,500 completes progression |

The TOEIC bands are internal curriculum-planning labels, not ETS results or guarantees. This table supersedes older labels that placed Night City Legend at Lv10.

#### 5.3.2 Placement Conversion
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

`Initial EXP = Correct Answers × 50`

| Correct Answers | Initial EXP | Assigned Level | Rank | Internal Estimated TOEIC Band |
|:---|:---|:---|:---|:---|
| **0–3** | 0–150 | **Lv1** | New Arrival | 100–180 |
| **4–9** | 200–450 | **Lv2** | Street Kid | 185–250 |
| **10–19** | 500–950 | **Lv3** | Mercenary | 255–320 |
| **20–33** | 1,000–1,650 | **Lv4** | Afterlife Regular | 325–380 |
| **34–49** | 1,700–2,450 | **Lv5** | Netrunner | 385–440 |
| **50** | 2,500 | **Lv6** | Solo | 445–500+ |

Placement never assigns above Lv6. A perfect result leaves 5,000 EXP to reach the 7,500-EXP cap; lower results leave more. Selecting Skip immediately applies 0 correct, 0 Initial EXP, Lv1, and New Arrival, then continues to Target Goal selection without confirmation or a separate skip state.

### 5.4 Atomic Functional Requirements
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

#### 5.4.1 FG01 — Authentication and Role-Based Access
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

The requirements below reflect the implemented FG01 authentication boundary. Account recovery remains a committed product requirement from the Project Plan but is not yet present in the current FG01 code slice.

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG01-001** | A visitor can register with an email address, password, and display name. |
| **FR-FG01-002** | Self-registration always creates a Learner account and rejects any client-supplied privileged role or account status. |
| **FR-FG01-003** | Registration trims and lowercases the email address and atomically rejects an already registered normalized email. |
| **FR-FG01-004** | Registration accepts passwords from 12 to 128 characters and display names from 1 to 80 characters. |
| **FR-FG01-005** | Successful registration creates exactly one initial Learner profile in the same transaction; failure of either creation leaves neither record committed. |
| **FR-FG01-006** | Registration does not automatically sign the new Learner in. |
| **FR-FG01-007** | An active account can sign in with valid normalized email and password credentials. |
| **FR-FG01-008** | Invalid credentials, unknown accounts, and disabled accounts produce the same generic sign-in failure response. |
| **FR-FG01-009** | Successful sign-in creates a time-limited server-side session and returns an opaque session cookie without exposing the session token in JSON or browser storage. |
| **FR-FG01-010** | A signed-in user can restore the current verified identity and role after a page reload while the account and session remain active. |
| **FR-FG01-011** | Every protected request rejects missing, malformed, expired, or revoked sessions and rechecks that the related account is active. |
| **FR-FG01-012** | A signed-in user can log out, after which the current session is revoked and its cookie is cleared. |
| **FR-FG01-013** | Repeating logout without an active session is safe and does not restore or create access. |
| **FR-FG01-014** | Server-side authorization permits protected Administrator operations only for a verified Administrator principal. |
| **FR-FG01-015** | A Learner can access only that Learner's private profile, attempts, results, and progress unless an explicitly authorized Administrator operation applies. |
| **FR-FG01-016** | Authenticated state-changing requests are rejected when they originate from an untrusted cross-site context. |
| **FR-FG01-017** | Repeated registration and sign-in requests are rate-limited and receive a retry-later response when the configured limit is exceeded. |
| **FR-FG01-018** | Authentication forms report validation, pending, denied, throttled, and network-failure states without displaying a false success state. |
| **FR-FG01-019** | A registered user can initiate account recovery and establish a new credential through a verified, time-limited recovery flow without revealing whether an email address is registered. |

#### 5.4.2 FG02 — Account and Learning Data Management
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG02-001** | Only authenticated Administrators can access account-management and protected learning-data operations. |
| **FR-FG02-002** | An Administrator can list and search account records. |
| **FR-FG02-003** | An Administrator can view account identity, role, permission, and lock status. |
| **FR-FG02-004** | An authorized Administrator can change an account's role or permitted administrative access. |
| **FR-FG02-005** | An authorized Administrator can lock or unlock an account. |
| **FR-FG02-006** | Account management cannot directly change learner scores, Initial EXP, Assigned/Journey Level, Cumulative EXP, results, or progress history. |
| **FR-FG02-007** | The system persists lesson and Single-Choice Question records submitted through FG04. |
| **FR-FG02-008** | The system enforces content identity, ordering, options, correct-answer, explanation, Part, skill, media, and location constraints before learner availability. |
| **FR-FG02-009** | Answer keys and explanations remain restricted before related attempt submission. |
| **FR-FG02-010** | Protected interfaces provide stored content to FG04 for Administrator authoring and Learner delivery. |
| **FR-FG02-011** | Through FG04, an Administrator manually assigns every question to one predefined World Map Location. |
| **FR-FG02-012** | Missing, unknown, or unavailable question-location references are rejected. |
| **FR-FG02-013** | Posted content remains available at assigned Locations until explicit Administrator removal. |
| **FR-FG02-014** | Removed content cannot start new attempts, while records needed by existing attempts/results remain available. |
| **FR-FG02-015** | Lesson, question, and media records are physically deleted only when no retained record references them. |
| **FR-FG02-016** | Accepted uploads record uploader, media type, original filename, stored identifier, size, and upload time. |
| **FR-FG02-017** | Through FG04, an Administrator can upload a Reading resource for managed system storage. |
| **FR-FG02-018** | Reading uploads are validated against approved format and size rules before storage. |
| **FR-FG02-019** | Through FG04, an Administrator can upload Listening audio for managed system storage. |
| **FR-FG02-020** | Listening audio is validated against approved format and size rules before storage. |
| **FR-FG02-021** | FG02 removes an unposted temporary lesson and its temporary uploads after FG04 reports confirmed exit. |

#### 5.4.3 FG03 — Learner Onboarding and Placement
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG03-001** | Only a signed-in Learner can read or update that Learner's onboarding information. |
| **FR-FG03-002** | A Learner can enter a display name, optional occupation, daily study commitment, and supported motivation. |
| **FR-FG03-003** | A Learner can take a 50-question Placement Test containing Listening and Reading questions. |
| **FR-FG03-004** | Correct answers are not exposed while Placement is active. |
| **FR-FG03-005** | Valid unfinished Placement selections can be restored. |
| **FR-FG03-006** | Skip immediately assigns 0 correct, 0 Initial EXP, Lv1, and New Arrival without confirmation. |
| **FR-FG03-007** | Skip is treated as a zero Placement Result; progression has no separate skipped/completed branch. |
| **FR-FG03-008** | Authoritative answer keys determine correct answers out of 50. |
| **FR-FG03-009** | Initial EXP equals correct answers multiplied by 50. |
| **FR-FG03-010** | Placement assigns Lv1 for 0–199 EXP, Lv2 for 200–499, Lv3 for 500–999, Lv4 for 1,000–1,699, Lv5 for 1,700–2,499, and Lv6 for 2,500 EXP. |
| **FR-FG03-011** | Placement is capped at 2,500 Initial EXP and Lv6. |
| **FR-FG03-012** | Correct count, Initial EXP, Assigned Level, Rank Title, and progression-rule version are persisted. |
| **FR-FG03-013** | Content at or below Assigned Level remains reviewable without granting progression EXP. |
| **FR-FG03-014** | Eligible content above Assigned Level can grant progression EXP under the ordinary reward rule. |
| **FR-FG03-015** | A Learner can choose a Target TOEIC L&R Score from 10–990 in steps of 5. |
| **FR-FG03-016** | Assigned Level, EXP, rank, and TOEIC bands are labeled as internal guidance rather than official results. |
| **FR-FG03-017** | Journey Level thresholds run from Lv1 at 0 EXP through completion at 7,500 EXP. |

#### 5.4.4 FG04 — Lesson Authoring and Learning
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG04-A01** | The system provides an Administrator Posting Menu for composing one lesson and its questions. |
| **FR-FG04-A02** | The Posting Menu uploads Reading resources and Listening audio through FG02. |
| **FR-FG04-A03** | The Posting Menu lets the Administrator manually select a predefined Location for every question. |
| **FR-FG04-A04** | Requesting exit before posting warns that the temporary lesson, questions, and uploads will be discarded. |
| **FR-FG04-A05** | Confirming exit discards the Posting Session and provides no resumable draft. |
| **FR-FG04-A06** | Canceling exit returns to the Posting Menu with current input unchanged. |
| **FR-FG04-A07** | Posting shows success only after FG02 storage and validation succeed. |
| **FR-FG04-L01** | A Learner can open available content from its World Map Location. |
| **FR-FG04-L02** | A Learner can answer and submit lesson questions without receiving answer keys beforehand. |
| **FR-FG04-L03** | Grading feedback and permitted explanations appear only after submission. |

#### 5.4.5 FG05 — Personalized Study Plan and Progress Tracking
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG05-001** | Only a signed-in Learner can view that Learner's progress, history, recommendations, and Hero profile. |
| **FR-FG05-002** | The system records a submitted learning activity at most once for progress purposes. |
| **FR-FG05-003** | The system stores the activity identifier, completion time, result, skill or Part, and progression eligibility needed for learning history. |
| **FR-FG05-004** | A Learner can view completed activities and their recorded results in learning history. |
| **FR-FG05-005** | Eligible activities update Cumulative EXP according to the active reward rule. |
| **FR-FG05-006** | Repeating, reloading, or resubmitting the same completed activity cannot duplicate EXP or another progression reward. |
| **FR-FG05-007** | Content at or below Assigned Level remains reviewable but grants no progression EXP. |
| **FR-FG05-008** | The system derives Journey Level and rank from Cumulative EXP using the versioned progression thresholds. |
| **FR-FG05-009** | The Hero profile displays current Cumulative EXP, Journey Level, rank, and progress toward the next threshold. |
| **FR-FG05-010** | The system summarizes performance by available TOEIC skill or Part using persisted attempt results. |
| **FR-FG05-011** | The system recommends learning activities using available results, weak areas, learner goals, and study availability. |
| **FR-FG05-012** | Every recommendation identifies an available activity and presents a learner-understandable reason for the recommendation. |
| **FR-FG05-013** | When evidence is insufficient for a personalized recommendation, the system presents a valid general next activity rather than an unsupported weak-area claim. |
| **FR-FG05-014** | Any displayed streak is calculated from persisted qualifying activity dates and is not advanced more than once for the same day. |

#### 5.4.6 FG06 — Story-Driven Virtual World Exploration
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG06-001** | A signed-in Learner can open the Featherport World Map and view predefined Locations available to that Learner. |
| **FR-FG06-002** | The system renders each Location from the authoritative Location catalog with a stable identity, name, map position, and availability state. |
| **FR-FG06-003** | A Learner can navigate to an available Location through its map interaction. |
| **FR-FG06-004** | Selecting an unavailable Location shows its locked state and does not bypass its unlock condition. |
| **FR-FG06-005** | A Location can expose its linked lessons, questions, quests, scenes, or trials. |
| **FR-FG06-006** | Selecting a linked learning activity opens the actual FG04 activity identified by the stored reference. |
| **FR-FG06-007** | Missing or unavailable linked content produces an unavailable state without routing the Learner to unrelated content. |
| **FR-FG06-008** | Interactive world objects provide their configured educational or narrative interaction. |
| **FR-FG06-009** | Returning from an activity restores a valid world or Location context for the Learner. |
| **FR-FG06-010** | FG06 consumes unlock decisions from the applicable progress or quest rule and does not award EXP or independently redefine completion. |

#### 5.4.7 FG07 — Quests, Scene Assessments, and Zone Trials
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG07-001** | A signed-in Learner can view available quests and their objectives, prerequisites, and completion state. |
| **FR-FG07-002** | The system assigns or activates a quest only when its configured prerequisites are satisfied. |
| **FR-FG07-003** | A quest objective can reference a valid lesson, story scene, checkpoint, or Zone Trial. |
| **FR-FG07-004** | Completing a referenced activity updates the related quest objective from the authoritative activity result. |
| **FR-FG07-005** | The system marks a quest complete only when all required completion rules are satisfied. |
| **FR-FG07-006** | A Learner can enter an available scene assessment or Zone Trial and submit answers without receiving answer-revealing assistance during the active assessment. |
| **FR-FG07-007** | After submission, the Learner can view the checkpoint or trial result and permitted feedback. |
| **FR-FG07-008** | Eligible quest, checkpoint, and trial completion can grant the configured progress reward or Location unlock. |
| **FR-FG07-009** | A reward or unlock is applied at most once for the same qualifying completion, including after retries or reloads. |
| **FR-FG07-010** | Replaying completed content follows its configured replay policy without duplicating one-time rewards. |
| **FR-FG07-011** | Quest state, objective state, rewards, and unlocks persist for the owning Learner. |

#### 5.4.8 FG08 — Birdie AI Learning Assistant
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG08-001** | A signed-in Learner can request Birdie assistance only in a context where assistance is permitted. |
| **FR-FG08-002** | Birdie generates contextual help from the selected lesson, question, vocabulary, or submitted-attempt context. |
| **FR-FG08-003** | After submission, Birdie can generate an explanation of a Learner's mistake using the authoritative answer and permitted explanation context. |
| **FR-FG08-004** | Birdie can generate targeted practice suggestions using available attempt and progress evidence. |
| **FR-FG08-005** | Birdie's required contextual help, mistake explanation, and practice suggestion capabilities use an actual configured AI model rather than only fixed scripts, an FAQ, or rule-only responses. |
| **FR-FG08-006** | Birdie is unavailable while a Placement Test, lesson attempt, scene assessment, Zone Trial, or Mock Test is active. |
| **FR-FG08-007** | Birdie's server-side context excludes locked answer keys and other answer-revealing data whenever assistance is restricted. |
| **FR-FG08-008** | A Birdie response is shown as AI-generated guidance and does not present an internal estimate as an official TOEIC result. |
| **FR-FG08-009** | If the AI service times out, exceeds its allowed usage, or fails, the system shows a temporary unavailable state while non-AI learning and saved progress remain usable. |
| **FR-FG08-010** | A failed AI request does not create a false successful response or modify an authoritative answer, score, result, reward, or unlock. |
| **FR-FG08-011** | Dictionary lookup, fixed instructions, and system notices can operate without invoking the AI model. |

#### 5.4.9 FG09 — Vocabulary Notebook and Spaced Review
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG09-001** | Only a signed-in Learner can view or modify that Learner's Vocabulary Notebook and review history. |
| **FR-FG09-002** | A Learner can save a vocabulary item from a learning context without starting a review session. |
| **FR-FG09-003** | A saved item retains the word or phrase, meaning or note, source context, and source activity reference when available. |
| **FR-FG09-004** | Saving the same normalized vocabulary from the same context does not create uncontrolled duplicate entries. |
| **FR-FG09-005** | A Learner can list, search, view, edit, and remove saved vocabulary items. |
| **FR-FG09-006** | The system identifies vocabulary items due for review from their persisted review state. |
| **FR-FG09-007** | A Learner can start a review session containing due saved vocabulary. |
| **FR-FG09-008** | During review, the Learner can reveal the answer and record a supported recall result. |
| **FR-FG09-009** | Each recall result is appended to review history with its time and updates the item's next-review state according to the active scheduling rule. |
| **FR-FG09-010** | Repeating the same review submission cannot create duplicate review events or advance the schedule twice. |
| **FR-FG09-011** | Notebook entries remain available independently of whether the source lesson is later removed from new attempts. |

#### 5.4.10 FG10 — Tower Mock Examination
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-FG10-001** | A signed-in Learner can start an available Tower Mock Test whose actual Listening/Reading coverage and question count are stated before confirmation. |
| **FR-FG10-002** | A partial Mock Test is explicitly labeled as partial and is not represented as a complete 200-question TOEIC examination. |
| **FR-FG10-003** | Starting a Mock Test creates one timed attempt with a fixed question set and authoritative time limit. |
| **FR-FG10-004** | During an active attempt, the Learner can navigate among permitted questions and change answers before submission or time expiry. |
| **FR-FG10-005** | The system preserves valid answers and navigation state during the active Mock Test. |
| **FR-FG10-006** | The active Mock Test does not expose correct answers, explanations, Birdie assistance, or other answer-revealing hints. |
| **FR-FG10-007** | The system displays remaining time from the authoritative attempt deadline and automatically submits when that deadline is reached. |
| **FR-FG10-008** | Manual submission requests confirmation when unanswered questions remain. |
| **FR-FG10-009** | Submission is idempotent and grades the fixed attempt against authoritative answer keys. |
| **FR-FG10-010** | After submission, the Learner can view the result, Listening/Reading or covered-Part breakdown, answered/unanswered counts, and permitted mistake review. |
| **FR-FG10-011** | A Mock Test result is labeled as an internal practice result and not an official TOEIC score. |
| **FR-FG10-012** | The system persists the completed attempt and result in the owning Learner's history. |

#### 5.4.11 Cross-Cutting UI Behavior
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Atomic functional requirement |
|:---|:---|
| **FR-UI-001** | Onboarding shows the current and completed steps. |
| **FR-UI-002** | Each onboarding/test screen has one visually dominant primary action. |
| **FR-UI-003** | Forms show field errors, preserve valid input, and focus the first invalid field. |
| **FR-UI-004** | Exiting the Posting Menu warns that temporary lesson, question, and upload data will be discarded. |
| **FR-UI-005** | Active Placement uses a reduced header without hub navigation, Birdie, EXP, streak, or hearts. |
| **FR-UI-006** | Active learning/test screens prioritize prompt, audio/passage, answer controls, and progress over story decoration. |
| **FR-UI-007** | Listening questions show an audio control or an unavailable-audio state. |
| **FR-UI-008** | Answer selection/review uses visible state plus text or icon, not color alone. |
| **FR-UI-009** | Birdie provides explanations only after submission and does not assist during an active attempt. |
| **FR-UI-010** | Authoring screens show loading, empty, validation, permission, upload, network, success, and retry states without losing current input. |
| **FR-UI-011** | Each question form shows its selected Location and uploaded resource. |
| **FR-UI-012** | Placement Skip continues immediately with the zero result and no confirmation dialog. |
| **FR-UI-013** | Placement Result shows correct/50, Initial EXP, Assigned Level, Rank Title, and an internal-guidance disclaimer. |

### 5.5 Requirements Traceability Summary
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| Requirement group | Primary actor-goal Use Cases | Prototype/UI evidence expected |
|:---|:---|:---|
| FR-FG01-001–006 | Register Account | Registration form, length validation, duplicate-email, atomic profile creation, forced-Learner-role, sign-in-required, and success states. |
| FR-FG01-007–011, 017–018 | Log In; Restore Session | Login, generic denial, throttling, authenticated reload, expired/disabled session, and network-failure states. |
| FR-FG01-012–013 | Log Out | Logout, cleared-session, protected-page redirect, and safe repeated-logout states. |
| FR-FG01-014–016 | Authorize Protected Action | Guest, Learner, Administrator, cross-owner, and untrusted-origin denial states. |
| FR-FG01-019 | Recover Account Access | Recovery request, neutral acknowledgement, expired/invalid recovery proof, new-credential, and completion states. |
| FR-FG02-001–006 | Manage Accounts | Account list/detail, role/permission, lock/unlock, and forbidden progress-edit states. |
| FR-FG02-007–016 | Manage Learning Data | Protected content records, key-free learner projection, location reference, removal, and history states. |
| FR-FG02-017–020 | Upload Learning Resources | Reading upload, Listening upload, validation, progress, failure, and stored-resource states. |
| FR-FG02-021; FR-FG04-A04–A06 | Exit Lesson Posting | Exit warning, cancel-with-input-preserved, and confirmed-discard states. |
| FR-FG04-A01–A03, A07 | Compose and Post Lesson | Posting Menu, question editor, resource upload, Location selector, validation, and post-success states. |
| FR-FG04-L01–L03 | Complete Lesson; View Attempt Result | Location-to-lesson navigation, active attempt, submission, result, and review screens. |
| FR-FG03-001–002, 015 | Set Up Profile and Learning Goal | Profile, commitment/motivation, and Target Score screens. |
| FR-FG03-003–005, 008–011 | Take and Submit Placement Test | Focused 50-question test, saved-progress, submission, and conversion states. |
| FR-FG03-006–007 | Skip Placement Test | Immediate zero-result transition without a confirmation modal. |
| FR-FG03-012–017 | View Placement Result and Progress | Correct/50, Initial EXP, Assigned Level, rank, disclaimer, Hero, and progression states. |
| FR-FG05-001–014 | View Progress and Hero Profile; View Learning History; Get Study Recommendations | History, Cumulative EXP, Journey Level/rank, streak, recommendation reason, insufficient-evidence, and duplicate-reward states. |
| FR-FG06-001–010 | Explore World Map; Visit Location; Open Location Activity | Map, available/locked Locations, interactive objects, linked activity, missing-content, and return-navigation states. |
| FR-FG07-001–011 | View and Complete Quest; Take Scene Assessment or Zone Trial; Claim Reward or Unlock | Quest objectives, prerequisite denial, active checkpoint/trial, result, completion, replay, and idempotent reward/unlock states. |
| FR-FG08-001–011 | Ask Birdie for Contextual Help; Explain a Mistake; Suggest Practice | Contextual AI response, post-submission explanation, evidence-based suggestion, restricted-assessment denial, and service-unavailable states. |
| FR-FG09-001–011 | Save and Manage Vocabulary; Review Due Vocabulary | Contextual save, notebook search/edit/remove, due queue, recall result, next-review state, and duplicate-submission states. |
| FR-FG10-001–012 | Start and Complete Mock Test; Review Mock Result | Coverage disclosure, partial label, timer, question navigation, unanswered confirmation, auto/manual submission, breakdown, disclaimer, and review states. |
| FR-UI-001–013 | Cross-cutting applicable Use Cases | Basic, validation, permission, failure, unavailable, confirmation, and success states. |

Every functional requirement must map to at least one Use Case specification. Every modeled Use Case must include prototype screenshots for its basic and alternative flows as required by PA3.

### 5.6 Learner Activity Diagram
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

```mermaid
flowchart TD
    Start([Start]) --> Login[Register or log in]
    Login --> Valid{Authentication successful?}
    Valid -- No --> Retry[Show error or recover access]
    Retry --> Login
    Valid -- Yes --> Onboard{Onboarding complete?}
    Onboard -- No --> Profile[Save profile, study commitment, and motivation]
    Profile --> Choice{Take Placement Test?}
    Choice -- Skip --> Zero[Set 0 correct, 0 Initial EXP, Lv1 New Arrival]
    Choice -- Take --> Placement[Complete 50-question Placement Test]
    Placement --> SubmitPlacement[Submit and calculate correct answers]
    SubmitPlacement --> Convert[Initial EXP = correct x 50; assign Lv1-Lv6]
    Zero --> Goal[Choose Target TOEIC L&R Score]
    Convert --> Goal
    Goal --> Map[Open World Map]
    Onboard -- Yes --> Map
    Map --> Location[Select an available Location]
    Location --> Lesson[Open lesson and answer questions without Birdie]
    Lesson --> Submit[Submit attempt]
    Submit --> Feedback[Show result and permitted explanations]
    Feedback --> Help{Request Birdie explanation?}
    Help -- Yes --> AI{AI service available?}
    AI -- Yes --> Explain[Show post-submission explanation]
    AI -- No --> Unavailable[Show unavailable notice; keep static feedback]
    Explain --> Save[Save attempt and progress]
    Unavailable --> Save
    Help -- No --> Save
    Save --> Saved{Save successful?}
    Saved -- No --> SaveError[Show error and retry]
    SaveError --> Save
    Saved -- Yes --> Eligible{Content above Assigned Level?}
    Eligible -- Yes --> Reward[Apply eligible EXP/reward]
    Eligible -- No --> Review[Keep completion for review; no progression EXP]
    Reward --> Progress[Show progress]
    Review --> Progress
    Progress --> Next{Continue?}
    Next -- Yes --> Map
    Next -- No --> End([End])
```

## 6. Non-Functional Requirements
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

### 6.1 Core UI/UX, Accessibility, and Compatibility Requirements
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

| ID | Requirement | Verification |
|:---|:---|:---|
| **NFR-UX-001** | Questions, passages, options, and explanations use readable fonts with no neon effect behind learning text. | Design review at 1280 × 800. |
| **NFR-UX-002** | Normal learning text meets WCAG 2.2 AA contrast of at least 4.5:1. | Automated contrast audit plus manual review. |
| **NFR-UX-003** | Onboarding, Placement, lesson answering, and Administrator authoring are keyboard accessible with visible focus. | Keyboard-only manual test. |
| **NFR-UX-004** | Correct, incorrect, selected, locked, and disabled states do not rely on color alone. | Grayscale/design review. |
| **NFR-UX-005** | User-entered Vietnamese text uses fonts that support Vietnamese characters. | Vietnamese sample-text test. |
| **NFR-UX-006** | A failed save/upload is not shown as success and leaves current input available for retry. | Network/upload failure tests. |
| **NFR-UX-007** | The desktop flow is usable at 1280 × 800 and at 1024 px width without horizontal scrolling. | Viewport tests. |
| **NFR-UX-008** | Active Placement and Mock Test screens avoid non-essential animation, navigation, and narrative text. | Prototype and implementation review. |

### 6.2 General Quality Requirements
*Performed by: Lê Trần Nguyên Ngọc | Reviewed by: Nguyễn Diệp Thân | Edited by: Nguyễn Diệp Thân*

The numerical targets below are proposed acceptance targets, not measured results. Before performance testing, the team must record the target deployment, browser and device, network conditions, data volume, test duration, and measurement tools so results can be reproduced.

* **Performance:** Under the documented test conditions, measure initial dashboard load and standard authenticated API requests; the proposed targets are an initial load under **2
  seconds** and API responses under **500 ms**. Test **100 concurrent users** performing representative map and lesson activities, recording response-time distribution, error rate,
  and resource usage. The team must agree on the percentile, acceptable error rate, and baseline workload before treating the concurrency target as a pass/fail gate; AI response
  times are measured separately.

* **Security and privacy:** Enforce role-based authorization on the server for every protected administrator operation and test that a learner cannot perform it. Protect
  authenticated sessions, validate inputs, use parameterized database queries, and test account recovery without exposing credentials. Keep secrets out of the repository and limit
  data sent to the AI service to the context needed for the permitted post-submission request. Validate uploaded Reading/Listening files, prevent executable or path-based payloads,
  and authorize media access according to content lifecycle and attempt ownership.

* **Usability:** Use consistent navigation and visual components across the main screens. In a desktop acceptance test, a signed-in learner should be able to open an available lesson and view progress in at most **three clicks each** from the main dashboard; document the starting screen and count. Check that feedback, unavailable services, and save errors are understandable to participants.

* **Platform and compatibility:** Prioritize the initial desktop experience in current versions of Chrome, Edge, Firefox, and Safari where available. Record the operating system,
  browser version, viewport, audio playback, and outcome when testing sign-in, map navigation, lesson practice, and progress; Android and iOS browser support is an intended
  extension to validate, not an already verified release guarantee.

* **Reliability and recovery:** A failed save or upload must be reported without showing success, and retrying completion must not duplicate quest rewards. Confirmed exit from the
  Posting Menu must remove temporary content/uploads without deleting posted or referenced content. Test that lessons and static feedback remain usable when Birdie is unavailable.
  Define and test backup/restore before release; recovery-time and data-loss targets remain to be agreed.

* **Maintainability and delivery:** Keep setup and deployment instructions current and use Conventional Commits. The planned CI checks should run linting and relevant automated
  tests for pull requests to `staging`, with review and release checks before promotion from `staging` to `main`; verify actual workflow and branch-protection settings before
  claiming enforcement. Exclude credentials and `.env` files from version control and verify the configured secret-scanning controls.
