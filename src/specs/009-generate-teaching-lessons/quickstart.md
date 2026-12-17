# Quickstart & Validation Guide: Generate and Manually Review Teaching Lessons (TASK-79)

**Feature**: [spec.md](spec.md) | **Contracts**: [teaching-lesson-import.md](contracts/teaching-lesson-import.md) | **Data Model**: [data-model.md](data-model.md)

## Prerequisites

- Python 3 (stdlib only; verified on Python 3.14)
- Go toolchain per `requirements.txt` (`go = 1.27`)
- Local PostgreSQL development/test database with migrations applied (`cd src && go run ./server/cmd/migrate`)
- An active `admin` user UUID in `users` (e.g., from `src/database/seeds/content_dev.sql`)

## Step 1: Run Python Unit Tests & Generate Packages

From the repository root:

```bash
# Run companion unit tests for generation & validation business rules
python3 -m unittest discover -s scripts -p "test_generate_teaching_lessons.py" -v

# Generate the 3 teaching lesson packages (vocabulary, grammar, reading)
python3 scripts/generate_teaching_lessons.py --output-dir src/database/seeds/teaching_lessons

# Validate generated packages
python3 scripts/generate_teaching_lessons.py --validate src/database/seeds/teaching_lessons
```

**Expected outcome**: All unit tests pass; 3 JSON files exist under `src/database/seeds/teaching_lessons/` and pass `--validate` with exit code `0`.

## Step 2: Complete Manual Review Checklist

1. Open each generated JSON file under `src/database/seeds/teaching_lessons/`.
2. Inspect every teaching section, tip, question prompt, passage, option set, `correctOptionLabel`, and `explanation`.
3. Record all check results, fixes, and final sign-off in `docs/test/TASK-79-teaching-lessons-review-checklist.md`.
4. If any JSON file was edited during review, re-run:
   ```bash
   python3 scripts/generate_teaching_lessons.py --validate src/database/seeds/teaching_lessons
   ```

**Expected outcome**: Checklist is 100% signed off and `--validate` exits `0`.

## Step 3: Run Go Backend Unit/Integration Tests

From `src/`:

```bash
go test ./server/modules/content/... ./server/cmd/ingest/...
```

**Expected outcome**: All existing Part 5 tests plus new Reading Part 5–7 + `teachings` import, idempotency, unauthorized-actor rejection, and publish tests pass.

## Step 4: Import & Publish Approved Lessons Locally

From `src/` (with local dev/ingestion PostgreSQL running):

```bash
for f in database/seeds/teaching_lessons/*.json; do
  DATABASE_URL="$DATABASE_URL" go run ./server/cmd/ingest \
    -environment development \
    -approved-database littlebird_ingestion_dev \
    -admin-id "$ADMIN_USER_ID" \
    -publish < "$f"
done
```

Re-run the same loop once more to verify idempotency (`"created": false`, zero duplicate rows).

## Step 5: Verify Learner Display & Security

1. Run existing frontend lesson tests from `src/client/`:
   ```bash
   npm test -- features/lessons/LessonStudy.test.tsx
   ```
2. Start the local API server with `DATABASE_URL` pointing to `littlebird_ingestion_dev`, open the local web app as a learner, and navigate to each of the 3 imported lessons (`s5-vocab-office-communication` and `s5-grammar-verb-tenses-connectors` in Night City **Net Café**; `s5-reading-workplace-notices` in Night City **Media Tower**):
   - Confirm teaching sections and tips render cleanly with intact Vietnamese diacritics.
   - Confirm practice questions render and pre-submission payload/UI does not reveal `correctOptionId` or `explanation`.
   - Submit answers and confirm grading and post-submission explanations display properly.
3. Confirm non-admin user cannot invoke import/publish endpoints or CLI with a learner UUID.
