# FG04 Research and Decision Proposals
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Sources and Findings
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Repository research used the required version baseline, Constitution, frontend ADR and shared Foundation design. It identified missing persisted diagnostic placement and explicit concurrency semantics. These designs fill those gaps provisionally; no database locking behavior or app compatibility has been measured.

## Decisions Proposed for Review
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Decision | Rationale | Alternative considered |
| --- | --- | --- |
| One pure grader for lessons and diagnostics | Deterministic testable correctness | Grading in client or duplicate module engines: rejected |
| Authoritative saved selections, not submit payload | Prevent injected scores and mismatched state | Client-submitted grade: rejected |
| Attempt-row locking for save/submit | Serialize writes and finalization | Check status then write without lock: racy |
| Persist feedback/aggregates and diagnostic extension atomically | Stable reads/retries under changed rules | Recompute or second transaction: incomplete historical result |
| Lock target content while checking publication and creating item membership | Resolve archive/start race | Check availability before transaction: partial/inconsistent start |
| Native browser audio and DOM question UI | Accessible text and no world-engine dependency | Canvas question text: conflicts with accessibility goals |

Consistent lock order proposal: target lesson/diagnostic then referenced lessons in sorted-ID order for start/archive interactions; attempt row then answer rows for save/submit. Review SQL/isolation with approved database tooling before implementation.

## Implementation Blockers
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Assigned Jira, approved shared schema/API, PostgreSQL/driver/migrations, frontend/test dependency versions, auth guard and content-reader contracts. Performance budgets require agreed environments/percentiles and actual measurements.
