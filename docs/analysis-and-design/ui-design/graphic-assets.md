# Graphic Assets – Sources, Licences and Integration

> **Project:** Little Bird – Virtual World English Learning Platform
> **Version:** 0.2 (draft for group review, neon Night City art drawn in code) · **Date:** 2026-11-04 · **Sprint:** 2
> **Related:** [Design System](design-system.md) · [Story and World](../story/story-and-world.md) · [Frontend Tech Stack](../decisions/frontend-tech-stack.md)

---

## 1. Purpose and Scope

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

This document answers Project Plan item 2.2 "Graphic assets": where the characters, map, environment, animation, UI art, fonts and audio come from, whether their licences allow our use, and how they plug into the frontend (React + Phaser 4, see [Frontend Tech Stack](../decisions/frontend-tech-stack.md)).

- **In scope:** visual assets, fonts, sound effects and background music.
- **Out of scope:** learning content (TOEIC questions, listening audio, NPC voices). These belong to Content Foundation (FG10) and Script design. Section 7 lists only the licence risks that affect both areas.

Rules carried over from the [Design System, Section 2.4](design-system.md#24-pixel-scale-and-art):

1. **One style, one palette.** v0.6: all prototype art is drawn in code in one neon palette by `prototype/rpg/city.js`, so pixel size, outline and colours match. (v0.4 history: world art came from Kenney's 16 px "Tiny" series.)
2. **One pixel scale.** 16 px art shown at ×3; portraits at ×6 or ×9.
3. **Only licences that allow free use without share-alike:** CC0 first, then CC-BY with a credit line. No "non-commercial only", no "no redistribution", no CC-BY-SA, no GPL art, because the code repository is public.

---

## 2. Asset Needs

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

What the screens and the story need, and where each need stands today.

| # | Need | Used in (screen / feature) | Status |
| :--- | :--- | :--- | :--- |
| A1 | City tiles: streets, sidewalks, buildings, neon signs, street props | World map, sector banners (FG04) | ✅ Drawn in code (`city.js`): 27 × 17-tile Night City map and 8 sector buildings with neon signs, no image files (v0.4 history: Kenney Tiny Town) |
| A2 | Interior and props: walls, doors, desks, signs, street props | Scene views, NEXUS Tower (FG05, FG07) | ✅ Drawn in code for the prototype: scene views show the street in front of the sector (`drawCity(cv, "scene")`) with lamps, vending machines and steam; NEXUS Tower is a code-drawn building. No indoor rooms yet; needed only if scenes move indoors (v0.4 history: Kenney Tiny Dungeon) |
| A3 | UI frames, ribbons, buttons | All world-layer panels (Design System 2.5) | ✅ CSS only (`story.css`): dark glass HUD panels, yellow speaker tag, cut-corner buttons; no image tiles (v0.4 history: Kenney UI Pack 9-slice) |
| A4 | Player avatars (6 choices in onboarding) | Onboarding, HUD, Hero sheet (FG02, FG03) | ✅ Drawn in code: 6 avatars (`dung`, `p2`–`p6`) from one body + hair style + face add-on + palette |
| A5 | 10 story NPCs: the 7 sector hosts (vendor, photographer, dispatcher, archivist, netrunner, receptionist, editor) + Rook + The Examiner + Officer Ben Carter | Sector pages, gigs, dialogue portraits | ⚠️ Partly: drawn in code the same way. Officer Ben Carter, Grace Lee and Rook exist; the other 6 hosts and The Examiner need one `PEOPLE` entry each (Section 4.2) |
| A6 | Birdie (scout drone mascot) | Birdie bar, hints, Birdie screen (FG09) | ✅ Drawn in code as a yellow scout drone with antenna, cyan eye and thrusters (`data-art="bird"`) |
| A7 | NEXUS lock overlay ("NEXUS LOCK · LV N REQUIRED") | World map, locked sectors and cyberware chips | ✅ Made in code (red scan-line overlay, `--sh-lock`, padlock icon), no art file needed |
| A8 | Icons: heart, star, credit, neon sign, NEXUS Tower, data shard, saved word, marker, padlock, cyberware chips 1–7 | HUD, results, rewards (FG03, FG06) | ✅ Drawn in code in the neon palette (`city.js`, `data-art`) |
| A8b | Production art for the Phaser / Tiled world | World map, sector banners, gig views | ⚠️ Decision open. The neon look is solved for the prototype (drawn in code). For production the group chooses: (a) keep drawing in code (port `city.js` to Phaser, or export its tiles as a tilesheet for Tiled), or (b) make or obtain a CC0 neon tileset in the same style |
| A9 | Character animation (idle, talk, walk) | Map NPCs, scene view | ⚠️ Mostly done in code: in the walkable prototype (`game.js`) people walk (2 poses, front and back), breathe, blink, look around and bob while talking; citizens walk the sidewalks; in the lesson the speaking character bobs. Missing: side views and mouth animation (Section 4.3) |
| A10 | Fonts with Vietnamese support | Whole app | ⚠️ Problem found with Jersey 10 (Section 5) |
| A11 | UI sound effects (click, correct, wrong, reward, unlock) | Questions, results, map | ✅ Found: Kenney Interface Sounds |
| A12 | Background music (town, scene, exam, result) | Map, scenes | ✅ Found: Ninja Adventure music |
| A13 | Map files | World map, zone layouts | Depends on A8b: Tiled maps need a neon tileset (exported from the code-drawn art or CC0); with option (a) the layout can stay as code data (`SECTORS`, `STREET`, `AVENUE` in `city.js`) |

---

## 3. Sources and Licence Check

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Licences were checked on the publishers' pages on 2026-10-27. Before each new asset is added, its row must exist here.

The Kenney visual packs (Tiny Town, Tiny Dungeon, UI Pack) are used only by the v0.4 history prototype (`prototype/rpg/index.html`, `world.js`); their licence notes stay valid for it. The v0.6 story prototype uses no image files.

| Source | Author | Licence | Credit required | Tile / format | Use in Little Bird | Decision |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| [Tiny Town](https://kenney.nl/assets/tiny-town) | Kenney | CC0 1.0 | No (credit given anyway) | 16 × 16 PNG, 130 files | Map tiles, buildings, nature (v0.4 history) | **v0.4 history prototype only** |
| [Tiny Dungeon](https://kenney.nl/assets/tiny-dungeon) | Kenney | CC0 1.0 | No | 16 × 16 PNG, 130 files | Interiors, props, characters (v0.4 history) | **v0.4 history prototype only** |
| UI Pack – Pixel Adventure | Kenney | CC0 1.0 | No | PNG tiles | 9-slice frames, buttons (v0.4 history) | **v0.4 history prototype only** |
| [Tiny Creatures](https://opengameart.org/content/tiny-creatures) | Clint Bellanger, with Kenney's permission | CC0 1.0 | No | 16 × 16 PNG, 180 sprites; some birds have wings-up / wings-down frames | Was proposed for Birdie (v0.4 history) | **Not needed**: Birdie is drawn in code as a drone (A6) |
| [Interface Sounds](https://opengameart.org/content/interface-sounds) | Kenney | CC0 1.0 | No | ~100 OGG files | Clicks, confirm, error, unlock (A11) | **Use** |
| [RPG Audio](https://kenney.nl/assets/rpg-audio) | Kenney | CC0 1.0 | No | 50 OGG files (foley, footsteps) | Footsteps and door sounds if the world becomes walkable | Optional |
| [Ninja Adventure Asset Pack](https://pixel-boy.itch.io/ninja-adventure-asset-pack) | Pixel-boy & AAA | CC0 1.0 | No ("appreciated") | 16 × 16; 50+ animated characters, 37 music tracks, 100+ SFX | **Music only** (A12). Characters are not used: their palette and outline differ from our code-drawn neon art (rule 1) | **Use music**; characters kept as a fallback (Section 4.3) |
| [Jersey 10](https://fonts.google.com/specimen/Jersey+10) | Sarah Cadigan-Fried | SIL OFL 1.1 | No (licence file kept) | Web font | Titles, numbers, buttons | **Use with limits** – no Vietnamese subset (Section 5) |
| [Nunito](https://fonts.google.com/specimen/Nunito) | Vernon Adams et al. | SIL OFL 1.1 | No | Web font, Vietnamese subset ✔ | Body text, questions, passages | **Use** |
| [VT323](https://fonts.google.com/specimen/VT323) | Peter Hull | SIL OFL 1.1 | No | Web font, Vietnamese subset ✔ | Text inside the world (dialogue, tags) | **Use** |

**Rejected sources**

| Source type | Reason |
| :--- | :--- |
| LPC (Liberated Pixel Cup) sprites | CC-BY-SA / GPL: share-alike terms and long per-sprite credit lists |
| itch.io packs marked "free for non-commercial use" or "no redistribution" (e.g. many farm / cozy packs) | A public repository counts as redistribution of the files |
| Sprites ripped from commercial games (Pokémon, Stardew Valley) | Copyrighted; used only as UI references in the design study, never as files |
| AI-generated sprites | Licence status of training data is unclear and the style would not match our pixel grid and palette |

---

## 4. Fit with the Prototype

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 4.1 Already proven

The v0.6 story prototype (`prototype/rpg/story.html`) renders the map, scene views, avatars, NPCs, Birdie, icons, frames and HUD without image files: the art is drawn in code by `city.js` at ×3, and the frames are CSS in `story.css`. Screens: [story mockups](images/story-04-world-map.png). No new art is needed for A1–A4, A6–A8 in the prototype. The v0.4 history prototype (`prototype/rpg/index.html`, [RPG mockups](images/rpg-mockup-01-world-map.png)) still uses the Kenney packs.

### 4.2 NPC characters (A5)

People are drawn in code from one 16 × 16 body, a hair style (short, slick, long, bun, mohawk, cap), a face add-on (visor, glasses, cyber-eye implant) and a palette. A new NPC is one entry in `PEOPLE` in `city.js`:

| NPC | In code | Look (hair, face, palette) |
| :--- | :--- | :--- |
| Officer Ben Carter | ✅ `ben` | Cap, visor, dark navy uniform |
| Leo Martins | To add | Apron colour, warm orange accent (Night Market) |
| Nina Park | To add | Bright hair, magenta accent (Pixel Alley) |
| Ava Reyes | To add | Cap or headset, lime accent (Dispatch Hub) |
| Arthur Hale | To add | Grey hair, glasses, yellow accent (Data Archive) |
| Rosa Duarte | To add | Neon hair, visor, blue accent (Net Café) |
| Grace Lee | ✅ `grace` | Long hair, glasses, office white and navy |
| Max Okafor | To add | Vest, purple accent (Media Tower) |
| Rook | ✅ `rook` | Slick grey hair, red cyber-eye implant, dark coat |
| The Examiner | To add | Faceless proctor AI: visor, red accent |

Each entry takes a few minutes and needs no image file. The production art for Phaser is still open (A8b).

### 4.3 Animation (A9)

The code-drawn people and Birdie have one frame (the v0.4 Kenney sprites had one frame too). Options:

| Option | Effort | Style match | Verdict |
| :--- | :--- | :--- | :--- |
| **A. Code animation in Phaser**: idle bob (1 px up/down), talk squash, blink by swapping 1 pixel, fade/slide for enter and leave | Low; tweens, no new art | Perfect | **Chosen for Sprint 2–3** |
| B. Draw 2–4 frames per character ourselves (idle, talk), as extra pixel grids in code | ~1 h per character | Perfect if done carefully | Later, only for Birdie and the current zone host |
| C. Switch characters to Ninja Adventure (already animated, has face portraits) | Low | Different palette and outline next to the neon art | Fallback if a **walkable** world is chosen and walk cycles are required |

Done in the walkable prototype (`prototype/rpg/game.js`), all generated in code from the same body (no new files): a 2-pose walk cycle with front and back views, breathing (1 px), blinking, looking around, a faster bob while talking, walking citizens, Birdie hovering behind the player. The city around them is animated too: neon signs flicker, windows switch off and on, hover cars drive, rain falls. Still missing: side views and mouth animation.

---

## 5. Font Issue Found: Jersey 10 Has No Vietnamese

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

The [Design System, Section 1.1](design-system.md#11-version-05-learning-from-codédex) said Jersey 10 and Nunito both support Vietnamese. A check of the Google Fonts stylesheet (2026-10-27) shows:

| Font | Subsets served by Google Fonts | Vietnamese |
| :--- | :--- | :---: |
| Jersey 10 | latin, latin-ext | ❌ |
| Nunito | cyrillic, cyrillic-ext, vietnamese, latin, latin-ext | ✅ |
| VT323 | vietnamese, latin, latin-ext | ✅ |
| Handjet (pixel display, alternative) | … vietnamese, latin, latin-ext | ✅ |

Without the subset, letters such as "ế, ộ, ữ" fall back to another font inside a word, e.g. a player named "Dũng Tạ" in a Jersey 10 title would mix two fonts.

**Proposed rule** (no visual change to the mockups):

- Jersey 10 only for **fixed English text and numbers**: titles, buttons, XP, levels, scores.
- Any text that can contain Vietnamese (player names, Vietnamese explanations, user input) uses **Nunito** in the shell and **VT323** in the world.
- If the group later adds a Vietnamese UI, replace Jersey 10 with **Handjet** for titles.

---

## 6. Integration with the Frontend

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

### 6.1 Folder layout

```text
src/frontend/public/assets/
├── tiles/          # production tileset (A8b, open): exported from the code-drawn art or a CC0 neon tileset
├── characters/     # NPC and avatar sprites, Birdie (only if exported from code, A8b)
├── maps/           # Tiled maps exported as JSON (night-city.json, sector-*.json)
├── audio/
│   ├── sfx/        # Kenney Interface Sounds (OGG + MP3 copy)
│   └── music/      # Ninja Adventure tracks (OGG + MP3 copy)
└── CREDITS.md      # one line per source: name, author, licence, URL, date added
```

Fonts are loaded from Google Fonts (or self-hosted via Fontsource) with `display=swap`; the OFL text is kept in `CREDITS.md`.

### 6.2 Rules for Phaser

- Game config: `pixelArt: true` and `roundPixels: true`, so ×3 scaling stays sharp (no blurry smoothing).
- Tilesheets load as spritesheets with `frameWidth: 16, frameHeight: 16`; maps load with `this.load.tilemapTiledJSON`. Tilesets are embedded in the Tiled export so one JSON file is enough.
- Zone data (name, TOEIC part, unlock state) comes from the API; the map file only holds tile layers and **object layers** with named points (`zone:office`, `npc:grace-lee`, `board:quests`) that the world turns into click areas.
- Audio ships as OGG with an MP3 copy; Phaser picks the first format the browser can play.
- Music volume default 40 %, mute button on the top bar, music off in exam mode (the mock test must sound like the real test).

### 6.3 Tools

| Tool | Purpose | Cost / licence |
| :--- | :--- | :--- |
| [Tiled](https://www.mapeditor.org/) | Draw the Night City map and sector layouts, place object points | Free; maps we make are ours |
| [LibreSprite](https://libresprite.github.io/) or [Piskel](https://www.piskelapp.com/) | Recolour and edit 16 px sprites, draw extra frames | Free |
| Aseprite | Same as above, better animation tools | Paid (optional) |
| Audacity | Trim and convert OGG → MP3 | Free |

---

## 7. Licence Risks Outside Graphic Assets

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

Raised for the Script / Content owners (Phúc, Ngọc), because they affect what we can ship:

1. **ETS TOEIC material (2017–2026) is copyrighted.** Official tests and their audio may be used for private study but not copied into our question bank or hosted on our server. Safer options: write original questions in TOEIC format (as the design already plans: "questions follow the real TOEIC format and are reviewed") and use ETS only as a style reference.
2. **Listening audio and NPC voices** need a source whose terms allow hosting the generated files (check the chosen text-to-speech service's terms for storing and serving output).
3. The Examiner in NEXUS Tower uses exam-style audio ([Story and World](../story/story-and-world.md)). Official test audio needs a licence first.

---

## 8. Next Steps

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

| Step | Owner | When |
| :--- | :--- | :--- |
| Group review of this document and the Jersey 10 rule | Dũng → group | Before Scrum Meeting 2 |
| Download Interface Sounds and Ninja Adventure music; create `CREDITS.md` | Dũng | When `src/frontend/` exists |
| Decide the production art (A8b), then build the Night City map from the prototype layout (`city.js` `SECTORS`, `STREET`, `AVENUE`) | Dũng → group | Sprint 3 (FG04) |
| Add the remaining 7 NPCs as `PEOPLE` entries (Section 4.2) | Dũng | Sprint 3, one sector at a time |
| Decide question and audio sources (Section 7) | Phúc, Ngọc | Sprint 2 |

---

## 9. Open Questions

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

1. Walkable world or map + scenes? The prototype now tests a walkable map (`prototype/rpg/game.js`, Phaser 4): the player walks the street, talks to NPCs and enters sectors through their doors. Gigs still open as separate screens.
2. Will the UI ever be in Vietnamese? If yes, switch titles from Jersey 10 to Handjet now to avoid redoing screens.
3. Should background music exist at all during learning scenes, or only on the map? (Listening parts need silence.)
4. Production art (A8b): keep drawing the city in code, or make or obtain a CC0 neon tileset for Phaser and Tiled?
