# Tasks for PostgreSQL-backed Birdie RAG

## Setup and retrieval

- [X] T001 Verify the feature directory and prerequisites in `src/specs/010-birdie-rag/`.
- [X] T002 Cover bilingual ranking, excerpt bounds and private-text exclusion in `src/server/modules/birdie/knowledge_test.go`.
- [X] T003 Replace the embedded corpus with request-scoped ranking in `src/server/modules/birdie/knowledge.go`.

## Lesson teaching

- [X] T004 [US1] Cover lesson scope, teaching visibility and missing approval in `src/server/modules/birdie/knowledge_test.go` and `src/server/cmd/api/birdie_rag_integration_test.go`.
- [X] T005 [US1] Wire published teaching retrieval and versioned approval in `src/server/modules/birdie/resolver.go`, `src/server/modules/birdie/runtime.go` and `.env.example`.

## Submitted lesson review

- [X] T006 [US2] Cover selection, ownership and republication in `src/server/cmd/api/birdie_rag_integration_test.go`.
- [X] T007 [US2] Project pinned question evidence and compatible teaching in `src/server/modules/birdie/review.go` and `src/server/modules/birdie/resolver.go`.

## Access, accounting and verification

- [X] T008 [US3] Revalidate retrieved excerpts before fallback and reply in `src/server/modules/birdie/service.go`. Cover revocation and citation validation in its companion tests.
- [X] T009 Update mock and browser fixtures in `src/server/cmd/api/birdie_browser_test.go` and `src/client/e2e/birdie-page-access.cjs`, then validate against `src/specs/010-birdie-rag/quickstart.md`.

T001 precedes the retrieval tests and implementation. Teaching and review reuse the same ranker. Complete the service recheck and browser validation after both readers are wired.
