# FG03 Research and Decision Proposals
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Sources and Findings
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Reviewed root baseline, Constitution, shared Foundation design, frontend ADR, and requested diagnostic scope. Canonical FG03 includes onboarding/diagnostic; the Project Plan treats diagnostic as post-MVP. This requested Foundation design includes a sample diagnostic without claiming to amend the overall MVP schedule.

## Decisions Proposed for Review
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Decision | Rationale | Alternative considered |
| --- | --- | --- |
| Reuse FG04 attempts and pure grader | Identical correctness behavior and one persistence owner | Separate diagnostic grader/tables: duplicate logic |
| Persist diagnostic placement and rule version in final submission transaction | Historical results and retry consistency | Recalculate from current thresholds: changes past results |
| Freeze published diagnostic membership/version | Stable item sets and skill coverage | Mutable published question membership: inconsistent attempts |
| Explicit singleton current-diagnostic pointer | Deterministic selection, clear unavailable state | Pick latest timestamp: ambiguous policy |
| Fixed v1 ratio thresholds with internal-guidance label | Transparent testable sample behavior | Claim official score calibration: unsupported |
| Deterministic dev/test seeds, fail closed on environment | Reproducible review without production demo data | Startup seeding everywhere: unsafe |

Thresholds, avatar allowlist, exam-date semantics, sample licensing/audio, and included diagnostic schedule require human review. The draft accepts a valid calendar exam date without requiring future-only dates; a stricter rule needs explicit agreement. No official educational validation was performed.

## Implementation Blockers
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Assigned Jira, scoring/content approval, baseline dependency decisions, transactional FG04 result-extension review, FG01 profile initializer contract, and seed-environment/password configuration. The diagnostic table/storage additions must be approved with the shared schema before migrations.
