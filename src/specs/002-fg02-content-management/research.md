# FG02 Research and Decision Proposals
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Sources and Findings
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Repository review: root baseline, Constitution, frontend ADR, shared schema/API proposal. No application manifests or approved OpenAPI were found. Frontend libraries remain proposed; the ADR's frontend/backend paths conflict with the shared client/server proposal and need resolution before scaffolding.

## Decisions Proposed for Review
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Decision | Rationale | Alternative considered |
| --- | --- | --- |
| Keep Go/React/Vite and planned PostgreSQL | Required baseline; no new stack selection | Firebase instead of Go identity/data: not selected |
| Normalize options and answer keys with composite FKs | Prevent cross-question correct-option relationships | Unconstrained JSON options: weaker relational integrity |
| Freeze published lessons/questions/keys | Stable historic grading | In-place edits: invalidate existing attempts |
| New identity/slug plus version for replacements | Small explicit version model | Full revision subsystem: deferred |
| Separate authoring/public serializers | Prevent accidental key leakage | One DTO with client-hidden fields: unsafe |
| Approved HTTPS audio origins or local approved fixture paths only | Restrict malicious/untrusted media URLs | Arbitrary schemes/hosts: rejected |

The server must not proxy/fetch arbitrary media URLs. Exact allowlist configuration, input limits, migration/driver versions, layout, and frontend package pins need an ADR/group decision. New dependencies must not be installed based solely on this proposal.

## Implementation Blockers
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Assigned Jira; content/fixture licensing approval; OpenAPI approval; media policy; shared migration baseline; FG01 guard contract; deployment/migration/backup plan. Archive/start transaction lock order must be reviewed with FG04.
