# Implementation Plan: Integrated Client Experience and Persistent Learner Profile
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Branch:** `feat/integrated-client-experience` | **Date:** 2026-11-20 | **Spec:** [spec.md](spec.md)

**Status:** Draft proposal. Jira assignment, feature-owner contract review, character approval, independent review, PDF export, and staging evidence are pending.

## Summary
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

Unify FG01-FG04 in the existing `src/client` SPA. Add session-aware authentication pages and role routing; migrate FG03 onboarding into the main client; compose an owner-only profile from goals and authoritative diagnostic results; expose durable attempt discovery; restyle FG02/FG04 screens with the prototype system; and import bounded approved character images into PostgreSQL with profile foreign keys. Existing domain services remain authoritative, and hard-coded prototype state is not promoted to production data.

## Technical Context
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- **Language/Version:** Go 1.27/toolchain go1.27.3; TypeScript 6.0.3 strict; Node.js 24.22.x.
- **Primary Dependencies:** chi 5.5, pgx 5.13, React/React DOM 19.3.1, React Router 8.5.1, Vite 8.3.6, Phaser 4.2.1 where the map needs canvas/world interaction.
- **Storage:** PostgreSQL 18 development/test compose target; existing migration runner plus a new reversible migration for characters/profile authority cleanup.
- **Testing:** Go unit and PostgreSQL integration tests; Vitest 5.1.1, Testing Library, user-event, jsdom in `src/client`; a pinned/approved browser E2E runner is required before full-journey acceptance.
- **Target Platform:** Desktop browser SPA and Go JSON API; latest two Chrome, Edge, Firefox, and Safari versions per project compatibility requirements.
- **Project Type:** Full-stack web application with one production SPA.
- **Performance Goals:** Usable landing/auth route within 2 seconds; ordinary authenticated API response under 500 ms under a recorded representative workload; character catalog metadata without embedded binaries; image endpoint supports ETag/304.
- **Constraints:** HttpOnly cookie sessions, same-origin mutation protection, server-authoritative roles/ownership/results, accessible DOM for forms/questions, no arbitrary image upload, 256 KiB/512×512 character limit, no duplicate grader or content store.
- **Scale/Scope:** Two roles, one owner profile per learner, a curated initial character catalog, current FG01-FG04 routes, prototype screens mapped in the spec, and owner-paginated attempt summaries.

## Constitution Check
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Gate | Draft outcome | Evidence / required follow-up |
| --- | --- | --- |
| Security-first | Satisfied for design | Threat model covers session, CSRF, role/owner spoofing, score forgery, key disclosure, image validation, caching, and dev bypass; implementation evidence pending |
| Mandatory business-logic unit tests | Satisfied for plan | Tasks name companion Go/TS test files for auth state, profile composition, diagnostic authority, avatar validation, route guards, and attempt resume |
| Technology baseline | Satisfied | Uses recorded Go/Node/TS/React/Vite/Phaser versions; any E2E dependency requires pinned manifest review |
| Structure and documentation | Partial | Complete Markdown design set is created; peer attribution, synchronized PDF exports, and AI log entry remain pending |
| Branch/PR workflow | Unresolved | Feature branch must start from latest `staging`, link assigned Jira work, target `staging`, and receive independent approval |
| Testing and validation | Satisfied for plan | Unit, PostgreSQL integration, browser, accessibility, manual, supported-browser, performance, and backup/restore tasks included; no execution claimed |
| Usability/accessibility | Satisfied for design | Keyboard, focus, semantic DOM, announcements, alt text, reduced motion, and prototype mapping specified |
| Product ownership | Unresolved | FG01-FG04 owners must approve shared contracts; character provenance and visual choices require human approval |

No Constitution exception is requested. This plan does not authorize merge or release.

## Project Structure
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### Documentation
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

```text
src/specs/005-integrated-client-experience/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── tasks.md
├── contracts/
│   └── http.md
└── checklists/
    └── requirements.md
```

### Planned Source Changes
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

```text
src/
├── client/
│   ├── app.tsx
│   ├── shared/
│   │   ├── api.ts
│   │   ├── auth-context.tsx
│   │   └── route-guards.tsx
│   ├── features/
│   │   ├── auth/
│   │   ├── content/          # existing FG02, prototype-styled
│   │   ├── profile/
│   │   ├── onboarding/
│   │   ├── diagnostic/
│   │   ├── world/
│   │   └── lessons/          # existing FG04, prototype-styled
│   └── public/prototype/     # retained as reviewed design reference
├── server/
│   ├── cmd/api/
│   ├── cmd/importcharacters/
│   └── modules/
│       ├── auth/
│       ├── content/
│       ├── profile/
│       ├── characters/
│       └── lessons/
├── database/
│   ├── migrations/0007_integrated_profile_characters.{up,down}.sql
│   └── seeds/characters/
└── tests/e2e/
```

`src/frontend` is a migration source only. Once FG03 behavior and tests run from `src/client`, it is removed from production instructions and may be deleted in a separately reviewable cleanup commit.

## Phase 0 - Contract and Asset Review
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Review this spec with FG01-FG04 owners and assign Jira tasks/reviewers.
2. Inventory existing endpoints, DTOs, migrations, and the current client/frontend duplication.
3. Review prototype screens and approve the exact character catalog, alt text, provenance, and export format.
4. Freeze the profile overview, onboarding correction, diagnostic start, and attempt-list contracts.
5. Record migration/backfill treatment for legacy client-submitted diagnostic snapshot columns.

**Exit gate:** reviewed contracts and asset manifest; no implementation starts with unresolved authority or provenance.

## Phase 1 - Persistence and Shared Security Foundation
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Add character/profile migrations and reversible legacy-field transition.
2. Implement bounded image decoder/validator, idempotent environment-restricted importer, catalog/read endpoints, and profile FK selection.
3. Implement profile overview query and attempt discovery without exposing protected manifest content.
4. Remove diagnostic authority from onboarding writes and prove results are derived only from submitted attempts.
5. Extend production router composition with the same FG01 learner/admin and cross-origin guards.
6. Add Go unit and PostgreSQL integration tests for every new rule, including races, retired assets, score forgery, two-owner isolation, and rollback.

**Exit gate:** migrations apply/rollback on disposable PostgreSQL; backend suites pass; no UI is needed to verify authority.

## Phase 2 - One Client Shell and FG01 Integration
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Extend the typed fetch wrapper for auth-state invalidation without exposing cookies.
2. Add auth API types, provider/reducer, boot restoration, logout clearing, safe return URLs, and role route guards.
3. Build prototype-styled landing, login, and registration pages with validation, pending, error, rate-limit, and success states.
4. Build role-specific navigation: learner world/onboarding/profile versus administrator content workspace.
5. Test auth state and route decisions as business logic; add browser coverage for reload, multiple-tab/session invalidation, disabled/expired/revoked sessions, and hostile-origin mutations.

**Exit gate:** a visitor can reach a durable learner or administrator session in the single SPA and cannot cross role boundaries.

## Phase 3 - FG03 Onboarding, Diagnostic, and Hero Profile
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Migrate reusable FG03 types/components into `src/client`, remove mock assessment as production authority, and use the shared API wrapper.
2. Implement character catalog/selection, goal saving, diagnostic discovery/start/resume, and profile overview APIs.
3. Rebuild `onboarding`, `placement`, and `hero` screens as accessible React components using prototype tokens/art.
4. Render not-started, in-progress, skipped guidance, and submitted diagnostic states accurately.
5. Test exact field boundaries, stale profile version, asset retirement, score-forgery rejection, reload/resume, latest-result selection, and no-evidence semantics.

**Exit gate:** the owner profile is fully durable and every displayed diagnostic value traces to a finalized attempt.

## Phase 4 - FG02 and FG04 Prototype Integration
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Restyle existing FG02 list/editor/form pages within the prototype shell without changing content lifecycle contracts.
2. Build `world-map`/`zone` lesson discovery from published FG02/FG04 projections. Phaser is isolated behind a navigation adapter; a semantic DOM list remains available.
3. Adapt FG04 lesson/attempt components into `scene` and `result`, retaining audio/resource/disclosure/accessibility rules.
4. Replace session-storage-only attempt discovery with the owner-scoped list, while optional client caches remain non-authoritative.
5. Test administrator authoring/publish/archive → learner discovery → attempt save/reload/submit/review end to end, including another owner and role denials.

**Exit gate:** one real content item completes the full administrator-to-learner journey with persistence across reload/restart.

## Phase 5 - Consolidation and Acceptance
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Remove production use of legacy FG03 mocks/local profile persistence and hard-coded prototype user state.
2. Confirm disabled prototype areas are honest previews and cannot create fake durable state.
3. Run unit, integration, component, browser, accessibility, supported-browser, performance, and backup/restore checks.
4. Update README, `.env.example`, manual tests, AI log, known limitations, and Markdown/PDF exports.
5. Complete independent review, staging demonstration, PR checks, and release handoff under the Constitution.

## Test Strategy and Rule Mapping
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Rule area | Companion unit tests | Critical integration/browser evidence |
| --- | --- | --- |
| Auth provider/state/route roles | `client/features/auth/*.test.ts(x)`, `client/shared/route-guards.test.tsx` | production router FG01 matrix + E2E register/login/reload/logout |
| Profile validation/composition | `server/modules/profile/*_test.go`, `client/features/profile/*.test.tsx` | PostgreSQL latest-result/two-owner journey |
| Onboarding authority | `server/modules/profile/onboarding_test.go` | forged-score contract and migration tests |
| Character validation/lifecycle | `server/modules/characters/*_test.go`, client avatar tests | importer/schema/ETag/retirement integration |
| Attempt discovery/resume | FG04 service/HTTP tests, lesson component tests | PostgreSQL restart/reload/two-owner journey |
| FG02 lifecycle UI | existing content service tests plus component tests | admin publish/archive → learner visibility E2E |
| FG04 save/submit/result UI | existing grader/service tests plus component tests | real SQL save/reload/idempotent submit E2E |
| Prototype navigation mapping | world/shell component tests | keyboard and supported-browser manual/E2E |

Tests isolate external services and clocks. Browser tests use local API/PostgreSQL fixtures, never production data or live external AI/media services.

## Deployment and Migration Strategy
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Back up a staging database and record restore instructions.
2. Apply additive character/profile migration.
3. Import reviewed character assets idempotently and verify hashes.
4. Deploy backend supporting both old reads and new profile contract during a bounded compatibility window if needed.
5. Deploy the consolidated client.
6. Audit legacy onboarding snapshot rows; never label them verified without authoritative attempts.
7. Remove obsolete columns/legacy app only in a later reviewed migration/cleanup after rollback criteria are satisfied.

Rollback keeps old profile data, removes only unreferenced imported character data when safe, and does not delete attempts/results. Migration down scripts must refuse destructive rollback when new references exist unless an explicit reviewed data-preservation path is used.

## Complexity Tracking
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Complexity | Why needed | Simpler alternative rejected because |
| --- | --- | --- |
| Profile Overview read model across FG03/FG04 | Shows authoritative latest diagnostic without duplication | Client-computed or copied scores can be forged/stale |
| Character binary table and importer | Explicit requirement to store character image data in DB | Free-form key leaves images only in prototype code |
| One SPA migration | Eliminates two incompatible client runtimes | Cross-linking ports preserves duplicated state/builds |
| Optional Phaser adapter plus semantic DOM | Reuses world-map experience while preserving accessibility/testability | All-canvas UI makes forms/questions and keyboard support fragile |

No new microservice, token format, grader, content store, permission framework, or public upload pipeline is introduced.
