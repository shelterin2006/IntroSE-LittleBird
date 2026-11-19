# Import Report
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

Target: disposable PostgreSQL 18 container littlebird-ingestion-pilot-20261117,
loopback port 55439, database littlebird_ingestion_test. Only existing migrations 0001-0004
were applied. No production database or application .env was read or changed.

| Measurement | Lessons | Questions | Options | Keys |
| --- | --- | --- | --- | --- |
| Before pilot | 0 | 0 | 0 | 0 |
| After first import | 1 | 1 | 4 | 1 |
| After second import | 1 | 1 | 4 | 1 |

SQL queries confirmed counts and draft status. The first response returned created=true;
the second returned created=false with the identical lesson ID
3e03caa1-dde5-4531-a2ae-697b012f052a. Original pilot only; ETS imports: 0. User permission now allows source processing, but OCR/source verification, reviewed explanations and grouped-schema compatibility still block ETS imports.
Private evidence is in src/datasets/pilot-output/reports/ (ignored).

Per-lesson transactions use existing FG02 validators and repository helpers. Advisory locking
serializes concurrent retries by slug. Existing matching content is returned without update;
changed content conflicts. No publication is performed. A database trigger injecting failure
at answer-key insertion verifies all lesson/question/option/key writes roll back and retry works.
Tests verify active-admin requirements, draft invisibility and published-content immutability.
Upstream public content DTOs remain unchanged. No learner attempt/history flow is newly claimed.

Verification from src/ in PowerShell:

```powershell
docker exec littlebird-ingestion-pilot-20261117 psql -U postgres -d littlebird_ingestion_test -c "SELECT (SELECT count(*) FROM lessons) AS lessons,(SELECT count(*) FROM questions) AS questions,(SELECT count(*) FROM question_options) AS options,(SELECT count(*) FROM answer_keys) AS keys; SELECT slug,status FROM lessons;"
```

The pilot container is left running for inspection. To stop only this disposable container:
`docker stop littlebird-ingestion-pilot-20261117` (its --rm option removes it; no volume was attached).

## ETS source processing follow-up
Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

All 38 sources were downloaded; 924 textless pages were OCR-processed and 2,000 keys mapped.
The parser recognized 168 Part 5 candidates, none import-eligible. The 132 unrecognized Part 5
IDs reflect OCR/layout/parser limitations. Missing verified explanations, blank mappings and
source review block those candidates; unsupported group/resource formats remain schema-blocked.
No ETS import was run, and the original pilot counts above must not be described as ETS counts.
