# Feature Specification: Bilingual Learner Content (English / Vietnamese)

**Feature Branch**: `feat/TASK-95-content-language-vi-en`
**Created**: 2026-12-17
**Jira Issue**: `TASK-95` — *S5 | P0 | Content | Add option for Vietnamese or English for content*
**Status**: Approved for Implementation

## Overview

Learners studying TOEIC on Little Bird need the ability to switch learner-facing instructional content between **English (`en`)** and **Vietnamese (`vi`)** from a persistent control in the top-right header bar (right next to the user profile bar). Authentic TOEIC test items (prompts, listening transcripts/audio, answer choices, reading passages) remain in English to preserve exam fidelity, while **teaching guides/tips**, **question explanations**, and **lesson & sector descriptions** adapt to the selected language.

## User Scenarios & Testing

### User Story 1 — Global EN/VI Language Toggle in Top-Right Header (Priority: P1)
As a learner, I can toggle between `EN` and `VI` right next to the user bar in the top-right header (`AppShell`), and my selection is persisted in `localStorage` across page reloads and routes.

**Acceptance Scenarios**:
1. **Given** a signed-in learner on any `/learn/*` or `/vocabulary` page, **When** they look at the top-right user bar, **Then** an accessible `EN / VI` toggle is visible next to their account info.
2. **Given** the learner clicks `VI`, **When** they navigate between District Map, Sector Page, Lesson Study, and Attempt Review or refresh the browser, **Then** `VI` remains selected and active requests carry `X-Content-Lang: vi`.
3. **Given** no saved preference exists, **When** the app loads, **Then** it defaults to `en`.

### User Story 2 — Bilingual Teaching Lessons, Lesson Descriptions & Question Explanations from PostgreSQL (Priority: P1)
As a learner, when I open a lesson briefing, teaching guide, or submitted attempt review, the backend serves the localized title/description/teaching cards/question explanations from PostgreSQL `content_translations` matching my chosen language (`en` or `vi`), falling back cleanly to the canonical stored text when a translation is absent.

**Acceptance Scenarios**:
1. **Given** `content_translations` is seeded for the 70 teaching lessons (140 teachings, 42 questions), **When** the learner requests `GET /api/v1/lessons/{id}` with `X-Content-Lang: en` (or `?lang=en`), **Then** lesson title, description, and teaching cards are returned in English.
2. **Given** the same lesson, **When** the learner switches to `VI` (`X-Content-Lang: vi` or `?lang=vi`), **Then** lesson title, description, and teaching cards are returned in Vietnamese.
3. **Given** a submitted attempt with question feedback, **When** the learner views `GET /api/v1/attempts/{id}` or submits `POST /api/v1/attempts/{id}/submit` with `X-Content-Lang: vi`, **Then** `feedback.items[].explanation` returns the Vietnamese translation when available and falls back to the canonical English explanation otherwise.
4. **Given** a legacy client or test that omits both `?lang=` and `X-Content-Lang`, **Then** the server returns canonical stored values unchanged (100% backwards-compatible).

### User Story 3 — Bilingual Sector, Map, and Lesson Card Descriptions in Learner UI (Priority: P1)
As a learner switching between `EN` and `VI`, static sector descriptions (Part 1–7 focus, TOEIC directions, study-guide vs. practice-lesson labels, and briefing subtitles) on `SectorPage`, `LessonStudy`, and `AttemptFeedback` switch immediately without breaking any existing English-default tests.

## Requirements

- **FR-001**: Add PostgreSQL migration `0025_content_translations` creating `content_translations(entity_type, entity_id, lang, title, body, updated_at)` with `PRIMARY KEY (entity_type, entity_id, lang)` and `CHECK` constraints (`entity_type IN ('lesson','teaching','question')`, `lang IN ('en','vi')`).
- **FR-002**: Provide embedded reviewed bilingual translation data (`src/database/seeds/content_translations.json`) covering all 70 teaching lessons (`lessons`, `teachings`, and `questions` explanations) and seed it idempotently in `src/server/cmd/migrate`.
- **FR-003**: Support `lang` resolution on learner read/submit endpoints via `?lang=en|vi` query parameter or `X-Content-Lang: en|vi` HTTP header (query param takes precedence; invalid values ignored / fallback to canonical).
- **FR-004**: Overlay `content_translations` in Go delivery (`GET /lessons`, `GET /lessons/{id}`, `GET /map-locations/{id}/practice-sets`, `GET /map-locations/{id}/practice-sets/{placementId}`) and attempts (`GET /attempts/{id}`, `POST /attempts/{id}/submit`), plus world zone activities (`GET /world/maps/{mapId}/zones/{zoneId}`, `GET /world/maps/{mapId}/gigs`) when translations exist.
- **FR-005**: Add a `ContentLanguageProvider` + `useContentLanguage()` hook and place a compact `EN | VI` segmented toggle in `AppShell` next to the user bar (top-right).
- **FR-006**: When language changes in `LessonStudy`, `SectorPage`, `AttemptStudy`, or `WorldMap`, re-fetch localized content cleanly and update static learner content descriptions (sector focus, directions, teaching section badges, lesson card subtitles).
- **FR-007**: Preserve authentic TOEIC English exam prompts, options, passages, and audio unchanged regardless of selected language.

## Non-Goals (Out of Scope)
- Translating Admin authoring pages (`/admin/*`) or adding a new admin translation editor UI.
- Translating authentic TOEIC English test stems, answer choices, or reading passages.
- Runtime AI/LLM translation on user clicks.
