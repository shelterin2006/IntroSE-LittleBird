# UI Design – Wireframes and Mockups

> **Project:** Little Bird – Virtual World English Learning Platform
> **Version:** 0.8 (sectors follow TOEIC Parts with data-driven level locks; UI–Tech handoff added) · **Date:** 2026-12-01

---

## 1. Purpose and Scope

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

This document describes the UI design of Little Bird (Operation 650, neon Night City): the screen map, the main user flow, the design system, and the wireframes and mockups of the 11 story screens.

- **Product scope:** a web application that helps Vietnamese learners reach **TOEIC Listening & Reading 650+** by exploring a virtual world, talking with AI characters (NPCs), and answering TOEIC-style questions.
- **Platform:** desktop web first (1280 × 800 frames). Mobile layouts will be designed after the desktop flow is approved.
- **Fidelity:** wireframes (grayscale, art replaced by crossed placeholder boxes) define layout and behaviour; mockups (full colour) define the visual style.
- **Story:** names, characters and on-screen text follow [Story and World](../story/story-and-world.md).
- **Source of the design:** the HTML/CSS prototype [`src/client/public/prototype/story.html`](../../../src/client/public/prototype/story.html) is the "Figma-equivalent" design file. Mockups come from `story.html`, wireframes from `story.html?mode=wire`. Both are rendered from the same source, so they never drift apart.

### Assumptions

The requirements documents in `/docs/requirements/` are not written yet. This design is based on the Sprint 1 planning minutes and the existing app survey (PREP, Duolingo, Elsa). The following assumptions must be confirmed by the group:

1. One user type in this version: **Learner**. Admin / content-editor screens are out of scope.
2. The AI features are an **AI NPC** inside each scene and an **AI tutor chat ("Birdie")** with an hourly usage limit.
3. Each TOEIC Part (1–7) is one **training sector** of the world map, as in the code (`sectors.ts`). Sector locks come from a required level stored as data ([Map by level](map-by-level.md)).
4. The UI language is **English** (immersion). A Vietnamese UI option is an open question (Section 8).

---

## 2. Screen Map

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

```mermaid
flowchart TD
    L[01 Landing] --> O[02 Onboarding: hero & pact]
    O --> P[03 Placement test]
    P --> M[04 World map - hub]
    M --> Z[05 Sector page]
    Z --> S[06 Gig scene with AI NPC]
    M --> S
    S --> R[07 Gig complete]
    R --> S
    R --> M
    M <--> T[08 NEXUS Tower - mock test]
    M <--> H[09 Hero sheet]
    M <--> W[10 Words - Memory Chip]
    M <--> B[11 Birdie - AI tutor]
```

### Training sectors on the world map

The map has 7 training sectors, one per TOEIC Part, and NEXUS Tower for the NEXUS scan and later the mock tests. A sector or gig unlocks when the learner level (from EXP) reaches its `required_level`. The default values are decision D1 in the [UI–Tech handoff](ui-tech-handoff.md#9-decisions-needed-before-implementation). Locked, open, empty, current, done and unknown states, paths and the "level too low" texts are specified in **[map-by-level.md](map-by-level.md)**.

| Part | Sector | Host (AI NPC) | Skill |
| :--- | :--- | :--- | :--- |
| 1 | Night Market | Leo Martins | Listening |
| 2 | Pixel Alley | Nina Park | Listening |
| 3 | Dispatch Hub | Ava Reyes | Listening |
| 4 | Data Archive | Arthur Hale | Listening |
| 5 | Net Café | Rosa Duarte | Reading |
| 6 | Corpo Plaza | Grace Lee | Reading |
| 7 | Media Tower | Max Okafor | Reading |
| – | NEXUS Tower (Test area) | The Examiner | Both |

The placement test (NEXUS intake scan) can set a higher start level, so strong learners do not repeat easy content.

---

## 3. Main User Flow

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

```mermaid
sequenceDiagram
    actor U as Learner
    participant W as Web app
    participant AI as AI service
    U->>W: Create a hero and set target score (650) and exam date
    W->>U: Placement test (NEXUS intake scan)
    U->>W: Submit answers
    W->>U: Estimated score + world map with unlocked sectors
    U->>W: Start a gig (e.g. Corpo Plaza, Part 3)
    W->>AI: Generate NPC dialogue for the gig
    AI-->>W: Dialogue (checked against the question bank)
    W->>U: NPC speaks, learner answers TOEIC-style questions
    U->>AI: Ask Birdie "What does reservation mean?"
    AI-->>U: Clue + TOEIC tip (uses battery)
    W->>U: Result, explanations, XP, credits, streak, next gig
```

---

## 4. Design System

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

The full design system is in **[design-system.md](design-system.md)**: colour roles, type scale, spacing, frames, reusable components with their states, and the navigation flow (screen types, navigation states, keyboard keys, routes). Summary:

| Area | Rule |
| :--- | :--- |
| Colour | Role tokens only: action and reward yellow, Listening cyan, Reading purple, correct lime, NEXUS / boss / wrong red, streak magenta; dark neon world and near-black shell |
| Font | Shell: Jersey 10 (titles) + Nunito (text). World: VT323. Nunito and VT323 support Vietnamese; Jersey 10 does not and is used only for fixed English text and numbers |
| Components | Cards and buttons with cut corners, dark glass HUD panels, all art drawn in code; one primary button per screen; correct / wrong always with a mark |
| Navigation | World map is the hub; top bar Map · Tower · Hero · Words · Birdie on hub screens only; leaving a scene or test asks for confirmation |

---

## 5. Story UI

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

This design turns the story in [Story and World](../story/story-and-world.md) into screens and adopts the app-shell patterns of Codédex (see [design-system.md, Section 1.1](design-system.md#11-learning-from-codédex)).
The pixel world is used for the map, scenes and characters; pages, lists and tests use a dark, readable shell.
Source: [`src/client/public/prototype/story.html`](../../../src/client/public/prototype/story.html), [`src/client/public/prototype/city.js`](../../../src/client/public/prototype/city.js) (art) and [`src/client/public/prototype/story.css`](../../../src/client/public/prototype/story.css) (tokens and components).

**Visual:** the world is a neon cyberpunk Night City at night, drawn entirely in code by `city.js` at ×3, with no image files: wet streets with neon reflections, rain, hover cars, and 8 sector buildings, each with its own neon colour and sign.
People, Birdie (a yellow scout drone) and all icons are drawn in code too.
The shell is a dark neon HUD: near-black cards and buttons with cut corners, dark glass panels, yellow primary action, cyan Listening, purple Reading.
Details: [design-system.md, Section 1.2](design-system.md#12-neon-night-city).

| # | Screen | Story moment | Codédex pattern used |
| :--- | :--- | :--- | :--- |
| 01 | Landing | "Operation 650" – in Night City, NEXUS decides your future | Hero banner + course cards (one per act) |
| 02 | Onboarding | Create your New Arrival, sign the Operation 650 pact (target score, NEXUS exam date, daily study time) | Step header, mascot bar |
| 03 | Placement test | City Gate · NEXUS intake scan by Officer Ben Carter, gate inspector | Exercise layout: story pane + work area + bottom bar |
| 04 | World map | Night City hub; locked sectors show a red "NEXUS LOCK · LV N REQUIRED" overlay | Top bar, sidebar cards, mascot bar |
| 05 | Sector page | Corpo Plaza (Lv 6): host Grace Lee, 5 gigs, Sector Trial, data shard reward | Course page: banner, numbered timeline, "???" locks, badges |
| 06 | Gig | "The Lost Booking" (Part 3): story pane, world view with dialogue, question | Exercise page: instructions, help accordion, bottom bar |
| 07 | Gig complete | Stars, XP, saved words added to the memory chip, answer review with Birdie | Result + review |
| 08 | NEXUS Tower | Full mock test with The Examiner, no Birdie, audio plays once | Minimal exam layout + question navigator |
| 09 | Hero sheet | Level and rank (Lv 6 Solo, 2,860 / 3,500 XP to Lv 7), cyberware chips = Parts 1–7, NEXUS rating, neon sign streak | Profile sidebar (level, progress, badges) |
| 10 | Sim Room · Memory Chip | Rook's sim room: saved words reviewed as Anki flip cards (front → Show Answer → back → Again / Hard / Good / Easy with next intervals) | Flashcard deck (Anki) |
| 11 | Birdie | AI tutor chat (scout drone) with a battery limit; clues, not answers | "Ask me anything" mascot |

### Design notes

- **Part 1 answer options are not printed** (screen 03): in the real TOEIC the four statements are only heard, so the UI shows A–D without text.
- **Exam mode stays plain** (screen 08): no Birdie, no replay, no world art except the NEXUS Tower icon, so the mock test feels like the real test.
- **Transcript unlocks after answering** (screen 06): in the story, the signal clears when you understand.
- **Every learning number stays visible** behind the story names: part number, accuracy, estimated score (NEXUS rating), XP and level, days to exam.
- **Level and score are separate**: level comes from XP (Training, Practice, Test); the NEXUS rating is the estimated TOEIC score. See [Story and World, Section 5](../story/story-and-world.md#5-story-structure).
- **Neon is an accent, not a background for text** (all screens): neon glow is a separate light pass in `city.js`, so text sits on dark surfaces and stays readable. Each sector has its own neon colour, but Listening is always cyan and Reading always purple.

---

## 6. Screens

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Each screen shows the wireframe and the mockup. The wireframe comes from `story.html?mode=wire` (grayscale, art replaced by crossed placeholder boxes); the mockup comes from `story.html`. Both come from the same source and are exported by `bash src/client/scripts/render-prototype-screens.sh`.

### 01 · Landing

"Operation 650": in Night City, NEXUS decides your future. A hero banner and one course card per act. One primary button starts the story.

| Wireframe | Mockup |
| :---: | :---: |
| ![Landing wireframe](images/wireframe-01-landing.png) | ![Landing mockup](images/story-01-landing.png) |

### 02 · Onboarding

The learner creates a New Arrival (avatar and name) and signs the Operation 650 pact: target score, NEXUS exam date and daily study time. A step header shows the progress.

| Wireframe | Mockup |
| :---: | :---: |
| ![Onboarding wireframe](images/wireframe-02-onboarding.png) | ![Onboarding mockup](images/story-02-onboarding.png) |

### 03 · Placement test

The NEXUS intake scan at the City Gate, run by Officer Ben Carter. Story pane on the left, the question on the right, a bottom bar with the timer. Part 1 statements are audio-only.

| Wireframe | Mockup |
| :---: | :---: |
| ![Placement wireframe](images/wireframe-03-placement.png) | ![Placement mockup](images/story-03-placement.png) |

### 04 · World map

The Night City hub. Each sector has a name plate and a chip (`c/t`, `DONE`, `NO GIGS` or `LV N`); locked sectors show the red "NEXUS LOCK · LV N REQUIRED" overlay. The top bar, sidebar cards and the Birdie bar sit around the map. States and interactions: [map-by-level.md](map-by-level.md).

| Wireframe | Mockup |
| :---: | :---: |
| ![World map wireframe](images/wireframe-04-world-map.png) | ![World map mockup](images/story-04-world-map.png) |

### 05 · Sector page

Corpo Plaza (Lv 6): host Grace Lee, a numbered timeline of 5 gigs, the Sector Trial and the data shard reward. Locked gigs show "???".

| Wireframe | Mockup |
| :---: | :---: |
| ![Sector page wireframe](images/wireframe-05-zone.png) | ![Sector page mockup](images/story-05-zone.png) |

### 06 · Gig scene

"The Lost Booking" (Part 3). Story pane and help on the left; the world view with the NPC dialogue and the question on the right; a bottom bar with XP and "Lock answer".

| Wireframe | Mockup |
| :---: | :---: |
| ![Scene wireframe](images/wireframe-06-scene.png) | ![Scene mockup](images/story-06-scene.png) |

### 07 · Gig complete

Stars, XP and saved words added to the memory chip. The answer review shows Birdie's explanation for each wrong answer.

| Wireframe | Mockup |
| :---: | :---: |
| ![Result wireframe](images/wireframe-07-result.png) | ![Result mockup](images/story-07-result.png) |

### 08 · NEXUS Tower

The full mock test with The Examiner. No Birdie, audio plays once. A question navigator shows answered, flagged and current questions.

| Wireframe | Mockup |
| :---: | :---: |
| ![NEXUS Tower wireframe](images/wireframe-08-tower.png) | ![NEXUS Tower mockup](images/story-08-tower.png) |

### 09 · Hero sheet

Level and rank (Lv 6 Solo, 2,860 / 3,500 XP to Lv 7), cyberware chips for Parts 1–7, the NEXUS rating (estimated score) and the neon sign streak.

| Wireframe | Mockup |
| :---: | :---: |
| ![Hero sheet wireframe](images/wireframe-09-hero.png) | ![Hero sheet mockup](images/story-09-hero.png) |

### 10 · Words (Sim Room · Memory Chip)

Rook's sim room. Saved words are reviewed as Anki flip cards: front, Show Answer, back, then Again / Hard / Good / Easy with the next intervals.

| Wireframe | Mockup |
| :---: | :---: |
| ![Words wireframe](images/wireframe-10-words.png) | ![Words mockup](images/story-10-words.png) |

### 11 · Birdie

The AI tutor chat with Birdie, the scout drone. A battery shows the usage limit. Birdie gives clues, not answers.

| Wireframe | Mockup |
| :---: | :---: |
| ![Birdie wireframe](images/wireframe-11-birdie.png) | ![Birdie mockup](images/story-11-birdie.png) |

---

## 7. Design Decisions from the App Survey

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

| Observation in existing apps | Decision in Little Bird |
| :--- | :--- |
| PREP organises learning by target score and placement test | Onboarding asks for a target score and runs a placement test before the map |
| PREP practice is grouped by TOEIC question type | TOEIC parts are practised as gigs inside the sectors |
| PREP relies on long lecture videos, which users find boring | No lecture videos: learning happens inside scenes with NPCs |
| PREP's AI tutor limits questions per hour | Birdie shows the remaining hourly quota on screen |
| PREP's AI-generated questions are reported as unnatural | AI generates dialogue only; questions follow the real TOEIC format and are reviewed |
| PREP has little gamification | Gigs, XP, credits, streaks, and unlockable sectors |
| PREP hides sign-up behind "Start learning" | One clear "Start" button on the landing page leads straight to onboarding |

---

## 8. Open Questions

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. Should the UI also be available in Vietnamese for learners below ~450?
2. Is the world a map with gig screens, or the walkable map (Phaser) for everything? This affects effort and the tech stack (Technical lead).
3. ~~Unlock rules for sectors: strict level order, or free choice after the placement test?~~ Moved to decision D1 in the [UI–Tech handoff](ui-tech-handoff.md#9-decisions-needed-before-implementation).
4. Which text-to-speech and chat models will be used, and what is the real hourly quota?
5. Is an admin / content-review screen needed in this course scope?
6. Mobile layout: required for the course, or a later sprint?

---

## 9. How to View and Update the Design

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

- **Run:** `cd src/client && npm ci && npm run dev`, then open <http://127.0.0.1:5173/prototype/story.html> (or the **Learner prototype** link in the admin app header). The page also opens directly from the file system.
- **View:** open `src/client/public/prototype/story.html` in a browser for the mockups; add `?mode=wire` for the wireframes. Add `?screen=world-map` to the address to see one screen.
- **Click-through prototype:** open `src/client/public/prototype/play.html` (same as `story.html?play`). One screen at a time; buttons navigate and the gig can be played with real rules:
  pick A–D (keys A–D, Enter to lock), Birdie's clue (+5 XP instead of +10, uses 1 battery), explanation after a wrong answer (+2 XP), gig finished (+10 XP), result computed from your answers.
  Listening audio uses the browser's speech synthesis (Replay, Replay slowly, placement statements, Memory Chip words).
  Memory Chip ratings give +8 XP per due word and +10 for the deck; Birdie chat uses 1 battery per message; the mock test has a live timer, flags and the question navigator.
  Logic lives in `src/client/public/prototype/play.js`; nothing is saved between page loads.
- **Walkable Night City (Phaser 4):** in the click-through prototype the World map is a real 2D game (`src/client/public/prototype/game.js`, Phaser 4.2.1 from the npm package, served at `/prototype/vendor/phaser.min.js` by the Vite dev server and build; opening the HTML file directly from disk has no Phaser, so the map stays a static picture).
  Walk with WASD or the arrow keys (physical keys, so Vietnamese input methods such as Telex do not block them), or click the street to walk there; the camera follows, buildings, vending machines and NPCs block movement.
  Press **E** near people, doors and machines, or click them to walk up and use them: Grace starts the gig, Rook explains the gig board and XP rules, Kira asks a Part 2 question and Jax a Part 1 question (+10 XP on the first try),
  Leo teaches "on special" (saved word), vending machines sell Focus for 20 credits, sector doors use the same lock rules as the map tags. Walk over data shards to save words and get credits. **B** asks Birdie for a tip.
- **Animated city:** neon signs flicker on and off, some windows switch off and on, hover cars drive both streets (they pass behind the NEXUS Tower), rain falls, people breathe, blink and look around, four citizens walk the sidewalks (talk to them and they stop), NPCs bob while they talk.
- **Words = Rook's Sim Room (Practice), simple Anki flip cards:** the Words tab, the pink AFTERLIFE door on the street and Rook's gig board all open the same screen: no walking, just the **Memory Chip deck**.
  The card front shows the word (audio plays); **Show Answer** (Space, or click the card) flips it to the back: meaning, Vietnamese, the example sentence from the story and the word family.
  Then **Again / Hard / Good / Easy** (1–4, Space = Good) with the next interval above each button (e.g. <10m · 4d · 8d · 10d, SM-2 style). Again brings the card back after two cards (learning steps <1m · <6m · 1d · 4d).
  The Anki counts (new · learning · to review) and "+XP today" sit in the header; at the end: "Congratulations! You have finished this deck for now."
  XP: +8 per due card answered Hard / Good / Easy, Again +0, +10 when the deck is done. "Back to the street" returns to the map.
- **One full lesson:** "The Lost Booking" (Continue on the map, Grace at Corpo Plaza, or the sector page) now runs as a lesson: Step 1 Learn 3 key phrases (tap to hear and see the meaning) → Step 2 Listen to the whole conversation (speech audio, subtitles off by default, the speaking character bobs in the scene) → Step 3 Answer 3 questions → Result.
- **Superdesign:** the 11 screens and the click-through version ("00 Click-through prototype") are on the project canvas [Little Bird – Operation 650 (Night City UI)](https://superdesign.dev/teams/af9413cd-8af5-4799-9cfb-1ffd6ea7306e/projects/321e6622-905e-4158-80e5-60f57e6d9fce). They are imported copies: after changing the prototype, export and import again.
- **Update:** edit `src/client/public/prototype/story.css` (tokens and components) and `src/client/public/prototype/city.js` (pixel art). Wireframe mode re-maps the same tokens to grayscale.
- **Re-export images:** run `bash src/client/scripts/render-prototype-screens.sh` (needs Google Chrome). It exports the 11 mockups (`images/story-NN-<id>.png`) and the 11 wireframes (`images/wireframe-NN-<id>.png`), and overwrites the PNG files in `images/`.
- **Figma:** if the group decides to move to Figma, the screens can be imported with an HTML-to-Figma plugin, and the Figma link will be added here.
