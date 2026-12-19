# PA5 Test Plan

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

Little Bird TOEIC Journey · PA5 QA package

[Test Cases](PA5_TEST_CASES.md) · [Test Execution Results](PA5_TEST_EXECUTION_RESULTS.md) · [Bug Reports](PA5_BUG_REPORTS.md)

The objective is to verify Little Bird's administrator and learner workflows, including the full path from published learning content to learner results. The acceptance suite covers 120 cases across 10 feature groups and traces historical failures to repaired behavior.

## Scope and use-case coverage

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

<a id="scope"></a>

The feature groups below account for the 120 active cases. The separate coverage table identifies the exact cases counted for each of the five selected use cases. [Use Case Document](../../requirements/Use_Case_Document.md) · [Test cases workbook](https://docs.google.com/spreadsheets/d/1fAmbMZHcI1mPD6GXaJMuckbbqRCctqAY/edit?gid=1733992297#gid=1733992297)

| Group and feature | Use cases | Coverage | Active cases |
| --- | --- | --- | --- |
| <a id="fg01-plan"></a>**FG01** Authentication and authorization | UC-ACC-02 / UC-ACC-03 / UC-ADM-01 | Sign-in, sign-out, session expiry and role boundaries. | [2](PA5_TEST_CASES.md#fg01) |
| <a id="fg02-plan"></a>**FG02** Learning-content administration | UC-ADM-02 | Lesson editing, publishing, archiving, placement, Teaching, media and validation. | [19](PA5_TEST_CASES.md#fg02) · Core |
| <a id="fg03-plan"></a>**FG03** Study profile and placement | UC-ONB-01 / UC-PLC-01 | Profile persistence, NEXUS navigation and study guidance. | [3](PA5_TEST_CASES.md#fg03) |
| <a id="fg04-plan"></a>**FG04** Listening and Reading practice | UC-LES-01 / UC-LES-02 / UC-LES-03 | Parts 1–7, media, attempt lifecycle, scoring and review. | [16](PA5_TEST_CASES.md#fg04) · Core |
| <a id="fg05-plan"></a>**FG05** Progress and EXP | UC-PRG-01 | EXP calculation and per-learner progress. | [2](PA5_TEST_CASES.md#fg05) |
| <a id="fg06-plan"></a>**FG06** Map and learning-area progression | UC-MAP-02 / UC-MAP-01 | Map controls, doors, ETS assignment, district progression and Tower floors. | [21](PA5_TEST_CASES.md#fg06) · Core |
| <a id="fg07-plan"></a>**FG07** Quests and checkpoints | UC-QST-01 / UC-ADM-02 | Quest drafting and publishing, learner selection, checkpoints, replay and badge persistence. | [18](PA5_TEST_CASES.md#fg07) · Core |
| <a id="fg08-plan"></a>**FG08** Birdie AI study help | UC-AI-01 | TOEIC accuracy, context, citations, privacy boundaries, quotas and provider failure. | [25](PA5_TEST_CASES.md#fg08) · Core |
| <a id="fg09-plan"></a>**FG09** Vocabulary Notebook and review | UC-VOC-01 / UC-VOC-02 | Word saving, searching, deletion and scheduled reviews. | [11](PA5_TEST_CASES.md#fg09) |
| <a id="fg10-plan"></a>**FG10** Timed mock exams | UC-MCK-01 / UC-MCK-02 | Level 10 entry, timed attempts, scoring and restricted review. | [3](PA5_TEST_CASES.md#fg10) |

## Selected use-case coverage

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

| Selected use case | Count | Active case IDs |
| --- | --- | --- |
| **UC-ADM-02** Manage Learning Content | 18 | [FG02-01–12 and FG02-14–19](PA5_TEST_CASES.md#fg02) |
| **UC-LES-01** Complete Lesson | 12 | [FG04-02–13](PA5_TEST_CASES.md#fg04) |
| **UC-MAP-02** Select Learning Location | 12 | [FG06-02–08, FG06-12, FG06-17–18, FG06-20–21](PA5_TEST_CASES.md#fg06) |
| **UC-QST-01** Complete Quest or Zone Trial | 11 | [FG07-01–11](PA5_TEST_CASES.md#fg07) |
| **UC-AI-01** Ask Birdie AI for Explanations and Study Help | 24 | [FG08-01–19 and FG08-21–25](PA5_TEST_CASES.md#fg08) |

These case IDs are a subset of the existing workbook. The selected coverage keeps learner quest cases separate from Quest admin cases and counts location selection separately from general map exploration.

## Environment, methods and tools

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

- Start browser checks at [Little Bird staging](https://staging-littlebird.shel.id.vn). Use the QA roles and fixture assignments in the [Test cases workbook](https://docs.google.com/spreadsheets/d/1fAmbMZHcI1mPD6GXaJMuckbbqRCctqAY/edit?gid=1733992297#gid=1733992297). Keep admin and learner sessions in separate browser profiles when a case requires both.
- Use local React/Vite and the Go API with an isolated PostgreSQL fixture for controlled inputs, persistence checks, role comparisons, migrations and failures. Vitest and Go tests supply component or integration evidence where cited.
- Use browser developer tools or the authenticated QA test client to inspect response codes, attempt IDs, payloads and request counts. Use the viewports and input devices specified by each case.
- For Birdie, compare actual answers with the expected answer, grammar rule, cited source or refusal in the case. Record provider calls, quota behavior and context handling according to the fixture. Label evidence from a live provider separately when its staging URL is unspecified.
- Keep the approved case IDs stable when refining Spec Kit scenarios. Compare the expected result with the current use case, make fixture and verification steps explicit, and retain the original tracker row as evidence.

## Repository and PR evidence

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

The repository review used [staging 6d31c5f2](https://github.com/shelterin2006/IntroSE-LittleBird/commit/6d31c5f292026598f9625ae384006b7697cedf59) · [main 1a62129e](https://github.com/shelterin2006/IntroSE-LittleBird/commit/1a62129ebccac292674bd98c0ca27a3d77178246). PR #85 is the merged Quest baseline for staging. The CI or manual result for a candidate branch is reported against that branch. [PR #85](https://github.com/shelterin2006/IntroSE-LittleBird/pull/85)

PR #90 consolidated #49, #55, #84, #86, #87, #88 and #89 and merged as e401773f. The staging build from that merge passed Go/PostgreSQL and client verification, and SSH confirmed e401773f serving staging. The newer staging tip 6d31c5f2 failed the Markdown lint job and skipped deployment. [Staging deployment run](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50493758229) · [Staging tip CI](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50494365112) · [DevOps verification](../../management/DevOps_Deployment.md#observed-deployment-on-19-december-2026)

## Schedule and responsibilities

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

| Recorded period | Work |
| --- | --- |
| 2–16 December 2026 | Initial vocabulary, authentication, administration, practice and map checks as recorded in the Test cases workbook. |
| 17–18 December 2026 | Recorded integration, staging, regression and learner-journey checks. Later confirmation details remain in individual results and in the tracker. |
| PA5 compilation | Reconcile the test matrices and tracker, link the fixed defects to their verified PRs, and retain source citations for each result. |

The QA contributors named in the case records are Huỳnh Thanh Phúc, Lê Trần Nguyên Ngọc, Nguyễn Diệp Thân, Sử Trường Giang and Tạ Đức Dũng. Result rows carry the recorded tester where available. The workbook attributes execution to QA testers. Repair authors supply the PR evidence, and the document headers identify the reviewer.

## Entry and exit criteria

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

**Entry.** The feature scope and expected outcomes are available. Staging is reachable with the required QA roles, and the local build, database and fixtures are ready for the checks that use them.

**Exit.** Every active case has an ID, actual result, recorded date and status. Failed results link to a defect. For a repaired defect, record the original failure, merged PR and retest environment. The team workbook records 120 Pass, 0 Fail and 0 Blocked. The results identify unresolved defect-specific checks separately. An unresolved tracker item remains visible with its own status.

## Traceability and reporting

Performed by: Team 2 (QA and source records) | Reviewed by: THANForeigner (GitHub) | Edited by: Codex

Use the use-case mapping above to open a test group. Each case links to its result and source row. Each defect links back to the case, its result and the live tracker row, with a repair PR when documented. [Execution summary](PA5_TEST_EXECUTION_RESULTS.md#group-summary) · [Defect scope](PA5_BUG_REPORTS.md#report-scope)

The report covers all 32 rows in the current Team 2 defect ledger. Thirty have an identified merged repair. Eighteen have earlier recorded passing retests (four staging and fourteen local). The twelve additional PR #90 repairs have branch or CI evidence. Two records still lack an identified repair. [Test report summary](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1638662535#gid=1638662535) · [Complete Bug report tracker](https://docs.google.com/spreadsheets/d/1q8JKtaaoGBLA896gblstUb95_I919M0H/edit?gid=1698204449#gid=1698204449)
