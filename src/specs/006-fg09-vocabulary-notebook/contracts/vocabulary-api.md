# API Contract: FG09 Vocabulary Notebook & Spaced Review (`/api/v1/vocabulary`)

**Feature**: `006-fg09-vocabulary-notebook` | **Date**: 2026-12-03

All endpoints are mounted under `/api/v1` and protected by `requireLearner` middleware (`auth.FromContext`, `principal.Role == auth.RoleLearner`).
- Unauthenticated requests return `401 Unauthorized` (`UNAUTHENTICATED`).
- Non-learner roles return `403 Forbidden` (`FORBIDDEN`).
- Any client-supplied `user_id` / `userId` field is ignored; ownership is strictly derived from `principal.UserID`.

---

## 1. `POST /api/v1/vocabulary` — Save Word to Personal Notebook

**Request Body (`application/json`)**:
```json
{
  "word": "invoice",
  "partOfSpeech": "noun",
  "senseKey": "",
  "meaningVi": "hóa đơn",
  "definitionEn": "a list of goods sent or services provided, with a statement of the sum due",
  "ipa": "/ˈɪn.vɔɪs/",
  "exampleEn": "Please pay the invoice within 30 days.",
  "exampleVi": "Vui lòng thanh toán hóa đơn trong vòng 30 ngày.",
  "note": "Common in TOEIC Part 7 business emails",
  "context": {
    "lessonId": "00000000-0000-0000-0000-000000000001",
    "questionId": null,
    "teachingId": null,
    "sourceType": "lesson",
    "contextText": "The vendor attached the revised invoice to the email.",
    "lessonTitle": "Office Billing & Orders",
    "toeicPart": 7
  }
}
```

**Responses**:
- `201 Created` — `{ "data": <VocabularyItem> }`
- `409 Conflict` — When `(principal.UserID, vocabulary_id)` already exists:
  ```json
  {
    "error": {
      "code": "VOCABULARY_ALREADY_SAVED",
      "message": "This word is already saved in your Vocabulary Notebook.",
      "details": {
        "vocabularyId": "<existing-uuid>",
        "word": "invoice",
        "meaningVi": "hóa đơn"
      }
    }
  }
  ```
- `422 Unprocessable Entity` — `VALIDATION_ERROR` with field-level errors (blank word, blank meaningVi, invalid partOfSpeech, invalid context fields).

---

## 2. `GET /api/v1/vocabulary` — List Learner's Saved Words

**Query Parameters (optional)**:
- `lesson_id` (UUID): filter entries having a context linked to this lesson.
- `q` (string): case-insensitive substring filter matching `lemma`, `meaning_vi`, or `note`.

**Response (`200 OK`)**:
```json
{
  "data": {
    "items": [
      {
        "vocabularyId": "<uuid>",
        "word": "invoice",
        "normalizedWord": "invoice",
        "partOfSpeech": "noun",
        "senseKey": "",
        "meaningVi": "hóa đơn",
        "definitionEn": "...",
        "ipa": "/ˈɪn.vɔɪs/",
        "exampleEn": "...",
        "exampleVi": "...",
        "note": "Common in TOEIC Part 7 business emails",
        "savedAt": "2026-12-02T14:20:00Z",
        "context": {
          "lessonId": "<uuid>",
          "sourceType": "lesson",
          "contextText": "The vendor attached the revised invoice to the email.",
          "lessonTitle": "Office Billing & Orders",
          "toeicPart": 7
        }
      }
    ]
  }
}
```

---

## 3. `GET /api/v1/vocabulary/{vocabularyId}` — Get Saved Word Detail

**Path Parameter**: `vocabularyId` (UUID)

**Responses**:
- `200 OK` — `{ "data": <VocabularyItem> }` (includes full `context` and `note`)
- `404 Not Found` — `NOT_FOUND` if the entry does not exist or belongs to another learner.

---

## 4. `DELETE /api/v1/vocabulary/{vocabularyId}` — Remove Saved Word

**Path Parameter**: `vocabularyId` (UUID)

**SQL Semantics**: Soft-delete via `UPDATE learner_vocabulary SET deleted_at = now(), updated_at = now() WHERE user_id = $1 AND vocabulary_id = $2 AND deleted_at IS NULL` (preserves canonical `vocabulary_entries` and existing `vocabulary_review_events`).

**Responses**:
- `204 No Content` — entry soft-deleted from the learner's active notebook and excluded from due queues.
- `404 Not Found` — `NOT_FOUND` if the entry does not exist, is already soft-deleted, or belongs to another learner.

---

## 5. `GET /api/v1/vocabulary/review-queue` — Fetch Due Review Queue (UC-VOC-02 / T07)

Returns active (non-soft-deleted) vocabulary cards belonging to the authenticated learner where `due_at <= now()`, ordered by `due_at ASC`, along with `dueCount` and `totalSavedCount` for accurate empty-state differentiation.

**Response (`200 OK`)**:
```json
{
  "data": {
    "dueCount": 2,
    "totalSavedCount": 14,
    "items": [
      {
        "vocabularyId": "<uuid>",
        "word": "invoice",
        "normalizedWord": "invoice",
        "partOfSpeech": "noun",
        "senseKey": "",
        "meaningVi": "hóa đơn",
        "definitionEn": "...",
        "ipa": "/ˈɪn.vɔɪs/",
        "exampleEn": "Please pay the invoice within 30 days.",
        "exampleVi": "Vui lòng thanh toán hóa đơn trong vòng 30 ngày.",
        "note": "Common in TOEIC Part 7 business emails",
        "context": {
          "lessonId": "<uuid>",
          "sourceType": "lesson",
          "contextText": "The vendor attached the revised invoice to the email.",
          "lessonTitle": "Office Billing & Orders",
          "toeicPart": 7
        },
        "state": "new",
        "easeFactor": 2.5,
        "intervalDays": 0,
        "repetitions": 0,
        "lapses": 0,
        "dueAt": "2026-12-03T03:00:00Z",
        "lastReviewedAt": null
      }
    ]
  }
}
```

---

## 6. `POST /api/v1/vocabulary/{vocabularyId}/review` — Submit Flashcard Recall Rating (UC-VOC-02 / T07)

**Path Parameter**: `vocabularyId` (UUID)

**Request Body (`application/json`)**:
```json
{
  "reviewEventId": "8b7d4c1e-3a45-4c8d-9b1f-2f9d3c6e1a2b",
  "rating": "good"
}
```

**Transaction & Idempotency Semantics**:
1. Validate `vocabularyId` (UUID), `reviewEventId` (UUID), and `rating` (`again` | `hard` | `good` | `easy`). Return `422 Unprocessable Entity` (`VALIDATION_ERROR`) on invalid input.
2. Begin PostgreSQL transaction and lock `learner_vocabulary` row (`SELECT ... FROM learner_vocabulary WHERE user_id = $1 AND vocabulary_id = $2 AND deleted_at IS NULL FOR UPDATE`). If not found, return `404 Not Found` (`NOT_FOUND`).
3. Check `vocabulary_review_events` for `id = reviewEventId`:
   - If already recorded for the same `(user_id, vocabulary_id)`: return `200 OK` with the stored review result and current card schedule without mutating `learner_vocabulary`.
   - If recorded for a different `(user_id, vocabulary_id)`: return `409 Conflict` (`REVIEW_EVENT_CONFLICT`).
4. Otherwise compute next schedule via `srs.go` (`sm2-v1`), insert into `vocabulary_review_events`, update `learner_vocabulary`, commit, and return `200 OK`.

**Response (`200 OK`)**:
```json
{
  "data": {
    "reviewEventId": "8b7d4c1e-3a45-4c8d-9b1f-2f9d3c6e1a2b",
    "vocabularyId": "<uuid>",
    "rating": "good",
    "state": "learning",
    "intervalDays": 1,
    "easeFactor": 2.5,
    "repetitions": 1,
    "lapses": 0,
    "dueAt": "2026-12-04T03:45:00Z",
    "schedulerVersion": "sm2-v1",
    "reviewedAt": "2026-12-03T03:45:00Z",
    "idempotentReplay": false
  }
}
```

**Error Responses**:
- `401 Unauthorized` — `UNAUTHENTICATED`
- `403 Forbidden` — `FORBIDDEN` (non-learner role)
- `404 Not Found` — `NOT_FOUND` (missing, soft-deleted, or owned by another learner)
- `409 Conflict` — `REVIEW_EVENT_CONFLICT` (`reviewEventId` already used on another card/user)
- `422 Unprocessable Entity` — `VALIDATION_ERROR` (invalid UUID or rating)

---

## 7. `GET /api/v1/vocabulary/{vocabularyId}/reviews` — List Card Review History *(Optional Helper)*

**Path Parameter**: `vocabularyId` (UUID)

**Responses**:
- `200 OK` — `{ "data": { "items": [ <VocabularyReviewEvent> ] } }` ordered by `reviewed_at DESC` for the authenticated learner's card.
- `404 Not Found` — `NOT_FOUND` if the card does not exist or belongs to another learner.
