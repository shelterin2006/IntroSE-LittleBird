# Implementation Plan: Practice sets by map, zone and level

**Branch:** `docs/lesson-question-scoring` | **Date:** 2026-12-01 | **Spec:** [spec.md](spec.md)

## Summary

Generate draft practice sets by selecting existing questions from the appropriate bank. The training zone selects the knowledge and TOEIC Part; the target level selects the score range; the map contributes the coefficient. Calculate and validate difficulty during authoring and publication. Learners consume the published set through FG06 and FG04; their answers do not enter this calculation.

## Technical Context

- **Stack:** Go 1.27 / toolchain 1.27.3, PostgreSQL and pgx; existing React 19.3.1, Vite 8.3.6, strict TypeScript 6.0.3 and Phaser 4.2.1 for world consumers. No new dependencies or environment variables.
- **Existing dependencies:** PR [#18](https://github.com/shelterin2006/IntroSE-LittleBird/pull/18) provides the world placement and difficulty schemas. The FG04 compiler must support versioned bank references; FG06 must resolve real training locations and access, and FG05 supplies committed EXP and the authoritative level via PR [#16](https://github.com/shelterin2006/IntroSE-LittleBird/pull/16).
- **Performance:** Query eligible bank content in batches; search bounded combinations outside learner request paths. Check real zone inventories and configured coefficients before rollout. Learner discovery reads already published sets.
- **Scope:** Author-time assembly, validation, publishing and level-aware world discovery. No automatic writing of question text, new grading rules, changes to rewards or new mock scoring.

## Constitution Check

| Gate | Before research | After design |
| --- | --- | --- |
| Scope and ownership | SCRUM-44 follow-up, Huỳnh Thanh Phúc | Zone/level selection, authoring and learner acceptance in [spec.md](spec.md). |
| Technology | Repository stack and FG02/FG04 patterns | Use PR #18, FG04 compiler support and FG05/FG06 integration; no dependency upgrades. |
| Structure and docs | Artifacts under `src/specs/` | Keep application changes in existing Go modules and add later manual evidence under `docs/test/`. |
| Validation | Unit files required for selection, access and publication rules | [Quickstart](quickstart.md) maps tests and includes real-data coverage checks. |
| Security and AI accountability | Protect unpublished content, keys and learner data | Admin-only authoring, server-controlled weights and level, owner-scoped attempts, sanitized failures, no answer-key leak. Disclose AI assistance in the PR. |
| Delivery and review | `staging` target and independent review | Design PR remains on the same branch. Implementation follows the usual Staging verification before release. |
| Product quality | Preserve scoring and rewards | Validate exact bounds, deterministic output, stable versions, route access and explicit empty states. |

## Project Structure

```text
src/specs/007-lesson-question-scoring/
  spec.md
  plan.md
  research.md
  data-model.md
  contracts/http.md
  quickstart.md
```

## Design sequence

1. Add versioned map coefficient and zone/level blueprint storage after PR #18. Configure only the zone–level pairs curators intend to offer. Validate availability against approved catalog items before enabling discovery.
2. Implement the deterministic selector in `src/server/modules/content/`, behind the existing admin middleware. Use FG04 grouping, resource validation and the canonical level catalog. Return no-match instead of creating a partial draft.
3. Integrate with FG02 publishing and the FG04 manifest compiler. Pin source references and versions so delete/archive rules preserve published lessons and existing attempts. Validate the generated lesson and its placement in one publish transaction. Continue to serve existing hand-authored content as before.
4. Integrate FG06 discovery and the FG04 start path with authorized zone and level context. Preserve access checks in detail/start routes, including direct URLs for generated lessons. Update `src/client/features/world/` when FG06 exposes placements; review any UI change in Figma before implementation.
5. Verify authored content, range cutoffs, no-match handling, concurrent publish/retry, correct level across level-ups, and unchanged submission and EXP behavior. Run Staging readiness with real published data before enabling the feature for learners.
