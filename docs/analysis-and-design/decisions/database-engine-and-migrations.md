# Decision Record – Database, Router and Admin UI Libraries for Foundation

> **Project:** Little Bird – Virtual World English Learning Platform
> **Status:** Proposed (needs group decision, Team Contract Section 8) · **Date:** 2026-11-17 · **Sprint:** 3
> **Related:** [Technology baseline](../../../requirements.txt) · [Foundation specification](../../requirements/foundation-spec.md) · [FG02 data model](../../../src/specs/002-fg02-content-management/data-model.md)

---

## 1. Context

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

The Constitution plans PostgreSQL, but its version, the Go driver and the migration approach were still
open. The FG02 content tables are needed before FG03 and FG04 can build on them, so this record proposes
the smallest set of database choices that lets the schema be created, tested and reviewed now.

## 2. Decision

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

| Concern | Proposed choice | Reason |
| :--- | :--- | :--- |
| Database | **PostgreSQL 18** (`postgres:18` image in `docker-compose.dev.yml`) | Planned database in the Constitution; `gen_random_uuid()` is built in |
| Go driver | **`github.com/jackc/pgx/v5`** (v5.13.0 pinned in `src/go.mod` / `go.sum`) | Maintained PostgreSQL driver with pooling and transactions |
| Migrations | Plain SQL files in `src/database/migrations/`, applied in file-name order by `src/server/cmd/migrate` and recorded in `schema_migrations`; an advisory lock prevents concurrent runs | No migration framework dependency; the files stay valid if a framework is adopted later |
| Numbering | Four-digit prefixes in the shared order users → sessions/profiles/onboarding → content → diagnostics → attempts. `0001` users baseline, `0002` reserved, `0003` content | Matches the integration sequence in the Foundation plan |
| Location | Go module at `src/`; schema, embedded migrations and seeds in `src/database/` | Follows the layout proposed in the Foundation specification |
| HTTP router | **`github.com/go-chi/chi/v5`** (v5.5.0) | Requested in review instead of the standard library mux; `net/http`-compatible, so existing middleware and handlers stay unchanged |
| Admin UI routing | **React Router** (`react-router` 8.5.1) with declarative routes | Requested in review; matches the frontend decision record. Filters and page numbers live in the URL |
| Tests | `src/database/schema_test.go` applies all migrations to an isolated schema in `TEST_DATABASE_URL` (skipped when unset) | Proves constraints without application code |

## 3. Consequences

Performed by: Tạ Đức Dũng | Reviewed by: | Edited by:

- Modules that reference `questions` (diagnostics, attempts) must use `ON DELETE RESTRICT` so referenced
  content cannot be deleted; PostgreSQL reports this as SQLSTATE `23001`.
- Back up any database that holds real data (`pg_dump`) before running migrations.
- Further dependencies, for example the TanStack Query and React Hook Form + Zod proposals in the frontend
  record, require a group decision before they are added.
