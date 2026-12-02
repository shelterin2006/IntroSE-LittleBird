# API Contract: FG09 Vocabulary Notebook (`/api/v1/vocabulary`)

**Feature**: `006-fg09-vocabulary-notebook` | **Date**: 2026-12-02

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

**SQL Semantics**: `DELETE FROM learner_vocabulary WHERE user_id = $1 AND vocabulary_id = $2`

**Responses**:
- `200 OK` (or `204 No Content`) — entry deleted from `learner_vocabulary` (canonical `vocabulary_entries` row preserved).
- `404 Not Found` — `NOT_FOUND` if the entry does not exist or belongs to another learner.
