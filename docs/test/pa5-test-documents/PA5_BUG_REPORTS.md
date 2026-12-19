# PA5 Bug Reports

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

Little Bird TOEIC Journey · PA5 QA package

[Test Plan](PA5_TEST_PLAN.md) · [Test Cases](PA5_TEST_CASES.md) · [Test Execution Results](PA5_TEST_EXECUTION_RESULTS.md)

The current Team 2 Bug report contains 32 defects. This report pairs each record with the available repair and verification evidence from the tracker and GitHub. [Team 2 Bug report tracker](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449)

## Report scope and evidence

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="report-scope"></a>

**30** defects have an identified merged repair. Eighteen have earlier recorded passing retests (four staging and fourteen local). Twelve additional PR #90 repairs have branch or CI evidence. The consolidated image is deployed to staging. A fresh per-defect staging retest is unverified for those twelve. Of the two remaining defects, one has a live retest with regression coverage. The other has a passing quota case and an unverified harness correction. The tracker’s date column is labeled simulated, so those values are reproduced as simulated log dates. The report reconciles the 32 tracker rows with GitHub evidence. PR #90 also describes the deferral and numeric sorting changes associated with FG03-BUG-01 and FG06-BUG-06, which are outside the current tracker. The active sorting case FG06-17 links to PR #90. [Current Bug report rows](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A1:I33) · [Execution summary](PA5_TEST_EXECUTION_RESULTS.md#group-summary)

| Defect | Regression case | PR evidence | Retest evidence |
| --- | --- | --- | --- |
| [FG02-BUG-01](#fg02-bug-01) | [FG02-16](PA5_TEST_CASES.md#fg02-16) | [PR #62](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62) · Merged | Local Pass |
| [FG02-BUG-02](#fg02-bug-02) | [FG02-13](PA5_TEST_CASES.md#fg02-13) | [PR #62](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62) · Merged | Staging Pass |
| [FG02-BUG-03](#fg02-bug-03) | [FG02-17](PA5_TEST_CASES.md#fg02-17) | [PR #58](https://github.com/shelterin2006/IntroSE-LittleBird/pull/58) · Merged | Local Pass |
| [FG02-BUG-04](#fg02-bug-04) | [FG02-17](PA5_TEST_CASES.md#fg02-17) | [PR #58](https://github.com/shelterin2006/IntroSE-LittleBird/pull/58) · Merged | Local Pass |
| [FG02-BUG-05](#fg02-bug-05) | [FG02-18](PA5_TEST_CASES.md#fg02-18) | [PR #58](https://github.com/shelterin2006/IntroSE-LittleBird/pull/58) · Merged | Local Pass |
| [FG02-BUG-06](#fg02-bug-06) | [FG02-19](PA5_TEST_CASES.md#fg02-19) | [PR #62](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62) · Merged | Local Pass |
| [FG03-BUG-02](#fg03-bug-02) | [FG03-02](PA5_TEST_CASES.md#fg03-02) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG03-BUG-03](#fg03-bug-03) | [FG03-02](PA5_TEST_CASES.md#fg03-02) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG04-BUG-01](#fg04-bug-01) | [FG04-16](PA5_TEST_CASES.md#fg04-16) | [PR #16](https://github.com/shelterin2006/IntroSE-LittleBird/pull/16) · Merged | Local Pass |
| [FG06-BUG-01](#fg06-bug-01) | [FG06-10](PA5_TEST_CASES.md#fg06-10) | [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged | Local Pass |
| [FG06-BUG-02](#fg06-bug-02) | [FG06-09](PA5_TEST_CASES.md#fg06-09) | [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged | Local Pass |
| [FG06-BUG-03](#fg06-bug-03) | [FG06-11](PA5_TEST_CASES.md#fg06-11) | [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged | Local Pass |
| [FG06-BUG-04](#fg06-bug-04) | [FG06-16](PA5_TEST_CASES.md#fg06-16) | [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged | Local Pass |
| [FG06-BUG-07](#fg06-bug-07) | [FG06-19](PA5_TEST_CASES.md#fg06-19) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG07-BUG-01](#fg07-bug-01) | [FG07-01](PA5_TEST_CASES.md#fg07-01) | [PR #85](https://github.com/shelterin2006/IntroSE-LittleBird/pull/85) · Merged | Staging Pass |
| [FG07-BUG-02](#fg07-bug-02) | [FG07-06](PA5_TEST_CASES.md#fg07-06) | [PR #85](https://github.com/shelterin2006/IntroSE-LittleBird/pull/85) · Merged | Staging Pass |
| [FG08-BUG-01](#fg08-bug-01) | [FG08-24](PA5_TEST_CASES.md#fg08-24) | [PR #61](https://github.com/shelterin2006/IntroSE-LittleBird/pull/61) · Merged | Staging Pass |
| [FG08-BUG-02](#fg08-bug-02) | [FG08-06](PA5_TEST_CASES.md#fg08-06) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG08-BUG-03](#fg08-bug-03) | [FG08-07](PA5_TEST_CASES.md#fg08-07) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Regression coverage | Live provider Pass |
| [FG08-BUG-04](#fg08-bug-04) | [FG08-20](PA5_TEST_CASES.md#fg08-20) | Repair PR unverified | Case Pass, harness retest unverified |
| [FG08-BUG-05](#fg08-bug-05) | [FG08-12](PA5_TEST_CASES.md#fg08-12) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG08-BUG-06](#fg08-bug-06) | [FG08-13](PA5_TEST_CASES.md#fg08-13) · [FG08-01](PA5_TEST_CASES.md#fg08-01) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG08-BUG-07](#fg08-bug-07) | [FG08-21](PA5_TEST_CASES.md#fg08-21) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG08-BUG-08](#fg08-bug-08) | [FG08-17](PA5_TEST_CASES.md#fg08-17) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG08-BUG-09](#fg08-bug-09) | [FG08-19](PA5_TEST_CASES.md#fg08-19) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG09-BUG-01](#fg09-bug-01) | [FG09-01](PA5_TEST_CASES.md#fg09-01) | [PR #25](https://github.com/shelterin2006/IntroSE-LittleBird/pull/25) · Merged | Local Pass |
| [FG09-BUG-02](#fg09-bug-02) | [FG09-06](PA5_TEST_CASES.md#fg09-06) | [PR #25](https://github.com/shelterin2006/IntroSE-LittleBird/pull/25) · Merged | Local Pass |
| [FG09-BUG-03](#fg09-bug-03) | [FG09-07](PA5_TEST_CASES.md#fg09-07) | [PR #25](https://github.com/shelterin2006/IntroSE-LittleBird/pull/25) · Merged | Local Pass |
| [FG09-BUG-04](#fg09-bug-04) | [TC-VOC-15](PA5_TEST_CASES.md#fg09-12-archive) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG10-BUG-01](#fg10-bug-01) | [TC-MCK-09](PA5_TEST_CASES.md#fg10-04-archive) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG10-BUG-02](#fg10-bug-02) | [FG08-23](PA5_TEST_CASES.md#fg08-23) | [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed | Branch and CI checks |
| [FG10-BUG-03](#fg10-bug-03) | [TC-MCK-03](PA5_TEST_CASES.md#fg10-06-archive) | [PR #46](https://github.com/shelterin2006/IntroSE-LittleBird/pull/46) · Merged | Local Pass |

## FG02-BUG-01 · Teaching and placement controls lost their styling

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg02-bug-01"></a>

**Group** FG02 · **Severity** Low · **Simulated log date** 2026-12-15 · **Reporter in tracker** Tạ Đức Dũng

**Reproduction.**

1. Sign in as a QA admin and open the Gig Editor.
2. Open Teaching, Groups, and Placement in a draft. Compare buttons, fields and spacing with adjacent editor panels.

**Expected.** Controls use the same styles and spacing as the rest of the editor.

**Observed before repair.** Buttons fell back to browser defaults and fields were crowded.

**Repair.** Apply the editor styles to Teaching, Groups, and Placement controls. [PR #62](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62) · Merged

**Retest · Local Pass.** The local component suite on a0b770f passed 8/8. The specific admin panel still needs a staging recheck.

[FG02-16](PA5_TEST_CASES.md#fg02-16) · [FG02-16 result](PA5_TEST_EXECUTION_RESULTS.md#fg02-16-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A2:I2)

## FG02-BUG-02 · Learners were redirected without an access-denied message

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg02-bug-02"></a>

**Group** FG02 · **Severity** Low · **Simulated log date** 2026-12-16 · **Reporter in tracker** Tạ Đức Dũng

**Reproduction.**

1. Sign in as a QA learner.
2. Open the admin Gig Editor route directly and observe the response and destination.

**Expected.** Access is denied and the page offers a way back to learning.

**Observed before repair.** The API returned 403, but the UI redirected to Diagnosis without explaining the denial.

**Repair.** Render Access denied and a Return to learning action for the forbidden admin route. [PR #62](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62) · Merged

**Retest · Staging Pass.** In RETEST-17B on staging, the page showed both controls and the read API returned FORBIDDEN. The local write test also returned 403.

[FG02-13](PA5_TEST_CASES.md#fg02-13) · [FG02-13 result](PA5_TEST_EXECUTION_RESULTS.md#fg02-13-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A3:I3)

## FG02-BUG-03 · Published Teaching content was hidden

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg02-bug-03"></a>

**Group** FG02 · **Severity** Medium · **Simulated log date** 2026-12-17 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Sign in as a QA admin.
2. Open a Published lesson with Teaching. Open an Archived fixture as a regression control.

**Expected.** Teaching remains readable in Published and Archived lessons, with edits disabled.

**Observed before repair.** The Gig Editor hid Teaching for the Published lesson.

**Repair.** Show Teaching in read-only mode for Published and Archived lessons. [PR #58](https://github.com/shelterin2006/IntroSE-LittleBird/pull/58) · Merged

**Retest · Local Pass.** The local read-only checks passed on 18 December 2026. Both statuses still need a staging recheck.

[FG02-17](PA5_TEST_CASES.md#fg02-17) · [FG02-17 result](PA5_TEST_EXECUTION_RESULTS.md#fg02-17-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A4:I4)

## FG02-BUG-04 · The admin Teaching API used PascalCase

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg02-bug-04"></a>

**Group** FG02 · **Severity** Low · **Simulated log date** 2026-12-17 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Read Teaching for a QA lesson through the admin client.
2. Compare response keys with the frontend contract.

**Expected.** The Teaching response uses camelCase keys.

**Observed before repair.** The list response used PascalCase keys.

**Repair.** Serialize Teaching response fields with the camelCase names used by the client. [PR #58](https://github.com/shelterin2006/IntroSE-LittleBird/pull/58) · Merged

**Retest · Local Pass.** The local camelCase and authorization checks passed on 18 December 2026.

[FG02-17](PA5_TEST_CASES.md#fg02-17) · [FG02-17 result](PA5_TEST_EXECUTION_RESULTS.md#fg02-17-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A5:I5)

## FG02-BUG-05 · Uploading a new Part 1 image returned MEDIA_UNAVAILABLE

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg02-bug-05"></a>

**Group** FG02 · **Severity** Medium · **Simulated log date** 2026-12-15 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Open a draft Listening Part 1 lesson as a QA admin.
2. Upload a valid new image and try to attach it in the asset picker. Compare with an existing asset.

**Expected.** The upload registers the image so the admin can attach it and publish the lesson.

**Observed before repair.** The new upload returned HTTP 503 MEDIA_UNAVAILABLE. Existing assets were selectable.

**Repair.** Restore the upload and registration path for newly uploaded assets in the editor. [PR #58](https://github.com/shelterin2006/IntroSE-LittleBird/pull/58) · Merged

**Retest · Local Pass.** Local upload, attachment and publication passed on 18 December 2026. The staging media store still needs a recheck.

[FG02-18](PA5_TEST_CASES.md#fg02-18) · [FG02-18 result](PA5_TEST_EXECUTION_RESULTS.md#fg02-18-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A6:I6)

## FG02-BUG-06 · Draft Teaching could not be deleted

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg02-bug-06"></a>

**Group** FG02 · **Severity** Medium · **Simulated log date** 2026-12-17 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Open a draft with Teaching as a QA admin.
2. Look for a delete action and exercise the draft Teaching delete endpoint in the QA fixture.

**Expected.** A confirmed delete removes the draft Teaching item and it stays removed on reload.

**Observed before repair.** The editor had no delete action and the API returned HTTP 405.

**Repair.** Add the draft-only delete operation and confirmation flow, including conflict handling. [PR #62](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62) · Merged

**Retest · Local Pass.** Local confirm, cancel and conflict scenarios passed on 18 December 2026.

[FG02-19](PA5_TEST_CASES.md#fg02-19) · [FG02-19 result](PA5_TEST_EXECUTION_RESULTS.md#fg02-19-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A7:I7)

## FG03-BUG-02 · NEXUS reload reset the current question

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg03-bug-02"></a>

**Group** FG03 · **Severity** Medium · **Simulated log date** 2026-12-14 · **Reporter in tracker** Lê Trần Nguyên Ngọc

**Reproduction.**

1. Start NEXUS and save an answer.
2. Move to the next question and reload the attempt URL.

**Expected.** The same attempt, saved answer and active question are restored.

**Observed before repair.** The saved answer survived, but navigation returned to question one.

**Repair.** Persist the question index and restore it when reloading an existing attempt. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team archive records a passing check on 19 December for the reload and resume branch. The active FG03-02 row also records a pass.

[FG03-02](PA5_TEST_CASES.md#fg03-02) · [FG03-02 result](PA5_TEST_EXECUTION_RESULTS.md#fg03-02-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A8:I8) · [Team archive retest](PA5_TEST_EXECUTION_RESULTS.md#fg03-02-archive-result) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG03-BUG-03 · Diagnosis offered no Resume action for an in-progress NEXUS attempt

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg03-bug-03"></a>

**Group** FG03 · **Severity** High · **Simulated log date** 2026-12-16 · **Reporter in tracker** Lê Trần Nguyên Ngọc

**Reproduction.**

1. Start NEXUS and save an answer.
2. Leave the assessment and return to Diagnosis.
3. Look for Resume and check that it restores the existing attempt.

**Expected.** Resume opens the same attempt at the last saved question.

**Observed before repair.** Diagnosis only offered a new start. The old attempt URL remained usable.

**Repair.** Add a Resume action backed by the learner's in-progress attempt and restore the saved question. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team archive records a passing check on 19 December for the reload and resume branch. The active FG03-02 row also records a pass.

[FG03-02](PA5_TEST_CASES.md#fg03-02) · [FG03-02 result](PA5_TEST_EXECUTION_RESULTS.md#fg03-02-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A9:I9) · [Team archive retest](PA5_TEST_EXECUTION_RESULTS.md#fg03-02-archive-result) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG04-BUG-01 · The Accuracy column was clipped at 1280 × 800

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg04-bug-01"></a>

**Group** FG04 · **Severity** Low · **Simulated log date** 2026-12-15 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Set the browser viewport to 1280 × 800 and complete a Part 5 lesson.
2. Open the By skill table in the result and inspect the Accuracy column.

**Expected.** The column heading and values are readable without horizontal scrolling.

**Observed before repair.** The column was clipped and required roughly 31 px of horizontal scrolling.

**Repair.** Adjust the result table sizing so Accuracy fits at the target viewport. [PR #16](https://github.com/shelterin2006/IntroSE-LittleBird/pull/16) · Merged

**Retest · Local Pass.** Chrome at 1280 × 800 on local 4ea6dd3 showed the column without horizontal scrolling.

[FG04-16](PA5_TEST_CASES.md#fg04-16) · [FG04-16 result](PA5_TEST_EXECUTION_RESULTS.md#fg04-16-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A10:I10)

## FG06-BUG-01 · Night City HUD covered interaction targets

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg06-bug-01"></a>

**Group** FG06 · **Severity** High · **Simulated log date** 2026-12-10 · **Reporter in tracker** Tạ Đức Dũng

**Reproduction.**

1. Open Night City at 1366 × 768.
2. Walk near a door and inspect the interaction prompt, HUD panels and account strip.

**Expected.** Doors and interaction prompts remain readable and the account strip fits.

**Observed before repair.** Side panels overlapped doors and the help strip, and account details wrapped.

**Repair.** Reflow the map HUD and reserve space for interactive content at the tested viewport. [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged

**Retest · Local Pass.** Local browser retest on 1f41b50 passed at 1366 × 768.

[FG06-10](PA5_TEST_CASES.md#fg06-10) · [FG06-10 result](PA5_TEST_EXECUTION_RESULTS.md#fg06-10-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A11:I11)

## FG06-BUG-02 · AFTERLIFE opened the wrong destination

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg06-bug-02"></a>

**Group** FG06 · **Severity** High · **Simulated log date** 2026-12-09 · **Reporter in tracker** Tạ Đức Dũng

**Reproduction.**

1. Open Night City and walk up to AFTERLIFE.
2. Press E and check the destination.

**Expected.** The learner's Vocabulary Notebook opens.

**Observed before repair.** A Sim Room unavailable notice appeared and the learner stayed on the map.

**Repair.** Route the AFTERLIFE interaction to Vocabulary Notebook. [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged

**Retest · Local Pass.** Local browser retest on 1f41b50 opened the notebook from the door.

[FG06-09](PA5_TEST_CASES.md#fg06-09) · [FG06-09 result](PA5_TEST_EXECUTION_RESULTS.md#fg06-09-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A12:I12)

## FG06-BUG-03 · An invisible obstruction blocked the sidewalk beside Grace

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg06-bug-03"></a>

**Group** FG06 · **Severity** High · **Simulated log date** 2026-12-10 · **Reporter in tracker** Tạ Đức Dũng

**Reproduction.**

1. Enter Night City at the default spawn.
2. Hold D for approximately 1.5 seconds while passing Grace.

**Expected.** The avatar continues east along the sidewalk.

**Observed before repair.** The avatar stopped beside Grace despite continued movement input.

**Repair.** Adjust map collisions to leave a walkable path east past Grace. [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged

**Retest · Local Pass.** Local browser retest on 1f41b50 reached the eastern sidewalk.

[FG06-11](PA5_TEST_CASES.md#fg06-11) · [FG06-11 result](PA5_TEST_EXECUTION_RESULTS.md#fg06-11-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A13:I13)

## FG06-BUG-04 · The avatar disappeared under the right HUD

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg06-bug-04"></a>

**Group** FG06 · **Severity** Medium · **Simulated log date** 2026-12-08 · **Reporter in tracker** Tạ Đức Dũng

**Reproduction.**

1. Open Night City and walk east past AFTERLIFE.
2. Continue toward the right edge with the HUD open.

**Expected.** The avatar remains visible near the interaction points.

**Observed before repair.** The right-side HUD covered the avatar.

**Repair.** Adjust the camera or HUD layout to keep the avatar clear of the side panel. [PR #39](https://github.com/shelterin2006/IntroSE-LittleBird/pull/39) · Merged

**Retest · Local Pass.** On local 1f41b50 the avatar stayed visible at 1366 × 768 and 1920 × 1080.

[FG06-16](PA5_TEST_CASES.md#fg06-16) · [FG06-16 result](PA5_TEST_EXECUTION_RESULTS.md#fg06-16-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A14:I14)

## FG06-BUG-07 · Tower reused a graded lesson on a newly unlocked floor

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg06-bug-07"></a>

**Group** FG06 · **Severity** Medium · **Simulated log date** 2026-12-16 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Use the Tower fixture with fewer than three graded Level 1 lessons.
2. Reach Level 3 and inspect Floor 2 and its lesson.
3. Finish a lesson launched from Tower and inspect the return action.

**Expected.** Floor 2 has its own progression state and a Tower-launched lesson offers a return to Tower.

**Observed before repair.** Floor 2 inherited the cleared state and score for a reused lesson. The result had no Tower return action.

**Repair.** Track lessons already claimed by another floor and propagate Tower origin to the lesson result. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team recorded passing Go and Vitest checks for fab91d79. The repair is in the deployed staging image. A feature-level staging retest is unverified.

[FG06-19](PA5_TEST_CASES.md#fg06-19) · [FG06-19 result](PA5_TEST_EXECUTION_RESULTS.md#fg06-19-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A15:I15) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG07-BUG-01 · Completing a quest did not return the learner to the full list

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg07-bug-01"></a>

**Group** FG07 · **Severity** Medium · **Simulated log date** 2026-12-17 · **Reporter in tracker** Sử Trường Giang

**Reproduction.**

1. Sign in as a QA learner with two available quests.
2. Complete Mission 1 and use the return action from the last result.
3. Inspect the quest order and try to start Mission 2.

**Expected.** The return action opens the full list, actionable quests appear first, and another quest can start.

**Observed before repair.** The return action reopened only the completed quest. The completed quest could also precede available quests in the list.

**Repair.** Return learners to the full list after completion and place completed quests after available work. [PR #85](https://github.com/shelterin2006/IntroSE-LittleBird/pull/85) · Merged

**Retest · Staging Pass.** Staging showed Mission 2 ahead of Completed quests and allowed Start. Mission 1's badge survived reload.

[FG07-01](PA5_TEST_CASES.md#fg07-01) · [FG07-01 result](PA5_TEST_EXECUTION_RESULTS.md#fg07-01-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A16:I16)

## FG07-BUG-02 · Keyboard focus was hidden during quest navigation

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg07-bug-02"></a>

**Group** FG07 · **Severity** Medium · **Simulated log date** 2026-12-17 · **Reporter in tracker** Sử Trường Giang

**Reproduction.**

1. Open the Quest journey using only Tab and Enter at 1280 × 800.
2. Start a checkpoint, tab to Save Word, return to Quest and open Review.
3. Repeat at 1024 × 800.

**Expected.** Focus remains visible while entering Quest, completing a checkpoint and navigating the result.

**Observed before repair.** Focus moved offscreen on the map or behind the checkpoint's fixed controls.

**Repair.** Keep keyboard focus visible across Quest entry and sticky attempt controls. [PR #85](https://github.com/shelterin2006/IntroSE-LittleBird/pull/85) · Merged

**Retest · Staging Pass.** Staging passed Tab and Enter at both sizes and showed focus at Save Word. A separate local 503 fixture passed Retry.

[FG07-06](PA5_TEST_CASES.md#fg07-06) · [FG07-06 result](PA5_TEST_EXECUTION_RESULTS.md#fg07-06-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A17:I17)

## FG08-BUG-01 · Birdie advertised availability but could not send

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-01"></a>

**Group** FG08 · **Severity** High · **Simulated log date** 2026-12-14 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Open Birdie in the QA environment and observe its availability.
2. Ask the since/for grammar question and inspect the response.

**Expected.** An available Birdie returns a TOEIC explanation with the correct since/for distinction.

**Observed before repair.** The availability check was positive, but message send returned HTTP 503 INVALID_CREDENTIALS.

**Repair.** Migrate the configured provider and API key handling in PR #61. The exact credential state during the failure was not recorded. [PR #61](https://github.com/shelterin2006/IntroSE-LittleBird/pull/61) · Merged

**Retest · Staging Pass.** The team staging retest returned HTTP 200 and the expected grammar explanation.

[FG08-24](PA5_TEST_CASES.md#fg08-24) · [FG08-24 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-24-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A18:I18)

## FG08-BUG-02 · Practice suggestions omitted saved study preferences

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-02"></a>

**Group** FG08 · **Severity** Medium · **Simulated log date** 2026-12-15 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Set a learner goal and study duration.
2. Ask Birdie to recommend Part 2 practice from the map.
3. Compare the recommendation and launch target with the profile and unlocked lessons.

**Expected.** Recommendations use the saved goal and study duration and point to an authorized lesson.

**Observed before repair.** The Part 2 suggestion ignored the stored goal and study duration.

**Repair.** Read the saved study profile and placement data and validate the launch lesson against learner access. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team recorded a local Go pass for the repair branch. A separate staging retest is unverified.

[FG08-06](PA5_TEST_CASES.md#fg08-06) · [FG08-06 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-06-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A19:I19) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG08-BUG-03 · A follow-up used an older, unrelated topic

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-03"></a>

**Group** FG08 · **Severity** Medium · **Simulated log date** 2026-12-14 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. In a QA conversation, discuss the word charge and then ask for two Listening tips.
2. Ask Birdie to repeat the second Listening tip.

**Expected.** The answer resolves the reference to the second tip from the recent exchange.

**Observed before repair.** Birdie returned to the earlier discussion of charge.

**Repair.** PR #90 contains the multi-turn regression test consolidated from PR #55. A specific repair for this issue remains unverified. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Regression coverage

**Retest evidence.** The live-provider case passed with the recent Listening context. A separate staging retest is unverified.

[FG08-07](PA5_TEST_CASES.md#fg08-07) · [FG08-07 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-07-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A20:I20) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG08-BUG-04 · The RAG quota assertion disagreed with reservation logs

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-04"></a>

**Group** FG08 · **Severity** Low · **Simulated log date** 2026-12-17 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Run the controlled Birdie RAG quota test.
2. Compare the number of valid quota reservations expected by the fixture with the reservation log.

**Expected.** The assertion and observed reservations agree with the quota policy.

**Observed before repair.** The harness expected two reservations and recorded four.

**Repair.** PR #70 adds submitted-review checks, including quota preservation for rejected requests. Repair PR unverified

**Retest evidence.** The team records FG08-20 as Pass for quota behavior. A retest of the original reservation-count mismatch remains unverified.

[FG08-20](PA5_TEST_CASES.md#fg08-20) · [FG08-20 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-20-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A21:I21) · [Related review coverage in PR #70](https://github.com/shelterin2006/IntroSE-LittleBird/pull/70)

## FG08-BUG-05 · The outbound privacy check sent mock credential text

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-05"></a>

**Group** FG08 · **Severity** Medium · **Simulated log date** 2026-12-17 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Submit the approved dummy credential fixture to the QA Birdie privacy check.
2. Inspect the provider call count and token reservation deltas.

**Expected.** The privacy check blocks the sample before any provider call or quota reservation.

**Observed before repair.** The mock credential text reached the provider, produced two calls and reduced the token allowance.

**Repair.** Extend the outbound privacy guard and run the credential check before model dispatch and quota use. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** Local Go checks passed with zero calls and zero quota reservations on the repair branch.

[FG08-12](PA5_TEST_CASES.md#fg08-12) · [FG08-12 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-12-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A22:I22) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG08-BUG-06 · A primary model timeout ended the request before fallback

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-06"></a>

**Group** FG08 · **Severity** High · **Simulated log date** 2026-12-17 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Run the controlled provider-timeout fixtures for both the planning and response steps.
2. Inspect the response and fallback call count.

**Expected.** A qualifying timeout triggers one fallback attempt within the original deadline.

**Observed before repair.** The server immediately returned HTTP 503 AI_UNAVAILABLE before trying the fallback.

**Repair.** Retry planning or response generation once on the configured fallback after a provider deadline error. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team recorded Go passes and four passing live-model cases in FG08-01 through FG08-04. A separate staging retest is unverified.

[FG08-13](PA5_TEST_CASES.md#fg08-13) · [FG08-01](PA5_TEST_CASES.md#fg08-01) · [FG08-13 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-13-result) · [FG08-01 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-01-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A23:I23) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG08-BUG-07 · An invalid model JSON response skipped fallback

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-07"></a>

**Group** FG08 · **Severity** Medium · **Simulated log date** 2026-12-17 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Use the fixture that returns invalid or schema-mismatched model JSON.
2. Compare the validated output and the fallback call count.

**Expected.** The application validates the payload and tries the fallback once when the first response is invalid.

**Observed before repair.** The validator failed and the request returned HTTP 503 immediately.

**Repair.** Add one bounded fallback on invalid plan or step output. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The local Go regression passed on the repair branch.

[FG08-21](PA5_TEST_CASES.md#fg08-21) · [FG08-21 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-21-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A24:I24) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG08-BUG-08 · Birdie answered an image-dependent Part 1 item without its image

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-08"></a>

**Group** FG08 · **Severity** High · **Simulated log date** 2026-12-15 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Open the controlled Part 1 review fixtures with and without the required photo.
2. Request an explanation and inspect validation and model routing.

**Expected.** Missing essential imagery returns 422 INSUFFICIENT_CONTEXT. A usable image routes to a vision-capable model.

**Observed before repair.** A text-only model returned HTTP 200 despite the missing image.

**Repair.** Validate the photo before dispatch and use a vision-capable fallback when the question requires the image. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The local Go regression passed. A separate staging retest is unverified.

[FG08-17](PA5_TEST_CASES.md#fg08-17) · [FG08-17 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-17-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A25:I25) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG08-BUG-09 · Birdie review excluded Placement and Mock attempts

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg08-bug-09"></a>

**Group** FG08 · **Severity** High · **Simulated log date** 2026-12-15 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Finish the controlled Lesson, Placement and Mock attempts.
2. Open the results and request an explanation from each review type.

**Expected.** Review requests work for all three supported types and enforce the applicable image policy.

**Observed before repair.** Placement and Mock review lacked the action or returned HTTP 404.

**Repair.** Extend attempt review and client feedback to lesson, diagnostic and mock results. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team recorded passing Go and Vitest checks. A separate staging retest is unverified.

[FG08-19](PA5_TEST_CASES.md#fg08-19) · [FG08-19 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-19-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A26:I26) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG09-BUG-01 · Save Word returned 500 on PostgreSQL 18

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg09-bug-01"></a>

**Group** FG09 · **Severity** High · **Simulated log date** 2026-11-29 · **Reporter in tracker** Sử Trường Giang

**Reproduction.**

1. In a QA environment using PostgreSQL 18, open an eligible practice lesson.
2. Select invoice, add a note, save and inspect the response and notebook.

**Expected.** The response is HTTP 201 and the word, context and note appear for the signed-in learner.

**Observed before repair.** Save returned HTTP 500 because PostgreSQL could not infer a parameter type.

**Repair.** Specify the parameter types in the save query. [PR #25](https://github.com/shelterin2006/IntroSE-LittleBird/pull/25) · Merged

**Retest · Local Pass.** Local PostgreSQL save, read and ownership checks passed. PA5 cites PR #25 for the fix and the tracker retains its historical QA reference.

[FG09-01](PA5_TEST_CASES.md#fg09-01) · [FG09-01 result](PA5_TEST_EXECUTION_RESULTS.md#fg09-01-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A27:I27)

## FG09-BUG-02 · Reload cleared the vocabulary filter and selected word

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg09-bug-02"></a>

**Group** FG09 · **Severity** Medium · **Simulated log date** 2026-12-01 · **Reporter in tracker** Lê Trần Nguyên Ngọc

**Reproduction.**

1. Open Vocabulary Notebook, search for invoice and open the result.
2. Reload the page and compare the filter and selected item.

**Expected.** The search and selected entry are restored.

**Observed before repair.** Reload cleared the filter and the selected entry.

**Repair.** Restore notebook search and selection from the persisted route state. [PR #25](https://github.com/shelterin2006/IntroSE-LittleBird/pull/25) · Merged

**Retest · Local Pass.** The local Vitest regression passed for both the restored filter and the selected item.

[FG09-06](PA5_TEST_CASES.md#fg09-06) · [FG09-06 result](PA5_TEST_EXECUTION_RESULTS.md#fg09-06-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A28:I28)

## FG09-BUG-03 · The vocabulary detail pane had no Delete action

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg09-bug-03"></a>

**Group** FG09 · **Severity** Medium · **Simulated log date** 2026-12-01 · **Reporter in tracker** Lê Trần Nguyên Ngọc

**Reproduction.**

1. Open an existing word in Vocabulary Notebook.
2. Inspect the detail actions and attempt to remove the entry.

**Expected.** The detail pane supports confirmed deletion and the entry disappears.

**Observed before repair.** The detail pane offered only a close action.

**Repair.** Add a detail-pane Delete action using the existing item deletion flow. [PR #25](https://github.com/shelterin2006/IntroSE-LittleBird/pull/25) · Merged

**Retest · Local Pass.** Local component tests passed for deletion from list and detail. The integration test returned 204 on delete and 404 on a subsequent read.

[FG09-07](PA5_TEST_CASES.md#fg09-07) · [FG09-07 result](PA5_TEST_EXECUTION_RESULTS.md#fg09-07-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A29:I29)

## FG09-BUG-04 · Reloading after vocabulary review replaced the session summary

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg09-bug-04"></a>

**Group** FG09 · **Severity** Medium · **Simulated log date** 2026-12-18 · **Reporter in tracker** Lê Trần Nguyên Ngọc

**Reproduction.**

1. Finish the due vocabulary cards and record the review totals.
2. Reload immediately and compare the displayed totals.
3. Leave the review and return to confirm normal empty-state behavior.

**Expected.** Immediate reload restores the summary. Leaving the review clears the temporary summary.

**Observed before repair.** Reload replaced the summary with All caught up.

**Repair.** Persist the temporary review summary for reload and clear it when leaving the review or starting a new due session. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team Archive records passing vocabulary component and suite checks on 19 December for the repair branch.

[TC-VOC-15](PA5_TEST_CASES.md#fg09-12-archive) · [TC-VOC-15 result](PA5_TEST_EXECUTION_RESULTS.md#fg09-12-archive-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A30:I30) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG10-BUG-01 · The standard Birdie chat responded while a timed Mock was active

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg10-bug-01"></a>

**Group** FG10 · **Severity** High · **Simulated log date** 2026-12-17 · **Reporter in tracker** Lê Trần Nguyên Ngọc

**Reproduction.**

1. Start a timed Mock using the QA fixture.
2. Check normal Birdie availability and chat while the attempt is active.
3. Submit the Mock and repeat the checks.

**Expected.** The active mock blocks both Birdie routes without a provider call. The normal chat becomes available after submission.

**Observed before repair.** Normal chat still returned a response while the Mock was active.

**Repair.** Apply the active-assessment policy before both standard Birdie routes, and clear the restriction after submission. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team Archive records Go checks with 403 during the attempt, zero provider calls and 200 after submission. The staging merge CI passed Go and PostgreSQL integration and deployed the consolidated image. A feature-level staging retest is unverified.

[TC-MCK-09](PA5_TEST_CASES.md#fg10-04-archive) · [TC-MCK-09 result](PA5_TEST_EXECUTION_RESULTS.md#fg10-04-archive-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A31:I31) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG10-BUG-02 · Submitted Mock review returned 503 when no explainer was connected

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg10-bug-02"></a>

**Group** FG10 · **Severity** Medium · **Simulated log date** 2026-12-15 · **Reporter in tracker** Nguyễn Diệp Thân

**Reproduction.**

1. Submit the QA Mock and open its result.
2. Ask Birdie to explain an item with the provider enabled and repeat with Birdie disabled.

**Expected.** A configured explainer returns 200. The disabled path returns 503 and preserves static review.

**Observed before repair.** The composed review route returned 503 when the explainer dependency was missing.

**Repair.** Connect the Mock attempt handler to the Birdie explainer and allow its configured timeout. [PR #90](https://github.com/shelterin2006/IntroSE-LittleBird/pull/90) · Merged, CI passed

**Retest evidence.** The team Archive records a passing Go check on 19 December for the 200 and 503 paths. The active FG08-23 row retains its recorded combined review result. The staging merge CI passed Go and PostgreSQL integration and deployed the consolidated image. A feature-level staging retest is unverified.

[FG08-23](PA5_TEST_CASES.md#fg08-23) · [FG08-23 result](PA5_TEST_EXECUTION_RESULTS.md#fg08-23-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A32:I32) · [Team archive retest](PA5_TEST_EXECUTION_RESULTS.md#fg10-05-archive-result) · [Staging merge CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229)

## FG10-BUG-03 · Navigating within one Listening group restarted audio

Performed by: Team 2 (QA and source records) | Reviewed by: Pending team sign-off | Edited by: Codex

<a id="fg10-bug-03"></a>

**Group** FG10 · **Severity** Medium · **Simulated log date** 2026-12-17 · **Reporter in tracker** Lê Trần Nguyên Ngọc

**Reproduction.**

1. Start a mock with several questions sharing one Listening clip.
2. Play the clip at the first question and move within the group.

**Expected.** The shared player stays mounted and playback state continues across questions in the group.

**Observed before repair.** The player was recreated when the learner changed questions.

**Repair.** Keep a single mounted player per Listening group. The grouped-audio correction is commit 44928d1. [PR #46](https://github.com/shelterin2006/IntroSE-LittleBird/pull/46) · Merged

**Retest · Local Pass.** The local grouped-audio component regression passed on eecd84f. A staging retest with real media is still pending. The 19 December Team 2 archive also records a passing grouped-audio suite.

[TC-MCK-03](PA5_TEST_CASES.md#fg10-06-archive) · [TC-MCK-03 result](PA5_TEST_EXECUTION_RESULTS.md#fg10-06-archive-result) · [Bug report row](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449&range=A33:I33)
