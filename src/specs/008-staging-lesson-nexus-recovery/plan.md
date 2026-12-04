# Implementation plan for staging lesson recovery and NEXUS

**Branch** `feat/staging-nexus-pretest` · **Date** 2026-12-04 · **Baseline** `bf6c21f` · [Requirements](spec.md)

## Summary

Restore staging media delivery first. In parallel, review the source bank and implement a ten-question NEXUS form and score-independent chip installation. Publish the form after all ten slots pass review and its media prepares from the application origin.

The read-only staging inventory found **70 published lessons** and **zero default NEXUS form rows**. After lowering the four missing slots to available levels, the published bank contains enough distinct candidate IDs for all ten slots. Their difficulty labels are automatic estimates. See the [inventory and diagnosis](research.md) before assigning question IDs.

## Technical context

Use the existing Go 1.27 / go1.27.3 API, PostgreSQL, Cloudflare R2 and React 19.3.1, Vite 8.3.6, TypeScript 6.0.3 strict, Node 24.22.x and Phaser 4.2.1 baseline. This plan adds no dependencies. The app origin is `https://staging-littlebird.shel.id.vn` and its media origin is `https://media-staging.shel.id.vn`. Public media prepare uses a complete GET with no credentials and rejects redirects. See [requirements.txt](../../../requirements.txt).

## Implementation order

| Phase | Responsible role | Work and exit evidence |
| --- | --- | --- |
| 1. Restore Lesson and ETS media | DevOps | Save the current CORS policy. Add the exact staging app origin with `GET` to R2 bucket `littlebird-staging`. Preserve existing rules. Purge affected URLs on the staging media hostname. Capture a cold and a cached GET for a real PNG and MP3 with `200`, correct MIME, matching `Access-Control-Allow-Origin` and complete bytes. Retry prepare in a learner browser and verify a media-heavy ETS lesson and a reading-only control. No asset re-import or app rebuild is needed for this CORS change. |
| 2. Select and review ten existing questions | Content lead and independent reviewer | Use the [revised slot matrix](spec.md). Review Part 2 level 4 and Part 4 level 5 first because each has only two candidates. Select two distinct Part 1 level-3 questions and two distinct Part 5 level-2 questions. Verify difficulty, source revisions, answer keys and media for every selected question. Record intended group IDs and versions, original question IDs and versions, difficulty provenance, original numbering and required media. |
| 3. Build the ten-item pretest policy | Backend and frontend owners | Replace the default full-group selection for this new pretest with an exact ordered slot policy. Resolve selected item IDs against current published manifests on the server. Reuse diagnostic subsets and pin full shared stimuli. Preserve protection, version checks, publication transactions and older attempts. Test the serializer, preflight and grading against an exact 10-item fixture. Scale any score presentation from the real total. |
| 4. Install the seven chips on completion | Progress and frontend owners | Derive actual NEXUS completion in the server's progress snapshot from a submitted, owned NEXUS attempt and persisted result. Expose per-Part chip state, keep accuracy distinct and refresh result, Profile and Sector data. Allow access to eligible lessons across all seven Night City sectors regardless of score. Preserve current map level, placement, publication and ownership checks. Update Diagnosis so a legacy sample alone cannot hide the new pretest. |
| 5. Publish and validate | Content admin and QA | Verify media and all ten slots in a disposable environment, then deploy the reviewed code to staging. Use the Admin form workflow to create and publish the approved first revision. Verify preflight shows 10, confirm complete browser prepare and submit a `0/10` attempt on a QA learner. Reload, see `7/7` chips, open eligible activities across all seven sectors and confirm the result still reads `0/10`. |

Phases 1 and 2 can start independently. Phase 5 depends on all four prior phases. Publication requires ten distinct candidates that pass review and media verification.

## Guardrails and rollback

- The operations above target staging only. Use the authorized operator session and separate read-only inventory and content admin roles. Keep answer keys, transcripts, credential values and learner data out of repository artifacts. Rotate the staging database password shared during planning before future operational use.
- CORS rollback restores the captured rule set and refreshes affected staging edge cache entries. Compare the known PNG and MP3 again. Preserve R2 objects and their keys.
- On a failed NEXUS rollout, stop new starts through the approved form lifecycle or restore a known-good compatible release. Preserve submitted attempts, their pinned manifests, and historical results. The audit found no previous default form in staging, so the first rollout has no prior NEXUS revision to restore. Agree on the disable path with the release owner before first publication. Avoid deleting form, question or media rows as a rollback.

## Constitution check

- **Scope and ownership.** The requirements and validation are explicit. Assign the implementation work and named owners in Jira before implementation. This plan does not create or assign tickets.
- **Stack and structure.** Use the baseline above, existing modules under `src/server` and `src/client`, and existing DB records under `src/database`. Support material lives with this Spec Kit feature. Put signed QA evidence in `docs/test/` using course attribution and packaging rules.
- **Validation.** Require companion Go tests for selection, form validation and progress rules and companion Vitest tests for chip rendering and post-submit state. Require PostgreSQL integration tests for publish, pinned history, ownership and retry, plus the [staging quickstart](quickstart.md). Run required CI and independent review before merge.
- **Security.** Admin RBAC and same-origin mutation checks stay in force. The client cannot grant a chip or select arbitrary answer keys. Validate stale and foreign inputs, and ensure preflight does not expose answers or protected data. Pin the deployed SHA and redact operational evidence.
- **Delivery.** Split the implementation into focused task branches from `staging`, open PRs into `staging` and require independent review. Record the existing CI checks, rollout and rollback receipts and browser checks before promoting. No production changes form part of this staging plan.

Design review preserves the stack, authorization and scoring invariants. Exact item membership and the release owner's approved disable procedure remain pre-publication dependencies.

## Project structure

- [Research and inventory](research.md)
- [Data model and existing stores](data-model.md)
- [Operator and learner contracts](contracts/staging-and-nexus.md)
- [Validation quickstart](quickstart.md)
