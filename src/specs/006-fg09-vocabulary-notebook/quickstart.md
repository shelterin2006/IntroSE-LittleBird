# Quickstart Validation Guide: FG09 Vocabulary Notebook (UC-VOC-01)

**Feature**: `006-fg09-vocabulary-notebook` | **Date**: 2026-12-02

## Prerequisites

- PostgreSQL 18 running with `DATABASE_URL` configured.
- Go 1.27 (`go1.27.3`) and Node.js 24.22.x installed (per `requirements.txt`).
- Database migrations applied, including `0012_vocabulary_memory` and `0018_learner_vocabulary_note`.

## 1. Apply Database Migrations

```bash
cd src
go run ./server/cmd/migrate
```

Verify `learner_vocabulary` includes the `note` column alongside existing SRS columns (`state`, `ease_factor`, `interval_days`, `repetitions`, `lapses`, `due_at`).

## 2. Run Automated Tests

**Backend (Go)**:
```bash
cd src
go test -v ./server/modules/vocabulary/...
```
Verifies:
- Saving a new word with lesson context and personal note (`201 Created`).
- Case/whitespace deduplication (`"  Invoice  "` vs `"invoice"`) returning `409 Conflict` with existing entry details.
- Ownership isolation (`401` unauthenticated, `404` when Learner B attempts to read or delete Learner A's word).
- List filtering (`?lesson_id=`, `?q=`), detail retrieval, and delete persistence.

**Frontend (Vitest + React Testing Library)**:
```bash
cd src/client
npm test
npm run typecheck
```
Verifies:
- Vocabulary Notebook list rendering, detail inspection, and delete flow.
- Loading, Error (with Retry), and Empty (with Map/Lessons CTA) UI states.
- Save Vocabulary modal pre-fill and validation.
- Save Vocabulary button hidden in Placement Test, Zone Trial, and Mock Test.

## 3. End-to-End Manual Smoke Check

1. Sign in as a learner and open an eligible practice lesson (`UC-LES-01`) or post-submission attempt review (`UC-LES-03`).
2. Click **Save Word**, verify lesson context and static Vietnamese meaning are pre-filled, add a personal note, and save.
3. Attempt to save the same word with different casing/spaces; confirm a friendly duplicate conflict message appears.
4. Open a restricted assessment (Placement Test, Zone Trial, or Mock Test) and confirm no **Save Word** button is rendered.
5. Navigate to `/vocabulary`, inspect the saved word's full detail view, press **F5** (full reload) to confirm persistence, then delete the word and press **F5** again to confirm deletion persisted and the Empty state appears when no words remain.
