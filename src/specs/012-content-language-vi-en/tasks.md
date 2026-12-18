# Tasks: Bilingual Learner Content (`012-content-language-vi-en`)

**Input**: `src/specs/012-content-language-vi-en/spec.md`, `plan.md`

## Phase 1: Database Migration & Translation Seed
- [X] T001 Create migration `src/database/migrations/0025_content_translations.up.sql` and `.down.sql`
- [X] T002 Generate reviewed bilingual (`en` & `vi`) translations for all 70 seeded teaching lessons (70 lessons, 140 teachings, 42 question explanations) into `src/database/seeds/content_translations.json` and embed in `src/database/embed.go`
- [X] T003 Wire idempotent `seedContentTranslations` into `src/server/cmd/migrate/main.go` and verify against local PostgreSQL

## Phase 2: Backend Bilingual Overlay (Strict TDD)
- [X] T004 Write failing unit + Postgres tests for `src/server/shared/contentlang` (`Parse`, `FromRequest`, `Lookup`, fallback)
- [X] T005 Implement `src/server/shared/contentlang` to pass T004
- [X] T006 Wire `contentlang.Store` into `delivery.Handler`, `attempts.Handler`, `world.Handler`, and `src/server/cmd/api/main.go` with HTTP tests verifying `?lang=` and `X-Content-Lang` switching and backwards compatibility

## Phase 3: Frontend EN/VI Toggle & Learner Content Localization
- [X] T007 Implement `src/client/shared/content-language.tsx` (`ContentLanguageProvider`, `useContentLanguage`, `localStorage` persistence) and wire `X-Content-Lang` into `src/client/shared/api.ts`
- [X] T008 Add `src/client/shared/content-i18n.ts` with EN/VI learner content descriptions (Part 1–7 focus, TOEIC directions, teaching labels, sector subtitles)
- [X] T009 Mount `ContentLanguageProvider` in `src/client/app.tsx` and add the `EN / VI` toggle next to the user bar in `src/client/features/shell/AppShell.tsx` + styles in `src/client/styles.css`
- [X] T010 Wire `useContentLanguage()` into `LessonStudy.tsx`, `AttemptStudy.tsx`, `AttemptFeedback.tsx`, `QuestionGroup.tsx`, `SectorPage.tsx`, and `WorldMap.tsx`
- [X] T011 Write frontend tests for language toggle persistence, header placement, and bilingual content rendering

## Phase 4: End-to-End & Regression Verification
- [X] T012 Run `go run ./cmd/migrate`, `go test ./...`, `npm run typecheck`, `npm test`, and `npm run build` and mark all tasks complete
