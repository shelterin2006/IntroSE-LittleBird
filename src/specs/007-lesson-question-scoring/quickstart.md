# Quickstart: Validate practice sets by map, zone and level

## Validate this design

From the repository root:

```bash
SPECIFY_INIT_DIR=src \
SPECIFY_FEATURE_DIRECTORY="$PWD/src/specs/007-lesson-question-scoring" \
SPECIFY_FEATURE_NO_PERSIST=1 \
bash src/.specify/scripts/bash/check-prerequisites.sh --json --require-spec
npx --yes markdownlint-cli2 "src/specs/007-lesson-question-scoring/**/*.md"
```

## Verify the implementation

After implementation, apply the PR #18 schema and the practice-set migrations to a [disposable PostgreSQL database](../004-fg04-lessons-validation/quickstart.md#disposable-postgresql-commands-2026-11-19). Set `TEST_DATABASE_URL` locally for SQL tests. Run from `src/`:

```bash
go test -count=1 ./server/modules/content ./server/modules/lessons/...
go test -race -count=1 ./database ./server/cmd/api
go vet ./...
go build ./...
```

| Test path under `src/` | Required cases |
| --- | --- |
| `server/modules/content/practice_sets_test.go` (planned) | Mixed difficulty, both sides of all bands, real `0.01` precision edge, open Lv10, valid combination missed by greedy selection, count limits, disjoint full groups, deterministic ties, no match and explicit invalid configuration. |
| `server/modules/content/integration_test.go` and `server/modules/lessons/content/validate_test.go` | No direct flat publish bypass; source rating/tag/Part/level rejection, correct FG04 audio and passage/blank membership, stale draft rejection, no partial writes, idempotent publish, admin-only generation. |
| `server/modules/lessons/delivery/content_adapter_test.go`, `server/modules/lessons/attempts/level_test.go` and `server/cmd/api/main_test.go` | Existing levels and gates; exact zone and level filtering, empty state, wrong-zone/wrong-level detail and direct-start denial, and distinct learner sessions. |
| `server/modules/lessons/attempts/journey_test.go`, `server/modules/lessons/attempts/submit_test.go` and `server/modules/lessons/persistence/postgres/awards_test.go` (last path from PR #16) | Manifest membership and resource versions persist across resume and re-publish; existing grades, diagnostics and retries remain unchanged; replacement under one lesson ID does not award EXP twice. |

## End-to-end acceptance

1. Configure a map with `α = 10.00`. Give it a Listening Part 1/photo-description training zone and a basic-grammar training zone. Configure a Lv2 blueprint for each. Seed approved questions at the correct FG04 level and Part, including groups with shared resources and distractors tagged for a different zone.
2. Generate a draft from each [admin endpoint](contracts/http.md). Ensure membership follows each zone's Part and tags. The fixture with five level-2 and five level-3 **difficulty ratings** sums to `25`; its set score is `250.00` and lies in `200–499`. Test fixture scores `199.00` and `500.00` as rejected for Lv2; test `499.01` using a fractional-alpha fixture.
3. Remove enough eligible content to leave no valid combination. Expect `422 NO_MATCHING_SET`, with no draft or published changes. Restore the fixture, generate the draft, change the alpha or a source version, and verify publication returns `409`. Regenerate and publish successfully.
4. Use Lv1, Lv2 and Lv3 learner accounts. For each, visit the zones and expect only its own published target level, or an empty list. Attempt a wrong-zone or wrong-level start using a known lesson ID; it must fail. Check that a Lv2 learner can resume an attempt started before a level-up, without serving the old set as the new default.
5. Submit a known answer mix and verify the existing grade, accuracy, EXP award and replay behavior. Publish a replacement revision, confirm new learners start the replacement, and verify the old attempt still has its original membership and score. No learner endpoint returns the set-difficulty calculation.

Before Staging rollout, record eligible groups and attainable scores for each configured zone–level pair, including high levels. Verify learner progression and actual available EXP separately. Record environment, fixture versions, results and any gaps in `docs/test/`.
