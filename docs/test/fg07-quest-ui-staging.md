# FG07 Quest UI Staging Manual Tests

Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

This document defines the manual procedures and expected results for U06 (T027). Staging execution is pending under T025. The deployed FG07 build, the approved contract version, and the QA seed and account details still need confirmation. [U06 tasks](../../src/specs/006-fg07-quest-ui/tasks.md) · [Local fixture evidence](fg07-quest-ui-fixture-evidence.md) · [Local API and PostgreSQL evidence](fg07-quest-ui-development-evidence.md)

## Staging setup

Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Record the environment, deployment build or commit, and the approved FG07 contract version and document or PR link. Confirm D1 for authenticated reads, activity return, submission correlation and freshness. Confirm D2 for checkpoint order, completion and allowed activity actions. Confirm D3 for reward, zone access, and next-action evidence. Check that the deployed client, server and activity integration use the same approved version.
2. Provision authorized synthetic learners A and B with different Quest records, an empty-list learner or resettable equivalent, and a non-learner role. Seed mixed ordered states, saved resumable attempts, locked checkpoints and quests with reasons, and completed checkpoints with and without replay permission. Seed outcomes with a grant only, access only, both, both still pending, and a confirmed result without a next destination.
3. Confirm the QA controls for delayed reads, temporary failures, dropped submit responses, definitive incomplete results, independently delayed grant and access confirmations, repeat delivery, and session expiry. Use the controls for each named scenario. Record a case as Blocked if its contract dependency, data or control is unavailable.
4. Open a supported desktop browser at 1280 × 800. Repeat the keyboard and layout checks at 1024 px width. Use a fresh browser profile or restore the named seed before each case. Capture sanitized request and response summaries and screenshots as needed. In AC1-01, measure the time from activation to page entry and the time to confirmed data separately. For read-only checks, identify the contract read and inspect the triggered requests for any submit, start or replay writes.

[Specification](../../src/specs/006-fg07-quest-ui/spec.md#user-scenarios--testing) · [Approved contract requirements](../../src/specs/006-fg07-quest-ui/contracts/quest-ui.md#evidence-needed-for-the-live-adapter) · [Quickstart prerequisites](../../src/specs/006-fg07-quest-ui/quickstart.md#staging-prerequisites)

## US1 · Find and open the next checkpoint

Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Case | Steps | Expected result |
| --- | --- | --- |
| AC1-01 | 1. Sign in as A and open `/learn/map`.<br>2. Activate Quest once and open a seeded quest.<br>3. Compare the list and ordered checkpoints with the authorized read. | One activation opens Quest inside the learner shell. The list contains A's quests, each with the confirmed status and applicable actions. Checkpoints match the supplied order. |
| AC1-02 | 1. Choose Start on a startable checkpoint and compare the opened activity with D2.<br>2. Return to Quest.<br>3. Choose Continue on a different checkpoint and compare the attempt with the persisted resume reference. | Start opens the approved activity in its start context. Continue resumes the approved saved attempt. Both activities provide the Quest return path. |
| AC1-03 | 1. Sign in as the empty-list learner.<br>2. Open Quest and wait for the successful read.<br>3. Activate Return to map. | The page explains that no quests are available after the authorized read confirms the empty list. Return to map opens the learner map. |
| AC1-04 | 1. Apply a transient Quest read failure and open Quest.<br>2. Restore the read, then activate Retry.<br>3. Inspect the triggered requests. | Quest shows the read error and Retry. Retry repeats the contract read only. The confirmed list or empty message replaces the error. No attempt, submission or replay write occurs. |
| AC1-05 | 1. Open a seeded in-progress quest with completed, eligible and locked checkpoints.<br>2. Record their status labels, actions and order.<br>3. Return from an activity without submitting and reload Quest. | The quest is In progress. Completed checkpoints stay in their supplied positions, eligible checkpoints offer their allowed actions, and locked checkpoints show their supplied reasons. Order remains stable across return and reload. |
| AC1-06 | 1. Record the seeded checkpoint's lock reason and attempt count.<br>2. Inspect it in Quest, then reopen its saved Quest link.<br>3. Verify the current eligibility through the authorized QA check. | The reason appears in both views. The checkpoint offers no launch. The service denies the locked operation and the attempt count stays unchanged. |
| AC1-07 | 1. Open Quest with a seeded locked quest.<br>2. Inspect the row and its available controls. | The row shows Locked and the approved reason. It offers neither Start nor Continue. |
| AC1-08 | 1. Open Quest and identify a currently available checkpoint.<br>2. Use the QA control to make its activity unavailable before activation.<br>3. Activate the offered action and use the recovery action. | The UI reports the activity is unavailable and allows return to Quest or the map. No new completion, reward or zone access is shown. |
| AC1-09 | 1. From Map, use Tab and Enter or Space as appropriate to open Quest and launch an eligible checkpoint.<br>2. Exercise Retry during a read failure and an approved next action on a confirmed result.<br>3. Repeat at both widths. | All actions are operable by keyboard, with a visible focus indicator. Status and lock reasons remain readable as text. The layouts allow access to every exercised control. |

## US2 · Recover and see confirmed outcomes

Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Case | Steps | Expected result |
| --- | --- | --- |
| AC2-01 | 1. Start the final required checkpoint, submit a qualifying activity and return to Quest.<br>2. Record the confirmed Quest and checkpoint states, order and outcomes.<br>3. Reload with the QA read delay, then release the read. | Quest shows loading while it checks. When the read completes, the same Quest and checkpoint are Completed, with the same order and confirmed outcomes. |
| AC2-02 | 1. Open the result for each seeded variant with a grant only, access only, or both.<br>2. Compare each visible outcome with its own evidence.<br>3. Follow the approved next action or use Return to map for the no-destination variant. | Each variant shows exactly its independently confirmed outcomes. The next action opens the approved destination. A confirmed result without a destination has a working map fallback. |
| AC2-03 | 1. Submit the seeded attempt with the response dropped.<br>2. Fail the following Quest read and return to Quest.<br>3. Activate Retry and inspect the requests it triggers. | Quest explains that it cannot confirm the submission. Retry only performs the status read. No new completion, reward or unlock appears while confirmation is unavailable. |
| AC2-04 | 1. Submit a qualifying attempt and drop the reply after the service saves the submission.<br>2. Verify that commit through the authorized QA record.<br>3. Read Quest via the approved recovery and compare the checkpoint and attempt. | The current confirmation for the same checkpoint and attempt clears pending. Completion and any supported outcomes appear once, with the approved next action or map fallback. |
| AC2-05 | 1. Drop the reply for a submission configured to resolve incomplete.<br>2. Read Quest while the result is pending and after the service releases the definitive outcome.<br>3. Follow the recovery action if the contract permits it. | Quest stays pending until it receives a definitive incomplete result for the same checkpoint and attempt. It then displays confirmed incomplete without new completion, grant or access and offers only authorized recovery. |
| AC2-06 | 1. Open a confirmed result and record its completion, grant, access and announcements.<br>2. Reopen it and repeat delivery using the approved QA control or activity recovery.<br>3. Compare the display, announcements and stored outcome records after delivery. | The completion and each existing outcome appear once. The repeated confirmation produces no extra grant, access or announcement. |
| AC2-07 | 1. Open completed checkpoints with and without replay permission and compare Review and Replay actions.<br>2. Activate permitted Replay and verify the linked activity and attempt context.<br>3. Interrupt that replay and return or recover as the same learner. | Only the permitted checkpoint offers Replay. It opens the approved activity and does not reuse Review as a replay. The prior confirmed completion and outcomes remain visible until a new result is confirmed. |
| AC2-08 | 1. Submit a new attempt and hold its confirmation.<br>2. Return to Quest, reload, then use Check status or Retry while the approved read still returns only prior state.<br>3. Verify correlation each time. | Each read leaves the new attempt pending. Prior checkpoint state remains identifiable as the last confirmed state. The status check does not write. |
| AC2-09 | 1. Start from confirmed completion with the grant and access pending, and record the supplied zone lock reason.<br>2. Release the grant, then access. Repeat from the original seed in the opposite order.<br>3. Compare the UI at each transition and activate the approved action. | Each confirmation appears once when its own evidence arrives, while the other outcome stays pending. The zone keeps its reason until its access is confirmed, then shows open and offers the approved next action or map fallback. |
| AC2-10 | 1. Open Quest with a newer confirmed result.<br>2. Use the QA control to deliver an older response and then a repeated notification or result.<br>3. Compare the visible state and announcements after each delivery. | The newer state stays intact. Neither delivery repeats a grant, zone unlock or announcement. |

## US3 · Keep Quest activity private

Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Case | Steps | Expected result |
| --- | --- | --- |
| AC3-01 | 1. Expire A's session while Quest is open and trigger a protected read.<br>2. Reset and repeat during activity submit or confirmation.<br>3. Sign in again and observe Quest's first authorized read. | The expired session loses access to private content and actions. The UI prompts for sign-in without claiming success for the interrupted operation. After sign-in, a fresh read shows the signed-in learner's confirmed state. |
| AC3-02 | 1. Record B's seeded attempt, progress, grant and access state through the authorized QA view.<br>2. As A, open B's private Quest or result reference and exercise any approved QA check of protected actions. Compare the visible feedback with absent and invalid private references.<br>3. Recheck B's records as an authorized owner or tester. | The server denies A's operation. The UI shows the same generic unavailable state for all three cases and discloses no B details. No new attempt appears and B's progress, grants and access remain unchanged. |
| AC3-03 | 1. Hold A's protected read, sign out, and sign in as B in the same browser.<br>2. Release A's late successful response.<br>3. Reset and repeat with A's delayed 401. | Only B's confirmed state and authorized actions appear. The late success adds no A data, and the late 401 does not sign B out. |

## T025 execution record

Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Staging status** · Blocked, 0/22 run. The run requires D1–D3 approval, a matching deployed client and FG07 service, and authorized QA accounts, seeds and fault controls. Record one entry per AC and variant after executing the applicable steps.

| Run field | Value |
| --- | --- |
| Date, tester and environment | Pending Staging run |
| Deployed client and server build or commit | Pending deployment verification |
| Approved FG07 contract version and PR or document link | Pending D1–D3 approval |
| QA seed version, synthetic account aliases and control references | Pending QA setup |
| Browser version, OS and viewport | Pending Staging run |

| AC and variant | Pass / Fail / Blocked | Actual result and sanitized evidence | Defect or blocking dependency |
| --- | --- | --- | --- |
| Pending execution | — | — | — |
