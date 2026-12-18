# Research & Design Decisions: Production 10 World Maps (TASK-90)

## 1. Visual Rendering & Superdesign Pipeline Alternatives

| Option | Approach | Trade-offs | Decision |
| --- | --- | --- | --- |
| **1. Superdesign UI & Blueprint + Procedural Phaser Pixel-Art Engine** | Design World Atlas UI, Mission HUD, and 10-district visual blueprint on Superdesign canvas; graduate `city.js`/`game.js` into a typed data-driven pixel-art + Phaser 4 engine rendering all 10 maps at `16px × 3`. | 100% pixel-art consistency with sprites & Night City, single-source geometry/collision, tiny bundle, zero AI-sprite licence risk (`graphic-assets.md`), zero image-gen credit cost. | **Selected** |
| 2. Superdesign AI-Generated Map Backgrounds + Phaser Overlay | Generate 9–10 top-down 2D map PNG/WebP images via `generate-image` and manually overlay Phaser collision boxes & doors. | High credit cost, pixel-style clash with 16px sprites, manual collision alignment per image, conflicts with `graphic-assets.md` AI-sprite rule. | Rejected |
| 3. Hybrid (Key Art Banners + Procedural Streets) | Generate illustrated card/banner art via Superdesign while Phaser renders procedural streets. | Largest scope, still uses image credits and requires relaxing `graphic-assets.md` rules. | Rejected |

## 2. Superdesign Canvas Gate Outcomes

- **Project:** `Little Bird — 10 World Maps & Atlas` (`c3413ff5-ff17-4a4a-a169-0bb8bfeb9a12`)
- **Draft A `v2` (`bf210534-caf2-43ce-8644-67d572ee5062`):** Revised from an initial `5×2` grid into a **3D spinning coverflow card carousel** (`offset = 0 / ±1 / ±2`, `◄`/`►` arrows, clickable side cards, wheel/drag spin, keyboard navigation, and `LV 1`–`LV 10` rail) per user review feedback, then approved.
- **Draft B `v1` (`c7351538-b371-4f07-97c0-7633c90b051a`):** Approved all 10 cyberpunk district themes, palettes, layout archetypes, and ambient/traffic cues (`Night City` through `NEXUS Citadel`).
- **Approval record:** `.superdesign/world-maps-approval.md`.

## 3. Product & Architectural Decisions

1. **7 Zones per Map:** Every map (`Lv 1–10`) contains 7 published `kind='training'` zones (`TOEIC Part 1–7`) plus a frontend-only NEXUS Terminal landmark, preserving the TASK-47 rule that levels unlock maps (never individual zones).
2. **Canonical Hosts & Global Chips:** All 10 maps share the 7 canonical TOEIC Part hosts (`leo`, `nina`, `ava`, `arthur`, `rosa`, `grace`, `max`) and 7 global Cyberware chips (`Optic Scan`–`Deep Read`); Maps 2–10 add Rook + 3 district-themed guide NPCs and 3 ambient walkers.
3. **Map-Scoped HUD via Single Endpoint:** `GET /api/v1/world/maps/{mapID}/gigs` aggregates both regular placed lessons and generated practice sets in 1 query/request per map switch (instead of up to 14 parallel client calls), keeping `WorldMap` badges in sync with `SectorPage`.
4. **Archived Prototype Folder:** `src/client/public/prototype/` stays untouched on disk for `render-prototype-screens.sh` course documentation scripts while all production HTML, CSS, Vite config, and TSX code drop `/prototype/*` completely.
5. **Backward-Compatible `SectorActivitiesForLearner`:** Returns `403 MAP_LOCKED` / `404 NOT_FOUND` on locked/unknown `locationId`, `200 []` when an unlocked training `locationId` belongs to another Part (preserving `practice_set_access_test.go:115`), and restricts legacy unplaced lessons to `m.required_level = 1` maps (preserving `repair_integration_test.go`).
