# Extractable UI Components (`src/client/`)

Catalog of shared layout and basic components that represent reusable Superdesign patterns across Little Bird screens.

---

## Layout Components

## AppTopNav
- Source: `src/client/features/shell/AppShell.tsx`
- Category: layout
- Description: Sticky 56px dark top navigation bar with Little Bird pixel logo, role-based nav tabs, user badge, and Log out button.
- Extractable props: `activeNav` (string, default: `"map"`), `userEmail` (string, default: `"runner@nightcity.io"`), `roleLabel` (string, default: `"New Arrival"`), `isAdmin` (boolean, default: false)
- Hardcoded: Pixel bird logo mark, bar height (`56px`), `#05040b` bar surface, cyan shadow, `Jersey 10` nav tabs, gold underline active indicator

## CyberHudAside
- Source: `src/client/features/world/WorldMap.tsx`
- Category: layout
- Description: Right-side 300px Mission HUD stack (`Ask Birdie`, `Next gig`, `World maps`, `Rook's report`, `NEXUS Tower`).
- Extractable props: `activeMapName` (string, default: `"Night City"`), `playerLevel` (number, default: 1), `gigsCleared` (number, default: 0), `gigsTotal` (number, default: 0)
- Hardcoded: Card order, cut-corner card styling, cyan corner brackets, `Jersey 10` card headings

---

## Basic Components

## CutCornerCard
- Source: `src/client/public/prototype/story.css` (`.card`) & `src/client/features/world/WorldMap.tsx`
- Category: basic
- Description: Core `#0f0e1d` panel with `10px` diagonal bevel cut corners, `#2a2850` 1px border, and top-left `18px` cyan corner bracket.
- Extractable props: `eyebrow` (string, default: `""`), `title` (string, default: `"Card"`), `accent` (string, default: `"cyan"`)
- Hardcoded: `clip-path` bevel polygon (`10px`), `#0f0e1d` fill, cyan top-left bracket

## CyberButton
- Source: `src/client/public/prototype/story.css` (`.cb`, `.cb.gold`, `.cb.sm`, `.cb.locked`)
- Category: basic
- Description: Cut-corner cyberpunk action button in solid gold primary (`#fcee0a`), cyan outline secondary (`#00f0ff`), or dim locked state.
- Extractable props: `label` (string, default: `"Action"`), `variant` (`"gold" | "cyan" | "locked"`, default: `"cyan"`), `size` (`"md" | "sm"`, default: `"md"`), `wide` (boolean, default: false)
- Hardcoded: `Jersey 10` uppercase/display font, `10px`/`7px` cut-corner `clip-path`

## SkillPillBadge
- Source: `src/client/public/prototype/story.css` (`.pill`)
- Category: basic
- Description: Square-corner uppercase micro badge for TOEIC skill (`Listening` cyan, `Reading` purple, `NEXUS` red, `XP/Rank` gold).
- Extractable props: `label` (string, default: `"Part 1"`), `tone` (`"listen" | "read" | "boss" | "gold"`, default: `"listen"`)
- Hardcoded: `Nunito` 800 12px uppercase tracking `1.2px`, square borders (zero border-radius)

## NeonMeter
- Source: `src/client/public/prototype/story.css` (`.meter`)
- Category: basic
- Description: 8px glowing horizontal progress bar (`gold`, `green`, `cyan`, `purple`) with `#1a1834` recessed track.
- Extractable props: `percent` (number, default: 0), `tone` (`"gold" | "green" | "cyan" | "purple"`, default: `"green"`)
- Hardcoded: `8px` height, `#000` border, neon drop-glow

## SectorTagChip
- Source: `src/client/features/world/WorldMap.tsx` (`SectorTag`) & `src/client/public/prototype/story.css` (`.sector-tag`)
- Category: basic
- Description: Dark-glass floating map building tag (`VT323`) showing sector name, neon border, `P1`–`P7` chip, and gig count (`2/4`, `DONE`, `NO GIGS`).
- Extractable props: `name` (string, default: `"Night Market"`), `part` (number, default: 1), `neonColor` (string, default: `"#ff8a1f"`), `statusText` (string, default: `"2/4"`), `isDone` (boolean, default: false)
- Hardcoded: `VT323` 21px font, `rgba(5, 4, 11, .86)` glass fill, `2px` neon border glow

## NexusLockOverlay
- Source: `src/client/public/prototype/story.css` (`.lock`)
- Category: basic
- Description: Red scanline security lock overlay (`NEXUS LOCK · LV N REQUIRED`) for level-gated districts.
- Extractable props: `requiredLevel` (number, default: 2), `districtName` (string, default: `"Neon Docks"`)
- Hardcoded: Red repeating scanline gradient (`rgba(255, 59, 92, .16)`), `2px solid #ff3b5c` border, `VT323` warning copy
