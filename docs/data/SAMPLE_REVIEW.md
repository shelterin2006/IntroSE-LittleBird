# Reviewed Sample: ETS 2024 Test 1

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

Jira: SCRUM-41. A reviewed, importable sample of the lesson data: one group from every TOEIC Part
of ETS 2024 Test 1, normalized to the [data dictionary](DATA_DICTIONARY.md) and imported with the
[import mapping](DATA_MAPPING.md).

## Location and contents

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

The sample is exam content, so it stays out of Git (`src/datasets/` is ignored). It is attached to
the Jira issue as `ets2024-t01-sample.zip`; unpack it to `src/datasets/ets2024-t01-sample/`.

| File | Contents |
| --- | --- |
| `manifest.json` | Schema 2.0 manifest limited to the sample (`scope.complete_exam = false`) |
| `text/` | 17 question files (corrected text, sourced explanation, `review` block), 2 passages, 4 corrected transcripts |
| `audio/` | 4 clips (Parts 1–4), unchanged |
| `picture/` | Part 1 photo, Part 6 and Part 7 page images, unchanged |
| `review.json` | Machine-readable review record: method, per-question status, every change, references |

| Part | Group | Questions | Review status |
| --- | --- | --- | --- |
| 1 | `p1-g001` | 1 | `checked_against_official_script` |
| 2 | `p2-g001` | 7 | `checked_against_official_script` |
| 3 | `p3-g001` | 32–34 | `checked_against_source` |
| 4 | `p4-g001` | 71–73 | `checked_against_source` |
| 5 | `p5-g001` to `g003` | 101–103 | `checked_against_source` |
| 6 | `p6-g001` | 131–134 | `checked_against_source` |
| 7 | `p7-g001` | 147–148 | `checked_against_source` |

## Sources used for the review

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

All from the shared Drive folder (`ETS 2017-2024/ETS 2024`):

| Source | Used for |
| --- | --- |
| Export crops `full-qa/questions/qNNN.jpg` and `picture/*.png` | Printed stems, choices and passages |
| `TRANSCRIPT ETS 2024/SCRIPT LC.pdf` (official ETS script, Test 1, PDF pages 2, 4, 9, 22) | Part 1–4 transcripts and spoken choices; audio cut coverage |
| `EBOOK GIẢI CHI TIẾT 10 TEST/[DR. ENGLISH TOEIC] GIẢI CHI TIẾT ETS 2024 - TEST 1.pdf` | Explanations (Vietnamese) and a second answer-key table; page numbers in `explanation.source` are 1-based PDF pages |
| `ĐÁP ÁN ETS 2024` answer-key PDFs (through the export) | Official keys |

## Method

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

1. Printed stems and choices compared character by character with the source crops.
2. Part 6 and Part 7 passages compared with the original page images.
3. Part 1–4 machine transcripts compared line by line with the official script and corrected to it.
   Part 1/2 spoken choices come from these transcripts, so they are now script-checked too.
4. Audio cuts: each clip's machine transcript covers the whole scripted item, from the
   announcement to the last question, so the clip boundaries are correct. No person played the
   audio back.
5. Keys: all 200 keys of Test 1 in the export match the ebook's answer tables (0 mismatches).
   The 17 sample keys are also consistent with the transcript, passage or photo.
6. Explanations: copied verbatim from the ebook, with page references. None was generated. The
   ebook text layer is broken (font mapping), so the pages were read from rendered images.

## Findings and corrections

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

| Item | Problem in the export | Correction |
| --- | --- | --- |
| Q32 A, B; Q71 A, B; Q73 C; Q148 A | Article glued to the next word (`Ajob fair`, `Acity mayor's office`, `Amap`) | `A job fair`, `A city mayor's office`, `A map`, … |
| Q147 B | `Ona receipt` | `On a receipt` |
| Q131 D | Small capitals `P.M.` read as `p.m.` | `4 P.M.` as printed |
| Part 6 passage (Q131–134) | OCR noise (`ae`, `7`, `rere`, `a5"`, `rca`) where the numbered blanks are; blanks missing | Noise removed; blanks restored as `-------(131)` … `-------(134)`; wrapped lines rejoined |
| Q7 spoken choice C | Machine transcript `Company officers, I think.` | `Company offices, I think.` (script) |
| P3 transcript | 3 overlapping duplicate segments; fragment `Would you?` | Duplicates removed, fragment dropped, `Web page` capitalized |
| P4 transcript | `cranberry apartments`, `April 12th`, `8 a.m.`, `any vehicles … its spot`, sentence split mid-word | `Cranbury Apartments`, `April twelfth`, `eight A.M.`, `Any vehicle …`, sentences restored |
| Q103 stem | Typographic apostrophe `Orchard’s` | `Orchard's` (normalization rule) |
| Explanations | None in the export | 17 explanations from the ebook, each ending with its source and page |

Totals: 8 choice corrections in 6 questions, 1 stem normalized, 1 passage, 15 transcript segment
changes in 3 groups (the Part 1 choices already matched the script), 17 explanations. All 17 keys
unchanged.

The ebook text is kept verbatim, including its own slips (`quản lý toàn nhà` in Q71, `Branbury`
in Q72, `Các định vị` in Q131, `truy nhiên` in Q148). Fixing them is an editorial decision for the
reviewer.

## Normalization rules for the full exam

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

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
| Transcripts: replace with the official script wording; drop overlapping repeats | see P3/P4 |

To keep these corrections when importing the whole test, copy the sample's `text/` files over the
full export's `text/` (same file names) before running `importexam`. The sample and the full export
use the same lesson IDs; `importexam` refuses to import the sample into a database that already
holds the full test, because that would leave questions in FG02 that the new FG04 manifest no
longer contains.

## Import check

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

Imported twice into a disposable PostgreSQL 18 database (migrations 0001–0008):

| Check | Result |
| --- | --- |
| Lessons (draft) | 7, one per Part |
| Questions / answer keys | 17 / 17, same counts after the second run |
| Explanations stored with source | 17 / 17 |
| Corrected spoken choice stored | Q7 C `Company offices, I think.` |
| Part 6 passage blanks | `-------(131)` present in the stored passage |
| Full 200-question export with the same importer | Imports (7 lessons) |

```powershell
# from src/
go run ./server/cmd/importexam -dir datasets/ets2024-t01-sample `
  -media-base /media/fixtures/ets2024-t01-sample/ -database littlebird `
  -admin-email dev-admin@littlebird.invalid
```

## Human sign-off checklist

Performed by: Claude Code (AI-assisted review) | Reviewed by: Pending human sign-off (Huỳnh Thanh Phúc) | Edited by: Claude Code

The review above was done by an AI assistant. A team member signs off by checking each item and
then setting `review_status` to `approved` in the question files:

- [ ] Compare the corrected choices of Q32, Q71, Q73, Q147, Q148 with the crops in the full export (`full-qa/questions/`).
- [ ] Play the four clips once; confirm each starts at its announcement and ends after its last question.
- [ ] Read the 17 explanations; decide whether to fix the ebook's slips noted above.
- [ ] Confirm the explanation source (third-party ebook) may be shown inside the app for development use.
