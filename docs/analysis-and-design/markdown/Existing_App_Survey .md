# COMPREHENSIVE SURVEY REPORT

**Learning Roadmap Foundation and Survey of Existing Applications**
*TOEIC Listening & Reading 650 Preparation Application Project*

| Item | Details |
| --- | --- |
| Course | Introduction to Software Engineering |
| Product objective | An application that helps learners achieve a TOEIC Listening & Reading score of 650 through a personalized learning roadmap, gamification, and AI |
| Report scope | Synthesis of five component surveys: (1) TOEIC 650 learning roadmap foundation; (2) Duolingo; (3) Quizlet; (4) Study4; (5) PREP |
| Compilation date | October 24, 2026 |

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Foundation for the TOEIC 650 Preparation Roadmap](#2-foundation-for-the-toeic-650-preparation-roadmap)
   - 2.1. What proficiency level does a score of 650 correspond to?
   - 2.2. Required study hours
   - 2.3. App-based roadmap: what developers should teach
   - 2.4. Study duration and sample schedules
3. [Survey of Existing Applications](#3-survey-of-existing-applications)
   - 3.1. Duolingo
   - 3.2. Quizlet
   - 3.3. Study4
   - 3.4. PREP
4. [Comparative Analysis of Applications](#4-comparative-analysis-of-applications)
5. [Conclusions and Project Direction](#5-conclusions-and-project-direction)
6. [References](#references)

---

## 1. Executive Summary

This report consolidates the findings of five surveys conducted by the team into a single document. The first part establishes the research-based foundation for a TOEIC 650 learning roadmap (corresponding proficiency, required study hours, and content to teach). The second part examines four applications popular among Vietnamese learners—Duolingo, Quizlet, Study4, and PREP—to identify practices worth adopting and gaps that the team's product could address.

### Key Findings

- **The target score of 650 falls within the B1 range (550–784).** Learners need a solid grasp of basic listening and reading. Improving by 100 points often requires 200–300 study hours, with progress slowing at higher levels.
- **Vocabulary is the clearest foundation.** The NGSL (2,800 words), combined with the TOEIC Service List (1,200 words), covers approximately 98.5% of words in TOEIC tests and can be divided into eight learning levels.
- **No single application fully meets these needs.** Duolingo excels at gamification but does not teach TOEIC; Quizlet excels at vocabulary but lacks a learning roadmap; Study4 mainly serves as a test library; PREP provides a roadmap but relies on passive video learning and places many features behind a paywall.
- **Product direction:** Adopt PREP's placement test → score-based roadmap → practice across seven Parts → mock exam structure; add Quizlet-style spaced repetition, a Study4-style quality test bank, and Duolingo-inspired gamification, characters, and quests.

---

## 2. Foundation for the TOEIC 650 Preparation Roadmap

*This section examines TOEIC preparation without an app to determine what learners need and how much time they require before designing the application's roadmap.*

### 2.1. What Proficiency Level Does a Score of 650 Correspond To?

- According to ETS, the minimum scores for B1 are 275 in Listening and 275 in Reading, while B2 requires 400 in Listening and 385 in Reading. ETS emphasizes that these are guidelines rather than strict cutoffs. TOEIC L&R scores are reported in increments of five points, and conversion tables are established separately for each section.
- A score of 650 falls within the B1 range of 550–784.

> → At B1 level, learners must have a solid grasp of basic listening and reading skills.

### 2.2. Required Study Hours

Based on the sources compiled by the team, the approximate number of hours a Vietnamese learner needs to reach this level is as follows:

- Guidance from Oxford University Press (Trew), reiterated in a study guide, suggests that improving by 100 points often requires 200–300 study hours.
- A Vietnamese study citing earlier research suggests that learners at lower levels may gain 100 points after approximately 100 hours, whereas learners scoring around 500 may require 250–300 hours. In other words, beginners may improve faster per study hour, while progress slows at higher levels.
- According to a 1999 ETS TOEIC guide frequently cited by other articles, at least approximately 100 hours of language study are required before score changes become clearly observable. The same article cites Saegusa's (1985) estimate that a learner scoring 350 needs approximately 450 hours to reach 550.

### 2.3. App-Based Roadmap: What Developers Should Teach

#### a) Assess Learners' Proficiency

Use an initial assessment (listening, reading, and vocabulary) to determine each learner's starting level, as the required study time varies significantly with their current score.

#### b) Vocabulary Development

Vocabulary provides the clearest foundation. The TOEIC Service List (TSL) contains 1,200 words; when combined with the 2,800 words in the NGSL, it covers approximately 98.5% of words in recent TOEIC tests. This vocabulary set is nearly ready to be converted into a learning roadmap and can be divided into levels. Combining it with spaced repetition is a reasonable approach. Proposed levels:

| Level | Content | Number of words | Cumulative total |
| :---: | --- | :---: | :---: |
| 1 | NGSL Band 1 (highest frequency) + 52 additional words (days, months, numbers) | ~560 + 52 | ~610 |
| 2 | NGSL Band 2 | ~560 | ~1,170 |
| 3 | NGSL Band 3 | ~560 | ~1,730 |
| 4 | NGSL Band 4 | ~560 | ~2,290 |
| 5 | NGSL Band 5 (completes NGSL) | ~520 | 2,809 |
| 6 | TSL, ranks 1–400 | 400 | ~3,210 |
| 7 | TSL, ranks 401–800 | 400 | ~3,610 |
| 8 | TSL, ranks 801–1,200 | 400 | ~4,010 |

> → Learners with weaker foundations should build vocabulary and grammar first, then move on to test-taking strategies and timed mock exams.

#### c) Proposed Learning Roadmap

- **Foundation stage for learners below approximately 450:** NGSL vocabulary and basic grammar, prioritizing comprehension of short listening passages (through Level 5).
- **TOEIC-oriented stage:** TSL vocabulary; Parts 1–4 for Listening and Parts 5–6 for grammar and vocabulary, accompanied by spaced review.
- **Final preparation stage:** Part 7, timed mock tests with immediate scoring, and error analysis by Part.
- Establish milestones based on study hours, not just weeks, and inform learners of the realistic time needed to close the gap between their current score and 650.
- For Listening, learners must recognize words through sound, so Levels 1–5 should include audio for every word.
- For Reading, Parts 5 and 6 require recognizing word forms and collocations, while Part 7 requires fast reading. This is why Levels 6–8 (TSL) should be associated with individual Parts.

| Stage | Vocabulary | Listening | Reading |
| --- | --- | --- | --- |
| **0. Placement** | Assessment by NGSL band | Short listening passages to assess proficiency | Short reading passages and basic Part 5 |
| **1. Foundation** | Levels 1–3 | Parts 1–2 | Basic Part 5 |
| **2. Expansion** | Levels 4–5 | Part 3 | Parts 5–6; short single passages in Part 7 |
| **3. TOEIC-Oriented Practice** | Levels 6–7 | Parts 3–4 | Part 6; single and double passages in Part 7 |
| **4. Final Preparation** | Level 8 and review | Timed mock exams | Timed mock exams and error analysis by Part |

### 2.4. Study Duration and Sample Schedules

| Initial score | Proposed total hours | Students (10 hours/week) | Working adults (7 hours/week) |
| --- | --- | --- | --- |
| **~550 (need +100)** | 200–300 | 20–30 weeks | 29–43 weeks |
| **~450 (need +200)** | 400–600 | 40–60 weeks | 57–86 weeks |
| **~350 (need +300)** | 600–900 | 60–90 weeks | 86–129 weeks |

- **Study-hour formula (AI suggestion):** Total hours = (target score − current score) ÷ 100 × 200–300 hours. For an initial score of 350, this range may be somewhat high compared with Saegusa's estimate (approximately 450 hours from 350 to 550), so the realistic lower bound may be slightly lower.

#### Sample Schedules

- **Students (approximately 10 hours/week):** Study on five weekdays (approximately one hour per session) and two weekend days (approximately 2.5 hours per session). Students can reserve longer weekend sessions for Part 7 and mock exams. In Vietnam, TOEIC is a graduation requirement at many universities, so students have a clear deadline from which to plan backward.
- **Working adults (approximately 7 hours/week):** Study in five short weekday sessions (approximately 45 minutes each) and two weekend sessions (approximately 1.5 hours each). Since study time is fragmented, weekday sessions should focus on vocabulary and Listening (which can be practiced while commuting), with Part 7 and mock exams reserved for weekends.

> → The application's stage-based roadmap will follow this framework and be adjusted for each user based on their current score and daily available study time.

---

## 3. Survey of Existing Applications

The team examined four applications representing different approaches: Duolingo (gamified language learning), Quizlet (vocabulary/flashcard tool), Study4 (online test library), and PREP (a roadmap-based exam preparation platform with AI). Each application was reviewed in terms of UI/UX, core features, strengths and weaknesses, and learning roadmap.

### 3.1. Duolingo

#### 3.1.1. Interface and Notable Features (Screenshots)

Note: The team has not used Duolingo for some time, and the application has received many updates. The following features are relatively close to the team's application concept.

##### Learning roadmap screen

<img src="images/survey/duo_01.jpg" width="220" alt="Duolingo learning roadmap screen">

*Figure 3.1. Learning roadmap screen: each icon represents an exercise type (different minigame formats).*

##### Sample exercises

<img src="images/survey/duo_02.jpg" width="200" alt="Duolingo AI video-call roleplay"> <img src="images/survey/duo_07.jpg" width="200" alt="Duolingo AI writing correction exercise"> <img src="images/survey/duo_08.jpg" width="200" alt="Duolingo podcast listening exercise">

*Figure 3.2. Left: video-call roleplay with an app character. Center: free-response English writing assessed and corrected by AI (underlined text indicates corrections). Right: topic-based podcast listening exercises focused on understanding the main ideas of conversations.*

<img src="images/survey/duo_03.jpg" width="160" alt="Duolingo story conversation exercise 1"> <img src="images/survey/duo_04.jpg" width="160" alt="Duolingo story conversation exercise 2"> <img src="images/survey/duo_05.jpg" width="160" alt="Duolingo story conversation exercise 3"> <img src="images/survey/duo_06.jpg" width="160" alt="Duolingo story conversation exercise 4">

*Figure 3.3. Long-conversation/story exercises combining multiple question formats.*

##### Leaderboard and friend interaction system

<img src="images/survey/duo_09.jpg" width="160" alt="Duolingo friend finder screen"> <img src="images/survey/duo_10.jpg" width="160" alt="Duolingo community feed screen"> <img src="images/survey/duo_11.jpg" width="160" alt="Duolingo weekly leaderboard screen"> <img src="images/survey/duo_12.jpg" width="160" alt="Duolingo post-session sharing screen">

*Figure 3.4. Two images on the left: suggestions to connect contacts/social media accounts to find friends, with a public discussion forum. Third image: weekly leaderboard with 10 ranks from Bronze to Diamond. Right: post-session summary screen allowing users to share their results with friends.*

##### Quest and achievement systems

<img src="images/survey/duo_13.jpg" width="200" alt="Duolingo daily and weekly quests screen"> <img src="images/survey/duo_14.jpg" width="200" alt="Duolingo achievement badges screen">

*Figure 3.5. Left: short daily/weekly quests, few in number and easy to track. Right: achievement system.*

##### User retention system

<img src="images/survey/duo_15.jpg" width="200" alt="Duolingo daily goal setting screen"> <img src="images/survey/duo_16.jpg" width="200" alt="Duolingo home-screen streak widget"> <img src="images/survey/duo_17.jpg" width="200" alt="Duolingo encouragement animation">

*Figure 3.6. Left: goal-setting feature. Center: home-screen widget. Right: numerous encouraging animations.*

##### Subscription plans

<img src="images/survey/duo_18.jpg" width="220" alt="Duolingo Super and Max subscription plans screen">

*Figure 3.7. Subscription plan screen (Super Duolingo / Duolingo Max).*

#### 3.1.2. Interface and Virtual Environment UI

- **Gamified Path Mechanics:** Duolingo turns a linear learning roadmap into a level map (similar to an arcade/platformer game). Users can visually recognize completion through icon states (yellow/bright = completed; faded/locked = not yet unlocked).
- **Stylized 3D/2D characters and environments:** The system features characters with distinct personalities (Duo the intelligent owl, the indifferent Lily, the mischievous Junior, etc.). Each character has its own animations for correct/incorrect answers, creating immediate emotional feedback in the exercise environment.
- **Micro-interactions and audiovisual feedback:** Haptic effects (gentle phone vibrations), celebratory sounds for answer streaks (combos), and continuous progress bars provide rewarding feedback that encourages lesson completion.

#### 3.1.3. Strengths and Weaknesses (UX/UI)

| Strengths | Weaknesses |
| --- | --- |
| **Outstanding gamification:** Effectively uses game mechanics (Streaks, Leagues, Gems, XP), turning otherwise dry language learning into daily entertainment. | **Energy limitations:** Each new lesson consumes Energy, which requires time to recharge (older system: 3–5 hearts, with hearts deducted for mistakes; running out prevents further practice). |
| **User-friendly flat design and striking graphics:** Bright colors, large fonts, and clear icons reduce cognitive load for new users. | **Repetition can become tedious:** Exercises are mainly based on vocabulary recognition/basic translation and lack depth for upper-intermediate to advanced learners (B2 and above). |
| **Micro-learning:** Brief lessons (2–5 minutes) are suitable for breaks, commuting, and spare moments. | **Paywall:** Advanced features (AI learning, unlimited Energy, error review) are available through Super Duolingo and Duolingo Max. |

#### 3.1.4. Advanced AI Features (Duolingo Max)

- **Explain My Answer:** Functions as a personal tutor by analyzing grammar in detail when users answer incorrectly. Duolingo has begun gradually extending this feature to free users.
- **Roleplay:** Interactive conversations with AI characters in contextual situations (ordering food, job interviews, asking for directions, etc.).
- **Video Call with AI Characters:** Live voice/video conversations with mascot characters (e.g., Falstaff), with flexible responses to learners' speech.

#### 3.1.5. Learning Path Strategy Analysis

Duolingo uses a single linear path with a layered structure:

- **CEFR alignment:** Its major courses (English, Spanish, French, German, etc.) have been restructured according to CEFR, with more advanced coverage from A1/A2 to B2 (Score 129), addressing real-world communication and workplace needs.
- **Roadmap structure:**
  - **Sections:** Divided by proficiency level (Section 1: Rookie, Section 2: Explorer, etc.).
  - **Units:** Each Section contains multiple Units focusing on contextual topics (family, travel, shopping, etc.).
  - **Nodes:** Each Unit contains core exercise nodes interspersed with review (Practice), reading (Stories), and checkpoint nodes (Chest / Jump HERE).

### 3.2. Quizlet

#### 3.2.1. UI/UX

<img src="images/survey/quiz_01.png" width="600" alt="Quizlet flashcard study interface">

*Figure 3.8. Quizlet interface: minimalistic and focused on flashcards.*

The interface is highly minimalist and focuses almost entirely on flashcards. Flipping and swiping cards is smooth. Even users with limited technological experience can use it comfortably without spending much time learning the interface.

#### 3.2.2. Learning Modes

- **Flashcards:** Traditional two-sided cards (English word + pronunciation on one side; Vietnamese meaning + image on the other). Simple interface, quick to learn; left/right keys or clicks flip cards smoothly.
- **Learn:** Combines multiple formats (multiple choice, written answers, flashcards, selecting all applicable answers). Integrates a Spaced Repetition algorithm: AI records words users frequently answer incorrectly or respond to slowly, estimates when they are about to forget them, and reintroduces them into the question cycle until they are fully memorized. Advantages: optimized study time, varied methods that reduce boredom, and improved vocabulary retention.
- **Test:** Automatically generates a comprehensive test (multiple choice, true/false, fill-in-the-blank) from a vocabulary set, helping users evaluate whether they have learned the material sufficiently or need additional practice before moving to a new flashcard set.

<img src="images/survey/quiz_02.png" width="600" alt="Quizlet review minigames interface">

*Figure 3.9. Quizlet review minigames (matching cards, blocks, gems).*

- **Review games (matching cards, blocks, gems):** Build quick reading-comprehension reactions. TOEIC Reading is highly time-constrained; countdown minigames can help learners recognize written words more quickly.

#### 3.2.3. AI Chat

Quizlet's AI assistant describes the following capabilities:

- **Quiz you:** Test knowledge of a specific flashcard set or topic to improve recall of terms and concepts.
- **Explain concepts:** Provide clear explanations when learners struggle with a difficult topic.
- **Create study materials:** Create new flashcard sets on any topic being studied.
- **Find study sets:** Find other relevant learning sets on Quizlet.
- **Answer questions:** Provide step-by-step guidance for solving exercises.

> → AI advantage: It can converse directly with learners like a real teacher, drawing on the vocabulary set they are studying and offering immediate support when needed.

#### 3.2.4. Weaknesses

- **No clear learning roadmap or goal:** Quizlet is fundamentally a flashcard creation tool, not a course. It does not offer a ready-made TOEIC L&R 650 roadmap; users must find sets created by others or create their own.
- **Major limitations in long-form reading and listening practice:** Quizlet excels at vocabulary and short sentences but cannot simulate longer passages and recordings exceeding 500 words.
- **Inconsistent content quality:** Most TOEIC vocabulary sets are community-created without expert review. Some contain incorrect meanings, contexts, or spelling, negatively affecting self-study learners.

### 3.3. Study4

**Note:** The survey covers only online test-taking features. Study4's courses are paid and follow a lengthy roadmap, so they were not examined.

#### 3.3.1. UI/UX

<img src="images/survey/study4_01.png" width="600" alt="Study4 online test-taking interface">

*Figure 3.10. Study4's online test-taking interface.*

A simple interface: select a test, complete it, and review the results.

#### 3.3.2. Strengths

- Provides a diverse selection of curated, high-quality mock tests.
- Helps learners in the final preparation stage comprehensively assess their performance and identify weak areas to address promptly.
- Familiarizes learners with the test format.
- Offers extremely detailed answer explanations, including Listening transcripts and sentence-by-sentence Vietnamese translations for Reading.

#### 3.3.3. Weaknesses

- Offers almost no support during the initial learning stage.
- Lacks AI assistance or feedback during test-taking.
- Dry experience: continuously doing practice tests can be discouraging, with little entertainment to keep users engaged with the platform.
- No learning roadmap: Like a test library, users choose which year's test to take without structured guidance.

### 3.4. PREP – Smart Learning & Exam Preparation

*Surveyed platform: prepedu.com. Assessed against the team's TOEIC Listening & Reading 650 project.*

#### 3.4.1. Assessment Summary

PREP focuses on score-targeted exam preparation with a structured roadmap, virtual test rooms, and AI learning support. Components directly relevant to the project include placement tests, personalized roadmaps, practice by TOEIC Part, and immediate feedback.

An opportunity for the team is to increase interaction through virtual settings, NPC characters, and game mechanics while controlling AI content quality and narrowing the scope to TOEIC Listening & Reading.

#### 3.4.2. General Information

| Item | Information |
| --- | --- |
| **Product name** | PREP – Smart Learning & Exam Preparation (Prep Edu) |
| **Platform** | Website prepedu.com; Android and iOS apps |
| **Market** | Vietnam |
| **Established / founders** | Sources mention 2020–2021; team summary: Phạm Quang Tú (CEO) and Trần Hoài Nam (CTO). |
| **Funding** | Seed: USD 1 million; Series A: USD 7 million (2024), according to the team's survey; investors listed include Cercano Management and Northstar Ventures. |
| **Exam content** | IELTS, TOEIC (four skills), Vietnamese high-school graduation examinations, and several other languages |
| **Business model** | Freemium; paid score-targeted courses |

#### 3.4.3. EdTech Concept and Core Features

PREP positions itself as a smart learning and exam preparation platform combining structured learning roadmaps, simulated exam systems, and AI-assisted tools.

| Pillar | Functional description |
| --- | --- |
| **01. Score-based roadmap** | Learners select an outcome target (e.g., TOEIC 0 → 600+ or 0 → 800+). Content includes video lessons and exercises organized by question type. |
| **02. AI virtual exam room** | Virtual Speaking Room (VSR), Virtual Writing Room (VWR), TOEIC Test Practice, and immersive virtual rooms. The platform provides practice, scoring, and feedback. |
| **03. Teacher Bee AI** | Chat-based AI tutor in IELTS/TOEIC courses, used to answer questions and summarize lessons. Reportedly available 24/7 with a limit of about 40 questions/hour; applicable conditions require verification. |

#### 3.4.4. Target User Segments

| Segment | Needs / characteristics |
| --- | --- |
| **Primary users** | High-school students, university students, and early-career workers in Vietnam (estimated ages 16–30) who need English certificates for graduation, employment, or overseas study, have specific score targets, and have limited time for in-person courses. |
| **Extended users** | Students preparing for high-school graduation exams; learners in Asian markets such as Thailand, Taiwan, and South Korea. |

> → Scale figures: PREP reports approximately 1 million learners, 23 million uses of virtual exam rooms, and over 140,000 questions answered by Teacher Bee AI. Another source reports approximately 500,000 learners. The team has not independently verified these figures.

#### 3.4.5. Typical User Journey

| Step | Learner action | Outcome / function |
| :---: | --- | --- |
| 01 | Register, select IELTS/TOEIC, and set a target score | Define the exam and learning goal |
| 02 | Take a placement test | Receive a recommended roadmap |
| 03 | Watch video lessons and complete exercises by question type; practice shadowing and dictation | Reinforce knowledge and listening/reading skills |
| 04 | Interact with Teacher Bee AI during learning | Get answers to lesson-related questions |
| 05 | Take a timed mock exam in the virtual exam room | Receive a score and AI feedback |
| 06 | Track progress and scores across mock exams | Identify changes in learning outcomes |

#### 3.4.6. Strengths and Limitations

| Strengths | Limitations / feedback |
| --- | --- |
| Large exercise bank organized by question type. | Limited free access; many features require payment. |
| Listening and shadowing practice receive positive assessments. | Some reviewers consider tuition fees expensive. |
| Detailed answer explanations. | Learning relies mainly on videos and exercises, potentially becoming monotonous. |
| Virtual exam rooms simulate real exam conditions and help learners become accustomed to exam pressure. | Some users report that AI questions can be unnatural or repetitive, or that feedback can be difficult to understand. |
| Fast AI feedback reduces waiting time for a teacher. | Some users believe promotional claims do not fully match their actual experience. |

**Overall assessment:** PREP is strong in structured exam preparation, proficiency-based exercises, and AI feedback. However, its heavy reliance on videos, exercises, and mock tests creates an opportunity for the team to develop a more interactive experience.

> → Note on effectiveness claims: The statement that "95% of users significantly improve their scores after two months" is a claim made by PREP and cannot be independently verified with the available data. The subjective evaluations above require citations when used in an official report.

---

## 4. Comparative Analysis of Applications

The following table compares the four applications using criteria directly relevant to the project's TOEIC Listening & Reading 650 goal.

| Criterion | Duolingo | Quizlet | Study4 | PREP |
| --- | --- | --- | --- | --- |
| **Clear learning roadmap** | Yes (linear, CEFR-based), but not TOEIC-focused | No | No (test library) | Yes, based on target score |
| **Placement test** | Yes (level placement) | No | No | Yes |
| **Vocabulary practice** | Basic, repetitive | Very strong, with spaced repetition | No | Integrated into lessons |
| **Long-form Listening/Reading practice by Part** | Limited | No | Very strong (realistic tests and detailed explanations) | Yes, by question type |
| **Timed mock exams** | No | Vocabulary tests only | Yes | Yes (virtual exam room) |
| **Gamification / retention** | Very strong (streaks, leagues, quests, animations) | Simple minigames | No | Weak |
| **AI assistance** | Explain My Answer, Roleplay, Video Call (paid) | AI Chat based on flashcard sets | Not available | Teacher Bee AI, virtual exam room scoring |
| **Content quality control** | Official content | Community-created, without review | Curated tests | Official content; AI sometimes produces unnatural responses |
| **Pricing model** | Freemium; AI features behind a paywall | Freemium | Free test-taking, paid courses | Freemium; paid courses |

### Identified Market Gaps

- No application combines a score-based TOEIC L&R roadmap with gamification strong enough to sustain regular learning over the estimated 200–900 required hours.
- Effective vocabulary tools (Quizlet) are separate from test preparation (Study4); users must combine several apps themselves without guidance from their current score to 650.
- AI is already present in Duolingo, Quizlet, and PREP, but it is either behind a paywall, not connected to the TOEIC format, or not sufficiently controlled for question quality.

---

## 5. Conclusions and Project Direction

### 5.1. Components Worth Adopting

| Component | Inspiration | Proposed application to TOEIC L&R 650 |
| --- | --- | --- |
| **Score-targeted learning roadmap** | PREP, Section 2 | Clear path from initial proficiency to 650; milestones based on study hours and realistic time estimates. |
| **Placement test** | PREP, Section 2 | Assess listening, reading, and vocabulary (by NGSL band) to recommend the starting point and practice order. |
| **Eight-level vocabulary roadmap + spaced repetition** | Section 2, Quizlet | Five NGSL levels followed by three TSL levels, with audio for each word; reintroduce frequently missed words into the review cycle. |
| **Practice by TOEIC Part** | PREP, Study4 | Divide content into seven Parts; associate vocabulary Levels 6–8 with specific Parts; identify weak areas. |
| **Post-exercise feedback** | PREP, Study4 | Show correct/incorrect answers, answer explanations, Listening transcripts, Reading translations, and test-taking tips immediately after practice. |
| **Timed mock exams in the final stage** | Study4, PREP | Curated mock test bank, instant scoring, and error analysis by Part. |
| **In-lesson AI tutor** | PREP, Quizlet, Duolingo | Context-aware lesson Q&A (similar to Explain My Answer); enforce limits to manage API costs/quotas. |
| **Shadowing and dictation** | PREP | Add listening exercises to develop the ability to recognize spoken words. |
| **Gamification and retention** | Duolingo | Short daily/weekly quests, streaks, achievements, weekly leaderboard, goals, widgets, encouraging animations; 2–5-minute micro-learning for working adults. |

### 5.2. Differentiation Opportunities

| Proposal | Expected value / design direction |
| --- | --- |
| **01. Learning through a virtual world** | Replace passive video viewing with common TOEIC settings: offices, airports, restaurants, and hotels. Learners listen to contextual conversations resembling Parts 3–4. |
| **02. AI-integrated NPC characters** | NPCs have roles, personalities, and situational dialogues (inspired by Duolingo's characters). For example, a receptionist reads an announcement and the learner answers listening-comprehension questions. |
| **03. Gamification mechanics** | Quests, reward points, streaks, and unlocked areas based on progress milestones to encourage consistent study; every map icon represents an exercise/minigame type. |
| **04. Visual skill map** | Represent the seven TOEIC Parts as different regions; immediately display completed Parts and areas needing improvement. |
| **05. AI content quality control** | Restrict AI to supporting context and dialogue generation; review TOEIC-format questions before publishing them (avoiding quality issues such as community-created Quizlet errors and unnatural PREP AI content). |
| **06. Focused scope** | Prioritize Listening & Reading and a score target of 650 rather than covering all four skills; simpler operation and reasonable costs. |
| **07. Roadmap based on users' actual available time** | Users enter their current score and daily study hours; the system estimates total required hours and a sample schedule (students ~10 hours/week, working adults ~7 hours/week). |

### 5.3. Overall Project Direction

The project should adopt PREP's goal-oriented learning structure, placement test, seven-Part practice, and rapid feedback; Quizlet-inspired NGSL + TSL vocabulary roadmap with spaced repetition; and a Study4-style high-quality mock exam bank for the final preparation stage. It should also differentiate itself through a virtual-world experience, NPCs, quests, and a visual skill map inspired by Duolingo's gamification. Question review should be a design requirement to maintain TOEIC practice quality.

> → Further considerations: Avoid restrictive Energy mechanics that may frustrate users, as seen in Duolingo; balance gamification with sufficient content depth for learners scoring around 500; PREP's user counts and effectiveness figures have not been independently verified and need citations when used.

---

## References

Sources cited for the learning roadmap foundation (Section 2):

1. <https://www.iibc-global.org/english/toeic/test/lr/about/format.html>
2. <https://thuvienso.hoasen.edu.vn/handle/123456789/15276>
3. <https://jaltcue.org/files/OCJSI/OCJSI_Vol_2/OCJSI_2_pp28-34_Broderick.pdf>
4. <https://www.cst.nihon-u.ac.jp/research/gakujutu/56/pdf/A-7.pdf>
5. <https://jalt-publications.org/sites/default/files/pdf-article/jalt2025-pcp-009.pdf>
6. <https://pressto.amu.edu.pl/index.php/gl/article/download/15976/15806/32340>
7. <https://ejournal.uki.ac.id/index.php/jet/article/download/7734/3687/31484>

Applications surveyed directly: Duolingo (mobile application), Quizlet (quizlet.com), Study4 (study4.com), and PREP (prepedu.com).
