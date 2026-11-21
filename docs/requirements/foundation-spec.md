# Foundation Specification

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

Status: Proposed; not implemented or approved. Human owners must review and take responsibility before merge.

## 1. Purpose and Scope

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

Define a shared project structure, database model, and API contracts so four developers can build the first learning journey independently.

The identifiers below match the **current canonical FG01–FG04 IDs in the Spec Kit Constitution, Project Plan and Vision Document**. The older [project proposal](../analysis-and-design/markdown/Project_Proposal.md) uses different numbering; its IDs are retained only for historical capability cross-reference.

Detailed Spec Kit sources, created with the installed scripts/templates:

- [FG01 specification](../../src/specs/001-fg01-auth-rbac/spec.md) and [plan](../../src/specs/001-fg01-auth-rbac/plan.md) — PHÚC.
- [FG02 specification](../../src/specs/002-fg02-content-management/spec.md) and [plan](../../src/specs/002-fg02-content-management/plan.md) — DŨNG.
- [FG03 specification](../../src/specs/003-fg03-profile-diagnostic/spec.md) and [plan](../../src/specs/003-fg03-profile-diagnostic/plan.md) — NGỌC.
- [FG04 specification](../../src/specs/004-fg04-lessons-validation/spec.md) and [plan](../../src/specs/004-fg04-lessons-validation/plan.md) — THÂN.

Each feature directory also contains research, data model, contracts, quickstart and requirements-quality checklist. These are drafts, not approved implementation instructions. The per-feature design refines this initial shared proposal; reconcile all additions into the reviewed shared schema/OpenAPI before implementation.

| Package | Owner | Foundation deliverable | Proposal relationship |
| --- | --- | --- | --- |
| FG01 | Huỳnh Thanh Phúc (PHÚC) | Authentication and role-based access | Product FG01 |
| FG02 | Tạ Đức Dũng (DŨNG) | Content data foundation and management interfaces | Product FG10; shared content for FG05 |
| FG03 | Lê Trần Nguyên Ngọc (NGỌC) | Profile, onboarding, diagnostic, sample data | Product FG02 and profile subset of FG03 |
| FG04 | Nguyễn Diệp Thân (THÂN) | Lesson, question, and answer-validation interfaces | Product FG05; reusable assessment validation |

Foundation includes a small working vertical slice, not the entire proposed product. World exploration, quests, XP/streaks, adaptive study plans, full mock exams, AI assistance, OAuth, and production media uploads are out of scope. Password recovery is part of the broader product but deferred from this Foundation slice; the UI must not imply that it is available.

## 2. Architecture and Shared Boundaries

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

The repository contains a static preview and Spec Kit tooling under `src/`, but no Foundation application implementation. Preserve the existing tooling. The following application structure is a proposal, not a description of existing code:

```text
src/
  client/
    features/{auth,content,profile,onboarding,diagnostic,lessons}/
    shared/                     # UI primitives, API adapter, session handling
  server/
    modules/{auth,content,profile,diagnostic,lessons}/
    shared/                     # Errors, authorization, validation, configuration
  contracts/                    # DTOs/types generated from approved API contracts
  database/
    migrations/
    seeds/                      # Development/test fixtures only
tests/
  unit/
  integration/
  contract/
  e2e/
docs/
  requirements/foundation-spec.md
  analysis-and-design/markdown/foundation-plan.md
  analysis-and-design/api/openapi.yaml
  analysis-and-design/decisions/
  test/
```

- Use the existing [technology baseline](../../requirements.txt): Go 1.27 with toolchain go1.27.3; Node.js 24.22.x; TypeScript 6.0.3 in strict mode; React/React DOM 19.3.1; Vite 8.3.6. Phaser 4.2.1 is reserved for later world features, not required by this slice. These are repository requirements, not claims that the tools are installed or verified here.
- PostgreSQL is the planned database under the Constitution. Phúc records its version, Go HTTP framework if any, migration tooling, session mechanism, and other unlisted dependencies in ADRs for team approval. Do not replace the recorded stack or invent dependency pins.
- OpenAPI is the source of truth for HTTP contracts; this document establishes the proposed semantics. DTOs, mock handlers, and implementations must agree with the approved OpenAPI file.
- Controllers validate input, services enforce business rules, and repositories handle persistence. One module must not bypass another module's service to modify its data.
- FG01 provides the authenticated principal `{ userId, role }`. Server-side middleware enforces permissions and resource ownership; client route guards are only a usability feature.
- FG02 owns authoring/publishing. FG04 owns learner delivery and the shared answer validator. FG03 calls that validator for diagnostic grading rather than implementing a second grading algorithm.

## 3. Database Contract

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

Proposed relational schema: UUID primary keys, UTC timestamps, foreign keys, and explicit migration files. All tables have `id`, `created_at`, and `updated_at` unless a composite key is specified below.

| Table | Required data and constraints | Owner |
| --- | --- | --- |
| `users` | Normalized lowercase `email` UNIQUE, `password_hash`, `role` in `learner/admin`, `status` in `active/disabled`; registration always creates a learner | FG01 |
| `sessions` | `user_id` FK, UNIQUE `token_hash`, `expires_at`, nullable `revoked_at`; raw session tokens never stored | FG01 |
| `profiles` | UNIQUE `user_id` FK, `display_name` (1–80 chars), nullable `avatar_key` from an allowlist | FG03 |
| `onboarding` | UNIQUE `user_id` FK, `target_score` (10–990, multiple of 5), `daily_minutes` (5–180), optional `exam_date`, nullable `completed_at` | FG03 |
| `lessons` | UNIQUE `slug`, `title`, `description`, `toeic_part` (1–7), `skill` in `listening/reading`, `status` in `draft/published/archived`, positive `version`, `created_by` FK to users | FG02 |
| `questions` | `lesson_id` FK, `prompt`, `type=single_choice`, `position`, optional `audio_url`/`passage`, `explanation`; UNIQUE (`lesson_id`, `position`) | FG02 |
| `question_options` | `question_id` FK, `label`, `text`; UNIQUE (`question_id`, `label`); 3 or 4 options | FG02 |
| `answer_keys` | UNIQUE `question_id` FK, `correct_option_id`; composite FK (`question_id`, `correct_option_id`) to a UNIQUE (`question_id`, `id`) on options prevents cross-question keys | FG02 |
| `diagnostics` | UNIQUE `slug`, `title`, `status` in `draft/published/archived`, positive `version` | FG03 |
| `diagnostic_questions` | Composite PK (`diagnostic_id`, `question_id`), FKs, `position`; UNIQUE (`diagnostic_id`, `position`); no timestamps required | FG03 |
| `attempts` | `user_id` FK, `kind` in `lesson/diagnostic`, nullable `lesson_id` and `diagnostic_id` FKs, `content_version`, `status` in `in_progress/submitted`, `started_at`, nullable `submitted_at`, nullable `correct_count`/`total_count`; CHECK exactly one target matches kind | FG04 shared; FG03 diagnostic orchestration |
| `attempt_items` | `attempt_id` FK, `question_id` FK, `position`; UNIQUE (`attempt_id`, `question_id`) and (`attempt_id`, `position`); immutable membership at start | FG04 |
| `attempt_answers` | `attempt_id`, `question_id`, `selected_option_id`, nullable server-written `is_correct`; UNIQUE (`attempt_id`, `question_id`); composite FKs enforce attempt membership and option/question matching | FG04 |

Additional invariants:

- Per-feature design adds `diagnostic_settings`, `diagnostic_results` and `attempt_results` to persist deterministic current-diagnostic selection and immutable grade/placement/feedback. See the FG03/FG04 data models before preparing shared migrations.
- Published diagnostic definitions/membership are immutable too. Archive/current-pointer changes cannot alter existing attempts. Grade, diagnostic placement, and final state commit in one transaction; serialize answer saves and submit on the same attempt row.
- The FG02 contract adds admin-only lesson detail retrieval for draft form reload. The final shared OpenAPI must include that route and all proposed field/media bounds.

- Index session expiry, lesson publication filters, and attempts by (`user_id`, `started_at`). Index foreign keys used in joins.
- Create user/profile atomically. Creating an attempt copies its ordered question membership into `attempt_items` in a transaction.
- Publish only nonempty lessons whose questions have 3 or 4 options, exactly one valid key, and an explanation. Listening Parts 1–4 require audio; Reading Parts 5–7 must use `skill=reading`.
- Published content and its questions/options/keys are immutable. Editing creates a new draft with a new slug/version; existing attempts retain their original content. Archiving hides content from new attempts, not existing attempts.
- Diagnostics reference published questions from both skills. Referenced content cannot be deleted; use archive. Drafts may be physically deleted only when unreferenced.
- Final submission and grade persistence are atomic. A concurrent or repeated submission returns the stored result without duplicate records.
- Account deletion, retention policy, and audit-log implementation require a later decision; do not silently cascade-delete learning history.

```mermaid
erDiagram
    USERS ||--o{ SESSIONS : authenticates
    USERS ||--|| PROFILES : owns
    USERS ||--o| ONBOARDING : configures
    LESSONS ||--o{ QUESTIONS : contains
    QUESTIONS ||--o{ QUESTION_OPTIONS : offers
    QUESTIONS ||--|| ANSWER_KEYS : grades
    DIAGNOSTICS ||--o{ DIAGNOSTIC_QUESTIONS : contains
    QUESTIONS ||--o{ DIAGNOSTIC_QUESTIONS : referenced_by
    USERS ||--o{ ATTEMPTS : starts
    LESSONS o|--o{ ATTEMPTS : practiced_in
    DIAGNOSTICS o|--o{ ATTEMPTS : assessed_in
    ATTEMPTS ||--o{ ATTEMPT_ITEMS : snapshots_membership
    QUESTIONS ||--o{ ATTEMPT_ITEMS : included_in
    ATTEMPTS ||--o{ ATTEMPT_ANSWERS : records
```

## 4. HTTP API Contract

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

All routes use `/api/v1`, JSON, UUID IDs, and ISO-8601 UTC timestamps. Below, paths omit the common prefix.

**Success:** `{ "data": ... }`; list responses also contain `meta: { page, pageSize, total }`. Pagination defaults to page 1 and pageSize 20, maximum 100. Lists use a documented stable sort (creation timestamp then ID).

**Error:** `{ "error": { "code": "VALIDATION_ERROR", "message": "Invalid request", "fields": { "email": "Invalid email" }, "requestId": "..." } }`. `fields` is optional. Never return stack traces, credential values, or SQL details.

Use `201` for creation, `200` for reads/updates/submission, `204` for logout/deletion with no body; `400` malformed input, `401` missing/expired session, `403` wrong role, `404` missing or non-owned resource, `409` invalid state/conflict, `422` field/business validation, `429` rate limit.

Proposed session contract: an opaque session cookie marked HttpOnly, Secure in deployed environments, and SameSite=Lax. Local HTTP development is an explicit exception to Secure.
Reject untrusted origins on state-changing requests and enforce CSRF protection; select the exact CSRF mechanism in the authentication ADR. The frontend uses credentialed requests and never stores session secrets in local storage.

| Method and path | Request / response data | Access / owner |
| --- | --- | --- |
| `POST /auth/register` | `{email,password,displayName}` → `{user:{id,email,role}}`; no implicit login | Public; FG01 |
| `POST /auth/login` | `{email,password}` → `{user:{id,email,role}}` plus session cookie | Public; FG01 |
| `POST /auth/logout` | No input → 204; revoke current session and clear cookie; safe to repeat | Session if present; FG01 |
| `GET /auth/me` | → `{id,email,role}` | Authenticated; FG01 |
| `GET /profile/me` | → `{userId,displayName,avatarKey}` | Authenticated owner; FG03 |
| `PATCH /profile/me` | `{displayName?,avatarKey?}` → profile; reject protected fields | Authenticated owner; FG03 |
| `GET /onboarding/me` | → saved goals or `null` | Learner owner; FG03 |
| `PUT /onboarding/me` | `{targetScore,dailyMinutes,examDate?}` → goals plus `completedAt` | Learner owner; FG03 |
| `GET /admin/lessons` | Query `page,pageSize,status?` → list of authoring lesson DTOs | Admin; FG02 |
| `POST /admin/lessons` | `{slug,title,description,toeicPart,skill}` → draft lesson | Admin; FG02 |
| `PATCH /admin/lessons/{id}` | Editable lesson fields → updated draft | Admin; FG02 |
| `DELETE /admin/lessons/{id}` | → 204 only for unreferenced draft | Admin; FG02 |
| `POST /admin/lessons/{id}/questions` | `{prompt,position,options:[{label,text}],correctOptionLabel,explanation,audioUrl?,passage?}` → question with generated option IDs | Admin; FG02 |
| `PATCH /admin/questions/{id}` | Complete editable question payload as above → question; draft only | Admin; FG02 |
| `DELETE /admin/questions/{id}` | → 204; unreferenced draft only | Admin; FG02 |
| `POST /admin/lessons/{id}/publish` | No input → published lesson; validate entire lesson transactionally | Admin; FG02 |
| `POST /admin/lessons/{id}/archive` | No input → archived lesson | Admin; FG02 |
| `GET /lessons` | Query `page,pageSize,toeicPart?` → published summaries | Learner; FG04 |
| `GET /lessons/{id}` | → `{id,title,description,toeicPart,skill,version,questions:[QuestionPublic]}` | Learner; FG04 |
| `GET /diagnostics/current` | → `{id,title,version,questionCount,skills}`; 404 if none configured | Learner; FG03 |
| `POST /lessons/{id}/attempts` | No input → `AttemptPublic` | Learner; FG04 |
| `POST /diagnostics/{id}/attempts` | No input → `AttemptPublic` | Learner; FG03 |
| `GET /attempts/{id}` | → `AttemptPublic` including saved selections; completed result if submitted | Learner owner; FG04 |
| `PUT /attempts/{id}/answers/{questionId}` | `{selectedOptionId}` → saved selection only; allowed before submission | Learner owner; FG04 |
| `POST /attempts/{id}/submit` | No input → stored result; unanswered items count as incorrect | Learner owner; FG04 validator, FG03 placement |

**Shared DTOs:**

- `QuestionPublic`: `{id,prompt,type,position,options:[{id,label,text}],audioUrl?,passage?}`. Never include answer keys, `isCorrect`, or explanations before submission.
- `AttemptPublic`: `{id,kind,targetId,contentVersion,status,questions:[QuestionPublic],answers:[{questionId,selectedOptionId}],startedAt,submittedAt,result?}`.
- Lesson result: `{attemptId,correctCount,totalCount,accuracy,feedback:[{questionId,selectedOptionId,correctOptionId,isCorrect,explanation}]}`. An unanswered item's `selectedOptionId` is `null`; accuracy is a percentage in [0,100].
- Diagnostic result extends the lesson result with `{skillResults:[{skill,correctCount,totalCount}],startingStage,weakSkills,scoringVersion}`. Results are internal practice guidance, never an official TOEIC score.
- Proposed diagnostic rule v1: overall accuracy below 40% → `foundation`, 40% to below 70% → `developing`, otherwise `practice_ready`. Skills below 60% are weak skills. Compare exact ratios before display rounding; require at least one question per skill. These thresholds require team/content review and are not validated educational measurements.
- Authoring DTOs may contain keys and explanations but are exposed only through admin routes. Generated client bundles, mock learner fixtures, logs, and error messages must not expose answer keys.

## 5. Functional Acceptance Criteria

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

### FG01 — Authentication and RBAC

- AC-A1: A valid registration creates one learner and profile; duplicate normalized email returns 409. Client-supplied roles/status are rejected.
- AC-A2: Passwords are hashed using a maintained password-hashing library (Argon2id preferred, final choice in ADR); never logged or returned. Proposed password length is 12–128 characters, without arbitrary composition rules.
- AC-A3: Valid login creates a session. Invalid credentials use a generic 401 response; disabled accounts cannot authenticate. Login/registration are rate-limited using ADR-defined limits.
- AC-A4: Logout revokes the session; expired/revoked sessions fail protected requests. Admin routes return 403 for learners, and profile/attempt ownership is enforced.
- AC-A5: Minimal registration/login screens display validation, pending, failure, and success states; protected pages restore session using `/auth/me`.

### FG02 — Content Management Foundation

- AC-C1: Admin interfaces list, create, edit, publish, archive, and delete eligible draft lessons/questions through the approved contracts.
- AC-C2: Publish rejects empty lessons, invalid part/skill combinations, missing audio for Listening, invalid options, or missing answer keys/explanations.
- AC-C3: Learners cannot invoke management APIs or view drafts, archived listings, or authoring DTOs; published records cannot be edited in place.
- AC-C4: Content form/list states include loading, empty, validation failure, permission failure, and success. Database constraints and API validation agree.

### FG03 — Profile, Onboarding, and Diagnostic

- AC-P1: Learners can read/update their own display name/avatar and save valid goals; reload preserves data. Unsupported avatars and out-of-range fields return 422.
- AC-P2: Onboarding supports incomplete → saved → diagnostic in progress → diagnostic submitted. Profile/goal completion and diagnostic completion remain separate states; entering a lesson is not blocked by diagnostic completion in this slice.
- AC-P3: A learner can start the seeded diagnostic, save/reload selections, submit, and view persisted overall/skill feedback using the shared validator.
- AC-P4: Diagnostic placement is deterministic at threshold boundaries, stored with scoring version, and clearly labeled as internal guidance.
- AC-P5: Development/test seeds provide learner/admin identities, two lessons (Listening and Reading), six valid questions (three per lesson), one six-question diagnostic, and fresh/in-progress/submitted learner scenarios. Use original sample text and a playable licensed or team-recorded audio fixture with recorded attribution. Do not claim TOEIC-wide coverage.
- AC-P6: Seeds are repeatable without duplicate data, deterministic, and refused in production. Demo passwords come from local configuration and are hashed; no real personal data or credentials are committed.

### FG04 — Lessons, Questions, and Answer Validation

- AC-L1: Learner interfaces list published lessons, render text/audio and single-choice questions, save answers, and show submission feedback with loading/empty/error states.
- AC-L2: Validation accepts only question IDs in the attempt and options belonging to those questions. The server alone computes grades; client-supplied grade/key fields are rejected.
- AC-L3: Correct, incorrect, unanswered, foreign-option, foreign-question, and foreign-owner cases have automated tests. Answer keys/explanations are absent before submission.
- AC-L4: Submission is atomic and safe to repeat; answers cannot change after submission (409). A failed save is visible and can be retried without displaying a false success.
- AC-L5: Lesson and diagnostic attempts use the same validation interface: `grade(attemptItems, savedAnswers, serverAnswerKeys) -> {correctCount,totalCount,itemResults}`. Placement is a separate FG03 service.

## 6. Approval and Completion Gates

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

- Approve scope, ADRs, schema/ERD, OpenAPI schemas/examples, fixture content, and diagnostic thresholds before dependent implementation.
- Pass unit, migration, integration, contract, authorization, and end-to-end checks listed in the [implementation plan](../analysis-and-design/markdown/foundation-plan.md).
- Supply setup commands, environment placeholders, test evidence, and known limitations. Markdown documents must also be exported to PDF under the contribution rules; document approval remains pending independently of PDF export.
- Follow task branch → reviewed PR → `staging` validation → milestone release PR → `main`. Release only when the entire scheduled milestone is implemented, verified, and accepted, not for individual packages. A merge to `staging` means integrated, not Done: the existing DoD requires merge to `main` and Jira completion.
