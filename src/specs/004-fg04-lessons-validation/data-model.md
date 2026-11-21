# FG04 Data Model
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

**Revised:** 2026-11-18. Proposed design with a database-free domain implementation, not installed FG04 migrations or an approved FG02 schema. Domain constraints originate in [spec.md](spec.md); exact storage mapping remains a shared-schema review item. UUID identifiers and UTC timestamps retain the existing design baseline.

## Ownership and Content Types
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

FG02 owns published lessons, question groups, questions/options/keys, resources, educational review and provenance. FG04 consumes immutable descriptors; the names below do not authorize new competing FG02 tables. FG03 owns diagnostic definitions and placement results.

| Concept | Required constraints |
| --- | --- |
| Classification | skill listening/reading; Part 1-7; format PHOTO_DESCRIPTION, QUESTION_RESPONSE, CONVERSATION, SHORT_TALK, SENTENCE_COMPLETION, TEXT_COMPLETION, SINGLE_PASSAGE, DOUBLE_PASSAGE or TRIPLE_PASSAGE; answerType SINGLE_CHOICE; Question Level integer 1-10; nonempty topic and at least one skill tag |
| Group descriptor | id/version, Part/format, unique ordered question membership, ordered shared resource references/versions/roles, applicable instructions; convention standard or instructional_subset; subset requires source group/version and explicit members |
| Question descriptor | id/version, group reference/version, position, classifications, conditional prompt/instructions, ordered options, original key/explanation, resource references, blank/insertion links, conditional evidence and transcript references |
| Option | Stable id tied to one question version; exact Part-specific labels/count: Part 2 A-C (3), all others A-D (4); one key from that option set; nonempty distinct content after trimming/case normalization |
| Resource | Stable id/version; audio/photo/graphic/passage/structured-document kind; source/usage rights, review reference, availability/compatibility evidence, visibility class; original content retained while referenced |
| Spoken content | Part 1/2 descriptions/options and Part 2 spoken prompt exist in protected descriptors; learner-active option projections include id/label only; Listening transcript protected until submitted |
| Passage structure | Ordered documents/blocks/paragraphs/tables/messages and explicit marker identities; no answer-revealing annotations in active projections |
| Blank | Parts 5/6 refer to explicit blank; standard Part 6 four distinct blanks bijectively map to four questions |
| Insertion marker | Part 7 insertion choices bind to four distinct valid positions in an identified passage version |
| Review and provenance | Nonempty source/original author, usage-rights basis/restrictions and recorded educational review; record presence is structural, actual correctness/rights require FG02 review |

Part 1 requires one photograph and audio with four descriptions. Part 2 requires spoken question/statement and three responses. Standard Parts 3/4 share one audio across three questions; Part 3 speaker count is two or three. Standard Part 6 shares one passage/four blanks across four questions. Part 7 has exactly one/two/three ordered passages according to format; resource-complete instructional subsets are explicitly labeled. Every referenced optional graphic becomes required for its question. See the specification matrix for full content requirements.

Question Level is an integer from 1 through 10 and is stored with each immutable question version. The canonical catalog supplies its display name, cumulative EXP interval and learning focus; Lv10 begins at 7,500 EXP, has no upper bound and carries a 650 full-mock target as metadata. EXP event generation, award amounts and learner EXP persistence are not FG04 attempt fields.

## Attempt Persistence Proposal
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

Thân owns shared attempt migrations, coordinating FG02 reference/version retention and FG03 placement persistence. Physical table/column names are proposals until shared review; the earlier tables remain the starting point.

| Proposed entity | Fields and invariants |
| --- | --- |
| attempts | id, user FK, lesson/diagnostic kind, nullable target references with CHECK exactly one target matches kind, target/content version, in_progress/submitted state, started_at/submitted_at; nullable final counts; index user + started_at |
| attempt_groups | Attempt membership with group id/version, unique attempt + group position and attempt + group identity/version; convention/source-subset metadata; immutable original instructions and ordered resource manifest |
| attempt_items | Attempt/group membership, question id/version, unique attempt + question identity and attempt + global position; original skill/Part/format, option identities/order and question/resource/marker references; immutable after creation |
| attempt_resources | Immutable manifest of referenced resource id/version/role/visibility and retained content reference; deduplicated shared resources; protected original keys/explanations/transcripts/evidence accessible only through privileged readers |
| attempt_answers | UNIQUE attempt + question; selected option belongs to original item/option version; composite membership/option constraints; optional server-written is_correct; no row for unanswered |
| attempt_results | UNIQUE attempt FK; versioned immutable server-calculated overall counts/accuracy, skillResults, partResults, ordered item feedback and review references; JSONB schema validated server-side |
| diagnostic_results (FG03-owned) | UNIQUE attempt FK; scoring version, starting stage, weak skills and agreed skill counts; committed with shared result in the same transaction |

Choose reviewed retained immutable references or materialized snapshots for source content. Either must preserve original group/question/option order, passages/markers, audio/image/graphic versions, keys, transcripts, explanations and evidence after replacement/archival. A live mutable URL is insufficient version retention. Do not put protected values into public content blobs or serialize internal snapshots directly.

Shared options/keys may need version-aware composite reference keys; actual FKs depend on the reviewed FG02 schema. Application validation alone cannot replace database membership/uniqueness integrity tests. Prevent mutation/deletion of retained content/results through reviewed repository/permission/constraint mechanisms.

## Result Shape and Arithmetic
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

Overall and each included skill/Part retain totalCount, correctCount, incorrectAnsweredCount and unansweredCount. All counts are nonnegative integers; correct + incorrect answered + unanswered = total; total equals immutable item membership. Accuracy = correctCount x 100 / totalCount, displayed at most two decimals; placement compares exact ratios.

- Item feedback contains question/group identities/versions, skill/Part, selectedOptionId (null if unanswered), correctOptionId, isCorrect, outcome correct/incorrect_answered/unanswered, explanation and protected review resource/evidence references.
- Every item appears once in global original order, including unanswered items with selectedOptionId=null and isCorrect=false. Do not score a group as one item or double-count unanswered under incorrect answered.
- skillResults enumerates listening/reading and partResults Parts 1-7. Absent categories use assessmentStatus=not_assessed, all counts zero and accuracy=null. Included all-unanswered categories use assessed, total>0 and accuracy=0; this is practice accuracy, not proficiency.
- The FG03 existing skillResults field is extended by agreement rather than duplicated; FG03 placement/scoringVersion remains its own result contribution. All diagnostic aggregates must agree with base counts.
- Proposed first grouped result schemaVersion=1 requires final shared contract review; no existing deployed schema or migration compatibility is claimed.
- The immutable result also stores practiceScoreEstimate status and, when available, methodVersion, testFormId, conversionTableVersion, policyVersion, per-skill sample/correct/raw100/score values, extrapolation flags and optional combined total. Missing or invalid estimation configuration records an unavailable reason and does not block the base result.

## State, Transactions and Concurrency
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

1. Start locks lesson/diagnostic availability and source lessons in deterministic sorted-ID order. Check publication, structural validity, review/resource readiness and complete groups/declared subsets inside the boundary; write all original manifests/items or none.
2. Save locks the attempt row, checks owner and in_progress, validates original item/option membership, then upserts one selection. No keys/grades accepted from clients.
3. Submit locks the same attempt row. Return stored complete result if submitted; otherwise read original items/saved selections/privileged keys, run pure per-question grading, derive aggregate breakdowns and FG03 placement if diagnostic, persist all results/counts/state and commit once.
4. Save committed before submit is included; save after finalization is refused. Result/placement failures roll back every finalization write. Retry does not run a second independent placement transaction.
5. Content archival cannot delete existing versions. Start/archive follows FG02's same lock protocol; no check-then-copy outside the transaction. Existing attempts use retained original descriptors even if source discovery now hides them.
6. Memory test adapter may serialize with one coarse lock and copy-on-write rollback. It proves service behavior only; SQL constraint/lock/durability and independent-connection races are verified in the later database stage.

The grader remains grade(items, savedAnswers, serverKeys), independent of presentation/storage. Reject empty/corrupt membership, keys, options or classifications without inventing a result. A transient media playback failure does not change stored item membership or automatically invalidate otherwise intact authoritative keys.

## Pending Cross-Feature Decisions
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

FG02 must review group/resource/version/marker/protected-spoken-field authoring and publication contracts, resource readiness, rights and retention. FG03 must review group-aware diagnostic sampling, playback policy and additive skillResults fields. Database version/driver/migrations and final manifest-versus-snapshot representation await technical review. This document defines no new administrative endpoints and does not amend another feature's specification.
