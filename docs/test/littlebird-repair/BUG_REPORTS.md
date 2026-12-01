# Little Bird repair bug reports

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

## Defect register

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

No defects are recorded at generation. Add a row only when evidence or a blocking requirement discrepancy exists. Do not record credentials or learner data.

| Bug ID | TC-ID and run ID | Requirement / AC | Severity | Summary | Status | Evidence | Retest |
| --- | --- | --- | --- | --- | --- | --- | --- |
| LB-REPAIR-006-01 | TC-INT-DISCLOSE-001 / T006-local-20261201 | FR-009, FR-014 / AC-09 | High | Active-attempt JSON serialized protected resource access references and descriptions. | Locally fixed; independent review pending | `src/server/modules/lessons/attempts/http.go` and companion serialized response test | Local `go test ./server/modules/lessons/attempts` PASS; hosted/staging NOT_RUN |

## Defect report fields

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Use a stable bug ID and link the tracking ticket where available. Include the case and run IDs, status, severity, timestamp, build SHA, environment and staging digest if applicable, sanitized prerequisites and reproduction steps, expected vs actual results, evidence path and owner. Link a fix revision and independent retest outcome before closing. Include an explicit blocker when safe reproduction requires unavailable access or fixtures.

## Spec revision findings

GAP-001, GAP-006, GAP-009 and GAP-011 have concrete code paths described in the Spec 006 revision report. Their regression cases remain open. LB-REPAIR-006-01 and its original retest evidence retain their existing record.
