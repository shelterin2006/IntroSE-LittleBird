# PA5 test documentation progress

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

**17 December 2026.** Four of four working drafts exist: test plan, test cases, execution results, and bug reports. The suite covers 123 cases, including 88 across five priority use cases with at least 10 cases each. The team still needs to review the cases derived from Spec Kit, record the remaining results and defect links, and prepare the final English Markdown and PDF submission.

## Test execution

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

| FG | Cases | Pass | Fail | Partial | Blocked | Not run |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| FG01 | 2 | 1 | 0 | 1 | 0 | 0 |
| FG02 | 19 | 14 | 5 | 0 | 0 | 0 |
| FG03 | 3 | 0 | 0 | 3 | 0 | 0 |
| FG04 | 16 | 5 | 0 | 10 | 0 | 1 |
| FG05 | 2 | 0 | 0 | 2 | 0 | 0 |
| FG06 | 21 | 16 | 2 | 2 | 0 | 1 |
| FG07 | 22 | 0 | 0 | 0 | 22 | 0 |
| FG08 | 25 | 2 | 1 | 20 | 0 | 2 |
| FG09 | 11 | 11 | 0 | 0 | 0 | 0 |
| FG10 | 2 | 2 | 0 | 0 | 0 | 0 |
| **Total** | **123** | **51** | **8** | **38** | **22** | **4** |

**48.0% have a conclusive result** (59/123 pass or fail). **41.5% have passed** (51/123). **64 cases** still need a conclusive result. This snapshot combines earlier and local runs with staging evidence. The team needs to verify the deployed build before acceptance.

## Remaining checks

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

- **FG08 Birdie AI.** 3/25 conclusive (12%), 2/25 passed (8%). On staging with a QA learner and the live model, rerun the failed chat smoke test, then run BIR-01 (word meaning in context) and BIR-04 (listening strategy). Complete the 20 partial cases, including answer and source accuracy for Parts 1–7, post-submission review, and fallback behavior. [FG04/FG08 QA report](https://github.com/shelterin2006/IntroSE-LittleBird/pull/55) · [Birdie fix](https://github.com/shelterin2006/IntroSE-LittleBird/pull/65)
- **FG07 Quest.** All 22 cases are blocked pending a QA build with Quest enabled and the corresponding test data. [Quest staging checklist](fg07-quest-ui-staging.md)
- **FG02, FG04 and FG06.** Retest the seven admin and map failures. Finish the missing media and navigation checks, including LES01-09 (sentence insertion) and MAP02-21 (Teaching & Tips by district). [FG02/FG06 evidence](fg02-fg06-test-report-task85.md) · [FG04 evidence](https://github.com/shelterin2006/IntroSE-LittleBird/pull/55)
- **FG01, FG03 and FG05.** Complete browser checks for roles, onboarding/tutorial, and saved progress. Each result needs the case ID, date, deployed build, and observed outcome. Link failures to defects. [FG03 evidence](https://github.com/shelterin2006/IntroSE-LittleBird/pull/49)
