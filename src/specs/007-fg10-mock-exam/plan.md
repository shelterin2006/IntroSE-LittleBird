# Implementation Plan: FG10 Timed Mock Test

**Workstreams**: T10 Backend · U07 Frontend  
**Scope**: UC-MCK-01 Take Mock Test; UC-MCK-02 Review Mock Test Result; SCR-MCK-01–05.

## Summary and Constitution Check

Extend the Go lessons attempt engine for timed `test` attempts and add a dedicated React/TypeScript mock-exam feature. Keep onboarding Placement Tests and existing lesson behavior unchanged. Use the existing Chi authentication/origin boundary, PostgreSQL tables, and client routing and UI patterns; no dependencies or migrations are planned. Protect owner data, timing decisions, grading material and the Birdie provider boundary on the server. Every new or changed business rule needs companion unit tests; integration and UI coverage supplement those tests.

## T10 — Backend Design

### Storage and reuse (zero migrations)

- List and start only `assessment_forms.status = 'published'` and `kind IN ('mock_partial', 'mock_full')` with an eligible frozen `assessment_manifests` payload. Derive scope, sections/Parts, question count and limit from validated published configuration. Validate full forms as 200 items with all seven Parts; use the actual subset for partial forms. Never list Placement Tests as mocks.
- Extend `src/server/modules/lessons/attempts/` and the existing PostgreSQL attempt adapter. Follow the transactional start, principal extraction, UUID validation and `httpx` envelopes demonstrated by `prepared_http.go`; do not reuse lesson placement authorization or diagnostic start semantics as mock-test policy. Reuse the shared grader wired in `main.go`. Keep a mock-specific response projection rather than assuming the existing projection is safe for every state.
- Persist `lesson_attempts.kind = 'test'` plus `assessment_attempt_details` atomically. Pin the manifest and store the original UTC `deadline_at`, duration, timeout policy and scoring-policy reference in the existing `time_policy_snapshot`. Preserve the frozen question/key/explanation mapping through the manifest and shared versioned content flow; verify that mapping before implementation, not by reading current editable content at result time. Resume existing attempts even if their form was archived. Use a consistent per-learner transaction lock for start/resume and an attempt lock for mutation/finalization; do not assume a new unique index.
- Persist the authoritative `attempt_results` and one `assessment_score_summaries` row in the same finalization transaction. Derive per-Part counts and accuracy from the pinned coverage and finalized item outcomes (never by regrading on GET); unanswered items count in each covered Part's denominator. Verify authoritative results retain enough item outcomes for this projection before shipping. Migration `0015` has no per-Part summary fields; this zero-migration plan returns that breakdown in the result DTO alongside the stored score summary, rather than storing it in `assessment_score_summaries`. `spec.md` reflects this storage decision. Do not hide Part results in `time_policy_snapshot`.
- Adapt `grading.EstimatePracticeScore` behind a mock scoring policy. It can extrapolate short samples and return `not_available` or `partially_available`; do not enable extrapolation for FG10. Require applicable approved versioned conversion for both skills, map a complete estimate to `available`, and map either non-complete state to DB `unavailable` with null scaled fields. Keep a stable nonblank policy version for unavailable results. Verify each skill is 5–495 and the total is their sum (10–990); only an eligible full form with an available estimate qualifies. Do not fabricate partial-form conversions. Display **Internal Practice Estimate**, never an official ETS score.

### HTTP contract

Register in `src/server/cmd/api/main.go` inside the authenticated Chi `/api/v1` group; require learner access and owner checks where applicable. Use validated IDs, bounded JSON, parameterized queries and non-cacheable private attempt/result responses.

| Method and path (under `/api/v1`) | Contract |
| --- | --- |
| `GET /mock-exams` | `200`: list published mock forms with explicit scope, covered Parts, question count and time limit; include a separate owner-only resume reference when appropriate. |
| `POST /mock-exams/{formId}/attempts` | `201` new / `200` resumed: one active mock per learner, original deadline, `serverNow`, safe ordered questions, acknowledged answers and resume position. If another form is active, return a conflict with its resume reference instead of silently starting another. |
| `GET /mock-exams/attempts/{attemptId}` | Owner-only safe session/status read for deep links, reconnect and uncertain submission. A submitted session returns status and result navigation metadata only; use the result endpoint for explanations. |
| `PATCH /mock-exams/attempts/{attemptId}/answers` | Save or change validated answers and resume position before cutoff. At or beyond cutoff, finalize from the saved snapshot and return submitted status without accepting the late payload. |
| `POST /mock-exams/attempts/{attemptId}/submit` | Idempotent manual/expiry finalization; return canonical status and result reference. For manual confirmation, compare the current unanswered set with the acknowledged warning; return a conflict with the updated unanswered numbers if it changed before cutoff. |
| `GET /mock-exams/attempts/{attemptId}/result` | Owner-only; `409` while not `submitted`, and `404` for missing/non-owned attempts to avoid disclosing their existence. After submission, return scope, raw totals, L&R estimate status and scores, per-Part accuracy, and ordered item review including correct answers and DB-backed static explanations. |

### Timer, recovery and security

- Use server time evaluated at the serialized write decision, not browser timestamps or a transaction-start timestamp taken before lock waits. Treat `now >= deadline_at` as expired: exact equality is closed. Snapshot a **zero answer-write grace** policy. Late submit requests are still accepted as idempotent finalization/status requests; processing or retry time is not extra answering time.
- Use a context-bound server expiry worker (including startup catch-up) with bounded batches and the same finalizer as request paths. It must work with no browser online and tolerate concurrent worker/request execution and retries. Commit status, result and summary together; failures roll back and retry. While finalization is pending the UI stays read-only and polls status; no answers or explanations leak during that window.
- Active DTOs must omit `correct_answer`, `static_explanation`, correctness and grading data. Verify shared attempt, content/media and cache paths enforce compatible visibility and cannot expose or mutate mock attempts incorrectly. Do not authorize using client-supplied owner IDs, deadlines, form content or grades.
- Gate the Birdie provider entry point on server-known active mock status across screens/tabs. A review request must additionally validate owned submitted attempt and item membership; send only needed item context, not credentials or private learner data. No Birdie route appears in the inspected `main.go` composition; identifying/integrating the actual Birdie action and enforcing this guard is a release dependency, not a reason to allow a client-only bypass. Static review must work independently of Birdie.

## U07 — Frontend Design

Add `src/client/features/mockexam/` with typed API calls, lobby, session, confirmation and result/review states. In `src/client/app.tsx`, put `/learn/mock-exams` and `/learn/mock-exams/attempts/:attemptId/result` under learner `AppShell`, and the live `/learn/mock-exams/attempts/:attemptId` route outside the shell like `AttemptStudy`. Add a learner navigation link in the shell. Reuse safe question/resource primitives and `StatusBanner` patterns where compatible; do not copy the gig's irreversible “Lock answer” behavior or use browser-generated submission timestamps as authority.

| Screen | Behavior |
| --- | --- |
| SCR-MCK-01 | Full/Partial labels, Parts, count and duration; loading/empty/error states; Start or Resume; no placement flow. |
| SCR-MCK-02 | Countdown anchored to `deadline_at` and a server time sample, resynced on reconnect; navigator grid, answered progress from confirmed saves, and clear pending/failed feedback. Keep questions editable until cutoff; at `00:00`, disable input and initiate idempotent submission once per expiry transition, then reconcile status on reconnect. No Birdie widget, Save Word/Save Vocabulary controls or gamification popups. |
| SCR-MCK-03 | Accessible confirmation modal listing unanswered question numbers from saved state; resolve pending saves or disclose unsaved changes, handle stale warnings, allow return, and keep timer running. Expiry supersedes the modal. |
| SCR-MCK-04 | Read-only scope and raw totals, L&R/total **Internal Practice Estimate** or unavailable state, and covered-Part accuracy. |
| SCR-MCK-05 | All / Mistakes / Unanswered filters with empty states; saved response, correct answer and static DB explanation. Only an explicit post-submit **Ask Birdie AI to Explain** action may invoke AI; handle a server-side active-mock rejection. |

Use the requested `src/client/styles.css` vocabulary: `#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, and 10px cut corners. Verify actual token names during implementation. Keep responsive layout, keyboard navigation, visible focus, labelled progress, and timer announcements that do not announce every tick.

## Validation and Delivery Gates

- **Go unit**: form eligibility and coverage, exact cutoff and grace semantics, answer membership, stale warnings, safe projections, estimation mappings and Part denominator, Birdie admission. Put companion tests next to business logic.
- **PostgreSQL integration through the protected router and expiry worker**: published-only lobby, concurrent start/resume, pinned archival behavior, pre-submit anti-leak and result denial, cross-owner denial, before/exactly-at/after cutoff, offline expiry and catch-up, concurrency/idempotency, rollback, score conversion/fallback and persisted summary, static review, zero provider calls while active.
- **Vitest**: lobby metadata, server-clock countdown with fake timers, autosave/progress and refresh/reconnect, modal unanswered numbers and expiry race, distractor suppression, result and filter semantics, no automatic AI calls and explicit eligible Birdie action. Verify learner routing does not regress Placement or lessons.
- **Release**: Both workstreams pass; verify zero migration diffs, and resolve the Birdie integration dependency before sign-off.

## Operational Notes

- Mock content uses schema version 1 and the shared `persistence.EncodeManifest` envelope with `manifest.kind = "test"` and matching form ID/version. The published payload additionally carries `timePolicy.limitSeconds` (positive integer, maximum 86,400). `timePolicy.scoringVersion` and `timePolicy.scores.listening` / `.reading` are optional; only use approved form-specific conversion arrays (101 entries per skill). Absent or unsuitable conversions do not prevent raw grading. Existing Nexus publishing is not a mock authoring workflow; provision approved mock forms before exposing the lobby to learners.
- The Birdie review action accepts an optional server-side `MockBirdieExplainer`; the current production composition does not configure a provider and responds with `BIRDIE_UNAVAILABLE`. The guard and static review work without provider credentials. Integrate a reviewed provider before claiming live AI support.
