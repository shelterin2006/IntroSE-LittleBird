# PA5 test documentation progress

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

**17 December 2026.** FG08 staging retest covered seven cases with one QA learner. BIR-01 passed, BIR-07 failed, and BIR-04 remained partial. On `ad45930`, 11 targeted frontend tests and 60 top-level Birdie Go tests passed locally.

## Test execution

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

| FG | Cases | Pass | Fail | Partial | Blocked | Not run |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| FG01 | 2 | 1 | 0 | 1 | 0 | 0 |
| FG02 | 19 | 15 | 4 | 0 | 0 | 0 |
| FG03 | 3 | 0 | 1 | 2 | 0 | 0 |
| FG04 | 16 | 12 | 0 | 3 | 0 | 1 |
| FG05 | 2 | 1 | 0 | 1 | 0 | 0 |
| FG06 | 21 | 18 | 1 | 1 | 0 | 1 |
| FG07 | 22 | 0 | 0 | 0 | 22 | 0 |
| FG08 | 25 | 7 | 2 | 16 | 0 | 0 |
| FG09 | 11 | 11 | 0 | 0 | 0 | 0 |
| FG10 | 2 | 2 | 0 | 0 | 0 | 0 |
| **Total** | **123** | **67** | **8** | **24** | **22** | **2** |

**61.0% conclusive** (75/123), including **54.5% passed** (67/123). 48 cases lack a conclusive result.

## Findings and remaining checks

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

- **Passed on staging.** Learner denial for #62, Net Café ETS practice, Part 7 source order, and Birdie chat smoke (HTTP 200). [Admin fix](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62)
- **Reproduced.** DIAG-02 loses quiz position. Birdie still has BIR-06 (learner profile) and BIR-07 (wrong context on follow-up). FG08 has 9/25 conclusive and 7/25 passed. [FG03 QA](https://github.com/shelterin2006/IntroSE-LittleBird/pull/49) · [Birdie candidate](https://github.com/shelterin2006/IntroSE-LittleBird/pull/65)
- **Pending.** Verify BIR-04 after quota recovers, Mock review with a completed test and approved sources, four admin cases, ETS order after #63, and Quest with QA fixtures. [Map candidate](https://github.com/shelterin2006/IntroSE-LittleBird/pull/63) · [Quest checklist](fg07-quest-ui-staging.md)
