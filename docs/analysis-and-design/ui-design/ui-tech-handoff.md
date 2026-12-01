# UI–Tech Handoff – Screens, Endpoints, Fields and States

> **Project:** Little Bird – Virtual World English Learning Platform
> **Jira:** SCRUM-56 (UX/UI U11 · P0 · UI–Tech handoff) · **Status:** Waiting for confirmation by both leads · **Date:** 2026-12-01
> **Baseline:** `staging` at `f30deb2`, plus open PR #16 (FG05 progress and EXP) and PR #18 (unified database v6, schema only)
> **Related:** [UI design](ui-design.md) · [Design system](design-system.md) · [Map by level](map-by-level.md)

---

## 1. Purpose and sign-off

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

This is the single list that UI and Tech agree on before implementing. For every screen it gives
the components, the endpoints it calls, the fields it reads and its loading, error, empty and
locked states.

- Facts were read from the code on the baseline above, with file references.
- Anything that does not exist yet is marked **proposed**.
- Section 9 lists the decisions that block implementation.

| Role | Name | Confirms | Date | Decision |
| :--- | :--- | :--- | :--- | :--- |
| UI lead | Tạ Đức Dũng | Sections 3–6 and the UI side of section 9 | | ☐ Approved ☐ Changes needed |
| Tech lead | | Sections 2, 7–9 | | ☐ Approved ☐ Changes needed |

## 2. Shared API contract

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| Item | Contract | Source |
| :--- | :--- | :--- |
| Base path | `/api/v1`; every client call goes through `request()`, which sends cookies (`credentials`) | `src/client/shared/api.ts` |
| Success body | `{ "data": … }`; lists add `"meta": { page, pageSize, total }` | `server/shared/httpx/errors.go` |
| Error body (feature modules) | `{ "error": { code, message, fields?, requestId } }`, codes in `UPPER_SNAKE` | `httpx/errors.go` |
| Error body (auth module) | `{ "error": { code, message, requestId } }`, codes in `lower_snake`, no `fields` | `modules/auth/handler.go` |
| Session | Cookie `littlebird_session` (HttpOnly, SameSite=Lax, path `/api/v1`, 8 h). A 401 fires `littlebird:auth-unauthorized`, which sets the client to signed out | `auth/handler.go`; `shared/api.ts` |
| Roles | Learner routes return 403 `FORBIDDEN` for admins and the reverse | `shared/auth/principal.go` |
| Common errors | 400 `MALFORMED_JSON` / `BODY_TOO_LARGE`; 422 `VALIDATION_ERROR` with `fields`; 404 `NOT_FOUND`; 409 conflict codes; 503 `RESOURCE_UNAVAILABLE` | `httpx/decode.go` |
| Client error text | 401 → "Your session has ended. Please sign in again."; 403 → "You do not have permission to manage learning content."; network or non-JSON → "Cannot reach the server. Check your connection and try again. Your input has been kept."; otherwise the server message plus "(request {id})" | `describeError()` |

## 3. Standard UI states

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

Every data screen uses these five states with the same components. New screens must follow them.

| State | Component | Rule |
| :--- | :--- | :--- |
| Loading | `StatusBanner kind="info"` | Short story-flavoured text ("Scanning Night City…"); action buttons disabled; no layout jump when data arrives |
| Error | `StatusBanner kind="error"` (`role="alert"`) | `describeError()` text and a **Retry** button that repeats the same request; for forms, the input is kept |
| Empty | Text in the card where the list would be | Says why it is empty and who can fix it ("Ask a content operator to publish lessons.") |
| Locked | `.lock` overlay or `.cb.locked` button (design system) | Shows the rule ("LV N REQUIRED", "Reach Lv N to start this gig."); `aria-disabled`; never hidden; see [map-by-level.md](map-by-level.md) |
| Success | `StatusBanner kind="success"` or navigation | One message per action ("Profile saved.") |

## 4. Screen inventory

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

The design has 11 story screens ([ui-design.md §6](ui-design.md#6-screens)). This table shows
where each one exists in the React client. Status values:

- **built**: implemented as designed;
- **partial**: implemented, but some design parts are missing;
- **not built**: no React screen and no endpoint yet.

| # | Design screen | Route | Page component | Status |
| :--- | :--- | :--- | :--- | :--- |
| 01 | Landing | `/` | `PrototypeLanding` (`features/prototype`) | built |
| – | Log in / Register | `/login`, `/register` | `LoginPage`, `RegisterPage` | built |
| 02 | Onboarding (pact) | `/learn/onboarding` | `OnboardingPage` | partial: avatar is picked later on the Hero sheet |
| 03 | Placement test (NEXUS scan) | `/learn/diagnosis` → `/learn/attempts/:id` | `DiagnosisPage`, `AttemptStudy` | partial: a sample scan built from 2 published lessons |
| 04 | World map | `/learn/map` | `WorldMap` | partial: no level locks (see map-by-level) |
| 05 | Sector page | `/learn/sectors/:part` | `SectorPage` | partial: no Sector Trial, no "???" gig locks |
| 06 | Gig scene | `/learn/attempts/:attemptId` | `AttemptStudy` → `GigScene` | built (no AI NPC dialogue, no Birdie clue) |
| 07 | Gig complete | same route after submit | `AttemptFeedback` | partial: no EXP or credits (needs PR #16 `/reward`) |
| 08 | NEXUS Tower mock test | – | – | not built |
| 09 | Hero sheet | `/learn/profile` | `ProfilePage` | partial: no level or EXP bar (needs PR #16) |
| 10 | Words (Memory Chip) | – | – | not built (tables in PR #18, no API) |
| 11 | Birdie | – | – | not built |
| – | Admin gig editor | `/admin/lessons`, `/new`, `/:id` | `LessonListPage`, `NewLessonPage`, `LessonEditorPage` | built |
| – | Lesson preview | `/learn/lessons/:lessonId` | `LessonStudy` | built, but no screen links to it |

## 5. Screens: endpoints, fields and states

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

Abbreviations: L loading, E error, Em empty, Lk locked or disabled. "Fields" lists only what the
screen reads. Learner screens need role `learner` and admin screens need role `admin`
(`RequireRole`). While the session is restored, every guarded route shows "Restoring your
session…".

| Route | Endpoints (client function) | Fields read | States today |
| :--- | :--- | :--- | :--- |
| `/login` | `POST /auth/login` (`login`) | `user.{id,email,role}` | Field errors; E banner; Lk "Logging in…" |
| `/register` | `POST /auth/register`, then `POST /auth/login` | `user.role` | Password 12–128 and name 1–80 characters checked; E; Lk "Creating account…"; then onboarding |
| `/learn/onboarding` | `PUT /onboarding/me` (`saveOnboarding`) | – | Field errors; E; Lk "Signing…" |
| `/learn/map` | `GET /lessons?page=1&pageSize=100`; `GET /progress/me` | lessons `id,title,toeicPart`; progress `lessons[].{lessonId,submittedCount,activeAttemptId}`, `parts[].{toeicPart,accuracy,totalCount}` | L "Scanning Night City…"; E + Retry; Em "No gigs published"; tag `NO GIGS`; static map if Phaser fails; **no Lk** |
| `/learn/sectors/:part` | `GET /lessons?toeicPart=N`; `GET /progress/me`; `POST /lessons/{id}/attempts` | lessons `id,title,description`; progress `submittedCount,activeAttemptId,bestCorrectCount,bestTotalCount,lastSubmittedAttemptId`, `parts[].{accuracy,correctCount,totalCount}` | Bad part "This sector does not exist."; L "Loading gigs…"; E + Retry; Em "No gigs are published for Part N yet."; Lk buttons while starting |
| `/learn/attempts/:id` | `GET /attempts/{id}`; `GET /lessons/{targetId}`; `PUT /attempts/{id}/answers/{qid}`; `POST /attempts/{id}/submit`; `GET /attempts/{id}/resources/{rid}?version=` | attempt `id,kind,targetId,status,playbackPolicy,groups[],answers[],result`; resource `content`; result `correctCount,totalCount,accuracy,…,feedback[]` | L "Loading your saved attempt…"; 404 text + Retry + map link; "Retry save"; uncertain submit "Check server status"; Em "This attempt has no questions."; Lk after "Lock answer" |
| `/learn/diagnosis` | `GET /profile/me`; `GET /lessons`; `POST /diagnostics/sample/attempts` | `diagnostic.{status,accuracy,correctCount,totalCount,startingStage,weakSkills}` | L "Connecting to the City Gate…"; E + Retry; not-started warning; Lk "Preparing NEXUS scan..." |
| `/learn/profile` | `GET /profile/me`; `GET /character-assets`; `GET /progress/me`; `PATCH /profile/me` | `displayName,occupation,profileVersion,character.id,goals,diagnostic.*`; assets `id,imageUrl,altText,displayName`; `parts[]` | L; E + Retry; 409 "Your profile changed in another session…"; Em "No completed diagnostic test yet."; chips `locked-badge` |
| `/admin/lessons` | `GET /admin/lessons?page&pageSize=20&status` | `id,title,slug,toeicPart,skill,status,questionCount,version,updatedAt`; `meta` | L; E + "Try again"; Em; Lk pagination |
| `/admin/lessons/:id` | `GET/PATCH/DELETE /admin/lessons/{id}`; `POST …/questions`; `PATCH/DELETE /admin/questions/{id}`; `POST …/publish`, `…/archive` | lesson and `questions[]` with options and key | Published or archived content is read-only; list of publish errors; Lk Publish when the form has unsaved changes |

## 6. Shared component inventory

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| Component | File | States or variants |
| :--- | :--- | :--- |
| `AppShell` | `features/shell/AppShell.tsx` | Learner nav Map · NEXUS Scan · Hero; admin nav Gig Editor; logout idle / "Leaving…" / error |
| `StatusBanner` | `shared/status-banner.tsx` | `info`, `success`, `warning` (`role="status"`); `error` (`role="alert"`) |
| `Field`, `useFocusFirstError` | `shared/field.tsx` | Hint, error, `aria-invalid`; focus moves to the first error |
| `RequireRole`, `PublicOnly` | `shared/route-guards.tsx` | Loading, error + Retry, redirects |
| Sector tag | `WorldMap.tsx` `SectorTag` | Today `P{n}`, `c/t`, `DONE`, `NO GIGS`; to add: `loading`, `locked`, `unknown` ([map-by-level §3](map-by-level.md#3-sector-states-on-the-map)) |
| Gig step | `SectorPage.tsx` `GigStep` | Today Start / Continue / Review / Replay; to add: locked "???" with "Lv N" |
| Toasts | `WorldMap.tsx` | `aria-live="polite"`, kind `lock`, removed after 3,200 ms |
| `StatusBadge`, `SkillBadge` | `features/content/status-badge.tsx` | Draft / Published / Archived; Listening / Reading |

## 7. Endpoints the UI needs that do not exist yet

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| Need | Endpoint | Fields the UI reads | State |
| :--- | :--- | :--- | :--- |
| Learner level, EXP bar, shell subtitle | `GET /progress/me` (extended) | `totalExp, level, levelName, levelMinExp, nextLevelExp` (null at Lv 10) | In PR #16 |
| EXP on Gig complete | `GET /attempts/{id}/reward` | `expAwarded` (0, 10, 20 or 30) | In PR #16 |
| "Next gig" suggestions | `GET /progress/me/recommendations` | `items[].{lessonId,title,toeicPart,action,attemptId,reason}` | In PR #16 |
| Map from data (sectors, locks) | **Proposed** `GET /world/map` | `locations[].{id,slug,title,kind,toeicPart,x,y,position,requiredLevel,unlocked}` with `unlocked` computed on the server | Tables in PR #18 (`game_maps`, `map_locations`); no API |
| Gig locks inside a sector | **Proposed** `requiredLevel` and `unlocked` on each `GET /lessons` item, or a `GET /world/locations/{id}/lessons` | `lessonId,title,position,requiredLevel,unlocked` | `lesson_placements` in PR #18; no API |
| Server-side lock | **Proposed** `POST /lessons/{id}/attempts` → 403 `LEVEL_LOCKED` | `error.fields.{requiredLevel,currentLevel}` | Not built |
| Words, Birdie, NEXUS mock | – | – | Out of this sprint; no contract |

Art and layout stay in the client and are keyed by location `slug`: neon colour, host, chip art
and tag width `w`. The database holds the identity, the Part, the door anchor `x,y` and the lock.

## 8. Mismatches found in the code

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| # | Mismatch | Where | Fix owner |
| :--- | :--- | :--- | :--- |
| M1 | Diagnostic accuracy is already a percentage (server returns `50` for 50 %), but `formatAccuracy()` multiplies by 100, so the screen would show "5000%" | `grading/grade.go` `accuracy()`; `profile-validation.ts` `formatAccuracy` (used on `/learn/diagnosis` and `/learn/profile`) | Tech (client) |
| M2 | Question difficulty and learner level share one 1–10 scale and the same names (`level`, `levelName` on questions) | `attempts/model.go`; `lessons/types.ts` | Both: label question level as "Difficulty" in the UI |
| M3 | Shell subtitle is always "New Arrival" | `AppShell.tsx` | Tech, after PR #16 |
| M4 | No guard sends a learner without a signed pact to onboarding; `GET /onboarding/me` is never called | `route-guards.tsx`; `profile/http.go` | Tech |
| M5 | Auth errors use `lower_snake` codes; other modules use `UPPER_SNAKE` | `auth/handler.go` vs `httpx/errors.go` | Tech (record it, or align) |
| M6 | The Login page has "Account created. Log in to begin.", but nothing sets `state.accountCreated` | `LoginPage.tsx` | Tech: remove it, or set it from Register |
| M7 | `LandingPage.tsx` is never imported; `/learn/lessons/:id` has no link pointing to it | `features/auth`, `LessonStudy` | Tech: delete or link |

## 9. Decisions needed before implementation

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| # | Question | Recommendation | Decides |
| :--- | :--- | :--- | :--- |
| D1 | Default `required_level` per sector: all Lv 1, or sector *N* at Lv *N*? | All Lv 1 now. With completion EXP only, all 70 lessons give 700–2,100 EXP (Lv 3–5), so the story rule would lock Parts 6–7 forever ([map-by-level §2](map-by-level.md#2-sectors-and-lock-data)) | UI lead + Tech lead |
| D2 | Should the server enforce locks when an attempt starts? | Yes: 403 `LEVEL_LOCKED`; the UI lock alone is not a security boundary | Tech lead |
| D3 | `GET /world/map` shape (§7) and who seeds the 7 locations | Seed with a migration or the importer, using the `sectors.ts` names and Parts | Tech lead |
| D4 | Order of the work | Merge PR #16 and #18, build the map API, then the client lock UI | Both |
| D5 | Fix M1 and M4 before the demo? | Yes; both are visible to learners | Tech lead |
