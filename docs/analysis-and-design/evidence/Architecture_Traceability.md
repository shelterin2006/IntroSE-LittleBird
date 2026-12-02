# Architecture Traceability

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

## Functional group mapping

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

| FG | Functional group | Frontend | Backend | Persistence | Spec Kit reference | Status and evidence |
| --- | --- | --- | --- | --- | --- | --- |
| FG01 | Authentication and role-based access | F1, F2, F7 | B1, B2 | users, sessions | `src/specs/001-fg01-auth-rbac/` | Partially Implemented: register/login/logout and roles; recovery deferred in `docs/requirements/foundation-spec.md`. |
| FG02 | Administration and content | F3, F7 | B3 | lessons, questions, keys | `src/specs/002-fg02-content-management/` | Partially Implemented: lesson/question authoring; broader user, zone and quest management not established. |
| FG03 | Onboarding and diagnostic | F4, F5 | B5, B7, B8 | profiles, onboarding, diagnostic results | `src/specs/003-fg03-profile-diagnostic/`, `src/specs/005-integrated-client-experience/` | Partially Implemented: persisted goals, skip flag and sample diagnostic; completeness against broader requirements needs review. |
| FG04 | TOEIC lessons | F4 | B3, B4, B5, B8 | published content, attempts and results | `src/specs/004-fg04-lessons-validation/` | Partially Implemented: real delivery, answer and grading path; complete content coverage and all acceptance criteria unverified. |
| FG05 | Study plan and progress | F5, F6 | B5, B6, B7, B8 | attempts/results aggregated on read | `src/specs/005-integrated-client-experience/spec.md` (exclusions) | Partially Implemented: basic progress and weakest-part suggestion; XP and study-plan generation absent. |
| FG06 | Story-driven world | F6 | B4, B6 indirectly | existing content and attempts | `src/specs/005-integrated-client-experience/` | Partially Implemented: walkable world and navigation; scripted interactions and incomplete story/zone progression. |
| FG07 | Quests, scene assessments, zone trials | F6 scripted examples | None identified | No quest store identified | `src/specs/005-integrated-client-experience/spec.md` (out of scope) | Prototype: local NPC mini-questions; no verified quest/reward/unlock workflow. |
| FG08 | Birdie AI assistant | F6 scripted dialogue | None identified | None identified | `src/specs/005-integrated-client-experience/spec.md` (out of scope) | Prototype: scripted Birdie; no AI invocation or assessment-specific AI restriction found. |
| FG09 | Vocabulary notebook and spaced review | None identified | None identified | None identified | `src/specs/005-integrated-client-experience/spec.md` (out of scope) | Planned: no notebook or scheduling path identified. |
| FG10 | Tower mock examination | F5 sample diagnostic, not mock | B5 diagnostic, not mock | Diagnostic data, not mock | `src/specs/005-integrated-client-experience/spec.md` (full mock excluded) | Planned: no mock session, timing or exam result path identified. |

Names and identifiers are corroborated by `src/.specify/memory/constitution.md` lines 290–299 and `docs/management/markdown/Vision_Document.md` section 5. The older proposal has different IDs; `docs/requirements/foundation-spec.md` identifies the canonical mapping. Absence is bounded by inspected runtime composition, client routes, modules and migrations, not a proof of absence everywhere.

## Container and component evidence

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

| ID | Diagram | Element | Source / symbol or configuration | Status |
| --- | --- | --- | --- | --- |
| P1, P2 | Level 2 | Learner, administrator | `src/client/app.tsx:AppRoutes`, `src/server/shared/auth/principal.go` | Implemented roles |
| C1 | Level 2, frontend | Web application | `src/client/main.tsx`, `docker/Dockerfile` | Implemented |
| C2 | Level 2, frontend, backend | Backend API | `src/server/cmd/api/main.go:run`, `newAPIHandler` | Implemented |
| C3 | Level 2, backend | Application database | `docker/docker-compose.yml`, `src/database/migrations/` | Implemented configuration |
| F1 | Frontend | Shell and router | `src/client/app.tsx:AppRoutes`, `shared/route-guards.tsx` | Implemented |
| F2 | Frontend | Authentication | `src/client/features/auth/auth-context.tsx:AuthProvider` | Implemented subset |
| F3 | Frontend | Content administration | `src/client/features/content/lesson-editor-page.tsx` | Partially Implemented |
| F4 | Frontend | Learning and assessment | `src/client/features/lessons/AttemptStudy.tsx`, `lesson-api.ts` | Partially Implemented |
| F5 | Frontend | Profile and onboarding | `src/client/features/profile/ProfilePage.tsx`, `diagnostic/DiagnosisPage.tsx` | Partially Implemented |
| F6 | Frontend | World and progress | `src/client/features/world/WorldMap.tsx`, `night-city.ts` | Partially Implemented |
| F7 | Frontend | Shared API client | `src/client/shared/api.ts:request` | Implemented |
| B1 | Backend | HTTP composition | `src/server/cmd/api/main.go:newAPIHandler` | Implemented |
| B2 | Backend | Authentication and authorization | `src/server/modules/auth/handler.go:Routes`, `middleware.go` | Partially Implemented |
| B3 | Backend | Content management | `src/server/modules/content/handler.go:Register`, `repository.go` | Partially Implemented |
| B4 | Backend | Lesson delivery | `src/server/modules/lessons/delivery/http.go:Register`, `content_adapter.go` | Implemented subset |
| B5 | Backend | Attempts and grading | `src/server/modules/lessons/attempts/submit.go:Submit`, `grading/grade.go` | Implemented subset |
| B6 | Backend | Progress summary | `src/server/modules/lessons/progress/progress.go:Load` | Partially Implemented |
| B7 | Backend | Profile and characters | `src/server/modules/profile/onboarding.go:ReadOverview`, `src/server/modules/characters/http.go:Register` | Partially Implemented |
| B8 | Backend | Lesson PostgreSQL store | `src/server/modules/lessons/persistence/postgres/store.go:WithinTransaction` | Implemented |

## Relationship evidence

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

| Source → target | Mechanism / data and purpose | Evidence |
| --- | --- | --- |
| P1/P2 → C1 | Browser accesses UI | `docker/entrypoint.sh`, `src/client/app.tsx` |
| C1/F7 → C2/B1 | Same-origin HTTP JSON and cookies, API operations | `src/client/shared/api.ts:request`, `docker/entrypoint.sh`, `src/server/cmd/api/main.go:newAPIHandler` |
| C2 → C3 | pgx SQL; durable application data | `src/server/shared/db/db.go`, `src/server/cmd/api/main.go` |
| F1 → F2–F6 | React composition and guarded routes | `src/client/app.tsx:AppRoutes`, `shared/route-guards.tsx` |
| F2–F6 → F7 | Feature API modules call request wrapper | `src/client/features/auth/auth-api.ts`, `content/content-api.ts`, `lessons/lesson-api.ts`, `profile/profile-api.ts`, `world/progress-api.ts` |
| F7 → F2 | 401 browser event clears session | `src/client/shared/api.ts`, `features/auth/auth-context.tsx` |
| F6 → F4 | Imports lesson client for lesson list/start | `src/client/features/world/WorldMap.tsx`, `SectorPage.tsx` |
| B1 → B2–B7 | Registers handlers and auth middleware | `src/server/cmd/api/main.go:newAPIHandler` |
| B5 → B8 | Transaction port exchanges attempt and result state | `src/server/modules/lessons/attempts/submit.go`, `persistence/postgres/store.go` |
| B6 → B8 | Reader port exchanges aggregates | `src/server/modules/lessons/progress/progress.go`, `persistence/postgres/progress.go` |
| B2/B3/B4/B7/B8 → C3 | Queries/writes sessions, content, profiles and results | `src/server/modules/auth/`, `content/repository.go`, `lessons/delivery/content_adapter.go`, `profile/onboarding.go`, `lessons/persistence/postgres/` |

Paths in the final row after `src/server/modules/` share that prefix. F6 internally loads Phaser and invokes `window.startNightCity` with callbacks; `night-city.ts` and `public/prototype/game.js` document the integration. The map reads progress through F7 and lesson operations through F4; these are separate dependencies.

## Specification references

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

`src/specs/001-fg01-auth-rbac/`, `002-fg02-content-management/`, `003-fg03-profile-diagnostic/`, `004-fg04-lessons-validation/` and `005-integrated-client-experience/` contain the relevant specifications, plans and, where present, tasks and contracts. `001-fg03-onboarding-profile/` is an earlier onboarding slice; do not infer it supersedes 003 or 005. Specification approval dates and all acceptance criteria were not independently validated.
