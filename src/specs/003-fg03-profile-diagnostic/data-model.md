# FG03 Data Model
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Entities and Constraints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Proposed additions/refinements to the shared schema; not migrations already installed. UUID PKs and UTC timestamps unless noted.

| Entity | Fields and invariants |
| --- | --- |
| `profiles` | UNIQUE user FK; display name 1–80 chars; nullable avatar from reviewed allowlist; initial row created through transaction-aware initializer |
| `onboarding` | UNIQUE user FK; target 10–990 multiple of 5; daily minutes 5–180; nullable exam DATE; completed_at after valid save |
| `diagnostics` | UNIQUE slug, title, positive version, draft/published/archived status; published definitions immutable |
| `diagnostic_questions` | Composite PK diagnostic + question; UNIQUE diagnostic + position; question must belong to immutable published content; no timestamps required |
| `diagnostic_settings` | Singleton PK constrained to 1; nullable current_diagnostic_id FK; only published diagnostic may be selected; no public write endpoint in this slice |
| `diagnostic_results` | UNIQUE attempt FK; scoring_version, starting_stage, weak_skills and skill_counts JSONB; validate known skills and counts; persisted within FG04 submission transaction |

The result JSON contains only server-calculated per-skill aggregate counts and weak-skill labels, not arbitrary client data. Overall counts and item feedback belong to FG04's stored result. Skill totals must sum to attempt totals and each selected diagnostic must include at least one Listening and one Reading item.

## State and Transaction Rules
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Goal completion is independent from diagnostic attempt state; profile/goal edits cannot mutate submitted results.
- Diagnostic lifecycle is draft → published → archived. Definition/membership publication is immutable; new versions receive new IDs/slugs. The current pointer is set only by an approved provisioning/seed operation for this slice.
- Current lookup returns unavailable if pointer absent or target unpublished/archived. Starting requires published definition and published source lessons; lock/recheck both before copying attempt items. Existing attempts remain resumable after archive.
- Shared FG04 grader supplies correctness; FG03 placement computes from exact ratios, stores `scoring_version=foundation-v1`, and commits with finalization. Future rule changes cannot rewrite old results.
- Seeds use fixed known UUIDs/upserts within one transaction; missing dev/test environment or password configuration fails before writes. Do not reset learner-owned nonfixture data or use production as a test target.
