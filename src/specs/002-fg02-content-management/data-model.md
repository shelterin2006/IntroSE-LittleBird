# FG02 Data Model
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Entities and Constraints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

UUID PKs, UTC timestamps, FKs; Dũng owns content migrations.

| Entity | Fields and invariants |
| --- | --- |
| `lessons` | UNIQUE slug; title, description, part 1–7, skill listening/reading, draft/published/archived status, positive version, creator user FK |
| `questions` | Lesson FK; prompt, single_choice type, position, optional passage/audio URL, explanation; UNIQUE lesson + position |
| `question_options` | Question FK, label, text; UNIQUE question + label and UNIQUE question + id for composite FKs |
| `answer_keys` | UNIQUE question FK, correct option ID; composite FK question + option guarantees same-question membership |
| `teachings` | Existing Unified V6 lesson FK; kind, title, body_md, display_phase and positive position. Lesson-owned rows inherit Part, skill and lifecycle; this Repair revision adds no column or migration. |

Proposed bounds for contract review: slug 1–100 lowercase alphanumeric/hyphen; title 1–200; description ≤4,000; prompt/passage ≤20,000; explanation 1–10,000; option text 1–2,000; URL ≤2,048; position ≥1. Option labels are A/B/C or A/B/C/D; enforce 3–4 options and one key transactionally. Empty required strings after trimming are invalid.

## Lifecycle and Relationships
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- `draft → published → archived`; no in-place return to draft or republish of archived material in this slice.
- Publication checks at least one valid question or teaching, rejects empty content, validates each present collection and preserves skill/Part consistency. Question-bearing lessons require option/key integrity, explanations and Part-specific approved resources; applicable Parts 1–4 questions require audio and Parts 5–7 use Reading. Teaching-bearing lessons require valid kind, title, body, phase and order. Mixed composition is permitted when both collections are valid.
- Published lessons and every dependent question/option/key are immutable. Replacement is a separate draft with new identity/slug and incremented version supplied under reviewed authoring rules.
- Referenced content cannot be physically deleted; unreferenced drafts may be deleted. Diagnostic FKs and attempt membership retain history.
- Publication/archive locks the lesson row; attempt start uses the same row lock and rechecks availability. Multi-lesson diagnostic starts acquire content locks in sorted-ID order.
- Index publication/part filters and question/option FKs. All learner serialization excludes keys/explanations until FG04 releases submitted feedback.
