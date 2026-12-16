# Superdesign Approval Record — World Atlas & 10-District Visual Blueprint

> **Approved Date:** 2026-12-10
> **Status:** Approved by User (Draft A `v2` + Draft B `v1`)
> **Consumed By:** Tasks 5, 6, and 9 (`src/client/features/world/`, `MapSwitcherBar`, `WorldAtlasModal`, `districts/*.ts`, `map-renderer.ts`, `ambient-effects.ts`)

---

## 1. Superdesign Project & Draft Identifiers

| Artifact | Value |
| --- | --- |
| **Project Title** | `Little Bird — 10 World Maps & Atlas` |
| **Project ID** | `c3413ff5-ff17-4a4a-a169-0bb8bfeb9a12` |
| **Canvas URL** | https://superdesign.dev/teams/a7e8a270-eb82-42c8-b65f-3a02539769b5/projects/c3413ff5-ff17-4a4a-a169-0bb8bfeb9a12 |
| **Draft A ID (`v2`)** | `bf210534-caf2-43ce-8644-67d572ee5062` |
| **Draft A Preview URL** | https://p.superdesign.dev/draft/bf210534-caf2-43ce-8644-67d572ee5062 |
| **Draft B ID (`v1`)** | `c7351538-b371-4f07-97c0-7633c90b051a` |
| **Draft B Preview URL** | https://p.superdesign.dev/draft/c7351538-b371-4f07-97c0-7633c90b051a |

---

## 2. Design System Invariants (From `.superdesign/design-system.md` & Drafts)

- **Shell & HUD Tokens:** `--sh-bg: #07060f`, `--sh-bar: #05040b`, `--sh-card: #0f0e1d`, `--sh-card-2: #17152b`, `--sh-line: #2a2850`, `--sh-text: #ebeaff`, `--sh-muted: #8f8bb8` / `#a9a5cf`, `--sh-gold: #fcee0a`, `--sh-cyan: #00f0ff`, `--sh-purple: #c04dff`, `--sh-lime: #39ff9f`, `--sh-red: #ff3b5c`, `--sh-magenta: #ff2a6d`.
- **Geometry:** `10px` cut corners (`clip-path: polygon(...)`) on cards/modals/buttons (`7px` on `.cb.sm`), top-left `2px` cyan/gold/red bracket on `.card::before`, dark-glass scanline HUD panels (`.hud-glass`), red scanline overlays for locked districts, and **zero rounded corners** (`border-radius: 0`) across all cyberpunk world/HUD surfaces.
- **Typography:** `Jersey 10` (display headings, buttons, nav), `Nunito` (body copy, pills, metadata), `VT323` (in-world tags, chips, lock banners, card readout).
- **Tile Scale:** Unified `27 × 17` tile canvas (`1296 × 816 px` @ `×3` pixel art, `TILE = 48px`, Phaser `pixelArt: true`, `roundPixels: true`).

---

## 3. Approved UI & Interaction Contract (Draft A `v2`)

### 3.1 `MapSwitcherBar` (Compact Top Strip)
- Displays active district badge (`LV N · Map Name · Rank`), prev/next unlocked district arrows (`‹` / `›`), XP progress bar toward next locked district (`<totalExp> / <nextMapMinXp> XP`), and gold `"World Atlas (10 Maps)"` modal trigger button.

### 3.2 `WorldAtlasModal` — 3D Spinning Coverflow Card Carousel
- Replaces the initial `5×2` grid (`v1`) with an interactive **circular 3D spinning coverflow carousel** (`v2`, `perspective: 1200px`) across all 10 districts (`Lv 1`–`Lv 10`):
  - **Center Focal Card (`offset = 0`):** Full opacity, elevated depth (`translateZ`), district neon border & glow, level/XP pill, status badge (`CURRENT` gold, `OPEN` lime, `LOCKED` red), district name & rank, `27×17` top-down layout schematic, 5-swatch palette bar, layout archetype + ambient cue summary, zone/XP progress line, and primary CTA:
    - Active district: `CURRENT DISTRICT` (gold `.cb`)
    - Unlocked other district: `ENTER DISTRICT` (gold `.cb`, navigates to `/learn/map/:mapId`)
    - Locked district: disabled red scanline CTA `NEXUS LOCK · LV N REQUIRED` + remaining XP gap (shows lock toast on click, never navigates)
  - **Flanking Perspective Cards (`offset = ±1, ±2`):** Angled 3D side cards (`rotateY` + scaled down + dimmed opacity) receding cleanly on left/right, clickable to spin into center.
  - **Carousel Controls:**
    - Left/right neon spin arrows (`◄` / `►`)
    - Clickable flanking side cards
    - Mouse wheel horizontal/vertical scroll & pointer drag/swipe spin
    - Keyboard `ArrowLeft` / `ArrowRight` navigation (`Escape` closes modal)
    - Bottom 10-chip `LV 1`–`LV 10` selector rail (`Night`..`Citadel`) with status color dots (`#fcee0a` current, `#39ff9f` open, `#ff3b5c` locked)

### 3.3 Right-Side Map-Scoped Mission HUD (`300px`)
- Unobstructed right-hand column (`Ask Birdie (B)`, map-scoped `Next Gig`, map-scoped `Rook's report`, interactive `World maps` quick-switch list, and `NEXUS Tower` diagnostic shortcut).

---

## 4. Approved 10-District Palette & Layout Blueprint (Draft B `v1`)

All 10 districts contain **7 published training zones (`P1–P4` Listening `#00f0ff`, `P5–P7` Reading `#c04dff`)** + **1 frontend-only NEXUS Terminal (`#ff3b5c`)**, with single-source collision derived directly from each archetype's `LayoutGeometry`.

| Lv | Min XP | Rank | Slug (`id`) | Map Name | 5-Swatch Palette (`Bg`, `Surface`, `Accent 1`, `Accent 2`, `Accent 3`) | Layout Archetype | Ambient / Traffic Cues |
| :-: | ---: | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | 0 | New Arrival | `night-city` | **Night City** | `#07060f` · `#17152c` · `#00f0ff` · `#ff2a6d` · `#fcee0a` | **Avenue Grid** (2 horizontal roads + central N–S avenue) | Rain + hover cars + flickering neon signs |
| 2 | 200 | Street Kid | `neon-docks` | **Neon Docks** | `#071626` · `#132a42` · `#00e5cc` · `#ff9f1c` · `#ff6b6b` | **Waterfront Piers** (S/E harbor canal + 3 jutting piers + boardwalk) | Harbor mist + glowing water ripples + cargo barges |
| 3 | 500 | Mercenary | `iron-foundry` | **Iron Foundry** | `#141218` · `#2a2835` · `#ff6b1a` · `#3b82f6` · `#ffb703` | **Industrial Yard** (central cargo rail corridor + twin catwalk bridges + blast grates) | Rising sparks + steam vents + automated rail carts |
| 4 | 1,000 | Afterlife Regular | `subway-undercity` | **Subway Undercity** | `#100d1c` · `#25203b` · `#a3ff12` · `#ff2a85` · `#7c3aed` | **Metro Concourse** (central sunken train track + 2 crossover overpasses + N/S platforms) | Tunnel dust + flickering fluorescents + express metro trains |
| 5 | 1,700 | Netrunner | `holo-bazaar` | **Holo Bazaar** | `#160a1c` · `#2c1438` · `#ff2a85` · `#00f0ff` · `#fcee0a` | **Central Plaza Courtyard** (octagonal holo-square + 4 radial market alleys) | Floating holo-particles + holographic billboards + delivery drones |
| 6 | 2,500 | Solo | `data-vaults` | **Data Vaults** | `#050b0e` · `#0c2026` · `#39ff9f` · `#38bdf8` · `#94a3b8` | **Server Canyon** (parallel server-rack monolith aisles + glowing fiber conduits) | Vertical data streams + pulsing rack LEDs + optical pulses |
| 7 | 3,500 | Elite Merc | `skyway-district` | **Skyway District** | `#08142b` · `#162d54` · `#38e8ff` · `#ffd166` · `#e2e8f0` | **Elevated Skyway** (open cloud abyss around twin suspended glass-deck skybridges + monorail spine) | Drifting clouds + passing monorail + sky-lane light streaks |
| 8 | 4,700 | Legend | `corpo-spire` | **Corpo Spire** | `#111015` · `#24232d` · `#ff3b5c` · `#f8fafc` · `#fcee0a` | **Terraced Courtyard** (symmetrical reflection pool + ceremonial steps + laser gates) | Sweeping spotlights + patrol drones + crisp reflections |
| 9 | 6,000 | Corpo Elite | `orbital-elevator` | **Orbital Elevator** | `#060718` · `#19183b` · `#a855f7` · `#00f0ff` · `#e0e7ff` | **Launch Deck** (central tether shaft ring + radial docking bays + starfield edge) | Moving starfield + aurora glow + orbital shuttle pods |
| 10 | 7,500 | Night City Legend | `nexus-citadel` | **NEXUS Citadel** | `#0c0905` · `#241c0c` · `#fcee0a` · `#ff3b5c` · `#ffffff` | **Citadel Sanctum** (grand axial causeway + circular NEXUS Core plaza + 7 flanking sanctum halls) | Golden embers + rotating holographic NEXUS rings + light beams |
