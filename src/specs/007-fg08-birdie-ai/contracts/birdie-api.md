# Birdie HTTP Contract

Both endpoints use the existing learner session and return `Cache-Control: no-store` on success and error. Use the repository JSON error envelope with the stable codes below. Never accept actor, canonical answers, evidence, profile values or candidate lists from the client.

## POST /api/birdie/chat

JSON request fields are `action`, `context`, `message`, and optional `history` (default empty). Context is `{"type":"FREE_CHAT"}` or `{"type":"QUESTION_REVIEW","attemptId":"…","id":"…"}`, where id is the question ID. Reserved contexts carry type and id. Reject unknown fields and invalid combinations. Message must be nonblank and at most 2,000 Unicode characters. History is at most six entries of `{role, content}` with user or assistant role and 2,000 characters per entry. Treat history as untrusted text. Limit decoded identifier fields to 128 Unicode code points and the raw HTTP JSON body to 192 KiB (196,608 bytes), including chunked input. Apply the message and history limits to decoded Unicode code points. Exceeding a request limit returns `400 INVALID_REQUEST` before retrieval or generation.

| Action | Valid request context | 200 response behavior |
| --- | --- | --- |
| EXPLAIN_CONTENT | FREE_CHAT without IDs | Explain supplied vocabulary, grammar or strategy. Both reference arrays empty. No educational retrieval. |
| EXPLAIN_MISTAKE | QUESTION_REVIEW | Explain stored grade and evidence for the exact owned submitted question. Evidence refs only from pinned permitted material. Lesson IDs empty. |
| SUGGEST_PRACTICE | FREE_CHAT or authorized QUESTION_REVIEW | Recommend a next activity using minimal FG03/05 information and server-authorized candidates. Evidence refs must be verified. Empty candidate set yields no lesson link. |

Response fields are `answer` (nonblank string), `examples` (array of objects with english and vietnamese strings), `keyTakeaway` (string), `relatedConcepts`, `recommendedLessonIds`, `evidenceRefs` and `followUpQuestions` (string arrays). The shared schema and independent server validation enforce the limits below. All listed response fields are required. Arrays can be empty where allowed by the action. The provider output cap is 600 tokens, including reasoning usage as reported or bounded by the API. Reject invalid candidates under the provider decision rules. Accept only approved evidence and lesson IDs and verify latest authorization before sending. Render as plain text with links derived from verified IDs.

| Response field | Upper bound |
| --- | --- |
| answer | 1,800 Unicode code points and nonblank |
| examples | Three objects with at most 300 code points each for `english` and `vietnamese` |
| keyTakeaway | 400 code points |
| relatedConcepts | Five items of at most 120 code points each |
| recommendedLessonIds | Three items of at most 160 code points each |
| evidenceRefs | Sixteen items of at most 160 code points each |
| followUpQuestions | Three items of at most 200 code points each |

## GET /api/birdie/availability

Returns `200 {"data":{"available":true,"quota":{"limit":10,"remaining":8,"resetsAt":"2026-12-04T00:00:00Z"}}}` when tutoring is enabled for this learner and policy permits it. No educational retrieval or generation. Unavailable cases use the applicable status/code below. This result is advisory. POST always rechecks authoritative state. While open and in the foreground, the widget starts an availability check at least every two seconds, with a one-second request timeout and no overlapping checks. Treat confirmation older than three seconds, measured from the start of the last successful check, as stale. Clear displayed messages, abort pending work and ignore its late results on a denied, failed or stale check. After a hidden or suspended page returns, require a fresh successful check before showing help or accepting a message. The current tab invalidates its widget when a restricted start succeeds.

| HTTP | Code | Applies when |
| --- | --- | --- |
| 400 | INVALID_REQUEST / INVALID_CONTEXT | Malformed or oversized input, detected prohibited data in learner text/history, invalid action or incompatible context. |
| 401 | UNAUTHENTICATED | Missing or expired learner authentication. |
| 403 | ASSESSMENT_ACTIVE | Any restricted attempt is active. |
| 404 | CONTEXT_NOT_FOUND | Attempt/item missing, foreign, unsubmitted, mismatched or otherwise not reviewable. |
| 422 | CONTEXT_NOT_ENABLED / INSUFFICIENT_CONTEXT | Reserved FG09 context or essential pinned evidence missing or unsuitable for external transfer at intake. |
| 429 | RATE_LIMITED | Application cap or applicable app cooldown, with Retry-After when known. |
| 503 | AI_UNAVAILABLE / POLICY_UNAVAILABLE | Generation or provider unavailable, or authoritative policy cannot be established. |

## Outbound data boundary

Process learner message and every supplied history entry on the backend. Reject detected private contact or account information and credentials in those fields without echoing values. Cover known configured credential values, recognizable tokens or authorization headers, and personal identifiers such as email addresses and phone numbers. Keep educational evidence restricted to the authorized pinned item and necessary reviewed media or text. Project profile and progress into learning preferences, observations and eligible practice metadata. Keep raw records, identity and contact fields outside the provider payload. Media must be version-pinned, vetted for external transfer and free of private personal data. Treat essential evidence that cannot safely be sent as `INSUFFICIENT_CONTEXT`.

Validate the assembled provider payload for each call, including fallback, against the field allowlist and the prohibited-data rules. If the payload contains prohibited material that cannot be excluded while keeping the required evidence, block the call. Test the exact mocked outbound bodies with synthetic private-data markers. Operational evidence stores only sanitized outcome metadata. Provider retention and authorized content usage remain account verification gates.

## Fallback dispatch and assessment ordering

FG03/FG04 attempt starts and Birdie fallback dispatch use the same per-learner transaction-scoped PostgreSQL advisory lock. An enabled FG07/FG10 start path must participate in the same ordering before Birdie can operate alongside it. Hold the start-side lock through the active-state commit. After preparing and reserving a fallback, acquire the dispatch-side lock and recheck the committed assessment state and current review permission in that transaction. Recheck any practice candidates included in the prepared payload. If a candidate is revoked, release the lock and discard the unsent payload. A rebuilt payload must re-enter quota validation and the dispatch gate. An earlier successful check grants no dispatch permission.

Keep the dispatch lock until the transport confirms completion of the outbound request write, or until cancellation has stopped the write and transport cannot send later. Bound this step by one second or the remaining provider budget, whichever is shorter. Release the lock before awaiting model output. Disable redirects and automatic retries for model calls. Count partial or uncertain writes against quota. Denial or an active-state commit ahead of the lock causes zero fallback sends. Return `POLICY_UNAVAILABLE` if the lock or state check cannot establish permission. Return `ASSESSMENT_ACTIVE` if the committed state denies access. If dispatch wins, the later final check can still withhold the answer.

## Provider decisions

Use one stateless Groq `POST /openai/v1/chat/completions` client with backend-only key. Start the 15-second server deadline at POST route entry before authentication and body parsing. Bound request reads, locking, retrieval, provider calls and final checks by that deadline. Cap Qwen at seven seconds. Stop provider work by the 14-second mark and reserve the last second for final validation, authorization and writing a response. Reserve write time within that tail. Withhold the candidate if time expires or policy cannot be confirmed, and return `AI_UNAVAILABLE` for exhausted generation time or `POLICY_UNAVAILABLE` for unknown policy. Measure through the server response write, excluding subsequent browser or network delay. Allow at most one call per model and up to 600 completion tokens per call. Use nonstreaming schema output with independent validation. Reserve requests and tokens atomically before each call across per-learner, per-model and shared account limits, including concurrent requests and prior primary usage. Use the tighter configured or verified account limit. Respect Retry-After at the affected scope. Application caps and app cooldown return RATE_LIMITED. Shared exhaustion or unverifiable Free Tier entitlement returns `AI_UNAVAILABLE` without fallback. Use PostgreSQL reservations across all generation processes. Restart reads existing counters and cooldown timestamps immediately. Resolve unknown legacy usage once at database bootstrap.

### Quota accounting

The proposed initial application caps from source plan §8.1 are 10 outbound calls per learner and 100 across the application per UTC day. Treat them as configuration and record the approved staging values. Count attempted provider sends individually, including fallback. Apply each verified provider request/token window, reset and cooldown in addition to local midnight UTC. Fail closed when a required budget or reset cannot be verified.

Reserve one request and a conservative token bound covering system instructions, learner text/history, permitted learning context, schema overhead and media charges for the pinned model, plus up to 600 completion tokens covering visible output and reasoning. Verify model accounting during the probe. GPT-OSS receives zero images. Reconcile from verified usage without counting reasoning twice. Keep the full reservation through the applicable reset if usage is missing or invalid or the send outcome is uncertain. Release an unsent reservation only when transport proves no request was written.

### Failure classification

| Primary outcome | Fallback decision |
| --- | --- |
| Primary call deadline while the overall request is still live, positively identified model-specific transient failure or rate limit, or an invalid candidate returned by the primary | Eligible for at most one GPT-OSS call. Require action-specific text compatibility, a fresh policy and resource check inside the dispatch gate, a validated payload and remaining time and verified quota. |
| Known shared outage, shared credential or organization quota failure | Skip fallback and return `AI_UNAVAILABLE`. |
| Unclassified upstream 429/5xx or another failure with unknown scope | Skip fallback and return `AI_UNAVAILABLE`. An HTTP status by itself does not establish a model-specific failure. |
| Invalid request, missing essential evidence, app cap, exhausted deadline or policy/access denial | End the request with the applicable outcome without fallback. |

### Action compatibility and revocation

| Input | GPT-OSS compatibility |
| --- | --- |
| `EXPLAIN_CONTENT` with `FREE_CHAT` | Learner message and permitted history are text. No educational evidence is required or fetched. |
| `SUGGEST_PRACTICE` with `FREE_CHAT` | Learner text and the permitted learning projection are text. No review evidence is required. |
| `EXPLAIN_MISTAKE` or `SUGGEST_PRACTICE` with `QUESTION_REVIEW` | Reviewed text must independently support every essential fact needed for the pinned answer. Keep essential images for Qwen, including Part 1. Return `AI_UNAVAILABLE` when Qwen fails and the essential images have no sufficient reviewed text equivalent. Preserve ordinary review. |

Recheck review access before fallback and delivery. Return `CONTEXT_NOT_FOUND` on revocation. Use only still-accessible lessons in a fallback practice payload. If the authorized candidate set changes during preparation, discard the stale payload and only dispatch a fresh valid projection within the same budget. For final delivery, recheck every practice candidate shown to the model that generated the reply. If any becomes inaccessible, discard the entire response, including `answer`, examples and references, and return `AI_UNAVAILABLE` without another call. Model prose can expose a lesson without listing its ID. A request with no eligible candidates can still generate concept-only advice.

Use reviewed transcripts for listening and relevant ordered pages for reading. Essential evidence that does not fit applicable size or token limits must yield a safe failure rather than altering the question.

## Durable quota correction

BIR-20 now requires PostgreSQL reservations and persisted cooldowns across restarts. Migration 0018 adds content-free learner/model/time/token reservations and scope cooldown/bootstrap state. A single advisory lock serializes reservations and reconciliation across API instances. Daily application counts use UTC boundaries and configured provider windows use rolling reservations.

Remove the startup-relative 24-hour wait. On the first database initialization only, unknown legacy application usage is blocked until the next UTC day. An operator may select BIRDIE_QUOTA_BOOTSTRAP=confirmed-clear only after verifying no earlier local application usage. The stored bootstrap decision survives restart. Groq enforces actual organization limits and external usage.

HTTP 429 persists Retry-After and exhausted request/token reset windows. Request reset headers describe daily requests and token reset headers describe minute tokens, and do not establish daily token availability. Unknown 429 scope creates a shared cooldown and suppresses fallback. A positively model-scoped limit can use the other model within the existing policy and budget. Diagnostics distinguish RATE_LIMITED, PROVIDER_RATE_LIMIT, PROVIDER_COOLDOWN, INVALID_CREDENTIALS, AI_UNAVAILABLE and QUOTA_STORAGE_UNAVAILABLE.

Live validation on 2026-12-03 produced schema-valid Qwen replies (217/255 tokens) and a schema-valid GPT-OSS reply (611 total tokens including input). Repeated combined live smoke also exposed intermittent provider failures or invalid candidates, a subsequent combined smoke passed; see test-evidence.md for the latest run and its limits. Tokens are operational usage metadata. No response text was retained. PostgreSQL restart/concurrency/cooldown test and package race tests passed. Remaining verification includes the full repository suite, actual API restart test and deployment migration guard review.

## Map and account quota update (2026-12-03)

Lesson preparation and the map use FREE_CHAT without page IDs or automatic educational content attachment. B in the walkable map, or the Ask Birdie button, opens a modal shared widget and pauses movement; closing resumes movement. All existing authoritative assessment checks still apply.

Availability quota is computed for the authenticated actor only, from durable model-call reservations in the current UTC calendar day. Remaining is clamped at zero and refreshed during foreground polling and after a request settles. It is an advisory account application allowance, not a guarantee of provider, global or token capacity. Primary and fallback reservations each count one call; unknown upstream usage remains charged. A storage failure returns QUOTA_STORAGE_UNAVAILABLE rather than an invented allowance. The reset timestamp is next UTC midnight. Production always supplies quota when enabled; route unit fixtures may omit it.

The HttpOnly session cookie has Path=/api to cover both /api/v1 and /api/birdie. Login/logout expire the old /api/v1 cookie to avoid duplicate-name shadowing. Secure and SameSite policies are preserved; HTTP local development explicitly uses AUTH_COOKIE_SECURE=false. Existing users must sign in again to obtain the wider cookie.
