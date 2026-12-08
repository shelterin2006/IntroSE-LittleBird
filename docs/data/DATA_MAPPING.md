# Import Mapping: Exam Export to Database

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

Jira: SCRUM-41. Implemented by `src/server/cmd/importexam` (tests in `main_test.go`). Field
definitions are in [DATA_DICTIONARY.md](DATA_DICTIONARY.md). This replaces the earlier Part 5-only
mapping: since migration `0005_fg04_attempts`, grouped resources are stored losslessly in the FG04
manifest, so all seven Parts import.

## Pipeline

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

```mermaid
flowchart LR
  D[Drive: PDF + MP3 + answer keys] --> E[Extraction export<br/>manifest schema 2.0]
  E --> R[Review: correct OCR,<br/>set review_status]
  R --> I[importexam<br/>validate all lessons]
  I -->|one transaction| F[FG02 rows<br/>lessons, questions,<br/>options, keys]
  I -->|same transaction| M[FG04 manifest<br/>per lesson]
  E -.media files.-> S[Media host<br/>-media-base + path]
```

Every lesson is validated with the FG04 content validator before anything is written. If one
lesson is invalid, nothing is imported. Re-running with the same export updates the same rows
(IDs are derived from export IDs). An export that would drop questions from a lesson already in the
database (for example the sample after the full test) is refused, so FG02 and FG04 never disagree.

## Exam and lesson

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Export | Database | Rule |
| --- | --- | --- |
| `exam.id` + group `part` | `lessons.slug` | `<exam.id>-part-<n>`, one lesson per Part |
| `exam.title` | `lessons.title` | Title without the parenthesised subtitle + `· Part n` |
| first/last question of the Part | `lessons.description` | `Questions a–b. Text and audio cuts are machine-extracted and not yet proofread.` |
| group `part` | `lessons.toeic_part`, `skill` | Parts 1–4 listening, 5–7 reading |
| `-publish` flag | `lessons.status` | `draft` by default; `published` only when requested |
| `-admin-email` | `lessons.created_by` | Must be an active administrator |

## Groups and resources

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Export asset (role, kind) | FG04 resource | Body (server-only) |
| --- | --- | --- |
| `listening`, `audio` | `audio`, role `audio` | `-media-base` + `path`; also copied to `questions.audio_url` |
| `stimulus`, `picture`, Part 1 | `photo`, role `photograph` | `-media-base` + `path` |
| `stimulus`, `picture`, Parts 3/4/6/7 | `graphic`, role `source page` | `-media-base` + `path` (original page image, authoritative) |
| `passage`, `text` | `passage` | Sections joined in `position` order, blank line between |
| `transcript`, `text` | not a resource | Segments joined into each question's secret `transcript` |

| Group field | Rule |
| --- | --- |
| `format` | From the Part (section 2 of the dictionary); Part 7 always `SINGLE_PASSAGE` because the export keeps one section per source page, not per document |
| `instructions` | Part 3: `Questions a–b refer to the following conversation.`; Part 4: `… following talk.`; Part 6: `… following text.`; Part 7: `… following document(s).` (generated from the group's question range, not from the machine transcript) |
| `speakerCount` | Part 3: 2, or 3 when the transcript says "three speakers" |
| `review` | `source` = export, `rightsBasis` = user-authorized noncommercial development use, `educationalReviewRef` = asset `review_status` |

## Questions, options and keys

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Export | Database / manifest | Rule |
| --- | --- | --- |
| `questions[].number` order in group | `position` | Ascending; FG02 `questions.position` runs across the whole lesson |
| `stem` | `prompt` | Trimmed; Part 6 has no stem, so `Question n: choose the best answer for blank n in the text.`; Part 1/2 FG02 prompt `Listen and choose the best answer.` |
| question number (Parts 5–6) | `blankRef` | `blank-<question number>`; for Part 6 this equals `blank_number`, which is not read separately |
| `choices[].text` (printed) | option `text` | Trimmed |
| `choices[].text` = null (Part 1/2) | option `text` (not shown to learners) | From the transcript line `A. …`; `Spoken choice (X)` when missing or duplicated |
| `answer` | `answer_keys.correct_option_id` / `correctOptionId` | Must match one choice label, otherwise import fails |
| `explanation.text` + `explanation.source` | `questions.explanation` / secret `explanation` | `text`, a blank line, `Nguồn: <source>`; both parts required or the import fails. Without `explanation`, the key-only placeholder is stored |
| – | `level`, `topic`, `skillTags` | Provisional by Part (`level` 2–6, `topic` `TOEIC Part n`, tag `part-n`) until reviewers classify items |
| `questions[].number` | `questions.source_number` | Exam question number 1–200; Part 6 markers `_______[n]` resolve through it |
| `questions[].difficulty.{level,review_status}` | `questions.difficulty_level`, `difficulty_status` | 1–6 and `automatic_estimate` / `reviewed`; anything else fails the import. Does not change the learner `level` |
| `study_guidance.part_tips[part]` | `teachings` (kind `tips_tricks`, phase `before`, position 1, title `Mẹo Part n`) | One per lesson; body is the tips as a Markdown list |
| `assets[]` audio / picture | `media_assets` + `question_media` | Key `<media-key-prefix><path>`, URL `<media-base><path>`; size and SHA-256 recomputed from the file and checked against the manifest; audio `duration_ms` = clip end − start; image width/height from the file; roles `audio`, `photo` (Part 1), `page` |
| `exam.title`, `exam.test_number` | lesson `title`, `created_at` | `<series> — Test N · Part P`; `created_at` offset by test number so lists run Test 1 Parts 1–7, then Test 2 |

## Media URLs

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Environment | `-media-base` | Serving |
| --- | --- | --- |
| Local development | `/media/fixtures/<export folder>/` | API with `APP_ENV=development`, `MEDIA_FIXTURES_DIR=<export parent>` (audio, PNG/JPEG/WebP only) |
| Server (staging) | `https://media-staging.shel.id.vn/ets2024/<exam>/` with `-media-storage r2 -media-bucket littlebird-staging -media-key-prefix ets2024/<exam>/` | Cloudflare R2 public bucket; the URL must end with the key prefix |

## Run

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

```powershell
# from src/, DATABASE_URL pointing at the target database
go run ./server/cmd/importexam -dir <export folder> -media-base /media/fixtures/<export folder>/ `
  -database littlebird -admin-email dev-admin@littlebird.invalid [-publish]
# R2: add -media-storage r2 -media-bucket <bucket> -media-key-prefix <prefix>/ and a matching -media-base
```

The command refuses to run when `-database` does not match the database in `DATABASE_URL`.
Import results are recorded in [IMPORT_REPORT.md](IMPORT_REPORT.md).

## Known gaps

Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending (Huỳnh Thanh Phúc) | Edited by: Claude Code

- Explanations: the export has none; they are added during review (17 so far, from the Drive ebook).
  Every other question stores the key-only placeholder.
- Part 7 multi-document groups are not split into 2–3 documents.
- OCR text and transcripts are reviewed only in the sample; see [SAMPLE_REVIEW.md](SAMPLE_REVIEW.md)
  for the error types found and the normalization rules proposed for the full set.
- `review_status` of questions is not yet stored in the database; only asset review status reaches
  the manifest review record.
