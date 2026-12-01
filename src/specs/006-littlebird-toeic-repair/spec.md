# Feature Specification: Little Bird TOEIC Repair

**Feature Branch**: `feat/littlebird-toeic-repair`

**Created**: 2026-12-01

**Status**: Draft

**Input**: Repair account administration, lesson authoring and delivery, and the NEXUS placement assessment under the existing feature group contracts.

## Clarifications

### Session 2026-12-01

- **Approved V6 lesson composition correction.** Option A preserves Unified Database V6 without changing migrations or automatic initialization. A lesson may contain valid questions, valid teachings, or both; a lesson with neither cannot publish. Questions and teachings are separate ordered collections owned by the lesson. Teachings inherit its Part, skill, lifecycle and publication version rather than having independent values. The presence of both content types is not itself a validation error. This decision supersedes the earlier single-kind wording in this feature.
- **Cross-feature traceability.** FG02 FR-004 is revised in place to the same Option A composition rule; question-specific validation still applies whenever questions exist. Repair FR-003/005 and AC-06 govern its current compiler and publication integration, while FG02's authorization, lifecycle and historical protection remain in force.
- **Teaching phase and disclosure.** Authorized Lesson detail includes all Teaching-only sections and before/both Mixed sections. Assessed responses retain existing disclosure restrictions.
- **Open completion decision.** Existing specifications do not define a separate durable completion event for a Teaching-only lesson. The reader must not create a graded attempt, score, grading-derived XP or invented reward. Whether an existing non-graded learning completion record should be written requires an explicit decision before that behavior is implemented.
- **Teaching-only phase interaction.** Authorized readers can open every section without an assessment or completion event.

- Q: How is Teaching-only delivered? ? A: The existing authorized Lesson detail and study page read its instructional sections. Graded Starts reject it.

- Q: How should content administrators add shared audio or ordered passage pages to a lesson draft? → A: Authorized content administrators can select existing media or register authorized new assets directly in the lesson draft editor, then bind the resource ID and version. Invalid assets block publication and leave the draft editable and the prior publication accessible.
- Q: What should happen when two administrators edit or publish the same NEXUS draft from the same starting revision? → A: Require a matching draft revision token on each edit or publication. Return HTTP 409 Conflict with latest revision information for stale requests. Exactly one valid concurrent publication from the same revision succeeds atomically, and existing attempts keep their pinned revisions.
- Q: What should happen if two administrators publish different NEXUS drafts that were both prepared against the same current published version? → A: Only one publication succeeds. The other receives HTTP 409 Conflict and keeps its editable draft. The administrator must refresh, review the newly current version, and explicitly retry.
- **Difficulty and grouping.** The existing 0016 columns own source difficulty and its provenance. Game Question Level stays in the FG04 manifest. Group difficulty is computed for selection. Display groups carry order and shared resources, and each original item remains independently graded.
- **NEXUS candidate coverage.** The ten target slots are specified. The actual 30-question pool, its overlap with the bank, and per-slot shortages remain unverified. Use the staged selection and evidence gates in FR-007.
- **Media readiness.** Readiness follows the version and usable bytes in the active browser. Scope media discovery to the authorized learner and published activity. Only learner-visible assets can use public R2 URLs. FR-009 defines cache, expiry, retry and browser failure behavior.
- **Listening interruptions.** Permit retry before first playback begins, then consume the play for that group. Preserve the consumed state across same-tab reload on a best-effort basis and preserve confirmed answers on server resume. The server enforces access and grading. Playback counts remain browser-local.
- **Assessment and placement.** Publish one immutable form revision at a time and pin its identity in the FG04 diagnostic snapshot. Preserve the existing FG03 placement result and profile read path. World placement remains a separate FG06 relationship.
- **Draft persistence.** Reuse existing lesson manifest JSONB and teaching entities for draft authoring, with published-only learner reads and explicit publish validation. Use the assessment form's draft JSONB and question references for NEXUS authoring.
- **Administration and world placement.** Enforce account permissions and retention on the server. Choose the first eligible published map by slug, and validate the location at publish time.
- **Staging evidence.** Scope mutable QA to authorized fixtures and retain evidence for GitHub checks, registry publication, webhook receipt, running image and real-server E2E separately.

## User Scenarios & Testing

### User Story 1 - Take the NEXUS placement assessment (Priority: P1)

A learner can complete the published default NEXUS assessment as soon as it is released and receive a placement based on every original question. A content administrator can publish a revised selection for new attempts.

**Why this priority**: The first placement determines the learner's starting guidance.

**Independent Test**: Start the default before any admin edit, submit a controlled mixture of answers, then revise the form and compare attempts started before and after publication.

1. **AC-01** Given a released default and no admin edits, when a learner starts NEXUS, then the ten groups appear in the specified order with the exact Part, source difficulty and resource requirements below.
2. **AC-02** Given a group with correct, incorrect and unanswered members, when the learner submits, then each original question contributes one outcome and FG03 derives placement from the FG04 result.
3. **AC-03** Given an active attempt, when an admin publishes a change to selection, order or quantity, then new attempts use the new version and the original attempt resumes, submits and reviews against its original version.
4. **AC-04** Given a missing item, unknown source difficulty, incomplete group or missing required resource, when an admin validates the form, then publication is rejected with an actionable reason and the current published version stays available.

### User Story 2 - Author and place a lesson (Priority: P1)

A content administrator can publish a question-only, teaching-only or mixed lesson in an eligible world location so learners can find the right material.

**Why this priority**: All valid lesson compositions need predictable publication and delivery before learners can use them.

**Independent Test**: Create and place question-only, teaching-only and mixed lessons, publish equivalent approved Admin and importer content, and open the results with a learner account. Reject empty content and a mixed draft with an independently invalid question, teaching or resource.

1. **AC-05** Given one valid TOEIC Part and its matching skill, when an admin chooses a location, then the first eligible map is preselected and only eligible locations for that Part are available. If none exists, the draft can be saved and publication with placement is blocked.
2. **AC-06** Given a valid Part 3 or Part 4 group, when it is published alone or with teachings, then the learner sees three independent questions with one shared audio resource. Valid question-only, teaching-only and mixed lessons publish; empty lessons and lessons with an invalid group, teaching or required resource are rejected with the actual field error.
3. **AC-07** Authorized learners can read all Teaching-only sections and the before/both sections of a Mixed lesson. Teaching generates no attempts, grades, scores or XP. Assessed payloads retain their existing disclosure restrictions.
4. **AC-08** Given equivalent Admin, importer and supported draft inputs, when each is validated for publication, then all obey the same question, teaching, group, resource and manifest rules. Publication reads authoritative persisted content, preserves identity, version and order, and atomically exposes only a complete valid manifest. A failed publication leaves the editable draft and prior publication unchanged.

### User Story 3 - Prepare and answer a lesson or assessment (Priority: P1)

A learner can load all required media, work through Part-specific screens, and submit answers with clear feedback about readiness and save state.

**Why this priority**: Media interruptions and early disclosure undermine fair practice and assessment.

**Independent Test**: Complete representative flows for Parts 1–7 with keyboard and pointer, including failed media loading, retry, reload and submission.

1. **AC-09** Given one required image or audio item remains incomplete, when the learner views preparation status, then Start stays unavailable and progress identifies remaining work. A failed resource offers retry and Start becomes available only after every required resource is usable.
2. **AC-10** Given an active listening group, when its first playback starts, then the ordinary UI offers no pause, resume or replay controls and navigation within that attempt view does not reset the shared controller.
3. **AC-11** Given representative content for every Part, when the learner answers, then the Part-specific layouts below retain independent selections and support keyboard operation, narrow layouts and zoom where required.
4. **AC-12** Given an unsubmitted or foreign attempt, when questions, related resources or review are requested, then protected answers and explanations are withheld. Confirmed answers survive supported reload and resumption. Repeated submission returns the same finalized result.

### User Story 4 - Manage accounts securely (Priority: P1)

An authorized administrator can manage learner and admin accounts while preserving valid history.

**Why this priority**: This feature grants sensitive capabilities that require explicit server-side controls.

**Independent Test**: Exercise account management with guest, learner, authorized admin and disabled identities against controlled accounts with and without dependent records.

1. **AC-13** Given an authorized administrator, when they list accounts, create a learner or admin, or change an eligible role, then the allowed change is reflected in subsequent access decisions and no credentials or PII appear in logs.
2. **AC-14** Given a guest, learner or disabled account, when it requests account management or attempts to assign itself a privileged role, then access is denied and no account or session changes.
3. **AC-15** Given an active session, when its account is disabled or its sessions are revoked, then the old session cannot perform the next protected operation. Given retention requirements or dependent records, when deletion is requested, then the account and history are preserved and a restriction is reported.

### Edge Cases

- A source difficulty of 1 or 6 is valid data. Null is unknown. A group with any unknown member cannot qualify for the default. A maximum of 4 or 6 fails a required group maximum of 5, even when some members have difficulty 5.
- Duplicate membership, a broken shared audio link, a missing passage page, and simultaneous publication of different versions must never expose an ambiguous current form.
- The required image layout applies to newly published and newly selected Part 6/7 material. Where a historical version lacks a passage image, retain the original accessible review or resume presentation and keep its answers and grade intact. Report legacy content that cannot meet the image rule before selecting it for the repaired flow.
- A location archived after draft selection must be rejected when revalidated. A rejected placement cannot make a lesson discoverable there.
- A failed save retains confirmed answers and clearly identifies unsaved changes. A failed submission leaves a retryable attempt and cannot create a second result or award.
- If playback cannot start, report the failure and allow the initial start to be retried. After playback starts, an interruption consumes that play. On same-tab refresh, restore the consumed marker when available, stop any interrupted playback, and resume the attempt with confirmed answers. If browser state is lost or a new context opens, repeat playback may be possible. Durable playback enforcement across sessions is outside this release.
- The final enabled administrator cannot be disabled, removed or demoted through account management. Failed or concurrent changes preserve at least one enabled administrator.

## Requirements

### Functional Requirements

- **FR-001 (FG01)**: Enforce server-side administrator authorization for account listing, learner/admin creation, role changes, disabling, session revocation and eligible deletion. Public registration retains its learner role. Revalidate authority on each protected operation and invalidate stale privileged sessions after role changes.
- **FR-002 (FG01)**: Apply dependency and retention checks before permanent deletion. Permit deletion only when both permit it, preserve historical references otherwise, and provide a clear restriction without exposing private records. Restrict listing to the account information required for administration. Exclude passwords, tokens and PII from logs.
- **FR-003 (FG02)**: Require one Part and matching skill. Permit Question-only (at least one valid question), Teaching-only (at least one valid teaching), and Mixed (at least one valid question and one valid teaching) publication. Reject a lesson with neither valid collection and report each invalid question, teaching, group or resource on its own merits; the coexistence of questions and teachings is valid. Support vocabulary, grammar, tips/tricks, strategy and examples. Questions and teachings belong to the same lesson and have separate ordered positions. Teaching inherits the lesson's Part, skill, status and version, with no independent classification or exclusive database lesson type. Teaching content itself generates no grading or FG04 XP.
- **FR-003 / FR-014 compatibility:** Teaching-only lessons open through the existing Lesson detail without a graded attempt. Mixed retains independent question grading. Preserve existing Question-only behavior and pinned attempt snapshots.
- **FR-003 teaching phases and disclosure:** Keep before/after/both as section metadata. Show all sections on Teaching-only Lesson detail and before/both for Mixed instruction. Keep teaching out of active assessed responses and preserve resource authorization.
- **FR-004 (FG02 / FG06)**: Let admins select a compatible published training location in an eligible published map. Preselect the first map with at least one compatible location in deterministic slug order. Recheck eligibility on publish. FG06 owns placement changes and world discovery.
- **FR-005 (FG02)**: Validate independent question identity, ordering, choices and resources, and independently validate teaching identity, kind, title, body, order and display phase when teachings are present. Part 3/4 groups have three independent questions and exactly one playable shared audio resource. Part 6/7 preserves complete passage membership and all required images. Use one shared publication compiler and validation policy for importer, Admin and supported draft publication, including valid Mixed lessons. Read authoritative persisted question and teaching content; never guess unavailable group membership, resource identity/version or page order.
- **FR-006 (FG02 / FG03 / FG04)**: Publish validated, controlled versions. Author edits in drafts and switch to a new published version only when the full revision is ready. Preserve original published question IDs, ordering, resource references, grading inputs and historical outcomes where attempts already reference them. If a replacement question is needed, give it a distinct identity and retain the original. Publication or archival cannot change in-flight or submitted attempt snapshots.
- **FR-005 / FR-006 media authoring:** In the lesson draft editor, allow authorized content administrators to select existing media or register authorized new assets and bind the resulting resource ID and version as shared audio for Parts 3–4 or ordered passage pages for Parts 6–7. Preserve complete question-group membership. Missing, unauthorized, invalid, unavailable, or stale assets block publication. The draft remains editable and the previous publication remains accessible.
- **FR-005 / FR-006 media scope:** Reuse existing Unified V6 schema, media storage and authorized resource mechanisms. Preserve immutable published references and historical attempts without overwriting media they reference. Schema and migrations are frozen, and `attempt_resources` remains scoped to attempts. Standalone media management is out of scope. If existing storage cannot support registration and versioning, record the database or infrastructure dependency. Physical persistence, uploads, resource identity generation, transactions and HTTP contracts belong in Phase C.
- **FR-005 / FR-006 media provenance:** For new registrations, require a short source credit and an explicit usage-rights attestation by an authenticated, authorized content administrator. Record whether the material is original, appropriately licensed, or otherwise authorized for the proposed Little Bird use. Use only materials from those categories for demonstrations and tests. Publication validates the recorded provenance and draft authorization alongside all existing media checks. Automated copyright verification, external verification services and formal license management are outside MVP scope. Preserve existing authorized historical media and its immutable references.
- **FR-007 (FG03)**: Make the default below available on release without an admin edit. Select eligible existing questions and complete groups from the verified current 30-question selection first, then from the authorized staging bank. Use stable selection order when multiple candidates qualify and record selected IDs, Parts, difficulty, group IDs and resource availability. If verified bank coverage is insufficient, plan separately reviewed, idempotent, transaction-scoped fixture or bank writes. If coverage is sufficient and the default form is missing, separately approved form-only publication may create the form, manifest and question references without changing the bank. Do not invent IDs, relabel difficulty to meet quotas, or overwrite existing questions, media or attempts.
- **FR-008 (FG03 / FG04)**: Allow an authorized administrator to change form quantity, order and selection in a draft and publish validated versions. Initial-default counts and order apply to the initial default. Later releases retain complete groups, valid resources, independent grading and the Listening/Reading evidence needed for placement. FG04 owns attempt creation, accepted answers, grading and results, with FG03 interpreting the finalized result for placement.
- **FR-008 draft concurrency:** Each NEXUS draft exposes a revision token distinct from its published form version. Every edit and publish requires a matching token. Stale requests return HTTP 409 Conflict with latest revision information for the authorized editor to refresh and review before retrying, without changing accepted data or question references. Of concurrent valid publication requests for the same starting revision, exactly one succeeds. Publication is atomic and existing attempts retain their pinned assessment revisions.
- **FR-008 draft concurrency constraints and verification:** Use existing persisted fields or a deterministic draft-content revision token with transactional row locking. Keep the PostgreSQL schema and migrations unchanged. Require companion unit tests for edit and publish rules, plus integration coverage for stale edits, simultaneous publication, and historical attempt integrity.
- **FR-008 competing publications:** Each draft records the current published version it was based on, or the absence of a current version for initial publication. Within one database transaction, use row-level locking to serialize competing publications and verify both the draft revision token and expected current published version. Exactly one valid publication can succeed from the same expected current version. A stale-version request returns HTTP 409 Conflict and leaves its draft intact and editable. Before explicitly retrying against the newly current version, the administrator must refresh and review it. Never automatically replace the winning publication. Archive the prior publication in the winning transaction. New Starts use the single current published revision, and existing attempts retain their pinned revisions and snapshots. Require companion unit tests and concurrent integration tests for competing publications, stale-version rejection, draft preservation and attempt-version consistency. Use the existing schema. If it cannot reliably enforce these checks, report the limitation during planning.
- **FR-009 (FG04)**: Before Start, resolve the required media for the pinned lesson or form version and show completed unique resources out of total required resources. An image counts after complete fetch and successful decoding. Audio counts after complete fetch and confirmation it can play. Shared media counts once. Partial transfer, a received URL, or metadata alone does not count. A zero-media activity is ready immediately. Retry failed resources without losing confirmed readiness for unchanged successful resources. If content changes before Start, revalidate the version and readiness.
- **FR-010 (FG04)**: Use one icon-only Play control with an accessible name per listening group. After playback starts, ordinary UI offers no Pause, Resume or Replay. Retain that state through navigation within the active attempt view. Document client enforcement limits and distinguish a playback interruption from an answer save failure.
- **FR-011 (FG04)**: Apply the Part layout below, keyboard navigation, visible focus, meaningful labels and status messages, and responsive two-column layouts that stack when necessary. Use clear cyberpunk copy such as “Initialize Signal” for Start, “Jack In Answer” for answering and “Signal Secured” only once a save is confirmed.
- **FR-012 (FG04)**: Save and resume by owner, attempt, original question and choice. Protect answers, explanations and restricted resources until authorized review. Finalization grades each original question independently and remains consistent across retries, concurrent submits and content revisions.
- **FR-013 (retired)**: Vocabulary saving is owned by FG09 and deferred from Repair acceptance. Preserve existing supported behavior.
- **FR-014 (Compatibility)**: Preserve staging Go/React API behavior for existing callers, including request and response shapes, access rules and errors. Existing content and historical attempts must remain readable with their original semantics. Introduce no DDL, migrations or changes to unified v6 and migration 0016. Preserve FG01 identity, FG02 content and publication, FG03 onboarding and placement selection, FG04 delivery and grading, FG06 world placements, and FG09 vocabulary ownership. Request cross-group operations through the owning contract.
- **FR-015 (Delivery)**: Verify through reviewed PRs targeting staging, required CI and real staging integration for the deployed SHA. Record failed, skipped and blocked checks accurately and attach defect evidence. Keep production databases, buckets, servers, deployment and R2 sync out of scope.

The following clauses define the existing storage and behavior boundaries for those requirements.

- **FR-001–FR-002:** Separate account management from content permissions at each operation. Reject padded or forged role input that does not resolve to an allowed role. Reject self-promotion and changes that would remove the final enabled administrator, including concurrent requests. Before permanent deletion, require affirmative retention eligibility and verify references in the same transaction as the account change. Treat managed profiles, learning history, vocabulary memory, authorship and assessment references as dependencies requiring preservation. Database restrict or null-on-delete behavior is a backstop, and does not grant permission to erase or anonymize dependent data. Revoke sessions on disable and on a role change that removes privileges. Permit disposable session cleanup only when deletion is otherwise allowed. On failure keep the account, references and session state consistent. Authorized disable and revoke remain available when deletion is restricted.
- **FR-004:** FG06 owns `game_maps`, `map_locations`, `lesson_placements` and any `assessment_placements`. A map is eligible for a lesson when it is published and contains at least one published training location of the chosen Part. Changing the Part or map invalidates an incompatible location. The default chooses the map only, and the admin confirms a location. At publication recheck map ownership of the location, statuses, Part and placement slot constraints. A failed placement leaves the existing published view intact. The initial FG03 onboarding form can be resolved independently of world placement. If FG06 exposes it from a location, its placement resolves to the current published revision. Preserve the existing unique location slot when switching the target revision.
- **FR-005–FR-006:** Store draft grouping and ordered resource references in a versioned draft representation in `fg04_lesson_manifests.payload` on the draft lesson ID. Enforce the draft-only rule on writes and published-only rule on learner reads. Keep individual questions, choices and answer keys in their existing entities and lesson-owned teaching rows in `teachings`. Draft edits update only supplied fields, preserve unmodified metadata and reject stale concurrent changes. Publication validates every present collection and replaces its draft payload with one consistent compiled delivery payload atomically with the lesson status. Admin and importer use the same validation for Question-only, Teaching-only and Mixed content. A failed publish leaves the draft intact and the prior publication available. Use a separate draft lesson identity for a replacement so the single manifest row per lesson cannot overwrite published history. Preserve original lesson, group, question, teaching and resource identities, versions and deterministic order. Retain OCR and resource references needed by published and historical content. Decode historical Question-only and Mixed payloads without rewriting archived manifests or attempts; pinned attempt questions, resources and grading retain their original semantics. The draft representation never becomes a learner response.
- **FR-007:** In a read-only session verified as `littlebird_staging`, identify the current selection from an approved form or explicit provenance. The cached two-lesson selection algorithm does not prove membership in the reported pool of 30. For each slot, record eligible IDs, Part, source difficulty, group IDs and required resource availability. Use complete groups wholly covered by the verified pool first, then search the approved bank for remaining slots. Keep selection deterministic and deduplicate original IDs across slots. Record each gap as missing only after verification, or unknown if evidence is unavailable. A missing default slot blocks default release. Prepare fixture or bank writes only when verified bank coverage is insufficient. A missing default form with verified coverage may be published through a separately approved form-only operation. If the default already matches, use a no-op. Unknown coverage blocks apply. Preserve existing items and media and use reviewed content with demonstrated source difficulty.
- **FR-008 / FR-012:** Use a stable form slug with kind `nexus_checkpoint`, one `assessment_forms` row and ID per revision, and `draft_definition` for edits. Keep `assessment_question_refs` synchronized with distinct original questions in the ordered draft or published payload. Publish in one transaction by validating and writing the immutable `assessment_manifests` payload, schema version and content hash, clearing the draft definition, setting the publish timestamp and retiring the previously current revision. Resolve new starts against the single current publication for the slug. The frozen payload identifies its form revision, ordered display groups, original question IDs and versions, required resource versions and playback/scoring policies. Reject a stale prepared version on Start and refresh readiness. Store new onboarding attempts as `kind=diagnostic` with the exact published form ID and version as target and an immutable FG04 snapshot. Existing `assessment_attempt_details` accepts only `test` attempts and is outside the onboarding persistence path. Persist the FG04 grade in `attempt_results` and the FG03 starting stage, weak skills and scoring version in `diagnostic_results` in the same finalization transaction. Keep the existing profile read of submitted diagnostics working for legacy and new attempts. A failed placement write rolls back finalization. FG06 map placement rows do not store learner placement results.
- **FR-009:** The server authorizes access to the published lesson or assessment and exposes only required learner-visible media descriptors. Protected review media stays outside public R2 and outside pre-attempt metadata. A public asset URL remains public after issuance. Use versioned object identities and reuse cached bytes only when the identity matches and the browser confirms the complete asset is still usable. When a link expires before a verified fetch, obtain a fresh authorized descriptor for the same resource version and retry. A version change requires renewed readiness checks for affected assets. Treat CORS denial, wrong MIME, truncation, decode failure, eviction and browser memory or storage limits as recoverable readiness failures and provide a retry or return path. Validate real staging requests from the app origin, including permitted method and headers, byte ranges where used, cache behavior and playback. Use bounded concurrent loads and report completed assets without promising readiness when the browser cannot retain them. Keep answer keys, explanations and protected URLs out of descriptors, responses, shared caches and logs.
- **FR-010:** Consume play on confirmed audio start. Keep one controller and one consumed marker per attempt, display group and audio version in the active tab, with best-effort restoration after reload. On an interruption after start, show the state and let the learner continue answering or leave the attempt. A failure before start permits retry. Normal UI exposes neither native playback controls nor a post-start play action. The server still authorizes resource access and answer submission. Reset browser state, another tab or device, developer tools and direct public R2 access can defeat the playback rule.

### Initial NEXUS Display Groups

Source difficulty is the authoritative 1–6 `questions.difficulty_level` classification paired with `difficulty_status` (`automatic_estimate` or `reviewed`). A null classification is unknown. Either supported provenance qualifies when the recorded level meets the rule. Game Question Level uses the independent 1–10 value in the FG04 manifest. Importer mapping or Part-based fallback may set a game level but cannot establish missing source difficulty. For grouped items, every member must have known source difficulty and the maximum must equal 5. Grouping affects presentation and selection only. Every original question counts separately. The total equals 12 plus the full Part 6 and Part 7 group sizes.

| Step | Part | Source difficulty | Membership and required resource |
| --- | --- | --- | --- |
| 1 | 1 | 3 | One photograph question with image and audio |
| 2 | 1 | 5 | One photograph question with image and audio |
| 3 | 2 | 3 | One question-response item with audio |
| 4 | 2 | 5 | One question-response item with audio |
| 5 | 3 | Group maximum 5 | All three conversation questions with one shared audio |
| 6 | 4 | Group maximum 5 | All three short-talk questions with one shared audio |
| 7 | 5 | 3 | One sentence completion question |
| 8 | 5 | 5 | One sentence completion question |
| 9 | 6 | Group maximum 5 | Complete passage with all questions and required page images |
| 10 | 7 | Group maximum 5 | Complete reading group with all questions and every required page image |

### TOEIC Part Layout

| Part | Required presentation |
| --- | --- |
| 1 | Photograph on the left, answers on the right, and Play under the photograph. |
| 2 | Play and the three answer choices in a single row, with accessible reflow when the row cannot fit. |
| 3 and 4 | Three independently answerable questions on one scrollable screen with a single shared audio control. |
| 5 | Preserve existing UI and logic apart from the common improvements. |
| 6 and 7 | Show passage images beside answers and keep OCR in source data. Click or keyboard-activate an image to zoom in an accessible modal. Show every page for multi-page Part 7. Return focus to the originating image when closing zoom. |

### Contract Expectations and Threat Model

| Trust boundary and threat | Required observable control |
| --- | --- |
| Browser to account administration, forged role or stale privilege | Server denies unauthorized requests, rechecks account status and role, protects authenticated writes from forged requests and invalidates revoked sessions. |
| Browser to attempts and resources, cross-owner access or early disclosure | Validate owner, attempt state and pinned resource scope. Withhold answer keys, explanations and protected review data from active views, nested responses, media URLs and caches. |
| Admin/importer to publication, invalid or concurrent change | Validate the complete revision before it is made visible. Only one version is current per form. Existing attempt references resolve to their prior content, even after archive or replacement. |
| Browser to media, wrong origin, missing content or false readiness | Use authorized staging media for deployed integration, validate asset type and availability, and hold Start when a required asset fails. Approved local fixtures may be used for isolated tests. |
| Deployment to database or storage, wrong environment or secret exposure | Use the Coolify-injected `DATABASE_URL` without printing it. Confirm `littlebird_staging` and staging R2 `littlebird-staging` before integration. Verify schema parity and schema-neutral startup before rollout. |

### Key Entities

- **Account and session** — Identity, current role, enabled status, and revocable authorization.
- **Lesson draft and published manifest** — One Part and skill with independently validated ordered questions, teachings or both, plus ordered versioned resource references. A lesson with neither valid collection cannot publish. Teaching classification and lifecycle are inherited from its owning lesson.
- **Question and display group** — Stable item identity and independent grading, ordered membership and shared media, with source difficulty tracked separately from game level.
- **World placement** — An FG06 link between a lesson and a compatible map location.
- **Assessment form version and attempt** — Ordered selection and a learner-owned snapshot with answers, result and placement. A published revision changes selection for new attempts.

## Success Criteria

### Measurable Outcomes

- **SC-001**: The untouched default delivers exactly ten ordered displays and every required Part. The number graded equals the number of unique selected original questions. All scripted correct, incorrect and unanswered counts reconcile.
- **SC-002**: Valid Question-only, Teaching-only and Mixed lessons are discoverable through approved placements and display phase-appropriate teaching without protected early disclosure. Empty or independently invalid content is rejected without partial visibility. Teaching-only reading creates zero graded attempts, grading events, scores and FG04 XP; no separate durable completion event is claimed until its policy is approved. Mixed grading counts only its original questions.
- **SC-003**: All seven Parts pass the layout and keyboard journey. In every required-media fault case, Start stays unavailable until every required item is usable. Each listening group has exactly one accessible Play control before playback and zero ordinary replay controls afterward.
- **SC-004**: The account and attempt authorization matrices yield zero unauthorized reads, writes or early disclosures. A revoked session fails its next protected request.
- **SC-005**: Compatibility checks preserve all sampled historical question IDs, answers and finalized results across publication and restart. Active attempts complete against their pinned versions.
- **SC-006**: Each acceptance case has a recorded result on its required environment, and each changed business rule has a passing companion unit test before merge. Real staging results identify the deployed revision and link to failures or defects.

### Test Traceability

The [persistent test plan](../../../docs/test/littlebird-repair/TEST_PLAN.md) links to the case catalog, traceability matrix, execution ledger, defect register and staging evidence. Case definitions start as NOT_RUN.

| Cases | Requirements | Required evidence |
| --- | --- | --- |
| AC-01–AC-04 | FR-006–FR-008, FR-012 | Ordered matrix, source-difficulty boundaries, shortage, mixed outcomes, draft and revision isolation |
| AC-05–AC-08 | FR-003–FR-006 | Map order and revalidation, draft round-trip and stale edit rejection, complete groups, Admin/importer parity, Question-only/Teaching-only/Mixed publication, teaching phases, empty-content rejection, protected disclosure |
| AC-09–AC-12 | FR-009–FR-012, FR-014 | All Parts, cache eviction and expired links, CORS or decode failure, pre-start retry versus post-start interruption, same-tab reload, keyboard/reflow, disclosure, concurrent save/submit and placement rollback |
| AC-13–AC-15 | FR-001–FR-002 | Allowed and denied roles, direct write denial, session revocation, last admin, dependent/retained and safely deletable accounts |
| Rollout gates | FR-014–FR-015 | Compatibility suite, required CI, staged schema and image proof, server E2E, defect links and recovery review |

Use companion unit tests for every changed business rule on both client and server. Add contract/integration tests for public shapes, ownership, publication and persistence, plus browser tests for layout, media readiness, retry and keyboard use. Record expected and actual outcomes, exact revision, environment, command or steps and pass/fail/blocked/skipped status. Run mutable staging cases only with authorized test accounts and approved records. Historical learner data is read-only for compatibility evidence.

### Staging Rollout and Rollback Gates

1. Review PRs into staging and obtain required test, lint and build evidence. Confirm the existing schema is unified v6 plus 0016 using an approved staging connection, check the image's embedded migration set and startup behavior, and prove rollout will apply no schema changes. If parity or schema-neutral startup cannot be established, pause the rollout.
2. Verify the default's approved question and media coverage before release. Confirm staging object reachability, MIME, CORS, caching and playback using bounded checks. For authorized mutable QA, use dedicated accounts, uniquely named fixtures and a dedicated R2 prefix. Inventory the exact written IDs and object keys. Scope approved DML to one transaction, fail on unexpected ownership or collisions and verify a repeat leaves equivalent state without overwriting existing rows. Document compensation for committed writes. Remove only inventoried test objects after verifying no retained attempt or publication references them. Retain or archive referenced fixtures through their owning workflow. Record cleanup or any retained data explicitly.
3. Capture distinct evidence for required **GitHub CI** at the evaluated SHA, **GHCR push** with the immutable digest, **Coolify webhook acceptance** with request status, **running deployment** with the actual digest and matching SHA plus backend health and redacted logs, and **real-server E2E PASS** with test scope and results for the running version. Each step proves only its own outcome. Report skipped and blocked stages separately. Verify account, publishing, world, practice and placement journeys against the authorized staging resources.
4. Before rollout, record the last known-good immutable staging image, staging configuration and compatibility with the unchanged schema and any approved DML. For a failed deployment or acceptance gate, the operator can restore that image after compatibility review and recheck digest, health and representative E2E. If a bad publication caused the failure, restore the approved prior selection for new attempts through the owning publication flow while preserving pinned attempts. Review any data recovery separately, with no schema changes or production operations.

## Assumptions

- First eligible map uses ascending slug order. Account deletion is restricted when retention eligibility or dependency safety cannot be demonstrated. Last-admin protection is the default for authorized account management.
- The default group's maximum-difficulty rule follows the request. The existing diagnostic code selects one published Listening lesson and one published Reading lesson, so the audit cannot establish the identity or eligibility of a live 30-question selection. The new brief supplies the required ten groups. Actual IDs and bank coverage remain release dependencies.
- The app source was reviewed against the cached staging revision `f30deb22ffe698828d62bf1b66a06b3c0fd2b76c`. Remote refresh failed. The checkout contains unified v6 and 0016 files absent from cached staging, and live schema parity is unknown. The migration-on-start behavior documented in the audit makes rollout conditional on verification. [Baseline audit](../../../docs/analysis-and-design/littlebird-repair-baseline.md)
- Existing baseline contracts remain inputs to planning, including FG01 session protections, FG02 publication, FG03 placement, FG04 original attempt membership, and the integrated client. Complete FG09 memory and scheduling, full mock exams and persistent one-play enforcement are outside this feature.

## Repair scope and publication decisions

New functional work belongs to FG01 accounts and authorization, FG02 content and publication, FG03 onboarding and NEXUS, FG04 delivery and grading, and FG06 world placement. FG05, FG07, FG08, FG09 and FG10 retain their existing contracts. Supporting infrastructure serves these five owners.

FR-003/005/006 (AC-06/08) require canonical private manifests for every new publication, including existing Question-only drafts without manifest metadata. Compile an unambiguous supported flat Part 5 draft from FG02 rows. Reject other drafts without sufficient group/resource metadata with actionable field errors. Keep existing published and attempt snapshots readable. New Parts 6/7 require verified ordered passage images for every required page. OCR remains supplemental, with historical fallback preserved.

FR-005/006 (AC-06/08) require authentic importer source ordinal and a nullable difficulty/provenance pair. Missing difficulty stays null on creation and preserves existing values on retry. Stable IDs permit equivalent retries. Changed published or archived input requires a separate draft identity and explicit publication. Part tips ingestion requires the actual FullTest-Grade manifest format before mapping can be specified.

FR-003/009/014 (AC-07/09) require an authorized Lesson payload with ordered instructional sections. Teaching-only includes every phase without any submission trigger. Mixed instruction includes before/both. Active assessment does not expose teaching or grading secrets.
