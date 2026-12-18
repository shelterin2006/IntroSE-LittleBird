# Theme & Design Tokens (`src/client/`)

## Part 1 — Compact Token Summary

- **Styling approach:** Pure CSS (`src/client/styles.css` + `src/client/public/prototype/story.css`, plus CSS Modules for `BirdieWidget.module.css`). No Tailwind, no CSS-in-JS.
- **Color Palette (`:root`):**
  - `--sh-bg`: `#07060f` (main app background)
  - `--sh-bar`: `#05040b` (top/bottom bars, recessed inputs)
  - `--sh-card`: `#0f0e1d` (card background)
  - `--sh-card-2`: `#17152b` (raised rows, secondary surfaces)
  - `--sh-line`: `#2a2850` (1px structural border)
  - `--sh-text`: `#ebeaff` (primary body copy)
  - `--sh-muted`: `#a9a5cf` (`styles.css`) / `#8f8bb8` (`story.css`) (secondary/muted text)
  - `--sh-gold`: `#fcee0a` (`--sh-gold-lo: #8f8700`) — primary CTA, XP, rewards, active markers
  - `--sh-cyan`: `#00f0ff` — Listening (Parts 1–4), secondary buttons, HUD glass borders & brackets
  - `--sh-purple`: `#c04dff` — Reading (Parts 5–7), text `#d995ff`
  - `--sh-lime`: `#39ff9f` — completed, correct answers, progress meters
  - `--sh-red`: `#ff3b5c` — NEXUS locks, boss/diagnostic, errors (`--sh-lock: rgba(255, 59, 92, .16)`)
  - `--sh-magenta`: `#ff2a6d` — streak lamps, Focus hearts
- **Typography:**
  - `--display`: `"Jersey 10", "VT323", monospace` — headers (`.d-xl` 64px, `.d-lg` 44px, `.d-md` 32px, `.d-sm` 24px), `.cb` buttons (24px), `.hud-h` (26px), `.topnav .nav a` (22px)
  - `--font`: `"VT323", monospace` — in-world text (`.sector-tag` 21px, `.chip` 17px, `.ribbon` 24px, `.game-dialog` 24px, `.lock span` 20px)
  - `--font-body` / `--body`: `"Nunito", system-ui, -apple-system, "Segoe UI", Roboto, sans-serif` — body copy (16px, line-height 1.5), pills (12px uppercase tracking 1.2px)
  - `--font-mono`: `ui-monospace, "Cascadia Mono", Consolas, monospace`
- **Geometry & Cut Corners (NO rounded corners on cyberpunk UI):**
  - `--cut`: `10px` bevel via `clip-path: polygon(0 0, calc(100% - var(--cut)) 0, 100% var(--cut), 100% 100%, var(--cut) 100%, 0 calc(100% - var(--cut)))` on `.card`, and `clip-path: polygon(var(--cut) 0, 100% 0, 100% calc(100% - var(--cut)), calc(100% - var(--cut)) 100%, 0 100%, 0 var(--cut))` on `.cb` (`.cb.sm` uses `--cut: 7px`)
  - `.card::before`: `18px x 18px` top-left `2px solid var(--sh-cyan)` corner bracket (`opacity: 0.8`)
  - `.hud-glass` / `.panel`: `rgba(6, 8, 20, .9)` + scanline gradient `repeating-linear-gradient(0deg, rgba(0, 240, 255, .04) 0 1px, transparent 1px 3px)`, border `1px solid rgba(0, 240, 255, .6)`, glow `0 0 0 1px #000, 0 0 18px rgba(0, 240, 255, .18)`
  - `.lock`: `repeating-linear-gradient(0deg, rgba(255, 59, 92, .16) 0 3px, rgba(5, 4, 11, .72) 3px 6px)`, `border: 2px solid #ff3b5c`, glow `0 0 14px rgba(255, 59, 92, .5)`
  - `--radius`: `6px` (used only on admin/form `.panel`, `.btn`, `.banner`, inputs)
- **Spacing & Sizing:** `--sp-1: 6px`, `--sp-2: 12px`, `--sp-3: 18px`; topnav `56px` height; right HUD width `300px`; left sector index `272px`; tile `48px` (`27 x 17` map = `1296 x 816px` @ `×3` pixel art).
- **Breakpoints:** Desktop `1280px+` (`1280x800` target frame), `1100px`, `960px` (collapses HUD/index static), `760px`, `720px`, `640px`.

---

## Part 2 — Raw Source CSS

### `src/client/public/prototype/story.css` (lines 1–260 core tokens & components)

```css
:root {
  --sh-bg: #07060f;
  --sh-bar: #05040b;
  --sh-card: #0f0e1d;
  --sh-card-2: #17152b;
  --sh-line: #2a2850;
  --sh-text: #ebeaff;
  --sh-muted: #8f8bb8;
  --sh-gold: #fcee0a;
  --sh-gold-lo: #8f8700;
  --sh-cyan: #00f0ff;
  --sh-purple: #c04dff;
  --sh-lime: #39ff9f;
  --sh-red: #ff3b5c;
  --sh-magenta: #ff2a6d;
  --sh-lock: rgba(255, 59, 92, .16);
  --cut: 10px;
  --display: "Jersey 10", "VT323", monospace;
  --body: "Nunito", system-ui, sans-serif;
  --font: "VT323", monospace;
  --fs-xs: 18px; --fs-sm: 20px; --fs-md: 24px; --fs-lg: 28px; --fs-xl: 34px;
  --sp-1: 6px; --sp-2: 12px; --sp-3: 18px;
  --ink: #07060d;
  --c-action: var(--sh-gold);
  --c-correct: var(--sh-lime);
  --c-wrong: var(--sh-red);
}
.topnav { height: 56px; display: flex; align-items: center; gap: 22px; padding: 0 20px; background: var(--sh-bar); border-bottom: 1px solid var(--sh-line);
  box-shadow: 0 1px 0 rgba(0, 240, 255, .25); position: relative; z-index: 5; }
.logo { display: flex; align-items: center; gap: 8px; font: 30px var(--display); color: #fff; }
.card { background: var(--sh-card); border: 1px solid var(--sh-line); padding: 16px;
  clip-path: polygon(0 0, calc(100% - var(--cut)) 0, 100% var(--cut), 100% 100%, var(--cut) 100%, 0 calc(100% - var(--cut))); }
.card::before { content: ""; position: absolute; left: 0; top: 0; width: 18px; height: 18px; border: solid var(--sh-cyan); border-width: 2px 0 0 2px; opacity: .8; }
.cb { display: inline-flex; align-items: center; justify-content: center; gap: 8px; height: 42px; padding: 0 18px; font: 24px var(--display);
  color: var(--sh-cyan); background: rgba(0, 240, 255, .06); border: 1px solid var(--sh-cyan); white-space: nowrap; cursor: pointer;
  clip-path: polygon(var(--cut) 0, 100% 0, 100% calc(100% - var(--cut)), calc(100% - var(--cut)) 100%, 0 100%, 0 var(--cut)); }
.cb.gold { background: var(--sh-gold); color: #0b0a00; border-color: var(--sh-gold); }
.cb.locked { color: #5d5a85; border-color: #2f2c55; background: transparent; }
.cb.sm { height: 34px; font-size: 20px; padding: 0 12px; --cut: 7px; }
.cb.wide { width: 100%; }
.pill { display: inline-flex; align-items: center; gap: 6px; height: 24px; padding: 0 10px; border: 1px solid var(--sh-line);
  font: 800 12px var(--body); letter-spacing: 1.2px; text-transform: uppercase; color: var(--sh-text); background: var(--sh-card); white-space: nowrap; }
.pill.listen { border-color: var(--sh-cyan); color: var(--sh-cyan); } .pill.read { border-color: var(--sh-purple); color: #d995ff; }
.pill.boss { border-color: var(--sh-red); color: #ff7088; } .pill.gold { border-color: var(--sh-gold-lo); color: var(--sh-gold); }
.meter { height: 8px; background: #1a1834; border: 1px solid #000; }
.meter > i { display: block; height: 100%; background: var(--sh-gold); box-shadow: 0 0 8px var(--sh-gold); }
.meter.green > i { background: var(--sh-lime); box-shadow: 0 0 8px var(--sh-lime); }
.meter.cyan > i { background: var(--sh-cyan); box-shadow: 0 0 8px var(--sh-cyan); }
.meter.purple > i { background: var(--sh-purple); box-shadow: 0 0 8px var(--sh-purple); }
.sector-tag { display: inline-flex; align-items: center; gap: 6px; height: 30px; padding: 0 4px 0 8px; white-space: nowrap; font-size: 21px; color: #fff;
  background: rgba(5, 4, 11, .86); border: 2px solid var(--neon); box-shadow: 0 0 10px var(--neon), inset 0 0 8px rgba(0, 0, 0, .8); }
```

### `src/client/styles.css` (World Map & Shell Rules Excerpt — lines 1–35, 707–755)

```css
:root {
  --sh-bg: #07060f;
  --sh-bar: #05040b;
  --sh-card: #0f0e1d;
  --sh-card-2: #17152b;
  --sh-line: #2a2850;
  --sh-text: #ebeaff;
  --sh-muted: #a9a5cf;
  --sh-gold: #fcee0a;
  --sh-cyan: #00f0ff;
  --sh-purple: #c04dff;
  --sh-lime: #39ff9f;
  --sh-red: #ff3b5c;
  --font-body: "Nunito", system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --font-mono: ui-monospace, "Cascadia Mono", Consolas, monospace;
  --radius: 6px;
  color-scheme: dark;
}
.hud-h { display: flex; align-items: center; gap: 10px; margin: 0 0 8px; color: #fff; font: 26px var(--display); font-weight: normal; }
.hud-title { margin: 6px 0 2px; }
.hud-glass { color: var(--sh-text); border: 1px solid rgba(0, 240, 255, .6); box-shadow: 0 0 0 1px #000, 0 0 18px rgba(0, 240, 255, .18);
  background: rgba(6, 8, 20, .9) repeating-linear-gradient(0deg, rgba(0, 240, 255, .04) 0 1px, transparent 1px 3px); }
.world-map { position: relative; margin: -24px calc(50% - 50vw); height: calc(100vh - 56px); min-height: 620px; overflow: hidden; background: #05040b; }
.world-map-hud { position: absolute; top: 16px; right: 16px; z-index: 3; width: 300px; display: flex; flex-direction: column; gap: 14px; }
.world-sector-index { position: absolute; top: 16px; left: 16px; z-index: 4; width: 272px; max-height: calc(100% - 32px); overflow-y: auto; }
```
