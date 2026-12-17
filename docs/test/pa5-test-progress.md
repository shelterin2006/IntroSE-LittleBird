# PA5 test documentation progress

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

**17 December 2026.** The latest run revisited 35 failed or partial cases. On staging commit `a0b770f`, local verification passed 408 frontend tests, 432 top-level Go tests, and the client build. Authenticated staging acceptance is pending for this run. [Staging deployment](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50059025834)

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

**58.5% conclusive** (72/123), including **50.4% passed** (62/123). 51 cases lack a conclusive result. The earlier staging run had 11 passes and two failures among 38 cases.

## Findings and remaining checks

Performed by: Codex (summary of team QA evidence) | Reviewed by: Pending team review | Edited by: Codex

- **FG02/FG06.** #62 and #59 reached staging. Local tests covered admin permissions and authoring. Candidate #63 passed 20 map tests. [Admin fix](https://github.com/shelterin2006/IntroSE-LittleBird/pull/62) · [Map candidate](https://github.com/shelterin2006/IntroSE-LittleBird/pull/63)
- **FG03/FG08.** Follow up on NEXUS resume and personalized Birdie practice. Birdie has 7/25 conclusive and 5/25 passed. Candidate #65 passed 84 Go tests with simulated providers. [FG03 QA](https://github.com/shelterin2006/IntroSE-LittleBird/pull/49) · [Birdie candidate](https://github.com/shelterin2006/IntroSE-LittleBird/pull/65)
- **Staging prerequisites.** The remaining checks need QA roles, an approved Mock, learner and media fixtures, or controlled model failures. Quest needs a build with Quest enabled and test data. [Quest checklist](fg07-quest-ui-staging.md)
