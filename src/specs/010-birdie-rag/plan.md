# Implementation plan for PostgreSQL-backed Birdie RAG

Owner Nguyễn Diệp Thân · Branch `feat/birdie-rag` · Target `staging` · [Jira TASK-92](https://nguyendiepthan.atlassian.net/browse/TASK-92)

## Summary

Replace the embedded demo corpus in the runtime with retrieval scoped to the authorized lesson or submitted question. Reuse published lesson and attempt snapshots from PostgreSQL. Keep source selection and validation in Go and display the server-validated citations in the Birdie widget. [Feature specification](spec.md)

## Technical context

- Go 1.27 with the Go 1.27.3 toolchain, React and Vite with strict TypeScript, and the application's PostgreSQL pool. The repository baseline defines the frontend and toolchain versions. [Technology requirements](../../../requirements.txt)
- Use the existing `/api/birdie/availability` and `/api/birdie/chat` endpoints. Experiential Labs serves DeepSeek for grounded text and Luna for eligible fallback. Provider deadlines, the 10,000 daily output-token budget and shared input/output limits apply to both routes.
- Retrieve from one authorized lesson or one question in a submitted lesson. Rank a bounded set of excerpts in Go by normalizing Vietnamese and English terms and preferring exact phrase matches. This design uses the existing schema and dependencies.

## Constitution check

| Risk | Control and verification |
| --- | --- |
| Cross-lesson reads or exposure of draft, locked or assessment content | Resolve the actor and context on the server before selecting text. Verify the published lesson access rules or ownership, submitted status, result and item membership. Test forged and unauthorized context IDs. |
| Answers that change after republication | Use the question version and explanation pinned to the attempt. Supplement it with teaching only when the authorized published edition matches the attempt's lesson version. Verify with a fixture that republishes the lesson after submission. |
| Sensitive content or instructions sent to the model | Use explicit field projections and versioned content approvals. Exclude student answers and protected teaching from the wrong phase. Run the existing outbound-text checks on the final prompt and verify that the mock transport receives only the allowed excerpts. |
| Fabricated citations or unsafe rendering | Validate each cited ID against the exact excerpts sent. Resolve source titles on the server and render them as text in React. Test empty, duplicated and unrelated IDs. |
| Regressions in policy, availability or accounting | Add companion unit tests for changed business rules and PostgreSQL integration tests with a mock provider. Verify browser visibility, token accounting and fallback behavior before independent review of the staging PR. |
| Review access changes between fallback validation and the provider write, or empty transactions consume pool connections | Guard question review writes with row locks on the attempt, item and result. Keep the grounded action restricted to submitted lessons. Release the transaction on write completion and bypass review transactions for free chat and lesson teaching. Test both review actions with a paused mock transport. |

## Data and contract

| Context | PostgreSQL reader and source projection |
| --- | --- |
| `LESSON_TEACHING` | Read the authorized published edition using `PublishedLessonReadOnly` and use `ProjectLesson` to select visible teaching. Build excerpts from the lesson title and description and the teaching title and body. `lessons.id` scopes `teachings.lesson_id` and `questions.lesson_id`. Use the published manifest for versioned content. |
| `QUESTION_REVIEW` | Resolve the lesson ID and version from the owned, submitted attempt. Read the selected item's pinned version and its matching stored result through the existing review reader. Project only the question prompt, permitted passage belonging to that question, and the explanation. Consider relevant teaching from that lesson only if the authorized published edition equals the attempt's version and the teaching is visible in review. If that edition is unavailable, retrieve from the pinned question alone. |

The attempt tables and published manifests establish access and version. These records let the source scope stay within content belonging to `lessons`, `questions` and `teachings`. Use the answer explanation attached to the pinned question. Use a passage only when it belongs to that question and is available in its pinned content. Keep answer selections, other items in the attempt and unrelated resources out of the corpus.

`EXPLAIN_WITH_SOURCES` accepts the existing `LESSON_TEACHING` or `QUESTION_REVIEW` context. `knowledgeAvailable` signals that RAG is enabled. The provider returns `evidenceRefs`. The backend maps them to the existing `sources` array of IDs and titles. Use a stable ID derived from source type, record ID, content version and excerpt position. Recheck the authorization and edition behind those IDs before fallback and again before delivering the answer.

## Implementation sequence

1. **Replace the runtime source.** Wire the existing PostgreSQL readers into `runtime.go` and `resolver.go`. Reuse the lesson reader's public projection for teaching and extract a narrow text projection from the existing pinned review reader. Use parameterized queries. Retain synthetic text fixtures for tests.
2. **Authorize text for external processing.** Reuse question and resource approvals for their permitted pinned text. Add a versioned approval for lesson metadata and teaching, keyed by the lesson ID and publication version, through the runtime configuration and `.env.example`. A newly published version requires its own approval. Apply phase and source checks before ranking.
3. **Rank and bound excerpts.** Split eligible prose on paragraph or sentence boundaries, cap each excerpt at 500 characters, and select at most two passages. Score the current question with the existing normalized phrase matching, with a stable ordering for ties. Return `INSUFFICIENT_CONTEXT` before reserving quota if nothing matches. Keep the prompt size, quota reservation and provider deadline in the existing generation flow.
4. **Validate citations and recheck access.** Bind the candidate allowlist to the excerpts sent to the model. Carry the source identities through request handling so the server can detect revoked access, revoked approval or a changed edition. Keep the denial path free of prompt text and credentials.
5. **Guard fallback writes in `dispatch.go` and `review.go`.** Branch on `QUESTION_REVIEW` and preserve the lesson-only filter for `EXPLAIN_WITH_SOURCES`. Use the existing bounded write and release the locks before inference. Leave the service's source revalidation before fallback and delivery in place.
6. **Clarify provider configuration.** Update the `.env.example` description of `LLM_BASE_URL` to match the supported endpoint enforced in `config.go`.

## Verification

- **Unit tests** cover scope and phase filtering, text projection, versioned approval, deterministic bilingual ranking, empty matches, excerpt bounds and citation rejection. Update `knowledge_test.go`, the resolver and validator tests, and companion tests for any new business logic.
- **Integration tests** extend `birdie_rag_integration_test.go` with PostgreSQL fixtures for two lessons, draft and locked content, an owned submitted attempt, republication after submission and no-match cases. Assert the exact set of sources, zero provider calls or new reservations on rejections, and correct quota usage on success.
- **UI and browser checks** cover teaching and lesson review entry points, the absence of the sourced action in Placement, free chat and active assessments, and the display of verified titles. Update `BirdieWidget.test.tsx` and use the existing Birdie browser fixture. Use mock inference for deterministic tests and approved excerpts for the staging smoke test.
- **PR review regressions** cover a direct grounded request against submitted Placement, a question-linked passage with and without version approval, and write-time locks for ordinary and grounded review fallback. Verify that non-review sends bypass the PostgreSQL pool and that the grounded fallback preserves the submitted-lesson filter.
