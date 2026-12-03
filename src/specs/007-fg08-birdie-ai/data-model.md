# FG08 Data Model

| Entity | Fields and rules |
| --- | --- |
| Actor | Existing authenticated learner ID and role from server auth context. Never forwarded to Groq. |
| Restricted activity | Actor, mode, authoritative status and submission timestamp. Any active attempt blocks. Missing required source or inconsistent state fails closed. Persisted submission ends that attempt only. Closing or resuming a Lesson/Placement tab does not terminate an unfinished attempt. A per-learner database lock orders committed starts and fallback request writes without storing conversation state. |
| Widget conversation | Current context, transient user/assistant messages, request abort and generation identity. At most six prior messages supplied. Clear and invalidate on close, reload, logout, context switch, restricted assessment or failed/stale policy confirmation. Foreground cross-tab invalidation follows the three-second policy bound. |
| Submitted review | Actor-owned attempt ID, question ID, kind, submitted result, selection or unanswered status, authoritative key, pinned question/group/media versions and reviewed transcript or text. Reject foreign, unmatched or non-reviewable items before evidence retrieval. |
| Practice input | Current concept, optional authorized review, available daily minutes and starting stage, optional FG05 observations, server-authorized candidate set. Unknown values stay unknown. No inferred duration or proficiency. |
| Provider candidate | Text with examples/key takeaway, concepts, typed evidence refs, candidate lesson IDs and follow-ups. Keep the provider-visible candidate set only for the current request. Revalidate schema, references, policy and access before display. Discard the entire reply if any provider-visible practice candidate loses access, including when only prose could reveal it. |
| Quota state | Content-free per-actor counters, shared/model budgets, reservations and cooldown timestamps. Track each outbound call with request, input, media and capped completion reservations. Reconcile verified usage in one generation process or keep uncertain usage reserved until reset. Missing quota continuity after restart fails closed until known budgets are restored or their windows reset. Replicas require shared reservation state. |
| Disabled context | NOTEBOOK_WORD and SPACED_REVIEW_RESULT reserve typed identifiers and a future read-only boundary. No FG09 lookup or generation in MVP. |

## Provider payload

Assemble a limited learning projection from authorized data and learner text. Exclude identity, contact details and raw records. Reject detected credentials and private personal data before transport, including any restricted history. Apply the same boundary to fallback. No conversation content is added to quota or operational data.

## Lifecycle

Authenticate and check policy → validate context authorization → resolve minimum evidence → validate outbound projection → reserve budget → primary → validate candidate → recheck policy/access → deliver. An eligible primary failure branches through action compatibility, verified entitlement and quota, and a locked policy/access check before the fallback write. Release the lock before receiving model output. Final checks and the safe response fit the reserved tail of the server deadline. Pending UI work expires with its context. No chat tables, provider threads, caches, browser storage, content logging, tracing or analytics. Keep only operational metadata such as outcome, action, model, duration and token counts.

## Durable quota correction

BIR-20 now requires PostgreSQL reservations and persisted cooldowns across restarts. Migration 0018 adds content-free learner/model/time/token reservations and scope cooldown/bootstrap state. A single advisory lock serializes reservations and reconciliation across API instances. Daily application counts use UTC boundaries and configured provider windows use rolling reservations.

Remove the startup-relative 24-hour wait. On the first database initialization only, unknown legacy application usage is blocked until the next UTC day. An operator may select BIRDIE_QUOTA_BOOTSTRAP=confirmed-clear only after verifying no earlier local application usage. The stored bootstrap decision survives restart. Groq enforces actual organization limits and external usage.

HTTP 429 persists Retry-After and exhausted request/token reset windows. Request reset headers describe daily requests and token reset headers describe minute tokens, and do not establish daily token availability. Unknown 429 scope creates a shared cooldown and suppresses fallback. A positively model-scoped limit can use the other model within the existing policy and budget. Diagnostics distinguish RATE_LIMITED, PROVIDER_RATE_LIMIT, PROVIDER_COOLDOWN, INVALID_CREDENTIALS, AI_UNAVAILABLE and QUOTA_STORAGE_UNAVAILABLE.

Live validation on 2026-12-03 produced schema-valid Qwen replies (217/255 tokens) and a schema-valid GPT-OSS reply (611 total tokens including input). Repeated combined live smoke also exposed intermittent provider failures or invalid candidates, a subsequent combined smoke passed; see test-evidence.md for the latest run and its limits. Tokens are operational usage metadata. No response text was retained. PostgreSQL restart/concurrency/cooldown test and package race tests passed. Remaining verification includes the full repository suite, actual API restart test and deployment migration guard review.
