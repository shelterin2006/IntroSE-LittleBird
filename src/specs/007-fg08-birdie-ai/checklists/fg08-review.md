# Requirements Review Checklist: FG08 Birdie AI

**Purpose** Review the clarity, measurability and traceability of the written requirements.
**Created** 2026-12-03
**Feature** [Spec](../spec.md) · [Plan](../plan.md)

**Review ownership** The reviewer controls checkboxes. Inline findings record requirements quality and reference planned validation in [tasks.md](../tasks.md).

## Completeness and clarity

- [x] CHK001 Is the authoritative answer pinned to the submitted item version, including unanswered items and later content changes? **Documented.** [BIR-FR05, BIR-05](../spec.md#user-story-2---understand-a-submitted-answer-priority-p1) Planned validation T019/T020.
- [x] CHK002 Are essential evidence and insufficient-context outcomes defined across Parts 1–7? **Documented.** [BIR-17](../spec.md#assumptions) Planned validation T019/T020/T030.
- [x] CHK003 Are valid action/context pairs, required IDs and invalid combinations explicit? **Documented.** [BIR-FR02/05/06/10](../contracts/birdie-api.md#post-apibirdiechat) Planned validation T004/T013.
- [x] CHK004 Are ownership, submission, item membership and B5 review permissions explicit? **Documented.** [BIR-10/23](../spec.md#user-story-2---understand-a-submitted-answer-priority-p1) Planned validation T013/T019/T021/T031.
- [x] CHK005 Can zero educational reads be measured for all US01 topics? **Documented.** [BIR-FR01–04, BIR-02](../spec.md#user-story-1---ask-a-toeic-question-in-free-chat-priority-p1) Planned validation T016/T018.
- [x] CHK006 Does US03 define behavior with FG03 alone, FG05 alone, both or neither, and with no accessible candidate? **Documented.** [BIR-FR06, BIR-06/18](../spec.md#assumptions) Planned validation T023–T025.

## Scenario coverage and consistency

- [x] CHK007 Are authoritative cross-tab state changes covered before retrieval, fallback and delivery? **Documented.** Includes resume/submission semantics, fallback write and assessment commit ordering, and the foreground freshness bound. [BIR-FR08, BIR-09/11/22](../spec.md#shared-acceptance-scenarios-for-us01us03) Planned validation T005/T006/T012/T013/T015/T027.
- [x] CHK008 Are outcomes defined for revoked review or lesson access between calls? **Documented.** A revoked practice candidate suppresses the entire flat answer, including prose. [BIR-FR05/06/08](../contracts/birdie-api.md#action-compatibility-and-revocation) Planned validation T012/T019/T023.
- [x] CHK009 Are shared Free Tier budgets, concurrent reservations and cooldown outcomes measurable? **Documented.** Includes token reservation, incomplete usage, UTC reset, restart and multi-replica behavior. [BIR-20, SC-004](../contracts/birdie-api.md#quota-accounting) Planned validation T003/T007–T009/T032.
- [x] CHK010 Are text-compatible fallback and suppression on shared failure or insufficient visual evidence defined? **Documented.** Includes unknown-scope errors and separates learner text in free chat from reviewed evidence requirements for review. [BIR-13/14/17/21](../contracts/birdie-api.md#failure-classification) Planned validation T009/T012/T020/T030.
- [x] CHK011 Are history bounds, chat clearing triggers, stale responses and persistence exclusions specified? **Documented.** [BIR-FR07, BIR-07/08/15](../spec.md#shared-acceptance-scenarios-for-us01us03) Planned validation T015/T026.
- [x] CHK012 Do the requirements cover all three actions without FG09 and both disabled contexts? **Documented.** B5 live evidence uses a configuration without FG09 and requires the extension UI controls to stay unavailable. [BIR-FR10, BIR-16, SC-005](../spec.md#success-criteria) Planned validation T026/T031.

## Measurability and dependencies

- [x] CHK013 Are correctness and relevance measurable for Vietnamese explanations, English examples and glosses? **Documented.** [BIR-19, SC-002](../spec.md#success-criteria) Planned validation T031/T033.
- [x] CHK014 Are pending mode dependencies and approval conditions reflected in B5/B6? **Documented.** [BIR-FR08/09, milestone evidence](../spec.md#assumptions) Planned validation T001/T002/T027/T031/T034.
- [x] CHK015 Has the reviewer baseline settled independent-provider fallback, visual coverage, US01 context and read-only full-stack evidence? **Approved by the FG08 requester on 2026-12-03.** [Acceptance baseline](../spec.md#chk015-acceptance-baseline--2026-12-03)

- [x] CHK016 Is prohibited outbound data handled for learner text, history and resolved evidence before either model call, with safe rejection and captures for both paths? **Documented.** [BIR-FR08, BIR-12 and outbound boundary](../contracts/birdie-api.md#outbound-data-boundary) Planned validation T009/T012/T020/T024.
- [x] CHK017 Are body size, decoded character limits, output lengths and array bounds defined with clear rejection behavior? **Documented.** [API request and response limits](../contracts/birdie-api.md#post-apibirdiechat) Planned validation T004/T011.

- [x] CHK018 Does the deadline include late fallback and final access checks, with a bounded safe response measured on the server? **Documented.** [SC-004 and provider deadline](../contracts/birdie-api.md#provider-decisions) Planned validation T007/T012/T013/T030.
- [x] CHK019 Do evidence retention rules exclude conversation payloads, stored selections and private records from B5, B6 and PA5 artifacts? **Documented.** [BIR-15 and validation guide](../quickstart.md) Planned validation T026/T028/T031/T033/T034.

## Notes

Reviewed against the FG08 design artifacts on 2026-12-03. The requirements meet 19 of 19 review criteria. T001 links the CHK015 decision to Jira and B5 evidence. The findings describe the written requirements. Live account limits, model capabilities and runtime verification remain pending. The [built-in checklist](requirements.md) has its own lifecycle.
