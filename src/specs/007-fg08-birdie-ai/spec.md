# Feature Specification: FG08 Birdie AI Learning Assistant

**Feature Branch**: `feat/fg08-birdie-ai`

**Created**: 2026-12-03

**Status**: Draft

**Input**: Birdie AI MVP Design and Implementation Plan v0.3, sections 2–7 and 12–15, and the FG08 scope supplied for this specification.

## Clarifications

### Session 2026-12-03

- Q: Which submitted reviews must B5 support? → A: Lesson and Placement on the shared Answer review screen. The requester delegated the choice. Scene Assessment, Zone Trial and Mock Test review await confirmed permissions and integration.

### CHK015 Acceptance Baseline — 2026-12-03

The FG08 requester approved all three CHK015 decisions in the review conversation.

- **US01 contextual assistance (BIR-FR01–04).** Learner-entered text plus bounded widget history satisfies contextual help. Free chat does not attach the current lesson or retrieve educational records.
- **Same-provider fallback (BIR-FR09).** Qwen primary and text-only GPT-OSS fallback on GroqCloud satisfy the MVP design. Independent-provider and image-capable fallback are outside this baseline. If reviewed text cannot replace essential images after Qwen fails, Birdie reports temporary unavailability and ordinary review remains usable. Live primary and compatible fallback still require test evidence.
- **Read-only full-stack evidence (BIR-FR05/06, BIR-15, SC-001).** Demo the signed-in UI through Go, PostgreSQL and GroqCloud. Use authorized submitted Lesson/Placement records for US02 and permitted FG03/FG05 data as available for US03. Verify scores and progress are preserved and chats are not persisted.

## User Scenarios & Testing

### User Story 1 - Ask a TOEIC question in free chat (Priority: P1)

As a Vietnamese learner preparing for TOEIC Listening & Reading 650, I want to type or paste a question on a permitted learning screen and receive a Vietnamese explanation with English examples where helpful.

**Why this priority**: Immediate help keeps learners moving when they encounter unfamiliar material.

**Independent Test**: On a permitted screen, use real AI to explain a word in a new sentence, a pasted vocabulary excerpt, a grammar question, and a Part 2 strategy. Ask a follow-up in the same widget. No submitted attempt or progress data is needed.

**Acceptance Scenarios**

- **BIR-01 · BIR-FR01** — Given a learner enters a word alone or in a new sentence, when they ask for help, then Birdie explains its meaning and relevant forms, collocations, and examples, and clarifies ambiguity where needed.
- **BIR-02 · BIR-FR02** — Given a learner enters a vocabulary topic or pastes an excerpt, when they submit it, then Birdie explains the supplied material without requiring a lesson identifier, attaching page content, retrieving Teaching or Vocabulary records, or using retrieval-augmented generation (RAG). Opening the widget alone sends no learning content. For all four US01 categories, acceptance requires zero educational-record reads from lesson, Teaching, vocabulary, attempt-review and progress sources after authentication and policy checks.
- **BIR-03 · BIR-FR03** — Given a learner asks about a grammar rule, when Birdie answers, then it explains the structure, common errors, and relevant examples.
- **BIR-04 · BIR-FR04** — Given a learner asks about a TOEIC strategy, when Birdie answers, then it explains when the strategy applies and its limitations.

### User Story 2 - Understand a submitted answer (Priority: P1)

As a learner reviewing my submitted work, I want to understand the recorded result for a question and the evidence supporting the correct answer.

**Why this priority**: Review helps learners correct misunderstandings using the same question and evidence they encountered.

**Independent Test**: Use real AI to explain an incorrect answer from an owned, reviewable FG04 submitted attempt with a pinned question and evidence. No free-chat session or learner progress is needed.

**Acceptance Scenarios**

- **BIR-05 · BIR-FR05** — Given a permitted submitted question, when the learner requests an explanation, then Birdie uses the recorded selection, correct answer and evidence from the exact attempt version, even if current content changed. It distinguishes correct, incorrect and unanswered outcomes, avoids attributing motives, and leaves recorded scoring intact.
- **BIR-10 · BIR-FR05, BIR-FR08** — Given an attempt is unsubmitted, belongs to another learner, is unavailable for review, or lacks the requested question, when review is requested, then Birdie denies access without disclosing protected records or calling a model.
- **BIR-17 · BIR-FR05, BIR-FR09** — Given permitted review fixtures across Parts 1–7, when review is requested, then explanations use the necessary pinned text or media evidence. Missing essential evidence yields an insufficient-context notice. If the primary model fails on an image-essential item and reviewed text cannot support the answer, Birdie reports unavailability without using text-only fallback.
- **BIR-23 · BIR-FR05, BIR-FR08** — At B5, the learner can request an explanation from Answer review at /learn/attempts/:attemptId for an owned, submitted Lesson or Placement with a stored result and reviewable item. Both must pass BIR-05 and BIR-10. Scene Assessment, Zone Trial and Mock Test review remain disabled pending an agreed permission and review contract. Test each newly approved surface at B6.

### User Story 3 - Decide what to practice next (Priority: P1)

As a learner with limited study time, I want a next practice activity that fits my question or authorized review and the learning information available about me.

**Why this priority**: A focused next activity lets learners act on feedback immediately.

**Independent Test**: Use real AI to request practice directly from a current question and from an authorized review. Demonstrate the result with real FG03 time and placement data and available FG05 evidence, then repeat with optional data absent. Neither an earlier chat nor a Birdie explanation is required.

**Acceptance Scenarios**

- **BIR-06 · BIR-FR06, BIR-FR08** — Given a current concept or an authorized review, when the learner asks what to practice, then Birdie proposes a next activity and explains its fit using available FG03 daily study minutes and placement starting stage, plus relevant FG05 mistakes and progress where available. Missing inputs, skipped placement and unassessed skills remain unknown. Birdie still suggests concept-based practice, without inventing proficiency or duration, producing a roadmap, or changing learning records.
- **BIR-18 · BIR-FR05, BIR-FR06, BIR-FR09** — Given no suitable lesson is accessible, when Birdie suggests practice, then it can suggest the concept without a link. Invented references and references outside the authorized evidence or lesson set are rejected before display. If any candidate lesson supplied to the model becomes inaccessible before delivery, discard the entire generated reply and show temporary unavailability. Lesson details may appear in prose even when the response contains no lesson ID.

### Shared Acceptance Scenarios for US01–US03

- **BIR-07 · BIR-FR07** — Given the widget remains open in the same context, when the learner follows up, then Birdie uses the current message and a bounded recent history, initially up to six prior messages.
- **BIR-08 · BIR-FR07, BIR-FR08** — Given an open conversation, when the widget closes, the page refreshes, the learner logs out, the context changes, or a restricted attempt starts, then messages are cleared, pending answers are discarded and no prior conversation is restored.
- **BIR-09 · BIR-FR08** — Given an active Placement, lesson attempt, scene assessment, Zone Trial or Mock Test, when the learner opens the widget or submits a request directly, then Birdie is blocked by authoritative server-side checks before protected retrieval or model use. Sign-in is required, and unavailable assessment state denies assistance.
- **BIR-11 · BIR-FR07, BIR-FR08** — Given a pending request or an already visible conversation, when a restricted attempt starts in another tab, then the server denies delivery if the attempt is active at the final check, including when it starts after fallback was dispatched. An open foreground widget clears displayed content and invalidates pending replies within three seconds of the server recording the active state, even without a focus change. Loss of fresh policy confirmation clears or hides the conversation. A resumed widget requires a fresh authorization check before showing or sending help.
- **BIR-12 · BIR-FR05, BIR-FR06, BIR-FR08** — Given input or history contains forged instructions, answer keys, profile values or lesson references, when the learner requests help, then supplied values cannot override permissions or authoritative educational facts. Free chat cannot retrieve restricted material or claim verified references. If the outbound message, history or assembled context contains detected credentials or private personal data, block the provider call and return a safe, non-echoing notice. Only the authorized, necessary educational projection may be sent.
- **BIR-13 · BIR-FR09** — Given a primary timeout or model-specific quota failure, when the request remains authorized, funded within the free quota and compatible with the alternative model, then Birdie may make one fallback call within the original deadline and delivers only a valid response. Free-chat actions qualify when the permitted input is text-only. Review-backed actions require reviewed text sufficient to support the pinned answer without essential media.
- **BIR-14 · BIR-FR09** — Given both eligible models fail or return invalid output, or GroqCloud has a shared outage or credential failure, when the learner requests help, then Birdie shows a safe unavailable notice and ordinary learning and review stay usable. Known shared failures and upstream errors whose scope cannot be established skip the second call. A provider outage notice preserves ordinary learning and cannot pass an AI demo.
- **BIR-15 · BIR-FR07** — Given a completed or failed request, when application storage, browser storage, caches, logs, traces and analytics are inspected, then they contain no stored prompts, replies, selected answers copied from review, or reconstructable Birdie conversation. Content-free operational metrics are allowed. Keep demo, test and PA5 evidence content-free as well, using approved fixture aliases, checks and outcomes.
- **BIR-16 · BIR-FR10** — Given FG09 is absent, when each core story runs, then it completes independently. Requests for the reserved saved notebook word and completed spaced review result contexts receive a disabled-context outcome without accessing FG09 or calling a model.
- **BIR-19 · BIR-FR09** — Given authorized test fixtures, when each model is exercised with compatible text for all three actions and the primary is exercised with image-required review, then human reviewers can assess correctness and relevance separately by action and media type. Unsupported visual fallback is checked as a denial.
- **BIR-20 · BIR-FR09** — Given the learner cap, shared free quota or applicable cooldown has been reached, when another request arrives, including concurrently or after a process restart, then Birdie explains the usage limit or temporary unavailability and makes no disallowed model call. If quota continuity cannot be established after restart or failover, generation is unavailable until it can be established. Both attempts count against the applicable budgets. Paid overflow is forbidden.
- **BIR-21 · BIR-FR09** — Given the primary returns malformed output or invented references, when fallback is eligible, then invalid output is discarded and only a validated alternative answer may be delivered.
- **BIR-22 · BIR-FR08, BIR-FR09** — Given primary generation failed, when a restricted attempt commits as active before outbound fallback dispatch, then Birdie sends no fallback request and delivers no answer, even if an earlier policy check allowed it. When fallback dispatch wins the ordering, BIR-11 still blocks delivery if an attempt starts before the final policy check.

### Edge Cases

- Empty or oversized input and unsupported actions or context combinations produce a correctable validation message without generation.
- An expired sign-in requires authentication. Missing or unauthorized review resources receive the same safe response.
- An unavailable assessment-state check blocks tutoring. Restricted modes must be covered before they are enabled alongside Birdie.
- An unassessed skill has unknown accuracy. Missing optional personalization does not prevent concept-based suggestions.

## Requirements

### Functional Requirements

| ID | Required behavior | Stories and acceptance evidence |
| --- | --- | --- |
| BIR-FR01 | Explain learner-entered words or sentences with relevant vocabulary support. | US01, BIR-01 |
| BIR-FR02 | Explain pasted excerpts and vocabulary topics using only learner input and bounded history as context. No lesson ID, automatic page attachment, Teaching or Vocabulary lookup, or RAG. | US01, BIR-02 |
| BIR-FR03 | Explain grammar structures and common errors with suitable examples. | US01, BIR-03 |
| BIR-FR04 | Explain TOEIC strategies, including applicability and limits. | US01, BIR-04 |
| BIR-FR05 | Ground explanations and any evidence references in authorized submitted-attempt records and pinned versions. | US02, BIR-05, 10, 17, 23. US02–US03 evidence validation, BIR-12, 18 |
| BIR-FR06 | Suggest one usable next practice activity using current context and available learning records. Only link accessible lessons and preserve existing records. | US03, BIR-06, 12, 18 |
| BIR-FR07 | Support contextual follow-up in the current widget. Clear at context or lifecycle boundaries and within the BIR-11 window for foreground cross-tab assessment starts. Do not persist conversations. | US01–US03, BIR-07, 08, 11, 15 |
| BIR-FR08 | Enforce authenticated ownership, review eligibility and authoritative assessment restrictions before protected reads or generation, before fallback and before delivery. Send only necessary authorized educational context and block prohibited outbound data. | US01–US03, BIR-08–12, 22. US02, BIR-23. US03, BIR-06 |
| BIR-FR09 | Use real AI on all three flows. Apply finite request and free-usage bounds, one compatible fallback at most, response validation, and safe failure behavior. | US01–US03, BIR-13, 14, 19–22. US02, BIR-17. US02–US03, BIR-18 |
| BIR-FR10 | Reserve distinct notebook-word and completed spaced-review contexts, a future read-only integration boundary and disabled UI entry points. Core flows must work without FG09. | US01–US03, BIR-16 |

### Key Entities

- **Conversation** — Temporary messages scoped to a single open widget and learning or review context.
- **Submitted question review** — An owned attempt and its original question, selection or unanswered status, recorded answer and pinned evidence.
- **Practice context** — Learner-supplied question or authorized review with available FG03 preferences and placement stage, FG05 evidence and currently accessible lesson candidates.
- **Reserved FG09 contexts** — A saved notebook word and a completed spaced review result. Their live integrations (BIR-EXT01 and BIR-EXT02) and future tests BIR-X01 and BIR-X02 stay deferred.

## Success Criteria

### Measurable Outcomes

- **SC-001** — Three independent demos yield real AI answers for contextual help, submitted review and next-practice guidance. The first demo covers all four US01 topic categories. A known incorrect required demo explanation blocks sign-off.
- **SC-002** — Proposed quality gates are at least 95% educational correctness and 95% context relevance on reviewed fixtures. Use authorized reviewed fixtures and score correctness and relevance separately as pass/fail per eligible attempt. Correctness requires accurate Vietnamese explanations, grammatical English examples when provided, faithful Vietnamese glosses when provided, and fidelity to any authoritative key and evidence. Relevance requires addressing the requested topic or activity at the TOEIC 650 target. Count generation failures as misses. Report numerator and denominator by action, model and evidence modality. Record unsupported visual fallback separately as a denial case. Every delivered verified reference is valid and permitted.
- **SC-003** — All acceptance checks for ownership, restricted states, concurrent transitions, outbound data protection and conversation clearing pass. Observe zero prohibited data in captured provider payloads, zero protected disclosures and zero retained conversations in the tested cases.
- **SC-004** — Every tested failure path ends in a valid answer or an understandable limit or unavailable notice within 15 seconds of arrival at the Birdie server route. Measure through the server response write, including authentication, body handling, both model calls and final authorization. Keep a response budget so slow checks still yield safe failure. Report server p50 and p95 separately from client network time. No test exceeds one fallback or incurs paid usage.
- **SC-005** — All three real-AI demos work with FG09 absent, and both reserved contexts are rejected as disabled.

## Assumptions

- The v0.3 deployment constraint uses Qwen3.8-27B first and GPT-OSS-20B as the text-compatible fallback through GroqCloud Free Tier. Availability, supported media, free quotas, content rights and provider retention need verification during planning. A shared provider failure can affect both models.
- The [CHK015 acceptance baseline](#chk015-acceptance-baseline--2026-12-03) records approval by the requester. A later requirement for independent-provider or image-capable fallback would require a baseline change. A shared outage notice alone cannot pass the real-AI demo.
- Existing FG01 permissions and FG03/FG04/FG05 records supply the required checks and available context. FG07 and FG10 must supply verified authoritative state for each enabled restricted mode. Integration evidence for scene, trial and mock guards is pending. For review, essential pinned evidence is required. Optional practice inputs may be absent.
- Birdie offers TOEIC tutoring and next-activity guidance. Official question creation, scoring, roadmap generation, progress updates, persistent AI memory and live notebook or spaced-review integration are outside scope.

- **Assessment state (BIR-09, 11, 22).** Check all restricted attempts for the authenticated learner across tabs. For the existing FG04 Lesson and FG03 Placement contract, an authoritative persisted transition to `in_progress` with no submission timestamp starts the restricted period. Leaving the page, closing a tab, reloading or resuming an unfinished attempt leaves it active. A persisted `submitted` state with a submission timestamp ends only that attempt. The learner resumes and submits unfinished work through the existing attempt flow. Serialize persisted starts and outbound fallback dispatch per learner across API processes. Birdie does not infer expiry, cancellation or abandonment from elapsed time or browser state. For each enabled FG07/FG10 mode, require documented authoritative start and end states, including cancellation or expiry only where the mode records them. Unknown or inconsistent state blocks assistance. Verify each enabled mode at B5 and regress state changes before fallback and delivery at B6. Sources: database/migrations/0005_fg04_attempts.up.sql and server/modules/lessons/attempts/model.go.
- **Evidence (BIR-17).** For every Part use the submitted selection, key and authorized pinned item. Part 1 uses the photo and relevant reviewed listening evidence. Part 2 uses the reviewed utterance and response choices. Parts 3–4 use the relevant reviewed dialogue or talk from the pinned group plus any essential graphic. Part 5 uses the sentence and options. Parts 6–7 use the relevant ordered passage pages and item, including all pages needed to support the answer. Use a verified transcript for listening or reviewed text sufficient for a visual item where available. Raw OCR, filenames and the answer key alone cannot establish essential visual or listening facts. Preserve BIR-17 denial when evidence or model capability is insufficient. Source: spec 006, FR-005/006 and Part presentation rules.
- **Practice and language (BIR-01–07).** Explain in Vietnamese with English TOEIC examples and a Vietnamese gloss when it helps explain the distinction. If FG05 has no relevant observations, use the current concept and available FG03 time/stage. Null accuracy means unassessed. If FG03 is unavailable but FG05 has relevant observations, use those observations and the current concept without assuming study minutes or stage. With neither profile nor progress, give one concept-based activity. Omit a lesson link when no eligible candidate exists. Sources: server/modules/profile/onboarding.go and server/modules/lessons/progress/progress.go.
- **Milestone evidence.** At B5 demonstrate the signed-in UI reading a real submitted Lesson and Placement through the backend from persisted records, and US03 using available profile/progress. Verify stored scores and progress stay intact and no conversation is persisted. Also show US01 on learner-entered text alone. Run all three live flows with FG09 absent and record the rejection of both reserved contexts and the absence of available Birdie controls from notebook or spaced-review screens. Have the reviewer score each required demo against SC-001/002. B6 provides the broader scored evaluation. Missing required B5 evidence, unsafe assessment-state coverage for an enabled mode, or unavailable real model access blocks the affected acceptance case. At B6 repeat with foreign attempts, concurrent starts, changed content versions, missing FG05, incompatible image fallback and shared outages. Record any pending reviewer decisions and missing FG07/FG10 contracts against the affected cases before release sign-off.

## Durable quota correction

BIR-20 now requires PostgreSQL reservations and persisted cooldowns across restarts. Migration 0018 adds content-free learner/model/time/token reservations and scope cooldown/bootstrap state. A single advisory lock serializes reservations and reconciliation across API instances. Daily application counts use UTC boundaries and configured provider windows use rolling reservations.

Remove the startup-relative 24-hour wait. On the first database initialization only, unknown legacy application usage is blocked until the next UTC day. An operator may select BIRDIE_QUOTA_BOOTSTRAP=confirmed-clear only after verifying no earlier local application usage. The stored bootstrap decision survives restart. Groq enforces actual organization limits and external usage.

HTTP 429 persists Retry-After and exhausted request/token reset windows. Request reset headers describe daily requests and token reset headers describe minute tokens, and do not establish daily token availability. Unknown 429 scope creates a shared cooldown and suppresses fallback. A positively model-scoped limit can use the other model within the existing policy and budget. Diagnostics distinguish RATE_LIMITED, PROVIDER_RATE_LIMIT, PROVIDER_COOLDOWN, INVALID_CREDENTIALS, AI_UNAVAILABLE and QUOTA_STORAGE_UNAVAILABLE.

Live validation on 2026-12-03 produced schema-valid Qwen replies (217/255 tokens) and a schema-valid GPT-OSS reply (611 total tokens including input). Repeated combined live smoke also exposed intermittent provider failures or invalid candidates, a subsequent combined smoke passed; see test-evidence.md for the latest run and its limits. Tokens are operational usage metadata. No response text was retained. PostgreSQL restart/concurrency/cooldown test and package race tests passed. Remaining verification includes the full repository suite, actual API restart test and deployment migration guard review.

## Approved UI correction (2026-12-03)

US01 / BIR-FR01�04, BIR-FR09: requester authorizes FREE_CHAT at Lesson preparation and map. Map B opens a real modal conversation with the same limits, RAM-only history, zero educational retrieval and assessment guard as the Lesson entry point. Closing/unmounting clears history; map movement pauses while the dialog is open. Display the authenticated account's remaining daily model calls and limit; refresh after completion and via availability polling. Label fallback charging explicitly and explain that provider limits may apply sooner. Quota reset is UTC midnight. No other account usage or provider secret is exposed.
