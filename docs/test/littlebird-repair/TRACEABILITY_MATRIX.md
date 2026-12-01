# Little Bird repair traceability matrix

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

## T006 partial implementation mapping

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

FR-003, FR-005, FR-006 and AC-06/AC-08 map to `content/publication.go` and `publication_test.go` for explicit group membership, FG02 question identity/source metadata, teaching-only payloads, and invalid publication without output. `lessons/persistence/codec.go` maps to `codec_test.go` for the versioned teaching envelope and prior question-only encoding. `lessons/attempts/http.go` maps to `http_test.go` for actual active-attempt JSON filtering under TC-INT-DISCLOSE-001. These are unit/serialization results only; TC-FG02-COMPILER-001, TC-FG02-TEACH-001, TC-FG02-P3P4-001, TC-FG02-PASSAGE-001 and TC-INT-HISTORY-001 remain incomplete as full integration cases. Admin/importer consumption, SQL publication and representative historical mixed evidence remain open.

The earlier T006-A follow-up maps `content/service.go` to `TestAdminPublishCompilesPersistedDraftDefinition` in `integration_test.go`: the actual Admin route compiles a stored draft definition and preserves draft status after invalid publication. The importer command calls the same `CompilePublication` function from `cmd/importexam/main.go`. Both paths have local Go tests; Admin SQL integration passed under a fresh T035 isolated receipt. The revised T006-A through T006-J checkpoint IDs in tasks.md are open and require renewed evidence under the Mixed-positive oracle; this earlier implementation evidence is retained, not converted to a new checkpoint PASS.

The later `TestImporterMixedDraftAndAdminPublishShareStoredCompiler` in `cmd/importexam/main_test.go` exercises importer `writeLesson` followed by Admin `Service.Publish` on the same synthetic Mixed draft. Both call `CompileStoredPublicationCandidate` against FG02 rows; the valid private manifest bytes match and both reject an empty teaching body. A fresh T035 SQL run passed. This closes the prior helper-only parity gap for those real service/write consumers. Ingestion of external `study_guidance.part_tips` into `importedLesson.Teachings` has not been demonstrated by this test, so full external-source importer coverage remains open.

## Revised T006 requirement-to-task-to-test coverage

| Requirement / criterion | Checkpoints and dependent task | Existing cases and revised expectation |
| --- | --- | --- |
| FR-003/005; AC-06 | T006-B/C/E/H, T020 | TC-FG02-MIX-001: Question-only, Teaching-only and valid Mixed pass; empty and invalid Mixed fail for the actual defect. The former Mixed-rejection oracle is superseded. |
| FR-005/006; AC-06/08 | T006-A/D/E/I, T007 | TC-FG02-COMPILER-001, TC-FG02-P3P4-001, TC-FG02-PASSAGE-001: authoritative rows, explicit groups and ordered versioned resources, Admin/importer parity. |
| FR-003/014; AC-07 | T006-C/F/G, T023 | TC-FG02-TEACH-001: teaching rows and phases, Teaching-only reader without grade/XP or invented completion. |
| FR-003/005/014; AC-07/08 | T006-F, T008, T023, T024 | TC-INT-DISCLOSE-001: serialized JSON and direct resource bytes both honor phase, owner, submission and assessment restrictions. |
| FR-003/006/014; AC-06/08 | T006-I, T007, T031 | TC-INT-HISTORY-001: existing Question-only formats and pinned private grading/resource snapshots remain readable. |
| FR-004/006; AC-08 | T007, T020, T031 | TC-FG02-ROLLBACK-001: transaction failure and stale revision preserve draft, prior publication and existing attempts. |
| FR-014/015; delivery gate | T006-J, T001/T002, T031 | TC-INT-SCHEMA-001: local V6 guard and database diffs; staging catalog remains a separate release gate. |

## T005 source metadata implementation mapping

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

T005 implements the V6 source number and source difficulty pair for FR-005/006/007 and AC-06/08. `question_metadata.go` maps to `question_metadata_test.go` for nullable values, 1/200 and 1/6 boundaries and invalid pairs; `cmd/importexam/main.go` maps to `main_test.go` for authentic export ordinals and duplicate denial. `repository.go` and `service.go` are exercised by `TestSourceMetadataRoundTripAndDuplicate` in the isolated PostgreSQL content integration suite. The later NEXUS selector must independently prove [TC-FG03-DIFFICULTY-001](TEST_CASES.md#tc-fg03-difficulty-001) and [TC-FG03-MAX-001](TEST_CASES.md#tc-fg03-max-001); T005 does not establish real bank coverage.

## Case to requirement and acceptance criterion

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

The identifiers come from the [feature spec](../../../src/specs/006-littlebird-toeic-repair/spec.md). “Delivery gate” points to the spec's staging rollout and rollback section, which has separate evidence requirements.

| UC-ID | Case | Requirement IDs | Acceptance criteria or gate | Target / method |
| --- | --- | --- | --- | --- |
| UC-FG01 | [TC-FG01-LIST-001](TEST_CASES.md#tc-fg01-list-001) | FR-001 | AC-13 | Local integration / Go |
| UC-FG01 | [TC-FG01-CREATE-001](TEST_CASES.md#tc-fg01-create-001) | FR-001, FR-002 | AC-13 | Real staging server / Manual |
| UC-FG01 | [TC-FG01-RBAC-001](TEST_CASES.md#tc-fg01-rbac-001) | FR-001 | AC-14 | Local integration / Go |
| UC-FG01 | [TC-FG01-ROLE-001](TEST_CASES.md#tc-fg01-role-001) | FR-001 | AC-13,AC-14 | Unit/local / Go |
| UC-FG01 | [TC-FG01-DEMOTE-001](TEST_CASES.md#tc-fg01-demote-001) | FR-001 | AC-13,AC-15 | Local integration / Go |
| UC-FG01 | [TC-FG01-DISABLE-001](TEST_CASES.md#tc-fg01-disable-001) | FR-001 | AC-15 | Real staging server / Manual |
| UC-FG01 | [TC-FG01-REVOKE-001](TEST_CASES.md#tc-fg01-revoke-001) | FR-001 | AC-15 | Local integration / Go |
| UC-FG01 | [TC-FG01-DELETE-001](TEST_CASES.md#tc-fg01-delete-001) | FR-002 | AC-15 | Local integration / Go |
| UC-FG01 | [TC-FG01-RETAIN-001](TEST_CASES.md#tc-fg01-retain-001) | FR-002 | AC-15 | Local integration / Go |
| UC-FG01 | [TC-FG01-LAST-001](TEST_CASES.md#tc-fg01-last-001) | FR-001, FR-002 | AC-14,AC-15 | Local integration / Go |
| UC-FG01 | [TC-FG01-CSRF-001](TEST_CASES.md#tc-fg01-csrf-001) | FR-001 | AC-14 | Local integration / Go |
| UC-FG01 | [TC-FG01-LOG-001](TEST_CASES.md#tc-fg01-log-001) | FR-001, FR-002 | AC-13 | CI / Go automation |
| UC-FG02 | [TC-FG02-DRAFT-001](TEST_CASES.md#tc-fg02-draft-001) | FR-005, FR-006 | AC-06,AC-08 | Local integration / Go |
| UC-FG02 | [TC-FG02-STALE-001](TEST_CASES.md#tc-fg02-stale-001) | FR-006 | AC-08 | Local integration / Go |
| UC-FG02 | [TC-FG02-MIX-001](TEST_CASES.md#tc-fg02-mix-001) | FR-003, FR-005 | AC-06 | Unit/local / Go |
| UC-FG02 | [TC-FG02-PART-001](TEST_CASES.md#tc-fg02-part-001) | FR-003, FR-004 | AC-05,AC-06 | Unit/local / Go |
| UC-FG02 | [TC-FG02-MAP-001](TEST_CASES.md#tc-fg02-map-001) | FR-004 | AC-05 | CI / TypeScript automation |
| UC-FG02 | [TC-FG02-MAPNONE-001](TEST_CASES.md#tc-fg02-mapnone-001) | FR-004, FR-006 | AC-05 | Local integration / Go |
| UC-FG02 | [TC-FG02-COMPILER-001](TEST_CASES.md#tc-fg02-compiler-001) | FR-005, FR-006 | AC-08 | CI / Go automation |
| UC-FG02 | [TC-FG02-ROLLBACK-001](TEST_CASES.md#tc-fg02-rollback-001) | FR-004, FR-006 | AC-08 | Local integration / Go |
| UC-FG02 | [TC-FG02-P3P4-001](TEST_CASES.md#tc-fg02-p3p4-001) | FR-005 | AC-06 | Unit/local / Go |
| UC-FG02 | [TC-FG02-PASSAGE-001](TEST_CASES.md#tc-fg02-passage-001) | FR-005, FR-006 | AC-06 | Unit/local / Go |
| UC-FG02 | [TC-FG02-TEACH-001](TEST_CASES.md#tc-fg02-teach-001) | FR-003, FR-004, FR-013 | AC-07 | Real staging server / Manual |
| UC-FG03 | [TC-FG03-DEFAULT-001](TEST_CASES.md#tc-fg03-default-001) | FR-007, FR-008, FR-012 | AC-01,AC-02 | Real staging server / Manual |
| UC-FG03 | [TC-FG03-DIFFICULTY-001](TEST_CASES.md#tc-fg03-difficulty-001) | FR-005, FR-007 | AC-01,AC-04 | Unit/local / Go |
| UC-FG03 | [TC-FG03-MAX-001](TEST_CASES.md#tc-fg03-max-001) | FR-007, FR-008 | AC-01,AC-04 | Unit/local / Go |
| UC-FG03 | [TC-FG03-COMPLETE-001](TEST_CASES.md#tc-fg03-complete-001) | FR-005, FR-007 | AC-01,AC-04 | Unit/local / Go |
| UC-FG03 | [TC-FG03-POOL-001](TEST_CASES.md#tc-fg03-pool-001) | FR-007 | AC-01,AC-04 | Unit/local / Go |
| UC-FG03 | [TC-FG03-AUDIT-001](TEST_CASES.md#tc-fg03-audit-001) | FR-007, FR-015 | AC-01,AC-04 | Real staging server / Manual |
| UC-FG03 | [TC-FG03-UNKNOWN-001](TEST_CASES.md#tc-fg03-unknown-001) | FR-007, FR-008 | AC-04 | Local integration / Go |
| UC-FG03 | [TC-FG03-NOOP-001](TEST_CASES.md#tc-fg03-noop-001) | FR-007, FR-008, FR-015 | AC-01,AC-04 | Local integration / Go |
| UC-FG03 | [TC-FG03-VERSION-001](TEST_CASES.md#tc-fg03-version-001) | FR-006, FR-008, FR-012 | AC-03 | Local integration / Go |
| UC-FG03 | [TC-FG03-INVALID-001](TEST_CASES.md#tc-fg03-invalid-001) | FR-007, FR-008 | AC-04 | Local integration / Go |
| UC-FG03 | [TC-FG03-STALESTART-001](TEST_CASES.md#tc-fg03-stalestart-001) | FR-008, FR-009, FR-012 | AC-03,AC-09 | Local integration / Go |
| UC-FG03 | [TC-FG03-PLACEMENT-001](TEST_CASES.md#tc-fg03-placement-001) | FR-008, FR-012 | AC-02,AC-03 | Local integration / Go |
| UC-FG04 | [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001) | FR-009, FR-010, FR-011 | AC-09,AC-10,AC-11 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-P02-001](TEST_CASES.md#tc-fg04-p02-001) | FR-010, FR-011 | AC-10,AC-11 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001) | FR-005, FR-010, FR-011, FR-012 | AC-06,AC-10,AC-11,AC-12 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001) | FR-005, FR-010, FR-011, FR-012 | AC-06,AC-10,AC-11,AC-12 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-P05-001](TEST_CASES.md#tc-fg04-p05-001) | FR-009, FR-011, FR-014 | AC-09,AC-11 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001) | FR-005, FR-011, FR-012 | AC-06,AC-11,AC-12 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001) | FR-005, FR-011, FR-012 | AC-06,AC-11,AC-12 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-MEDIA-001](TEST_CASES.md#tc-fg04-media-001) | FR-009 | AC-09 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-QUOTA-001](TEST_CASES.md#tc-fg04-quota-001) | FR-009 | AC-09 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-EXPIRY-001](TEST_CASES.md#tc-fg04-expiry-001) | FR-008, FR-009 | AC-09 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-INTERRUPT-001](TEST_CASES.md#tc-fg04-interrupt-001) | FR-010, FR-012 | AC-10,AC-12 | CI / TypeScript automation |
| UC-FG04 | [TC-FG04-GRADE-001](TEST_CASES.md#tc-fg04-grade-001) | FR-012 | AC-02,AC-12 | Local integration / Go |
| UC-INT | [TC-INT-CORS-001](TEST_CASES.md#tc-int-cors-001) | FR-009, FR-015 | AC-09 | Real staging server / Manual |
| UC-INT | [TC-INT-MEDIAFAIL-001](TEST_CASES.md#tc-int-mediafail-001) | FR-009, FR-015 | AC-09 | Real staging server / Manual |
| UC-INT | [TC-INT-DISCLOSE-001](TEST_CASES.md#tc-int-disclose-001) | FR-009, FR-012 | AC-09,AC-12 | Real staging server / Manual |
| UC-INT | [TC-INT-HISTORY-001](TEST_CASES.md#tc-int-history-001) | FR-006, FR-012, FR-014 | AC-03,AC-12 | Local integration / Go |
| UC-INT | [TC-INT-ISOLATE-001](TEST_CASES.md#tc-int-isolate-001) | FR-007, FR-014, FR-015 | AC-04 | Unit/local / Go |
| UC-INT | [TC-INT-SCHEMA-001](TEST_CASES.md#tc-int-schema-001) | FR-014, FR-015 | Delivery gate | Real staging server / Manual |
| UC-INT | [TC-INT-DML-001](TEST_CASES.md#tc-int-dml-001) | FR-007, FR-008, FR-015 | AC-04 | Real staging server / Manual |
| UC-INT | [TC-INT-DRIFT-001](TEST_CASES.md#tc-int-drift-001) | FR-007, FR-008, FR-015 | AC-04 | Local integration / Go |
| UC-INT | [TC-INT-R2CLEAN-001](TEST_CASES.md#tc-int-r2clean-001) | FR-009, FR-014, FR-015 | Delivery gate | Real staging server / Manual |
| UC-INT | [TC-INT-CI-001](TEST_CASES.md#tc-int-ci-001) | FR-014, FR-015 | Delivery gate | CI / Manual evidence review |
| UC-INT | [TC-INT-DEPLOY-001](TEST_CASES.md#tc-int-deploy-001) | FR-015 | Delivery gate | Real staging server / Manual |
| UC-INT | [TC-INT-ROLLBACK-001](TEST_CASES.md#tc-int-rollback-001) | FR-006, FR-014, FR-015 | AC-03,AC-12; Delivery gate | Real staging server / Manual |

## Coverage index

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

| Spec item | Cases |
| --- | --- |
| FR-001 | [TC-FG01-LIST-001](TEST_CASES.md#tc-fg01-list-001), [TC-FG01-CREATE-001](TEST_CASES.md#tc-fg01-create-001), [TC-FG01-RBAC-001](TEST_CASES.md#tc-fg01-rbac-001), [TC-FG01-ROLE-001](TEST_CASES.md#tc-fg01-role-001), [TC-FG01-DEMOTE-001](TEST_CASES.md#tc-fg01-demote-001), [TC-FG01-DISABLE-001](TEST_CASES.md#tc-fg01-disable-001), [TC-FG01-REVOKE-001](TEST_CASES.md#tc-fg01-revoke-001), [TC-FG01-LAST-001](TEST_CASES.md#tc-fg01-last-001), [TC-FG01-CSRF-001](TEST_CASES.md#tc-fg01-csrf-001), [TC-FG01-LOG-001](TEST_CASES.md#tc-fg01-log-001) |
| FR-002 | [TC-FG01-CREATE-001](TEST_CASES.md#tc-fg01-create-001), [TC-FG01-DELETE-001](TEST_CASES.md#tc-fg01-delete-001), [TC-FG01-RETAIN-001](TEST_CASES.md#tc-fg01-retain-001), [TC-FG01-LAST-001](TEST_CASES.md#tc-fg01-last-001), [TC-FG01-LOG-001](TEST_CASES.md#tc-fg01-log-001) |
| FR-003 | [TC-FG02-MIX-001](TEST_CASES.md#tc-fg02-mix-001), [TC-FG02-PART-001](TEST_CASES.md#tc-fg02-part-001), [TC-FG02-TEACH-001](TEST_CASES.md#tc-fg02-teach-001) |
| FR-004 | [TC-FG02-PART-001](TEST_CASES.md#tc-fg02-part-001), [TC-FG02-MAP-001](TEST_CASES.md#tc-fg02-map-001), [TC-FG02-MAPNONE-001](TEST_CASES.md#tc-fg02-mapnone-001), [TC-FG02-ROLLBACK-001](TEST_CASES.md#tc-fg02-rollback-001), [TC-FG02-TEACH-001](TEST_CASES.md#tc-fg02-teach-001) |
| FR-005 | [TC-FG02-DRAFT-001](TEST_CASES.md#tc-fg02-draft-001), [TC-FG02-MIX-001](TEST_CASES.md#tc-fg02-mix-001), [TC-FG02-COMPILER-001](TEST_CASES.md#tc-fg02-compiler-001), [TC-FG02-P3P4-001](TEST_CASES.md#tc-fg02-p3p4-001), [TC-FG02-PASSAGE-001](TEST_CASES.md#tc-fg02-passage-001), [TC-FG03-DIFFICULTY-001](TEST_CASES.md#tc-fg03-difficulty-001), [TC-FG03-COMPLETE-001](TEST_CASES.md#tc-fg03-complete-001), [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001), [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001) |
| FR-006 | [TC-FG02-DRAFT-001](TEST_CASES.md#tc-fg02-draft-001), [TC-FG02-STALE-001](TEST_CASES.md#tc-fg02-stale-001), [TC-FG02-MAPNONE-001](TEST_CASES.md#tc-fg02-mapnone-001), [TC-FG02-COMPILER-001](TEST_CASES.md#tc-fg02-compiler-001), [TC-FG02-ROLLBACK-001](TEST_CASES.md#tc-fg02-rollback-001), [TC-FG02-PASSAGE-001](TEST_CASES.md#tc-fg02-passage-001), [TC-FG03-VERSION-001](TEST_CASES.md#tc-fg03-version-001), [TC-INT-HISTORY-001](TEST_CASES.md#tc-int-history-001), [TC-INT-ROLLBACK-001](TEST_CASES.md#tc-int-rollback-001) |
| FR-007 | [TC-FG03-DEFAULT-001](TEST_CASES.md#tc-fg03-default-001), [TC-FG03-DIFFICULTY-001](TEST_CASES.md#tc-fg03-difficulty-001), [TC-FG03-MAX-001](TEST_CASES.md#tc-fg03-max-001), [TC-FG03-COMPLETE-001](TEST_CASES.md#tc-fg03-complete-001), [TC-FG03-POOL-001](TEST_CASES.md#tc-fg03-pool-001), [TC-FG03-AUDIT-001](TEST_CASES.md#tc-fg03-audit-001), [TC-FG03-UNKNOWN-001](TEST_CASES.md#tc-fg03-unknown-001), [TC-FG03-NOOP-001](TEST_CASES.md#tc-fg03-noop-001), [TC-FG03-INVALID-001](TEST_CASES.md#tc-fg03-invalid-001), [TC-INT-ISOLATE-001](TEST_CASES.md#tc-int-isolate-001), [TC-INT-DML-001](TEST_CASES.md#tc-int-dml-001), [TC-INT-DRIFT-001](TEST_CASES.md#tc-int-drift-001) |
| FR-008 | [TC-FG03-DEFAULT-001](TEST_CASES.md#tc-fg03-default-001), [TC-FG03-MAX-001](TEST_CASES.md#tc-fg03-max-001), [TC-FG03-UNKNOWN-001](TEST_CASES.md#tc-fg03-unknown-001), [TC-FG03-NOOP-001](TEST_CASES.md#tc-fg03-noop-001), [TC-FG03-VERSION-001](TEST_CASES.md#tc-fg03-version-001), [TC-FG03-INVALID-001](TEST_CASES.md#tc-fg03-invalid-001), [TC-FG03-STALESTART-001](TEST_CASES.md#tc-fg03-stalestart-001), [TC-FG03-PLACEMENT-001](TEST_CASES.md#tc-fg03-placement-001), [TC-FG04-EXPIRY-001](TEST_CASES.md#tc-fg04-expiry-001), [TC-INT-DML-001](TEST_CASES.md#tc-int-dml-001), [TC-INT-DRIFT-001](TEST_CASES.md#tc-int-drift-001) |
| FR-009 | [TC-FG03-STALESTART-001](TEST_CASES.md#tc-fg03-stalestart-001), [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001), [TC-FG04-P05-001](TEST_CASES.md#tc-fg04-p05-001), [TC-FG04-MEDIA-001](TEST_CASES.md#tc-fg04-media-001), [TC-FG04-QUOTA-001](TEST_CASES.md#tc-fg04-quota-001), [TC-FG04-EXPIRY-001](TEST_CASES.md#tc-fg04-expiry-001), [TC-INT-CORS-001](TEST_CASES.md#tc-int-cors-001), [TC-INT-MEDIAFAIL-001](TEST_CASES.md#tc-int-mediafail-001), [TC-INT-DISCLOSE-001](TEST_CASES.md#tc-int-disclose-001), [TC-INT-R2CLEAN-001](TEST_CASES.md#tc-int-r2clean-001) |
| FR-010 | [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001), [TC-FG04-P02-001](TEST_CASES.md#tc-fg04-p02-001), [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-INTERRUPT-001](TEST_CASES.md#tc-fg04-interrupt-001) |
| FR-011 | [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001), [TC-FG04-P02-001](TEST_CASES.md#tc-fg04-p02-001), [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-P05-001](TEST_CASES.md#tc-fg04-p05-001), [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001), [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001) |
| FR-012 | [TC-FG03-DEFAULT-001](TEST_CASES.md#tc-fg03-default-001), [TC-FG03-VERSION-001](TEST_CASES.md#tc-fg03-version-001), [TC-FG03-STALESTART-001](TEST_CASES.md#tc-fg03-stalestart-001), [TC-FG03-PLACEMENT-001](TEST_CASES.md#tc-fg03-placement-001), [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001), [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001), [TC-FG04-INTERRUPT-001](TEST_CASES.md#tc-fg04-interrupt-001), [TC-FG04-GRADE-001](TEST_CASES.md#tc-fg04-grade-001), [TC-INT-DISCLOSE-001](TEST_CASES.md#tc-int-disclose-001), [TC-INT-HISTORY-001](TEST_CASES.md#tc-int-history-001) |
| FR-014 | [TC-FG04-P05-001](TEST_CASES.md#tc-fg04-p05-001), [TC-INT-HISTORY-001](TEST_CASES.md#tc-int-history-001), [TC-INT-ISOLATE-001](TEST_CASES.md#tc-int-isolate-001), [TC-INT-SCHEMA-001](TEST_CASES.md#tc-int-schema-001), [TC-INT-R2CLEAN-001](TEST_CASES.md#tc-int-r2clean-001), [TC-INT-CI-001](TEST_CASES.md#tc-int-ci-001), [TC-INT-ROLLBACK-001](TEST_CASES.md#tc-int-rollback-001) |
| FR-015 | [TC-FG03-AUDIT-001](TEST_CASES.md#tc-fg03-audit-001), [TC-FG03-NOOP-001](TEST_CASES.md#tc-fg03-noop-001), [TC-INT-CORS-001](TEST_CASES.md#tc-int-cors-001), [TC-INT-MEDIAFAIL-001](TEST_CASES.md#tc-int-mediafail-001), [TC-INT-ISOLATE-001](TEST_CASES.md#tc-int-isolate-001), [TC-INT-SCHEMA-001](TEST_CASES.md#tc-int-schema-001), [TC-INT-DML-001](TEST_CASES.md#tc-int-dml-001), [TC-INT-DRIFT-001](TEST_CASES.md#tc-int-drift-001), [TC-INT-R2CLEAN-001](TEST_CASES.md#tc-int-r2clean-001), [TC-INT-CI-001](TEST_CASES.md#tc-int-ci-001), [TC-INT-DEPLOY-001](TEST_CASES.md#tc-int-deploy-001), [TC-INT-ROLLBACK-001](TEST_CASES.md#tc-int-rollback-001) |
| AC-01 | [TC-FG03-DEFAULT-001](TEST_CASES.md#tc-fg03-default-001), [TC-FG03-DIFFICULTY-001](TEST_CASES.md#tc-fg03-difficulty-001), [TC-FG03-MAX-001](TEST_CASES.md#tc-fg03-max-001), [TC-FG03-COMPLETE-001](TEST_CASES.md#tc-fg03-complete-001), [TC-FG03-POOL-001](TEST_CASES.md#tc-fg03-pool-001), [TC-FG03-AUDIT-001](TEST_CASES.md#tc-fg03-audit-001), [TC-FG03-NOOP-001](TEST_CASES.md#tc-fg03-noop-001) |
| AC-02 | [TC-FG03-DEFAULT-001](TEST_CASES.md#tc-fg03-default-001), [TC-FG03-PLACEMENT-001](TEST_CASES.md#tc-fg03-placement-001), [TC-FG04-GRADE-001](TEST_CASES.md#tc-fg04-grade-001) |
| AC-03 | [TC-FG03-VERSION-001](TEST_CASES.md#tc-fg03-version-001), [TC-FG03-STALESTART-001](TEST_CASES.md#tc-fg03-stalestart-001), [TC-FG03-PLACEMENT-001](TEST_CASES.md#tc-fg03-placement-001), [TC-INT-HISTORY-001](TEST_CASES.md#tc-int-history-001), [TC-INT-ROLLBACK-001](TEST_CASES.md#tc-int-rollback-001) |
| AC-04 | [TC-FG03-DIFFICULTY-001](TEST_CASES.md#tc-fg03-difficulty-001), [TC-FG03-MAX-001](TEST_CASES.md#tc-fg03-max-001), [TC-FG03-COMPLETE-001](TEST_CASES.md#tc-fg03-complete-001), [TC-FG03-POOL-001](TEST_CASES.md#tc-fg03-pool-001), [TC-FG03-AUDIT-001](TEST_CASES.md#tc-fg03-audit-001), [TC-FG03-UNKNOWN-001](TEST_CASES.md#tc-fg03-unknown-001), [TC-FG03-NOOP-001](TEST_CASES.md#tc-fg03-noop-001), [TC-FG03-INVALID-001](TEST_CASES.md#tc-fg03-invalid-001), [TC-INT-ISOLATE-001](TEST_CASES.md#tc-int-isolate-001), [TC-INT-DML-001](TEST_CASES.md#tc-int-dml-001), [TC-INT-DRIFT-001](TEST_CASES.md#tc-int-drift-001) |
| AC-05 | [TC-FG02-PART-001](TEST_CASES.md#tc-fg02-part-001), [TC-FG02-MAP-001](TEST_CASES.md#tc-fg02-map-001), [TC-FG02-MAPNONE-001](TEST_CASES.md#tc-fg02-mapnone-001) |
| AC-06 | [TC-FG02-DRAFT-001](TEST_CASES.md#tc-fg02-draft-001), [TC-FG02-MIX-001](TEST_CASES.md#tc-fg02-mix-001), [TC-FG02-PART-001](TEST_CASES.md#tc-fg02-part-001), [TC-FG02-P3P4-001](TEST_CASES.md#tc-fg02-p3p4-001), [TC-FG02-PASSAGE-001](TEST_CASES.md#tc-fg02-passage-001), [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001), [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001) |
| AC-07 | [TC-FG02-TEACH-001](TEST_CASES.md#tc-fg02-teach-001) |
| AC-08 | [TC-FG02-DRAFT-001](TEST_CASES.md#tc-fg02-draft-001), [TC-FG02-STALE-001](TEST_CASES.md#tc-fg02-stale-001), [TC-FG02-COMPILER-001](TEST_CASES.md#tc-fg02-compiler-001), [TC-FG02-ROLLBACK-001](TEST_CASES.md#tc-fg02-rollback-001) |
| AC-09 | [TC-FG03-STALESTART-001](TEST_CASES.md#tc-fg03-stalestart-001), [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001), [TC-FG04-P05-001](TEST_CASES.md#tc-fg04-p05-001), [TC-FG04-MEDIA-001](TEST_CASES.md#tc-fg04-media-001), [TC-FG04-QUOTA-001](TEST_CASES.md#tc-fg04-quota-001), [TC-FG04-EXPIRY-001](TEST_CASES.md#tc-fg04-expiry-001), [TC-INT-CORS-001](TEST_CASES.md#tc-int-cors-001), [TC-INT-MEDIAFAIL-001](TEST_CASES.md#tc-int-mediafail-001), [TC-INT-DISCLOSE-001](TEST_CASES.md#tc-int-disclose-001) |
| AC-10 | [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001), [TC-FG04-P02-001](TEST_CASES.md#tc-fg04-p02-001), [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-INTERRUPT-001](TEST_CASES.md#tc-fg04-interrupt-001) |
| AC-11 | [TC-FG04-P01-001](TEST_CASES.md#tc-fg04-p01-001), [TC-FG04-P02-001](TEST_CASES.md#tc-fg04-p02-001), [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-P05-001](TEST_CASES.md#tc-fg04-p05-001), [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001), [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001) |
| AC-12 | [TC-FG04-P03-001](TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-P06-001](TEST_CASES.md#tc-fg04-p06-001), [TC-FG04-P07-001](TEST_CASES.md#tc-fg04-p07-001), [TC-FG04-INTERRUPT-001](TEST_CASES.md#tc-fg04-interrupt-001), [TC-FG04-GRADE-001](TEST_CASES.md#tc-fg04-grade-001), [TC-INT-DISCLOSE-001](TEST_CASES.md#tc-int-disclose-001), [TC-INT-HISTORY-001](TEST_CASES.md#tc-int-history-001), [TC-INT-ROLLBACK-001](TEST_CASES.md#tc-int-rollback-001) |
| AC-13 | [TC-FG01-LIST-001](TEST_CASES.md#tc-fg01-list-001), [TC-FG01-CREATE-001](TEST_CASES.md#tc-fg01-create-001), [TC-FG01-ROLE-001](TEST_CASES.md#tc-fg01-role-001), [TC-FG01-DEMOTE-001](TEST_CASES.md#tc-fg01-demote-001), [TC-FG01-LOG-001](TEST_CASES.md#tc-fg01-log-001) |
| AC-14 | [TC-FG01-RBAC-001](TEST_CASES.md#tc-fg01-rbac-001), [TC-FG01-ROLE-001](TEST_CASES.md#tc-fg01-role-001), [TC-FG01-LAST-001](TEST_CASES.md#tc-fg01-last-001), [TC-FG01-CSRF-001](TEST_CASES.md#tc-fg01-csrf-001) |
| AC-15 | [TC-FG01-DEMOTE-001](TEST_CASES.md#tc-fg01-demote-001), [TC-FG01-DISABLE-001](TEST_CASES.md#tc-fg01-disable-001), [TC-FG01-REVOKE-001](TEST_CASES.md#tc-fg01-revoke-001), [TC-FG01-DELETE-001](TEST_CASES.md#tc-fg01-delete-001), [TC-FG01-RETAIN-001](TEST_CASES.md#tc-fg01-retain-001), [TC-FG01-LAST-001](TEST_CASES.md#tc-fg01-last-001) |

## Companion business rule mapping

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

For each changed business rule, append a row with the applicable Go and TypeScript test path. Record which side owns the rule and link its run result. Placeholder values represent a mapping to be completed after implementation.

| Rule ID or source location | TC-ID | Go companion test and assertion | TypeScript companion test and assertion | Evidence / result |
| --- | --- | --- | --- | --- |
| Pending implementation | — | — | — | NOT_RUN |

## Phase D regression traceability

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

| Case | Task | Requirements |
| --- | --- | --- |
| [TC-FG02-LEGACYSTART-001](TEST_CASES.md#tc-fg02-legacystart-001) | T023 | FR-003, FR-014 |
| [TC-FG02-ASSETBIND-001](TEST_CASES.md#tc-fg02-assetbind-001) | T029 (FG02 registration, provenance, upload), T024 (FG04 private delivery and router), T036 (live capability gate) | FR-005, FR-006, FR-009, FR-012 |
| [TC-FG03-DRAFTLOCK-001](TEST_CASES.md#tc-fg03-draftlock-001) | T014 | FR-008, FR-012 |
| [TC-FG03-DIAGSTORE-001](TEST_CASES.md#tc-fg03-diagstore-001) | T015 | FR-008, FR-012, FR-014 |
| [TC-FG04-TEARDOWN-001](TEST_CASES.md#tc-fg04-teardown-001) | T009 | FR-009, FR-010 |
| [TC-INT-RELEASEHOLD-001](TEST_CASES.md#tc-int-releasehold-001) | T032, T033, T026 | FR-014, FR-015 |
| [TC-INT-RECOVERYFAIL-001](TEST_CASES.md#tc-int-recoveryfail-001) | T032, T028 | FR-014, FR-015 |

## CHK010 media implementation evidence

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

- **T029 / FG02** — `draft_media_test.go`, `draft_media_http_test.go`, `private_upload_test.go`, `content-api.test.ts` and `group-builder.test.tsx` cover required attribution and attestation, authorization, write-once upload and unchanged publication after denial.
- **T024 / FG04 and API integration** — `private_media_test.go` and `main_unit_test.go` cover authenticated byte delivery, pinned versions, submitted-only review and the disabled registration path. See [asset binding](TEST_CASES.md#tc-fg02-assetbind-001) and [disclosure](TEST_CASES.md#tc-int-disclose-001).
- **T036 / FG02 and DevOps** — Record actual isolated storage evidence separately. A fake-provider pass does not authorize live registration.

## CHK040 placement and pinned media evidence

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

| Requirement | Owner and task | Source and direct companion | Saved case and acceptance evidence |
| --- | --- | --- | --- |
| FR-003, FR-004, FR-009, FR-014, SC-002 | FG06 T021, FG06/FG04 integration T024 | `placement_http.go → placement_http_test.go`, `SectorPage.tsx → SectorPage.test.tsx`, `cmd/api/main.go → main_unit_test.go` | [Sector discovery](TEST_CASES.md#tc-fg06-sector-001). Assert only eligible placed lessons appear, direct denial is server-side, teaching opens the reader without a write, and questions go through preparation. SQL-backed joins require T035 before T031. |
| FR-005, FR-006, FR-009, FR-012, FR-014, SC-005 | FG02 T029, FG04/API integration T024, storage owner T036 | `private_upload.go → private_upload_test.go`, `private_media.go → private_media_test.go`, `cmd/api/main.go → main_unit_test.go` | [Asset binding](TEST_CASES.md#tc-fg02-assetbind-001), [historical bytes](TEST_CASES.md#tc-int-history-001), [orphan cleanup](TEST_CASES.md#tc-int-r2clean-001). Record before/after actual response byte equality or SHA-256, version, disclosure denials and scoped orphan disposition. |

Record fake-provider assertions, isolated V6 results after T035, and real private storage evidence after T036 separately. Use NOT_RUN for unexecuted tests and BLOCKED for an unavailable required environment. Neither result is a pass.

| Owner / requirement | Task | Source | Case / outcome |
| --- | --- | --- | --- |
| FG02 FR-006 AC-06 | T006-E, T007 | content/service.go | TC-FG02-LEGACY-PUBLISH-001 / PASS (T035) / GAP-001 |
| FG02 FR-005/006 AC-06 | T005, T006-E/I | importexam/main.go | TC-FG02-SOURCE-001 / NOT_RUN, tips deferred / GAP-008/009/011 |
| FG04 FR-003/009/014 AC-07/09 | T006-F/G, T023, T008 | delivery/projection.go, attempts/service.go | TC-FG04-TEACH-STAGE-001 / local Lesson projection and Start cases PASS; broader placement/direct-media tests downstream / GAP-002 |

T006-H is NOT_APPLICABLE. The existing Question-only codec and pinned-attempt regressions retain their coverage. Current Teaching-only and Mixed round trips are tracked under T006-F/G.

## Local continuation evidence

| Owner and requirement | Task | Rule and test |
| --- | --- | --- |
| FG02 FR-005/006 | T005, T006-E | Optional export difficulty and parent-owned upserts. importexam main_test.go covers nulls, valid imported metadata, invalid pairs and rollback. |
| FG03 FR-007/008 | T013 | selection_test.go covers ten slots, source maximum, full groups, pool reuse and unknown coverage. |
| FG04 FR-010/012 | T010, T012 | AudioPlayer.test.tsx, listening-state.test.ts and AttemptStudy.test.tsx cover retry, consumption and ordered answer writes. |
| FG04 FR-003/014 | T023 | attempts/http_test.go and DiagnosisPage.test.tsx cover reader guidance and graded selector exclusion. |
| FG01 FR-001/002 | T018 | admin_users_test.go covers RBAC, pagination, lifecycle and concurrent last active admin protection. Retention eligibility remains open. |
