# Map by Level – Locked and Unlocked Sectors (FG06)

> **Project:** Little Bird – Virtual World English Learning Platform
> **Jira:** SCRUM-53 (UX/UI U05 · P0 · FG06) · **Status:** Draft for UI and Tech lead confirmation · **Date:** 2026-12-01
> **Related:** [UI design](ui-design.md) · [Design system](design-system.md) · [UI–Tech handoff](ui-tech-handoff.md) · [Story and World §5](../story/story-and-world.md#5-story-structure) · Unified database v6 (PR #18, `docs/analysis-and-design/unified-database-v6.md`)

---

## 1. Purpose

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

This document specifies how the world map shows locked and unlocked sectors, how a learner moves
around the map and enters a sector, and what the UI does when the learner's level is too low. Every
rule is tied to a field that the backend already has or that the [handoff](ui-tech-handoff.md)
proposes, so the UI matches the Tech side.

The earlier design (UI design v0.7) said "one sector per level". The code instead maps **one sector
to one TOEIC Part** (`src/client/features/world/sectors.ts`), and the v6 schema stores the Part on
each training location (`map_locations.toeic_part`). This document follows the code: a sector is
a TOEIC Part, and its lock comes from a **required level** stored as data. The level is not tied to
the sector number.

## 2. Sectors and lock data

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| Sector | Part · skill | Host (story) | Location kind | Lock source |
| :--- | :--- | :--- | :--- | :--- |
| Night Market | 1 · Listening | Leo Martins | `training` | `map_locations.required_level` |
| Pixel Alley | 2 · Listening | Nina Park | `training` | 〃 |
| Dispatch Hub | 3 · Listening | Ava Reyes | `training` | 〃 |
| Data Archive | 4 · Listening | Arthur Hale | `training` | 〃 |
| Net Café | 5 · Reading | Rosa Duarte | `training` | 〃 |
| Corpo Plaza | 6 · Reading | Grace Lee | `training` | 〃 |
| Media Tower | 7 · Reading | Max Okafor | `training` | 〃 |
| NEXUS Tower | NEXUS scan (diagnostic) and later mock floors | The Examiner | `tower` | Scan always open; each mock floor uses `assessment_placements.required_level` |

**Rule.**

- A sector is unlocked when the learner level is at least the location's `required_level`.
- A gig inside a sector is unlocked when the learner level is at least its `lesson_placements.required_level`.
- The learner level is `level` from `GET /api/v1/progress/me` (PR #16). It is computed from total EXP with the ten levels in `attempts/model.go` (New Arrival 0 XP … Night City Legend 7,500 XP).
- Levels only unlock content. Sectors already open stay open, and finished gigs can always be replayed.

**Default required levels: decision D1 in the handoff.** The UI behaves the same for any value; only
the data changes. Reachability check under the current EXP rules: PR #16 awards 10, 20 or 30 EXP
once per finished lesson, and the 70 ETS 2024 lessons cover Parts 1–7 × Tests 1–10.

| EXP per lesson | Total if every lesson is finished | Highest level reachable |
| :--- | ---: | :--- |
| 10 (default) | 700 | Lv 3 Mercenary |
| 30 (maximum) | 2,100 | Lv 5 Netrunner |

| Option | Sector defaults | Effect |
| :--- | :--- | :--- |
| A (recommended now) | `required_level = 1` for all seven sectors; locks used for NEXUS mock floors and for individual advanced gigs | Matches the current app and PR #16 ("level does not change available Parts"). The lock UI is ready for when EXP rules grow. |
| B (story rule) | Sector *N* requires Lv *N* | Needs the per-question Training XP from Story §5.2 first. With completion EXP only, Media Tower (Lv 7, 3,500 XP) can never open. |

## 3. Sector states on the map

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

The same state drives the sector tag, the building door in the walkable map and the sector page.

| State | Condition | Tag (map) | Door (walkable map) | Click or **E** |
| :--- | :--- | :--- | :--- | :--- |
| `loading` | Map or progress not loaded yet | Name only, dimmed, no chip; `aria-busy` | Normal door, no prompt | Nothing happens |
| `locked` | level < `required_level` | Red NEXUS lock overlay (`--sh-lock`, padlock), chip `LV N`, text "NEXUS LOCK · LV N REQUIRED" | Padlock on the door sign; prompt "<b>E</b> · Locked (Lv N)" | Lock toast (§5); no navigation |
| `empty` | Unlocked, 0 published gigs | Chip `NO GIGS`, dimmed (`is-empty`) | Normal | Opens the sector page, which shows "No gigs are published for Part N yet." |
| `open` | Unlocked, some gigs not finished | Chip `c/t` (finished / published) | Normal; prompt "<b>E</b> · Enter {name}" | Opens `/learn/sectors/{part}` |
| `current` | `open`, and it holds the current gig | `open`, plus the yellow "!" marker | Marker above the door | Same as `open` |
| `done` | Unlocked, all gigs finished | Chip `DONE` | Normal | Same as `open` (replay) |
| `unknown` | Progress request failed, so the level is unknown | Chip `?`; error banner "Could not check your level." with **Retry** | Normal | Toast "Cannot check your level yet. Use Retry above."; no navigation |

**Fail-closed rule.** A sector whose lock state is unknown is never entered from the UI. The server
must also refuse to start an attempt in a locked sector or gig (handoff D2). The UI lock is a
convenience, not the security boundary.

**Accessibility.**

- A locked tag is a `<button aria-disabled="true">`, not a link. Its label is "{name}, Part N, locked: requires Lv N, you are Lv M".
- Open tags keep the current labels: "{name}, Part N {focus}: c of t gigs completed".
- Toasts use the existing `aria-live="polite"` region. The lock is shown by the padlock and the text, never by colour alone.

## 4. Paths and click interactions

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

All entry points call one function, `enterSector(location)`. It reads the state from §3 and
either navigates or shows the lock toast, so the rule cannot differ between entry points.

| Entry point | Today (`WorldMap.tsx`, `game.js`) | With levels |
| :--- | :--- | :--- |
| Click a sector tag | `<Link>` to `/learn/sectors/{part}` | `enterSector` |
| Walk to a door (WASD / arrows / click the street), then **E**, Space or Enter | `sectorAction(name)` navigates | `enterSector`; the prompt shows "Locked (Lv N)" |
| Click a door | The player walks up, then acts | `enterSector` when the player arrives |
| NPC choice (Grace "Open Corpo Plaza", Rook "Start/Continue {gig}") | Navigates | `enterSector`; Rook only suggests unlocked gigs |
| HUD "Go to {sector}" / "Continue" | Navigates | Next gig is chosen only among unlocked gigs; Continue (an active attempt) is always allowed |
| Typed URL `/learn/sectors/:part` | Page opens | Sector page shows its locked state (§6) |

**Walking stays free.** Locked buildings are not walls. The learner can walk to every door and read
its lock. Data shards and NPCs work everywhere.

**Guidance.**

- The yellow marker shows the sector of the current gig.
- Rook's "Where should I train?" names the weakest **unlocked** Part.
- Birdie (**B**) explains the lock: "Media Tower opens at Lv 7. Finish gigs to earn EXP."

## 5. When the level is too low

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| Situation | UI response (exact text) |
| :--- | :--- |
| Enter a locked sector (any entry point) | Toast, kind `lock`: "NEXUS LOCK · {name} opens at Lv {N}. You are Lv {M} ({totalExp} / {nextLevelExp} EXP)." It stays 3.2 s, as toasts do today. |
| Same toast at Lv 10 (no next level) | "NEXUS LOCK · {name} opens at Lv {N}." |
| Locked gig on an open sector page | Row title "???"; button "Lv N" disabled; tooltip and `aria-describedby` "Reach Lv N to start this gig." |
| Server refuses a start (race or stale page) | Error banner: "This gig opens at Lv {requiredLevel}. You are Lv {currentLevel}." Then the page reloads progress. |
| Level rises after a gig (`/attempts/{id}/reward` then `/progress/me`) | Gig complete screen: "+{expAwarded} EXP"; if the level changed: "Level up! Lv {M} {levelName}"; for each newly unlocked sector: "{name} is now open." |
| First map visit after an unlock | The new sector's lock overlay fades once (0.6 s, skipped with `prefers-reduced-motion`). The last seen level is kept in `localStorage` `littlebird:seen-level`. |

The app shell subtitle shows `levelName` from progress instead of the hard-coded "New Arrival".

## 6. Sector page

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| State | Shown |
| :--- | :--- |
| Locked sector (typed URL) | Warning banner "NEXUS LOCK · {name} opens at Lv {N}. You are Lv {M}.", an EXP bar (`totalExp − levelMinExp` of `nextLevelExp − levelMinExp`), the gig list as "???" rows, and a "Back to the map" button |
| Open sector | Current page; gigs locked by placement level follow §5 |
| Unknown level | Error banner with **Retry**; Start buttons disabled |

## 7. Mockups

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

Screen 04 in [ui-design.md](ui-design.md#04--world-map) already shows the lock overlay
("NEXUS LOCK · LV N REQUIRED"). The prototype keeps its own sector list (`city.js`) for the mockup.
The React map must take sector states from the data in §2 rather than from that list.
