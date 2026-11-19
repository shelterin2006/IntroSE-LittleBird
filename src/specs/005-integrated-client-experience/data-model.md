# Data Model: Integrated Client Experience and Persistent Learner Profile
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

## Existing Authoritative Entities
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

This feature reuses, rather than duplicates, the existing tables:

| Entity | Owner | Relevant fields/invariants |
| --- | --- | --- |
| `users` | FG01 | `id`, normalized unique `email`, `password_hash`, role in `learner/admin`, status in `active/disabled` |
| `sessions` | FG01 | user FK, unique 32-byte token digest, expiry, revocation |
| `profiles` | FG03 | one row per learner; display name, occupation, selected avatar reference |
| `onboarding` | FG03 | one row per learner; target score, daily minutes, motivation, optional exam date, completion/update time |
| `lessons`, `questions`, `question_options` | FG02 | authoring/publication lifecycle and authoritative answer data |
| `lesson_attempts`, `attempt_*`, `attempt_results` | FG04 | owner-scoped immutable lesson/diagnostic membership, answers, final base grade |
| `diagnostic_results` | FG03 | one extension per submitted diagnostic result; stage, weak skills, scoring version |

## New Character Asset Entity
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### `character_assets`
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Column | Type | Constraint / meaning |
| --- | --- | --- |
| `id` | UUID | Primary key; identifies one immutable image version |
| `stable_key` | varchar(80) | Reviewed logical key such as `new-arrival-blue`; lowercase safe format |
| `version` | integer | Positive; unique with `stable_key` |
| `display_name` | varchar(80) | Human-readable, nonempty |
| `mime_type` | text | `image/png` or `image/webp` only |
| `width` / `height` | integer | Each 1-512; decoded dimensions, not client claims |
| `byte_length` | integer | 1-262144 and equal to `octet_length(image_data)` |
| `sha256` | bytea | Exactly 32 bytes; unique with stable key/version and used for ETag |
| `image_data` | bytea | Validated binary image bytes |
| `alt_text` | varchar(160) | Required meaningful description |
| `provenance` | text | Reviewed source/license/reference; nonempty |
| `status` | text | `active` or `retired` |
| `created_by` | UUID nullable FK users | Administrator/import actor when applicable |
| `created_at`, `retired_at` | timestamptz | UTC lifecycle timestamps; retired status requires retired time |

Constraints:

- `UNIQUE(stable_key, version)` and `UNIQUE(sha256)` prevent accidental duplicates.
- Rows are immutable except the active → retired lifecycle transition and `retired_at`.
- Referenced rows use `ON DELETE RESTRICT`.
- Binary format verification occurs in the importer/service before insertion; database constraints enforce length, dimensions, hashes, and enums.
- The seed manifest records the expected stable key, filename, display name, alt text, provenance, and SHA-256.

## Profile Changes
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

`profiles` gains:

| Column | Type | Constraint / meaning |
| --- | --- | --- |
| `avatar_asset_id` | UUID nullable FK `character_assets(id)` | Owner-selected approved image; `ON DELETE RESTRICT` |
| `version` | integer | Positive optimistic concurrency version, incremented on profile writes |

Migration rules:

1. Import the approved asset catalog before backfilling profile references.
2. Map known legacy `avatar_key` values to active asset IDs.
3. Leave unknown/empty legacy keys as null and present the accessible fallback.
4. Keep `avatar_key` read-only during one compatibility migration if required, then remove it after clients and data are verified.
5. Profile selection validates that the referenced asset is active. Existing references to later-retired assets remain valid.

## Onboarding Authority Correction
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

The current onboarding row contains client-submitted `current_level`, `evaluated_band`, and diagnostic count columns. They MUST NOT remain authoritative for diagnostic results.

Migration approach:

1. Stop accepting these fields in the public onboarding write contract.
2. Preserve legacy values only as explicitly unverified migration data until reviewed; do not display them as a verified score.
3. Compose new profile diagnostic data from submitted diagnostic attempts/results.
4. After reviewed backfill/audit, drop obsolete snapshot columns in a separate reversible migration. No automatic conversion to verified results is allowed without a matching authoritative attempt.

The authoritative `onboarding` fields after cleanup are:

- `user_id`
- `target_score`
- `daily_minutes`
- `learning_motivation`
- `exam_date`
- `assessment_skipped` as an onboarding choice only
- `completed_at`
- `updated_at`

## Profile Overview Read Model
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

`ProfileOverview` is composed at read time and is not stored as another table:

```text
User
 └─ Profile ── CharacterAsset metadata/image URL
      └─ Onboarding Goals
      └─ Latest submitted DiagnosticAttempt
           ├─ AttemptResult (overall + skill counts)
           └─ DiagnosticResult (stage + weak skills + scoring version)
```

Latest diagnostic selection:

1. Match `lesson_attempts.owner_id = authenticated user`.
2. Require `kind = 'diagnostic'` and `status = 'submitted'`.
3. Require matching `attempt_results` and `diagnostic_results`.
4. Order by `submitted_at DESC, lesson_attempts.id DESC`.
5. Return the first result; missing result means `not_assessed`.

No client-supplied user ID participates in this query.

## Attempt Discovery Read Model
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

The owner-scoped attempt list exposes only safe summary fields:

- `id`
- `kind`
- `targetId`
- content version
- status
- started/submitted timestamps
- answered and total counts
- learner-safe target title when available

It MUST NOT include answer keys, explanations before submission, protected transcripts, arbitrary manifest JSON, another owner's existence, or authoring metadata.

Order is `COALESCE(submitted_at, started_at) DESC, id DESC`. Pagination uses stable cursor or validated page/pageSize as agreed during implementation.

## State Transitions
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### Character asset
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

```text
validated import → active → retired
                         ↘ no delete while referenced
```

### Client identity
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

```text
unknown → anonymous → authenticating → authenticated(role)
   └────────────── error/retry ───────────────┘
authenticated → logout/session failure → anonymous
```

### Diagnostic/lesson attempt
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

```text
not started → in_progress → submitted
                   ↑             │
                   └ resume      └ immutable result/review
```

Submitted attempts cannot return to `in_progress`. Repeated submit returns the same stored result.

## Transaction and Concurrency Rules
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Registration keeps user and initial profile creation in one FG01/FG03 transaction.
- Profile/avatar updates lock or version-check the owner's profile and validate the asset remains active in the same transaction.
- Onboarding writes update only owner-editable goal fields and do not update result tables.
- FG04 attempt save/submit retains its existing attempt-row lock and atomic result/diagnostic extension transaction.
- Character import validates bytes before opening the insert transaction and rechecks idempotency by key/hash inside it.
- Retirement and profile selection serialize on the asset/profile rows so a newly retired asset cannot become a new selection through a race.
- Profile overview is a consistent read; it never combines base and diagnostic rows from different attempt IDs.

## Retention, Caching, and Privacy
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Profile, onboarding, attempt, and result responses are owner-private and use `Cache-Control: private, no-store` unless a reviewed per-user cache design is introduced.
- Character bytes are public to authenticated client screens but addressed only by immutable asset ID/version/hash; they may use long-lived cache headers and ETag.
- Retired character bytes remain retained while referenced. Unreferenced retirement/deletion policy requires a later approved retention decision.
- Password hashes, raw session tokens, authoring answer keys, and image bytes are never returned in profile JSON or logged.
- Database backup/restore tests must include `character_assets`, profile references, attempts, and results.
