# TASK-85 — Test and Bug Report: FG02 (UC-ADM-02) and FG06 (UC-MAP-02)

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Claude Code

## 1. Scope, build and environment

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Claude Code

| Item | Value |
| --- | --- |
| Use cases | UC-ADM-02 Manage Learning Content (FG02: TASK-33, TASK-41, TASK-42); UC-MAP-02 Select Learning Location (FG06 Map UI: TASK-53; server unlock TASK-47) |
| Tested build | Staging `https://staging-littlebird.shel.id.vn`, `staging` commit `3663b8c` (PR #35 merge), database migrations up to `0022_birdie_quota` |
| Staging data | 70 published ETS 2024 lessons (Tests 1–10 × Parts 1–7), one map (Night City, 7 training locations), 0 lesson placements before testing |
| Retest build | PR #39 (`feat/TASK-78-81-world-maps`, commit `1f41b50`), local API + Vite on a fresh PostgreSQL 18.7 database with all migrations through `0024` |
| Execution date | 2026-12-11 |
| Client | Google Chrome (desktop), viewport 1366×768; extra layout checks at 900×800 and 1920×1080 |
| Accounts | Test learner `qa-task85-…@littlebird.test` (Lv 1); test operator `qa-task85-admin@littlebird.test`, promoted to admin for the FG02 run and returned to learner afterwards. No credentials are recorded here. |
| Evidence | Screenshots in `docs/test/evidence/task85/`; API status codes are quoted in the Actual column |

The Use Case Document itself is not in the repository. The flows below come from the Spec Kit specs that implement the two use cases: `src/specs/002-fg02-content-management/spec.md` (US1–US3, FR-001–FR-008) and `src/specs/007-world-map-level-unlock/spec.md`, plus the FG06 Map UI behaviour shipped by TASK-53.

## 2. Review and refinement of the PA3/PA4 Spec Kit test cases

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Claude Code

- **FG02 sources:** `docs/test/fg02-content-management-test-results.md` (API-01–API-14 automated, UI-01–UI-16 manual). These ran locally with `DEV_PRINCIPAL`, before FG01 sessions, before the ETS import and before publishing required a map location. The refined set reruns the same flows on staging with real sessions and adds:
  - duplicate slug through the UI (ADM02-04);
  - the Listening-audio rule through the UI (ADM02-08);
  - what a learner sees after publish and after archive (ADM02-09, ADM02-11);
  - guest access (ADM02-14);
  - integrity of the imported ETS data (ADM02-15);
  - the publish-to-location panel (ADM02-16).
- **FG06 sources:**
  - `src/specs/007-world-map-level-unlock/spec.md` covers only server-side unlock;
  - `docs/test/TASK-47-world-map-unlock.md` is a draft with every case "Not run";
  - no PA3/PA4 cases existed for moving, doors or clicking on the map.

  The refined set adds positive flows (tags, keyboard, click-to-walk, NEXUS, Sim Room), alternative flows (direct link, Birdie pause) and error flows (unknown Part, unknown location, unknown map, guest). It also adds checks for layout, movement past NPCs, gig availability and list order, from the TASK-78/TASK-81 reports.
- Each case has one expected result. A case passes only if every part of that result was observed.

## 3. UC-ADM-02 — Manage Learning Content (FG02)

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Claude Code

| TC ID | Flow | Ref | Steps | Expected | Date | Result | Actual | Evidence | Bug |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| ADM02-01 | Positive | FR-001 | Admin opens Gig Editor; set Status = Published | Paged table with part, skill, status, question count, version; filter applies to URL and rows | 2026-12-11 | Pass | 70 lessons, "Page 1 of 4"; `?status=published` shows only Published rows | `ADM02-01-list-published.png` | – |
| ADM02-02 | Positive | US1-AC1, FR-005 | New lesson → title, slug `qa-task85-reading-draft`, Part 5 Reading → Create draft; as learner list lessons and open the draft id | Editor opens with Draft v1; learner list does not contain it and detail is 404 | 2026-12-11 | Pass | Editor `Draft · Reading · Part 5 · v1`; learner list (70 items) excluded the draft; `GET /lessons/{draft}` 404 | `ADM02-02-draft-created.png` | – |
| ADM02-03 | Error | US1-AC3, FR-008 | Create with slug `QA Bad Slug` | Field error on Slug, focus on Slug, typed values kept, nothing created | 2026-12-11 | Pass | "Some fields need attention"; "Use lowercase letters, digits and single hyphens…"; focus `new-lesson-slug`; title/description kept | `ADM02-03-invalid-slug.png` | – |
| ADM02-04 | Error | FR-001 | Create another lesson with an existing slug | Conflict shown on Slug; values kept | 2026-12-11 | Pass | "This value is already in use."; "This slug is already used by another lesson" | `ADM02-04-duplicate-slug.png` | – |
| ADM02-05 | Positive | US1-AC2, FR-002/003 | Add question: prompt, options A–C, correct A, explanation → Save; reload page | "Question saved."; after reload the question, key and explanation are unchanged | 2026-12-11 | Pass | Questions (1): A by **Correct**, B until, C since, explanation kept after reload | `ADM02-05-question-after-reload.png` | – |
| ADM02-06 | Error | US1-AC3, FR-003 | Add option D but leave it empty, choose no correct answer → Save | Field errors; typed input kept; no success | 2026-12-11 | Pass | "This field is required" (D); "Choose the correct answer from this question's options"; prompt and options kept | `ADM02-06-missing-correct-answer.png` | – |
| ADM02-07 | Error | US2-AC1, FR-004 | On an empty draft choose Night City / Net Café → Publish to location | Rejected with actionable message; stays Draft | 2026-12-11 | Pass | "Questions: Add at least one question before publishing" + "Fix the listed fields before publishing."; status Draft | `ADM02-07-publish-empty-rejected.png` | – |
| ADM02-08 | Error | US2-AC1, FR-004 | Part 2 Listening draft, one question without audio → Publish to Pixel Alley | Rejected; the question is marked as missing audio; stays Draft | 2026-12-11 | Pass | Card shows "Audio: Listening questions need audio"; "Fix the listed fields before publishing."; Draft | `ADM02-08-listening-no-audio-rejected.png` | – |
| ADM02-09 | Positive | US2-AC2, FR-005 | Publish the valid Part 5 draft to Net Café; as learner open Net Café and the lesson detail | Published + read-only; learner sees the gig; learner payload has no answer key or explanation | 2026-12-11 | Pass | Status Published, only Archive left; Net Café shows "Gig 1 · QA TASK-85 Reading draft"; detail 200 without `correctOption*`/explanation | `ADM02-09-published.png`, `ADM02-09-learner-sees-published-gig.webp` | – |
| ADM02-10 | Alternative | US3-AC1, FR-006 | On the published lesson: `PATCH` title, `POST` a valid question, `DELETE` lesson | All refused with 409; UI read-only | 2026-12-11 | Pass | 409 `CONTENT_IMMUTABLE` for PATCH, POST and DELETE; banner "Published content cannot be edited…" | `ADM02-09-published.png` | – |
| ADM02-11 | Alternative | US3-AC2, FR-007 | Archive the published lesson; as learner list lessons, open detail and Net Café | Archived; learner cannot discover or open it | 2026-12-11 | Pass | "Lesson archived." + attempts notice; learner list 70 (not listed), detail 404, not in Part 5 activities | `ADM02-11-archived.png`, `ADM02-11-learner-archived-hidden.webp` | – |
| ADM02-12 | Alternative | US3-AC3 | Delete draft on the unreferenced Listening draft → confirm | Removed; editor returns to list; detail 404 | 2026-12-11 | Pass | Redirect to list; `GET /admin/lessons/{id}` 404 (existing lesson 200) | `ADM02-12-draft-deleted.png` | – |
| ADM02-13 | Error | US2-AC3, FR-005, FR-008 | As learner open `/admin/lessons`; call `GET` and `PATCH` admin lesson API | Admin data refused (403) and a permission message shown | 2026-12-11 | Fail | API 403 for list and PATCH (correct). UI silently redirects to `/learn/diagnosis`; no permission message | `ADM02-13-learner-admin-denied.png` | BUG-ADM-02 |
| ADM02-14 | Error | FR-005 | Log out; call `GET` and `POST /admin/lessons` | 401 | 2026-12-11 | Pass | 401, 401 (and `GET /world/maps` 401) | – | – |
| ADM02-15 | Positive | Import (TASK-41/42) | Query imported ETS 2024 lessons per test | 10 tests × 7 lessons, 200 questions each, skill matches Part, all published | 2026-12-11 | Pass | All 10 rows: 7 lessons, 200 questions, `skill_ok = t`, `all_published = t` | Query result in this row | – |
| ADM02-16 | Positive | FR-008 | Scroll to "Teaching, groups and placement" in the editor | Panel uses the same form styling as the rest of the editor | 2026-12-11 | Fail | Unstyled: browser-default grey buttons, labels flush to inputs, no card spacing | `ADM02-16-placement-panel-unstyled.png` | BUG-ADM-01 |

## 4. UC-MAP-02 — Select Learning Location (FG06)

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Claude Code

| TC ID | Flow | Ref | Steps | Expected | Date | Result | Actual | Evidence | Bug |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| MAP02-01 | Positive | 007 US1-AC1 | Lv 1 learner opens `/learn/map` | Night City open; one tag per Part 1–7 linking to its sector; level shown | 2026-12-11 | Pass | 7 Part tags + NEXUS, links `/learn/sectors/1…7`; "Your level: 1"; Night City "Open · Lv1" | `MAP02-01-map-loaded-1366.webp` | – |
| MAP02-02 | Positive | TASK-53 | Click the Corpo Plaza tag | Sector page for Part 6 | 2026-12-11 | Pass | `/learn/sectors/6`, heading Corpo Plaza | – | – |
| MAP02-03 | Positive | TASK-53 | Walk with A/D to the Media Tower door; press E at "E · Enter Media Tower" | Prompt appears at the door; E opens Part 7 sector | 2026-12-11 | Pass | Prompt shown; `/learn/sectors/7` | `MAP02-03-door-prompt.webp`, `MAP02-03-entered-sector-by-keyboard.webp` | – |
| MAP02-04 | Alternative | TASK-53 | Click the Pixel Alley storefront door | Player walks there and enters Part 2 | 2026-12-11 | Pass | `/learn/sectors/2`, heading Pixel Alley | `MAP02-04-click-walk-entered.webp` | – |
| MAP02-05 | Alternative | 007 US1-AC2 | Lv 1 learner opens Part 7 directly | Not refused for level | 2026-12-11 | Pass | Media Tower page opens with its lesson list | `MAP02-03-entered-sector-by-keyboard.webp` | – |
| MAP02-06 | Error | TASK-53 | Open `/learn/sectors/9` | "This sector does not exist" + back link | 2026-12-11 | Pass | As expected | `MAP02-06-invalid-sector.png` | – |
| MAP02-07 | Error | 007 US1-AC3 | Open `/learn/sectors/5?locationId=<unknown uuid>` | "This sector is not available"; nothing startable | 2026-12-11 | Pass | Message shown; activities `[]`; practice-sets 404 | `MAP02-07-unknown-location.png` | – |
| MAP02-08 | Error | 007 US2-AC2 | `GET /world/maps/{map}/zones/{zone}` with valid, unknown map, unknown zone | 200 / 404 / 404 | 2026-12-11 | Pass | 200; 404 `NOT_FOUND`; 404 `NOT_FOUND` | – | – |
| MAP02-09 | Positive | TASK-78 | Walk or click to the AFTERLIFE (Sim Room) door, press E | Opens Words (`/vocabulary`) | 2026-12-11 | Fail | Toast "Sim Room is not open yet."; stays on map | `MAP02-09-sim-room-not-open.webp` | BUG-MAP-02 |
| MAP02-10 | Positive | TASK-78 | Open the map at 1366×768 | No panel covers the street, doors or help bar; header user chip fits | 2026-12-11 | Fail | Top-left "Open sectors" panel covers Night Market and the help bar; right HUD ("Other lessons", 70 links) covers the Media Tower and Corpo Plaza doors (a click there lands on the HUD); e-mail wraps under the header | `MAP02-10-layout-overlays-1366.webp` | BUG-MAP-01 |
| MAP02-11 | Positive | TASK-78 | From spawn hold → (D) for 1.5 s | Player walks east along the sidewalk | 2026-12-11 | Fail | Player stops next to Grace; only "E · Talk to Grace Lee" appears | `MAP02-11-walk-east-blocked.webp` | BUG-MAP-03 |
| MAP02-12 | Positive | TASK-81, FG04 data | Open any Part building tag/sector | Published lessons for that Part are offered as gigs in the building | 2026-12-11 | Fail | Every tag "NO GIGS", gig board "No gigs available"; ETS lessons only appear as "Other published Part N lessons" / "Other lessons" | `MAP02-12-no-gigs-only-other-lessons.webp` | BUG-MAP-05 |
| MAP02-13 | Alternative | TASK-53 | Press B, then Esc; walk | Birdie opens over a paused map; Esc closes; walking resumes | 2026-12-11 | Pass | Dialog opened and closed; player moved left afterwards | `MAP02-13-birdie-open.webp`, `MAP02-13-walk-after-birdie.webp` | – |
| MAP02-14 | Positive | TASK-53 | Activate the NEXUS Tower tag | Opens `/learn/diagnosis` | 2026-12-11 | Pass | `/learn/diagnosis` | – | – |
| MAP02-15 | Error | FG01 | Logged out, open `/learn/map` | Redirect to login | 2026-12-11 | Pass | `/login` | `MAP02-15-guest-redirect.webp` | – |
| MAP02-16 | Positive | TASK-78 | Walk east past the AFTERLIFE building | Player stays visible; the camera keeps it in the open stage | 2026-12-11 | Fail | Player walks under the right HUD and disappears (only a sliver visible at the HUD edge) | `MAP02-16-player-under-hud.webp` | BUG-MAP-04 |
| MAP02-17 | Positive | TASK-53 | Open Part 5 sector and read "Other published Part 5 lessons" | Lessons in test order 1, 2, …, 10 | 2026-12-11 | Fail | Order is Test 1, Test 10, Test 2, … (text sort) | `ADM02-11-learner-archived-hidden.webp` | BUG-MAP-06 |
| MAP02-18 | Error | 007 US2-AC1, TASK-81 | Lv 4 learner requests a zone on a Lv 6 map and on a Lv 4 map | Lv 6 zone 403 `MAP_LOCKED`; Lv 4 zone 200 | 2026-12-11 | Pass (PR #39 build) | 403 `MAP_LOCKED`; 200. Staging `3663b8c` has only one map, so this ran on the PR #39 build | – | – |

## 5. Bug reports

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Claude Code

| Bug ID | TC | Severity | Summary | Expected / Actual | Tested build | Owner | Status | Fix | Retest |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| BUG-MAP-01 | MAP02-10 | High | Map panels cover the walkable map | Expected: stage, doors and help bar visible. Actual: left "Open sectors" panel and tall right HUD cover doors; header e-mail wraps | staging `3663b8c` | Tạ Đức Dũng (TASK-78) | Fixed in PR, awaiting merge | PR #39: overlay and "Other lessons" removed; HUD is its own column; e-mail truncated | Pass on PR #39 build (`RETEST-MAP02-10-layout-pr39.webp`); staging retest after merge |
| BUG-MAP-02 | MAP02-09 | High | Enter Sim does not open Words | Expected `/vocabulary`. Actual toast "Sim Room is not open yet." | staging `3663b8c` | Tạ Đức Dũng (TASK-78) | Fixed in PR, awaiting merge | PR #39: Sim Room door → `/vocabulary` | Pass on PR #39 build (`RETEST-MAP02-09-sim-room-words-pr39.png`); staging retest after merge |
| BUG-MAP-03 | MAP02-11 | High | Player cannot walk east from spawn | Expected free movement on the sidewalk. Actual Grace/Rook collision boxes block it | staging `3663b8c` | Tạ Đức Dũng (TASK-78) | Fixed in PR, awaiting merge | PR #39: standing NPCs no longer block movement | Pass on PR #39 build (`RETEST-MAP02-11-walk-east-pr39.webp`); staging retest after merge |
| BUG-MAP-04 | MAP02-16 | Medium | Player disappears under the HUD at the east edge | Expected player visible. Actual hidden behind HUD | staging `3663b8c` | Tạ Đức Dũng (TASK-78) | Fixed in PR, awaiting merge | PR #39: stage ends at the HUD column | Pass on PR #39 build at 1366×768 and 1920×1080; staging retest after merge |
| BUG-MAP-05 | MAP02-12 | High | Published ETS lessons are not gigs in any building | Expected gigs per Part. Actual 0 placements; all tags "NO GIGS" | staging `3663b8c` | Tạ Đức Dũng (TASK-81), data with Nguyễn Diệp Thân (FG04) | Fixed in PR, awaiting merge | PR #39 migration `0024`: places ETS lessons by difficulty in Night City / Subway Undercity / Data Vaults | Migration test (run twice + rollback) Pass on PostgreSQL 18.7; staging retest after deploy |
| BUG-MAP-06 | MAP02-17 | Low | Sector "Other lessons" sorted as text | Expected Test 1…10. Actual Test 1, Test 10, Test 2… | staging `3663b8c` | Tạ Đức Dũng (FG06) | Open | – | – |
| BUG-ADM-01 | ADM02-16 | Low | "Teaching, groups and placement" panel unstyled | Expected editor styling. Actual browser defaults | staging `3663b8c` | Tạ Đức Dũng (FG02) | Open | – | – |
| BUG-ADM-02 | ADM02-13 | Low | Learner on `/admin/lessons` gets no permission message | Expected permission message (FR-008). Actual silent redirect to `/learn/diagnosis` (API correctly 403) | staging `3663b8c` | Tạ Đức Dũng (FG02) | Open | – | – |

## 6. Summary and regression

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending (Sử Trường Giang, TASK-87) | Edited by: Claude Code

| Use case | Cases | Pass | Fail | Bugs |
| --- | --- | --- | --- | --- |
| UC-ADM-02 (FG02) | 16 | 14 | 2 | BUG-ADM-01, BUG-ADM-02 (Low) |
| UC-MAP-02 (FG06) | 18 | 12 | 6 | BUG-MAP-01–05 (fixed in PR #39), BUG-MAP-06 (Low) |
| Total | 34 | 26 | 8 | 8 |

- **Regression on the PR #39 build (2026-12-11):**
  - MAP02-09, MAP02-10, MAP02-11 and MAP02-16 pass. MAP02-01–04, MAP02-13 and MAP02-14 also pass: tags and doors now link to the zone of the shown map.
  - Automated:
    - `go test` (database, world, API, lessons) on PostgreSQL 18.7;
    - Vitest `features/world` and `features/quests/quest-route.test.tsx`;
    - `npm run build`.
- **Still open:**
  - Staging retest of BUG-MAP-01–05 once PR #39 is merged and deployed.
  - The Lv 4 / Lv 6 map thresholds need confirmation from Huỳnh Thanh Phúc (TASK-47 owner).
- **Staging data left by this run:**
  - The archived lesson `qa-task85-reading-draft`, kept because published content cannot be deleted.
  - The two `qa-task85` learner accounts. The temporary admin role was removed.
