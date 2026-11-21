# Dataset Ingestion Plan

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

## Scope and gates

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

Baseline: feat/fg04-lessons-validation. Preserve revised FG04 artifacts and unrelated edits.
No schema changes. The user explicitly confirmed educational, noncommercial development use
of the supplied Drive source. Record user_authorized scope separately from a verified license;
continue private processing without asking again. Retain the original pilot as independent tests.
No publication, production target, public extracted assets, or guessed answers.

## Source mapping

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

| Intermediate content | Current destination | Gate |
| --- | --- | --- |
| dataset/test/part | lessons.slug, toeic_part, skill | Stable slug; draft only |
| Part 5 sentence | questions.prompt | Four choices and explicit blank |
| Ordered choices | question_options.label/text | A-D, nonempty and distinct |
| Official key label | answer_keys.correct_option_id | Resolve within that question |
| Explanation | questions.explanation | Required; no invented text |
| Groups, multiple passages, images, transcripts | No lossless destination | Preserve JSON; block import |
| Rights, page provenance, source IDs | Private sidecar manifest/normalized JSON | No public metadata |
| Audio | questions.audio_url exists | Protected/shared-resource model still missing |

Current FG02 has flat single_choice questions, optional passage/audio_url and immutable published
lessons. It does not implement the revised FG04 nine-format resource/version contract. Even
Part 5 import is an authoring pilot, not complete FG04 acceptance. FG03 consumes published
content; this pipeline never changes diagnostic definitions or placement.

## Sequence and verification

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

1. Re-scan Drive folder metadata recursively; keep restricted bytes remote.
2. Establish private workspace, SHA-256-bound rights declaration, page extraction and JSON contracts.
3. Extract original PDF/DOCX/audio/image fixtures; flag OCR and ambiguous layouts for review.
4. Parse only explicit reviewed question/answer sections; join by test and question identity.
5. Validate all records before importing complete supported Part 5 units.
6. Reuse FG02 validators and repository helpers inside one PostgreSQL transaction per lesson.
7. Verify rollback, retry, idempotency, authorization and draft-only learner invisibility.
8. Record exact results and remaining licensing, educational and schema approval boundaries.

Proposed later extension, requiring FG02/FG04 owner approval: versioned groups/resources with
ordered membership, protected transcripts and spoken options, blank/insertion references,
provenance/rights review and retention. Do not add those tables in this task.
