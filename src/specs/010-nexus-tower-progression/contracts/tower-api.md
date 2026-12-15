# Interface Contracts: Minimal NEXUS Tower API (TASK-80)

**Feature**: [spec.md](spec.md) | **Jira**: [TASK-80](https://nguyendiepthan.atlassian.net/browse/TASK-80)

All endpoints require an authenticated `learner` session (enforced by existing `RequireRole("learner")` middleware). Responses use the repository's `{ "data": ... }` and `{ "error": { "code", "message" } }` envelopes.

## 1. Read Tower Progression

`GET /api/v1/world/tower`

### Response `200 OK`

```json
{
  "data": {
    "level": 2,
    "exp": 260,
    "scanComplete": true,
    "floors": [
      {
        "floor": 1,
        "title": "Floor 1 · Entry Drill",
        "description": "Opening tower test to establish your climb baseline.",
        "requiredLevel": 1,
        "unlocked": true,
        "status": "cleared",
        "lessonId": "00000000-0000-4000-8000-000000000001",
        "lessonTitle": "TOEIC Part 5 Grammar: Verb Tenses & Connectors",
        "lastSubmittedAttemptId": "00000000-0000-4000-8000-000000000101",
        "bestCorrectCount": 4,
        "bestTotalCount": 5
      },
      {
        "floor": 2,
        "title": "Floor 2 · Mid-Tier Mock",
        "description": "Intermediate tower assessment unlocking at Level 3.",
        "requiredLevel": 3,
        "unlocked": false,
        "status": "locked",
        "lessonId": "00000000-0000-4000-8000-000000000002",
        "lessonTitle": "TOEIC Part 6 Vocabulary: Office Communication"
      },
      {
        "floor": 3,
        "title": "Floor 3 · Tower Trial",
        "description": "Capstone minimal tower challenge unlocking at Level 5.",
        "requiredLevel": 5,
        "unlocked": false,
        "status": "locked",
        "lessonId": "00000000-0000-4000-8000-000000000003",
        "lessonTitle": "TOEIC Part 7 Reading: Workplace Notices & Memos"
      }
    ]
  }
}
```

### Error Responses

- `401 UNAUTHORIZED`: unauthenticated caller.
- `403 FORBIDDEN`: non-learner role.

## 2. Start or Resume a Tower Floor

`POST /api/v1/world/tower/floors/{floor}/start`

### Path Parameter

- `floor`: integer `1`, `2`, or `3`. Any other value returns `404 NOT_FOUND`.

### Success Response `200 OK` (resumed) or `201 Created` (new attempt)

```json
{
  "data": {
    "floor": 1,
    "attemptId": "00000000-0000-4000-8000-000000000202",
    "resumed": false
  }
}
```

### Error Responses

- `401 UNAUTHORIZED` / `403 FORBIDDEN`: missing auth or wrong role.
- `403 FLOOR_LOCKED`: learner's authoritative level is below `floor.requiredLevel` (message includes required level; no attempt is created).
- `404 NOT_FOUND`: invalid floor number or no published graded lesson available for that floor.
