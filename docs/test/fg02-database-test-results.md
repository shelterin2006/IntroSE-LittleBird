# FG02 Content Database – Test Cases and Results

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

**Jira:** SCRUM-33 · **Scope:** FG02 content tables (`lessons`, `questions`, `question_options`, `answer_keys`), migrations, migration runner and development seed. The content API and admin UI are outside this scope.

## 1. Environment

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

| Item | Value |
| --- | --- |
| Date | 2026-11-17 |
| Tested commit | `606a8df` on `feat/SCRUM-33-fg02-content-db`, checked out alone in a clean worktree |
| OS | Windows 11 Pro 10.0.26200 |
| Go | go1.27.3 windows/amd64 |
| PostgreSQL | 18.6 (Debian 18.6-1.pgdg13+2), `postgres:18` image from `docker-compose.dev.yml` |
| Driver | `github.com/jackc/pgx/v5` v5.13.0 |

## 2. How to Reproduce

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

```bash
cp .env.example .env          # fill DB_PASSWORD, DATABASE_URL and TEST_DATABASE_URL locally
set -a; . ./.env; set +a
docker compose -f docker-compose.dev.yml --env-file .env up -d db
docker exec littlebird-dev-db psql -U "$DB_USER" -d "$DB_NAME" -c "CREATE DATABASE littlebird_test"
cd src
go run ./server/cmd/migrate   # applies 0001_users, 0003_content
go test -count=1 -v ./database/
```

Each test creates a random schema in `TEST_DATABASE_URL`, applies all migrations there and drops it afterwards. When
`TEST_DATABASE_URL` is empty the tests are skipped, not passed.

## 3. Test Cases

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

| ID | Test case | Steps | Expected result | Automated by |
| --- | --- | --- | --- | --- |
| DB-01 | Migrations are repeatable | Apply all migrations to an empty schema, then apply again | Second run applies nothing and reports no error | `TestMigrationsAreIdempotent` |
| DB-02 | Answer key belongs to its own question | Insert a key whose option belongs to another question | Rejected by composite foreign key (`23503`) | `TestContentConstraints` |
| DB-03 | One answer key per question | Insert two keys for one question | Rejected as duplicate (`23505`) | `TestContentConstraints` |
| DB-04 | Lesson field rules | Insert duplicate slug, invalid slug, blank title, part 8, unknown skill, unknown status, version 0, unknown creator | Each rejected (`23505`, `23514` or `23503`) | `TestContentConstraints` |
| DB-05 | Question field rules | Insert duplicate position, position 0, non-single-choice type, missing or blank explanation | Each rejected (`23505`, `23514` or `23502`) | `TestContentConstraints` |
| DB-06 | Option field rules | Insert duplicate label, label E, blank text | Each rejected (`23505` or `23514`) | `TestContentConstraints` |
| DB-07 | Valid key is accepted | Insert a key pointing to an option of the same question | Accepted | `TestContentConstraints` |
| DB-08 | Referenced content cannot be deleted | Reference a question from a table using `ON DELETE RESTRICT`, then delete its lesson | Rejected with `23001`; nothing deleted | `TestDeletingContentCascadesWithinContentOnly` |
| DB-09 | Unreferenced lesson delete is complete | Remove the reference, delete the lesson | Lesson, questions, options and keys all removed | `TestDeletingContentCascadesWithinContentOnly` |
| DB-10 | Seed is repeatable and valid | Load `content_dev.sql` twice; check every seeded question | 2 lessons and 6 questions; 3–4 options, one key, explanation, part/skill match and audio on Listening items; audio files present | `TestSeedLoadsAndIsPublishable` |

## 4. Results

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

All 10 test cases passed. Output of `go test -count=1 -v ./...` at commit `606a8df`:

```text
--- PASS: TestMigrationsAreIdempotent (0.04s)
--- PASS: TestContentConstraints (0.05s)
--- PASS: TestDeletingContentCascadesWithinContentOnly (0.05s)
--- PASS: TestSeedLoadsAndIsPublishable (0.06s)
ok   littlebird/database 0.404s
?    littlebird/server/cmd/migrate [no test files]
?    littlebird/server/shared/db [no test files]
```

`go vet ./...` reported no issues. The development seed was also loaded twice into the local `littlebird`
database without errors.

## 5. Known Limitations

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

- The "3–4 options" and "exactly one key before publication" rules span several rows and are enforced by the
  content service at publication, not by a single table constraint; DB-10 checks them for the seed.
- DB-08 uses a probe table. The real check depends on FG03/FG04 declaring `ON DELETE RESTRICT` on their
  references to `questions`.
- `0001_users` is a minimal shared baseline pending review by the FG01 owner.
- On Windows with `core.autocrlf=true`, `gofmt -l` flags checked-out Go files because of CRLF line endings;
  the committed files use LF.
