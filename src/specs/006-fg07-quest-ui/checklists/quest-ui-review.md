# Requirements Review Checklist: U06 FG07 Quest UI

**Purpose** Review the clarity, completeness, and traceability of the U06 requirements and acceptance scenarios.

**Created** 2026-12-02

**Feature** [U06 specification](../spec.md)

**Review ownership** The reviewer marks `[x]` after the cited requirement satisfies the item. For an open item, record the missing evidence or requested wording next to that item.

## State Sources and Conditions

- [ ] CHK001 Does the spec identify the approved learner-scoped Quest source and when it is read on entry, activity return, reload, Retry, and after submission? [Completeness, Gap] [FR-005](../spec.md#functional-requirements) · [D1](../spec.md#contract-decisions-for-clarification)
- [ ] CHK002 Does the spec define the source, condition, label, and permitted actions for each quest and checkpoint state, including available, in progress, locked, and completed? [Completeness, Gap] [FR-002, FR-003](../spec.md#functional-requirements) · [D1–D2](../spec.md#contract-decisions-for-clarification)
- [ ] CHK003 Are the supplied checkpoint order, the conditions for Start and Continue, and the source of each locked quest or checkpoint reason explicit? [Clarity, Gap] [FR-002, FR-003](../spec.md#functional-requirements) · [D2–D3](../spec.md#contract-decisions-for-clarification)
- [ ] CHK004 Are loading, confirmed empty, confirmed results, and failed or unverifiable reads distinguishable by their conditions, message, and available actions? [Clarity] [FR-004–FR-006](../spec.md#functional-requirements) · [Edge cases](../spec.md#edge-cases)
- [ ] CHK005 Do list-read Retry and submission Check status have an explicit read-only requirement, with any authorized submission recovery assigned to the activity flow? [Consistency, Gap] [FR-004–FR-006](../spec.md#functional-requirements)
- [ ] CHK006 Does the spec identify the evidence that relates a submission status to the relevant attempt, and distinguish pending, confirmed incomplete, and confirmed complete after a lost reply or reload? [Clarity, Gap] [FR-005, FR-006](../spec.md#functional-requirements) · [D1](../spec.md#contract-decisions-for-clarification)
- [ ] CHK007 Does the spec distinguish a pending reward, an issued reward and absent reward evidence, and define the source, condition, and learner-facing indication for each? [Completeness, Gap] [FR-007, FR-008](../spec.md#functional-requirements) · [AC2-09](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [D3](../spec.md#contract-decisions-for-clarification)
- [ ] CHK008 Does the spec identify independent evidence for an issued reward and an open zone, including the lock reason while access is locked and the next action or fallback after confirmation? [Clarity, Gap] [FR-007, FR-008](../spec.md#functional-requirements) · [D3](../spec.md#contract-decisions-for-clarification)
- [ ] CHK009 Does the spec distinguish reviewing an existing result, repeating delivery of that result, and deliberately replaying the activity with approved permission and a defined effect on prior completion? [Consistency, Gap] [FR-003, FR-008](../spec.md#functional-requirements) · [D2](../spec.md#contract-decisions-for-clarification)
- [ ] CHK010 Are the conditions for accepting late confirmations, keeping newer confirmed state, and identifying repeated grants and unlocks defined? [Clarity, Gap] [FR-008](../spec.md#functional-requirements) · [D1, D3](../spec.md#contract-decisions-for-clarification)

## Access and Accessibility

- [ ] CHK011 Does the spec define what becomes unavailable on session expiry or learner switch, how the active learner's state is restored, and how obsolete results and actions are handled? [Coverage] [FR-009](../spec.md#functional-requirements) · [Security and privacy](../spec.md#security-and-privacy)
- [ ] CHK012 Are server ownership and action authorization explicit, with equivalent non-disclosing feedback for absent, foreign and invalid private references and zero unauthorized changes? [Completeness] [FR-009, FR-010](../spec.md#functional-requirements) · [Security and privacy](../spec.md#security-and-privacy)
- [ ] CHK013 Do the keyboard requirements cover the map entry, checkpoint actions, recovery and next action, with visible focus throughout? [Coverage] [FR-011](../spec.md#functional-requirements) · [SC-006](../spec.md#measurable-outcomes)
- [ ] CHK014 Are status labels and lock reasons required as readable text so learners can identify each state without relying on color? [Clarity] [FR-011](../spec.md#functional-requirements) · [AC1-09](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1)

## Acceptance Criteria — Observable Outcomes and Traceability

For each item, review the cited Given and When as well as the observable Then. Use the listed requirement IDs to check that the scenario represents the relevant rule.

- [ ] CHK015 Does AC1-01 specify the map entry and quest selection conditions and a visible list, state, available action and supplied checkpoint order? [Measurability] [AC1-01](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-001, FR-002, FR-005](../spec.md#functional-requirements)
- [ ] CHK016 Does AC1-02 specify an identifiable linked destination and a distinct approved Start or Continue context? [Measurability] [AC1-02](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-003](../spec.md#functional-requirements)
- [ ] CHK017 Does AC1-03 require a successful zero-quest read and an observable empty message and return action? [Measurability] [AC1-03](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-004](../spec.md#functional-requirements)
- [ ] CHK018 Does AC1-04 specify the error message and Retry action, the read-only recovery condition, and the confirmed list or empty state on success? [Measurability, Gap] [AC1-04](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-004–FR-006](../spec.md#functional-requirements)
- [ ] CHK019 Does AC1-05 identify what remains observable in a partially completed quest, including original positions, available actions, lock reasons and the in-progress quest label? [Measurability] [AC1-05](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-002, FR-005](../spec.md#functional-requirements)
- [ ] CHK020 Does AC1-06 state the observable lock reason and unavailable launch for a locked checkpoint, including a saved Quest link? [Measurability] [AC1-06](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-002, FR-003](../spec.md#functional-requirements)
- [ ] CHK021 Does AC1-07 define the Locked label, reason and unavailable Start and Continue actions for the quest row? [Measurability] [AC1-07](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-002](../spec.md#functional-requirements)
- [ ] CHK022 Does AC1-08 define unavailable feedback, a safe return action and zero success indicators for an unavailable activity? [Measurability] [AC1-08](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-003](../spec.md#functional-requirements)
- [ ] CHK023 Does AC1-09 cover observable keyboard operation, visible focus and readable status and lock text for the applicable actions? [Measurability] [AC1-09](../spec.md#user-story-1---find-and-open-the-next-checkpoint-priority-p1) · [FR-011](../spec.md#functional-requirements)
- [ ] CHK024 Does AC2-01 specify the loading state and the same confirmed completion and outcomes on activity return and reload? [Measurability] [AC2-01](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-005, FR-007](../spec.md#functional-requirements)
- [ ] CHK025 Does AC2-02 define visible outcomes for reward only, unlock only and both, with an approved next action or the map fallback? [Measurability] [AC2-02](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-007](../spec.md#functional-requirements)
- [ ] CHK026 Does AC2-03 describe an observable unconfirmed message, a status-only Retry and zero new success indications when the submit reply and status check both fail? [Measurability] [AC2-03](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-006](../spec.md#functional-requirements)
- [ ] CHK027 Does AC2-04 require the successful read to confirm the saved outcome for the relevant submission and define a single displayed completion, any granted outcomes, and an observable next action? [Measurability, Consistency] [AC2-04](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-005–FR-008](../spec.md#functional-requirements)
- [ ] CHK028 Does AC2-05 require definitive incomplete evidence for the relevant submission and specify confirmed-incomplete feedback, authorized recovery and zero new success indicators? [Measurability] [AC2-05](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-006](../spec.md#functional-requirements)
- [ ] CHK029 Does AC2-06 specify the repeated confirmation case with one display per existing outcome and zero new grant or unlock announcements? [Measurability] [AC2-06](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-008](../spec.md#functional-requirements)
- [ ] CHK030 Does AC2-07 specify a visible Replay action for eligible checkpoints only, its approved destination, and the prior confirmed outcome on return or recovery? [Measurability] [AC2-07](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-003, FR-008](../spec.md#functional-requirements)
- [ ] CHK031 Does AC2-08 distinguish a successful read of prior state from resolution of the new submission, with visible pending confirmation and a status check? [Measurability] [AC2-08](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-005, FR-006](../spec.md#functional-requirements)
- [ ] CHK032 Does AC2-09 define the observable change for each outcome arriving late, including a single confirmation, the open state and next action for a zone, and any separately pending outcome? [Measurability] [AC2-09](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-007, FR-008](../spec.md#functional-requirements)
- [ ] CHK033 Does AC2-10 specify retention of the newer confirmed state and zero repeat announcements when an older or repeated update arrives? [Measurability] [AC2-10](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1) · [FR-008](../spec.md#functional-requirements)
- [ ] CHK034 Does AC3-01 specify sign-in recovery, hidden private details, unavailable protected actions, and restored confirmed state for the signed-in learner? [Measurability] [AC3-01](../spec.md#user-story-3---keep-quest-activity-private-priority-p1) · [FR-009](../spec.md#functional-requirements)
- [ ] CHK035 Does AC3-02 define observable non-disclosing denial and unchanged records for another learner's reference, with absent-resource feedback as the comparison? [Measurability] [AC3-02](../spec.md#user-story-3---keep-quest-activity-private-priority-p1) · [FR-009, FR-010](../spec.md#functional-requirements)
- [ ] CHK036 Does AC3-03 specify the two learner contexts and an observable outcome with only learner B's confirmed data and no actions carried over from learner A? [Measurability] [AC3-03](../spec.md#user-story-3---keep-quest-activity-private-priority-p1) · [FR-009](../spec.md#functional-requirements)

## Dependencies and Cross-References

- [ ] CHK037 Is each state or outcome that requires owner approval traceable to a named dependency and an approved source or an explicit pending decision? [Traceability] [Scope and dependencies](../spec.md#scope-and-dependencies) · [D1–D3](../spec.md#contract-decisions-for-clarification)
- [ ] CHK038 Are all AC IDs unique, mapped to functional requirements, and referenced consistently in the validation matrix? [Traceability] [Spec scenarios](../spec.md#user-scenarios--testing) · [Functional requirements](../spec.md#functional-requirements) · [Acceptance matrix](../quickstart.md#acceptance-matrix)

## Notes

- All 22 ACs in the current spec have a Given, When, and an observable Then. The per-AC items link each one to its story and applicable requirements for reviewer confirmation.
- D1–D3 still carry clarification markers in the spec. Exact state sources, checkpoint eligibility and replay rules, and grant and unlock evidence depend on those decisions. AC2-09 describes the transition from pending to issued. The source and learner-facing treatment of reward pending versus absent evidence need explicit wording under D3. [Contract decisions](../spec.md#contract-decisions-for-clarification)
- FR-006 explains that Check status reads status. FR-004 and AC1-04 describe list-read Retry without expressly limiting it to a read. Review that wording against the read-only Plan before closing CHK005 and CHK018. [FR-004–FR-006](../spec.md#functional-requirements) · [Read lifecycle](../plan.md#read-lifecycle-and-confirmed-state)
- AC2-04 says the next authorized check succeeds. Specify what that read must confirm for the relevant submission so a successful read of prior state still meets AC2-08. [AC2-04 and AC2-08](../spec.md#user-story-2---recover-and-see-confirmed-outcomes-priority-p1)
- Reviewer checkbox state is used by Spec Kit during implementation. The built-in [requirements checklist](requirements.md) follows its own review workflow.
