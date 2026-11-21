# Vision Document – UI/UX Input (Sections 3.1–3.3)

> **Project:** Little Bird – Virtual World English Learning Platform
> **Version:** 0.1 (input for the Vision Document owner) · **Date:** 2026-10-27 · **Sprint:** 2
> **Related:** [UI Design](../analysis-and-design/ui-design/ui-design.md) · [Story and World](../analysis-and-design/story/story-and-world.md) · [Frontend Tech Stack](../analysis-and-design/decisions/frontend-tech-stack.md) · PA1 survey report (`final-survey-tong-hop`)

This file holds the UI/UX parts of the Vision Document agreed in Sprint 2 – Scrum Meeting 1, item 3. The Documentation lead (Ngọc) merges them into the Vision Document. Security NFRs are written by the Technical lead (Phúc) and are not repeated here.

---

## 1. Stakeholder and User Descriptions

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 1.1 Market demographics (from the PA1 survey)

- Target: Vietnamese learners who need **TOEIC Listening & Reading 650** (CEFR B1, range 550–784) for graduation or a job.
- Typical starting point: 350–550. Raising the score by 100 points takes about **200–300 study hours** at ~500, so learners must keep studying for months.
- Gap in existing apps: Duolingo motivates but does not teach TOEIC; Quizlet has vocabulary but no path; Study4 is a test library; PREP has a path but learning is passive (video) and many features are paid. **No app combines a score-based TOEIC path with game-like motivation strong enough to last 200–900 hours.**

### 1.2 Stakeholder summary

| Stakeholder | Description | Responsibilities / interest in the project |
| :--- | :--- | :--- |
| Learners | Students and working people preparing for TOEIC L&R | Use the product; give feedback in usability tests |
| Content reviewers / admins | Team members (later: teachers) who manage lessons and questions | Create, review and publish TOEIC-format questions (FG10) |
| Development team | 5 members (roles in the Team Contract) | Build, test and deploy the product within 5 sprints |
| Course instructor | Introduction to SE lecturer | Grades deliverables; requires the Scrum process and documents |
| TOEIC test owner (ETS) | Owner of the official test format and materials | Defines the format we follow; official materials are copyrighted and are **not** copied into the product |
| Advertisers (optional, future) | Companies that could sponsor or advertise | Revenue option; out of scope for the course |
| Payment providers (optional, future) | Banks, e-wallets | Needed only if paid plans are added; out of scope for the course |

### 1.3 User summary

| User | Description | Needs from the product | Represented by |
| :--- | :--- | :--- | :--- |
| **Student learner** | University student, 18–23, score ~350–550, needs 650 to graduate; ~10 study hours/week; studies on a laptop | A clear path from current score to 650 with a date; practice by TOEIC part; motivation to study every day | Team members (all are students) |
| **Working learner** | Young employee, 22–30, needs TOEIC for a job or promotion; ~7 study hours/week in short sessions | Sessions of 5 minutes or less; resume where they stopped; focus on weak parts | Survey personas |
| **Admin / content reviewer** | Team member managing content | Add and edit lessons and questions; review AI-generated dialogue before learners see it | Phúc, Ngọc |

### 1.4 User environment

- **Device:** desktop or laptop web browser first (1280 × 800 design frame). Mobile layout is an open question (Section 4).
- **Session length:** 5–30 minutes; many sessions per week; studying alone, often at night or between work.
- **Audio:** listening practice needs headphones or speakers; the app must work without sound for reading practice.
- **Network:** home Wi-Fi or mobile hotspot; audio files must start playing quickly on a normal connection.
- **Language:** UI in English (immersion); explanations may contain Vietnamese.

### 1.5 Key user needs

| Need | Priority | Today's solution (survey) | Little Bird's answer |
| :--- | :--- | :--- | :--- |
| Know the current level and the path to 650 | High | PREP placement test + score-based course | NEXUS intake scan at the City Gate (placement), estimated score shown as the "NEXUS rating" |
| Practise each TOEIC part with feedback | High | Study4 / PREP practice and explanations | One training sector per level, each part practised in gigs; explanation and transcript after each answer |
| Stay motivated for months | High | Duolingo streaks and quests (not TOEIC) | Story, gigs, XP and 10 levels (7,500 XP), neon sign streak, sectors unlocked by level |
| Learn vocabulary that appears in TOEIC | Medium | Quizlet flashcards (unreviewed content) | Saved words in the memory chip, spaced review against data decay |
| Get help without waiting for a teacher | Medium | PREP Teacher Bee (limited per hour) | Birdie AI tutor: clues first, hourly limit shown |
| Practise under real test conditions | Medium | Study4 timed tests | NEXUS Tower mock test without hints |

---

## 2. Product Features

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 2.1 Feature list

**Core** = Must in the build order (needed for the first full learning loop). **Secondary** = Should. **Optional** = Could (only if time allows).

| ID | Feature | Purpose | Beneficiary | Screen (UI Design §7) | Type |
| :--- | :--- | :--- | :--- | :--- | :--- |
| FG01 | Authentication: register, log in, log out, roles | Keep each learner's progress private and separate admins from learners | Learner, admin | 01 Landing, Auth | Core |
| FG02a | Onboarding: target score, exam date, study time, avatar | Personalise the path from the first minute | Learner | 02 Onboarding | Core |
| FG02b | Diagnostic (placement) test | Estimate the starting score and weak parts | Learner | 03 Placement | Secondary |
| FG03a | Progress tracking: lesson completion, XP, history, Hero sheet | Show progress toward 650 in numbers the learner understands | Learner | 09 Hero sheet | Core |
| FG03b | Personalised study plan (rule-based) | Turn the target date and weak parts into a daily plan | Learner | Map quest panel | Secondary |
| FG04 | Virtual world: Night City map, sector navigation, interactive objects | Make TOEIC practice a place to explore instead of a list | Learner | 04 World map, 05 Sector | Core |
| FG05 | TOEIC lessons: lesson player, Listening/Reading questions, answer check, feedback | The actual practice of Parts 1–7 | Learner | 06 Scene, 07 Quest complete | Core |
| FG06 | Quest system: assignment, completion, rewards, zone unlock | Give a clear next step and a reason to return daily | Learner | 05 Zone, 07 Result, map quest panel | Core |
| FG07 | Mock examination: timed test, score breakdown, mistake review | Rehearse the real test and measure readiness | Learner | 08 NEXUS Tower | Secondary |
| FG08 | Vocabulary notebook: save, list, basic review | Keep TOEIC words met in scenes | Learner | 10 Memory Chip | Secondary |
| FG09 | Birdie AI assistant: contextual help, mistake explanation, practice suggestions | Help without giving answers away; explain mistakes | Learner | 11 Birdie, hints in 06 | Core |
| FG10a | Content foundation: question bank, lesson model, media storage, import | Store reviewed TOEIC-format content | Admin (enables all learning features) | – (no learner screen) | Core |
| FG10b | Admin management: users, lesson CRUD, questions, publishing | Let reviewers manage content without developers | Admin | **Not designed yet** | Secondary |
| – | Advanced: full 200-question mock, spaced repetition, advanced gamification, Google sign-in | Depth and convenience after the core works | Learner | 08, 10 (extensions) | Optional |

### 2.2 Gaps between features and the current UI design

1. **FG10b Admin** has no screens; the Sprint 1 design assumed "Learner only". Admin screens are needed before FG10b is built (UI/UX task for Sprint 3).
2. **Daily energy (hearts)** appears on the HUD in the design, but the PA1 survey recommends **avoiding Duolingo-style energy limits** that block learning. Proposal: keep hearts as a non-blocking "focus" indicator or remove them; never stop a learner from practising. Needs a group decision.
3. FG02b (placement test) is Secondary in the build order but is the first screen after onboarding in the design. Until it is built, onboarding asks for the learner's current score instead.

### 2.3 Key user workflows

#### Workflow 1 – First visit: from sign-up to the first quest

```mermaid
flowchart TD
    A[Landing page] --> B{Has an account?}
    B -- No --> C[Sign up]
    B -- Yes --> D[Log in]
    C --> E[Onboarding: avatar, target score, exam date, daily study time]
    E --> F{Placement test available?}
    F -- Yes --> G[NEXUS intake scan at the City Gate]
    F -- No --> H[Enter current score manually]
    G --> I[Estimated score and weak parts]
    H --> I
    I --> J[Study plan: hours needed and daily goal]
    J --> K[World map with unlocked zones]
    K --> L[First quest highlighted]
    D --> M{Onboarding finished?}
    M -- No --> E
    M -- Yes --> K
```

#### Workflow 2 – Daily learning loop: one scene

```mermaid
flowchart TD
    A[World map] --> B[Choose zone or current quest]
    B --> C[Zone page: scene timeline]
    C --> D[Scene: NPC dialogue and TOEIC question]
    D --> E{Need help?}
    E -- Yes --> F{Birdie quota left?}
    F -- Yes --> G[Birdie gives a clue, not the answer]
    F -- No --> H[Birdie recharging: shows time until refill]
    G --> I[Learner locks an answer]
    H --> I
    E -- No --> I
    I --> J{Correct?}
    J -- Yes --> K[Mark correct, unlock transcript]
    J -- No --> L[Mark wrong, explanation, save mistake]
    K --> M{More questions in scene?}
    L --> M
    M -- Yes --> D
    M -- No --> N[Quest complete: stars, XP, lost words]
    N --> O{Zone goal reached?}
    O -- Yes --> P[Next zone unlocked on map]
    O -- No --> Q[Next scene suggested]
    P --> A
    Q --> C
```

---

## 3. Non-Functional Requirements – Usability, Accessibility, Compatibility, Performance (UX)

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Every requirement has a measurable target and a way to check it. Values marked *(proposal)* need group agreement.

### 3.1 Usability

| ID | Requirement | Target | How to verify |
| :--- | :--- | :--- | :--- |
| NFR-U01 | A new learner can start learning without help | ≥ 4 of 5 test users finish sign-up → onboarding → first scene with no help, in ≤ 10 min | Moderated usability test with 5 users |
| NFR-U02 | Short sessions fit a working learner's schedule | One scene can be finished in ≤ 5 min | Timed test runs on 3 scenes per zone |
| NFR-U03 | The learner always knows the next step | Every hub screen has exactly one primary (gold) button leading to the current quest | Design review checklist on each screen |
| NFR-U04 | Reach any learning area quickly | From the map: any unlocked scene in ≤ 2 clicks; any hub page in 1 click | Click-path check on the prototype and the app |
| NFR-U05 | No lost progress | Leaving a scene or test always asks for confirmation; progress of answered questions is saved | Manual test + E2E test |
| NFR-U06 | Feedback after every answer | Correct/wrong mark and explanation shown ≤ 1 s after locking an answer | E2E test with timing |
| NFR-U07 | Learning numbers stay visible behind story names | Part number, accuracy, estimated score and days to exam visible on Hero sheet and results | Design review |
| NFR-U08 | Satisfaction | System Usability Scale (SUS) score ≥ 70 *(proposal)* | SUS questionnaire after the usability test |

### 3.2 Accessibility

| ID | Requirement | Target | How to verify |
| :--- | :--- | :--- | :--- |
| NFR-A01 | Readable text | Text contrast ≥ 4.5 : 1 (WCAG 2.2 AA); questions and answers ≥ 24 px | Contrast checker on design tokens; Lighthouse accessibility audit ≥ 90 |
| NFR-A02 | Keyboard use | Every action reachable by keyboard (keys in Design System §4.4); visible focus | Manual keyboard-only run of Workflow 2 |
| NFR-A03 | Colour is not the only signal | Correct/wrong, Listening/Reading and locked states also use a mark, label or icon | Design review in grayscale (wireframe mode) |
| NFR-A04 | Vietnamese text renders correctly | Any user-entered or Vietnamese text uses a font with the Vietnamese subset (Nunito, VT323) | Test page with "ă â đ ê ô ơ ư ế ộ ữ" in names and explanations |
| NFR-A05 | Audio alternatives | Transcript available after each answered listening question (not during the mock test) | Manual test |

### 3.3 Compatibility

| ID | Requirement | Target | How to verify |
| :--- | :--- | :--- | :--- |
| NFR-C01 | Browsers | Latest two versions of Chrome, Edge, Firefox, Safari (desktop) | Playwright runs on Chromium, Firefox, WebKit |
| NFR-C02 | Screen sizes | Designed at 1280 × 800; usable down to 1024 px wide with no horizontal scroll | Manual check at 1024, 1280, 1920 px |
| NFR-C03 | Mobile | *Open question:* required in this course or a later sprint? | – |

### 3.4 Performance as seen by the user

| ID | Requirement | Target | How to verify |
| :--- | :--- | :--- | :--- |
| NFR-P01 | Fast first screen | Landing interactive in ≤ 3 s on a 10 Mbps connection | Lighthouse (simulated throttling) |
| NFR-P02 | Smooth world | Map keeps ≥ 50 fps on a mid-range laptop with integrated graphics | Browser performance panel |
| NFR-P03 | Audio starts quickly | Listening audio starts ≤ 2 s after pressing play | Manual test on throttled network |
| NFR-P04 | Responsive interactions | Page changes inside the app ≤ 1 s | E2E timing |

---

## 4. Open Questions for the Group

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. Hearts / daily energy: keep as non-blocking, or remove (Section 2.2)?
2. Is a mobile layout required in this course (NFR-C03)?
3. Who are the 5 test users for NFR-U01 and NFR-U08, and in which sprint is the usability test run?
4. Is the SUS target of 70 acceptable to the group and instructor?
5. Should explanations be in Vietnamese, English, or both?
