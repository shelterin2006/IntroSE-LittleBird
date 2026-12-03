# Spec 006 revision report

Baseline audited on 2026-12-01 at HEAD 7c3d8a649b11585eab1fc2cffec2b5c39305a6cd on feat/littlebird-toeic-repair. The working tree was clean before edits. Unified Database V6 remains pinned at 65c3bed66133c67f694c3450042f2eb98c2fc37a.

## Scope and ownership

The original Repair artifacts included a vocabulary save port and its mandatory acceptance case. The revised scope retains FG01 account lifecycle, FG02 content, FG03 NEXUS and placement results, FG04 learner delivery, and FG06 world placement. FG05, FG07, FG08, FG09 and FG10 remain compatibility boundaries. FR-013 and TC-FG02-VOCAB-001 retain their IDs as retired records. FG02 teaching content of kind vocabulary remains supported.

```mermaid
flowchart LR
  FG01 -->|Authenticated principal| FG02
  FG01 -->|Authenticated learner| FG03
  FG01 -->|Authenticated owner| FG04
  FG01 -->|Authorized actor| FG06
  FG02 -->|Canonical lesson and eligible questions| FG03
  FG02 -->|Canonical lesson manifest| FG04
  FG02 -->|Validated lesson and Part| FG06
  FG06 -->|Eligible placement and access decision| FG04
  FG03 -->|Pinned assessment revision| FG04
  FG04 -->|Finalized grade| FG03
```

FG01 owns roles and sessions and denies stale privileges. FG02 owns lesson rows and draft/publication manifests and returns existing field errors. FG03 owns forms and placement results and reports stale edits as HTTP 409. FG04 checks ownership and stage, persists attempts and grades, and supplies the result to FG03 in the finalization transaction. FG06 owns placement selection and access decisions, validates map/location membership, and returns an actionable rejection if placement is unavailable.

## Source findings and acceptance at the baseline revision

The later T006 owner decisions supersede the historical Mixed evidence and Teaching-only after-phase gates recorded below.

Paths in the table are relative to src/server unless otherwise specified. Source findings are inspection results. Execution evidence is tracked separately in the test ledger.

| Finding | Classification | Owner / priority | Observed source or evidence | Expected result and task |
| --- | --- | --- | --- | --- |
| GAP-001 | CONFIRMED_DEFECT | FG02 P0 | modules/content/service.go Service.Publish calls ValidatePublish for Question-only without a manifest, then sets published status | FR-006 AC-06. Canonical compile and manifest for supported flat Part 5, field error without adequate grouping elsewhere. T006-E and T007. |
| GAP-002 | IMPLEMENTATION_GAP | FG04 P0 | modules/lessons/delivery/projection.go ProjectLesson filters protected resources but projects no phase-aware teachings | FR-003/009 AC-07/09. Stage, owner, placement and assessment allowlists. T006-F and T023. |
| GAP-003 | IMPLEMENTATION_GAP | FG04 P0 | modules/lessons/delivery/service.go List validates each returned lesson with the graded validator | FR-003/014 AC-07. Filter before graded pagination. T023. |
| GAP-004 | IMPLEMENTATION_GAP | FG04 P0 | modules/lessons/attempts/service.go StartLesson and StartSampleDiagnostic lack an explicit per-target eligibility check before construction | FR-003/014 AC-07. Deny before persistence on each path. Empty attempt persistence itself requires regression evidence. T023 and T008. |
| GAP-005 | CONFIRMED_DEFECT | FG04 P0 | modules/lessons/delivery/projection.go projectSummary derives Part/skill from questions and returns early without groups | FR-003 AC-07. Use inherited lesson classification for Teaching-only. T006-G and T023. |
| GAP-006 | CONFIRMED_DEFECT | FG02 P0 | modules/lessons/content/validate.go validateRequiredResources counts passage/document descriptors | FR-005 AC-06. Require each ordered authorized image on new publish. Preserve historical fallback. T006-D. |
| GAP-007 | MISSING_TEST | FG02 P0 | modules/content/publication.go and codec tests cover explicit groups and some invalid definitions | FR-005/006 AC-06. Test missing/ambiguous identity, complete membership, versions and ordered pages. T006-D. |
| GAP-008 | EXTERNAL_BLOCKER | FG02 P1 | cmd/importexam/main.go exportManifest has no tips field. Local ETS Test 1 archive lacks study_guidance | FR-005/006 AC-06. Obtain FullTest-Grade manifest, verify shape, then test parser and stored teachings. T006-E/I. |
| GAP-009 | CONFIRMED_DEFECT | FG02 P0 | cmd/importexam/main.go exportManifest/writeLesson read and store ordinal but omit source difficulty/provenance | FR-005/006 AC-06. Parse authentic optional pair and store it without inferring game level. T005 reopened with previous evidence preserved. |
| GAP-010 | MISSING_TEST | FG02 P0 | cmd/importexam/main_test.go proves parity for one injected Mixed draft | FR-006 AC-06. Test applicable real entry paths, independent invalidity and legacy draft handling. T006-E/I. |
| GAP-011 | CONFIRMED_DEFECT | FG02 P0 | cmd/importexam/main.go writeLesson updates lesson, question, key and manifest rows on conflict without an immutable-publication check | FR-006 AC-08. Equivalent retries reuse IDs. Changed published/archived input needs distinct draft identity. T006-E/I and T007. |
| GAP-012 | MISSING_EVIDENCE | FG04 P1 with FG02 | modules/lessons/persistence/codec_test.go reconstructs a legacy Mixed envelope | FR-006/014 AC-08. Obtain genuinely persisted Mixed payload and pinned attempt baseline. T006-H/I. |
| GAP-013 | SPEC_CONTRADICTION | FG02 P0 | Baseline tasks.md T022 required exclusive kind while HTTP draft composition was derived | FR-003 AC-06. Revised T022 allows independent collection edits and Mixed. Implementation and editor tests remain open. |
| GAP-014 | IMPLEMENTATION_GAP | FG02 P0 | modules/content/service.go Service.Publish uses a transaction and checks status, with revised editing/publication guarantees still open | FR-006 AC-06/08. T020 owns stale draft writes, T007 owns atomic publication and concurrency tests. |
| GAP-015 | MISSING_EVIDENCE | FG03 P0 | modules/profile/onboarding.go is the existing onboarding path. The execution ledger lacks verified ten-slot provenance | FR-007/008 AC-01/02. Verify coverage and record unknowns independently of fixture selection. T013–T017. |
| GAP-016 | IMPLEMENTATION_GAP | FG06 P0 | src/client/features/world/SectorPage.tsx and the existing V6 placement entities are the integration baseline | FR-004 AC-05. Use a shared placement access decision and check map, skill and eligibility at publish and learner access. T021/T024. |
| GAP-017 | MISSING_EVIDENCE | Supporting QA P1 | TEST_EXECUTION_RESULTS.md contains both aggregate package and case-level records | FR-014/015. Record case IDs, command, SHA, environment, time, result and related defect. T006-J/T031. |

## Implementation order and evidence gates

Foundation T001–T004, T030 and T035 and T006-A–C retain their completed evidence. T005 retains its ordinal and FG02 nullable metadata proof. T006-D/E/G/I/J are partial, F needs implementation, and H lacks genuine history. Remaining top-level tasks retain open status.

The execution phases preserve task IDs. Run FG01 API and UI work against an agreed contract while FG02 completes source metadata and canonical publication. Validate phase projection and non-gradable classification independently of HTTP wiring and external artifacts. Use the canonical compiler boundary for T007 transaction tests. T020 draft and T021 placement work may proceed against distinct contracts, then integrate under T022/T024. Run FG03 fixture selection before any verified source-data provisioning. Integrate FG04 shared delivery before Part-specific layouts. Use a fresh T035 receipt for SQL, then separately review hosted CI and authorized staging evidence.

Owner decisions and inputs remain open for a Teaching-only after-phase trigger, the real FullTest-Grade export, genuine historical Mixed and attempt evidence, approved NEXUS pool provenance, and live private media and staging authorization. Preserve the restrictive after-phase behavior and keep unproved gates open.

## Consistency analysis

The revision retains existing account security, original-question grading, ten NEXUS slots, immutable versions and the frozen V6 model. The canonical no-manifest route, Mixed editor and retired vocabulary acceptance now have explicit task and test treatment. Independent requirements review is pending. The revised cases have not been executed during this documentation revision.
