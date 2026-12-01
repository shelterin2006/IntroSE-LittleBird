# C4 Level 3 — Backend Components

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

## Scope and description

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

Source-based view of the full-stack configuration at commit `0028c6775049b4fdeff5ecde536680118c65e422`. Boundaries match the overview in `../Software_Architecture.md`.

## Diagram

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

## Elements, relationships and evidence

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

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

## Known limitations

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

This view describes source and configuration, not a live deployment. Planned features and external integrations are excluded. Mermaid rendering has not been verified.
