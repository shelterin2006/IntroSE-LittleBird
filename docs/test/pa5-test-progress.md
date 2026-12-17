# PA5 test documentation progress

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

**17 December 2026.** Local verification on `a0b770f` passed 408 frontend tests, 432 top-level Go tests, and the client build. Staging observations cover 19/35 cases with one QA learner (4 passed, 2 failed, 13 partial). Staging deployed `a3ee7ea` during the session. [Initial deployment](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50059025834) · [Latest deployment](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50064204003)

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
| FG08 | 25 | 6 | 1 | 16 | 0 | 2 |
| FG09 | 11 | 11 | 0 | 0 | 0 | 0 |
| FG10 | 2 | 2 | 0 | 0 | 0 | 0 |
| **Total** | **123** | **66** | **7** | **24** | **22** | **4** |

**59.3% conclusive** (73/123), including **53.7% passed** (66/123). 50 cases lack a conclusive result. The earlier staging run had 11 passes and two failures among 38 cases.

## Findings and remaining checks

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

- **Passed on staging.** Learner denial for #62, Net Café ETS practice, Part 7 source order, and Birdie chat smoke (HTTP 200). [Admin fix](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62)
- **Reproduced.** DIAG-02 still loses quiz position on reload and lacks Resume. BIR-06 still fails to use the saved learner profile. Birdie has 7/25 conclusive and 6/25 passed. [FG03 QA](https://github.com/shelterin2006/IntroSE-LittleBird/pull/49) · [Birdie candidate](https://github.com/shelterin2006/IntroSE-LittleBird/pull/65)
- **Pending.** Verify four admin cases, ETS order after #63, Mock review after #65, Birdie sources and context, and Quest with QA fixtures. [Map candidate](https://github.com/shelterin2006/IntroSE-LittleBird/pull/63) · [Quest checklist](fg07-quest-ui-staging.md)
