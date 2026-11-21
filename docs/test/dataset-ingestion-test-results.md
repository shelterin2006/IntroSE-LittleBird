# Dataset Ingestion Test Results

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

Execution date: 2026-11-17. Baseline: feat/fg04-lessons-validation.

| Check | Actual outcome |
| --- | --- |
| Python unittest | 19 tests passed, 0 failed, 0 skipped |
| Go complete regression with isolated PostgreSQL | 137 named test/subtest passes, 0 failed, 0 skipped |
| go vet ./... | Passed |
| Targeted Go race detector | content, shared/auth, shared/authorization passed |
| Original dry-run | One valid question; zero imports |
| Original real pilot | One draft lesson, one question; repeat unchanged |
| ETS extraction/import | 38 sources processed; ETS import blocked by content verification/schema |
| Browser E2E / publication | Not executed; outside ingestion acceptance |

Executed from src/:

```powershell
./.venv-ingestion/Scripts/python.exe -m unittest discover -s tools/ingestion -v
$env:TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55439/littlebird_ingestion_test?sslmode=disable'
go test ./... -count=1 -json
go vet ./...
go test -race ./server/modules/content ./server/shared/auth ./server/shared/authorization -count=1
```

Test seams: pipeline.py parser/validator/extraction/rights/inventory via test_pipeline.py;
run_pipeline.py orchestration/resume/dry-run via RunnerTests; create_fixtures.py via ExtractionTests;
FG02 ImportDraft via import_test.go; importer target approval via main_test.go. Existing Go
integration tests execute with real PostgreSQL schemas and existing HTTP authorization guards.
The 137 figure includes subtests and is not a count of independent top-level test functions.

Observed RED cycles: parser returned no records (expected one); unsupported Listening import
stub returned success (expected rejection). Both tests passed after implementation. Other
regression tests were added with the implementation; no universal test-first claim is made.
An initial Python audio check was blocked by sandbox ffprobe execution permission, then passed
with authorized execution; this was an environment failure, not a successful initial run.
No security reviewer approval, staging deployment or complete FG04 acceptance is asserted.

## Real-source regression and authorization follow-up

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

The user confirmed noncommercial educational development use. All 38 downloads succeeded and
source sizes/checksums were recorded. Source processing is no longer blocked on a repeated
permission question. New tests cover scoped user authorization, connector-host validation,
OCR provenance/review status, unreviewed candidates, text-quality detection and geometric keys.

DEFECT-INGEST-001: ffprobe returned UTF-8 MP3 metadata while Windows subprocess decoding used
cp1252. Reproduction on real ETS audio and a synthesized original MP3 failed with UnicodeDecodeError
and a subsequent missing stdout error. Fix: explicitly decode ffprobe output as UTF-8.
The original Unicode MP3 regression now passes. No protected exam content is in the test fixture.

Existing Go logic is unchanged by this continuation; its recorded 137 PostgreSQL-backed named test/subtest
passes, go vet and race results remain the earlier executed evidence, not a new run claim.

## Final continuation evidence

Performed by: Codex | Reviewed by: Pending peer review | Edited by: Codex

The final Python regression executed all 19 tests successfully, zero failures/skips. Real-source
resume using --source drive completed successfully. OCR processed 924/924 pages, zero command
failures. Geometric parsing verified 2,000 unique answer identities. Candidate normalization
recognized 168 Part 5 records, all correctly blocked by missing source/content verification;
132 expected Part 5 IDs remain unrecognized by this conservative parser. No ETS database write
was attempted. Source data, OCR words, keys, candidate and rejected-record JSON are Git-ignored.
Private execution-summary.json and OCR report.json contain machine-readable metrics.
