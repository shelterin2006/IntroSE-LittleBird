# Feature Specification: Level-Gated Maps (TASK-47)

**Feature Branch**: `feat/world-map-level-unlock` (proposed task branch from `staging`; not created by this specification)

**Created**: 2026-12-03

**Status**: Draft — requester supplied TASK-47 summary and clarified map/zone access; full Jira issue and owner not independently verified

**Input**: "World unlock theo level: thống nhất level threshold, persist unlock state, từ chối server-side nếu locked; đầu ra: world/zone contract và integration test." Clarification: "trong 1 map thi cho phep vo zone bat ky chi han che qua map khac khi len level thoi".

**Scope**: FG06 world exploration with FG05 player-level progression. Only one map, Night City, currently exists. **Maps**, not individual zones, are level-gated: after a learner can enter a map, they can enter any of its published zones regardless of player level. This feature defines the map/zone access contract and persistent map-unlock policy so further maps can be added later; it does not create those maps, choose their level thresholds, change EXP awards, restrict individual zones by level, or change diagnostic, practice, or mock-test policies. Published content may still be unavailable for reasons other than player level.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Explore every zone in an unlocked map (Priority: P1)

As a signed-in learner, I can enter Night City at the starting level and choose any available zone in it, including a higher-numbered TOEIC Part. I do not have to reach a separate level for each zone.

**Why this priority**: This is the basic playable world journey and prevents a zone-level gate that the product does not want.

**Independent Test**: At 0 EXP, open every published Night City zone both from the world view and through direct zone/lesson links; all must be accessible subject only to normal content availability.

**Acceptance Scenarios**:

1. **Given** a new learner at 0 EXP (Lv1), **When** they view Night City, **Then** the map is open and all its published training zones, including Parts 1–7, are shown as accessible.
2. **Given** the same learner, **When** they open Part 7 directly, **Then** the server does not refuse entry because their level is below Lv7.
3. **Given** a Night City zone without published content, **When** the learner opens it, **Then** the map stays open but the missing/unavailable content is not offered as startable.

---

### User Story 2 - Unlock a new map on reaching its level (Priority: P2)

As a learner, I can see the level needed for each map. When a confirmed EXP award reaches that map's threshold, I gain access and keep it after signing out and back in; before that, the server refuses even direct requests to its zones.

**Why this priority**: Map progression must be earned, durable, and enforced beyond the visible UI.

**Independent Test**: Using a test map with an explicitly configured required level, compare a learner just below and at the level's EXP threshold; verify world state, direct zone access, award commit, and a new session.

**Acceptance Scenarios**:

1. **Given** a map configured to require Lv2 and a learner at 199 EXP (Lv1), **When** they view the world or request one of its zones directly, **Then** the map displays "Lv2 required" and the server refuses protected content and attempt starts without creating an attempt.
2. **Given** 190 committed EXP and a successful 10-EXP first-completion award, **When** that award commits, **Then** the Lv2 map is recorded open once and any of its published zones can be entered.
3. **Given** an award fails or a successful submission is replayed, **When** the learner reads the world, **Then** a failed award creates no unlock and a replay creates no duplicate unlock.
4. **Given** an earned map unlock, **When** the learner starts a new session, **Then** the map and its published zones remain accessible.

---

### User Story 3 - Honor existing progress and separate maps (Priority: P3)

As a returning learner, I do not lose a map merely because unlock records were introduced after I earned enough EXP. Unlocks in one map do not grant access to another.

**Why this priority**: Adding future maps must not strand existing learners or mix unrelated map access.

**Independent Test**: Initialize a pre-feature learner with enough committed EXP for a test map but no unlock record; verify access is recorded once. Verify two learners and two maps remain independent.

**Acceptance Scenarios**:

1. **Given** an existing learner at 500 committed EXP with no map-unlock records, **When** world state is initialized for a map requiring Lv3, **Then** it is recorded open without a new award and remains open on later reads.
2. **Given** a learner with an open Night City map, **When** they request a locked or unknown second map using a zone identifier or direct link, **Then** Night City's unlock does not authorize that request.

### Edge Cases

- The exact boundary for an additional map is the inclusive EXP minimum for its configured player level; one EXP below remains locked. The existing canonical level minima are Lv1=0, Lv2=200, Lv3=500, Lv4=1000, Lv5=1700, Lv6=2500, Lv7=3500, Lv8=4700, Lv9=6000, and Lv10=7500. These are **player-level thresholds, not automatic map assignments**.
- Current Night City is open at Lv1 (0 EXP); there are no other production maps or production map-level assignments to test until they are defined.
- Unknown/unpublished maps and zones, missing or invalid sessions, non-learner roles, and another learner's data must not be treated as open. Unknown map identifiers must not fall back to Night City.
- Concurrent awards and replay cannot duplicate an unlock. Store failure fails closed for locked-map access, and a rolled-back award cannot open a map.
- Historical submitted results remain readable under their existing owner rules even if a zone's current content is unavailable; map entry and new attempts still obey the map gate.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Each published map MUST have a stable map identifier and a required player level from the existing canonical Lv1–Lv10 progression. Night City MUST require Lv1 and be accessible at 0 EXP. Adding another map requires its level to be explicitly specified and reviewed; the existing seven Night City zones MUST NOT be treated as seven separate maps or gates.
- **FR-002**: The world contract MUST allow a signed-in learner to see each published map's identifier, name, required level, open/locked state, and the current player level. The zone contract MUST identify the containing map and show its published zones and their content availability when that map is open. It MUST NOT present per-zone player-level locks.
- **FR-003**: A learner who has unlocked a map MUST be allowed to enter **any published zone in that map**, regardless of the zone's TOEIC Part or the learner's level. Normal publication, lesson eligibility, and content availability requirements still apply; this feature does not bypass them.
- **FR-004**: An eligible map MUST have a persistent learner-specific unlock after the qualifying EXP change commits. The unlock MUST be unique per learner and map, survive new sessions, and not duplicate on repeated or concurrent awards. Existing learners MUST have eligible map unlocks initialized from their committed EXP without a new award.
- **FR-005**: The server MUST verify the requested map's unlock for every protected map/zone content read and every lesson/attempt start within that map, including direct links and modified requests. A locked map MUST produce a stable, distinguishable denial with no protected content or new attempt. The server MUST NOT use an open map's unlock to authorize another map.
- **FR-006**: The server MUST resolve the learner from the authenticated session, deny access to another learner's state, and reject missing authentication and incorrect roles. On unavailable progression/unlock state, protected access MUST fail closed without disclosing private data or internal details.
- **FR-007**: The deliverable MUST include a reviewable world/zone contract specifying map and zone identities, map-level requirements, world reads, zone reads and lesson-start authorization, response fields, denial/error outcomes, ordering, ownership, and handling of unknown or unpublished maps. Only Night City and its current zones need production entries in this task; test fixtures MAY model a future map without shipping it.
- **FR-008**: The deliverable MUST include persistence-backed integration tests for Night City's all-zone access at Lv1, a test map's below/at-threshold boundary, successful and rolled-back award, existing-learner initialization, replay/concurrency, new session, cross-learner/map isolation, and locked direct zone/lesson access. Every changed business rule MUST also have companion unit tests for normal, boundary, and denial/failure cases.

### Key Entities *(include if feature involves data)*

- **Player level**: Derived from a learner's committed cumulative EXP using the existing Lv1–Lv10 catalog; separate from question difficulty and diagnostic placement.
- **Map**: Stable world destination with one explicitly assigned minimum player level and its own collection of zones. Night City is the only current map.
- **Zone**: A destination belonging to one map, with content that may be published or unavailable; it has **no separate player-level gate**.
- **Learner map unlock**: Persistent record that one learner gained access to one map; uniqueness is per learner and map.

### Security Requirements

Protected data includes learner identity, EXP/level, map unlocks, private zone content, and lesson attempts. The browser, direct links, and request parameters are untrusted. The server enforces session ownership, map identity, and map-unlock authorization at protected entry points; it denies by default on missing state or storage failures. Acceptance checks: anonymous, incorrect-role, cross-learner and locked-map requests cannot view protected content or create attempts; forged map/zone/level fields and an unlock from a different map cannot bypass the gate; errors reveal no tokens, private progress, or storage details.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: At Lv1 (0 EXP), a learner can access all seven published Night City training zones without any zone-level rejection.
- **SC-002**: For each tested map-level boundary, a learner one EXP below cannot enter the map or start attempts in its zones, while a learner exactly at the threshold can enter every published zone in it.
- **SC-003**: A confirmed map unlock remains accessible after a new session; replay, concurrency, and failed awards produce zero duplicate or unearned unlocks.
- **SC-004**: Pre-feature learners with sufficient committed EXP receive access without re-earning it; no learner sees another learner's unlock state or uses one map's unlock for another.

## Assumptions

- The requester supplied the TASK-47 summary and clarified that only **map transitions** are level-gated. The complete Jira description, owner, and acceptance criteria remain unverified.
- Existing FG04/FG05 level thresholds and committed EXP are authoritative; the proposed mock-score condition for Lv10 in the story document is not part of this task.
- Night City is the only map currently implemented. No threshold or content is invented for future maps: a test-only map can prove the contract and server enforcement, but releasing a second map requires its own approved level assignment.
- An earned map unlock remains open after a later EXP correction unless a separately approved revocation policy says otherwise. An unpublished map or unavailable zone content is still not startable.
- Existing learner sessions, lesson ownership, and content publication rules remain in force. The world/zone contract and integration tests are required implementation deliverables, not claims that they already exist.
