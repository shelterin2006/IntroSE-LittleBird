# Reviewed Sample: ETS 2024 Test 1

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

Jira: SCRUM-41. A reviewed, importable sample of the lesson data: one group from every TOEIC Part
of ETS 2024 Test 1, normalized to the [data dictionary](DATA_DICTIONARY.md) and imported with the
[import mapping](DATA_MAPPING.md).

## Location and contents

The sample is exam content, so it stays out of Git (`src/datasets/` is ignored). It is attached to
the Jira issue as `ets2024-t01-sample.zip`; unpack it to `src/datasets/ets2024-t01-sample/`.

| File | Contents |
| --- | --- |
| `manifest.json` | Schema 2.0 manifest limited to the sample (`scope.complete_exam = false`) |
| `text/` | 17 question files with corrected text and a `review` block; Part 6/7 passages; transcripts |
| `audio/` | 4 clips (Parts 1–4), unchanged |
| `picture/` | Part 1 photo, Part 6 and Part 7 page images, unchanged |
| `review.json` | Machine-readable review record: method, per-question status, changes, key checks |

| Part | Group | Questions | Review status |
| --- | --- | --- | --- |
| 1 | `p1-g001` | 1 | `audio_unreviewed_key_checked` |
| 2 | `p2-g001` | 7 | `audio_unreviewed_key_checked` |
| 3 | `p3-g001` | 32–34 | `checked_against_source` |
| 4 | `p4-g001` | 71–73 | `checked_against_source` |
| 5 | `p5-g001` to `g003` | 101–103 | `checked_against_source` |
| 6 | `p6-g001` | 131–134 | `checked_against_source` |
| 7 | `p7-g001` | 147–148 | `checked_against_source` |

## Method

1. Printed stems and choices compared character by character with the source crops
   (`full-qa/questions/qNNN.jpg` in the export).
2. Part 6 and Part 7 passages compared with the original page images.
3. Every official key checked for consistency with the transcript, passage or photo. No key was
   changed; all 17 are consistent.
4. Part 1/2 audio and all machine transcripts were **not** listened to. They keep a separate status
   and need a human listener.

This is an AI-assisted check. An item becomes `approved` only after a team member signs off.

## Findings and corrections

| Item | Problem in the export | Correction |
| --- | --- | --- |
| Q32 A, B; Q71 A, B; Q73 C; Q148 A | Article glued to the next word (`Ajob fair`, `Acity mayor's office`, `Amap`) | `A job fair`, `A city mayor's office`, `A map`, … |
| Q147 B | `Ona receipt` | `On a receipt` |
| Q131 D | Small capitals `P.M.` read as `p.m.` | `4 P.M.` as printed |
| Part 6 passage (Q131–134) | OCR noise (`ae`, `7`, `rere`, `a5"`, `rca`) where the numbered blanks are; blanks missing | Noise removed; blanks restored as `-------(131)` … `-------(134)`; wrapped lines rejoined |
| P3 transcript | Overlapping repeated segments (`after working so hard this year.` twice) | Not changed: transcripts are server-only and need a listener |
| Explanations | None in the export | Key-only placeholder (no generated explanation) |

8 choice corrections in 6 of 17 questions (35%), plus 1 passage. Stems had no errors.

## Normalization rules for the full exam

The same glued-article error appears across the full export: a scan of all 200 question files
finds 28 tokens such as `Achange`, `Acompany`, `Adeadline`, `Anewspaper`, `Ashipment`, `Ona`.
Proposed rules, to be applied with reviewer confirmation rather than blindly (real words such as
`Accounting`, `Airline`, `Assistance` and names such as `Akpan` start the same way):

| Rule | Example |
| --- | --- |
| Leading `A` glued to a lowercase word that is not an English word → insert a space after `A` | `Ashipment` → `A shipment` |
| Leading `Ona` / `Ina` followed by a word → `On a` / `In a` | `Ona receipt` → `On a receipt` |
| Part 6 passage: replace OCR noise next to a blank with `-------(n)` | see sample |
| Typographic quotes and apostrophes → ASCII | `’` → `'` |
| Keep line breaks only between paragraphs | Part 6/7 passages |

## Import check

Imported twice into a disposable PostgreSQL 18 database (migrations 0001–0008):

| Check | Result |
| --- | --- |
| Lessons (draft) | 7, one per Part |
| Questions / answer keys | 17 / 17, same counts after the second run |
| FG04 manifests | 7 |
| Corrected text stored | Q32 options `A job fair`, `A cooking class`, `A fund-raiser`, `A company picnic` |
| Part 6 passage blanks | `-------(131)` present in the stored passage |

```powershell
# from src/
go run ./server/cmd/importexam -dir datasets/ets2024-t01-sample `
  -media-base /media/fixtures/ets2024-t01-sample/ -database littlebird `
  -admin-email dev-admin@littlebird.invalid
```
