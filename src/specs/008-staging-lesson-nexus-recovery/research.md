# Research and staging inventory

## Verified staging evidence

- The signed-in learner API reported 70 eligible lessons. On ETS Test 1 Part 1, `/preflight` returned `200` and 12 media descriptors. Chrome reported `MissingAllowOriginHeader` on a PNG it attempted to load and canceled concurrent work. The same PNG returned `200 image/png` with 1,676,567 bytes when requested with the staging `Origin`, with no `Access-Control-Allow-Origin`. MP3 GETs reproduced the missing header on both cached and uncached responses. This confirms an R2 CORS delivery problem on the sampled paths.
- The learner NEXUS preflight returned `404 NOT_FOUND` with no media requests. The database read in Adminer verified `current_database() = 'littlebird_staging'` and `transaction_read_only = 'on'`, found 70 published lessons, and found zero `nexus-checkpoint` rows for kind `nexus_checkpoint`. The archive `src/luongcode.zip` supplies the access guide. It contains one Markdown document and no database dump or question rows.
- The inventory joined published `lessons`, their version-matched `fg04_lesson_manifests` at `payload.lesson.groups[].questions[]`, and `questions` on the original question and owning lesson. Counts below are distinct IDs by source `difficulty_level`. Item content, answer keys, staff credentials and learner records were excluded.

| Slots | Part | Final level | Distinct questions needed | Distinct candidates | Reviewed |
| --- | --- | --- | --- | --- | --- |
| 1–2 | 1 | 3 | 2 | 21 | 0 |
| 3 | 2 | 3 | 1 | 248 | 0 |
| 4 | 2 | 4 | 1 | 2 | 0 |
| 5 | 3 | 3 | 1 | 263 | 0 |
| 6 | 4 | 5 | 1 | 2 | 0 |
| 7–8 | 5 | 2 | 2 | 226 | 0 |
| 9 | 6 | 3 | 1 | 119 | 0 |
| 10 | 7 | 5 | 1 | 50 | 0 |

The original targets for slots 2, 4, 7 and 8 had no matches. The published bank has Part 1 levels 2 and 3, Part 2 levels 3 and 4, and Part 5 levels 1 and 2. The revised levels of 3, 4, 2 and 2 are the first available levels when checking from level 4 downward. Each candidate count was rechecked against the current published manifest. The bank covers all ten slots by count. Every counted candidate uses `automatic_estimate` and still requires editorial review, source revision and media checks. Review Part 2 level 4 and Part 4 level 5 first because each has only two candidates.

## Decisions

1. **Serve preparation media through the application.** Existing R2 objects returned complete responses to direct GETs. The existing Go reader validates the configured origin, MIME and byte limits. Reuse it after reauthorizing the current activity and matching the declared resource. The browser already supports authenticated same-origin GETs. This approach adds traffic to the Go API and leaves R2 settings unchanged.
2. **Count individual questions.** The current selector builds ten display groups. For Parts 3, 4, 6 and 7 it selects full groups, and it currently asks for group maximum level 5 in all four. The new requirement is ten graded questions, including Part 3 and Part 6 at individual level 3. Use the existing `ConventionSubset`/`SourceGroup` mechanism for the new NEXUS form and retain original stimulus, question identity and scoring. [Current selection](../../server/modules/profile/nexus/selection.go)
3. **Use the existing publication transaction.** Retain admin role, exact source resolution, optimistic revision tokens, the default slug and pinned manifests. The current `nexusprovision` command implements audit and dry-run. Use the Admin form flow for actual publication after its selection contract supports the new policy. [CLI](../../server/cmd/nexusprovision/main.go) · [Form store](../../server/modules/profile/nexus/forms_postgres.go)
4. **Derive chip installation from a committed NEXUS result.** Existing Profile and Sector UI infer chip status from Part accuracy. Real score remains useful feedback and continues to feed recommendations. A persisted NEXUS submission establishes all seven installation flags separately. Existing lesson access, map-level prerequisites and previously installed chips continue to work. [Progress snapshot](../../server/modules/lessons/persistence/postgres/progress.go) · [Profile UI](../../client/features/profile/ProfilePage.tsx)
