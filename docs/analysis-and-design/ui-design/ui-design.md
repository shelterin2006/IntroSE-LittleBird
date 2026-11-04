# UI Design – Wireframes and Mockups

> **Project:** Little Bird – Virtual World English Learning Platform
> **Version:** 0.6 (draft for group review, story-based UI with a Codédex-style shell, neon Night City visual) · **Date:** 2026-11-04

---

## 1. Purpose and Scope

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

This document describes the first UI design of Little Bird: the screen map, the main user flow, the design system, and the wireframes and mockups of nine key screens.

- **Product scope:** a web application that helps Vietnamese learners reach **TOEIC Listening & Reading 650+** by exploring a virtual world, talking with AI characters (NPCs), and answering TOEIC-style questions.
- **Platform:** desktop web first (1280 × 800 frames). Mobile layouts will be designed after the desktop flow is approved.
- **Fidelity:** wireframes (grayscale, with numbered notes) define layout and behaviour; mockups (full colour) define the visual style.
- **Story:** names, characters and on-screen text follow [Story and World](../story/story-and-world.md).
- **Source of the design:** an HTML/CSS prototype in [`prototype/`](prototype/index.html) is the "Figma-equivalent" design file. Both wireframes and mockups are rendered from the same source, so they never drift apart.

### Assumptions

The requirements documents in `/docs/requirements/` are not written yet. This design is based on the Sprint 1 planning minutes and the existing app survey (PREP, Duolingo, Elsa). The following assumptions must be confirmed by the group:

1. One user type in this version: **Learner**. Admin / content-editor screens are out of scope.
2. The AI features are an **AI NPC** inside each scene and an **AI tutor chat ("Birdie")** with an hourly usage limit.
3. Each level (Lv 1–7) is one **training sector** of the world map; TOEIC parts are practised inside the sectors.
4. The UI language is **English** (immersion). A Vietnamese UI option is an open question (Section 9).

---

## 2. Screen Map

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

```mermaid
flowchart TD
    L[01 Landing page] --> A[02 Sign up / Log in]
    L --> P[04 Placement test]
    A --> O[03 Onboarding: goal & schedule]
    O --> P
    P --> M[05 World map - home]
    M --> S[06 Scene with AI NPC]
    S --> R[07 Scene result & AI feedback]
    R --> S
    R --> M
    M --> E[08 Exam Hall - mock test]
    E --> G[09 Progress dashboard]
    M --> G
    G --> M
```

### Training sectors on the world map

> Superseded: zones are no longer one TOEIC part each. The current map has 7 training sectors, one per level (Lv 1–7), and NEXUS Tower for tests (Lv 8–9). Sector N opens at Lv N. Full rules: [Story and World, Section 5](../story/story-and-world.md#5-story-structure).

| Lv | Sector | Host (AI NPC) | Unlock rule |
| :--- | :--- | :--- | :--- |
| 1 | Night Market | Leo Martins | Open from the start |
| 2 | Pixel Alley | Nina Park | Reach Lv 2 |
| 3 | Dispatch Hub | Ava Reyes | Reach Lv 3 |
| 4 | Data Archive | Arthur Hale | Reach Lv 4 |
| 5 | Net Café | Rosa Duarte | Reach Lv 5 |
| 6 | Corpo Plaza | Grace Lee | Reach Lv 6 |
| 7 | Media Tower | Max Okafor | Reach Lv 7 |
| 8–9 | NEXUS Tower (Test area) | The Examiner | Reach Lv 8 |

The placement test (NEXUS intake scan) can set a higher start level, so strong learners do not repeat easy content.

---

## 3. Main User Flow

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

```mermaid
sequenceDiagram
    actor U as Learner
    participant W as Web app
    participant AI as AI service
    U->>W: Sign up and set target score (650) and exam date
    W->>U: Placement test (about 20 questions, 15 minutes)
    U->>W: Submit answers
    W->>U: Estimated score + world map with unlocked zones
    U->>W: Enter a scene (e.g. Office, Part 3)
    W->>AI: Generate NPC dialogue for the scene
    AI-->>W: Dialogue (checked against the question bank)
    W->>U: NPC speaks, learner answers TOEIC-style questions
    U->>AI: Ask the tutor "What does reservation mean?"
    AI-->>U: Explanation + TOEIC tip (counted in hourly quota)
    W->>U: Result, explanations, XP, coins, streak, next scene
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

The v0.1 colours and fonts used by the base mockups in Section 5 (teal, Nunito, Inter) are **replaced** by this system. The base wireframes still define layout; see [design-system.md, Section 7](design-system.md#7-mapping-from-the-v01-base-design) for the token mapping.

---

## 5. Screens

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Each screen shows the wireframe (behaviour notes in yellow) and the mockup.

### 01 · Landing page
Explains the concept in one sentence and offers two entry points: sign up, or try the placement test first.

| Wireframe | Mockup |
| :---: | :---: |
| ![Landing wireframe](images/wireframe-01-landing.png) | ![Landing mockup](images/mockup-01-landing.png) |

### 02 · Sign up / Log in
One screen with two tabs. Google sign-in plus email. The "Sign up" label is explicit, because the PREP survey showed that a generic "Start learning" button hides the sign-up entry.

| Wireframe | Mockup |
| :---: | :---: |
| ![Auth wireframe](images/wireframe-02-auth.png) | ![Auth mockup](images/mockup-02-auth.png) |

### 03 · Onboarding – goal and schedule
Three steps: profile → target score and exam date → placement test. 650 is pre-selected as the recommended goal.

| Wireframe | Mockup |
| :---: | :---: |
| ![Onboarding wireframe](images/wireframe-03-onboarding.png) | ![Onboarding mockup](images/mockup-03-onboarding.png) |

### 04 · Placement test
About 20 questions across Parts 1–7, with a timer. Part 1 statements are audio-only, as in the real test.

| Wireframe | Mockup |
| :---: | :---: |
| ![Placement wireframe](images/wireframe-04-placement.png) | ![Placement mockup](images/mockup-04-placement.png) |

### 05 · World map (home)
The learning path drawn as a map. Each zone is one TOEIC part with a status: done, current, or locked. The side panel shows "Continue", daily quests, and the Exam Hall unlock progress.

| Wireframe | Mockup |
| :---: | :---: |
| ![World map wireframe](images/wireframe-05-world-map.png) | ![World map mockup](images/mockup-05-world-map.png) |

### 06 · Scene with AI NPC
The NPC speaks the conversation (text-to-speech). The learner answers TOEIC-style questions below. The AI tutor "Birdie" on the right knows the current scene and offers quick actions (explain a word, hint, slow replay). An hourly question limit controls API cost.

| Wireframe | Mockup |
| :---: | :---: |
| ![Scene wireframe](images/wireframe-06-scene.png) | ![Scene mockup](images/mockup-06-scene.png) |

### 07 · Scene result and AI feedback
Score, rewards and zone progress on the left. Answer review on the right: wrong answers open by default with an AI explanation, the audio timestamp, and the transcript. New words go to a review list.

| Wireframe | Mockup |
| :---: | :---: |
| ![Result wireframe](images/wireframe-07-result.png) | ![Result mockup](images/mockup-07-result.png) |

### 08 · Exam Hall – full mock test
Real test conditions: 200 questions, 120-minute timer, no AI tutor, no replay. An answer sheet shows answered, flagged and empty questions.

| Wireframe | Mockup |
| :---: | :---: |
| ![Mock test wireframe](images/wireframe-08-mock-test.png) | ![Mock test mockup](images/mockup-08-mock-test.png) |

### 09 · Progress dashboard
Estimated score vs. goal, study time, streak, mock test history, accuracy per TOEIC part, and "Focus next" links to the weakest zones.

| Wireframe | Mockup |
| :---: | :---: |
| ![Progress wireframe](images/wireframe-09-progress.png) | ![Progress mockup](images/mockup-09-progress.png) |

---

## 6. RPG Visual Direction (v0.3)

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

> History: this section describes the v0.3/v0.4 pixel-village style. The story screens now use the v0.6 neon Night City look (Section 7).

The visual style moves to a **16-bit pixel-art RPG**, as in a cosy village RPG. Layout and behaviour stay the same as Section 5; only the visual layer changes. The three core screens are redesigned first so the group can approve the direction before the other screens are converted.

### 6.1 Why pixel art

| Option | Decision |
| :--- | :--- |
| **A. 16-bit pixel art** (Stardew Valley, Pokémon style) | **Chosen.** Many free CC0 asset packs exist (Kenney, LPC, itch.io); runs well in a browser (e.g. Gather.town); easy to keep consistent. |
| B. Hand-drawn chibi 2D | Rejected for now: no consistent free asset set, high art cost. |
| C. Isometric 2.5D | Rejected for now: needs a game engine and much more effort. |

### 6.2 How RPG games build their UI

| Game | UI pattern we studied | What we take |
| :--- | :--- | :--- |
| **Stardew Valley** | Wooden / parchment frames built from tiles; the font sits on the same pixel grid as the sprites; the HUD is a few small widgets in the corners (clock, energy, toolbar), so the world fills the screen. | Tile-based 9-slice frames, corner HUD widgets, bottom toolbar. |
| **Pokémon (GBA / DS)** | A full-width text box at the bottom with 2–3 lines; a separate choice box at the right with a ▶ cursor; compact status cards. | Bottom dialogue box, choice menu with cursor. |
| **Fire Emblem / Stardew portraits** | A large character portrait in its own frame next to the text box; the speaker's name on a separate name plate. | Portrait frame and name ribbon. |
| **Sea of Stars** | A modern pixel RPG: a minimal HUD and readable text sizes, so the UI never competes with the art. | Few HUD elements, large text. |
| **Prodigy (education RPG)** | The questions are the "combat", but the question panel stays clean and readable. | Learning content always on a plain, high-contrast panel. |

Common rules across these games:

1. **One pixel scale.** All art (tiles, characters, frames, icons) is drawn at the same integer scale. Mixing sizes ("mixels") is the most visible amateur mistake.
2. **One artist, one palette.** Tiles, characters and UI come from one consistent set, so outlines and colours match.
3. **Frames are 9-slice tiles,** with fixed corners and stretched edges, not CSS boxes.
4. **The world is the screen.** UI floats on top in predictable places (corners, bottom, one side) instead of a website-like sidebar layout.
5. **Composed maps.** Roads use edge tiles (autotiling), and decorations are placed in clusters with purpose (fences, signs, flowers near doors), not scattered at random.
6. **One readable font** at large sizes, with high contrast.

### 6.3 Why the v0.2 attempt looked poor

| Problem in v0.2 | Rule broken | Fix in v0.3 |
| :--- | :--- | :--- |
| Characters at 2×, 4×, 5× and 10×; icons at 3–6× | One pixel scale | Everything at 3× (16 px → 48 px); portraits at 9× (an exact multiple) |
| Art drawn in code: noisy tiles, box-shaped houses, identical trees | One artist | Kenney CC0 packs: Tiny Town, Tiny Dungeon, UI Pack Pixel Adventure |
| Panels made of CSS shadows, plus two competing frame styles (parchment and blue) | 9-slice frames | One wood-and-parchment frame family from the UI pack, with a red ribbon for titles |
| Web-style top bar and fixed sidebar | The world is the screen | Full-screen map; corner widgets, a quest tracker and a bottom toolbar |
| Square-cornered roads, random trees and dark fog blocks | Composed maps | Road autotiles, forest border, hand-placed decorations, and a dashed "locked" overlay with a key |
| Press Start 2P at 9–11 px mixed with Inter | One readable font | VT323 only (supports Vietnamese), 20–34 px |

### 6.4 Style rules (v0.3)

- **Scale:** 1 art pixel = 3 screen pixels. Tiles are 48 px. Positions follow the 3 px grid.
- **Assets:** Kenney CC0 packs in `prototype/rpg/assets/` (licence file included). Only the companion bird, the hearts and the stars are drawn in code, in the same palette.
- **Frames:** cream panel (`tile_0010`), cream button (`tile_0049`), red primary button (`tile_0003`), brown inventory slot (`tile_0011`), red ribbon for titles (`tile_0083`–`0085`).
- **Font:** VT323 for everything. Body 22–24 px, dialogue 34 px, titles 28–34 px.
- **Readability:** questions, choices and explanations always sit on a cream panel with dark text.
- **Game layer mapped to learning data:**
  - Level = estimated TOEIC score ÷ 10 (Lv 54 ≈ 540; goal Lv 65 = 650). *Superseded: level is now XP-based (10 levels, 7,500 XP); see [Story and World, Section 5](../story/story-and-world.md#5-story-structure).*
  - XP comes from correct answers and quests. Hearts show daily energy.
  - Locked zones carry a key and a "LOCKED" overlay. The Exam Hall (mock test) is the "boss".
  - Learned words drop as "word scrolls" (loot) and go to the bag for spaced review.
- **Exam mode stays serious:** the mock test keeps the plain exam layout of Section 5 (screen 08). Only its start and end screens use the RPG style.

### 6.5 Screens

**RPG 01 · World map.** A village framed by forest. Each TOEIC part is a building with a name plate and a part chip (green = Listening, purple = Reading). A "!" marks the current quest. The HUD has a player card (top left), energy and coins (top right), a quest tracker (right) and a toolbar (bottom).

![RPG world map](images/rpg-mockup-01-world-map.png)

**RPG 02 · Scene with AI NPC.** The camera stays in the world and the edges are dimmed. Ms. Lee speaks in a bottom dialogue box with her portrait and name ribbon. The question appears as a choice menu with a cursor. Birdie gives a hint in a speech bubble; "Ask Birdie" shows the remaining hourly quota.

![RPG scene](images/rpg-mockup-02-scene.png)

**RPG 03 · Quest complete.** Stars, XP gain, level bar and word-scroll loot on the left. The "battle log" on the right is the answer review with Birdie's explanation.

![RPG result](images/rpg-mockup-03-result.png)

### 6.6 Next steps

1. The group approves or adjusts the RPG direction.
2. Add a character creation step to onboarding (appearance, outfit colour, name).
3. Convert the remaining screens: landing, auth, placement test intro, Exam Hall start/end, and progress as a "character sheet" (Parts 1–7 as stats, word-scroll inventory, badges).
4. The Technical lead decides whether the map is a static clickable image (HTML/CSS is enough) or a walkable world (needs Phaser or PixiJS).

---

## 7. Story UI (v0.6 – current direction)

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

This version turns the story in [Story and World](../story/story-and-world.md) into screens and adopts the app-shell patterns of Codédex (see [design-system.md, Section 1.1](design-system.md#11-version-05-learning-from-codédex)). The pixel world stays for the map, scenes and characters; pages, lists and tests use a dark, readable shell. Source: [`prototype/rpg/story.html`](prototype/rpg/story.html), [`prototype/rpg/city.js`](prototype/rpg/city.js) (art) and [`prototype/rpg/story.css`](prototype/rpg/story.css) (tokens and components).

**Visual (v0.6):** the world is a neon cyberpunk Night City at night, drawn entirely in code by `city.js` at ×3, with no image files: wet streets with neon reflections, rain, hover cars, and 8 sector buildings, each with its own neon colour and sign. People, Birdie (a yellow scout drone) and all icons are drawn in code too. The shell is a dark neon HUD: near-black cards and buttons with cut corners, dark glass panels, yellow primary action, cyan Listening, purple Reading. v0.5 showed the same screens in the v0.4 pixel style of Section 6 (history). Details: [design-system.md, Section 1.2](design-system.md#12-version-06-neon-night-city).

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

![Landing](images/story-01-landing.png)
![Onboarding](images/story-02-onboarding.png)
![Placement test](images/story-03-placement.png)
![World map](images/story-04-world-map.png)
![Zone page](images/story-05-zone.png)
![Scene](images/story-06-scene.png)
![Quest complete](images/story-07-result.png)
![NEXUS Tower](images/story-08-tower.png)
![Hero sheet](images/story-09-hero.png)
![Memory Chip](images/story-10-words.png)
![Birdie](images/story-11-birdie.png)

**Design notes**

- **Part 1 answer options are not printed** (screen 03): in the real TOEIC the four statements are only heard, so the UI shows A–D without text.
- **Exam mode stays plain** (screen 08): no Birdie, no replay, no world art except the NEXUS Tower icon, so the mock test feels like the real test.
- **Transcript unlocks after answering** (screen 06): in the story, the signal clears when you understand.
- **Every learning number stays visible** behind the story names: part number, accuracy, estimated score (NEXUS rating), XP and level, days to exam.
- **Level and score are separate**: level comes from XP (Training, Practice, Test); the NEXUS rating is the estimated TOEIC score. See [Story and World, Section 5](../story/story-and-world.md#5-story-structure).
- **Neon is an accent, not a background for text** (all screens): neon glow is a separate light pass in `city.js`, so text sits on dark surfaces and stays readable. Each sector has its own neon colour, but Listening is always cyan and Reading always purple.

---

## 8. Design Decisions from the App Survey

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

| Observation in existing apps | Decision in Little Bird |
| :--- | :--- |
| PREP organises learning by target score and placement test | Onboarding asks for a target score and runs a placement test before the map |
| PREP practice is grouped by TOEIC question type | Each TOEIC part is a zone with its own scenes |
| PREP relies on long lecture videos, which users find boring | No lecture videos: learning happens inside scenes with NPCs |
| PREP's AI tutor limits questions per hour | Birdie shows the remaining hourly quota on screen |
| PREP's AI-generated questions are reported as unnatural | AI generates dialogue only; questions follow the real TOEIC format and are reviewed |
| PREP has little gamification | Quests, XP, coins, streaks, and unlockable zones |
| PREP hides sign-up behind "Start learning" | Explicit "Sign up free" and "Log in" buttons |

---

## 9. Open Questions

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. Should the UI also be available in Vietnamese for learners below ~450?
2. Is the world a 2D map with scene screens (this design), or a walkable 2D/3D world? This affects effort and the tech stack (Technical lead).
3. Unlock rules for zones: strict order, or free choice after the placement test?
4. Which text-to-speech and chat models will be used, and what is the real hourly quota?
5. Is an admin / content-review screen needed in this course scope?
6. Mobile layout: required for the course, or a later sprint?

---

## 10. How to View and Update the Design

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

- **View:** open `prototype/rpg/story.html` (current v0.6 story UI), `prototype/rpg/index.html` (v0.4 full-pixel RPG, history), `prototype/rpg/design-system.html` (v0.4 tokens and components, history) or `prototype/index.html` (v0.1 base design) in a browser. Use the **Mockups / Wireframes** buttons in the top-right corner. Add `?screen=world-map` to the address to see one screen.
- **Click-through prototype:** open `prototype/rpg/play.html` (same as `story.html?play`). One screen at a time; buttons navigate and the gig can be played with real rules: pick A–D (keys A–D, Enter to lock), Birdie's clue (+5 XP instead of +10, uses 1 battery), explanation after a wrong answer (+2 XP), gig finished (+10 XP), result computed from your answers. Listening audio uses the browser's speech synthesis (Replay, Replay slowly, placement statements, Memory Chip words). Memory Chip ratings give +8 XP per repaired word and +10 for the session; Birdie chat uses 1 battery per message; the mock test has a live timer, flags and the question navigator. Logic lives in `prototype/rpg/play.js`; nothing is saved between page loads.
- **Walkable Night City (Phaser 4):** in the click-through prototype the World map is a real 2D game (`prototype/rpg/game.js`, Phaser 4.2.1 loaded from the jsDelivr CDN, so it needs internet). Walk with WASD or the arrow keys (physical keys, so Vietnamese input methods such as Telex do not block them), or click the street to walk there; the camera follows, buildings, vending machines and NPCs block movement. Press **E** near people, doors and machines, or click them to walk up and use them: Grace starts the gig, Rook explains the gig board and XP rules, Kira asks a Part 2 question and Jax a Part 1 question (+10 XP on the first try), Leo teaches "on special" (saved word), vending machines sell Focus for 20 credits, sector doors use the same lock rules as the map tags. Walk over data shards to save words and get credits. **B** asks Birdie for a tip.
- **Animated city:** neon signs flicker on and off, some windows switch off and on, hover cars drive both streets (they pass behind the NEXUS Tower), rain falls, people breathe, blink and look around, four citizens walk the sidewalks (talk to them and they stop), NPCs bob while they talk.
- **Words = Rook's Sim Room (Practice), simple Anki flip cards:** the Words tab, the pink AFTERLIFE door on the street and Rook's gig board all open the same screen: no walking, just the **Memory Chip deck**. The card front shows the word (audio plays); **Show Answer** (Space, or click the card) flips it to the back: meaning, Vietnamese, the example sentence from the story and the word family. Then **Again / Hard / Good / Easy** (1–4, Space = Good) with the next interval above each button (e.g. <10m · 4d · 8d · 10d, SM-2 style). Again brings the card back after two cards (learning steps <1m · <6m · 1d · 4d). The Anki counts (new · learning · to review) and "+XP today" sit in the header; at the end: "Congratulations! You have finished this deck for now." XP: +8 per due card answered Hard / Good / Easy, Again +0, +10 when the deck is done. "Back to the street" returns to the map.
- **One full lesson:** "The Lost Booking" (Continue on the map, Grace at Corpo Plaza, or the sector page) now runs as a lesson: Step 1 Learn 3 key phrases (tap to hear and see the meaning) → Step 2 Listen to the whole conversation (speech audio, subtitles off by default, the speaking character bobs in the scene) → Step 3 Answer 3 questions → Result.
- **Superdesign:** the 11 screens and the click-through version ("00 Click-through prototype") are on the project canvas [Little Bird – Operation 650 (Night City UI)](https://superdesign.dev/teams/af9413cd-8af5-4799-9cfb-1ffd6ea7306e/projects/321e6622-905e-4158-80e5-60f57e6d9fce). They are imported copies: after changing the prototype, export and import again.
- **Update:** for the story UI, edit `prototype/rpg/story.css` (tokens and components) and `prototype/rpg/city.js` (pixel art). For the v0.1 base design, edit `prototype/index.html` (layout) or `prototype/styles.css` (design tokens). Wireframe mode re-maps the same tokens to grayscale.
- **Re-export images:** run `bash prototype/render-screens.sh` (needs Google Chrome). It exports the base mockups, the wireframes and the RPG mockups, and overwrites the PNG files in `images/`.
- **Figma:** if the group decides to move to Figma, the screens can be imported with an HTML-to-Figma plugin, and the Figma link will be added here.
