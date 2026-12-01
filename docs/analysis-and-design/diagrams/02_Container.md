# C4 Level 2 — Container

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

## Scope and description

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

Source-based view of the full-stack configuration at commit `0028c6775049b4fdeff5ecde536680118c65e422`. Boundaries match the overview in `../Software_Architecture.md`.

## Diagram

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

## Elements, relationships and evidence

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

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

## Known limitations

Performed by: TBD | Reviewed by: TBD | Edited by: TBD

This view describes source and configuration, not a live deployment. Planned features and external integrations are excluded. Mermaid rendering has not been verified.
