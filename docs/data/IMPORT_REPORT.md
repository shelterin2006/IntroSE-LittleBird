# Import Report

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

Target: disposable PostgreSQL 18 container littlebird-ingestion-pilot-20261117,
loopback port 55439, database littlebird_ingestion_test. Only existing migrations 0001-0004
were applied. No production database or application .env was read or changed.

| Measurement | Lessons | Questions | Options | Keys |
| --- | --- | --- | --- | --- |
| Before pilot | 0 | 0 | 0 | 0 |
| After first import | 1 | 1 | 4 | 1 |
| After second import | 1 | 1 | 4 | 1 |

SQL queries confirmed counts and draft status. The first response returned created=true;
the second returned created=false with the identical lesson ID
3e03caa1-dde5-4531-a2ae-697b012f052a. Original pilot only; ETS imports: 0. User permission now allows source processing, but OCR/source verification, reviewed explanations and grouped-schema compatibility still block ETS imports.
Private evidence is in src/datasets/pilot-output/reports/ (ignored).

Per-lesson transactions use existing FG02 validators and repository helpers. Advisory locking
serializes concurrent retries by slug. Existing matching content is returned without update;
changed content conflicts. No publication is performed. A database trigger injecting failure
at answer-key insertion verifies all lesson/question/option/key writes roll back and retry works.
Tests verify active-admin requirements, draft invisibility and published-content immutability.
Upstream public content DTOs remain unchanged. No learner attempt/history flow is newly claimed.

Verification from src/ in PowerShell:

```powershell
docker exec littlebird-ingestion-pilot-20261117 psql -U postgres -d littlebird_ingestion_test -c "SELECT (SELECT count(*) FROM lessons) AS lessons,(SELECT count(*) FROM questions) AS questions,(SELECT count(*) FROM question_options) AS options,(SELECT count(*) FROM answer_keys) AS keys; SELECT slug,status FROM lessons;"
```

The pilot container is left running for inspection. To stop only this disposable container:
`docker stop littlebird-ingestion-pilot-20261117` (its --rm option removes it; no volume was attached).

## ETS source processing follow-up

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

All 38 sources were downloaded; 924 textless pages were OCR-processed and 2,000 keys mapped.
The parser recognized 168 Part 5 candidates, none import-eligible. The 132 unrecognized Part 5
IDs reflect OCR/layout/parser limitations. Missing verified explanations, blank mappings and
source review block those candidates; unsupported group/resource formats remain schema-blocked.
No ETS import was run, and the original pilot counts above must not be described as ETS counts.

## ETS 2024 Test 1 (Kaggle export) import

Performed by: Claude Code (AI-assisted) | Reviewed by: Pending peer review | Edited by: Claude Code

Source: output of Kaggle notebook `fazeisfaze/toeic-ets2024-t01-full-export-20261119` (export
manifest schema 2.0, 200 questions, 103 groups, 54 audio clips, 33 pictures). The export stays outside
Git. `server/cmd/importexam` maps it to seven FG04 lessons, one per Part (`ets2024-t01-part-1` to
`-part-7`), validates every lesson with the FG04 content validator, then writes lessons, questions,
options, answer keys and FG04 manifests in one transaction. Re-running updates the same rows.

```powershell
# from src/, with DATABASE_URL set; the export unpacked under D:/data/ets2024-t01-full
go run ./server/cmd/importexam -dir D:/data/ets2024-t01-full -media-base /media/fixtures/ets2024-t01-full/ `
  -database littlebird -admin-email dev-admin@littlebird.invalid -publish
# serve the media locally: APP_ENV=development, MEDIA_FIXTURES_DIR=D:/data
```

Decisions and limits (team decision, 2026-11-20):

- Explanations: the export has none. Each question stores "Correct answer: (X), from the official
  answer key. A reviewed explanation has not been added yet." No explanation is generated.
- Publication: imported as published into the local development database only, for the demo.
  Question text is unreviewed OCR and audio clips are automatic cuts (`needs_ocr_review`).
- Part 1/2 choices are spoken. Their stored option text comes from the machine transcript, or
  "Spoken choice (X)" when the transcript is ambiguous; learners never see it.
- Part 6 has no printed stem, so the prompt only names the numbered blank.
- Part 7 groups keep documents per source page, not per document, so double/triple passages cannot be
  split; all Part 7 groups are stored as one OCR passage plus the original page images.
- Not imported to any server: no server database URL or media host (R2) was provided.

Local result: 7 lessons, 200 questions, 200 answer keys; a second run left the same counts.

## Reviewed sample (SCRUM-41)

Performed by: Claude Code (AI-assisted) | Reviewed by: Pending peer review | Edited by: Claude Code

A 17-question reviewed sample (one group per Part, script-checked transcripts and 17 sourced
explanations) imported twice into a disposable PostgreSQL 18 database: 7 draft lessons, 17
questions, 17 keys, 17 sourced explanations, unchanged on re-run. The full 200-question export
also imports with the updated importer. Details in [SAMPLE_REVIEW.md](SAMPLE_REVIEW.md); field
definitions in [DATA_DICTIONARY.md](DATA_DICTIONARY.md).

## ETS 2024 Tests 1–10 (FullTest-Grade bundle)

Performed by: Claude Code (AI-assisted) | Reviewed by: Pending peer review | Edited by: Claude Code

Source: Phúc's Drive folder "FullTest-Grade" (`bundle-manifest.json`, 2026-11-30). It contains ten
validated full-exam exports, `ets2024-t01` to `ets2024-t10`, each with manifest schema 2.0,
200 questions, 103 groups and 360 assets (786 MB in total). The exports stay outside Git.
Compared with the first Test 1 export:

- Part 6 passages mark each slot as `_______[131]`, and a `blanks[]` array binds each marker to its
  question. The importer joins section texts as before, so the markers reach the passage resource.
- Each question carries `difficulty.level`, an automatic rule-based estimate on a 1–6 scale. It is not
  reviewed per question and is not an official ETS classification. `study_guidance` adds Vietnamese
  tips per Part. The importer does not import the tips: teachings have no delivery path yet.
- Exam titles differ ("ETS 2024 — Test 1 (Listening + Reading)" vs "ETS 2024 Test 2"). The importer
  normalizes every lesson title to "ETS 2024 — Test N · Part P".

The importer now sets each question's level from its difficulty. Tạ Đức Dũng chose this mapping on
2026-12-01. Exports without a difficulty keep the provisional per-Part level.

| Difficulty (export) | 1 | 2 | 3 | 4 | 5 | 6 |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| App level | 2 Street Kid | 3 Mercenary | 4 Afterlife Regular | 5 Netrunner | 6 Solo | 7 Elite Merc |

Lesson `created_at` is offset by the test number, so lists show Test 1 Parts 1–7, then Test 2, and so on.

**Test 1 review carried over.** The reviewed sample (17 questions, see below) was merged into the
revision 3 Test 1 export three ways:

- Question files: fields that the reviewer changed from the original export replace the revision 3
  values. These are explanation, review record, status, the corrected stem and the corrected choices.
- Transcripts: the script-checked transcripts replace the machine transcripts.
- Passages: the revision 3 passages are kept. Their text differs from the review only in the blank
  markers.

All 17 sourced explanations survive.

**Media.** Audio and pictures use the key prefix `ets2024/<exam>/`, for example
`ets2024/ets2024-t02/audio/…`, under the staging media host.

**Database bundle.** One idempotent SQL file per exam (about 770 KB each). Each file runs in one
transaction and has two guards:

- it stops if there is no active administrator, who becomes `created_by`;
- it stops if an existing lesson holds questions that the bundle does not contain.

Tested on PostgreSQL 18.7 against a copy of the staging state, which held Test 1 from the first
export and one in-progress attempt. Results:

- 70 published lessons, 2000 questions, 7750 options, 2000 keys and 70 FG04 manifests;
- 17 sourced explanations;
- every audio URL moved to the new prefix;
- identical counts after a second run;
- the guard stops the load when there is no administrator.
