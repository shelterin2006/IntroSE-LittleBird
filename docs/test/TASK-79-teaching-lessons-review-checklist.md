# TASK-79 — Teaching Lessons Manual Review Checklist

## 1. Scope & Review Metadata

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

- **Jira Task**: [TASK-79](https://nguyendiepthan.atlassian.net/browse/TASK-79) (`S5 | P0 | Content | Generate and manually review teaching lessons`)
- **Feature Spec**: `src/specs/009-generate-teaching-lessons/spec.md`
- **Target Level**: TOEIC 650 across **all 7 TOEIC Parts (Parts 1–7)** for Vietnamese students and early-career learners
- **Scope Expanded by Owner**: 10 lesson packages total — 4 Listening teaching-only packages (Parts 1–4) + 6 Reading mixed packages (2× Part 5 Grammar [5 questions each], 2× Part 6 Vocabulary/Text Completion [4 questions each per standard TOEIC Part 6], 2× Part 7 Reading Comprehension [5 questions each] = 20 teaching/tips blocks + 28 practice questions)
- **Default World Placement (Night City, Level 1)**:
  - Part 1: **Night Market** (`night-market`)
  - Part 2: **Pixel Alley** (`pixel-alley`)
  - Part 3: **Dispatch Hub** (`dispatch-hub`)
  - Part 4: **Data Archive** (`data-archive`)
  - Part 5: **Net Café** (`net-cafe`)
  - Part 6: **Corpo Plaza** (`corpo-plaza`)
  - Part 7: **Media Tower** (`media-tower`)
- **User-Testing Scope**: No additional user-testing round (existing 10 participants remain sufficient per team agreement)
- **Review Date**: 2026-12-14

## 2. Package-Level Review Summary (10 Packages)

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

| # | Package File (`src/database/seeds/teaching_lessons/`) | Lesson Slug | Part & Skill | Night City Building | Teachings + Tips | Questions | Validator | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `teaching-part1-photos.json` | `s5-teaching-part1-photos` | Part 1 (`listening`) | Night Market | 2 (`strategy`, `tips_tricks`) | 0 (teaching-only) | `0` (Pass) | Approved |
| 2 | `teaching-part2-qa.json` | `s5-teaching-part2-qa` | Part 2 (`listening`) | Pixel Alley | 2 (`strategy`, `tips_tricks`) | 0 (teaching-only) | `0` (Pass) | Approved |
| 3 | `teaching-part3-conversations.json` | `s5-teaching-part3-conversations` | Part 3 (`listening`) | Dispatch Hub | 2 (`strategy`, `tips_tricks`) | 0 (teaching-only) | `0` (Pass) | Approved |
| 4 | `teaching-part4-talks.json` | `s5-teaching-part4-talks` | Part 4 (`listening`) | Data Archive | 2 (`strategy`, `tips_tricks`) | 0 (teaching-only) | `0` (Pass) | Approved |
| 5 | `grammar-part5-tenses-connectors.json` | `s5-grammar-part5-tenses-connectors` | Part 5 (`reading`) | Net Café | 2 (`grammar`, `tips_tricks`) | 5 | `0` (Pass) | Approved |
| 6 | `grammar-part5-word-forms-prepositions.json` | `s5-grammar-part5-word-forms-prepositions` | Part 5 (`reading`) | Net Café | 2 (`grammar`, `tips_tricks`) | 5 | `0` (Pass) | Approved |
| 7 | `vocab-part6-office-communication.json` | `s5-vocab-part6-office-communication` | Part 6 (`reading`) | Corpo Plaza | 2 (`vocabulary`, `tips_tricks`) | 4 | `0` (Pass) | Approved |
| 8 | `vocab-part6-customer-service.json` | `s5-vocab-part6-customer-service` | Part 6 (`reading`) | Corpo Plaza | 2 (`vocabulary`, `tips_tricks`) | 4 | `0` (Pass) | Approved |
| 9 | `reading-part7-workplace-notices.json` | `s5-reading-part7-workplace-notices` | Part 7 (`reading`) | Media Tower | 2 (`strategy`, `tips_tricks`) | 5 | `0` (Pass) | Approved |
| 10 | `reading-part7-schedule-announcements.json` | `s5-reading-part7-schedule-announcements` | Part 7 (`reading`) | Media Tower | 2 (`strategy`, `tips_tricks`) | 5 | `0` (Pass) | Approved |

## 3. Manual Review Findings & Fixes

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

| Finding ID | Scope | Issue Identified | Action Taken | Re-Validated |
| --- | --- | --- | --- | --- |
| MR-01 | `vocab-part6-office-communication.json` | Initial draft clustered 4/5 answers on option `A`. | Rebalanced options (`A`, `C`, `B`, `D`, `B`) and updated distractor references in explanations. | Yes (`--validate` exit `0`) |
| MR-02 | `grammar-part5-tenses-connectors.json` | Initial draft had 3/5 answers on option `A`. | Moved Q3 (`approves`) to `D` (`B`, `A`, `D`, `C`, `A`). | Yes (`--validate` exit `0`) |
| MR-03 | All packages | Initial 3-package draft focused heavily on Part 5 (2/3 packages) and omitted Parts 1–4 and Part 6. | Expanded to 10 packages covering all 7 TOEIC Parts (4 Listening teaching-only + 6 Reading mixed evenly across Parts 5, 6, 7). | Yes (`--validate` exit `0`) |

## 4. Per-Package Content, Answer Key, Explanation & Tips Checklist

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

### 4.1 Listening Teaching-Only Lessons (Parts 1–4)

- [x] **Part 1 (`s5-teaching-part1-photos`)**: Strategy (people vs. objects, active continuous vs. passive state) + tips (similar-sounding traps, half-true distractors); clean Vietnamese UTF-8; 0 questions (no audio dependency).
- [x] **Part 2 (`s5-teaching-part2-qa`)**: Strategy (Wh- vs. Yes/No vs. indirect answers) + tips (word-repetition & homophone traps); clean Vietnamese UTF-8; 0 questions.
- [x] **Part 3 (`s5-teaching-part3-conversations`)**: Strategy (3-question preview, turn order, graphic cross-reference) + tips (paraphrase, pivot words); clean Vietnamese UTF-8; 0 questions.
- [x] **Part 4 (`s5-teaching-part4-talks`)**: Strategy (3-part talk structure: intro/detail/action) + tips (implied-meaning context, keyword scanning); clean Vietnamese UTF-8; 0 questions.

### 4.2 Reading Part 5 — Grammar (`Net Café`)

- [x] **`s5-grammar-part5-tenses-connectors`** (2 teachings + 5 questions): Q1=`B` (`Despite`), Q2=`A` (`is`), Q3=`D` (`approves`), Q4=`C` (`inspected`), Q5=`A` (`since`). All prompts have `____`, `passage=null`, 4 distinct options, unambiguous keys, accurate Vietnamese explanations.
- [x] **`s5-grammar-part5-word-forms-prepositions`** (2 teachings + 5 questions): Q1=`C` (`thoroughly`), Q2=`A` (`prior`), Q3=`D` (`whose`), Q4=`B` (`operation`), Q5=`C` (`for`). All prompts have `____`, `passage=null`, 4 distinct options, unambiguous keys, accurate explanations.

### 4.3 Reading Part 6 — Vocabulary & Text Completion (`Corpo Plaza`)

- [x] **`s5-vocab-part6-office-communication`** (2 teachings + 4 questions): Cohesive office email passage `[1]`–`[4]` (standard TOEIC Part 6 count); Q1=`A` (`distribute`), Q2=`C` (`reimbursed`), Q3=`B` (`mandatory`), Q4=`D` (`adjacent`). Context clues align across blanks; explanations clear.
- [x] **`s5-vocab-part6-customer-service`** (2 teachings + 4 questions): Cohesive customer warranty notice `[1]`–`[4]` (standard TOEIC Part 6 count); Q1=`A` (`warranty`), Q2=`C` (`within`), Q3=`B` (`arrange`), Q4=`D` (`original`). All distractors distinct and level-appropriate.

### 4.4 Reading Part 7 — Reading Comprehension (`Media Tower`)

- [x] **`s5-reading-part7-workplace-notices`** (2 teachings + 5 questions): Original Harborview Logistics memo; Q1=`B`, Q2=`C`, Q3=`B`, Q4=`A`, Q5=`C`. Every answer verified against passage text; paraphrase traps explained.
- [x] **`s5-reading-part7-schedule-announcements`** (2 teachings + 5 questions): Original Green Tech Symposium announcement; Q1=`B`, Q2=`C`, Q3=`A`, Q4=`D`, Q5=`B`. Times, rooms, capacity limits, and complimentary vs. paid items internally consistent.

## 5. Automated Test, Import, Display & Security Verification Evidence

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

| Check | Command / Environment | Result | Notes |
| --- | --- | --- | --- |
| Python unit tests | `python3 -m unittest discover -s scripts -p "test_generate_teaching_lessons.py" -v` | PASS (8/8) | Covers all 10 packages, all 7 Parts, boundary & rejection cases |
| JSON validation | `python3 scripts/generate_teaching_lessons.py --validate src/database/seeds/teaching_lessons` | PASS (10/10, exit `0`) | 20 teaching/tips blocks + 28 questions validated |
| Go unit & live PostgreSQL integration tests | `cd src && TEST_DATABASE_URL="$DSN" go test -v ./server/modules/content -run TestDraftImport && go test ./server/cmd/ingest/...` | PASS (0 skips) | Covers Parts 1–4 teaching-only, Parts 5–7 mixed, auto-group compilation, idempotency, rollback, strict JSON |
| Frontend `LessonStudy` tests | `cd src/client && npm test -- --run features/lessons/LessonStudy.test.tsx` | PASS (18/18) | Verifies teaching-only & mixed lesson rendering |
| Live DB ingest (`-publish`) & idempotency | Ephemeral `postgres:18` (`littlebird_ingestion_dev`), `go run ./server/cmd/ingest ... -publish` × 2 | PASS (10/10 published; 10/10 retry `created=false`) | Verified `10` published lessons, `20` teachings, `28` questions, `10` `fg04_lesson_manifests`; all 7 Night City buildings populated (`1,1,1,1,2,2,2`) |
| Non-admin rejection & pre-submission redaction | `cmd/ingest -admin-id $LEARNER_ID` + `delivery/projection.go` | PASS | Learner UUID rejected (exit 1); pre-submission `correctOptionId`/`explanation` redacted by FG04 projection |

## 6. Expansion Addendum — 21 Packages Across All 7 Parts (3 per Part)

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

Following review of all FG04 TOEIC formats (`src/server/modules/lessons/testsupport/fixtures.go`), 11 additional original packages were generated, manually reviewed, validated, embedded into `littlebird-migrate`, and uploaded to R2 `littlebird-staging/teaching-lessons/` (**total: 21 packages — 3 per Part across Parts 1–7, 42 teaching/tips blocks, 42 Reading practice questions**; zero copyrighted ETS text):

- **Part 1 (`Night Market`)**: `+2` (`s5-teaching-part1-positions-prepositions`, `s5-teaching-part1-similar-sounds`)
- **Part 2 (`Pixel Alley`)**: `+2` (`s5-teaching-part2-yesno-tags`, `s5-teaching-part2-choices-requests`)
- **Part 3 (`Dispatch Hub`)**: `+2` (`s5-teaching-part3-three-speakers-graphics`, `s5-teaching-part3-implied-meaning`)
- **Part 4 (`Data Archive`)**: `+2` (`s5-teaching-part4-voicemails-announcements`, `s5-teaching-part4-tours-broadcasts`)
- **Part 5 (`Net Café`)**: `+1` (`s5-grammar-part5-conditionals-participles`, 5 questions: `A`, `C`, `B`, `D`, `C`)
- **Part 6 (`Corpo Plaza`)**: `+1` (`s5-vocab-part6-sentence-insertion`, 4 questions: `A`, `B`, `A`, `C`)
- **Part 7 (`Media Tower`)**: `+1` (`s5-reading-part7-multi-passage-inference`, 5 questions: `B`, `C`, `D`, `A`, `B`)
- **Verification**: Python `unittest` (`8/8 PASS`), `--validate` (`21/21 PASS`), `go test ./server/cmd/migrate/... ./server/modules/content/... ./server/cmd/ingest/...` (`PASS`), live DB `cmd/migrate` (`11 newly published`), R2 `littlebird-staging/teaching-lessons/` (`21` objects).

## 7. Full 10-Test Curriculum Expansion — 70 Packages (10 per Part, Test 01–10)

Performed by: Huỳnh Thanh Phúc (AI-assisted) | Reviewed by: Pending peer review | Edited by: Huỳnh Thanh Phúc

Expanded `scripts/generate_teaching_lessons.py` with a 49-lesson progressive Test 04–10 curriculum table (`CURRICULUM_TEST_04_TO_10`) alongside the 21 base lessons (Tests 01–03), delivering **70 validated packages (10 per Part across Parts 1–7, 140 teaching/tips blocks, 42 Reading practice questions)** covering the full 10-test TOEIC track (Test 01–10):

- **Each TOEIC Part (Parts 1–7)**: 10 distinct progressive lessons (`Test 01` → `Test 10`), each with dedicated instructional content and actionable TOEIC tips in clean UTF-8 Vietnamese/English (100% original team-authored content, zero copyrighted ETS text).
- **Distribution**: 10× Part 1 (`Night Market`), 10× Part 2 (`Pixel Alley`), 10× Part 3 (`Dispatch Hub`), 10× Part 4 (`Data Archive`), 10× Part 5 (`Net Café`, incl. 3 mixed sets / 15 Qs), 10× Part 6 (`Corpo Plaza`, incl. 3 mixed sets / 12 Qs), 10× Part 7 (`Media Tower`, incl. 3 mixed sets / 15 Qs).
- **Automated Verification**: Python `unittest` (`8/8 PASS`), `--validate` (`70/70 PASS`), `go test ./server/cmd/migrate/... ./server/modules/content/... ./server/cmd/ingest/...` (`PASS`), live DB `go run ./server/cmd/migrate` (`49 newly published`, total 70 embedded & published), and synced to R2 `littlebird-staging/teaching-lessons/` (`70` objects).
