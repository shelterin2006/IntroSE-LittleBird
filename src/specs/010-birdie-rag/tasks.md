# Tasks for PostgreSQL-backed Birdie Agentic RAG

Sources: [spec.md](spec.md) · [plan.md](plan.md) · [contracts/agentic-rag.md](contracts/agentic-rag.md) · [quickstart.md](quickstart.md)

## Baseline Standard RAG (completed)

### Setup and retrieval

- [X] T001 Verify the feature directory and prerequisites in `src/specs/010-birdie-rag/`.
- [X] T002 Cover bilingual ranking, excerpt bounds and private-text exclusion in `src/server/modules/birdie/knowledge_test.go`.
- [X] T003 Replace the embedded corpus with request-scoped ranking in `src/server/modules/birdie/knowledge.go`.

### Lesson teaching

- [X] T004 [US1] Cover lesson scope, teaching visibility and missing approval in `src/server/modules/birdie/knowledge_test.go` and `src/server/cmd/api/birdie_rag_integration_test.go`.
- [X] T005 [US1] Wire published teaching retrieval and versioned approval in `src/server/modules/birdie/resolver.go`, `src/server/modules/birdie/runtime.go` and `.env.example`.

### Submitted lesson review

- [X] T006 [US2] Cover selection, ownership and republication in `src/server/cmd/api/birdie_rag_integration_test.go`.
- [X] T007 [US2] Project pinned question evidence and compatible teaching in `src/server/modules/birdie/review.go` and `src/server/modules/birdie/resolver.go`.

### Access, accounting and verification

- [X] T008 [US3] Revalidate retrieved excerpts before fallback and reply in `src/server/modules/birdie/service.go`. Cover revocation and citation validation in its companion tests.
- [X] T009 Update mock and browser fixtures in `src/server/cmd/api/birdie_browser_test.go` and `src/client/e2e/birdie-page-access.cjs`, then validate against `src/specs/010-birdie-rag/quickstart.md`.

### PR #42 review follow-up

- [X] T010 Add PostgreSQL router tests for submitted Placement rejection and question-linked passage approval in `src/server/cmd/api/birdie_rag_integration_test.go`.
- [X] T011 Add companion fallback tests in `src/server/modules/birdie/dispatch_test.go` and extend the PostgreSQL transport tests in `src/server/modules/lessons/persistence/postgres/birdie_policy_test.go`.
- [X] T012 Apply the fallback transaction rules in `src/server/modules/birdie/dispatch.go` and `src/server/modules/birdie/review.go`.
- [X] T013 Correct the `LLM_BASE_URL` comment in `.env.example`.
- [X] T014 Run the Birdie unit tests and the PostgreSQL regression tests for router and fallback behavior.

### Unified grounded Ask Birdie

- [X] T015 Add and test deterministic bilingual prompt validation before retrieval and provider dispatch.
- [X] T016 Add and test authorized Map-wide and lesson-scoped retrieval for published lessons, questions and teaching.
- [X] T017 Unify the Birdie API and widget action across Map, lesson and submitted review. Update the browser fixture and quickstart.
- [X] T018 Verify the backend, client and browser behavior with PostgreSQL and a mock provider.

## Agentic RAG migration with DeepSeek

### Authorized scope preflight and read-only tools

- [X] T019 Add authorized scope preflight (zero LLM calls on denied context or empty approved scope) in `src/server/modules/birdie/resolver.go` and cover it in `src/server/modules/birdie/resolver_test.go`.
- [X] T020 Implement context-scoped read-only PostgreSQL tools (`search_catalogue`, `search_lesson`, `search_review_evidence`, `get_source_excerpt`) with allowlist enforcement, query validation, excerpt deduplication (`max 2` per call / `max 4` working excerpts, `≤ 500` chars), and outbound text checks in `src/server/modules/birdie/tools.go` and `src/server/modules/birdie/knowledge.go`.
- [X] T021 Add companion unit tests for tool isolation, cross-lesson denial, pinned review version/resource approval, out-of-scope `get_source_excerpt` rejection, and excerpt caps in `src/server/modules/birdie/tools_test.go` and `src/server/modules/birdie/knowledge_test.go`.

### DeepSeek strict JSON schemas and step validation

- [X] T022 Extend `src/server/modules/birdie/experiential.go`, `src/server/modules/birdie/config.go`, and `src/server/modules/birdie/validator.go` with strict `json_schema` builders and validators for `agent_plan` (`PlannerMaxTokens = 256`), `agent_step`, and `agent_final` (`1..4` distinct verified `evidenceRefs`), `TotalTimeout = 25s`, and per-step deadlines (`6s` plan, `8s` grade/synthesize, `7s` final primary, `1s` `ResponseBudget`).
- [X] T023 Add companion unit tests for DeepSeek agent payload sanitization, strict schema validation, malformed/unallowlisted tool rejection, and 1–4 citation checks in `src/server/modules/birdie/experiential_test.go`, `src/server/modules/birdie/config_test.go`, and `src/server/modules/birdie/validator_test.go`.

### Bounded Agentic RAG orchestrator, quota, and fallback

- [X] T024 Implement the bounded Go Agentic RAG orchestrator (Plan → Round 1 tools → Grade/Answer/Refine/Abstain → optional Round 2 tools → Final synthesis with at most 1 eligible `gpt-6-luna:free` fallback) in `src/server/modules/birdie/agent.go`, wiring it into `src/server/modules/birdie/service.go`, `src/server/modules/birdie/dispatch.go`, and `src/server/modules/birdie/http.go`. Enforce per-step atomic PostgreSQL quota reserve/reconcile, source rechecks before fallback and delivery, review `FOR SHARE OF a, i, r` lock release before inference, and trace-free operational logs.
- [X] T025 Add companion unit tests covering 2-call direct answer, 3-call Round 2 query refinement, planner/grader abstention, empty Round 2 short-circuit, step/tool cap enforcement, mid-loop quota exhaustion, low-deadline skip-refinement, revocation before fallback/delivery, and clean logs in `src/server/modules/birdie/agent_test.go`, `src/server/modules/birdie/service_test.go`, `src/server/modules/birdie/dispatch_test.go`, and `src/server/modules/birdie/quota_test.go`.

### Integration, client, and live DeepSeek verification

- [X] T026 Update PostgreSQL router integration tests in `src/server/cmd/api/birdie_rag_integration_test.go` with a scripted mock DeepSeek agent provider covering Vietnamese-to-English query rewrite, multi-lesson Map retrieval, single-lesson isolation, pinned review after republication, unapproved passage denial, empty-scope zero-call preflight, Placement rejection, and exact multi-step PostgreSQL token deduction.
- [X] T027 Verify `src/client/features/birdie/birdie-api.ts` and `src/client/features/birdie/BirdieWidget.tsx` render 1–4 verified sources cleanly and handle the updated request timeout; update mock browser fixtures in `src/server/cmd/api/birdie_browser_test.go` and `src/client/e2e/birdie-page-access.cjs` plus companion client tests in `src/client/features/birdie/BirdieWidget.test.tsx`.
- [ ] T028 Run full backend (`go vet`, `go test -race -count=1`), PostgreSQL integration, client (`npm run typecheck`, `npm test`, `npm run build`), Playwright browser E2E, and opt-in live Experiential Labs DeepSeek schema probe per `src/specs/010-birdie-rag/quickstart.md`, recording sanitized evidence in `AI-LOG.md`.

### Dependency order

T019–T021 (preflight and scoped tools) and T022–T023 (DeepSeek step schemas and validation) can progress in parallel before T024–T025 (orchestrator loop, quota, and fallback). Complete T026–T028 after the orchestrator passes all unit tests.
