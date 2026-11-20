# HTTP Contract: Integrated Client Experience
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

## Common Protocol
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Prefix: `/api/v1`.
- Success envelope: `{ "data": ... }`, optionally with `meta` for pagination.
- Error envelope: `{ "error": { "code", "message", "fields"?, "requestId" } }`.
- Browser requests use the FG01 HttpOnly cookie with `credentials: "include"`; no Bearer token is introduced.
- Unknown/protected request fields are rejected. JSON requests allow one bounded value only.
- Cookie-authenticated mutations use the existing same-origin/cross-origin protection.
- Owner-private responses use `Cache-Control: private, no-store`.
- Common statuses: 400 malformed request, 401 missing/invalid session, 403 wrong role/origin, 404 missing or non-owned resource, 409 state/version conflict, 413 body too large, 415 unsupported media type, 422 validation, 429 rate limited, 503 dependency unavailable.

## FG01 Client Contract
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

The existing FG01 endpoints remain authoritative:

| Method / path | Role | Request | Response data |
| --- | --- | --- | --- |
| `POST /auth/register` | Guest | `{email,password,displayName}` | `{user:{id,email,role}}`, 201; does not create a session |
| `POST /auth/login` | Guest | `{email,password}` | `{user:{id,email,role}}` plus session cookie |
| `GET /auth/me` | Session | None | `{id,email,role}` |
| `POST /auth/logout` | Any | None | 204 after revocation/clearing cookie |

The SPA boot sequence is `GET /auth/me` → anonymous on 401, authenticated on 200, retryable service state on 503/network failure. Protected content MUST not render while the identity is unresolved.

## Character Asset Contract
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### `GET /character-assets`
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Role:** authenticated learner. Returns active selectable assets only.

```json
{
  "data": [
    {
      "id": "uuid",
      "key": "new-arrival-blue",
      "version": 1,
      "displayName": "Blue New Arrival",
      "altText": "Pixel-art learner in a blue jacket",
      "width": 64,
      "height": 64,
      "imageUrl": "/api/v1/character-assets/uuid/image",
      "etag": "sha256-base64url"
    }
  ]
}
```

The response excludes image bytes, provenance internals, retired assets, filesystem paths, and arbitrary URLs.

### `GET /character-assets/{assetId}/image`
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

Returns stored bytes with:

- `Content-Type: image/png` or `image/webp`
- exact `Content-Length`
- strong `ETag` derived from SHA-256
- `X-Content-Type-Options: nosniff`
- immutable cache headers for the immutable asset ID/version
- 304 when `If-None-Match` matches

Active assets are available to authenticated learners. A retired asset remains readable when requested as the authenticated owner's currently selected asset; new catalog selection is not allowed. Unknown/unauthorized access returns 404 without metadata disclosure.

No public HTTP upload endpoint exists in V1. Approved assets use the environment-restricted import command.

## FG03 Profile and Onboarding Contract
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### `GET /profile/me`
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Role:** learner owner only.

```json
{
  "data": {
    "userId": "uuid",
    "displayName": "Dung",
    "occupation": "Student",
    "profileVersion": 3,
    "character": {
      "id": "uuid",
      "key": "new-arrival-blue",
      "version": 1,
      "displayName": "Blue New Arrival",
      "altText": "Pixel-art learner in a blue jacket",
      "imageUrl": "/api/v1/character-assets/uuid/image"
    },
    "goals": {
      "targetScore": 650,
      "dailyStudyMinutes": 30,
      "learningMotivation": "job_application",
      "examDate": "2027-06-15",
      "assessmentSkipped": false,
      "completedAt": "2026-11-20T10:00:00Z",
      "updatedAt": "2026-11-20T10:00:00Z"
    },
    "diagnostic": {
      "status": "submitted",
      "attemptId": "uuid",
      "correctCount": 12,
      "totalCount": 20,
      "incorrectAnsweredCount": 6,
      "unansweredCount": 2,
      "skillResults": [
        {"skill":"listening","correctCount":7,"totalCount":10},
        {"skill":"reading","correctCount":5,"totalCount":10}
      ],
      "startingStage": "developing",
      "weakSkills": ["reading"],
      "scoringVersion": "foundation-v1",
      "submittedAt": "2026-11-20T10:10:00Z"
    }
  }
}
```

`character`, `goals`, or `diagnostic` may be null. If no submitted diagnostic exists, diagnostic is one of:

```json
{"status":"not_started"}
```

```json
{"status":"in_progress","attemptId":"uuid","answeredCount":6,"totalCount":20,"startedAt":"..."}
```

The API never converts missing evidence into numeric zero.

### `PATCH /profile/me`
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Role:** learner owner only. At least one editable field is required.

```json
{
  "displayName": "Dung",
  "occupation": "Student",
  "characterAssetId": "uuid",
  "expectedVersion": 3
}
```

Fields are optional; explicit `characterAssetId: null` clears selection. The server validates an active asset and increments `profileVersion`. A stale expected version returns 409 with the current version but no unrelated private data.

Rejected fields include `userId`, `role`, `status`, all score/count/stage fields, `imageUrl`, raw image data, and timestamps.

### `PUT /onboarding/me`
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Role:** learner owner only.

```json
{
  "targetScore": 650,
  "dailyStudyMinutes": 30,
  "learningMotivation": "job_application",
  "examDate": "2027-06-15",
  "assessmentSkipped": false
}
```

This endpoint no longer accepts `assessmentResult`, `currentLevel`, `evaluatedBand`, `startingStage`, `weakSkills`, or `scoringVersion`. Unknown fields return 400/422. The response returns the persisted goals; diagnostic data is read through `GET /profile/me` or attempt result endpoints.

## FG03 Diagnostic Contract
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Method / path | Role | Request | Response |
| --- | --- | --- | --- |
| `GET /diagnostics/current` | Learner | None | Current published diagnostic descriptor or 404 |
| `POST /diagnostics/{id}/attempts` | Learner | Empty object | Shared learner-safe FG04 attempt, 201 |

Starting the same diagnostic MAY create a new attempt after a prior submission, but the client first queries resumable attempts and asks explicitly before starting over. The current diagnostic descriptor contains ID, title, version, question count, skill coverage, and playback policy, never keys or protected transcripts.

Answer save, read, resource, and submission use the FG04 shared endpoints. A diagnostic submission persists `attempt_results` and `diagnostic_results` atomically. Repeated submission returns the same result.

## FG04 Attempt Discovery and Resume Contract
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### `GET /attempts`
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Role:** learner owner only.

Supported query:

- `kind=lesson|diagnostic` optional
- `status=in_progress|submitted` optional
- `page` positive integer, default 1
- `pageSize` 1-100, default 20

```json
{
  "data": [
    {
      "id": "uuid",
      "kind": "lesson",
      "targetId": "uuid",
      "contentVersion": 2,
      "targetTitle": "Part 3: The Lost Booking",
      "status": "in_progress",
      "answeredCount": 2,
      "totalCount": 3,
      "startedAt": "...",
      "submittedAt": null
    }
  ],
  "meta": {"page":1,"pageSize":20,"total":1}
}
```

The owner is always taken from the session. `ownerId` is not accepted as a query parameter. Summary projection excludes manifest bodies, protected option text, keys, explanations, transcripts, and evidence.

Existing endpoints remain:

| Method / path | Role | Purpose |
| --- | --- | --- |
| `GET /lessons` | Learner | Published lesson list |
| `GET /lessons/{lessonId}` | Learner | Learner-safe published detail |
| `POST /lessons/{lessonId}/attempts` | Learner | Start immutable lesson attempt |
| `GET /attempts/{attemptId}` | Owner learner | Resume/review attempt |
| `PUT /attempts/{attemptId}/answers/{questionId}` | Owner learner | Save one confirmed selection |
| `POST /attempts/{attemptId}/submit` | Owner learner | Atomic/idempotent finalization |
| `GET /attempts/{attemptId}/resources/{resourceId}` | Owner learner | State/owner-scoped resource |

### `GET /progress/me`
Performed by: Claude Code (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Claude Code

**Role:** learner owner only. Feeds the world map, sector pages and Hero sheet chips.

```json
{
  "data": {
    "lessons": [
      {
        "lessonId": "uuid",
        "submittedCount": 2,
        "bestCorrectCount": 2,
        "bestTotalCount": 2,
        "lastSubmittedAttemptId": "uuid",
        "activeAttemptId": "uuid"
      }
    ],
    "parts": [
      {"toeicPart": 1, "skill": "listening", "attemptCount": 0, "totalCount": 0, "correctCount": 0, "accuracy": null}
    ]
  }
}
```

- `lessons` lists only lessons the caller has started. `best*` is the stored result with the highest
  accuracy (earliest wins a tie) and is `null` before the first submission; `activeAttemptId` is the
  newest `in_progress` attempt, if any.
- `parts` always has Parts 1–7 in order. Totals sum the stored `partResults` of every submitted lesson
  and diagnostic attempt the caller owns; `accuracy` is a percentage (two decimals) or `null` when
  nothing was assessed. The endpoint never grades, awards points or exposes keys or explanations.

## FG02 Administrator Contract
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

The integrated UI reuses the existing `/admin/lessons` and `/admin/questions` contracts. Every route remains behind `Authenticate + RequireAdmin`.

| Method / path | Purpose |
| --- | --- |
| `GET /admin/lessons` | List authoring summaries with lifecycle filters |
| `POST /admin/lessons` | Create draft |
| `GET /admin/lessons/{id}` | Read authoring detail including allowed key/explanation fields |
| `PATCH /admin/lessons/{id}` | Edit eligible draft |
| `DELETE /admin/lessons/{id}` | Delete only when FG02 permits |
| `POST /admin/lessons/{id}/questions` | Add question |
| `PATCH /admin/questions/{id}` | Edit eligible question |
| `DELETE /admin/questions/{id}` | Delete eligible question |
| `POST /admin/lessons/{id}/publish` | Validate and publish |
| `POST /admin/lessons/{id}/archive` | Archive without breaking history |

Client styling and navigation MUST NOT change the FG02 validation, immutable publication, archive, or answer-key disclosure rules.

## Cache and Error Behavior
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- A 401 from any protected request invalidates the client auth state and redirects to login after preserving a safe return URL.
- A 403 renders a permission state and does not retry as another role.
- A failed mutation retains user input locally in component state and distinguishes not-saved from saved.
- Profile/attempt/admin API responses are not shared across users in caches.
- Character images use immutable cache identity; retirement changes catalog visibility, not existing immutable bytes.
- Request IDs from errors are shown in support-friendly messages and may be logged without request bodies or credentials.
