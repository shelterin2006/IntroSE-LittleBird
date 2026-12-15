# Implementation plan for PostgreSQL-backed Birdie RAG

Owner Nguyễn Diệp Thân · Branch `feat/birdie-rag` · Target `staging` · [Jira TASK-92](https://nguyendiepthan.atlassian.net/browse/TASK-92)

## Summary

Unify the Birdie widget around one grounded ask action. Add deterministic prompt validation in Go and expand PostgreSQL retrieval to all eligible lessons when the learner asks from the Map. Scope a lesson request to its published edition and a review request to the selected question in the submitted attempt. Render server-validated citations in the widget. [Feature specification](spec.md)

## Technical context

- Go 1.27 with the Go 1.27.3 toolchain, React and Vite with strict TypeScript, and the application's PostgreSQL pool. The repository baseline defines the frontend and toolchain versions. [Technology requirements](../../../requirements.txt)
- Use the existing `/api/birdie/availability` and `/api/birdie/chat` endpoints. Experiential Labs serves DeepSeek for grounded text and Luna for eligible fallback. Provider deadlines, the 10,000 daily output-token budget and shared input/output limits apply to both routes.
- Use the existing PostgreSQL catalogue, publication manifests and attempt snapshots. Rank approved excerpts with the existing bilingual phrase scoring. Use the existing schema and dependencies, with bounded database reads and model payloads.

## Constitution check

| Risk | Control and verification |
| --- | --- |
| Cross-lesson reads or exposure of draft, locked or assessment content | Apply publication, learner access and content approvals before ranking. Search across that eligible catalogue on the Map and constrain lesson requests to the supplied lesson ID. For review, require an owned submitted lesson, result and item membership. Test forged IDs, protected assessment fields and a Map match outside the current district. |
| Answers that change after republication | Use the question version and explanation pinned to the attempt. Supplement it with teaching only when the authorized published edition matches the attempt's lesson version. Verify with a fixture that republishes the lesson after submission. |
| Sensitive content or instructions sent to the model | Use explicit field projections and versioned content approvals. Exclude student answers and protected teaching from the wrong phase. Run the existing outbound-text checks on the final prompt and verify that the mock transport receives only the allowed excerpts. |
| Prompts claim admin authority or request private user or database data | Apply deterministic bilingual phrase and intent rules at the start of chat processing. Deny with a generic error and perform zero retrievals or provider calls. Continue to enforce server-side authorization on every source. |
| Fabricated citations or unsafe rendering | Validate each cited ID against the exact excerpts sent. Resolve source titles on the server and render them as text in React. Test empty, duplicated and unrelated IDs. |
| Regressions in policy, availability or accounting | Add companion unit tests for changed business rules and PostgreSQL integration tests with a mock provider. Verify browser visibility, token accounting and fallback behavior before independent review of the staging PR. |
| Review access changes between fallback validation and the provider write, or empty transactions consume pool connections | Guard question review writes with row locks on the attempt, item and result. Keep grounded review restricted to submitted lessons. Release the transaction on write completion and bypass review transactions for Map and lesson retrieval. Test ordering with a paused mock transport. |

## Data and contract

| Context | PostgreSQL reader and source projection |
| --- | --- |
| `WORLD_MAP` | Use the authenticated learner's readable catalogue across all districts. Reuse the publication and access policy of `ListPublishedReadOnly` and the direct lesson reader. Search approved lesson titles and descriptions, learner-visible question prompts and learner-visible teaching from the published manifests across that catalogue. The request supplies no lesson, map or attempt identifiers. |
| `LESSON_TEACHING` | Read one authorized published edition using `PublishedLessonReadOnly`. Reuse the Map text projection for that edition only. Include approved visible question prompts in question-only lessons and visible teaching when present. |
| `QUESTION_REVIEW` | Resolve the lesson ID and version from the owned, submitted attempt. Read the selected item's pinned version and its matching stored result through the existing review reader. Project only the question prompt, permitted passage belonging to that question, and the explanation. Consider relevant teaching from that lesson only if the authorized published edition equals the attempt's version and the teaching is visible in review. If that edition is unavailable, retrieve from the pinned question alone. |

Use `BIRDIE_APPROVED_LESSONS` for published lesson metadata and teaching and `BIRDIE_APPROVED_QUESTIONS` for the exact question version in a published or pinned manifest. Review passages additionally require `BIRDIE_APPROVED_RESOURCES` and a link to the selected question or its stored feedback. Allow public question prompts in Map and lesson projections. Reserve explanations from stored results for the selected question in an owned submitted review.

`POST /api/birdie/chat` accepts `EXPLAIN_WITH_SOURCES` for these three contexts. Keep `LESSON_TEACHING` as the wire value for the broader lesson context. `GET /api/birdie/availability` uses `knowledgeAvailable` to signal whether the sole action can be used. The existing `BIRDIE_RAG_ENABLED` flag gates this action in all contexts. Remove the legacy ungrounded dispatch from the chat endpoint.

Reuse the existing error envelope for HTTP `400 INVALID_PROMPT` and keep HTTP `422 INSUFFICIENT_CONTEXT` for a valid prompt with no relevant eligible excerpt. The UI presents distinct messages for invalid input, insufficient context and an unavailable feature. The provider returns `evidenceRefs`. The server maps those IDs to validated `sources`, using source type, record ID, version and excerpt position. Recheck the authorization and edition before fallback and before delivering the answer.

## Implementation sequence

1. **Validate input in the server chat flow.** After authentication and request-shape validation, apply a Go rule set to the prompt and forwarded client history before calling the resolver or quota layer. Normalize case, Unicode, Vietnamese diacritics, punctuation and whitespace for matching. Use word boundaries and explicit combinations of request verbs and protected targets. Cover authority claims and requests for private user, database and credential data. Treat client-provided history as untrusted regardless of role label. Return the generic error without logging the text or the matched rule.
2. **Extend the PostgreSQL source reader.** Wire the Map catalogue reader and scoped lesson reader into `runtime.go` and `resolver.go`. Reuse the learner access predicates and build excerpts from version-approved published fields. Use parameterized reads and apply eligibility before ranking. Process Map candidates in bounded batches with a stable order and a request deadline, so matches beyond the first catalogue page are eligible. Keep only the current top candidates in memory. On timeout, return the existing unavailable response.
3. **Rank and validate excerpts.** Keep the existing normalized phrase scoring and a stable tie-breaker across lessons, question IDs, teaching IDs and excerpt positions. Cap each excerpt at 500 characters and send at most two. Return `INSUFFICIENT_CONTEXT` before reserving quota if no candidate matches. Validate citations and compare the retrieved sources before fallback and delivery to catch changed editions or revoked access.
4. **Preserve review write ordering.** Reuse `dispatch.go` and `review.go` to verify the pinned attempt, item and result under row locks before the review fallback write. The provider retry uses revalidated excerpts. The transaction ends before inference. Map and lesson sends bypass the review transaction.
5. **Unify the client submission and API contract.** Update `birdie-api.ts`, `BirdieWidget.tsx` and their Map, lesson and lesson review callers. Pass one explicit context from each caller and use only `EXPLAIN_WITH_SOURCES`. Key widget state and conversation history to the context so changing lesson or question clears previous turns and pending responses. Keep the widget out of active assessments and Placement review. Update the manual fixture and quickstart alongside implementation.

## Verification

- **Unit tests** cover Vietnamese and English block and allow examples, normalized variants, forwarded history, server-side rejection before retrieval, scoped projections, stable ranking and citation validation. Include ordinary TOEIC vocabulary using “admin” or “database” in a benign context.
- **PostgreSQL integration tests** cover Map matches across lessons and beyond the first batch, all three content types, question-only lesson retrieval, cross-lesson exclusion, restricted and unapproved editions, and pinned reviews after republication. Assert exact sources, zero provider calls and reservations on rejection, and correct token usage on success.
- **UI and browser checks** cover the sole Ask Birdie action in the three contexts, context switches, invalid-prompt feedback, unavailable state, verified titles and hidden Birdie on active assessments and Placement review. Verify the HTTP payload uses one action in every supported context.
- **Regression checks** preserve Placement rejection, question-linked passage approval and review write locks. Assert that retired actions produce zero calls and that Map and lesson fallback sends bypass the review transaction.
