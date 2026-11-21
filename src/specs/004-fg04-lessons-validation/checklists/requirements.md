# Specification Quality Checklist: FG04 Lessons and Validation
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

**Purpose:** Documentary requirements review, not runtime results, educational review or peer approval.
**Created:** 2026-11-12 | **Revised:** 2026-11-16 | **Feature:** [spec.md](../spec.md)

## Content Quality
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

- [x] All required specification sections are present; implementation choices stay in design/task artifacts.
- [x] Three P1 user stories include independent tests and Given/When/Then acceptance scenarios.
- [x] All seven Parts and nine formats are distinct from SINGLE_CHOICE answer type; free-text/multiple-select excluded.
- [x] Question Level is defined as the canonical Lv1-Lv10 progression taxonomy with contiguous cumulative EXP ranges, a 7,500 EXP final threshold and a distinct boundary from TOEIC scoring/EXP-award rules.
- [x] Official format counts are reference context, not mandatory lesson or fixture sizes.
- [x] Existing FR-001-FR-010 and SC-001-SC-004 IDs retained; additional FR-011-FR-036 and SC-005-SC-009 are sequential.

## Requirement Completeness
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

- [x] Resource/option/group/presentation matrix and required/conditional/optional content contract provided.
- [x] Part 1/2 spoken text and transcripts are protected server-side; active/submitted/unauthorized disclosure includes nested data, caches and metadata.
- [x] Whole groups/declared subsets, shared resources, original versions, blank/insertion mappings and retained history defined.
- [x] Machine structural checks are separate from FG02 educational/rights review.
- [x] Shared per-question grading, atomic/repeated/concurrent submission and exclusive correct/incorrect answered/unanswered counts defined.
- [x] Skill/Part breakdowns, not-assessed categories, transcripts/evidence and no official-score claims specified.
- [x] Every FR has acceptance/edge-case and measurable success-criteria links; fixture coverage is proposed, not passing evidence.
- [x] Backend-before-database ordering retained in plan/tasks/quickstart; migration/adapters/seed remain separate later work.

## Pending Decisions and Readiness
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

- [x] FG02 owner approves group/resource/rights/review/retention and exact Part option contracts; upstream spec updated separately.
- [x] FG03 owner approves group-aware selection, diagnostic playback policy and additive skillResults/atomic placement contract.
- [x] Educational reviewer verifies positive fixtures, audio/transcript agreement and lawful usage.
- [x] Jira assignment, technical dependencies/schema/transport/media bounds and independent contribution review recorded.
- [x] Unit/contract/SQL integration/concurrency/restart/E2E/manual/accessibility tests executed with actual evidence.
- [x] Performance protocol agreed and measured; cross-browser gaps recorded.
- [x] Shared AI log and submission exports reviewed; staging/release/recovery evidence completed.

## Notes
Performed by: OpenCode (original draft), Codex (revision) | Reviewed by: Pending peer review | Edited by: Codex

Checked boxes reflect inspected document content only. Unresolved upstream policy and approvals remain explicit, not hidden behind a claim that requirements are fully approved. No runtime/security/concurrency/educational pass is claimed. Existing unrelated work and FG01-FG03 specifications were not modified. See plan.md and research.md for pending gates.
