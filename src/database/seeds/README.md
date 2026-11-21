# Development Seeds
Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

These files are development and test fixtures only. Never load them into Production.

## Load

From the repository root, after `go run ./server/cmd/migrate` (run from `src/`) has created the schema:

```bash
set -a; . ./.env; set +a
docker exec -i littlebird-dev-db psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 < src/database/seeds/content_dev.sql
```

The script is idempotent: it uses fixed IDs and `ON CONFLICT DO NOTHING`, so it can be run again.

## Contents of `content_dev.sql`

| Record | Purpose |
| --- | --- |
| `dev-admin@littlebird.invalid`, `dev-learner@littlebird.invalid` | Users for `DEV_PRINCIPAL=admin` / `learner`. The password hash is not a valid hash, so these accounts cannot log in. |
| `reading-part5-sample` (published) | Three Part 5 questions with four options each, available to FG04 immediately |
| `listening-part2-sample` (draft) | Three Part 2 question-response items with audio, used to demonstrate publication |

The Listening questions store `audio_url` values such as `/media/fixtures/part2-q1.wav`. The files live in
`src/database/seeds/media/`; the API serves that folder at `/media/fixtures/` when `MEDIA_FIXTURES_DIR` points to it (development only).

## Content and Media Sources

| File | Source | License / rights |
| --- | --- | --- |
| Question text and explanations | Written for this project | Original team content; no ETS or third-party test material |
| `src/database/seeds/media/part2-q1.wav`, `part2-q2.wav`, `part2-q3.wav` | Generated on 2026-11-17 with the Windows `System.Speech` synthesizer (voice "Microsoft David Desktop") from the original scripts in the Part 2 sample | Synthesized placeholder audio for development and demonstration; replace with reviewed recordings before any public release |
