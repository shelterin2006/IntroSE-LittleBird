<div align="center">

# LITTLE BIRD TOEIC JOURNEY

### A Story-Driven Virtual World for TOEIC Listening and Reading Preparation

**Project Proposal - CS300 / CSC13002:**
**Introduction to Software Engineering (PA1-2026)**

**Primary learning goal:** Support preparation for a TOEIC Listening & Reading target of 650
**Project status:** Proposal draft based on the team's concept documents and UI prototypes

**Team Name / Group ID:** Little bird 2.0
**Version:** 1.4 - 22 October 2026

**Instructor:**
Mr. Nguyễn Minh Huy
Mr. Mai Anh Tuấn
Mr. Hồ Tuấn Thanh

**Team Members:**
Nguyễn Diệp Thân - 24127120 - Group Leader / Scrum Master
Sử Trường Giang - 24127005 - DevOps/Tester/Quality Lead
Lê Trần Nguyên Ngọc - 24127090 - Proposal/Documentation Lead
Huỳnh Thanh Phúc - 24127105 - Technical Lead
Tạ Đức Dũng - 24127347 - Survey/UI/UX Lead

</div>

<div style="page-break-after: always;"></div>

## Table of Contents

- [LITTLE BIRD TOEIC JOURNEY](#little-bird-toeic-journey)
    - [A Story-Driven Virtual World for TOEIC Listening and Reading Preparation](#a-story-driven-virtual-world-for-toeic-listening-and-reading-preparation)
  - [Table of Contents](#table-of-contents)
  - [1. Background](#1-background)
  - [2. Objective](#2-objective)
  - [3. Significant](#3-significant)
    - [3.1. Product Value and Differentiation](#31-product-value-and-differentiation)
    - [3.2. Key Functional Groups](#32-key-functional-groups)
    - [3.3. Product UI Mockups](#33-product-ui-mockups)
      - [3.3.1. Landing Page and Story Premise](#331-landing-page-and-story-premise)
      - [3.3.2. Newcomer Creation and Learning Goals](#332-newcomer-creation-and-learning-goals)
      - [3.3.3. Initial English Placement Check](#333-initial-english-placement-check)
      - [3.3.4. World Learning Map](#334-world-learning-map)
      - [3.3.5. Story-Based Lesson and Questions](#335-story-based-lesson-and-questions)
      - [3.3.6. Quest Completion and Answer Feedback](#336-quest-completion-and-answer-feedback)
      - [3.3.7. Old Clock Tower Mock Examination](#337-old-clock-tower-mock-examination)
      - [3.3.8. Hero Profile and Learning Progress](#338-hero-profile-and-learning-progress)
      - [3.3.9. Birdie AI Learning Assistant](#339-birdie-ai-learning-assistant)
  - [4. Methodology](#4-methodology)
    - [4.1. Data Gathering and Processing](#41-data-gathering-and-processing)
    - [4.2. Development \& Implementation](#42-development--implementation)
  - [5. Evaluation](#5-evaluation)
  - [6. Plan](#6-plan)
  - [References](#references)

<div style="page-break-after: always;"></div>

## 1. Background
<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Nguyễn Diệp Thân |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Nguyễn Diệp Thân and Lê Trần Nguyên Ngọc
</p>
Preparing for **TOEIC Listening & Reading 650** can be challenging when learners do not know where to begin, which skills need attention, or how to keep a consistent study routine. Traditional exercises are useful, but a collection of questions alone may not provide a clear, motivating journey. These are the user needs Little Bird proposes to explore, rather than findings already confirmed by a user study.

**Little Bird** offers a different way to prepare: learners enter a story-driven 2D world where each location leads to purposeful English activities. Listening, Reading, vocabulary, and grammar practice become connected steps in an adventure, supported by feedback and progress tracking.

The primary audience is **Vietnamese students and early-career learners** preparing for TOEIC L&R. The browser-based application has two main user roles: **Learners**, who study and track progress, and **Administrators**, who maintain learning content and quality. It is an educational platform with gamified presentation, not a standalone entertainment game.

## 2. Objective
<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Nguyễn Diệp Thân |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Nguyễn Diệp Thân and Lê Trần Nguyên Ngọc
</p>

**Goals and objective:**
Our goal is to make TOEIC preparation feel clearer, more engaging, and more personal. Little Bird aims to support learners working toward a target of 650 through a connected experience rather than isolated exercises.
The product will help learners:
1. **Find their starting point** through an introductory assessment and their available study time.
2. **Build essential skills** through structured Listening, Reading, vocabulary, and grammar practice.
3. **Stay motivated** by learning through world's story, quests, and milestone challenges.
4. **Get helps and supports** with progress insights, review activities, and practical assistance from Birdie, the proposed AI learning companion.

The expected outcome is a usable web-based learning experience that demonstrates this complete journey for both learners and content administrators. Little Bird TOEIC Journey supports preparation; it does not promise a particular examination result. 

**Target users and operating environment:** 
Little Bird primarily targets Vietnamese university students and early-career learners preparing for the TOEIC Listening & Reading examination. The application will be delivered as a web-based platform accessible through modern browsers on Windows, macOS, Android, and iOS devices. Learners will access interactive lessons, assessments, and learning progress, while administrators will manage educational content and maintain platform quality through a dedicated management interface. The initial release will prioritize desktop browsers to ensure a consistent experience with the 2D virtual world.

## 3. Significant

### 3.1. Product Value and Differentiation

<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Nguyễn Diệp Thân |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Nguyễn Diệp Thân and Lê Trần Nguyên Ngọc
</p>

**Little Bird is not simply a game-like interface for TOEIC practice—it is a connected learning journey**. Each location in the world introduces a skill, each quest puts that skill into practice, and feedback helps learners understand what to improve next. The 2D virtual world serves as an interactive navigation and learning interface within a web application. Gameplay elements support educational activities rather than functioning as a standalone entertainment game.

The team's surveys highlight useful strengths in existing products and an opportunity to bring them together in a TOEIC-focused experience:

| Surveyed product | What the team learned | Little Bird's proposed differentiation |
| :--- | :--- | :--- |
| **PREP** [6] | Structured score-oriented preparation and AI tutoring | Connect exam-focused lessons to interactive story locations and quests. |
| **Quizlet** [7] | Accessible flashcards and varied vocabulary review | Link vocabulary review to the scenes, skills, and TOEIC activities learners have completed. |
| **Study4** [8] | Timed practice tests and detailed answer review | Guide learners through skill-building before mock tests, then use test feedback to inform their next steps. |
| **Duolingo** [9] | Motivating learning paths, short activities, and gamification | Apply a narrative world and familiar rewards to a dedicated TOEIC Listening & Reading pathway toward 650. |

**The difference is the integration:** initial assessment, purposeful world exploration, TOEIC practice, vocabulary review, and Birdie's contextual support become one continuous experience. For administrators, curated learning content and controlled AI assistance support consistency and quality.

These are **design opportunities suggested by the team's surveys**, not proven advantages over competing products. The Study4 survey covers its online mock-test experience, not its paid courses [8]. Little Bird's educational impact and user engagement will be tested during product evaluation.

### 3.2. Key Functional Groups

<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Nguyễn Diệp Thân |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Nguyễn Diệp Thân and Lê Trần Nguyên Ngọc
</p>

Little Bird brings its learning journey together through **ten functional groups**. Each group serves a learner or administrator need; optional extensions are not commitments for the first release.

*   **FG01 - Authentication and Role-Based Access.** Learners can register, log in, log out, and recover access, while authorized administrators access protected management functions. A small public preview and Google sign-in were proposed in early survey notes but are optional extensions unless explicitly prioritized.
*   **FG02 - Onboarding and Diagnostic Assessment.** New learners set a goal and available study time, create their newcomer profile, and complete a diagnostic that samples Listening, Reading, and relevant fundamentals. The results provide an initial starting stage and weak-area profile rather than an official TOEIC score.
*   **FG03 - Personalized Study Plan and Progress Tracking.** A learning plan organizes recommended activities according to diagnostic results, actual performance, and study availability. The Hero profile presents progress, part-level strengths, streaks, XP, and a next suggested activity; AI assistance may help express the recommendation in user-friendly terms.
*   **FG04 - Story-Driven Virtual World Exploration.** Learners navigate the town of Featherport and enter locations linked to clearly defined learning objectives. Interactive objects, characters, and quest markers provide context for vocabulary and exercises while unlocking conditions connect advancement to completed learning tasks.
*   **FG05 - TOEIC Listening and Reading Lessons.** The course provides skill-based lessons organized around Listening Parts 1-4 and Reading Parts 5-7. Each lesson supplies appropriate audio or text, questions, feedback, explanations, and related vocabulary/grammar so that learners practice exam-relevant comprehension.
*   **FG06 - Quests, Scene Assessments, and Zone Trials.** Each narrative chapter comprises short learning scenes and assessments; a zone trial or "boss" represents an educational checkpoint rather than combat unrelated to learning. Completion updates XP, achievements, recovered vocabulary, and zone progress, reinforcing skills already taught.
*   **FG07 - Old Clock Tower Mock Examination.** Learners can attempt timed, exam-style sessions that follow TOEIC L&R part conventions and receive a score breakdown and mistake review. The Story UI depicts a complete 200-question exam with distinct Listening and Reading stages and disabled hints; the team must confirm whether the first release supports a fully populated exam or a clearly labeled partial mock.
*   **FG08 - Vocabulary Notebook and Spaced Review.** Encountered words are saved with context, pronunciation, examples, and associations to completed scenes. Learners can review cards, indicate recall difficulty, and revisit frequently missed vocabulary, encouraging retention beyond a single successful quiz.
*   **FG09 - Birdie AI Learning Assistant.** Birdie provides contextual learning assistance by considering the learner's current question, associated TOEIC part, and available mistake history. Instead of offering generic responses, it explains relevant vocabulary, identifies possible misunderstandings, and suggests targeted practice activities. This helps learners understand why they made mistakes and focus on skills that need improvement, while answer-revealing assistance remains restricted during assessments.
*   **FG10 - Administration and Learning Content Management.** Administrators curate users, learning items, audio assets, worlds and zones, quest content, and answer keys. This workflow is necessary to fix defective questions, moderate AI-produced materials, and keep the learning journey accurate and maintainable.

### 3.3. Product UI Mockups

<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Tạ Đức Dũng |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Lê Trần Nguyên Ngọc
</p>

The following screens are **conceptual UI mockups**, included to communicate the proposed learner experience and its relationship to the functional groups above. They are not evidence of implemented functionality or validated outcomes.

#### 3.3.1. Landing Page and Story Premise

<p align="center"><img src="images/mockup/pp1.png" alt="3.3.1. Landing Page and Story Premise" width="500"></p>

*Figure 1. Landing page introducing the Featherport story, the TOEIC 650 goal, and the Listening, Reading, and mock-exam pathways. This concept illustrates FG01 and FG04.*

#### 3.3.2. Newcomer Creation and Learning Goals

<p align="center"><img src="images/mockup/pp2.png" alt="3.3.2. Newcomer Creation and Learning Goals" width="500"></p>

*Figure 2. Onboarding mockup showing avatar customization, target score, exam date, and daily study commitment (FG02).*

#### 3.3.3. Initial English Placement Check

<p align="center"><img src="images/mockup/pp3.png" alt="3.3.3. Initial English Placement Check" width="500"></p>

*Figure 3. Harbour Gate diagnostic assessment mockup with Listening/Reading sections and a timed question interface (FG02).*

#### 3.3.4. World Learning Map

<p align="center"><img src="images/mockup/pp4.png" alt="3.3.4. Featherport Learning Map" width="500"></p>

*Figure 4. Interactive map of the seven TOEIC parts, locations, unlockable zones, ongoing quests, and contextual progress information (FG03–FG04).*

#### 3.3.5. Story-Based Lesson and Questions

<p align="center"><img src="images/mockup/pp5.png" alt="3.3.5. Story-Based Lesson and Questions" width="500"></p>

*Figure 5. Office quest mockup combining an in-world scene, NPC dialogue, Listening Part 3 questions, and learning support (FG05–FG06).*

#### 3.3.6. Quest Completion and Answer Feedback

<p align="center"><img src="images/mockup/pp6.png" alt="3.3.6. Quest Completion and Answer Feedback" width="500"></p>

*Figure 6. End-of-quest feedback with answer explanations, recovered vocabulary, XP, and suggested follow-up practice (FG06 and FG08).*

#### 3.3.7. Old Clock Tower Mock Examination

<p align="center"><img src="images/mockup/pp7.png" alt="3.3.7. Old Clock Tower Mock Examination" width="500"></p>

*Figure 7. Timed TOEIC-style exam interface with listening playback, answer selection, question navigation, and no in-exam hints (FG07).*

#### 3.3.8. Hero Profile and Learning Progress

<p align="center"><img src="images/mockup/pp8.png" alt="3.3.8. Hero Profile and Learning Progress" width="500"></p>

*Figure 8. Hero dashboard with skill progress for TOEIC Parts 1–7, study activity, gamified rank, and a practice-score visualization (FG03).*

#### 3.3.9. Birdie AI Learning Assistant

<p align="center"><img src="images/mockup/pp9.png" alt="3.3.9. Birdie AI Learning Assistant" width="500"></p>

*Figure 9. Birdie tutoring interface offering contextual explanations and hints while withholding direct answers during active quests (FG09).*

## 4. Methodology

### 4.1. Data Gathering and Processing

<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Huỳnh Thanh Phúc and Tạ Đức Dũng |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Lê Trần Nguyên Ngọc
</p>

A short diagnostic, personal learning goals, and weekly study availability help identify each learner's starting point. Curated Listening, Reading, vocabulary, and grammar content is informed by curriculum research and learner feedback. As users practice, their results and review history help identify weak skills and suggest relevant next lessons. Educational materials will be checked for accuracy and appropriate usage rights, while study recommendations remain transparent guidance rather than official score predictions.

### 4.2. Development & Implementation

<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Huỳnh Thanh Phúc and Tạ Đức Dũng |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Lê Trần Nguyên Ngọc
</p>

We connect the experience into one continuous journey: **assess → explore Featherport → learn through story-based missions → receive Birdie's feedback → review progress → take on new challenges**. The 2D world gives learning context, while personalized guidance helps learners focus their effort.

We will start with one complete, testable learning path and expand through short cycles of improvement based on user feedback. This approach prioritizes **learning value, ease of use, and content quality** before additional complexity—creating a motivating experience for learners and a maintainable platform for administrators.

## 5. Evaluation
<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Nguyễn Diệp Thân |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Nguyễn Diệp Thân and Lê Trần Nguyên Ngọc
</p>

**Success means more than a working website: learners must be able to learn, understand their results, and continue with confidence**. We propose evaluating Little Bird through four customer-relevant questions:

| What we want to know | How we will check |
| :--- | :--- |
| **Can learners use it easily?** | Observe users completing onboarding, a lesson, a review, and an assessment. |
| **Does learning content make sense?** | Review question quality, explanations, and appropriate TOEIC Listening/Reading coverage. |
| **Can learners see their progress?** | Verify that attempts, weak areas, reviews, and next-step suggestions are understandable and consistent. |
| **Is Birdie helpful and trustworthy?** | Review AI explanations for accuracy and relevance; ensure exam modes do not disclose answers. |

Feedback from a small pilot and functional testing will guide improvements. Any score displayed within the platform will be labeled as an internal practice result unless independently validated against official TOEIC scoring. Pilot findings will be reported with their limits, without claims of guaranteed improvement.

## 6. Plan
<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Nguyễn Diệp Thân |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Nguyễn Diệp Thân and Lê Trần Nguyên Ngọc
</p>

**We will prove the learning experience first, then grow it**. Instead of attempting the entire virtual world at once, the team will deliver a complete example of the learner journey and expand through feedback-driven iterations.

| Stage | Focus | Visible outcome |
| :--- | :--- | :--- |
| **Discover & define** | Align learner needs, product scope, comparable-app survey, and team working rules | Agreed proposal and product direction |
| **Build the first journey** | Connect onboarding, a diagnostic, a Featherport scene, practice, and progress | One end-to-end learning experience |
| **Grow the experience** | Extend TOEIC lessons, reviews, quests, mock practice, and Birdie assistance | Broader learning pathways with integrated feedback |
| **Validate & present** | Test with learners, correct content issues, and prepare the demonstration | A reliable prototype with evidence of what works and what needs improvement |

The team will organize delivery through **Scrum sprints** and review progress regularly. **PA1 is a two-week assignment**, while later sprint timing follows the course schedule. The detailed scope—such as the number of fully implemented zones and whether the first mock exam is complete or partial—will be confirmed after feasibility review. All five members will contribute as full-stack developers, with specialist leads coordinating their respective areas.

<div style="page-break-after: always;"></div>

## References
<p style="color: #888888; font-size: 12px; font-style: italic;">
Performed by: Nguyễn Diệp Thân |
Reviewed by: Lê Trần Nguyên Ngọc |
Edited by: Nguyễn Diệp Thân and Lê Trần Nguyên Ngọc
</p>


[1] IIBC. TOEIC Listening & Reading test format. https://www.iibc-global.org/english/toeic/test/lr/about/format.html
[2] Hoa Sen University Library. Research item referenced in the team's learning-hours notes. https://thuvienso.hoasen.edu.vn/handle/123456789/15276
[3] Research PDF on TOEIC learning and assessment, cited in the team's notes. https://jaltcue.org/files/OCJSI/OCJSI_Vol_2/OCJSI_2_pp28-34_Broderick.pdf
[4] Research PDF referenced in the team's notes. https://www.cst.nihon-u.ac.jp/research/gakujutu/56/pdf/A-7.pdf
[5] JALT research paper referenced in the team's notes. https://jalt-publications.org/sites/default/files/pdf-article/jalt2025-pcp-009.pdf
[6] Project team. (2026). Survey result prepedu. Internal survey of PREP (Survey result prepedu.docx).
[7] Project team. (2026). Survey result quizlet. Internal survey of Quizlet (Survey result quizlet.docx).
[8] Project team. (2026). Survey result study4. Internal survey of Study4's online test features (Survey result study4.docx).
[9] Project team. (2026). Survey result_doulingo. Internal survey of Duolingo (Survey result_doulingo.docx).
[10] Academic article referenced in the team's notes. https://pressto.amu.edu.pl/index.php/gl/article/download/15976/15806/32340
[11] Academic article referenced in the team's notes. https://ejournal.uki.ac.id/index.php/jet/article/download/7734/3687/31484