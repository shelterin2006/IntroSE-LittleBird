# Implementation Plan: Bilingual Learner Content (`012-content-language-vi-en`)

**Branch**: `feat/TASK-95-content-language-vi-en` | **Date**: 2026-12-17 | **Spec**: [spec.md](./spec.md)

## Technical Context

- **Stack**: Go 1.27 (`chi`, `pgx/v5`), PostgreSQL 18, React 19 + TypeScript strict + Vite 8.
- **Zero New Dependencies**: Uses existing stdlib, `pgxpool`, React Context, and `localStorage`.
- **Backwards Compatibility**: Requests without `?lang=` or `X-Content-Lang` return canonical DB rows untouched. `fg04_lesson_manifests` schema is unchanged; translations overlay read/response DTOs via a single lightweight query per request when `lang` is `"en"` or `"vi"`.

## Architecture & File Map

### 1. Database & Seed (`src/database/`, `src/server/cmd/migrate/`)
- `src/database/migrations/0025_content_translations.up.sql` / `.down.sql`:
  - Creates `content_translations(entity_type, entity_id, lang, title, body, updated_at)`.
- `src/database/seeds/content_translations.json` + `src/database/embed.go`:
  - Embedded bilingual (`en` & `vi`) translations for all 70 seeded teaching lessons (lesson title/description, 140 teaching titles/bodies, 42 question explanations).
- `src/server/cmd/migrate/main.go`:
  - Runs `seedContentTranslations(ctx, pool)` idempotently after `seedTeachingLessons(ctx, pool)`, resolving `slug` + `position` to actual DB UUIDs and upserting into `content_translations`.

### 2. Backend Overlay (`src/server/shared/contentlang/`, `delivery`, `attempts`, `world`)
- `src/server/shared/contentlang/lang.go` (+ `lang_test.go`):
  - `Parse(raw string) string` (`"en"`, `"vi"`, or `""`)
  - `FromRequest(r *http.Request) string` (`?lang=` takes precedence over `X-Content-Lang`)
  - `Store` backed by `*pgxpool.Pool` with `Lookup(ctx, entityType, lang, ids)` returning `map[string]Translation{Title, Body}` (safe no-op if `pool == nil` or `lang == ""` or `len(ids) == 0`).
- Wire `contentlang.Store` into:
  - `src/server/modules/lessons/delivery/http.go` (apply to `List`, `Detail`, `PracticeSets`, `PracticeSetDetail`)
  - `src/server/modules/lessons/attempts/http.go` (apply to `Get`, `Submit` — lesson title/description/teachings + feedback explanations)
  - `src/server/modules/world/http.go` (apply to `Zone` activities and `MapGigs` lesson titles)
  - `src/server/cmd/api/main.go` (pass `contentlang.NewStore(pool)` into handlers)

### 3. Frontend Toggle & Localization (`src/client/`)
- `src/client/shared/content-language.tsx` (+ `content-language.test.tsx`):
  - `ContentLanguage` (`"en" | "vi"`), `ContentLanguageProvider`, `useContentLanguage()`, `getActiveContentLanguage()` (for `api.ts`).
  - Persists to `localStorage` (`littlebird:content-lang`). Only sends `X-Content-Lang` header when initialized by `ContentLanguageProvider` so standalone API unit tests remain unaffected.
- `src/client/shared/content-i18n.ts`:
  - Focused EN/VI strings for learner content descriptions: Part 1–7 `focus`, TOEIC `DIRECTIONS`, teaching card badges, sector study-guide/practice subtitles, and briefing/review labels.
- `src/client/shared/api.ts`:
  - Attaches `X-Content-Lang` header when active content language is set.
- `src/client/features/shell/AppShell.tsx` & `src/client/styles.css`:
  - Compact accessible `EN / VI` toggle placed inside `.me` right next to the user bar in the top-right header.
- `src/client/features/lessons/LessonStudy.tsx`, `AttemptStudy.tsx`, `AttemptFeedback.tsx`, `QuestionGroup.tsx`, `src/client/features/world/SectorPage.tsx`, `WorldMap.tsx`:
  - React to `useContentLanguage()` changes (re-fetch localized server data + render localized static descriptions).

## Verification Plan
- **Strict TDD (Backend)**: Unit tests for `contentlang.Parse`, `FromRequest`, fallback behavior, and real PostgreSQL integration test verifying `0025_content_translations` + `Lookup` + `delivery`/`attempts` EN & VI responses.
- **Frontend Tests**: Unit tests for `ContentLanguageProvider` + `AppShell` `EN / VI` toggle + `LessonStudy` / `SectorPage` language switching.
- **Full Regression**: `go test ./...`, `npm run typecheck`, `npm test`, `npm run build`, and `go run ./cmd/migrate` against local Postgres.
