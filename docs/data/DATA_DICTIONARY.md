# Lesson Data Dictionary

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

Jira: SCRUM-41. This dictionary defines the lesson content that comes from the shared Drive exams
(through the extraction export) and how each item is stored. It covers three layers:

1. **Export** (manifest schema 2.0): the normalized, source-traceable extraction of one exam.
2. **FG02 tables**: authoring rows used by the admin UI and answer keys.
3. **FG04 manifest**: the lesson snapshot that learners study; every attempt stores its own copy, so
   later changes to a lesson never alter existing attempts.

The export-to-database rules are in [DATA_MAPPING.md](DATA_MAPPING.md); the reviewed sample is in
[SAMPLE_REVIEW.md](SAMPLE_REVIEW.md).

## 1. Content model

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Entity | Meaning | Identity |
| --- | --- | --- |
| Exam | One full TOEIC test (Listening + Reading, 200 questions) | `exam.id`, e.g. `ets2024-t01` |
| Lesson | All questions of one TOEIC Part of one exam | slug `<exam>-part-<n>` |
| Group | Questions that share stimulus material (one conversation, talk or passage) | `ets2024-t01-p3-g001` |
| Question | One single-choice item with a printed or spoken stem | `ets2024-t01-q032` (number 32) |
| Option | One labelled choice (A–D; Part 2 A–C) | question ID + label |
| Answer key | The correct option of a question, from the official answer-key PDF | question ID |
| Resource | Media or text a group needs: audio, photo, graphic/page image, passage | asset ID |
| Source | An original file from Drive (PDF, MP3) with its checksum | `ets2024-t01-lc-pdf` |

## 2. TOEIC Part rules

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Part | Skill | Format | Questions per group | Options | Required resources | Stem |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | listening | PHOTO_DESCRIPTION | 1 | 4, spoken | 1 photo + 1 audio | spoken only |
| 2 | listening | QUESTION_RESPONSE | 1 | 3, spoken | 1 audio | spoken only |
| 3 | listening | CONVERSATION | 3 | 4, printed | 1 audio (+ optional graphic) | printed; 2–3 speakers |
| 4 | listening | SHORT_TALK | 3 | 4, printed | 1 audio (+ optional graphic) | printed |
| 5 | reading | SENTENCE_COMPLETION | 1 | 4, printed | none | printed, one `-------` blank |
| 6 | reading | TEXT_COMPLETION | 4 | 4, printed | 1 passage | none; numbered blanks in passage |
| 7 | reading | SINGLE/DOUBLE/TRIPLE_PASSAGE | 2–5 | 4, printed | 1, 2 or 3 documents | printed |

Validated by `server/modules/lessons/content/validate.go` before any lesson is stored or served.
Question numbering: Part 1 = 1–6, Part 2 = 7–31, Part 3 = 32–70, Part 4 = 71–100, Part 5 = 101–130,
Part 6 = 131–146, Part 7 = 147–200.

## 3. Export (manifest schema 2.0)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

Folder layout: `manifest.json`, `text/`, `audio/`, `picture/`, `index.csv` (human-readable only),
`validation-report.json`, `preview.html`. Relative paths are the future object keys (e.g. R2).

### 3.1 `manifest.json`

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `schema_version` | string | yes | Must be `"2.0"` |
| `exam.id` / `exam.title` | string | yes | Stable exam ID and display title |
| `scope.complete_exam` | bool | yes | `true` for all 200 questions; `false` for samples |
| `scope.question_numbers` | int[] | yes | Question numbers present |
| `scope.content_review_complete` | bool | yes | `true` only after human proofreading of every item |
| `sources[]` | object[] | yes | Original Drive files (see 3.2) |
| `groups[]` | object[] | yes | `id`, `part`, `first`, `last`, `asset_refs[]` |
| `questions[]` | object[] | yes | `id`, `number`, `part`, `group_id`, `asset_refs[]` |
| `assets[]` | object[] | yes | Every file in the export (see 3.3) |
| `*.asset_refs[]` | object[] | yes | `asset_id`, `role`, `position` (order within the group/question) |

Asset roles: `stimulus` (photo or page image), `listening` (audio clip), `transcript`, `passage`,
`question` (the question text file).

### 3.2 Source

| Field | Type | Meaning |
| --- | --- | --- |
| `id` | string | Stable source ID, e.g. `ets2024-t01-lc-pdf`, `reading-answer-key` |
| `kind` | `pdf` \| `audio` | File type |
| `file` | string | File name inside the extraction workspace |
| `sha256` | hex | Checksum of the original Drive file |
| `original_archive` / `original_member` | string | Drive ZIP and path inside it |
| `page_count` / `duration_ms` | int | PDF pages or audio length |

### 3.3 Asset

| Field | Type | Meaning |
| --- | --- | --- |
| `id` | string | Stable asset ID, e.g. `ets2024-t01-p1-g001-audio01` |
| `kind` | `audio` \| `picture` \| `text` | Media type |
| `path` | string | Relative path; becomes the media key |
| `mime_type` | string | `audio/mpeg`, `image/png`, `application/json` |
| `byte_size` / `sha256` | int / hex | Integrity of the exported file |
| `source.source_id` | string | Which original file it came from |
| `source.page` + `bbox_normalized` | int + float[4] | PDF page and crop box `[left, top, right, bottom]`, 0–1, top-left origin |
| `source.start_ms` / `end_ms` | int | Audio interval in the original MP3, `[start, end)`; clips start at 0 |
| `review_status` | string | See section 6 |

### 3.4 Question file `text/<question-id>.json`

| Field | Type | Meaning |
| --- | --- | --- |
| `question_id` | string | Same as `questions[].id` |
| `presentation` | `audio_only` \| `printed` \| `passage_blank` | Part 1/2, Parts 3–5/7, Part 6 |
| `stem` | string \| null | Printed question; `null` for `audio_only` and `passage_blank` (never invented) |
| `choices[]` | `{label, text}` | `text` is `null` when spoken (Part 1/2) |
| `answer` | `A`–`D` | Official key |
| `answer_source` | object | `source_id`, `page`, `test`, `question` in the answer-key PDF |
| `blank_number` | int \| null | Part 6 blank number in the passage |
| `review_status` | string | See section 6 |
| `extraction` | object | OCR method, raw attempts and source region (dropped after review) |
| `review` | object | Present after review: reviewer, changes made, key check |
| `explanation` | `{text, source}` \| absent | Added during review, copied from a published explanation source with its page; both parts required. Absent → key-only placeholder |

### 3.5 Transcript and passage files

| File | Fields | Notes |
| --- | --- | --- |
| `<group>-transcript.json` | `segments[]` (`text`, `start_ms`, `end_ms`, `source_start`, `source_end`), `engine`, `alignment` | Machine (faster-whisper small.en); server-only, may repeat overlapping segments |
| `<group>-passage.json` | `sections[]` (`position`, `text`, `source`), `source_images_are_authoritative` | One section per source page, not per document; Part 6 blanks written as `-------(131)` after review |

## 4. FG02 tables (migrations `0003_content`, `0011`, `0016`, `0017`)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Table.column | Type / constraint | Meaning |
| --- | --- | --- |
| `lessons.id` | uuid | Stable UUID derived from the lesson slug |
| `lessons.slug` | `^[a-z0-9]+(-[a-z0-9]+)*$`, ≤100, unique | `ets2024-t01-part-3` |
| `lessons.title` / `description` | ≤200 / ≤4000 | Display text |
| `lessons.toeic_part` | 1–7 | Part |
| `lessons.skill` | `listening` \| `reading` | Parts 1–4 / 5–7 |
| `lessons.status` | `draft` \| `published` \| `archived` | Only `published` is visible to learners. The admin API refuses to edit published lessons; `importexam` is a development tool and updates rows in place (version stays 1), which existing attempts survive because they keep their own manifest copy |
| `lessons.created_by` | uuid → `users` | Active administrator who imported it |
| `questions.prompt` | ≤20000, not blank | Stem; Part 1/2 use a generic "Listen and choose" prompt |
| `questions.position` | ≥1, unique per lesson | Order within the lesson |
| `questions.audio_url` | ≤2048, nullable | Group audio URL. The admin API accepts origins in `AUDIO_ALLOWED_ORIGINS` or `/media/fixtures/` paths (served only in development); `importexam` does not check it |
| `questions.explanation` | ≤10000, not blank | Reviewed explanation, or the key-only placeholder (section 7) |
| `question_options.label` / `text` | `A`–`D` / ≤2000, not blank | Choice text; spoken text kept server-only |
| `answer_keys.correct_option_id` | FK to an option of the same question | Exactly one key per question |
| `questions.source_number` | 1–200, nullable, unique per lesson (`0016`) | Exam question number; Part 6 markers `_______[n]` refer to it |
| `questions.difficulty_level` / `difficulty_status` | 1–6 → `question_difficulty_levels` / `automatic_estimate` \| `reviewed`, both or neither (`0016`) | Export difficulty estimate; separate from the learner-facing FG04 `level` |
| `teachings` (kind `tips_tricks`) | one per lesson, position 1, phase `before` (`0011`) | Vietnamese Part tips from `study_guidance.part_tips` |
| `media_assets` | `storage` `r2`\|`local`, `bucket`, `object_key` (unique per bucket), `public_url`, `kind` `audio`\|`image`, `mime_type`, `byte_size`, `sha256`, `duration_ms` (audio), `width`/`height` (image), `source_ref` (export asset ID), `review_status` (`0017`) | One row per stored file; files are never deleted through the database |
| `question_media` | `question_id` (CASCADE), `media_asset_id` (RESTRICT), `role` `audio`\|`photo`\|`page`, `position` (`0017`) | Which files a question uses; a shared Part 3/4 audio is linked to three questions |

## 5. FG04 manifest (`fg04_lesson_manifests.payload`)

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

One JSON envelope per lesson: `{ lesson, questionSecrets[], resourceSecrets[] }`.
Public fields are served to learners; secret fields are stored separately and never projected
before submission.

| Object | Public fields | Secret fields |
| --- | --- | --- |
| Lesson | `id`, `version`, `title`, `description`, `published`, `createdAt`, `groups[]` | – |
| Group | `id`, `version`, `toeicPart`, `format`, `convention` (`standard`), `position`, `instructions`, `speakerCount`, `resources[]`, `questions[]` | – |
| Resource | `id`, `version`, `kind` (`audio`/`photo`/`graphic`/`passage`/`document`), `role`, `position`, `accessRef`, `description`, `available`, `protected`, `review` | `body` (media URL or passage text) |
| Question | `id`, `version`, `groupId`, `position`, `skill`, `toeicPart`, `format`, `answerType` (`SINGLE_CHOICE`), `level` (1–10), `topic`, `skillTags[]`, `prompt` (Parts 3–7), `instructions`, `options[]`, `resourceRefs[]`, `blankRef`, `insertionPositions[]` | `correctOptionId`, `explanation`, `transcript`, `spokenPrompt`, `evidence` |
| Option | `id`, `label`, `text` | – (Part 1/2 option text is stored with the lesson but the learner projection omits it for Parts 1–2) |
| Review record | `source`, `rightsBasis`, `educationalReviewRef` | – |

`accessRef` is `/api/v1/attempts/{attemptId}/resources/<id>`: media is only reachable inside the
learner's own attempt.

## 6. Review status values

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Value | Set by | Meaning |
| --- | --- | --- |
| `needs_ocr_review` | export | Machine OCR of printed text, unchecked |
| `needs_listening_review` / `needs_transcript_review` | export | Automatic audio cut / machine transcript, unchecked |
| `checked_against_official_script` | review | Transcript (and Part 1/2 spoken choices) corrected to the official ETS script |
| `cut_checked_against_official_script` | review | Audio clip's transcript covers the whole scripted item; not played back by a person |
| `source_crop_needs_final_review` | export | Image cropped from the PDF, layout unchecked |
| `original_audio_only` | export | Part 1/2 item with no printed text |
| `visually_checked_against_source` | export | Checked by the export author |
| `checked_against_source` | review | Text compared with the source image and corrected; human sign-off still recorded in `review.human` |
| `approved` | human reviewer | Ready to publish outside development (no item has this yet) |

## 7. Media sources and keys

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Item | Where it lives | Key / URL |
| --- | --- | --- |
| Original PDFs and MP3 | Shared Drive (`ETS 2017-2024/ETS 2024/...`) | `sources[].sha256` |
| Exported audio, photos, page images | Export folder; Cloudflare R2 bucket `littlebird-staging` on staging | R2 key `ets2024/<exam>/<path>` (`media_assets.object_key`), URL `https://media-staging.shel.id.vn/` + key (`media_assets.public_url`); local development URL = `-media-base` + `path` |
| Answer keys | Answer-key PDFs on Drive | `answer_source` (PDF, page, test, question) |
| Official transcripts | `TRANSCRIPT ETS 2024/SCRIPT LC.pdf`, `SCRIPT RC.pdf` on Drive (image-only) | Test and page number in the transcript's `review.reference` |
| Explanations | `EBOOK GIẢI CHI TIẾT 10 TEST/` on Drive (Dr. English TOEIC, Vietnamese; text layer unreadable, read from page images) | `explanation.source` with page; without it the placeholder `Correct answer: (X), from the official answer key. A reviewed explanation has not been added yet.` is stored. Never AI-generated for ETS content |
| Database row IDs | Derived, not random | UUID v5-style hash of the export ID (`importexam` `stableUUID`), so re-imports update the same rows |

Rights: ETS material is used under the team's noncommercial development authorization
([SOURCE_PROVENANCE.md](SOURCE_PROVENANCE.md)). Exam content, media and samples stay out of Git
(`src/datasets/` is ignored).
