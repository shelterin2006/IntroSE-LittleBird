# Design System – Colours, Type, Components and Navigation

> **Project:** Little Bird – Virtual World English Learning Platform
> **Version:** 0.6 (draft for group review, neon Night City) · **Date:** 2026-11-04
> **Related:** [UI Design – Wireframes and Mockups](ui-design.md) · [Story and World](../story/story-and-world.md)

---

## 1. Purpose and Principles

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

This document is the single source of truth for how every Little Bird screen looks and how learners move between screens. Designers use it to draw new screens; developers use it to build them with the same names.

- **Source of truth in code:** the current (v0.6) design lives in [`prototype/rpg/story.css`](prototype/rpg/story.css) (tokens, shell components, world-layer HUD panels) and [`prototype/rpg/city.js`](prototype/rpg/city.js) (all pixel art: map, buildings, people, icons). [`prototype/rpg/rpg.css`](prototype/rpg/rpg.css) and the component sheet [`prototype/rpg/design-system.html`](prototype/rpg/design-system.html) stay as the v0.4 world-layer reference (history).
- **Scope:** it replaces the colour and font tables of the v0.1 base design (see Section 7 for the mapping). The base wireframes still define layout.

Five principles guide every decision:

1. **Two layers.** The pixel **world** (map, scenes, characters, in-game documents) is a neon Night City drawn in code, with dark glass HUD panels. The **app shell** around it (navigation, pages, lists, tests) uses near-black cards with cut corners, like Codédex.
2. **Learning content is always readable.** Questions, answers and explanations sit on a dark card with light text (Nunito ≥ 16 px, VT323 ≥ 24 px). Neon glow is only an accent, never behind text.
3. **One meaning, one colour.** Cyan is always Listening, purple is always Reading, yellow (gold) is always the primary action or a reward, lime is correct, red is NEXUS, boss or wrong, magenta is the streak. Colour is never the only signal.
4. **One pixel grid.** All art uses one scale (1 art pixel = 3 screen pixels) and one palette, drawn by one renderer (`city.js`).
5. **One clear next step.** Each screen has at most one primary (yellow) button.

### 1.1 Version 0.5: learning from Codédex

[Codédex](https://www.codedex.io/) wraps pixel art in a calm, dark web shell. We studied its home, course and exercise pages and adopted the patterns below. They change some v0.4 rules; where this section and older text disagree, this section wins.

| Codédex pattern | Little Bird v0.5 rule |
| :--- | :--- |
| Pixel art only in banners and illustrations; pages are dark cards | **World layer** = pixel art drawn in code (`city.js`) + dark glass HUD panels (`story.css`). **Shell layer** = near-black cards with a 1 px border and cut corners (`story.css`). v0.5 used night-blue cards with a 4 px bottom edge. |
| Pixel display font for titles, clean sans for reading | **Jersey 10** for titles, numbers and buttons; **Nunito** for body text, questions and passages (Nunito supports Vietnamese; Jersey 10 does not, so it is limited to fixed English text and numbers, see [Graphic Assets, Section 5](graphic-assets.md#5-font-issue-found-jersey-10-has-no-vietnamese)). **VT323** stays for text inside the world (dialogue box, zone tags, contract). Long TOEIC Part 7 passages cannot be read comfortably in a pixel font. |
| One bright yellow call-to-action with a darker bottom edge | **Primary action is gold** (`--sh-gold` `#FCEE0A`, "cyber yellow", dark text). Red means only NEXUS, boss and wrong; the streak is magenta. Secondary buttons are cyan outlines; locked ones show "???". |
| Course page = banner + numbered chapter timeline + sidebar (progress, badges, help) | **Sector page** = sector banner with its host + gig timeline + Sector Trial + reward; sidebar with sector progress, cyberware chips and Birdie. |
| Exercise page = story/instructions pane + workspace + bottom bar (Back / Next, XP) | **Scene page** = story and task pane (left) + world view with dialogue and the question (right) + bottom bar (scene number, XP, Lock answer). |
| Locked exercises shown as "???" and badges as silhouettes | Locked gigs show "???"; cyberware chips still locked by NEXUS show as grey silhouettes. |
| Mascot with "Ask me anything" | **Birdie bar** on hub pages opens the AI tutor (Birdie, the scout drone). |
| Top navigation bar | **Top bar** replaces the v0.4 bottom toolbar: Map · Tower · Hero · Words · Birdie (Tower = NEXUS Tower), plus neon sign streak, credits, hearts (Focus) and the player chip. |

Shell tokens (in `prototype/rpg/story.css`):

| Token | Value | Use |
| :--- | :--- | :--- |
| `--sh-bg` / `--sh-bar` | `#07060F` / `#05040B` | Page background / top and bottom bars |
| `--sh-card` / `--sh-card-2` | `#0F0E1D` / `#17152B` | Cards / raised rows, pane headers, accordions |
| `--sh-line` | `#2A2850` | Borders |
| `--sh-text` / `--sh-muted` | `#EBEAFF` / `#8F8BB8` | Text / secondary text |
| `--sh-gold` | `#FCEE0A` ("cyber yellow") | The one primary action, current item, XP, rewards |
| `--sh-cyan` | `#00F0FF` | Listening, secondary buttons, HUD accents |
| `--sh-purple` | `#C04DFF` | Reading |
| `--sh-lime` | `#39FF9F` | Correct, done |
| `--sh-red` | `#FF3B5C` | NEXUS, boss, wrong |
| `--sh-magenta` | `#FF2A6D` | Streak (neon sign), Focus hearts |
| `--sh-lock` | `rgba(255,59,92,.16)` | NEXUS lock overlay on sectors and cyberware chips that are still locked ("NEXUS LOCK · LV N REQUIRED") |
| `--cut` | `10px` | Corner cut of cards and buttons |

### 1.2 Version 0.6: neon Night City

The story screens moved from the v0.4 pixel village to a neon cyberpunk city that matches [Story and World](../story/story-and-world.md). Layout, components and navigation stay the same; only the visual layer changed.

- **Art in code.** `city.js` replaces `world.js` on the story screens and draws everything at ×3 without image files: a 27 × 17-tile night map (wet streets, neon reflections, rain, hover cars), 8 sector buildings with their own neon colour and sign, people and icons (Section 2.4).
- **Neon HUD.** `story.css` is rewritten as a dark HUD (scoped to `.app`, so `rpg.css` pages keep their v0.4 look). Cards and buttons have cut corners; pills are square; meters glow.
- **Colour meanings.** Listening changed from green to **cyan**; Reading stays purple; correct is lime; wrong is red; the streak is magenta.
- **Fonts unchanged:** Jersey 10 (display), Nunito (body), VT323 (inside the world).

---

## 2. Design Tokens

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

![Design tokens](images/design-system-01-tokens.png)

*The token sheet shows the v0.4 world-layer tokens of `rpg.css` (history). The current v0.6 tokens are the shell tokens in Section 1.1.*

### 2.1 Colour roles

Pages and components use the **role** tokens, never raw hex values. The `--c-*` table below is the v0.4 world-layer palette in `rpg.css` (history; it was taken from the Kenney packs). The v0.6 story screens map the roles to the neon shell tokens: `--c-action` = `--sh-gold`, `--c-correct` = `--sh-lime`, `--c-wrong` = `--sh-red`; Listening = `--sh-cyan`, Reading = `--sh-purple`, streak = `--sh-magenta`.

| Role token | Hex | Used for | Never used for |
| :--- | :--- | :--- | :--- |
| `--c-text` | `#3E2731` | Text, outlines | – |
| `--c-muted` | `#7A5848` | Meta text, hints, captions | Questions, answers |
| `--c-surface` | `#F9E9C8` | Panels, fields, choice menu | – |
| `--c-selected` | `#EFD6A8` | Selected row, dividers | – |
| `--c-action` | `#C94B3C` → **v0.5: `#FFCF3F` gold** | The primary button, cursor | Decoration |
| `--c-listen` | `#3E8948` | TOEIC Listening (Parts 1–4): chips, bars | Reading content |
| `--c-read` | `#6B4FA0` | TOEIC Reading (Parts 5–7): chips, bars | Listening content |
| `--c-boss` | `#C94B3C` | Exam Hall, mock test | – |
| `--c-reward` | `#F4B41B` | XP, level, coins, "DONE" | Errors, warnings |
| `--c-correct` | `#3E8948` + `#D3ECB4` | Correct answer row and mark | – |
| `--c-wrong` | `#C94B3C` + `#F2C0B2` | Wrong answer row, field error | – |
| `--c-streak` | `#C94B3C` | Streak counter | – |
| `--shade` | `rgba(30,20,40,.62)` | Locked zones, dimmed world behind dialogs | – |
| `--night` | `#1F1A2B` | Page background outside the game frame | – |

**Rules**

- Correct and wrong are never shown by colour alone: the row also gets a **"+"** or **"x"** mark.
- Red appears in three roles (action, boss, wrong). They never compete on one screen: wrong marks only appear on review screens, where the primary button is "NEXT QUEST".
- Contrast (WCAG AA needs 4.5:1): text on surface 11.4:1, muted text on surface 5.3:1, text on correct / wrong rows 10.7:1 / 8.4:1, white on the red button 4.6:1.

### 2.2 Typography

Inside the world: **VT323** (Google Fonts, free, supports Vietnamese). In the app shell: **Jersey 10** for titles and **Nunito** for text (see Section 1.1). The scale below applies to the world layer.

| Token | Size | Used for |
| :--- | :--- | :--- |
| `--fs-xl` | 34 px | Dialogue line, screen title, player name |
| `--fs-lg` | 28 px | Buttons, answer choices, panel titles, ribbons |
| `--fs-md` | 24 px | Body text, lists, answer review (default) |
| `--fs-sm` | 20 px | Hints, meta text, toolbar labels, field labels |
| `--fs-xs` | 18 px | Chips and icon captions only |

Questions and answer options are never smaller than `--fs-md`. Utility classes `.t-xs` to `.t-xl` apply the scale.

### 2.3 Spacing and sizes

| Token | Value | Used for |
| :--- | :--- | :--- |
| `--s` | 3 px | One art pixel; outline width, button press offset |
| `--sp-1` … `--sp-5` | 6 / 12 / 18 / 24 / 36 px | Gaps and padding (`--sp-2` is the default gap) |
| `--tile` | 48 px | Map tile, icon, ribbon and tag height |
| `--control-h` | 54 px | Buttons and text fields |
| `--edge` | 12 px | Distance between HUD widgets and the screen edge |

### 2.4 Pixel scale and art

- Allowed scales: **×3** (world, icons, characters), **×6** (stars, small portraits), **×9** (dialogue portrait). Never ×2, ×4 or ×5, so pixels never have mixed sizes.
- **v0.6 (current):** all story-screen art is drawn in code by [`prototype/rpg/city.js`](prototype/rpg/city.js), in one neon palette, with no image files. Tile = 16 art px = 48 px.
  - **City:** the Night City map and 8 sector buildings (Night Market, Pixel Alley, Corpo Plaza, Media Tower, NEXUS Tower, Dispatch Hub, Data Archive, Net Café); data in `SECTORS`. Neon glow is a separate light pass, so dark surfaces stay readable.
  - **People** (`<canvas data-person="key">`): one 16 × 16 body + hair style + face add-on (visor, glasses, cyber-eye implant) + a palette per character.
  - **Icons** (`<canvas data-art="name">`): see the icon list in Section 3.
- **v0.4 (history):** the RPG prototype (`rpg/index.html`, `world.js`) uses the Kenney CC0 packs Tiny Town, Tiny Dungeon and UI Pack Pixel Adventure (`prototype/rpg/assets/`, licence included). These packs are not used by the current design.

### 2.5 Frames

**v0.6 (current):** world-layer frames are dark glass HUD panels in `story.css`, not image tiles.

| Class | Look | Used for |
| :--- | :--- | :--- |
| `.panel` | Dark glass, 1 px cyan border, scanlines | Every world-layer box: HUD, dialogue, choices, dialogs |
| `.panel-ornate` + `.pbg` | 2 px cyan border on dark city blue (`#0C1830`) | Character portraits only |
| `.slot` | Dark slot, 1 px border | Inventory and toolbar slots |
| `.ribbon` | Yellow angled tag, dark text | Speaker names, panel titles |
| `.sector-tag` | Dark glass with the sector's neon border | Sector name plates on the map |

**v0.4 (history):** in `rpg.css` every box is a 16 px tile from the Kenney UI pack (9-slice), stretched with CSS `border-image` so corners keep their pixels.

| Class | Tile | Used for |
| :--- | :--- | :--- |
| `.panel` | `tile_0010` | Every content box: HUD, quests, dialogue, choices, dialogs |
| `.slot` / `.slot-on` | `tile_0011` / `tile_0010` | Inventory and toolbar slots (off / current) |
| `.panel-ornate` | `tile_0017` | Character portraits only |
| `.ribbon` | `tile_0083`–`0085` | Panel titles and speaker names |
| `.tag` | `tile_0049` | Zone name plates on the map |

---

## 3. Reusable Components

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

![Components](images/design-system-02-components.png)

*The component sheet shows the v0.4 world-layer look (`rpg.css`, history). On the story screens (v0.6) `story.css` restyles the world-layer components as dark glass HUD parts, and the shell components below use cut corners and neon accents.*

| Component | Class | States | Rules | Screens |
| :--- | :--- | :--- | :--- | :--- |
| Primary button (v0.4) | `.btn-red` | default, hover, pressed, disabled | One per screen; the "next step". Story screens use the shell button `.cb.gold` | – |
| Secondary button (v0.4) | `.btn` | default, hover, pressed, disabled | Replay, slow, back, cancel. Story screens use the shell button `.cb` | – |
| Disabled button | `.is-disabled` / `.cb.locked` | – | Label says why (e.g. "LOCKED" or "???"); v0.6: dim outline, grey text | Locked zones, quota used up |
| Close button | `.btn-close` | default, hover | Top-right corner of a dialog; same as Esc | Dialogs, Birdie chat |
| Text field | `.field` + `.field-label` | default, focus, error | Label above; error text below in red | Auth, onboarding |
| Answer choice | `.choice` | default, selected, correct, wrong | Cursor ▶ on the selected row; correct / wrong only after locking, never in exam mode | Scene, placement, Library |
| Chip | `.chip.listen/.read/.boss/.done` / `.chip.lv` | – | TOEIC part, boss, done, level. v0.6: `LVn` chip in the sector's neon colour, `DONE` in lime | Map, quests, review |
| Progress bar (v0.4) | `.bar` / `.green` / `.purple` | – | Gold = XP, green = Listening, purple = Reading. Replaced by the shell meter on the story screens | – |
| Checkbox | `.box` / `.on` | off, on | Daily quests | Map |
| Answer mark | `.mark.ok` / `.bad` | – | "+" correct, "x" wrong | Review, choices |
| Ribbon title / speaker tag | `.ribbon` | – | Max 3 words, upper case. v0.6: yellow angled tag with dark text | Panels, speaker name |
| Sector tag | `.sector-tag` + `.chip.lv` | open, current, done, locked | Dark glass with the sector's neon border, name + `LVn` chip (+ `DONE`); the current sector has a yellow "!" marker (`.marker`) | Map |
| NEXUS lock | `.lock` + `padlock` icon | – | Red scan-line overlay (`--sh-lock`) with a red border: "NEXUS LOCK / LV N REQUIRED" | Map, locked sectors |
| Portrait | `.panel-ornate` + `<canvas data-person>` | – | Cyan-bordered frame on dark city blue (`.pbg`); person at ×6 or ×9 | Dialogue, Hero, placement |
| Speech bubble | `.bubble` | – | Birdie hints, max 2 lines | Scene |
| Inventory slot | `.slot` | filled, empty | One item per slot, caption below; v0.6: dark slot | Result, Words, Hero |
| Icon | `<canvas data-art="name">` | – | Drawn by `city.js` at ×3 (or `data-scale`): `bird` (Birdie, yellow scout drone), `heart` / `heartEmpty` (Focus, magenta), `star`, `credit`, `neon` (streak sign), `tower` (NEXUS Tower), `shard` (data shard), `memory` (saved word), `marker`, `padlock`, `chip1`–`chip7` (cyberware chips = TOEIC Parts 1–7: Listening chips cyan, Reading chips purple, each with its own glyph) | All screens |
| **Shell:** card | `.card` | – | Near-black, 1 px border, cut corners (`--cut`), cyan corner bracket; title in Jersey 10 | All shell pages |
| **Shell:** button | `.cb` / `.cb.gold` / `.cb.locked` | default, pressed, locked ("???") | Angled cut corners. Gold = the one primary action (solid yellow, dark text); default = cyan outline; locked = dim "???" | All shell pages |
| **Shell:** pill | `.pill.listen/.read/.boss/.gold` | – | Square corners; Listening cyan, Reading purple, boss red, gold yellow. Part, act, rank, counters | All shell pages |
| **Shell:** meter | `.meter` / `.green` / `.cyan` / `.purple` / `.grey` | – | 8 px with a neon glow. Yellow = XP, lime = progress, cyan = Listening, purple = Reading, grey = data decay (word needs review) | Progress, words |
| **Shell:** answer option | `.opt` | default, selected, correct, wrong | Key box A–D; Nunito text; selected yellow, correct lime, wrong red | Scene, placement, Tower, review |
| **Shell:** chapter timeline | `.timeline` + `.step` + `.dot` | done, now, locked, trial | Numbered square dots on a line: done lime, now yellow glow, trial red | Zone page |
| **Shell:** pact choice | `.choice-chip` / `.on` | default, selected | Dark chip; selected = yellow | Onboarding |
| **Shell:** lesson layout | `.split` + `.pane` + `.bottombar` | – | Story pane left, work right, bar at the bottom | Scene, placement |
| **Shell:** audio player | `.audio` | playing, played | "plays once" in tests | Placement, Tower |
| **Shell:** Birdie bar | `.birdie-bar` | – | Mascot + one line + "Ask Birdie" | Hub pages |
| **Shell:** question navigator | `.qgrid` | answered, flagged, current | 10 × 10 grid per floor | Tower |
| Toolbar (v0.4) | `.toolbar` + `.tool` | current, other | Replaced by the shell top bar in v0.5 | – |
| HUD card | `.hud-card`, `.hud-res` | – | Top-left player, top-right resources | Hub screens |
| Dialogue box | `.dialogue` + `.portrait` + `.speaker` | typing, waiting (▼) | Bottom of the screen, full width | Scene |
| Confirm dialog | `.overlay` + `.modal` | – | Ribbon title, safe button left, primary right | Leave scene, quit test |

**Interaction states**

- **Hover:** frames get 8 % brighter. **Pressed:** the button moves down 3 px (one art pixel).
- **Keyboard focus:** a 3 px dashed outline, always visible. Every action can be done with the keyboard.
- **Disabled:** dim outline and grey text (v0.4: steel frame). Never hide an action the learner will unlock later; show it disabled with the reason.

---

## 4. Navigation Flow

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 4.1 Structure: hub and spokes

The world map is the hub. Learners always come back to it, and the top bar is the only global menu.

```mermaid
flowchart LR
    subgraph Entry
        L[Landing] --> A[Sign up / Log in]
        A --> O[Onboarding: goal, date, hero]
        O --> P[Placement test]
    end
    P --> M((World map - hub))
    A -. returning learner .-> M

    subgraph Top bar destinations
        M <--> EX[EXAM: Exam Hall]
        M <--> H[HERO: progress sheet]
        M <--> W[WORDS: word scrolls review]
        M <--> B[BIRDIE: AI tutor chat]
    end

    M --> S[Scene with AI NPC]
    S --> R[Quest complete]
    R -- NEXT QUEST --> S
    R -- MAP --> M
    EX --> T[Mock test]
    T --> TR[Test result]
    TR --> H
    TR --> M
```

### 4.2 Screen types

Every screen belongs to one of four types. The type decides which global UI is visible.

| Type | Screens | HUD | Top bar | How to leave |
| :--- | :--- | :--- | :--- | :--- |
| **Hub** | World map, Hero, Words, Birdie, Exam Hall lobby | Yes | Yes | Top bar |
| **Focus** | Scene with AI NPC | Scene title + progress + hearts | No | Esc → "Leave scene?" dialog (progress is saved) |
| **Test** | Placement test, mock test | Timer + question number only | No | Esc → "Quit test?" dialog (test is not scored) |
| **Result** | Quest complete, test result | No | No | Buttons: secondary "MAP", primary "NEXT" |

Entry screens (landing, auth, onboarding) use a reduced top bar without navigation.

### 4.3 Navigation states

```mermaid
stateDiagram-v2
    [*] --> Hub
    Hub --> Focus: enter zone
    Focus --> Confirm: Esc / close
    Confirm --> Focus: STAY
    Confirm --> Hub: LEAVE (progress saved)
    Focus --> Result: last question answered
    Result --> Focus: NEXT QUEST
    Result --> Hub: MAP
    Hub --> Test: start mock test
    Test --> ConfirmQuit: Esc
    ConfirmQuit --> Test: STAY
    ConfirmQuit --> Hub: QUIT (not scored)
    Test --> Result: time up / submit
```

### 4.4 Navigation rules

1. **Map is home.** Logging in opens the map; every result screen offers "MAP".
2. **Primary button = continue learning.** On the map it opens the current quest; on a result it opens the next quest.
3. **Never lose progress silently.** Leaving a scene or a test always asks for confirmation and says what is kept.
4. **Full top bar only on hub screens.** Scenes and tests show a reduced bar (breadcrumb, progress, Leave / Quit), so learners stay focused and cannot leave by accident.
5. **Locked is visible.** Locked sectors stay on the map under the red NEXUS lock overlay with a padlock and their unlock rule ("LV N REQUIRED").
6. **Same keys everywhere.**

| Key | Action |
| :--- | :--- |
| `1`–`5` | Top bar destinations (hub screens) |
| `A`–`D` or `↑` `↓` | Move the answer cursor |
| `Enter` / `Space` | Confirm / next line of dialogue |
| `R` | Replay audio (not in exam mode) |
| `Esc` | Close dialog, or open the leave / quit dialog |

### 4.5 Routes (proposal for the Technical lead)

| Route | Screen | Type |
| :--- | :--- | :--- |
| `/` | Landing | Entry |
| `/login`, `/signup` | Auth | Entry |
| `/onboarding` | Goal, exam date, hero | Entry |
| `/placement` | Placement test | Test |
| `/map` | World map | Hub |
| `/zone/:zoneId/scene/:sceneId` | Scene with AI NPC | Focus |
| `/zone/:zoneId/scene/:sceneId/result` | Quest complete | Result |
| `/exam`, `/exam/:testId`, `/exam/:testId/result` | Exam Hall, mock test, test result | Hub / Test / Result |
| `/hero`, `/words`, `/birdie` | Progress sheet, word review, AI tutor | Hub |

---

## 5. Applying the System to a New Screen

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. Choose the screen type (Section 4.2) and the layer (world or shell). They decide the top bar, frames and the exit path.
2. Build boxes only from the frames in Section 2.5 and components in Section 3.
3. Pick at most one primary button.
4. Colour only by role: Listening cyan, Reading purple, primary action and reward yellow, correct lime, wrong red, streak magenta.
5. Run the checklist below before the review.

**Consistency checklist**

- [ ] Fonts by layer: VT323 in the world; Jersey 10 + Nunito in the shell. Questions in Nunito ≥ 16 px or VT323 ≥ 24 px.
- [ ] No raw hex values or font sizes in the page; only tokens.
- [ ] All art at ×3, ×6 or ×9; no mixed pixel sizes.
- [ ] One primary button at most.
- [ ] Correct / wrong use a mark as well as a colour.
- [ ] Top bar matches the screen type.
- [ ] Leaving a scene or test asks for confirmation.
- [ ] Every action works with the keyboard and shows focus.

---

## 6. Open Questions

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. Should the "HERO" sheet and "WORDS" be one screen (inventory + stats) to keep the top bar at four items?
2. Should mobile move the top bar destinations to a bottom bar (thumb-friendly), with the quest panel in a drawer?
3. Routes in Section 4.5 depend on the front-end framework chosen by the Technical lead.

---

## 7. Mapping from the v0.1 Base Design

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

The nine base wireframes in [ui-design.md](ui-design.md) Section 5 keep their layout. When they are converted to the RPG style, their visual tokens change as follows. The v0.4 column is history (`rpg.css`); the story screens use the v0.6 column (`story.css`).

| v0.1 token / pattern | v0.4 replacement (history) | v0.6 (story screens) |
| :--- | :--- | :--- |
| `leaf` `#0F9D8A` (primary, Listening) | `--sh-gold` for buttons (v0.5), `--c-listen` for Listening | `--sh-gold` for buttons, `--sh-cyan` for Listening |
| `indigo` `#5B5BD6` (Reading, Exam Hall) | `--c-read` for Reading, `--c-boss` for Exam Hall | `--sh-purple` for Reading, `--sh-red` for NEXUS Tower and boss |
| `sun` `#FFC93C` (quests, highlights) | `--c-reward` | `--sh-gold` |
| `coral` `#FF7A59` (timer, streak) | `--c-streak` | `--sh-magenta` |
| `success` / `error` | `--c-correct` / `--c-wrong` + marks | `--sh-lime` / `--sh-red` + marks |
| Nunito + Inter | VT323 in the world; Jersey 10 + Nunito in the shell (v0.5) | Unchanged |
| White card, 16 px radius, soft shadow | `.panel` 9-slice frame | `.card` with cut corners; `.panel` dark glass in the world |
| Pill button with bottom shadow | `.btn` / `.btn-red` 9-slice, 3 px press | `.cb` / `.cb.gold` with angled cut corners |
| Top bar: World · Exam Hall · Progress | Top bar: Map · Tower · Hero · Words · Birdie (v0.5) | Unchanged |
| Feathers (points) | Coins and XP | Credits and XP |

---

## 8. How to Update

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

- Change a token or component in `prototype/rpg/story.css`, and pixel art (map, sectors, people, icons) in `prototype/rpg/city.js`; the story screens update together.
- Add any new component to `story.css` and to the table in Section 3. `rpg.css` and `design-system.html` are the v0.4 world-layer reference and are not extended.
- Re-export images with `bash prototype/render-screens.sh`; it writes `images/design-system-01-tokens.png` and `images/design-system-02-components.png` as well as the screens.
