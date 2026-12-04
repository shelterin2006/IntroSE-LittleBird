# Staging validation quickstart

## 1. Verify same-origin media after deployment

1. Confirm the staging API can read a known object on the configured R2 media origin. Leave the bucket CORS policy as configured.
2. Sign in as a learner, open DevTools Network and prepare `ETS 2024 — Test 1 · Part 1`. Check the preflight response. Its PNG and MP3 descriptors should point to app-relative paths under the activity's `/preflight/media/` route. Repeat for an available Listening practice set and for NEXUS after its default form is published.
3. Check one PNG and one MP3 media request. Both should use the Little Bird app hostname and return `200`, correct MIME and full playable bytes. Check that no browser request goes directly to the R2 media hostname for these assets. Confirm preparation finishes, start becomes available and both media types render in the learner flow.
4. In a signed-out window, open an application media URL copied from the authenticated Network trace. Cloudflare Access may prompt first. With Cloudflare Access and no Little Bird session, the API returns `401`. With an authorized learner session, changing the target version returns `409` and changing the resource version to an unavailable one returns `404`.
5. Record the deployment, preflight and media HTTP statuses, browser and activity. If preflight for NEXUS returns `404`, continue with the form verification below. If preflight resolves but a media GET returns `503`, inspect the trusted R2 object response, MIME, size and origin configuration.


## 2. Recheck the candidate bank before release

In the staging Adminer SQL panel, verify the intended database. The inventory compares the distinct question count with the required count for each final Part and level. `reviewed` is necessary evidence for this plan's editorial selection and does not substitute for a media check.

```sql
BEGIN READ ONLY;
SELECT current_database(), current_setting('transaction_read_only');
WITH wanted(part, level, required) AS (
    VALUES (1,3,2),(2,3,1),(2,4,1),(3,3,1),(4,5,1),(5,2,2),(6,3,1),(7,5,1)
), members AS (
    SELECT l.id AS lesson_id, l.toeic_part,
           item.question ->> 'id' AS question_id
    FROM lessons l
    JOIN fg04_lesson_manifests m ON m.lesson_id = l.id AND m.content_version = l.version
    CROSS JOIN LATERAL jsonb_array_elements(m.payload #> '{lesson,groups}') AS g(group_data)
    CROSS JOIN LATERAL jsonb_array_elements(g.group_data -> 'questions') AS item(question)
    WHERE l.status = 'published'
      AND current_database() = 'littlebird_staging'
      AND current_setting('transaction_read_only') = 'on'
)
SELECT w.part, w.level, w.required, count(DISTINCT q.id) AS matching,
       count(DISTINCT q.id) FILTER (WHERE q.difficulty_status = 'reviewed') AS reviewed
FROM wanted w
LEFT JOIN members m ON m.toeic_part = w.part
LEFT JOIN questions q ON q.lesson_id = m.lesson_id AND q.id::text = m.question_id
                      AND q.difficulty_level = w.level
GROUP BY w.part, w.level, w.required
ORDER BY w.part, w.level;
ROLLBACK;
```

Before publish, confirm ten unique approved IDs, current source versions, answer key validity and playable context. Keep the ten-item candidate worksheet in the approved team location. After the new form policy is deployed, an authorized content admin can open the admin candidates endpoint with `?part=N`, copy each chosen group's metadata, and POST `{ "title": "NEXUS pretest", "expectedCurrent": null, "groups": [...] }` to `/api/v1/admin/assessments/nexus/forms`. Fill the ten `groups` in slot order using `questionVersion` and one question ID per group as specified in the [Admin contract](contracts/staging-and-nexus.md). Publish the returned revision in the admin UI or POST its `draftRevision` and `expectedCurrent: null` to `/api/v1/admin/assessments/nexus/forms/{id}/publish`. If a default already exists, use its reviewed ID and version as `expectedCurrent` instead.

## 3. Verify the implementation and staged release

Run the backend suite from `src/` with a disposable local PostgreSQL target for integration tests. Run frontend tests from the repository root. These are proposed validation commands, with implementation work and test results still pending.

```text
go test ./server/modules/profile/nexus ./server/modules/lessons/... ./server/cmd/api
npm.cmd --prefix src/client test -- features/diagnostic features/lessons features/profile features/world
npm.cmd --prefix src/client run build
```

Add or update the existing `selection_test.go` and form tests in `src/server/modules/profile/nexus/`, progress service tests under `src/server/modules/lessons/progress/`, PostgreSQL progress integration tests, and feature tests for `DiagnosisPage`, `ProfilePage`, `SectorPage` and `AttemptStudy`. Validate preflight, start, submit and repeat-submit in API integration tests using the same released policy.

| Scenario | Expected evidence |
| --- | --- |
| Prepare the published default | `200`, `questionCount: 10`, all required media ready, start enabled. Check original shared audio, the Part 6 blank number and Part 7 source pages. |
| Submit incorrect answers | The committed result is `0/10`. Profile and Sector show all seven chips after reload. Eligible lessons open in all seven Night City Parts. Existing higher-level map gates still apply. |
| Submit mixed answers, or submit unanswered | Scoring uses selected items only, with the original scoring rules and total ten. Every successfully committed real NEXUS result grants all seven chips. |
| Retry or submit concurrently | The same committed result and seven chips are returned. EXP and other rewards do not duplicate. |
| Reopen a historical attempt or use a learner with only a legacy sample | The historical attempt still uses its stored membership, version and totals. A successful real archived form counts for chips. A learner with only the legacy sample can still access the new pretest. |
| Stale source, duplicate item, missing media, or wrong account | Publish or prepare fails at the correct boundary. No new chip state appears for an uncommitted or foreign attempt. |

Record staged results and rollback receipts before approval. The plan does not apply CORS changes, publish content or write a learner result.
