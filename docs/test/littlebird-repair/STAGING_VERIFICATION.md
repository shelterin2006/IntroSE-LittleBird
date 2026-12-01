# Little Bird repair staging verification

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

## T003 local configuration evidence — 2026-12-01

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

The API now validates the approved staging application origin, audio/media origin and R2 bucket before opening a database connection. Errors identify only the field, and the existing development/legacy configuration path remains available. `go test -count=1 ./server/shared/media` passed; `go test -run '^$' ./server/cmd/api` compiled the API package without executing its SQL-backed test; `go vet ./server/shared/media ./server/cmd/api` passed. `DATABASE_URL` and `TEST_DATABASE_URL` were unset. These are local results for TC-INT-ISOLATE-001 and TC-INT-CORS-001. Actual operator configuration and browser CORS remain NOT_RUN pending authorized staging verification.

## T004 fixture and cleanup contract — local evidence

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

`NewRepairFixture("isolated", runID)` generates in-memory, deterministic QA identities and the existing ten-group/22-item structural lesson fixture. Its source numbers 1–22 and difficulty 5 are synthetic test values, not verified question-bank provenance or permission to publish a NEXUS default. Shared-target scopes and unsafe run tokens are rejected. No account, database row or R2 object was created.

For any separately authorized staging fixture operation, record the operator, approved target, exact run ID, account IDs, question and group IDs, object keys, before/after IDs, and fixture ownership. Check current and historical draft, publication and attempt references for each exact object key. `CleanupDecision` proposes removal only for a run-owned key after ownership and complete reference checks show it is unused; otherwise retain it. An eligible proposal still requires explicit reviewed cleanup authorization. Preserve referenced media and historical attempts. Actual staging identity, catalog, fixture writes and cleanup remain NOT_RUN.

Local check: `go test ./server/modules/lessons/testsupport` passed with `DATABASE_URL` and `TEST_DATABASE_URL` unset and a workspace-local `GOCACHE`. The default Go cache initially returned access denied; no SQL test ran. This covers local fixture behavior for TC-INT-ISOLATE-001, TC-INT-R2CLEAN-001 and TC-FG03-POOL-001, not staging acceptance.

## Authorization and isolation

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Initial status is **NOT_RUN**. Record the approved operator, window, expected SHA, fixture prefix, test IDs and evidence location before execution. Verify read-only catalog and selection access to `littlebird_staging` before inspection. Separate authorization is required for each write or rollback rehearsal. Use `littlebird-staging` R2 media only and never test production. Follow the [staging quickstart](../../../src/specs/006-littlebird-toeic-repair/quickstart.md).

## Evidence gates

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

| Gate | What to record | Initial status |
| --- | --- | --- |
| Schema and migration inventory | Read-only schema comparison, candidate embedded versions, applied ledger and confirmation of no pending startup DDL | NOT_RUN |
| GitHub CI | Required conclusions, skipped checks, run URLs and exact approved SHA | NOT_RUN |
| GHCR publication | Registry digest and OCI revision for the approved SHA | NOT_RUN |
| Coolify webhook | Invocation receipt and response state | NOT_RUN |
| Running deployment | Actual digest, Git SHA, deployment ID, health routes, redacted error summary and authenticated database-backed response | NOT_RUN |
| Real-server E2E | Case IDs, actual results, browser, timestamp, digest, evidence paths and defect links | NOT_RUN |
| Isolation and cleanup | Fixture ownership, scoped DML receipts, exact test object keys and retained reference checks | NOT_RUN |

Webhook acceptance is separate from a healthy matching deployment and an E2E PASS.

## Real-server journeys

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

- Accounts: isolated admin create and learner disable with session invalidation. Record credential handling without storing passwords.
- Publishing and world: isolated valid teaching and question fixtures, location discovery and teaching with no grade or XP. A question fixture used for the staged practice flow must use a separate approved slot or preserved test fixture.
- NEXUS and practice: record all ten default slots and actual item grading count before any authorized revision. Exercise Parts 1–7 using approved isolated assets, including grouped answers, shared audio, interruption, same-tab reload and image zoom. Demonstrate placement readback and guarded access to pre-attempt and submitted review resources.
- Media and recovery: verify R2 MIME, actual bytes, CORS and cache behavior. Rehearse rollback only in an approved window or equivalent authorized staging instance. Record the dedicated case outcome in the [execution ledger](TEST_EXECUTION_RESULTS.md) and state which fixture versions the evidence covers.

## Cleanup and retention record

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Use before/after IDs and fingerprints for approved DML. Roll back uncommitted work as a transaction. Compensate committed writes from the reviewed receipt and retain any referenced version. For objects, remove only reviewed exact run-owned keys proven unreferenced and confirm retained media still works. Never delete an entire prefix or act against shared learner or production data. Disable fixture accounts or revoke sessions where safe deletion is restricted. Capture status for each retained row or key.

| Run ID | Fixture IDs or exact object keys | Ownership / reference evidence | Approved action | Actual result and evidence |
| --- | --- | --- | --- | --- |
| — | — | — | — | NOT_RUN |

## Revised scope

Require approved real evidence for the five in-scope journeys. Local SQL receipts establish disposable test isolation. Missing approved source inventory leaves NEXUS coverage unknown and blocks data apply. Vocabulary saving has no Repair gate.
