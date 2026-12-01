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

## Existing progression response

`GET /api/v1/progress/me` keeps the owner-scoped FG05 response. `data.level` and `data.levelName` are derived from `data.totalExp`; `data.levelMinExp` is the inclusive lower bound, and `data.nextLevelExp` is the exclusive upper bound for Lv1–Lv9. At Lv10, `nextLevelExp` is `null` and `levelMinExp` is `7500`. For example, `totalExp: 7499` gives Lv9 with bounds `6000` and `7500`; `totalExp: 7510` gives Lv10 with bounds `7500` and `null`.

For placed starts, FG06 uses the same server-derived level before checking map, location and placement gates. Clients cannot submit a level override. If the server cannot derive a valid level from the stored EXP total, fail with a sanitized server error rather than returning level `0` or granting access. This response adds no field for completion of the mock-score goal.

## Rejections and visibility

- Reject malformed bodies, unknown fields and invalid/null placement IDs with `400`. A supplied placement that is unknown, belongs to a different lesson, is unpublished, or is inaccessible returns `404` without falling back.
- Authentication and learner-role checks run before protected lookup; owner mismatch returns `404`. Preserve the existing CSRF protections and private-cache rules. No client-supplied score, correctness, owner, map ID, difficulty or coefficient is accepted on mutation routes.
- Fail closed on unavailable scoring or placement dependencies. Return the existing sanitized server error (`503` for retryable dependency unavailability), with no partially started or graded attempt. Do not expose internal scoring metadata, keys or review details in error bodies or pre-submit responses.
