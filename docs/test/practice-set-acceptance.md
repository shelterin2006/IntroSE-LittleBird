# Practice-set acceptance: SCRUM-44

Performed by: OpenCode (AI-assisted) | Reviewed by: Pending team review | Edited by: OpenCode

## 1. Local validation

Performed by: OpenCode (AI-assisted) | Reviewed by: Pending team review | Edited by: OpenCode

Validated the implementation on `feat/zone-practice-sets` with disposable PostgreSQL 18.6. The workspace used Go `1.27.4-X` and Node `26.13.1`; the repository's configured toolchain versions remain unchanged. The test suite used original structural fixtures and protected media references.

| Check | Evidence | Result |
| --- | --- | --- |
| Exact Part, authored level, tags and score | `src/server/modules/content/practice_sets_test.go` and `practice_set_repository_test.go` | Pass. Ten bands, exact Lv2 hundredth boundaries, approved Reading subset, and no guessing ratings or topic tags. |
| Complete Listening exercises | `src/server/modules/content/practice_listening_test.go` and `practice_listening_integration_test.go` | Pass. Parts 1–4 generated, reviewed, published, started and resumed. Part 3/4 retain the shared audio and all source questions. An unrated member, changed manifest or revoked approval invalidates the whole group. |
| Admin controls and safe retry | `src/server/modules/content/practice_set_generation_test.go`, `practice_set_http_test.go`, `practice_set_publish_test.go`, and `src/server/cmd/api/main_test.go` | Pass. Role and origin controls, strict inputs, no writes on no-match or failed member write, and retry without duplicates. |
| Learner scope and ownership | `src/server/cmd/api/practice_set_access_test.go`, `src/server/modules/lessons/attempts/practice_set_access_test.go`, and `src/client/features/world/SectorPage.test.tsx` | Pass. Exact-level scoped attempts, no direct lesson/diagnostic/recommendation bypass, and no foreign-attempt access. |
| Playback presentation | `src/client/features/lessons/AttemptStudy.test.tsx` | Pass in jsdom. The same audio element and required visual remain available while moving across three conversation questions. Actual browser playback of the approved Staging audio is pending. |
| Stable history and credit | `src/server/modules/content/practice_set_publish_test.go` | Pass. A replacement preserves the lesson and placement IDs; an old owned attempt still opens after level-up; two revisions award a single completion EXP credit under the existing policy. |
| Migration and recovery | `src/database/unified_schema_test.go`, `pg_dump` and `pg_restore` | Pass. Legacy rows survive migration and rollback. A disposable backup restored 19 migrations and the test map policy at `50.00` in a separate database. |

Executed with `TEST_DATABASE_URL` set to the disposable database:

```bash
# From src/
go test -race -count=1 ./...
go vet ./...
go build ./...

# From src/client/
npm test
npm run build
```

## 2. Manual playback and release checks

Performed by: OpenCode (AI-assisted) | Reviewed by: Pending team review | Edited by: OpenCode

Run these scenarios on an authorized validation environment with browser-accessible, project-authored or licensed audio. Record browser, viewport, network, source/media versions, and the actual result for each row.

| Case | Procedure | Expected outcome |
| --- | --- | --- |
| Parts 1 and 2 | Publish an approved set for each Part. Open each as a learner at its target level. Play the full item and inspect the choices before answering. | Part 1 shows the photo and four spoken choices; Part 2 offers three spoken responses. Protected spoken text and answers are absent before feedback. |
| Parts 3 and 4 | Publish one reviewed conversation and one reviewed talk, with a required visual in at least one. Start each set and play from beginning to end. Advance through all attached questions and compare them with the approved source. | Full source audio plays. All three questions appear in original order and share the same recording. Required visuals are available. No gaps, repeated clips, or unrelated exercises are introduced. |
| Sparse bank and access | Remove or unrate one member of the only eligible shared group in a disposable copy. Generate against its zone and level. For a published fixture, also try a different level and zone. | Generation returns `422 NO_MATCHING_SET` without a write. An incorrect level or zone never starts the fixture. The correct learner can still resume an already owned attempt. |
| Revision replacement | Start revision A. Publish a reviewed revision B for the same series. Open a new attempt, then reload the owned A attempt and submit both. | New starts use B. A retains the source audio/questions it started with. Grades use learner answers, and this lesson gives at most one completion EXP award per learner. |

## 3. Staging readiness

Performed by: OpenCode (AI-assisted) | Reviewed by: Pending team review | Edited by: OpenCode

[PR #18](https://github.com/shelterin2006/IntroSE-LittleBird/pull/18) merged into `staging` at `d82501a`. The project owner confirmed the schema is on the Staging database. [PR #16](https://github.com/shelterin2006/IntroSE-LittleBird/pull/16) was integrated locally to validate the existing EXP path. The contributor ran a read-only inventory query in Staging Adminer and supplied its results. Real audio playback was not tested. No Staging data was changed.

| TOEIC Part | Published questions | Published questions with eligible ratings | Published manifest groups | Listening groups passing the initial screen |
| --- | ---: | ---: | ---: | ---: |
| 1 | 6 | 0 | 6 | 0 |
| 2 | 25 | 0 | 25 | 0 |
| 3 | 39 | 0 | 13 | 0 |
| 4 | 30 | 0 | 10 | 0 |
| 5 | 30 | 0 | 30 | Not applicable |
| 6 | 16 | 0 | 4 | Not applicable |
| 7 | 54 | 0 | 15 | Not applicable |
| **Total** | **200** | **0** | **103** | **0** |

All seven Parts had zero published training zones and zero groups with every member rated and tagged. Staging did not expose the practice map policies, blueprints, bank approvals, or listening completeness proof. The existing 13 Part 3 and 10 Part 4 manifest groups establish that grouping exists, but do not verify full recordings or completeness approvals. Exact coverage by zone and level cannot be measured until approved ratings and practice configuration are available.

Staging static media is served from the `littlebird-staging` Cloudflare R2 bucket at `https://media-staging.shel.id.vn`. Include that public HTTPS origin in Coolify's existing `AUDIO_ALLOWED_ORIGINS`. Store the full exercise audio and each required visual under distinct versioned object keys that are never overwritten. FG04 descriptors keep the attempt-scoped resource path in `accessRef` and the approved public media URL in the protected resource body. API playback needs no R2 credentials. The automated check covers allowlist enforcement; the CDN root responded, but playback still requires a known, approved object URL.

Before enabling learner discovery, verify that the Staging application and migration ledger include FG05 and practice migrations `0018`–`0020`. From an authorized environment, record the available whole-group counts and attainable scores for each intended zone, `targetLevel`, and blueprint. To measure attainable scores without creating Staging drafts, run the existing selector on a disposable copy of the approved catalog. Exclude provisional Part tags, missing ratings, unverified shared media, and out-of-scope content. Confirm actual progression and EXP reachability separately, and record any missing combinations and the manual playback results before release.
