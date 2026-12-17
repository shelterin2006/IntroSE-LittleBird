# PA5 test documentation progress

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

**17 December 2026.** Four working drafts cover the test plan, test cases, execution results, and bug reports. The suite has 123 cases, including 88 across five priority use cases. The latest staging run reviewed 38 partial cases and found 11 passes and two failures. Fifteen stayed partial and ten lacked a prerequisite. [Staging deployment](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50032917635)

## Test execution

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

| FG | Cases | Pass | Fail | Partial | Blocked | Not run |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| FG01 | 2 | 1 | 0 | 1 | 0 | 0 |
| FG02 | 19 | 14 | 5 | 0 | 0 | 0 |
| FG03 | 3 | 0 | 1 | 2 | 0 | 0 |
| FG04 | 16 | 11 | 0 | 4 | 0 | 1 |
| FG05 | 2 | 1 | 0 | 1 | 0 | 0 |
| FG06 | 21 | 17 | 2 | 1 | 0 | 1 |
| FG07 | 22 | 0 | 0 | 0 | 22 | 0 |
| FG08 | 25 | 5 | 2 | 16 | 0 | 2 |
| FG09 | 11 | 11 | 0 | 0 | 0 | 0 |
| FG10 | 2 | 2 | 0 | 0 | 0 | 0 |
| **Total** | **123** | **62** | **10** | **25** | **22** | **4** |

**58.5% conclusive** (72/123), including **50.4% passed** (62/123). 51 cases still lack a conclusive result. The 25 partial cases include ten that had prior evidence and were blocked in this staging run.

## Findings and remaining checks

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

- **DIAG-02.** Reload moved NEXUS from question 2 back to 1 and kept the saved answer. Diagnosis lacked Resume after leaving the attempt. [FG03 QA](https://github.com/shelterin2006/IntroSE-LittleBird/pull/49)
- **FG08 Birdie AI.** 7/25 conclusive (28%), 5/25 passed (20%). BIR-06 ignored the saved study goal and eligible Part 2 practice. Three review samples lacked matched sources. BIR-01 and BIR-04 still need a first run. [QA and review fix](https://github.com/shelterin2006/IntroSE-LittleBird/pull/65)
- **Staging acceptance.** Retest the fixes in #62, #63 and #65 after deployment. Remaining cases need QA roles, a published Mock, approved Birdie sources, or controlled failure fixtures. All 22 Quest cases still need a build with Quest enabled and test data. [Quest checklist](fg07-quest-ui-staging.md)
