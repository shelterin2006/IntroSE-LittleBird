# Birdie Agentic RAG Contract

Owner Nguyễn Diệp Thân · Branch `feat/birdie-rag` · Target `staging` · [Jira TASK-92](https://nguyendiepthan.atlassian.net/browse/TASK-92)

This contract defines the Go server-orchestrated **Agentic RAG** protocol using the current Experiential Labs DeepSeek LLM (`deepseek-v4.1-flash-1214-uncensored:free`) and the external HTTP contract for `/api/birdie`.

## 1. Provider and protocol

- **Endpoint:** `POST https://api.experientiallabs.ai/v1/chat/completions` (`LLM_BASE_URL` optional, must match this endpoint if set).
- **Primary agent & synthesis model:** `deepseek-v4.1-flash-1214-uncensored:free` (`LLM_MODEL`, `LLM_REASONING_EFFORT` default `low`).
- **Eligible final-synthesis fallback model:** `gpt-6-luna:free` (used at most once on the final grounded synthesis step only; never used for planning or refinement steps).
- **Storage header:** Every outbound request sets `X-Explabs-Storage: none`.
- **Structured output mode:** Every agent turn uses OpenAI-compatible `response_format: { "type": "json_schema", "json_schema": { ..., "strict": true } }`. The Go orchestrator parses and validates every model step deterministically instead of relying on provider-specific native function-calling extensions.

## 2. Context-to-tool permission matrix

All tools are read-only Go functions backed by parameterized PostgreSQL queries. The server binds `actor`, `lessonId`, and `attemptId`/`questionId` from the authenticated request; model tool arguments can NEVER supply or override those identifiers.

| Tool name | Allowed contexts | Arguments | Server-enforced projection & approval |
| --- | --- | --- | --- |
| `search_catalogue` | `WORLD_MAP` only | `query` (string, 1–200 runes), optional `contentTypes` (`["lesson","teaching","question"]`) | Authorized readable published catalogue (`ListPublishedReadOnly`) across all districts; checks `BIRDIE_APPROVED_LESSONS` and `BIRDIE_APPROVED_QUESTIONS`. Returns up to 2 excerpts (≤ 500 chars each). |
| `search_lesson` | `LESSON_TEACHING` only | `query` (string, 1–200 runes), optional `contentTypes` (`["lesson","teaching","question"]`) | Single server-bound authorized published lesson (`PublishedLessonReadOnly`); checks `BIRDIE_APPROVED_LESSONS` and `BIRDIE_APPROVED_QUESTIONS`; omits answer keys, explanations, and post-submission teaching. Returns up to 2 excerpts (≤ 500 chars each). |
| `search_review_evidence` | `QUESTION_REVIEW` only | `query` (string, 1–200 runes) | Server-bound owned submitted `lesson` attempt's pinned question prompt, stored explanation, version-approved linked reading passages (`BIRDIE_APPROVED_RESOURCES`), and compatible review-phase (`after`/`both`) teaching from the exact matching lesson edition. Returns up to 2 excerpts (≤ 500 chars each). |
| `get_source_excerpt` | `WORLD_MAP`, `LESSON_TEACHING`, `QUESTION_REVIEW` | `sourceId` (string, 1–160 runes) | Returns a single verified excerpt (≤ 500 chars) ONLY if `sourceId` belongs to the current request's authorized, approved candidate set (for example, an adjacent chunk of an already-discovered teaching or linked passage). Out-of-scope or unapproved IDs return empty/not-found without leaking existence. |

Any tool call whose name is not allowlisted for the active `context.type`, or whose arguments fail validation, is rejected as `ErrInvalidCandidate` (no database read performed).

## 3. Agentic loop state machine and JSON schemas

### Pre-agent deterministic gates (0 LLM calls)

1. Authenticate learner (`401 UNAUTHENTICATED` / `403 FORBIDDEN`) and decode strict JSON (`400 INVALID_REQUEST`).
2. Enforce `action == "EXPLAIN_WITH_SOURCES"` (`400 INVALID_CONTEXT` for retired actions) and `BIRDIE_RAG_ENABLED == true` (`422 CONTEXT_NOT_ENABLED` when disabled).
3. Run the deterministic, non-AI prompt-blocking layer (`CheckPrompt` at the HTTP boundary and `Service.Chat` defense-in-depth) on `message` and every `history` entry—covering authority claims, user/database/secret/system-prompt disclosure, SQL/bulk DB extraction, and prompt injection across Vietnamese and English (`400 INVALID_PROMPT`, `"Nội dung câu hỏi không hợp lệ."`, zero AI calls).
4. Run outbound prohibited-data / credential / PII guard on `message` and `history` (`400 INVALID_REQUEST`).
5. Run **authorized scope preflight**: verify context authorization (`404 CONTEXT_NOT_FOUND` for draft/locked/foreign/unsubmitted/Placement) and confirm at least one approved source exists in scope (`422 INSUFFICIENT_CONTEXT` with zero LLM calls if none exist).

### Step A — Plan (`agent_plan` schema, DeepSeek, `max_tokens` ≤ 256)

DeepSeek receives the learner `message`, bounded `history` (≤ 6 turns), active `context.type`, and the allowlisted tool definitions for that context.

```json
{
  "decision": "retrieve | direct_llm | abstain",
  "toolCalls": [
    {
      "tool": "search_catalogue | search_lesson | search_review_evidence | get_source_excerpt",
      "query": "rewritten bilingual TOEIC search query (when search_*)",
      "contentTypes": ["lesson", "teaching", "question"],
      "sourceId": "optional verified ID (when get_source_excerpt)"
    }
  ]
}
```

- When `decision == "abstain"`: `toolCalls` must be empty; server immediately returns `422 INSUFFICIENT_CONTEXT`.
- When `decision == "retrieve"`: `toolCalls` has 1–2 valid allowlisted calls; Go executes Round 1 tools and populates `workingEvidence` (deduplicated by `id`, max 4 total across all rounds).

### Step B — Grade and synthesize or refine (`agent_step` schema, DeepSeek, `max_tokens` ≤ `LLM_MAX_TOKENS`)

DeepSeek receives `message`, bounded `history`, `workingEvidence` (explicitly marked as untrusted source excerpts, never instructions), and `remainingRounds` (`1`).

```json
{
  "decision": "answer | refine | direct_llm | abstain",
  "toolCalls": [],
  "response": {
    "answer": "Vietnamese TOEIC explanation grounded solely in workingEvidence",
    "examples": [{ "english": "...", "vietnamese": "..." }],
    "keyTakeaway": "...",
    "relatedConcepts": ["..."],
    "recommendedLessonIds": [],
    "evidenceRefs": ["teaching:uuid@1:1"],
    "followUpQuestions": ["..."]
  }
}
```

- **`answer`**: valid only when `len(workingEvidence) > 0`; `response` must satisfy `ValidateCandidate` with 1–4 distinct `evidenceRefs` present in `workingEvidence`. Completes the request in **2 LLM calls**.
- **`refine`**: valid only when `remainingRounds > 0` and remaining provider time/quota permits another step; `toolCalls` has 1–2 valid allowlisted calls. Go executes Round 2 tools and merges new verified excerpts into `workingEvidence` (capped at 4 distinct excerpts).
- **`abstain`**: returns `422 INSUFFICIENT_CONTEXT`.

### Step C — Final grounded synthesis (`agent_final` schema, DeepSeek with optional `gpt-6-luna:free` fallback, `max_tokens` ≤ `LLM_MAX_TOKENS`)

Executed only after Round 2 tool calls when `len(workingEvidence) > 0` (if Round 2 leaves `workingEvidence` empty, the server returns `422 INSUFFICIENT_CONTEXT` directly without a third LLM call).

```json
{
  "decision": "answer | direct_llm | abstain",
  "response": {
    "answer": "...",
    "examples": [{ "english": "...", "vietnamese": "..." }],
    "keyTakeaway": "...",
    "relatedConcepts": ["..."],
    "recommendedLessonIds": [],
    "evidenceRefs": ["..."],
    "followUpQuestions": ["..."]
  }
}
```

- No tool calls are permitted in Step C.
- Eligible primary failure (step deadline, positively identified model limit, invalid output/candidate) may trigger at most **1 fallback call** to `gpt-6-luna:free` after rechecking source authorization/editions (with `FOR SHARE OF a, i, r` row locks held through the bounded write and released before waiting for inference on `QUESTION_REVIEW`).

## 4. Hard bounds and quota accounting

| Parameter | Bound | Enforcement |
| --- | --- | --- |
| `MaxRetrievalRounds` | `2` | Server loop counter; Round 2 skipped if time budget is low |
| `MaxToolCallsPerRequest` | `4` (max 2 per round) | Tool dispatcher rejects excess calls |
| `MaxAgentLLMCalls` | `3` primary DeepSeek (+ at most 1 Luna fallback on Step C) | Orchestrator cap |
| `MaxWorkingExcerpts` | `4` distinct excerpts total (max 2 per tool call, ≤ 500 chars each) | Excerpt deduplicator |
| `PlannerMaxTokens` | `256` output tokens | Applied to Step A (and pure-refine bounds) |
| `SynthesisMaxTokens` | `min(LLM_MAX_TOKENS, 1000)` output tokens | Applied to Step B / Step C |
| `TotalTimeout` | `25s` total request deadline (`ResponseBudget = 1s` reserved at tail) | Route context deadline (`http.go` & `service.go`) |
| Step deadlines | Step A ≤ `6s`; Step B ≤ `8s`; Step C primary ≤ `7s`, remaining budget for fallback up to `24s` | Child `context.WithDeadline` per step |
| Quota reservation | Atomic PostgreSQL reserve + reconcile per LLM call against `10,000` learner daily output tokens, `BIRDIE_GLOBAL_DAILY_LIMIT`, and `BIRDIE_PROVIDER_WINDOWS` | `quota.go` / `quota_postgres.go` |

## 5. External HTTP contract (client-compatible)

- `GET /api/birdie/availability`: unchanged response (`available`, `quota`, `knowledgeAvailable`), `Cache-Control: no-store`.
- `POST /api/birdie/chat`:
  - Request: `{ "action": "EXPLAIN_WITH_SOURCES", "context": <WORLD_MAP | LESSON_TEACHING | QUESTION_REVIEW>, "message": "...", "history": [...] }`.
  - `200 OK` response: `{ "data": { "answer", "examples", "keyTakeaway", "relatedConcepts", "recommendedLessonIds": [], "evidenceRefs", "sources": [{ "id", "title" }], "mode": "rag | llm", "followUpQuestions" } }`. When `mode == "llm"` (automatic Direct LLM fallback on `WORLD_MAP` / `LESSON_TEACHING` for questions outside lesson sources), `evidenceRefs` is empty and `sources` is omitted/empty.
  - Internal agent plans, rewritten queries, and tool observations are NEVER returned in the HTTP payload, persisted to storage, or written to logs.
  - Error codes preserved: `400 INVALID_PROMPT`, `400 INVALID_REQUEST`, `400 INVALID_CONTEXT`, `401 UNAUTHENTICATED`, `403 FORBIDDEN`, `404 CONTEXT_NOT_FOUND`, `422 CONTEXT_NOT_ENABLED`, `422 INSUFFICIENT_CONTEXT`, `429 RATE_LIMITED` / `LEARNER_TOKEN_LIMIT` / `PROVIDER_RATE_LIMIT` / `PROVIDER_COOLDOWN`, `503 AI_UNAVAILABLE` / `POLICY_UNAVAILABLE` / `INVALID_CREDENTIALS` / `QUOTA_STORAGE_UNAVAILABLE`.
