# FG02 Integration Notes for FG03 and FG04

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

**Jira:** SCRUM-33 · **Code:** `src/server/modules/content/` · **Schema:** `src/database/migrations/0003_content.up.sql`

FG02 owns lesson and question authoring and publication. FG04 owns learner delivery and grading; FG03 uses the
same content for the diagnostic. This page lists what the other packages can rely on and what they must do.

## 1. Server-Side Content API (Go)

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

These are Go functions in package `littlebird/server/modules/content`, not HTTP routes. `q` is a
`*pgxpool.Pool` or a `pgx.Tx`.

| Function | Use it for | Notes |
| --- | --- | --- |
| `PublishedLessons(ctx, q)` | Learner lesson discovery | Published lessons only, ordered by creation time |
| `PublishedLesson(ctx, q, id)` | Opening a lesson before starting an attempt | `ErrNotFound` for drafts, archived or unknown lessons |
| `LessonForExistingAttempt(ctx, q, id)` | Resuming or submitting an attempt started earlier | Also returns archived lessons, so archival never breaks an attempt |
| `LockLessonForAttempt(ctx, tx, id)` | Inside the transaction that creates an attempt | Takes a shared row lock, returns the version for `attempts.content_version`, `ErrUnavailable` unless published |
| `AnswerKeys(ctx, q, questionIDs)` | Grading on the server | Returns question ID → correct option ID; never send this to the browser |

`PublicLesson` and `PublicQuestion` never contain answer keys, correctness or explanations. Explanations are
shown only after submission; read them from the authoring data on the server when building feedback.

## 2. Rules FG03 and FG04 Must Follow

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

1. **Foreign keys use `ON DELETE RESTRICT`.** `attempt_items`, `attempt_answers` and `diagnostic_questions` must
   reference `questions` (and `question_options`) with `ON DELETE RESTRICT`. FG02 deletes only unreferenced drafts;
   a restricted delete returns `409 CONTENT_REFERENCED` (SQLSTATE `23001`).
2. **Lock before copying membership.** In the attempt-creation transaction, call `LockLessonForAttempt` first,
   then copy the ordered questions into `attempt_items`. Publication and archival wait for that transaction.
3. **Lock several lessons in ascending ID order** (for example a diagnostic drawing from more than one lesson) to
   avoid deadlocks.
4. **Published content does not change.** Questions, options and keys of a published lesson are immutable, so a
   stored attempt can always be graded against the content it was started with.
5. **Use the migration order.** `0001` users, `0002` reserved for sessions/profiles/onboarding, `0003` content;
   diagnostics and attempts take the next numbers.

## 3. Admin HTTP Routes (FG02)

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

All routes are under `/api/v1/admin` and follow `src/specs/002-fg02-content-management/contracts/http.md`. The
router is `github.com/go-chi/chi/v5`; the whole group runs behind `auth.RequireAdmin` (guest 401, learner 403).
Until FG01 session middleware is merged, development uses `DEV_PRINCIPAL`, which the server refuses outside
`APP_ENV=development`. FG01 replaces it by putting `auth.Principal` into the request context with
`auth.WithPrincipal`.

## 4. Open Items

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

- End-to-end archive-during-attempt check with real FG04 attempts (tasks T025).
- Replace `DEV_PRINCIPAL` with FG01 sessions and CSRF protection, then rerun the access matrix (task T029).
- Replacement drafts (`version + 1`) need a contract addition before they are implemented.
