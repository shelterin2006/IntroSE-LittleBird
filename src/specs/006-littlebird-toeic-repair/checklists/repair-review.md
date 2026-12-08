# Repair Requirements Checklist: Little Bird TOEIC Repair

**Purpose**: Peer review of requirements quality before implementation.
**Created**: 2026-12-01
**Feature**: [Specification](../spec.md) · [Plan](../plan.md) · [Data model](../data-model.md) · [HTTP contract](../contracts/http.md) · [Provisioning contract](../contracts/provisioning.md) · [Quickstart](../quickstart.md)

**Review ownership**: The reviewer owns every checkbox. Mark an item only when its written requirement is complete, measurable, consistent with related requirements, precise and testable. A checked box records requirements review only.

## Scope, ownership and compatibility

- [x] CHK001 Does the spec identify which journeys and actors are in scope, which features are deferred, and which production operations are excluded? [Completeness, Spec §Requirements and Assumptions]
- [x] CHK002 Do the spec, plan and data model assign each write to the same FG owner, including FG03 learner placement versus FG06 world placement and the FG09 vocabulary boundary? [Consistency, Spec §FR-004, FR-008, FR-013–FR-014]
- [x] CHK003 Is backward compatibility defined for existing request and response shapes, authorization, errors, legacy content and historical results, with an observable comparison baseline? [Measurability, Spec §FR-014 and SC-005]
- [x] CHK004 Do the requirements explicitly prohibit DDL, new migrations or constraints, edits to unified v6 and 0016, and changes to automatic initialization, with separate criteria for schema parity and pending startup migrations? [Precision, Spec §FR-014 and Staging Rollout and Rollback Gates, Plan §Technical Context]

## Security and account lifecycle

- [x] CHK005 Do the requirements define allowed and denied operations for guests, learners, administrators, disabled accounts and non-owners, including direct requests and safe denial responses? [Coverage, Spec §FR-001, FR-012 and Threat Model, HTTP §Error and access rules]
- [x] CHK006 Are the session and forged-request protections specified consistently for account, publication, media and attempt operations, including when revoked or privilege-reduced sessions lose access? [Consistency, Spec §FR-001–FR-002 and Threat Model, HTTP §Administrator operations]
- [x] CHK007 Does the account lifecycle specify who may list, create, change roles, disable, revoke and delete, which fields are visible, and which credentials or personal data are excluded from logs? [Completeness, Spec §FR-001–FR-002 and AC-13–AC-15]
- [x] CHK008 Do deletion requirements make retention and dependency eligibility explicit, define the outcome when eligibility is unknown, and cover failure or concurrent changes affecting the last enabled administrator? [Precision, Spec §FR-001–FR-002 and Edge Cases]
- [x] CHK009 Do the pre-attempt, active and submitted review requirements define what may be disclosed, to whom, and through which response, URL or cache boundary? [Coverage, Spec §FR-009, FR-012 and Threat Model]

## Publication, NEXUS and source versions

- [x] CHK010 Do publication requirements define equivalent validation for admin and importer, required manifest fields, atomic visibility, stale draft conflicts and the state left by failed publication? For newly registered media, do they require minimal attribution and authenticated administrator attestation with server-side validation, plus tested live upload and private delivery behind the storage capability gate? [Completeness, Spec §FR-005–FR-006, HTTP §Media registration provenance, Tasks T029/T024/T036]
- [x] CHK011 Are published identity and version requirements precise for lesson and form revisions, original questions, resource bytes and scoring policy, including what an active or historical attempt continues to reference after revision or archival? [Precision, Spec §FR-006, FR-008, FR-012 and SC-005]
- [x] CHK012 Does the initial NEXUS matrix specify exactly ten ordered slots, with Part, difficulty, required media and membership for each, while distinguishing constraints on the initial default from later revisions? [Measurability, Spec §Initial NEXUS Display Groups and FR-008]
- [x] CHK013 Are source number, source difficulty 1–6 and game level 1–10 distinguished, including authoritative storage, provenance, null handling and what the game-level fallback can establish? [Clarity, Spec §Initial NEXUS Display Groups, Data Model §FG02]
- [x] CHK014 Does the grouped selection rule state exactly how member difficulty yields a qualifying maximum of 5, and how unknown values, duplicate originals, incomplete membership and missing resources affect eligibility? [Boundary Coverage, Spec §FR-007, Initial NEXUS Display Groups and Edge Cases]
- [x] CHK015 Are the reported 30-question pool's provenance, deterministic bank fallback, and the difference between missing and unverified coverage defined without treating either as permission to provision invented data? [Evidence Quality, Spec §FR-007, Provisioning §Staging NEXUS provisioning contract]
- [x] CHK016 Do the requirements distinguish a no-write bank reuse result, an already-correct default form, a missing form that needs separately approved publication, and a proven shortage that needs reviewed fixture data? [Consistency, Spec §FR-007 and Staging Rollout and Rollback Gates, Provisioning §Staging NEXUS provisioning contract]
- [x] CHK017 Are default publication, current revision selection and FG03 placement finalization defined separately, including the stated result when placement persistence fails? [Coverage, Spec §AC-01–AC-04 and FR-008 / FR-012]
- [x] CHK018 Do the grading requirements define one outcome per original question, the reconciliation of correct, incorrect and unanswered counts, and stable results across retry and concurrent submission? [Measurability, Spec §FR-012, SC-001 and Edge Cases]
- [x] CHK019 Are Question-only, Teaching-only and valid Mixed lessons permitted, empty lessons rejected, and invalid Mixed content rejected for its actual validation errors rather than coexistence? Are zero grading/XP for Teaching-only and unavailable vocabulary saving covered by distinct acceptance criteria? [Completeness, Spec §FR-003, FR-013 and SC-002]

The earlier CHK019 review covered a superseded prohibition on Mixed content. An independent reviewer must assess the revised requirement before checking CHK019 again; unrelated checklist results remain unchanged.
- [x] CHK020 Are the eligible map and location, deterministic map default, and outcome for stale, incompatible or unavailable placement defined in both authoring and publication? [Precision, Spec §FR-004 and AC-05]

## Media readiness and listening

- [x] CHK021 Is preflight readiness defined in measurable terms for unique versioned resources, complete usable image or audio bytes, a zero-media activity and a publication change before Start? [Measurability, Spec §FR-009 and AC-09]
- [x] CHK022 Do media requirements identify the staging origin and bucket, which assets may be public, and which resources require authorized delivery or must be withheld before review? [Completeness, Spec §FR-009 and Threat Model, Quickstart §Environment matrix]
- [x] CHK023 Are the expected CORS origin, methods, headers and applicable byte ranges specified alongside MIME, cache identity and expiry rules, with any environment values identified as assumptions until confirmed? [Precision, Spec §FR-009, HTTP §Learner operations, Quickstart §Staging deployment and real-server E2E]
- [x] CHK024 Are expiry, partial transfer, decoding failure, eviction and browser capacity covered with clear outcomes for retry, retained bytes, renewed authorization and Start eligibility? [Recovery Coverage, Spec §FR-009 and AC-09]
- [x] CHK025 Are media byte, concurrency and timeout limits measurable, and does the plan state how initial limits are distinguished from approved acceptance thresholds? [Measurability, Spec §FR-009, Plan §Technical Context]
- [x] CHK026 Do the listening requirements define a single play control per group, the precise event that consumes play, and the difference between a pre-start failure and an interruption after playback has begun? [Precision, Spec §FR-010 and Edge Cases]
- [x] CHK027 Does the spec consistently distinguish same-tab refresh recovery from new-context or storage-loss behavior, and browser replay limits from enforceable server authorization? [Consistency, Spec §FR-010 and Edge Cases, HTTP §Learner operations]

## Part coverage and accessibility

- [x] CHK028 Does the Part 1 requirement unambiguously define the photograph, answer column and Play placement, with a clear relationship to responsive reflow? [Clarity, Spec §TOEIC Part Layout and FR-011]
- [x] CHK029 Does the Part 2 requirement specify one Play control and exactly three choices, with a defined single-row layout and an accessible narrow-width fallback? [Measurability, Spec §TOEIC Part Layout and FR-011]
- [x] CHK030 Does the Part 3 requirement specify three independently answerable conversation items, one shared audio, and one scrollable display? [Completeness, Spec §TOEIC Part Layout, FR-005 and FR-012]
- [x] CHK031 Does the Part 4 requirement specify three independently answerable short-talk items, one shared audio, and one scrollable display? [Completeness, Spec §TOEIC Part Layout, FR-005 and FR-012]
- [x] CHK032 Is the Part 5 behavior to preserve identified clearly enough to distinguish a regression from an allowed common improvement? [Measurability, Spec §TOEIC Part Layout and FR-014]
- [x] CHK033 Are the Part 6 requirements explicit about complete passage membership, passage image and answer placement, zoom and treatment of retained OCR or historical versions without images? [Coverage, Spec §TOEIC Part Layout and Edge Cases]
- [x] CHK034 Are the Part 7 requirements explicit about all required passage pages, ordering, zoom and preserved access to historical versions? [Coverage, Spec §FR-005, TOEIC Part Layout and Edge Cases]
- [x] CHK035 Do accessibility requirements provide observable criteria for keyboard reachability, accessible names, visible focus, announced status, zoom dismissal and focus restoration, and responsive reflow at defined widths? [Testability, Spec §FR-011, TOEIC Part Layout and SC-003]

## Staging isolation, release evidence and traceability

- [x] CHK036 Are staging-only database, R2, credentials and test fixture boundaries explicit, including approved test identities, scoped object keys and exclusion of production sync? [Coverage, Spec §FR-015 and Staging Rollout and Rollback Gates, Quickstart §Environment matrix]
- [x] CHK037 Do the provisioning requirements define read-only audit and dry-run, separate apply approval, before/after IDs, transactional rollback, repeat no-op, drift rejection and safe cleanup of referenced and unreferenced fixtures? [Recovery Coverage, Spec §FR-007 and Staging Rollout and Rollback Gates, Provisioning §Staging NEXUS provisioning contract]
- [x] CHK038 Do release requirements distinguish CI success for the expected SHA, GHCR digest publication, Coolify webhook acceptance, a healthy running image matched to that SHA, and E2E PASS on the running revision? [Evidence Quality, Spec §FR-015 and Staging Rollout and Rollback Gates, Quickstart §Staging deployment and real-server E2E]
- [x] CHK039 Are code, publication and data rollback requirements separately defined, with immutable image identity, schema compatibility, allowed compensation and evidence that retained attempts and R2 references remain intact? [Recovery Coverage, Spec §Staging Rollout and Rollback Gates, Quickstart §Rollback]
- [x] CHK040 Can a reviewer trace each scoped requirement and exception to an acceptance case or release gate, its expected evidence and owning FG, with blocked or skipped checks classified separately from passing outcomes? [Traceability, Spec §Test Traceability and SC-006, Plan §Constitution Check]

## Notes

- Leave an item unchecked while it awaits review or a requirements correction. Record findings with the CHK ID and affected requirement.
- `$speckit-implement` reads the reviewer-owned markers. The built-in [spec quality checklist](requirements.md) has a separate lifecycle.

## Spec 006 revision

Revision review pending. Existing markers record prior review, including CHK019. The revised CHK019 review should examine Mixed authoring and Teaching-only grading/XP independently of the deferred FG09 capability.
