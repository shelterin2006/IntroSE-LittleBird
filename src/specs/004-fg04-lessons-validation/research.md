# FG04 Research and Decision Proposals

**Original design:** 2026-11-12 | **Revised:** 2026-11-18. Documentary decisions and database-free implementation evidence, not human approvals or production acceptance.

## Sources and Findings

Read the project Constitution and technology baseline, canonical Vision/Project Plan FG04 boundaries, FG01-FG03 specs and relevant content/diagnostic contracts. The canonical scope includes Listening Parts 1-4 and Reading Parts 5-7; timed mocks belong to FG10. Earlier flat single_choice DTOs, per-question resources and six-question samples cannot demonstrate all requested structures. The user-approved 2026-11-18 revision replaces EASY/MEDIUM/HARD with the canonical ten-level/7,500-EXP taxonomy. No specific diagnostic pause/replay restriction was found in the inspected feature artifacts.

Official reference pages checked 2026-11-16: [ETS Listening/Reading format](https://www.ets.org/toeic/about/listening-reading.html) and [IIBC format/content](https://www.iibc-global.org/english/toeic/test/lr/about/format.html). They support a 200-item test with 45-minute Listening/75-minute Reading answering sections; examination quantities do not impose lesson sizes. The question format conventions inform the resource matrix in spec.md. Untimed practice replay is a product rule, not a claim about official examination playback.

Do not reproduce official sample questions/audio merely because they are public. Original/licensed media and curator-reviewed content remain required. The Vision's ETS extraction wording requires a rights review; no permission is inferred here.

## Decisions Proposed for Review

| Proposal | Reason / limit |
| --- | --- |
| Separate format from SINGLE_CHOICE answer type | All nine formats use one selected option; fill blanks/insertion are predefined choices, not free-text grading |
| Group/resource descriptors with stable versions | Share audio/documents, preserve whole-group membership, document order and marker references without duplication |
| Exact option count per Part | Three in Part 2, four elsewhere; FG02's generic 3-or-4 contract must be refined separately |
| Conditional active projections | Parts 1/2 labels only; suppress spoken text, keys, transcripts, explanation/evidence server-side, including nested resources/cache/metadata |
| Retain original attempt manifests/content | Replacements/archive cannot mutate questions/options/media/passages/keys/review; no live mutable URL as sole history reference |
| One pure per-question grader | Correct=1, other outcomes=0; no group score/negative marking; exact counts drive placement |
| Persist complete counts/skill/Part feedback | Mutually exclusive outcomes reconcile; absent categories not assessed; no official scaled-score conversion |
| Atomic placement/base result/state | FG03 derives placement and writes through transaction-scoped persistence, never another network request or independent commit |
| Serialize save/submit with same attempt lock | One stable result and no post-submit edits; real database tests must establish the guarantee |
| Lock target/source content during start | Prevent archive/start partial membership; deterministic order across source lessons |
| Backend-first with memory test adapter | No database prerequisite for domain validation/grading/service/HTTP tests; memory rollback/serialization is not SQL integrity or restart durability |
| Native DOM/audio renderers | Shared resources, keyboard interaction, pause/replay and structured passages without extra world/timer/audio-analysis machinery |
| Separate expanded test fixture set | Preserve FG03 two-lesson/six-item baseline while testing nine formats and both Part 3 speaker counts in ten groups/22 items plus variants |

Lock-order proposal: start locks target then referenced source lessons sorted by ID; save/submit lock attempt then answer/result records. Confirm overlap/deduplication and isolation semantics with the actual FG02 schema and migration tooling. Temporary media failures offer retry without changing original membership or corrupting grades.

## Cross-Feature Contract Changes

- FG01 remains identity/role/CSRF provider; apply guards to new resource/review paths without new auth design.
- FG02 separately reviews groups, protected spoken fields/transcripts, media/document versions, exact Part rules, marker/evidence links, Question Level/tags, rights/review records, readiness and retention. FG04 does not own those authoring screens or source tables.
- FG03 separately reviews group-aware diagnostic selection/declared subsets, playback policy, additive common skillResults and atomic extension. Baseline sample size is unchanged unless approved.
- FG04 Markdown model/HTTP/task proposals are synchronized by explicit user instruction, overriding the attached prompt's default spec-only editing scope. Other features and application files remain untouched.

## Implementation Blockers and Evidence

Assigned Jira, approved shared interfaces/schema, educational/rights review, diagnostic playback policy, PostgreSQL version/driver/migrations, exact dependency manifests and build compatibility, retained-resource delivery/caching strategy and performance protocol remain pending. Scope decisions cannot be inferred from filling these documents.

T001-T025 cover database-free backend work, T026-T040 database/migrations/adapters/seed and actual module integration, T041-T050 UI/acceptance/delivery evidence. Approved interfaces/toolchain may block affected tasks; database absence alone need not block logic. The shared AI log is `../AI-LOG.md`, outside the writable source workspace; contributor handoff remains T049. No log entry, runtime pass or independent review is claimed.

## Database-Free Implementation Baseline (2026-11-18)

Performed by: Nguyễn Diệp Thân (with AI assistant) | Reviewed by: Huỳnh Thanh Phúc | Edited by: Nguyễn Diệp Thân (with AI assistant)

The implementation reuses the checked-in `src/go.mod`, chi router, shared `httpx` envelopes and FG01 principal contract. FG04 code is isolated under `server/modules/lessons/`; `server/cmd/fg04dev` is the only memory/persona entrypoint and production `server/cmd/api` does not import it. This resolves the local layout/toolchain choice without approving deployment architecture.

R1-R5 are represented in executable types, validators and fixtures: format is separate from SINGLE_CHOICE, database-free services use transaction ports, learner projections are group/resource aware, FG02/FG03 ownership stays explicit, and the FG03 six-question fixture remains separate from the FG04 ten-group/22-question fixture. FG02's currently implemented flat content schema still cannot supply these richer descriptors, so its adapter/history/rights contract remains a Milestone 2 gate. FG03 still owns the final placement thresholds and approved diagnostic playback policy. No Jira issue identifier, cross-feature owner approval, educational approval or independent review was supplied in this implementation session.

## PostgreSQL Integration Decision (2026-11-19)
Performed by: Codex (AI-assisted implementation) | Reviewed by: Pending FG01/FG02/FG03 owner review | Edited by: Codex

The repository already pins PostgreSQL 18 through `docker-compose.dev.yml`, pgx v5.13.0 in
`go.mod`, and the embedded ordered migration runner in `server/shared/db`. FG04 reuses those
decisions rather than adding a second driver or migration framework. Migration ownership is
users/sessions (FG01), content (FG02), profiles/diagnostic extension (FG03), then attempt
membership/answers/results (FG04). The initial FG04 migration is `0005_fg04_attempts`.

Start transactions lock published lesson rows in ascending UUID order before inserting immutable
membership. Save and submit lock `lesson_attempts` first; answers and result rows follow. This
common order avoids save/submit deadlocks and preserves archive/start ordering. Attempt manifests
and results retain complete versioned JSON snapshots while normalized group/item/resource and
answer rows provide uniqueness, membership, option and deletion constraints. Human approval of
the richer FG02 authoring model and the final FG03 placement policy remains pending.
