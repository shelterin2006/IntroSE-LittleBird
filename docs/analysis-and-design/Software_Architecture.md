# Little Bird Software Architecture

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

## 1. Introduction

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

This is a source-based snapshot, not a proposal. Baseline: repository `IntroSE-LittleBird`, branch `main`, commit `0028c6775049b4fdeff5ecde536680118c65e422`, clean working tree at inspection, 2026-11-26. Findings describe checked-in code and configuration, not an observed production deployment. Paths refer to the repository root. Functional group names follow `src/.specify/memory/constitution.md` and `docs/management/markdown/Vision_Document.md`; historical proposal numbering differs (`docs/requirements/foundation-spec.md`). Approval history of the documents was not independently verified.

Status means: Implemented = reachable code and configuration for the stated responsibility; Partially Implemented = some required behaviors/layers exist; Prototype = scripted, fixture or demonstration behavior; Planned = documented but no implementation identified; Unverified = insufficient evidence. Group-level statuses are relative to the broader Vision, not proof of release readiness.

## 2. Architecture Scope and Baseline

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

The deployed build uses `src/client`; `src/frontend` is a separate earlier onboarding application, not included in the Docker build. Development commands, seeders and migration tools are not long-running containers. The C4 view represents the configured full-stack mode; static preview is described below.

## 3. Technology Stack

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

| Technology | Purpose | Version if verified | Evidence | Status |
| --- | --- | --- | --- | --- |
| React / TypeScript / Vite | SPA and build | 19.3.1 / 6.0.3 / 8.3.6 declared | `src/client/package.json`, `main.tsx`, `vite.config.ts` | Implemented |
| React Router | Client routing | 8.5.1 declared | `src/client/app.tsx` | Implemented |
| React context and local state | Session and page state | React version above | `features/auth/auth-context.tsx`, `features/world/WorldMap.tsx` under `src/client/` | Implemented |
| Phaser | Walkable map | 4.2.1 declared | `src/client/features/world/night-city.ts`, `src/client/public/prototype/game.js`, `src/client/vite.config.ts` | Partially implemented world |
| Fetch | API communication | Browser API | `src/client/shared/api.ts` | Implemented |
| Go / chi | API and router | go 1.27; chi 5.5.0 declared | `src/go.mod`, `src/server/cmd/api/main.go` | Implemented |
| argon2id and session cookies | Password and session authentication | argon2id 1.0.0 declared | `src/server/modules/auth/password.go`, `session.go`, `middleware.go` | Implemented subset |
| PostgreSQL / pgx | Persistence / SQL access | PostgreSQL 18 image; pgx 5.13.0 declared | `docker/docker-compose.yml`, `src/go.mod`, `src/server/shared/db/db.go` | Implemented |
| Nginx | Static files and API proxy | Alpine image, version unpinned | `docker/Dockerfile`, `docker/entrypoint.sh` | Configured |
| Media | Database character images; optional local development fixtures; audio URL policy | N/A | `src/server/modules/characters/http.go`, `src/server/shared/media/fixtures.go`, `src/server/modules/content/audio_policy.go` | Partial; production host unverified |
| External AI / email | Assistant / delivery | None verified | `src/server/cmd/api/main.go`, `src/client/features/world/WorldMap.tsx` | Planned; no active integration identified |

## 4. Architecture Overview

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

A single browser application and a modular Go API share a PostgreSQL data store. The deployment image serves the SPA through Nginx and launches the API when a database is configured. This is a modular application with mixed data-access styles, not evidence of microservices.

## 5. C4 Level 2 — Container Diagram

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

```mermaid
flowchart LR
  L["P1 Learner<br/>Person"]:::person
  A["P2 Content administrator<br/>Person"]:::person
  subgraph SYS["Little Bird system"]
    WEB["C1 Web application<br/>Browser SPA: React, TypeScript, Phaser<br/>Learner and administration UI"]:::container
    API["C2 Backend API<br/>Go, chi<br/>Authentication, content and learning"]:::container
    DB[("C3 Application database<br/>PostgreSQL<br/>Accounts, content and learning data")]:::container
  end
  L -->|"Uses UI / browser"| WEB
  A -->|"Uses UI / browser"| WEB
  WEB -->|"HTTP, JSON; session cookies"| API
  API -->|"PostgreSQL protocol, SQL via pgx"| DB
  classDef person fill:#eeeeee,stroke:#666,color:#111
  classDef container fill:#2874a6,stroke:#17486b,color:#fff
```

| ID | Container | Responsibility and evidence |
| --- | --- | --- |
| C1 | Web application | Browser SPA for learner and admin; `src/client/main.tsx`, `src/client/app.tsx`, `docker/Dockerfile`. |
| C2 | Backend API | Independently running Go HTTP process; `src/server/cmd/api/main.go:newAPIHandler`. |
| C3 | Application database | Persistent PostgreSQL data; `src/database/migrations/`, `docker/docker-compose.yml`. |

| Source | Destination | Protocol and format | Purpose and evidence |
| --- | --- | --- | --- |
| P1/P2 | C1 | Browser HTTP; HTML, JS, CSS | Use SPA; `docker/entrypoint.sh`. |
| C1 | C2 | HTTP, JSON, cookies | API operations; `src/client/shared/api.ts:request`, `docker/entrypoint.sh`. HTTPS depends on deployment termination and is not established by this configuration. |
| C2 | C3 | PostgreSQL protocol, SQL via pgx | Persistence; `src/server/shared/db/db.go`, `src/server/cmd/api/main.go`. |

Nginx serves assets and proxies the API; it is deployment infrastructure rather than a separately modeled application container. Both Nginx and the API are packaged in one Docker image; with no database configuration the entrypoint serves a static preview and API requests fail. The migration command runs at startup, not as a persistent worker. Media fixture serving is development-only; character images are database-backed. Content audio URLs are subject to policy; no particular production media host is established. No runtime AI or email provider is evidenced.

## 6. C4 Level 3 — Frontend Component Diagram

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

```mermaid
flowchart LR
  API["C2 Backend API"]:::external
  subgraph C1["C1 Web application - React and TypeScript"]
    F1["F1 Shell and router<br/>Routes, role guards, layouts"]:::component
    F2["F2 Authentication<br/>Session context and forms"]:::component
    F3["F3 Content administration<br/>Lesson authoring"]:::component
    F4["F4 Learning and assessment<br/>Questions, audio, answers, feedback"]:::component
    F5["F5 Profile and onboarding<br/>Goals, character, diagnosis"]:::component
    F6["F6 World and progress<br/>Phaser map, sectors and HUD<br/>Partially implemented"]:::component
    F7["F7 Shared API client<br/>Fetch, errors and session events"]:::component
    F1 -->|"renders and guards"| F2
    F1 -->|"routes"| F3
    F1 -->|"routes"| F4
    F1 -->|"routes"| F5
    F1 -->|"routes"| F6
    F1 -->|"reads session"| F2
    F2 -->|"requests"| F7
    F3 -->|"requests"| F7
    F4 -->|"requests"| F7
    F5 -->|"requests"| F7
    F6 -->|"progress requests"| F7
    F6 -->|"lesson API calls"| F4
    F7 -->|"401 event"| F2
  end
  F7 -->|"HTTP JSON and cookies"| API
  classDef component fill:#d5ebfa,stroke:#2874a6,color:#111
  classDef external fill:#eeeeee,stroke:#666,color:#111
```

| ID | Component | Responsibility / FG | Evidence |
| --- | --- | --- | --- |
| F1 | Shell and router | Route tree, guards, shared layout / FG01–FG06 | `src/client/app.tsx`, `shared/route-guards.tsx`, `features/shell/AppShell.tsx` |
| F2 | Authentication | Forms, session context and stale identity / FG01 | `features/auth/auth-context.tsx`, `auth-api.ts` |
| F3 | Content administration | Lesson and question authoring / FG02 | `features/content/lesson-editor-page.tsx`, `content-api.ts` |
| F4 | Learning and assessment | Published lessons, question/audio rendering, saved answers and result feedback / FG03–FG04 | `features/lessons/LessonStudy.tsx`, `AttemptStudy.tsx`, `AudioPlayer.tsx`, `lesson-api.ts` |
| F5 | Profile and onboarding | Goals, character selection, sample diagnosis / FG03, FG05 partial | `features/onboarding/OnboardingPage.tsx`, `features/profile/ProfilePage.tsx`, `features/diagnostic/DiagnosisPage.tsx` |
| F6 | World and progress | Phaser map, sector navigation, progress HUD / FG05–FG06 partial | `features/world/WorldMap.tsx`, `night-city.ts`, `SectorPage.tsx`, `public/prototype/game.js` |
| F7 | Shared API client | Fetch, JSON errors, 401 event / shared | `src/client/shared/api.ts:request` |

Paths in this table below `features/` and `shared/` are relative to `src/client/`. F1 renders F2–F6 via `app.tsx`; F2–F6 call F7 directly or through feature API modules. F6 imports F4's lesson API and uses its own progress API. F7 emits a browser event consumed by F2 (`auth-context.tsx`). F7 calls C2; these calls do not imply every individual page directly contacts the server.

The map loads Phaser and `game.js` lazily through `night-city.ts`; `WorldMap` creates and destroys the world and passes callbacks for NPC dialogue and sector navigation. `game.js` renders a generated world and handles movement and proximity interactions; the React overlay and callbacks bridge UI and game. NPC answers are ephemeral scripted examples, not persisted quests; a sector leads to published lessons and the tower leads to a diagnostic, not FG10. Static fallback exists if game loading fails. There is no verified tilemap asset or quest/reward integration.

## 7. C4 Level 3 — Backend Component Diagram

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

```mermaid
flowchart LR
  WEB["C1 Web application"]:::external
  DB[("C3 PostgreSQL database")]:::external
  subgraph C2["C2 Backend API - Go and chi"]
    B1["B1 HTTP composition<br/>Routes and middleware"]:::component
    B2["B2 Authentication and authorization<br/>Sessions and roles"]:::component
    B3["B3 Content management<br/>Authoring and publication"]:::component
    B4["B4 Lesson delivery<br/>Published content projection"]:::component
    B5["B5 Attempts and grading<br/>Answers, feedback, placement"]:::component
    B6["B6 Progress summary<br/>Aggregates submitted results<br/>Partially implemented"]:::component
    B7["B7 Profile and characters<br/>Goals, profile, assets"]:::component
    B8["B8 Lesson PostgreSQL store<br/>Transactions and queries"]:::component
    B1 -->|"mounts and authenticates"| B2
    B1 -->|"registers handlers"| B3
    B1 -->|"registers handlers"| B4
    B1 -->|"registers handlers"| B5
    B1 -->|"registers handlers"| B6
    B1 -->|"registers handlers"| B7
    B5 -->|"transaction port"| B8
    B6 -->|"reader port"| B8
  end
  WEB -->|"HTTP JSON"| B1
  B2 -->|"SQL"| DB
  B3 -->|"SQL"| DB
  B4 -->|"SQL content reader"| DB
  B7 -->|"SQL"| DB
  B8 -->|"SQL via pgx"| DB
  classDef component fill:#d5ebfa,stroke:#2874a6,color:#111
  classDef external fill:#eeeeee,stroke:#666,color:#111
```

| ID | Component | Responsibility / FG | Evidence |
| --- | --- | --- | --- |
| B1 | HTTP composition | chi router, origin protection, common middleware and module wiring / shared | `src/server/cmd/api/main.go:newAPIHandler`, `src/server/shared/httpx/` |
| B2 | Authentication and authorization | Registration, login, session cookies, principal and role guards / FG01 | `src/server/modules/auth/`, `src/server/shared/authorization/`, `src/server/shared/auth/` |
| B3 | Content management | Admin authoring, validation, publication and content queries / FG02 | `src/server/modules/content/handler.go`, `service.go`, `repository.go` |
| B4 | Lesson delivery | Read and project published lesson content / FG04 | `src/server/modules/lessons/delivery/http.go`, `service.go`, `content_adapter.go` |
| B5 | Attempts and grading | Attempt lifecycle, grading and diagnostic derivation / FG03–FG04 | `src/server/modules/lessons/attempts/`, `grading/` |
| B6 | Progress summary | Per-lesson and per-part results, not full study plan / FG05 partial | `src/server/modules/lessons/progress/progress.go:Load` |
| B7 | Profile and characters | Profile, goals, diagnostic overview and character assets / FG03, FG05 partial | `src/server/modules/profile/`, `src/server/modules/characters/` |
| B8 | Lesson PostgreSQL store | Transaction and progress reader implementations / FG03–FG05 | `src/server/modules/lessons/persistence/postgres/store.go`, `progress.go` |

| Source | Target | Interaction and purpose | Evidence |
| --- | --- | --- | --- |
| C1 | B1 | HTTP JSON requests | `src/client/shared/api.ts:request`; `src/server/cmd/api/main.go:newAPIHandler` |
| B1 | B2–B7 | Registers handlers and applies session/role middleware | `src/server/cmd/api/main.go:newAPIHandler` |
| B5 | B8 | Transaction interface: attempts, results and diagnostic persistence | `attempts/submit.go:Submit`, `persistence/postgres/store.go:WithinTransaction` |
| B6 | B8 | Reader interface: lesson and part aggregates | `progress/progress.go:Reader`, `persistence/postgres/progress.go` |
| B2, B3, B4, B7, B8 | C3 | SQL queries and writes via pgx pool | Module source and `src/server/cmd/api/main.go` |

These are grouped code responsibilities, not independently deployed services. B3 and B7 use database access within their own modules; B4 has a SQL content reader. B5 uses injected transaction and grading interfaces. There is no universal service/repository pipeline. Authorization is enforced in server middleware and handlers, not solely client guards.

## 8. Significant Architectural Decisions

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

The router composition selects the active modules. Server-side session and role checks protect routes; session context and client guards improve navigation. Attempt grading is server-side and results are stored transactionally. The world embeds an adapted prototype through browser callbacks; it shares the SPA rather than being a separate container. No separate worker or production media service is evidenced. These are observed decisions; see `docs/analysis-and-design/decisions/` for repository ADRs.

## 9. Implementation Traceability

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

| Workflow | Observed behavior and limitation |
| --- | --- |
| A FG04 | `lesson-api.ts` lists and loads lessons, starts an attempt, saves answers and submits. `delivery/http.go`, `attempts/http.go`, `save.go`, `submit.go`, `grading/grade.go` and `persistence/postgres/store.go` implement the path. Audio is rendered by `AudioPlayer.tsx`; attempts expose resources through `resource_http.go`. Result and attempt status are saved in a transaction and returned for feedback. Full lesson coverage depends on published content. |
| B FG05 | `progress.Load` reads lesson and per-part totals computed from persisted attempts/results (`postgres/progress.go`); the map selects an unfinished attempt or first unsubmitted lesson and identifies the lowest observed part (`WorldMap.tsx`). This is a simple client heuristic, not a personalized study plan or XP system. `Submit` returns a prior result for an already submitted attempt and the store locks attempts (`store.go`); no reward mechanism exists to verify. |
| C FG09 | No active vocabulary save/review endpoints, persistence or scheduling implementation identified. No algorithm or review history can be traced. |
| D FG03 | `OnboardingPage.tsx` sends goals and `assessmentSkipped` to `PUT /onboarding/me`; `profile.CompleteOnboarding` upserts them. The skipped flag is stored; no derived default level is established by that write. `DiagnosisPage.tsx` chooses published listening and reading lessons for a sample attempt; `Submit` invokes the diagnostic adapter and stores starting stage and weak skills, read by profile overview. Availability depends on published content. |
| E FG06–07 | `WorldMap.tsx` and `SectorPage.tsx` navigate to lessons, read real progress and resume attempts. Scripted NPC mini-questions keep local state; no persistent quest, reward or zone-unlock chain was found. |
| F FG08 | Birdie dialogue in `WorldMap.tsx` is scripted. No model invocation or assessment restriction middleware for AI was identified; the requirement remains unmet and no AI execution flow can be claimed. |
| G FG10 | Tower routes to sample diagnosis; no mock-exam session, timer, scoring or result workflow was identified. |

See `evidence/Architecture_Traceability.md` for FG mappings, evidence, and relationships.

## 10. Known Limitations

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

FG01–FG06 are partial against the full Vision; FG07–FG08 contain scripted prototype behavior; FG09–FG10 are planned. No end-to-end runtime test or production inspection was performed. No Mermaid renderer was available for validation; syntax and PDF output remain for human verification. See `evidence/Architecture_Verification.md` for discrepancies, inspection limits, and review tasks.
