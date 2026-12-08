# TASK-47 — World Map Unlock Manual Test Cases

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

## Scope and prerequisites

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

Use a non-production deployment with both dependency PRs and TASK-47 migrations applied. Create two test learners, published Night City zones, and a **test-only** second map with an approved test threshold of Lv2. Do not expose real user data in evidence. Record the deployment, commit, browser/version, viewport, tester, date, and actual results at execution time. No browser cases below have been run in this draft.

## TC-01 — All Night City zones are open at Lv1

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

1. Sign in as a new learner with zero EXP.
2. Open Night City and inspect the seven training zones.
3. Visit Part 1 and Part 7 by direct link, then visit their published lesson or practice lists.

**Expected**: Night City is open; neither zone is locked because of player level. Empty zones may report unavailable content. A published eligible lesson remains startable.

**Actual result**: Not executed. **Status**: Not run.

## TC-02 — Locked second map denies direct access

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

1. As a learner at 199 EXP, view the map list and note the second map's Lv2 requirement.
2. Paste direct links to that map's zone, its practice list, and a lesson/attempt start within it.
3. Check the learner's attempt list after the rejected start.

**Expected**: Map is locked; protected reads/starts return `MAP_LOCKED` without protected content or a newly created attempt. A link to an unknown map returns not found, not Night City content.

**Actual result**: Not executed. **Status**: Not run.

## TC-03 — Earned unlock persists

Performed by: AI-assisted draft | Reviewed by: Pending team review | Edited by: AI-assisted draft

1. Earn a confirmed first-completion award that moves the learner from 190 to 200 EXP.
2. Return to the map list and enter the second map's published zone.
3. Sign out and sign back in; visit the map again. Replay the submitted attempt and check the unlock count.

**Expected**: The Lv2 map opens after the committed award, remains open in the new session, and has exactly one owner/map unlock. A failed award does not open it. Another learner cannot use this unlock.

**Actual result**: Not executed. **Status**: Not run.
