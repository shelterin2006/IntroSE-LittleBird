# Research and staging inventory

## Verified staging evidence

- The signed-in learner API reported 70 eligible lessons. On ETS Test 1 Part 1, `/preflight` returned `200` and 12 media descriptors. Chrome reported `MissingAllowOriginHeader` on a PNG it attempted to load and canceled concurrent work. The same PNG returned `200 image/png` with 1,676,567 bytes when requested with the staging `Origin`, with no `Access-Control-Allow-Origin`. MP3 GETs reproduced the missing header on both cached and uncached responses. This confirms an R2 CORS delivery problem on the sampled paths.
- The learner NEXUS preflight returned `404 NOT_FOUND` with no media requests. The database read in Adminer verified `current_database() = 'littlebird_staging'` and `transaction_read_only = 'on'`, found 70 published lessons, and found zero `nexus-checkpoint` rows for kind `nexus_checkpoint`. The archive `src/luongcode.zip` supplies the access guide. It contains one Markdown document and no database dump or question rows.
- The inventory joined published `lessons`, their version-matched `fg04_lesson_manifests` at `payload.lesson.groups[].questions[]`, and `questions` on the original question and owning lesson. Counts are distinct IDs by manifest learning progression level. All 2,000 questions have `level`. The optional source difficulty fields are absent. Item content and answer keys were excluded from the report.

| Slots | Part | Progression level | Distinct questions needed | Distinct candidates |
| --- | --- | --- | --- | --- |
| 1–2 | 1 | 2 | 2 | 60 |
| 3–4 | 2 | 3 | 2 | 250 |
| 5 | 3 | 6 | 1 | 390 |
| 6 | 4 | 6 | 1 | 300 |
| 7–8 | 5 | 4 | 2 | 300 |
| 9 | 6 | 4 | 1 | 160 |
| 10 | 7 | 5 | 1 | 540 |

The ten shortlisted question identities match the progression levels in the current published manifests. Ten R2 objects linked to the selected groups returned complete image or audio responses. Content review and publication remain staging operations.

## Decisions

1. **Serve preparation media through the application.** Existing R2 objects returned complete responses to direct GETs. The existing Go reader validates the configured origin, MIME and byte limits. Reuse it after reauthorizing the current activity and matching the declared resource. The browser already supports authenticated same-origin GETs. This approach adds traffic to the Go API and leaves R2 settings unchanged.
2. **Count individual questions at progression level.** The admin publication path and read-only audit share ten ordered slots and choose one question per slot at its published progression level. `ConventionSubset` and `SourceGroup` retain original stimulus, question identity and scoring. [Current selection](../../server/modules/profile/nexus/selection.go)
3. **Use the existing publication transaction.** Retain admin role, exact source resolution, optimistic revision tokens, the default slug and pinned manifests. The current `nexusprovision` command implements audit and dry-run. Use the Admin form flow for actual publication after its selection contract supports the new policy. [CLI](../../server/cmd/nexusprovision/main.go) · [Form store](../../server/modules/profile/nexus/forms_postgres.go)
4. **Derive chip installation from a committed NEXUS result.** Existing Profile and Sector UI infer chip status from Part accuracy. Real score remains useful feedback and continues to feed recommendations. A persisted NEXUS submission establishes all seven installation flags separately. Existing lesson access, map-level prerequisites and previously installed chips continue to work. [Progress snapshot](../../server/modules/lessons/persistence/postgres/progress.go) · [Profile UI](../../client/features/profile/ProfilePage.tsx)
