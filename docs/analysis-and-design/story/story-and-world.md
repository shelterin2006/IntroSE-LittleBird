# Story and World – "Little Bird: Operation 650"

> **Project:** Little Bird – Virtual World English Learning Platform
> **Version:** 0.2 (draft for group review, new setting: Night City 209X) · **Date:** 2026-11-04
> **Related:** [UI Design](../ui-design/ui-design.md) · [Design System](../ui-design/design-system.md)

---

## 1. Purpose

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

This document defines the original story of Little Bird. The story is not decoration: every feature in the app must have a reason inside the story, and every screen must show a moment of it. The group uses this document to:

- design screens, names and on-screen text (UI/UX lead);
- write user stories and acceptance criteria with an in-story framing (Documentation lead);
- write the system prompts of the AI characters (Technical lead);
- write gig content and quests (all members).

**Scope reminder (Sprint 1 minutes):** a web app that trains **TOEIC Listening & Reading** to reach **650**, inside a **virtual world**, with **AI NPCs** and an **AI chat tutor**.

**Change in v0.2:** the setting moves from the port town Featherport (v0.1, "The Hush over Featherport") to a cyberpunk city, Night City, in the year 209X. Progress is now measured in **10 levels and 7,500 XP** (Section 5.1) earned in three areas: **Training, Practice and Test** (Section 5.2).

---

## 2. What We Learn from Codédex

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

[Codédex](https://www.codedex.io/) teaches programming as a retro pixel-art adventure. Its Python track is called *The Legend of Python*: learners travel through a fantasy land, earn XP to unlock new regions and collect badges. Its course text opens with "Every hero starts somewhere…" and compares each new concept to levelling up.

| Codédex pattern | How Little Bird uses it |
| :--- | :--- |
| One course = one **legend** with a title | The whole TOEIC course is one story: *Operation 650* |
| Chapters = **regions** of a land | Each level (Lv 1–7) = one **training sector** of Night City |
| Exercises have short, playful **names**, each a tiny task | Each lesson is a **gig** with a name and a client's problem (e.g. "The Lost Booking") |
| **Checkpoint projects** close a chapter | Each sector ends with a **Sector Trial** (mixed question set) |
| XP unlocks regions; **badges** mark mastery | XP raises the level (10 levels, 7,500 XP); each level unlocks the next sector; each sector gives a badge and a data shard |
| Concepts framed as **spells / powers** | TOEIC parts framed as **cyberware chips** that you install and upgrade (e.g. "Optic Scan" for Part 1) |
| Cosy tone, never punishing | NEXUS is cold, but the game is not: wrong answers never cost XP; the host explains and the learner retries |

**Our difference:** in Codédex the story frames the lesson. In Little Bird the lesson **is** the story: NEXUS judges you by your English, and clients speak real TOEIC-style English, so understanding them is the only way to move the plot.

---

## 3. Premise

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

> **Year 209X.** The world is controlled by giant tech corporations. In **Night City**, jobs, access to high-level areas and even social status are decided by one skills rating system: **NEXUS**.
>
> NEXUS does not only rate professional skills. It also requires every citizen to meet an **international English standard** before they can work with global corporations. In this system, a **TOEIC certificate** is one of the key conditions to unlock a better career.
>
> You are a low-level resident – a **New Arrival**. You have no money, no connections and no access to the expensive training courses of the corporations. The only door that can change your fate is a secret training programme called **Operation 650**.
>
> On your first night in the city, a small bird-shaped drone lands on your shoulder. Her name is **Birdie**. She was built by Operation 650 to find people like you. She takes you to the back room of the Afterlife bar, where the fixer **Rook** runs the programme: "NEXUS says you are nobody. Reach 650 and NEXUS will have to open its doors."

**One-line pitch:** *Train in secret, beat the NEXUS rating, and reach TOEIC 650 to change your life in Night City.*

**Why this premise fits TOEIC**

- TOEIC is English for **work and daily international life**. A city where English decides who gets a job makes the learner's real reason for the test the story's reason.
- The learner's real situation (a score is needed for graduation or a job) is the player's situation (NEXUS needs a score before it opens a door). No extra motivation layer is needed.
- A clear final goal (at least 650 on the full mock test in the NEXUS Tower) matches the learner's real goal.
- The rise from New Arrival to Night City Legend is a ladder of 10 levels, so even small progress is visible.

---

## 4. Characters

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 4.1 Main characters

| Character | Role in story | Role in app | Personality and voice |
| :--- | :--- | :--- | :--- |
| **You (the New Arrival)** | Low-level resident who joins Operation 650 | The learner's avatar, created in onboarding | Chosen by the learner: name, look, outfit colour |
| **Birdie** | Bird-shaped scout drone with an AI core, built by Operation 650 | **AI tutor chat** and hint giver | Warm, curious, a little cheeky; short sentences; never gives the answer directly, gives a clue first. Her **battery** is the AI quota |
| **Rook** | Fixer who runs Operation 650 from the back room of the Afterlife bar | Mentor: daily gigs, level-ups, study plan | Calm, dry humour, proud of small progress; speaks slowly and clearly |
| **NEXUS** | The rating system of the corporations; not evil, simply cold: it only trusts numbers | The "gatekeeper": locked sectors, the NEXUS rating, the final test | Speaks only in short system messages ("ACCESS DENIED · Lv 7 required"); shown as red scan lines and locks |

### 4.2 Sector hosts (AI NPCs)

Each training sector has a host. Hosts are AI NPCs: they talk freely inside their gig, but the TOEIC questions come from the reviewed question bank.

| Lv | Sector | Host | Job | Their problem (why they need you) | Voice (for TTS) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| – | City Gate (placement) | **Officer Ben Carter** | Gate inspector | Must run the NEXUS intake scan on every New Arrival | American, formal |
| 1 | 🍜 Night Market | **Leo Martins** | Street-food vendor | Customers from every country; he needs a helper who can follow simple English | Australian, friendly |
| 2 | 📷 Pixel Alley | **Nina Park** | Holo-ad photographer | Her holo-ads lost their captions | American, fast and cheerful |
| 3 | 📡 Dispatch Hub | **Ava Reyes** | Gig dispatcher | Jobs come in by radio call; wrong replies lose the job | Canadian, clear and calm |
| 4 | 🗄️ Data Archive | **Arthur Hale** | Archivist | Corrupted files: one word is missing from every sentence | British, slow, loves grammar |
| 5 | 💻 Net Café | **Rosa Duarte** | Netrunner who runs a message relay | Messages arrive broken; clients need the key facts fast | American, busy |
| 6 | 🏢 Corpo Plaza | **Grace Lee** | Receptionist at Skyline Corp | NEXUS rates every meeting; bookings and memos get lost | British, polite |
| 7 | 📰 Media Tower | **Max Okafor** | Chief editor of *The Night City Feed* | The feed goes live tonight and every story is scrambled | British, energetic |
| 8–9 | 🗼 NEXUS Tower (Test area) | **The Examiner** | NEXUS proctor AI | Lets nobody pass without a valid score | No voice; uses exam-style audio |

The accents follow the four TOEIC Listening accents (American, British, Canadian, Australian). The learner meets all four by Lv 4, long before the mock tests.

---

## 5. Story Structure

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

```mermaid
flowchart LR
    P[Prologue · New Arrival<br/>pact + City Gate<br/>intake scan] --> A1
    subgraph A1[Act I · The Streets]
        L1[Lv 1 Night Market] --> L2[Lv 2 Pixel Alley] --> L3[Lv 3 Dispatch Hub]
    end
    subgraph A2[Act II · The Underground]
        L4[Lv 4 Data Archive] --> L5[Lv 5 Net Café]
    end
    subgraph A3[Act III · Corpo Zone]
        L6[Lv 6 Corpo Plaza] --> L7[Lv 7 Media Tower]
    end
    subgraph A4[Act IV · NEXUS Tower]
        L8[Lv 8 advanced test sets] --> L9[Lv 9 full mock tests]
    end
    A1 --> A2 --> A3 --> A4 --> F[Finale · Lv 10<br/>Night City Legend<br/>full mock ≥ 650]
```

The story follows the levels in order. **Sector N opens when the learner reaches Lv N**; sectors already cleared stay open for replay. Practice (review) is open from the start. The Test area opens short tests from Lv 1 and full mock tests from Lv 9 (Section 5.2).

### Prologue – "New Arrival" (onboarding and placement)

1. You step off the night train at the edge of Night City. Birdie finds you and offers you a place in Operation 650. *(Onboarding: create your New Arrival, sign the Operation 650 pact: target score, NEXUS exam date, daily study time.)*
2. Officer Ben Carter runs the **NEXUS intake scan** at the City Gate. *(Placement test, about 20 questions.)*
3. The scan gives your first **NEXUS rating** (estimated score) and your weakest parts. Rook reads it and gives you the city map: "Lv 1. Everybody starts somewhere." *(World map opens at Lv 1.)*

### Act I – The Streets (Lv 1–3)

The street level of the city, where New Arrivals live. You build the base: everyday words, simple sentences, basic grammar, and the first two Listening parts.

### Act II – The Underground (Lv 4–5)

Data dens and hidden relays below the city. You learn to read: complete sentences, short passages, find keywords and understand texts.

### Act III – Corpo Zone (Lv 6–7)

For the first time NEXUS lets you into the corporate district. Meetings, announcements, memos and news: the full Listening Parts 3–4 and Reading Parts 6–7, then the strategies (paraphrase, inference, time).

### Act IV – NEXUS Tower (Lv 8–9)

The tower where NEXUS issues certificates. Inside there is no Birdie and no replay: NEXUS blocks every outside signal, so you must rely only on yourself. *(Exam mode: real TOEIC timing and rules, no hints.)* Lv 8 trains with advanced test sets for accuracy and speed; Lv 9 takes full 200-question mock tests.

### Finale – Night City Legend (Lv 10)

When you reach 7,500 XP **and** score at least **650** on a full mock test, NEXUS issues your certificate and the corporate doors open. Rook names you **Night City Legend**.

- **Post-game:** NEXUS keeps checking. Saved words you do not review start to decay (spaced review), and new targets (750, 850) can be added in future versions.

### 5.1 Levels

Ten levels, **7,500 XP** in total. The level is based only on XP; the estimated score is shown separately as the **NEXUS rating**.

| Lv | Rank | XP range | XP to clear | Learning focus | Sector |
| :--- | :--- | :--- | ---: | :--- | :--- |
| 1 | **New Arrival** | 0–199 | 200 | Basic vocabulary, pronouns, verbs and simple sentences | Night Market |
| 2 | **Street Kid** | 200–499 | 300 | Basic grammar, questions and answers, Listening Part 1 | Pixel Alley |
| 3 | **Mercenary** | 500–999 | 500 | Word forms, verb tenses, prepositions, Listening Part 2 | Dispatch Hub |
| 4 | **Afterlife Regular** | 1,000–1,699 | 700 | Incomplete sentences, short passages | Data Archive |
| 5 | **Netrunner** | 1,700–2,499 | 800 | Keywords, grammar and reading comprehension | Net Café |
| 6 | **Solo** | 2,500–3,499 | 1,000 | Listening Parts 3–4, Reading Parts 6–7 | Corpo Plaza |
| 7 | **Elite Merc** | 3,500–4,699 | 1,200 | Paraphrase, inference, time management | Media Tower |
| 8 | **Legend** | 4,700–5,999 | 1,300 | Advanced test practice; better accuracy and speed | NEXUS Tower |
| 9 | **Corpo Elite** | 6,000–7,499 | 1,500 | Accuracy, speed, full 200-question mock tests | NEXUS Tower |
| 10 | **Night City Legend** | 7,500+ | – | Goal complete: at least 650 on a full mock test | – |

**Lv 10 rule (proposal):** Lv 10 needs 7,500 XP **and** a full mock test score of at least 650. A learner with 7,500 XP but no 650 stays at Lv 9; XP keeps counting.

### 5.2 Areas and XP

All XP comes from three areas. Each area will be described in its own document (Training, Practice and Test design); this section fixes only their goal and the XP rules.

**1. Training** – learn vocabulary, grammar and basic TOEIC skills. In the story: the gigs in the seven sectors.

| Activity | XP |
| :--- | ---: |
| Correct on the first try, no hint | +10 |
| Correct on the first try, with a hint | +5 |
| Wrong on the first try | +0 |
| Read the explanation after a wrong answer | +2 |
| Finish a lesson (gig) | +10 |

**2. Practice** – fix weak points, remember knowledge and avoid old mistakes. In the story: Rook's **sim room** in the back of the Afterlife bar (pink "AFTERLIFE" sign at the east end of the street). Entering it opens the **Memory Chip deck** as simple flip cards, like **Anki**: see the word, recall the meaning, flip the card, then rate **Again / Hard / Good / Easy**; the rating sets the next review date (spaced repetition, SM-2 style), and Again brings the card back in the same session. Replaying old mistakes is planned for the same room but not in the prototype yet.

| Activity | XP |
| :--- | ---: |
| Fix a question you got wrong before | +5 |
| Correct after several days of review | +8 |
| Wrong during review | +0 |
| Finish a review session | +10 |

**3. Test** – measure the real level. In the story: the **NEXUS Tower**.

| Activity | XP |
| :--- | ---: |
| Each correct answer in a valid test | +2 |
| Finish a full test | +30 |
| First time reaching a new score milestone | +50 |

These XP values are a first proposal. They will be adjusted after testing so that levelling up has a reasonable speed.

**Example (gig 2 "The Lost Booking", 3 questions):** Q1 correct, no hint (+10) · Q2 correct, no hint (+10) · Q3 wrong (+0), explanation read (+2) · gig finished (+10) = **+32 XP**.

---

## 6. Chapters per Sector

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Each training sector is one chapter, built like a Codédex chapter: **intro → 5 named gigs → Sector Trial → reward**. Gig titles are proposals; content writers can replace them but must keep the learning focus of the level.

**One gig = one lesson in three steps**, followed by the result:

| Step | What happens | XP |
| :--- | :--- | :--- |
| 1. Learn | The host teaches 2–3 key phrases or words that the gig needs (meaning, Vietnamese help, example, a TOEIC tip) | – |
| 2. Listen / Read | The learner hears the full conversation or talk (or reads the text) once, subtitles off by default, like the real test | – |
| 3. Answer | 3–5 TOEIC-style questions from the reviewed bank; Birdie's clue and the explanation follow the Training rules | Section 5.2 |
| Result | Stars, XP breakdown, answer review, saved words | +10 for finishing |

### 6.1 Night Market – Lv 1 New Arrival · host Leo Martins

**Hook:** "New in Night City? You can't even order noodles yet, mate. Let's fix that."
**Badge:** *Street Talk* – understand simple everyday English.

| # | Gig | Learning focus |
| :--- | :--- | :--- |
| 1 | First Words | Everyday nouns: food, money, places, jobs |
| 2 | Who's Who | Subject and object pronouns, possessives |
| 3 | On the Move | Common verbs; *be*, *have*, *do* |
| 4 | Simple Orders | Simple sentences (subject + verb + object) |
| 5 | Price Tags | Numbers, prices, times and dates |
| ★ | **Sector Trial: Market Rush** | Mixed Lv 1 set |

### 6.2 Pixel Alley – Lv 2 Street Kid · host Nina Park

**Hook:** "My holo-ads lost their captions! Tell me what's really happening in each picture."
**Badge:** *Optic Scan* chip installed (Part 1).

| # | Gig | Learning focus |
| :--- | :--- | :--- |
| 1 | Grammar Boot-up | Articles, plurals, *there is / there are* |
| 2 | Ask and Answer | Yes/No and Wh- question forms and short answers |
| 3 | The Blank Ad | Part 1: one person, present continuous actions |
| 4 | Empty Rooms | Part 1: objects and positions (prepositions, "has been placed") |
| 5 | The Trick Shot | Part 1: similar-sounding wrong options (traps) |
| ★ | **Sector Trial: Gallery Night** | Mixed Part 1 set + Lv 2 grammar |

### 6.3 Dispatch Hub – Lv 3 Mercenary · host Ava Reyes

**Hook:** "Gigs come in by radio. Answer the call right, or somebody else takes the job."
**Badge:** *Reflex Reply* chip installed (Part 2).

| # | Gig | Learning focus |
| :--- | :--- | :--- |
| 1 | Word Forms | Noun, verb, adjective, adverb |
| 2 | Time Check | Verb tenses (present, past, future, perfect) |
| 3 | Little Words | Prepositions of time and place |
| 4 | Incoming Call | Part 2: Wh- questions (who, where, when) |
| 5 | Not a Question | Part 2: choice and tag questions, statements, indirect answers |
| ★ | **Sector Trial: Rush Hour** | Mixed Part 2 set + Lv 3 grammar |

### 6.4 Data Archive – Lv 4 Afterlife Regular · host Arthur Hale

**Hook:** "Corruption has eaten one word from every sentence in my archive. Put them back."
**Badge:** *Syntax Patch* chip installed (Part 5).

| # | Gig | Learning focus |
| :--- | :--- | :--- |
| 1 | The Missing Word | Part 5: word forms in a sentence |
| 2 | Linkers | Part 5: conjunctions and connectors |
| 3 | The Pronoun Puzzle | Part 5: pronouns and relative clauses |
| 4 | Short Notices | Short passages: notices, signs, ads |
| 5 | Quick Memos | Short passages: short e-mails and memos |
| ★ | **Sector Trial: The Reading Room** | Mixed Part 5 set + short passages |

### 6.5 Net Café – Lv 5 Netrunner · host Rosa Duarte

**Hook:** "Messages hit my relay half-broken. Find what matters, and find it fast."
**Badge:** *Deep Read* chip installed (Part 7, single texts).

| # | Gig | Learning focus |
| :--- | :--- | :--- |
| 1 | Keyword Trace | Finding keywords in questions and texts |
| 2 | Broken Packets | Grammar in context (Part 6 style) |
| 3 | The Chat Log | Text-message chains (Part 7) |
| 4 | Forms and Ads | Single short texts, scanning for details (Part 7) |
| 5 | Main Idea | Purpose, main idea, NOT/true questions (Part 7) |
| ★ | **Sector Trial: Relay Overload** | Mixed reading set |

### 6.6 Corpo Plaza – Lv 6 Solo · host Grace Lee

**Hook:** "Welcome to Skyline Corp. NEXUS rates every meeting here. Can you keep up?"
**Badge:** *Crosstalk Decoder* (Part 3), *Signal Filter* (Part 4) and *Gap Filler* (Part 6) chips installed.

| # | Gig | Learning focus |
| :--- | :--- | :--- |
| 1 | First Day | Part 3: main topic and speakers' jobs |
| 2 | The Lost Booking | Part 3: problems and solutions (already in the mockups) |
| 3 | Lobby Announcements | Part 4: announcements and messages |
| 4 | The Floor Plan | Parts 3–4: graphic questions (schedule, map) |
| 5 | The Memo and the Reply | Part 6 text completion; Part 7 double passages |
| ★ | **Sector Trial: Board Meeting** | Mixed Parts 3, 4, 6 and 7 set |

### 6.7 Media Tower – Lv 7 Elite Merc · host Max Okafor

**Hook:** "The Night City Feed goes live in one hour, and every story is scrambled!"
**Badge:** all seven chips upgraded to *Mk II*.

| # | Gig | Learning focus |
| :--- | :--- | :--- |
| 1 | Same Story, New Words | Paraphrase: the answer uses different words from the audio or text |
| 2 | What Did She Mean? | Implied meaning in Parts 3–4 ("Why does the woman say…?") |
| 3 | Between the Lines | Inference questions in Part 7 |
| 4 | Triple Trouble | Triple passages |
| 5 | Beat the Clock | Time management: timed mixed set |
| ★ | **Sector Trial: Deadline** | Mixed timed set from all parts |

### 6.8 NEXUS Tower – Lv 8–9 · The Examiner

**Hook:** "VALID SCORE REQUIRED. NO OUTSIDE SIGNALS ALLOWED."

| Floor | Content | Rule | Opens at |
| :--- | :--- | :--- | :--- |
| Checkpoint Floor | Short part tests (10–30 questions) | Timer, no Birdie | Lv 1 (only parts already trained) |
| Advanced Floor | Advanced test sets: half tests (100 questions), hard part sets | Real timing, accuracy and speed report | Lv 8 |
| Listening Floor | Full mock, Parts 1–4, 100 questions, about 45 minutes | Audio plays once, no replay, no Birdie | Lv 9 |
| Reading Floor | Full mock, Parts 5–7, 100 questions, 75 minutes | Free order, timer visible | Lv 9 |
| Rating Room | Result: estimated score, part breakdown | Score = NEXUS rating; ≥ 650 completes the operation | Lv 9 |

---

## 7. Story → Features

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Every feature in the backlog should have a row here. If a feature cannot be explained in the story, its name or design should change.

| Feature (requirement) | In the story | On screen |
| :--- | :--- | :--- |
| Sign up / log in | Getting your citizen ID in Night City | Auth screen, ID card style |
| Onboarding: target score, exam date | The Operation 650 pact: "Reach 650 before your NEXUS exam" | Character creation + pact form |
| Placement test | Officer Carter's NEXUS intake scan at the City Gate | Test screen (Test type) |
| Learning path by level | Training sectors of the city, one per level | World map |
| Locked content | Sectors still locked by NEXUS | Red scan lines + lock + "Lv N required" on the map |
| Lesson with AI NPC | A gig: helping a client with a problem | Dialogue box + portrait + choices |
| AI tutor chat with hourly limit | Birdie helps you, but her battery runs low and must recharge | "ASK BIRDIE · 12/20", Birdie screen |
| Hints during practice | Birdie sends a clue to your ear | Speech bubble |
| No hints in mock test | NEXUS blocks every outside signal in the Tower | Exam mode without Birdie |
| Answer explanation | The host or Birdie explains what was really said | Result "gig log" |
| Transcript after answering | The decoded audio log | "SHOW TRANSCRIPT" button |
| XP and level | Your rank in Operation 650 (10 levels, 7,500 XP, Section 5.1) | HUD level, XP bar |
| XP rules per area | Training, Practice and Test pay XP (Section 5.2) | XP breakdown on each result |
| Ranks | New Arrival → Street Kid → Mercenary → Afterlife Regular → Netrunner → Solo → Elite Merc → Legend → Corpo Elite → **Night City Legend** | Hero sheet, level-up scene with Rook |
| Vocabulary saved from lessons | **Saved words** stored in your memory chip | Loot on result, Memory Chip (WORDS) screen |
| Spaced repetition review | Saved words you do not use start to decay; repair them in the sim room | "Decaying" words list, daily gig |
| Review of past mistakes | Rook's sim room replays the gigs you failed | Practice area |
| Daily goal / daily quests | Rook's gig board | Quest panel on the map |
| Streak | The neon sign you keep lit every day | Streak counter on the HUD |
| Daily energy | Hearts: how much focus you have today | Hearts on the HUD |
| Credits | Payments from clients | Credit counter; spend on outfits and decorations |
| Badges | Cyberware chips installed in each sector | Hero sheet, chip slots |
| Progress dashboard | Your Operation 650 file | HERO screen: Parts 1–7 as chip stats, NEXUS rating chart |
| Mock test result and analysis | The NEXUS rating and which floor was weak | Rating Room result |

---

## 8. Story → UI Text

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

The story changes words on the screen, not the layout. Examples for the screens in the design:

| Screen | Plain text | Story text |
| :--- | :--- | :--- |
| Landing | "Learn TOEIC in a virtual world" | "NEXUS says you are nobody. Train in secret and reach TOEIC 650." |
| Onboarding | "Set your target score" | "The pact: reach 650 on the NEXUS exam by 15 June." |
| Placement | "Placement test" | "City Gate · NEXUS intake scan" |
| Map, locked sector | "Locked" | "Locked by NEXUS · Lv 7 required" |
| Lesson start | "Lesson 2 of 5" | "Corpo Plaza · Gig 2 · The Lost Booking" |
| Wrong answer | "Incorrect" | "Not quite – listen again. Grace said 'free on the fifth floor'." |
| Result | "Lesson complete, 2/3" | "Gig complete! +32 XP · 3 words saved to your chip." |
| Level up | "Level 7 reached" | "Lv 7 · Elite Merc. Media Tower is now open." |
| Birdie limit | "AI quota exceeded" | "Birdie's battery is empty. She is back in 18 minutes." |
| Review reminder | "12 words due for review" | "12 saved words are decaying. Repair them in the sim room." |
| Mock test start | "Start full test" | "NEXUS Tower. No Birdie, no replays. Ready?" |

**Writing rules**

1. **Story text must never hide the learning fact.** Always show the TOEIC part, the score, the XP and the real reason for a wrong answer.
2. **English level of UI and story text: CEFR A2–B1**, short sentences. Learning content follows real TOEIC level. Avoid heavy slang; a few setting words (gig, fixer, corpo) are explained the first time they appear.
3. **Encouraging, never punishing:** NEXUS is cold, but the game is kind. Wrong answers give +0 XP, never minus XP; they lead to an explanation and a retry.
4. **No violence:** mercenaries take gigs (jobs), not fights. Ranks are titles, not weapons.
5. **Vietnamese help** (open question in ui-design.md): if added, only for UI and explanations, never inside the questions.

---

## 9. Rules for AI Characters

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

These rules are input for the Technical lead's AI feature design and for the NPC system prompts.

1. **Stay in character and in the gig.** An NPC talks only about its sector and the gig topic. Off-topic requests are answered in character: "I only know the night market, but Birdie might help you!"
2. **Questions come from the bank, not from the AI.** The AI writes the dialogue around a reviewed question so answers are always correct (survey finding: PREP's AI questions felt unnatural).
3. **Match TOEIC language:** business and daily English, the host's accent, natural speed with a "slow" option. The cyberpunk setting stays in the frame text, not in the questions.
4. **Birdie never gives the answer first.** Order: clue → second clue → explanation after the answer is locked.
5. **Quota is part of the story:** Birdie's limit is shown as her battery; the real limit comes from the AI budget.
6. **Safety:** NPCs refuse harmful or personal-data requests politely and in character, and never ask for personal information.

Example system prompt seed (Grace Lee):

```text
You are Grace Lee, the polite British receptionist of Skyline Corp in Night City, year 209X.
A rating system called NEXUS controls jobs. The learner is a New Arrival in the secret programme Operation 650.
Gig: "The Lost Booking" – a visitor's conference room booking is missing.
Speak B1–B2 business English in 1–3 short sentences. Stay in this gig.
The answer to the current question is: (D) She will find another room. Never say it directly.
```

---

## 10. Open Questions

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. **Names from an existing game:** "Night City", "Afterlife", "Netrunner" and "Solo" come from the *Cyberpunk* games (CD PROJEKT RED / R. Talsorian Games). This is fine for a class prototype, but a public release should use our own names (e.g. a different city name). Does the group keep them for now?
2. **Art style:** resolved for the prototype. The story screens now show a neon Night City drawn in code (design v0.6). Still open: character animation (idle, walk) and the production art for Phaser and Tiled (keep drawing in code, or make or obtain a CC0 neon tileset). See [Graphic Assets](../ui-design/graphic-assets.md), A8b and A9.
3. **Lv 10 rule:** does Lv 10 need both 7,500 XP and a full mock ≥ 650 (this proposal), or only the XP?
4. **Placement and levels:** should a high placement score let a learner skip early sectors (fast track), or does everyone start at Lv 1 and only the NEXUS rating changes?
5. Five gigs per sector (35 gigs + 7 trials) is the full story. Which sectors are in scope for this course (MVP)?
6. Should the AI NPC dialogue be generated live, or generated once and reviewed before release (cheaper and safer)?
7. Who writes the gig content: one content owner, or each member for the sectors of their functional group?
