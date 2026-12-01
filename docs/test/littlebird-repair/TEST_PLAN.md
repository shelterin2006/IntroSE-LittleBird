# Little Bird repair test plan

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

## Scope and coverage

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

The catalog defines 60 cases across five use cases, 12 each. It covers successful, denied, boundary, concurrent and recovery outcomes. Use [test cases](TEST_CASES.md), [traceability](TRACEABILITY_MATRIX.md), [staging verification](STAGING_VERIFICATION.md), [execution records](TEST_EXECUTION_RESULTS.md) and [defect records](BUG_REPORTS.md).

| UC-ID | Focus | Cases |
| --- | --- | ---: |
| UC-FG01 | Admin account lifecycle | 12 |
| UC-FG02 | Lesson publishing, teaching and world placement | 12 |
| UC-FG03 | NEXUS selection, version and placement | 12 |
| UC-FG04 | TOEIC delivery, answers and media | 12 |
| UC-INT | Integration, staging security, history and recovery | 12 |

## Entry and review gates

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

- Use the [spec](../../../src/specs/006-littlebird-toeic-repair/spec.md), [plan](../../../src/specs/006-littlebird-toeic-repair/plan.md), [HTTP contract](../../../src/specs/006-littlebird-toeic-repair/contracts/http.md) and [provisioning contract](../../../src/specs/006-littlebird-toeic-repair/contracts/provisioning.md) as test oracles. Record a contract discrepancy as a defect or blocking decision and retain the case ID.
- Require a companion Go unit test for every changed backend business rule and a companion TypeScript unit test for every changed frontend business rule. If a rule is implemented on both sides, map both tests. Review each changed rule against the exact test file, TC-ID, assertion and execution record. Integration and E2E supplement unit evidence. CI tests that skip a database case require separate SQL integration evidence.
- Use disposable local PostgreSQL instances for tests that write, inject failures, or exercise concurrency. CI automation uses synthetic fixtures and controlled ports. Browser layout, audio and CORS acceptance require actual browser evidence. Run real staging only after authorization, environment and immutable image checks.
- Close acceptance only when each mandatory case and companion rule has recorded evidence, applicable defects are resolved or explicitly triaged, and required CI, runtime and real staging E2E gates are independently satisfied.

## Test control and evidence

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Use a unique run ID, exact expected SHA, isolated QA learner/admin identities and versioned fixture inventory. Capture timestamps with timezone, result, build and evidence for each run. Redact account identifiers, answer keys, credentials and signed resource queries. Keep IDs and statuses sufficient for reproduction. Store raw private evidence only in the approved access-controlled location. No destructive operations on shared learner accounts or any production database or R2 bucket.

```mermaid
flowchart LR
  A[Requirements and acceptance criteria] --> B[Persistent test catalog]
  B --> C[Companion Go and TypeScript tests]
  B --> D[Authorized staging E2E]
  C --> E[Execution ledger]
  D --> E
  E --> F[Defects and retests]
```

## Revised acceptance scope

FG01, FG02, FG03, FG04 and FG06 own Repair acceptance. Map unit, component, API, SQL, concurrency, browser, historical and staging runs separately. TC-FG02-VOCAB-001 is retired from mandatory acceptance.
