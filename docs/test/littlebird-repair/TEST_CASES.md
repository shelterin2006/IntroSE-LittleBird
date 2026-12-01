# Little Bird repair test cases

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

Each case has a persistent ID. Local fixture examples are synthetic. For real staging, resolve fixture identifiers at execution from the approved inventory. Record every run in [execution results](TEST_EXECUTION_RESULTS.md); the initial fields below describe generation status.

## NEXUS default oracle

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

For TC-FG03-DEFAULT-001 record the version, approved original IDs, group IDs, resource availability and observed scored count. Use the same oracle to review the read-only audit. These are expected slots, with no claims about staging bank contents.

| Slot | Part | Required source difficulty | Expected display and original item count |
| --- | --- | --- | --- |
| 1 | 1 | 3 | Photo and audio, 1 |
| 2 | 1 | 5 | Photo and audio, 1 |
| 3 | 2 | 3 | Question-response audio, 1 |
| 4 | 2 | 5 | Question-response audio, 1 |
| 5 | 3 | Known member values, maximum 5 | Complete conversation, 1 shared audio, 3 |
| 6 | 4 | Known member values, maximum 5 | Complete short talk, 1 shared audio, 3 |
| 7 | 5 | 3 | Sentence completion, 1 |
| 8 | 5 | 5 | Sentence completion, 1 |
| 9 | 6 | Known member values, maximum 5 | Full passage and required pages, all approved original items |
| 10 | 7 | Known member values, maximum 5 | Full reading group and required pages, all approved original items |

Expected graded total = 12 + Part 6 group size + Part 7 group size. Also calculate it independently from the distinct approved original IDs. Any difference, including an identical ID in two slots, fails the case. The reported staging pool of 30 is a selection input and does not set the expected graded total.

## UC-FG01 — Admin account lifecycle

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

### TC-FG01-LIST-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001 |
| Acceptance criteria | AC-13 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Seed an administrator and 21 synthetic accounts |
| Steps | Request page 1 with size 20, then request page 2 |
| Expected result | The fixture records occur once across the two pages. Responses contain only allowed account fields. Evidence excludes identities, passwords, hashes and tokens. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-CREATE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001, FR-002 |
| Acceptance criteria | AC-13 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Approved QA admin and two unique run-scoped account aliases |
| Steps | Create one learner and one admin with approved temporary credentials. Inspect the resulting roles without exporting credentials. |
| Expected result | Both accounts are created with the requested roles. The learner cannot use admin routes. The admin can perform the authorized fixture operation. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-RBAC-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001 |
| Acceptance criteria | AC-14 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Guest, learner and disabled fixture principals and a disposable target |
| Steps | For each principal, request admin list, create, role change, disable, revoke and deletion. Compare target state to its initial snapshot. |
| Expected result | Guest and disabled principals receive the applicable 401 and learner receives 403. No account, role or session changes. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-ROLE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001 |
| Acceptance criteria | AC-13,AC-14 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Public registration fixture and learner session |
| Steps | Supply an admin role at public registration and attempt direct self-promotion as the learner. |
| Expected result | No privileged account or session results. Unsupported role input is rejected under the applicable contract. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-DEMOTE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001 |
| Acceptance criteria | AC-13,AC-15 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Two enabled admins, with two sessions for the one being demoted |
| Steps | Use the unaffected admin to demote the test admin. Repeat protected calls with both old sessions. |
| Expected result | The target role becomes learner. Both stale privileged sessions fail their next protected call. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-DISABLE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001 |
| Acceptance criteria | AC-15 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Dedicated QA learner signed in in two browser profiles and an approved QA admin |
| Steps | Disable the QA learner. Use both existing sessions for a protected request and try a new login. |
| Expected result | Both old sessions lose access immediately and new sign-in is denied without disclosing account internals. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-REVOKE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001 |
| Acceptance criteria | AC-15 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | One synthetic account with two active sessions |
| Steps | Revoke sessions twice. Use each old session. Sign in again if the account remains enabled. |
| Expected result | Revocation is safe to repeat. Old sessions fail. A fresh session may be issued without changing the account role or enabled status. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-DELETE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-002 |
| Acceptance criteria | AC-15 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Disposable profile-free account with explicit retention clearance and only disposable sessions |
| Steps | Delete the fixture account and query the account and its old sessions after commit. |
| Expected result | Eligible deletion succeeds, target and disposable sessions are removed, and unrelated rows remain unchanged. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-RETAIN-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-002 |
| Acceptance criteria | AC-15 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | One retained account, one authored-content owner, and one account with a fixture attempt |
| Steps | Request deletion for each fixture. Compare dependency counts and original records. |
| Expected result | Deletion is restricted for each case. All dependencies and account records remain. The error exposes no private records. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-LAST-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001, FR-002 |
| Acceptance criteria | AC-14,AC-15 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Disposable DB with exactly two enabled admins |
| Steps | Concurrently submit two otherwise authorized mutations that would remove both admins. Count enabled admins afterward. |
| Expected result | At most one mutation commits. At least one enabled admin remains and a rejected mutation has no partial effects. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-CSRF-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001 |
| Acceptance criteria | AC-14 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Authorized admin cookie and an invalid or absent CSRF value where required |
| Steps | Submit a protected account write under the invalid CSRF condition, then compare the target record. |
| Expected result | Request is denied by existing CSRF policy. The account, sessions and roles are unchanged. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG01-LOG-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG01 |
| Requirement-ID | FR-001, FR-002 |
| Acceptance criteria | AC-13 |
| Classification | Go automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Synthetic sensitive sentinel values and captured test log sink |
| Steps | Exercise one success, one validation denial and one injected failure. Compare log and response fields against sentinels. |
| Expected result | No credentials, hashes, tokens or fixture email sentinels appear in logs. Error responses disclose no private values. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

## UC-FG02 — Lesson publishing, teaching and world placement

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

### TC-FG02-DRAFT-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-005, FR-006 |
| Acceptance criteria | AC-06,AC-08 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Draft Part 3 lesson with three original items and versioned shared audio |
| Steps | Save groups, refresh, then edit one supplied field using the current draft revision. |
| Expected result | Group order, original IDs and resource versions round-trip. Omitted draft fields remain unchanged and learner discovery excludes the draft. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-STALE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-006 |
| Acceptance criteria | AC-08 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Two editors with the same draft revision |
| Steps | Save editor A's change, then submit editor B's update using the prior revision. |
| Expected result | The second update returns a stale-version conflict. The first committed draft and unrelated fields survive. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-MIX-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-003, FR-005 |
| Acceptance criteria | AC-06 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Question-only, Teaching-only, valid Mixed, empty and independently invalid Mixed fixture drafts |
| Steps | Validate all compositions through current publication paths; corrupt one question, teaching, group or resource in separate Mixed variants and retry. |
| Expected result | Question-only, Teaching-only and valid Mixed qualify. Empty and invalid Mixed remain unpublished with actionable errors for their actual invalid content; coexistence alone is accepted. Original questions alone feed grading. This revised oracle supersedes the earlier Mixed-rejection expectation; retain earlier execution records unchanged. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-PART-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-003, FR-004 |
| Acceptance criteria | AC-05,AC-06 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Part 4 with Reading skill and a Part 4 training location |
| Steps | Validate the mismatched draft, correct the skill to Listening and check eligibility again. |
| Expected result | Mismatch fails without publication. Corrected Part and skill qualify for the matching location. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-MAP-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-004 |
| Acceptance criteria | AC-05 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Published maps zeta and alpha plus unpublished aardvark |
| Steps | Open placement selector for a Part supported by both published maps. Inspect map default and location choices. |
| Expected result | Alpha is the default, unpublished maps and wrong-Part locations are absent, and the editor must confirm a location. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-MAPNONE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-004, FR-006 |
| Acceptance criteria | AC-05 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Draft with no eligible location and a second draft whose location is archived before publication |
| Steps | Save both drafts. Request publication with each unavailable placement. |
| Expected result | Draft saves remain available, publication with placement is blocked, and prior published discovery is unchanged. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-COMPILER-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-005, FR-006 |
| Acceptance criteria | AC-08 |
| Classification | Go automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Equivalent admin and importer fixture with fixed IDs and resource versions |
| Steps | Compile Question-only, Teaching-only and valid Mixed through actual Admin service and importer entry points. Repeat with an invalid member reference and an unpublished legacy compiled draft. |
| Expected result | Valid normalized manifests agree on item order, teaching order, roles and resource versions. Both reject invalid input before exposure, and legacy drafts do not bypass current validation. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-ROLLBACK-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-004, FR-006 |
| Acceptance criteria | AC-08 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Valid Mixed draft, stale revision and fault injected after manifest compilation but before placement commit |
| Steps | Publish in the disposable DB, then read draft, manifest, prior published version, pinned attempts and discovery state. Retry without fault; separately reject a stale revision. |
| Expected result | Failed and stale requests leave no new published view or partial placement, keep draft editable, and preserve prior publication and pinned attempts. Retry creates one coherent publication. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-P3P4-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-005 |
| Acceptance criteria | AC-06 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Independent Part 3 and Part 4 sets with 3 items and one approved audio each |
| Steps | Compile both valid groups, then substitute two items or two audio resources in each. |
| Expected result | Each valid group retains three individual item IDs and one audio reference. Invalid variants fail validation. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-PASSAGE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-005, FR-006 |
| Acceptance criteria | AC-06 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Full Part 6 fixture and multi-page Part 7 fixture with fixed membership |
| Steps | Compile each full group. Remove a member, then remove a required page in separate variants. |
| Expected result | Full versions retain all members and pages in order. Every incomplete variant is rejected. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-TEACH-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-003, FR-004, FR-013 |
| Acceptance criteria | AC-07 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Approved QA teaching draft and QA learner with recorded grade and XP baseline |
| Steps | Publish Teaching-only at an isolated location and Mixed with ordered `before`, `after` and `both` teachings. Open instructional view, active graded attempt and submitted owner review; inspect attempt and progress projections. |
| Expected result | Teaching-only reader shows eligible teaching without graded attempt, score or FG04 XP. Mixed grades only original questions; phase-eligible teachings appear only with stage and authorization. Teaching-only `after` has no invented completion unlock. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG02-VOCAB-001

Historical definition retained. NOT_APPLICABLE to revised Spec 006 acceptance.

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG02 |
| Requirement-ID | FR-003, FR-013 |
| Acceptance criteria | AC-07 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Teaching reader with unavailable and successful FG09 save port fixtures |
| Steps | Present each port condition. Request save only in the available condition and delay then resolve its response. |
| Expected result | Unavailable state shows no false success. Available state reports success only after FG09 confirms. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

## UC-FG03 — NEXUS selection, version and placement

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

### TC-FG03-DEFAULT-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-007, FR-008, FR-012 |
| Acceptance criteria | AC-01,AC-02 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Approved release of the untouched default, signed slot manifest, two isolated QA personas |
| Steps | Start the default and record all ten slots using the NEXUS oracle in this document. Submit a known mixed pattern and tally original scored IDs. |
| Expected result | All ten match order, Part, source difficulty, group completeness and resource availability. Total equals the distinct selected items and 12 plus the approved Part 6 and Part 7 sizes. Outcome buckets reconcile and placement matches the agreed scoring fixture. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-DIFFICULTY-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-005, FR-007 |
| Acceptance criteria | AC-01,AC-04 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Part 1, 2 and 5 candidates at source 3 and 5 with deliberately different game levels |
| Steps | Resolve each singleton slot then repeat with null source or game-only matches. |
| Expected result | Singletons use source 3 or 5 as configured. Null or game-only matches never qualify. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-MAX-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-007, FR-008 |
| Acceptance criteria | AC-01,AC-04 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Three-member groups with source values 3/4/5, 3/4/4, 3/5/6 and 3/null/5 |
| Steps | Evaluate each against group difficulty 5 with otherwise complete resources. |
| Expected result | Only 3/4/5 qualifies. The calculated maximum must equal 5 and all members require known source values. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-COMPLETE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-005, FR-007 |
| Acceptance criteria | AC-01,AC-04 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Complete Part 6 and 7 groups at max 5 plus incomplete-member and missing-page variants |
| Steps | Resolve slots 9 and 10 under each variant. |
| Expected result | Only complete groups qualify and their original member count and resource versions are preserved. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-POOL-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-007 |
| Acceptance criteria | AC-01,AC-04 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Synthetic 30-ID pool plus bank alternatives, including a tie and an overlapping candidate |
| Steps | Resolve all slots twice with permuted candidate input order. |
| Expected result | Selection maximizes full reuse from the verified pool, applies stable ties, fills remaining eligible slots from the bank, and repeats with identical distinct membership. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-AUDIT-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-007, FR-015 |
| Acceptance criteria | AC-01,AC-04 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Approved read-only identity, current provenance and authorized bank scope |
| Steps | Confirm database name and read-only status, then run the audit and compare its slot evidence to the approved target matrix. |
| Expected result | Only allowed identifiers and metadata are recorded. Coverage is classified as covered, missing or unknown. No writes occur. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-UNKNOWN-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-007, FR-008 |
| Acceptance criteria | AC-04 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Audit fixture with unreadable provenance and another with a verified uncovered slot |
| Steps | Run read-only evaluation and attempt to generate an eligible apply plan for each incomplete input. |
| Expected result | Unknown is distinct from verified missing. Neither input can publish an incomplete form or silently invent a candidate. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-NOOP-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-007, FR-008, FR-015 |
| Acceptance criteria | AC-01,AC-04 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Full reusable bank and correct published default, plus variant with absent default record |
| Steps | Dry-run both cases. Apply only against disposable fixtures and repeat. |
| Expected result | Existing correct default produces no writes. Missing default produces only separately authorized form records. No bank or media writes occur. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-VERSION-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-006, FR-008, FR-012 |
| Acceptance criteria | AC-03 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Published revision A, active A attempt, approved revision B draft |
| Steps | Publish B, start a new attempt, then resume and submit A. |
| Expected result | New attempts pin B. Existing attempt retains A item order, resources, grade mapping and form version. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-INVALID-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-007, FR-008 |
| Acceptance criteria | AC-04 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Valid revision A and draft B containing a duplicate original or missing required media |
| Steps | Attempt to publish each invalid B draft. Resolve current form afterward. |
| Expected result | Publication is rejected with actionable validation. A remains the sole current revision and existing attempts remain readable. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-STALESTART-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-008, FR-009, FR-012 |
| Acceptance criteria | AC-03,AC-09 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Preflight for current A followed by publication of B |
| Steps | Submit prepared Start with A reference, then request fresh preparation and use B. |
| Expected result | Stale Start returns the version conflict and creates no attempt. Fresh Start pins B. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG03-PLACEMENT-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG03 |
| Requirement-ID | FR-008, FR-012 |
| Acceptance criteria | AC-02,AC-03 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Diagnostic fixture with known mixed outcomes and one transient placement write failure |
| Steps | Submit with the fault, inspect result and profile state, then retry and submit again. |
| Expected result | Fault commits neither final grade nor placement. Retry commits one FG04 result and one FG03 placement. Profile reflects it and repeat returns the same result. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

## UC-FG04 — TOEIC delivery, answers and media

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

### TC-FG04-P01-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-009, FR-010, FR-011 |
| Acceptance criteria | AC-09,AC-10,AC-11 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Part 1 synthetic photo, four choices and audio |
| Steps | Prepare media, start, inspect photo and answer order, then use accessible Play from the keyboard. |
| Expected result | Photo is left and answers right at desktop width, Play is under the image with an accessible name, and narrow layout remains usable. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-P02-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-010, FR-011 |
| Acceptance criteria | AC-10,AC-11 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Part 2 audio and exactly three choices |
| Steps | Inspect at desktop and narrow widths and move keyboard focus through the controls. |
| Expected result | Play and three choices share one row when space permits. Reflow retains all controls and logical keyboard order. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-P03-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-005, FR-010, FR-011, FR-012 |
| Acceptance criteria | AC-06,AC-10,AC-11,AC-12 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Part 3 fixture with three original IDs, distinct choices and a single audio version |
| Steps | Open one conversation display, inspect controls, select different options for each item and reload with confirmed results. |
| Expected result | One scrollable display and one player serve all three items. Three independent selections are restored against original IDs. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-P04-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-005, FR-010, FR-011, FR-012 |
| Acceptance criteria | AC-06,AC-10,AC-11,AC-12 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Part 4 short-talk fixture with three original IDs and one shared audio |
| Steps | Start audio once, answer Q2 then Q1 then Q3, change only Q2 and review the three confirmed selection states. |
| Expected result | One group player serves the three items. Out-of-order answers and replacement of one selection leave the other two unchanged. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-P05-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-009, FR-011, FR-014 |
| Acceptance criteria | AC-09,AC-11 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Versioned legacy Part 5 fixture and baseline renderer snapshot |
| Steps | Open the zero-media activity, select and change an answer, then compare behavior against the recorded baseline. |
| Expected result | Readiness is immediate. Existing sentence-completion layout, option behavior and scoring inputs are preserved apart from common changes. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-P06-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-005, FR-011, FR-012 |
| Acceptance criteria | AC-06,AC-11,AC-12 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Complete Part 6 group with images, original item IDs and private OCR |
| Steps | Open the group. Use keyboard zoom and Escape, then answer across group members. |
| Expected result | Image and answer layout keeps all members. OCR stays out of the active view. Zoom has an accessible name and focus returns to the trigger. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-P07-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-005, FR-011, FR-012 |
| Acceptance criteria | AC-06,AC-11,AC-12 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Complete multi-page Part 7 group with source page order |
| Steps | Inspect page order and all choices. Zoom the second page and dismiss it. Repeat at narrow width. |
| Expected result | Every required page appears in order. Zoom retains the intended page, returns focus and leaves independent answers unchanged. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-MEDIA-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-009 |
| Acceptance criteria | AC-09 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Two required image/audio versions plus a duplicate reference to the audio |
| Steps | Return metadata only, then partial bytes, then full usable resources. Fail one fetch and retry. |
| Expected result | Start stays disabled for metadata, partial and failed resources. Shared media counts once. Retry retains usable unchanged bytes and unlocks Start only when complete. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-QUOTA-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-009 |
| Acceptance criteria | AC-09 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Policy fixtures at asset/total limits and one byte above, plus controllable clocks |
| Steps | Exercise exact and over-limit values, request and total timeout, and concurrency saturation. |
| Expected result | Configured ceilings bound active transfers. Exceeding a limit or timeout leaves preparation not ready with a retry or return path. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-EXPIRY-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-008, FR-009 |
| Acceptance criteria | AC-09 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Expired descriptor, retained valid blob and a replacement resource version |
| Steps | Expire the link before complete fetch. Retry through authorized preparation. Replace the version then simulate eviction. |
| Expected result | Retry obtains fresh authorized metadata for the same version. Valid matching bytes can be reused. Replacement or eviction invalidates affected readiness. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-INTERRUPT-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-010, FR-012 |
| Acceptance criteria | AC-10,AC-12 |
| Classification | TypeScript automation |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Restricted group player, simulated failure before start and interruption after confirmed start |
| Steps | Fail initial playback, retry successfully, interrupt the started playback, change group and reload the same tab. |
| Expected result | Pre-start failure offers retry. After confirmed start no pause, resume or replay control is offered. The consumed state persists where supported and confirmed answers survive. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-FG04-GRADE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-FG04 |
| Requirement-ID | FR-012 |
| Acceptance criteria | AC-02,AC-12 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | One grouped attempt with one correct, one incorrect and one unanswered item |
| Steps | Save two answers, submit twice and attempt a post-submit write. |
| Expected result | Result totals reconcile as 3=1+1+1. Each original item is scored once, duplicate submit returns the same result and the finalized attempt cannot change. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

## UC-INT — Integration, staging security, history and recovery

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

### TC-INT-CORS-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-009, FR-015 |
| Acceptance criteria | AC-09 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Staging app origin and a dedicated approved versioned R2 fixture URL |
| Steps | Capture origin response, applicable preflight/range exchange, browser GET MIME and headers. Repeat the fetch and observe cache/version behavior. |
| Expected result | CORS allows the approved workflow, MIME matches the playable asset, complete bytes are usable and same-version cache behavior is distinguishable from version replacement. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-MEDIAFAIL-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-009, FR-015 |
| Acceptance criteria | AC-09 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Isolated browser profile and approved staging fixture media; browser-side response controls |
| Steps | Simulate CORS rejection and bad MIME separately without changing bucket settings. Restore correct response and retry. |
| Expected result | Each failure prevents ready status with actionable feedback. Correct media becomes ready after validation, without editing shared objects or server settings. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-DISCLOSE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-009, FR-012 |
| Acceptance criteria | AC-09,AC-12 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Two QA learners, valid Mixed lesson with before/after/both teachings, one unsubmitted attempt and distinctive nested secret markers in protected review fixture |
| Steps | Recursively inspect serialized preparation, instructional, active-attempt and submitted-review JSON. Request direct resource bytes before submit and as a foreign owner, then as submitted owner; repeat under assessment restrictions. |
| Expected result | Keys, correctness, explanations, protected transcripts, review-only media and nested private markers are absent before authorization. Teaching phase alone never grants active-attempt or direct-byte access. Foreign access is denied. Only eligible submitted-owner review gains authorized protected content; public projection preserves prompts, options and allowed resources without mutating the private manifest. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-HISTORY-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-006, FR-012, FR-014 |
| Acceptance criteria | AC-03,AC-12 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Existing Question-only and pinned attempts, plus current compiled importer fixtures. |
| Steps | Decode historical envelopes without rewriting them. Read history using baseline and candidate contracts. Capture fetched bytes or SHA-256 of a pinned resource, publish a different resource revision, restart candidate and resume/review the old attempt. Fetch both versions through authorized paths and compare the old response bytes or digest with the pre-replacement baseline. |
| Expected result | Existing pinned attempts retain original IDs, resource versions, private keys, byte identity and grade semantics. Historical Mixed compatibility is not applicable. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-ISOLATE-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-007, FR-014, FR-015 |
| Acceptance criteria | AC-04 |
| Classification | Go automation |
| Target environment | Unit/local |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Synthetic wrong DB names, missing staging config and production-looking media origins; no production endpoints |
| Steps | Exercise staging environment validation with each invalid config using fakes that record calls. |
| Expected result | Mismatch fails before mutable DB or storage operations. Evidence and messages omit credentials and direct production operations are never attempted. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-SCHEMA-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-014, FR-015 |
| Acceptance criteria | Delivery gate |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Authorized read-only catalog and ledger access plus reviewed candidate image inventory |
| Steps | Locally run the pinned V6 guard and compare database paths against `65c3bed66133c67f694c3450042f2eb98c2fc37a`, merge-base, staged, unstaged and untracked files. Separately, under authorized staging release gate, compare catalog to v6 + 0016 reference and candidate migrations to applied names; obtain before/after fingerprints. |
| Expected result | Local guard and every database diff are clean. For staging, catalog parity and unchanged ledger/schema are required; any unexpected diff or pending startup migration blocks rollout. Local results alone do not establish staging PASS. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-DML-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-007, FR-008, FR-015 |
| Acceptance criteria | AC-04 |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Separately authorized isolated fixture set, signed plan, verified shortage and rollback receipt location |
| Steps | Dry-run, inspect before IDs, apply once and rerun. Preview and apply approved compensation for the isolated rows. |
| Expected result | Only approved rows change. Reapply is no-op, receipt records before/after IDs, compensation leaves retained publications and attempts intact. If prerequisites are unavailable, record BLOCKED. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-DRIFT-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-007, FR-008, FR-015 |
| Acceptance criteria | AC-04 |
| Classification | Go automation |
| Target environment | Local integration |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Disposable DB with reviewed plan fingerprint and a subsequently changed fixture |
| Steps | Simulate apply after drift, then inject a failure mid-transaction on a fresh plan. |
| Expected result | Drift rejects before mutation. Mid-transaction failure leaves no partial new form, refs or fixture writes. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-R2CLEAN-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-009, FR-014, FR-015 |
| Acceptance criteria | Delivery gate |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Approved exact test key inventory with one unreferenced key and one pinned by a retained fixture |
| Steps | Simulate upload success with draft-record failure and record the exact orphan candidate. Reconcile unknown commits and in-flight work. Check all draft, published, archived and attempt references. Only with separate approval remove an exact, confirmed abandoned test key. Fetch the retained media and compare its bytes or SHA-256 to baseline. |
| Expected result | Only the run-owned unreferenced key is removed. Pinned and unrelated assets are retained with matching bytes or hash. Referenced, in-flight or uncertain objects are never removed. Record retained keys and reasons in the receipt. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-CI-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-014, FR-015 |
| Acceptance criteria | Delivery gate |
| Classification | Manual evidence review |
| Target environment | CI |
| Prerequisites | Active feature build and an isolated fixture/test environment. Apply any additional fixture condition below. |
| Non-secret test data | Reviewed staging PR, expected SHA and linked workflow runs |
| Steps | Review required checks and job details for the SHA, including skipped suites. Record GHCR push digest and webhook receipt separately when available. |
| Expected result | Each evidence stage records its own outcome. Missing, skipped or mismatched checks are not recorded as passing and webhook receipt does not certify deployment. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-DEPLOY-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-015 |
| Acceptance criteria | Delivery gate |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Approved expected Git SHA, GHCR digest, staging deployment record and sanitized operator view |
| Steps | Compare running image digest and OCI revision, inspect container health, both health routes, and one authenticated DB-backed read. Run the staging journeys listed in STAGING_VERIFICATION.md. |
| Expected result | Running identity matches expected revision and image, health and authenticated evidence are present, and each journey has explicit outcome. A mismatched image, static fallback or skipped E2E cannot satisfy release. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

### TC-INT-ROLLBACK-001

| Field | Definition |
| --- | --- |
| UC-ID | UC-INT |
| Requirement-ID | FR-006, FR-014, FR-015 |
| Acceptance criteria | AC-03,AC-12; Delivery gate |
| Classification | Manual |
| Target environment | Real staging server |
| Prerequisites | Active feature build and authorized staging window and isolated fixtures. Apply any additional fixture condition below. |
| Non-secret test data | Authorized rollback window or dedicated equivalent staging instance, compatible previous digest and scoped fixture receipts |
| Steps | Confirm schema parity and no pending migrations. Restore the approved prior digest only in the agreed window. Recheck digest, authenticated health, compatible history and retained media. |
| Expected result | Rollback evidence identifies the restored immutable image and successful scoped smoke checks. No schema, shared historic data or production changes occur. If rehearsal authorization is missing, record BLOCKED. |
| Actual result | NOT_RUN |
| Timestamp | Pending |
| Commit SHA | Pending |
| CI URL | Pending |
| Deployment / image ID | Pending |
| Evidence path | Pending |
| Bug ID | Pending |

## Phase D regression cases

Performed by: Codex | Reviewed by: Pending independent review | Edited by: Codex

### TC-FG02-LEGACYSTART-001

- **Status** · NOT_RUN
- **Traceability** · T023 / FR-003, FR-014
- **Method** · Go unit and V6 integration
- **Scenario and expected result** · Call legacy lesson, legacy diagnostic (each input position) and prepared Start with published teaching-only content. Verify each error envelope points to the reader, no attempt/result/XP mutation, no legacy discovery entry, and valid question-only and existing pinned attempts.

### TC-FG02-ASSETBIND-001

- **Status** · NOT_RUN
- **Traceability** · T029, T024, T036 / FR-005, FR-006, FR-009, FR-012
- **Method** · Go and TypeScript companion tests with a fake provider, plus authorized isolated storage integration after T036
- **Scenario and expected result** · Select authorized existing media and register new immutable media in the editor. Bind one shared audio asset for Parts 3/4 and ordered complete pages for Parts 6/7. Verify unchanged original membership. Repeat for unauthorized, missing, stale, invalid and unavailable versions. Publication leaves draft editable and previous publication and attempt bytes intact.
- **Provenance and upload** · Use original, appropriately licensed or otherwise authorized fixture media. Submit trimmed credit, an allowed rights basis and affirmative attestation. Verify the server records the active administrator and timestamp. Reject absent or invalid provenance, forged identity, revoked authority, wrong draft and stale revision. Verify invalid provenance never reaches storage and upload collision or digest mismatch never overwrites bytes or registers an asset.
- **Private delivery** · Verify authorized preflight and pinned attempt byte reads, denial for wrong owner/version, withheld review media before submission, and historical response byte equality or SHA-256 match after replacing the publication with different media bytes. Verify live registration remains disabled without T036 evidence.

### TC-FG03-DRAFTLOCK-001

- **Status** · NOT_RUN
- **Traceability** · T014 / FR-008, FR-012
- **Method** · Go and TypeScript unit plus concurrent PostgreSQL integration
- **Scenario and expected result** · Use two editors with the same token. First valid edit advances it. Second gets 409 with latest information and no reference drift. Race same-draft publication and different drafts against the same expected current, including initial null. One wins atomically, loser remains editable where applicable, prior version archives, new Start uses winner, pinned attempts still resolve. Confirm explicit review and retry.

### TC-FG03-DIAGSTORE-001

- **Status** · NOT_RUN
- **Traceability** · T015 / FR-008, FR-012, FR-014
- **Method** · Go unit plus V6 integration
- **Scenario and expected result** · Assert diagnostic kind and no test-only rows. Include complete groups and reject duplicate originals. Reconcile correct, incorrect answered and unanswered totals, including the expected 12 plus both full passage groups. Retry and race submissions, inject placement write failure and verify rollback, then verify old attempts remain valid.

### TC-FG04-TEARDOWN-001

- **Status** · NOT_RUN
- **Traceability** · T009 / FR-009, FR-010
- **Method** · TypeScript unit and browser fixture
- **Scenario and expected result** · Abort partial transfer on cancel, leave, unmount and target or revision replacement. Deliver old completion late and verify no newer ready state mutation. Expire authorization, retry, and verify owned URLs are revoked only after the final consumer releases them.

### TC-INT-RELEASEHOLD-001

- **Status** · NOT_RUN
- **Traceability** · T032, T033, T026 / FR-014, FR-015
- **Method** · Release-control verification
- **Scenario and expected result** · Withhold approval or vary SHA, digest, database identity, ledger, pending SQL or recovery receipt. Verify integration and webhook remain held at their respective boundaries. Supply approved matching evidence and verify only the authorized candidate can proceed.

### TC-INT-RECOVERYFAIL-001

- **Status** · NOT_RUN
- **Traceability** · T032, T028 / FR-014, FR-015
- **Method** · Isolated release rehearsal
- **Scenario and expected result** · Record compatible known-good immutable image and approved compensation before rollout. Independently simulate wrong running identity, failed backend health and failed or blocked E2E. Verify authorized recovery can execute with no PASS, and retained attempts and resources remain intact.

### TC-FG06-SECTOR-001

- **Status** · NOT_RUN
- **Traceability** · T021 / T024 / T031 · FR-003, FR-004, FR-009, FR-014, SC-002
- **Method** · Go and TypeScript companion units plus T035-gated V6 integration.
- **Scenario and expected result** · Seed an eligible published teaching placement, an eligible question placement, an unplaced or archived lesson, a wrong-Part location and a learner lacking applicable eligibility. Verify the existing sector layout displays only eligible placements in order. Teaching opens its reader with no graded attempt writes. Questions open preparation before Start. Try direct reader, preflight and Start URLs with a missing, stale or forged placement ID, wrong role and ineligible learner. The server denies access when no eligible placement applies. A previously started owned attempt can still resume or review its pinned version after placement withdrawal. Keep legacy unplaced question routes compatible.

## Revised regression cases

| Case | Owner / criterion | Expected result |
| --- | --- | --- |
| TC-FG02-LEGACY-PUBLISH-001 | FG02 / AC-06 | Flat Part 5 without metadata writes a canonical manifest. Missing explicit metadata on other graded drafts returns a field error. |
| TC-FG02-SOURCE-001 | FG02 / AC-06 | Persist authentic ordinal and difficulty pair. Missing difficulty stays null on creation. Test tips only with verified source shape. Equivalent retry retains identity and a changed published import leaves snapshots unchanged. |
| TC-FG04-TEACH-STAGE-001 | FG04 / AC-07/09 | Serialize authorized instruction and submitted-owner review. Deny teaching in active assessments, cross-owner requests and unauthorized placements. Check direct resource bytes, nested secrets, and authorized Teaching-only after access. |
