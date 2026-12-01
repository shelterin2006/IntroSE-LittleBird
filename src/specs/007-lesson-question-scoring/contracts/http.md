# HTTP contract: Difficulty-weighted lesson points

Extends the [FG04 HTTP contract](../../004-fg04-lessons-validation/contracts/http.md) under `/api/v1`. Preserve response envelopes, session and CSRF rules, and all existing request/response fields except for the following additions.

| Endpoint | Contract change |
| --- | --- |
| `POST /lessons/{id}/attempts` | Accept absent/empty body, `{}`, or `{"placementId":"<uuid>"}`. When provided it must be a non-null UUID identifying a published placement of `{id}` in an eligible published training location and map. Return `201` with existing `AttemptPublic` shape. |
| `POST /attempts/{id}/submit` | Existing request contract; the owner receives the original committed result on retry. A scored result adds the fields below. |
| `GET /attempts/{id}` | Return the same stored result after submission. Active responses omit result fields and the private scoring snapshot. |

For a scored result, `data.lessonPoints` on submit or `data.result.lessonPoints` on read has this shape:

```json
{
  "policyVersion": "lesson-weighted-v1",
  "earnedHundredths": 700,
  "maxHundredths": 1000
}
```

Every existing feedback entry in the same result includes `points: {"earnedHundredths":200,"maxHundredths":200}` with its own values. All numbers are integer hundredths of a point. The top-level amounts equal the sum of the item amounts; clients divide by 100 for display. Omit `lessonPoints` and all item `points` together for legacy or non-lesson results. Keep FG04 accuracy and schema version; extend the strict FG04 OpenAPI and JSON Schema validators before releasing the new response. Test strict consumers against both shapes.

## Rejections and visibility

- Reject malformed bodies, unknown fields and invalid/null placement IDs with `400`. A supplied placement that is unknown, belongs to a different lesson, is unpublished, or is inaccessible returns `404` without falling back.
- Authentication and learner-role checks run before protected lookup; owner mismatch returns `404`. Preserve the existing CSRF protections and private-cache rules. No client-supplied score, correctness, owner, map ID, difficulty or coefficient is accepted on mutation routes.
- Fail closed on unavailable scoring or placement dependencies. Return the existing sanitized server error (`503` for retryable dependency unavailability), with no partially started or graded attempt. Do not expose internal scoring metadata, keys or review details in error bodies or pre-submit responses.
