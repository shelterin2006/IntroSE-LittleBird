# FG04 Data Model
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Entities and Constraints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

UUID PKs, UTC timestamps; Thân owns shared attempt migrations and coordinates FG03 result extension.

| Entity | Fields and invariants |
| --- | --- |
| `attempts` | user FK; lesson/diagnostic kind; nullable target FKs with CHECK exactly one target matches kind; content_version; in_progress/submitted status; started_at/submitted_at; nullable correct_count/total_count; index user + started_at |
| `attempt_items` | attempt FK, question FK, position; UNIQUE attempt + question and attempt + position; immutable after creation |
| `attempt_answers` | attempt/question/selected_option IDs; UNIQUE attempt + question; composite FK to item membership and option/question pair; nullable server-written is_correct |
| `attempt_results` | UNIQUE attempt FK; schema_version, overall accuracy, item_feedback JSONB; immutable final server-calculated feedback snapshot |
| `diagnostic_results` (FG03-owned) | UNIQUE attempt FK; scoring version and placement/skill counts; committed with final diagnostic result |

Unanswered items have no answer row; feedback records selectedOptionId=null and isCorrect=false. Store one feedback entry per immutable item, including correct option and explanation; expose only after submitted state. Result JSON schema is server-validated/versioned, not client-provided.

## State, Grading, and Concurrency
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Start transaction locks target availability and source lessons in deterministic order, verifies publication/nonempty membership, then writes attempt/items. Rollback leaves neither partial attempt nor missing membership.
- Save transaction locks attempt row, verifies owner and in_progress, verifies item/option membership, then upserts one answer. A save committed before submit is included; a save after finalization is rejected.
- Submit locks the same attempt row. If already submitted, return the stored complete result. Otherwise load all items/saved selections/server keys, grade, compute FG03 placement if diagnostic, write result(s)/counts/state, and commit once.
- Grader contract: `grade(items, savedAnswers, serverKeys) → {correctCount,totalCount,itemResults}`. Reject corrupt membership/key input rather than invent a grade; zero-item attempts are invalid.
- Accuracy = correctCount × 100 / totalCount; display at most two decimals. FG03 compares exact ratios, not rounded accuracy.
- Failure during result/placement persistence rolls back the whole submission; retry remains safe. No learning reward side effects exist in this slice.
