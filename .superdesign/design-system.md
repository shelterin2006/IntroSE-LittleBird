# Design System – Little Bird: Operation 650 (v0.6, neon Night City)

Source of truth: `docs/analysis-and-design/ui-design/prototype/rpg/story.html` + `story.css` (shell tokens and components) + `city.js` (world art, people, icons drawn in code at ×3). Full docs: `docs/analysis-and-design/ui-design/design-system.md`, story in `docs/analysis-and-design/story/story-and-world.md`.

## Product
Web app that trains TOEIC Listening & Reading to 650 inside a virtual world. Year 209X, Night City: the NEXUS rating decides jobs; the player is a New Arrival in the secret programme Operation 650. 10 levels / 7,500 XP (New Arrival → Night City Legend). Three areas: Training (7 sectors, one per level), Practice (Rook's sim room: mistakes + spaced review), Test (NEXUS Tower mock tests). AI tutor Birdie is a bird-shaped scout drone with a battery (AI quota).

## Layers
- **World layer**: pixel art at one scale (1 art px = 3 screen px, tile 48 px): neon city map, sector buildings, people, Birdie, icons. Text inside the world uses VT323. Frames inside the world are dark glass HUD panels (cyan border, scanlines), speaker names are yellow angled tags.
- **Shell layer**: near-black app around the world; display font Jersey 10 (fixed English text, numbers, buttons), body font Nunito (all reading text, questions, anything Vietnamese).

## Tokens
| Token | Value | Use |
| --- | --- | --- |
| bg / bar | `#07060f` / `#05040b` | page, top and bottom bars |
| card / card-2 | `#0f0e1d` / `#17152b` | cards, raised rows |
| line | `#2a2850` | 1 px borders |
| text / muted | `#ebeaff` / `#8f8bb8` | text |
| gold | `#fcee0a` | the ONE primary action per screen, XP, reward |
| cyan | `#00f0ff` | Listening (Parts 1–4), secondary buttons, HUD accents |
| purple | `#c04dff` | Reading (Parts 5–7) |
| lime | `#39ff9f` | correct, done |
| red | `#ff3b5c` | NEXUS, boss, wrong, locks |
| magenta | `#ff2a6d` | streak (neon sign), Focus hearts |
| cut | `10px` | corner cut of cards/buttons (clip-path), never rounded corners |

## Components
Cards with cut corners + cyan corner bracket; primary button solid yellow with dark text, secondary cyan outline, locked "???" dim; square pills (Listening cyan, Reading purple, boss red, gold); 8 px meters with glow; square timeline dots (done lime, now yellow glow, trial red); answer options (selected = yellow border + yellow key; correct lime; wrong red, only after locking); sector tags on the map (dark glass + neon border + LVn chip + DONE); NEXUS lock (red scan lines, "NEXUS LOCK / LV N REQUIRED"); Birdie bar with a yellow left edge.

## Rules
- Screens are 1280 × 800 desktop frames.
- Story text never hides the learning fact: always show TOEIC part, XP, level, score.
- UI English CEFR A2–B1, short sentences. Encouraging, never punishing (+0 XP for wrong, never minus).
- Neon is an accent for light and state, never behind body text.
