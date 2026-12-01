# Validation and staging quickstart

Commands below are for an authorized reviewer after implementation unless marked as existing. Run local suites only against disposable fixtures. Never point automated SQL suites at staging because existing tests create and drop schemas. A skipped check remains skipped.

## Environment matrix

| Environment | App → PostgreSQL | App/browser → object storage | Isolation |
| --- | --- | --- | --- |
| Local and CI | Disposable PostgreSQL 18 through `TEST_DATABASE_URL` for SQL integration. Without it, explicitly record SQL skips. | Approved isolated fixture origin or mock responses | Separate networks, test personas and ephemeral credentials |
| Staging | Azure VPS, Coolify and Traefik serve `https://staging-littlebird.shel.id.vn`. The Go service uses the Coolify-injected `DATABASE_URL` for `littlebird_staging`. | Browser fetches learner-visible immutable bytes from `https://media-staging.shel.id.vn/<versioned-key>` in R2 bucket `littlebird-staging`. For protected bytes, browser uses authorized same-origin delivery and the server resolves the versioned storage reference. Use Coolify-provided `R2_PUBLIC_URL`, `R2_BUCKET` and, where needed, `R2_ENDPOINT`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`. Confirm keys and capability with the operator. | Approved identity, DB name and schema verification, authorized test records and isolated R2 test prefix |
| Production | `littlebird_prod` is outside feature scope | Production R2 is outside feature scope | No production access, operations, workflow dispatch or media promotion |

Never print config values or inspect full container environment. Keep approved public origin and bucket settings external to code. The deployed schema, secrets, ACLs and registry visibility are environment evidence. See [research](research.md).

## Local and CI checks

From the repository root in Bash, verify the toolchain against requirements.txt, then run the database-free checks in clean subshells. The integration gate below applies before any command is allowed to use a live SQL target.

```bash
(cd src && unset TEST_DATABASE_URL DATABASE_URL && go vet ./... && go test -race -count=1 ./... && go build ./...)
(cd src/client && npm ci && npm run typecheck && npm test && npm run build)
python src/.specify/tests/test_bash_scripts.py
shellcheck -S warning -e SC2155 src/.specify/scripts/bash/*.sh
npx --yes markdownlint-cli2 'docs/**/*.md' README.md CONTRIBUTING.md '!src/.agents/skills/**' '!src/.specify/templates/**'
```

Use the locked Go and Node versions. The Go race build needs the supported toolchain and C compiler. Record version checks with build evidence. SQL suites that skip in the database-free pass remain skipped. From src/client, run the planned direct companion checks with npm test -- QuestionGroup Question. Record named assertions and outcomes for each component.

### Gate before any SQL-backed test

For T035 local verification, reuse `src/database/compose.yaml` with a dedicated Compose project, `FG04_DB_NAME=littlebird_local_test`, loopback port `55432`, and a newly generated local password passed through the operator's process environment. Do not put the password in a tracked file or command-line URL. Confirm Docker Engine is running before creating the container. Keep any manual `littlebird_local_dev` database separate. The Compose service uses PostgreSQL 18, loopback-only binding and tmpfs storage; stopping/removing that dedicated project discards its data.

The repeatable local T035 harness is `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-t035-local.ps1` from the repository root. It refuses an existing project, creates a random password, verifies the local database identity and empty catalog read-only, supplies `TEST_DATABASE_URL` only after that receipt, runs the existing SQL packages, and removes the dedicated container and network afterward. Each invocation creates and rechecks a fresh target.

Before setting `TEST_DATABASE_URL` for a test process, connect read-only to that exact loopback target and record sanitized results of `current_database()`, `inet_server_addr()`, `inet_server_port()`, `current_user`, `server_version_num`, `current_schema()`, a catalog inventory and migration-ledger inventory. Require database `littlebird_local_test`, PostgreSQL major 18, the dedicated test role, and either an approved empty database or the pinned V6 inventory. Confirm the role and target cannot reach shared data. Existing SQL suites create a random test schema, apply the embedded migrations there, and drop only that schema; inspect their cleanup before each new suite. Recheck target identity and the receipt before each SQL-backed invocation. Unset inherited `DATABASE_URL` and `FG04_DATABASE_URL`. Never use a development, staging or production target.

1. Obtain test-owner approval for the specific isolated disposable target and fixture/setup policy. Confirm applicable credential containment. Shared development, staging and production targets are ineligible.
2. Before supplying TEST_DATABASE_URL to any test or wrapper, use an authorized read-only check to verify target identity, PostgreSQL version, namespace isolation, catalog and migration ledger or authorized empty baseline. Compare the approved baseline with the pinned V6 migration inventory. If a suite creates, migrates or drops a namespace, verify that its role and fixture scope cannot reach shared data. Do not connect with a command that initializes the target as part of verification.
3. Record the sanitized verification receipt before every SQL-enabled test invocation, including T024 and T031. A previously verified target receipt is reusable only after confirming the target and policy still match. Populate only the isolated test configuration. In the authorized test shell, with the verified TEST_DATABASE_URL injected by the harness, run the following from the repository root. Record actual migration and SQL cases run, skips and results. Use representative historical snapshots for legacy comparison.

```bash
(cd src && unset DATABASE_URL && test -n "$TEST_DATABASE_URL" && go test -race -count=1 -v ./...)
```

Use the approved V6 pin from the plan, not the cached staging base. Before merge require direct and merge-base SQL comparison and no staged, unstaged or untracked migration changes.

```bash
git diff --exit-code 65c3bed66133c67f694c3450042f2eb98c2fc37a HEAD -- src/database
git diff --exit-code 65c3bed66133c67f694c3450042f2eb98c2fc37a...HEAD -- src/database
git diff --exit-code HEAD -- src/database
git ls-files --others --exclude-standard -- src/database
gh pr checks "$PR_NUMBER"
gh run view "$RUN_ID" --json headSha,status,conclusion,jobs,url
```

For schema parity, have an authorized operator capture schema-only dumps of the approved v6+0016 reference and staging using the same PostgreSQL client version and scope, without credentials on command lines. Example with separately provisioned operator service aliases:

```bash
pg_dump --dbname=service=lb_repair_reference_ro --schema-only --no-owner --no-privileges > expected-schema.sql
pg_dump --dbname=service=lb_repair_staging_ro --schema-only --no-owner --no-privileges > staging-schema.sql
sed -E '/^\\(un)?restrict /d' expected-schema.sql > expected-schema.normalized.sql
sed -E '/^\\(un)?restrict /d' staging-schema.sql > staging-schema.normalized.sql
diff -u expected-schema.normalized.sql staging-schema.normalized.sql
```

Verify the aliases independently. Treat any difference as a blocker until explained and reviewed. Separately compare the version names from a read-only `schema_migrations` query with the exact candidate image's embedded up migration inventory. Require all candidate versions already applied before deploy or rollback. Record a before/after schema comparison with the same scope and compare the migration history. Do not run the migrator to force parity.

The [test workflow](../../../.github/workflows/test.yml), [lint workflow](../../../.github/workflows/lint.yml) and [deploy workflow](../../../.github/workflows/deploy.yml) are authoritative. Validate check conclusions and SHA, including whether path-filtered jobs or SQL suites skipped. Attach companion unit coverage for each changed rule, PostgreSQL integration for transactions and persistence, and browser results for the fixture journeys.

## Read-only selection and approved data provision

Planned commands from `src/`. Capture versioned receipts outside the repo or in the approved evidence location. File names below denote sanitized, reviewed artifacts.

```bash
go run ./server/cmd/nexusprovision audit --selection approved-provenance.json
go run ./server/cmd/nexusprovision dry-run --selection approved-provenance.json
go run ./server/cmd/nexusprovision apply --plan reviewed-plan.json --expect-hash "$REVIEWED_PLAN_HASH"
```

If the audit identifies verified bank gaps, include `--approved-fixtures reviewed-fixtures.json` in dry-run only once those fixtures and media are approved. Inspect exact slot/ID listings and asset checks. Apply as a separately authorized operator, with pre/post receipts and a second dry-run that confirms no additional writes. Stop on unknown coverage, drift or target mismatch. The [provisioning contract](contracts/provisioning.md) defines form-only publication and compensation.

## Staging deployment and real-server E2E

1. Enforce the pre-webhook release hold in the plan before allowing rollout. Capture the approved staging SHA and completed required check URLs. Record the registry digest and OCI revision label from the successful GHCR push for that SHA, using an already authorized registry session. Record the Coolify webhook receipt separately.
2. Inspect the running staging container with an authorized Coolify or Docker operator. Compare the pulled repo digest to the registry digest (or its linux/amd64 child for an image index) and the revision label to the approved SHA. Record container status, health and startup logs in redacted form. Never dump environment variables.

```bash
docker inspect --format '{{.Image}} {{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{end}}' "$STAGING_CONTAINER"
docker image inspect --format '{{json .RepoDigests}} {{index .Config.Labels "org.opencontainers.image.revision"}}' "$RUNNING_IMAGE_ID"
curl --fail --silent --show-error --max-time 15 https://staging-littlebird.shel.id.vn/health
curl --fail --silent --show-error --max-time 15 https://staging-littlebird.shel.id.vn/api/v1/health
curl --fail --silent --show-error --max-time 15 --head --header 'Origin: https://staging-littlebird.shel.id.vn' "$APPROVED_PUBLIC_OBJECT_URL"
```

3. In an approved desktop browser, sign in as dedicated test learner and admin accounts using issued credentials. Verify admin listing, creation, role/disable/revoke, deletion restriction and direct learner denial. Publish isolated Question-only, Teaching-only and Mixed drafts; reject empty and invalid Mixed drafts. Verify FG06 routing, map default, unchanged historical views, and no teaching grade/XP.
4. Start NEXUS from the untouched default and tally all ten slots and original scored IDs. Exercise Parts 1–7, zoom and keyboard navigation. Verify actual image and audio GET bytes, MIME, cache and CORS from the app origin. Test throttled, failed, expired or evicted assets in a controlled browser run. Verify failed Start readiness, retry, grouped audio interruption and same-tab reload, independent save/resume and duplicate submit. Test denial on foreign attempts and review data before submit. Publish an isolated revision in the approved QA window and verify prior attempts remain pinned. Verify the submitted NEXUS result updates the existing profile placement.
5. Record each case with pass/fail/blocked/skipped, sanitized evidence, actual revision, digest, browser, approved fixture IDs and defect references. The Docker entrypoint can return healthy static HTML without a Go backend when config is missing. Require API and authenticated DB-backed evidence. Webhook success alone proves receipt.

## Rollback

**Code or deployment:** Before release, record the previous healthy digest, corresponding commit, routing/config reference and catalog comparison. If verification fails, stop rollout and retain evidence. After confirming schema and data compatibility with that digest and zero pending migrations, have the authorized staging operator restore it by immutable digest. Recheck running digest and revision, health, authenticated DB-backed flow and smoke E2E. Then prepare a reviewed staging revert PR if needed. Never use a mutable tag as the rollback identity.

**Database and content:** A failed apply rolls back its whole SQL transaction. For a committed run, preview compensation from the receipt, obtain review of the exact plan and then run the approved rollback. Restore the prior valid selection for new attempts through the owning publication flow. Preserve immutable existing snapshots and versioned references. If there was no prior valid form, withdraw the faulty publication rather than fabricating a replacement. When fixture cleanup would affect a retained attempt, archive or retain it and record the residue. Verify a second compensation dry-run shows no additional writes.

```bash
go run ./server/cmd/nexusprovision dry-run-rollback --receipt apply-receipt.json
go run ./server/cmd/nexusprovision rollback --receipt apply-receipt.json --expect-hash "$REVIEWED_ROLLBACK_HASH"
```

**R2:** Use the pre/post key inventory and reference check. Delete only approved, isolated, unreferenced test keys from the staging test prefix using the operator's authorized tooling. Check those exact keys and rerun the retained media playback smoke test. Keep any still-referenced key and record why. Do not purge a whole prefix or invoke production sync. Record approved backup and recovery ownership before any staged writes.

## Phase C validation scenarios

1. From the repository root compare `git diff --exit-code 65c3bed66133c67f694c3450042f2eb98c2fc37a HEAD -- src/database` and the merge-base comparison using `65c3bed66133c67f694c3450042f2eb98c2fc37a...HEAD`. Check staged, unstaged and untracked database files separately. Expected result is no Repair SQL change.
2. On safe local fixtures, use the local Go and TypeScript unit commands above. Cover all three valid compositions, empty and invalid Mixed candidates, Admin/importer compiler parity, ordered groups/pages, ordered teachings and current manifest round trips. Cover both Teaching-only legacy 422 CONTENT_INVALID responses, including either diagnostic input, and the prepared 409 WRONG_ACTIVITY_KIND response. Assert no Teaching-only attempt or result rows, grade or grading-derived XP; preserve existing Question-only lessons and pinned attempts. Serialize actual instructional, active-attempt and submitted-review responses, recursively check private markers, and test direct resource-byte authorization at each stage. For media, verify that a successful registration records the server-issued reference in one draft, fails to bind in another without separate authorization, rejects revoked sessions and stale revisions, and preserves the preceding publication and pinned bytes on failure. Verify cross-origin denial on learner Start, answer and submit and on administrator registration, binding and publication.
3. Against authorized isolated V6, run the applicable Go integration packages with race detection. Exercise two editors with one token, competing valid publications against the same expected current version including first publication, and a Start racing publication. Expect one winner, 409 for the loser, intact draft and refs, and unchanged pinned attempts. Then explicitly rebase the retained draft after review, publish using its new token and expected current value, and verify the former winner is archived and prior attempts still resolve. Grade the initial NEXUS using 12 plus full Part 6 and Part 7 membership. Check retry, concurrent submit and placement rollback.
4. In browser tests at 1280×800 and 1024 px width, verify reflow without horizontal scrolling, accessible focus order, named controls, live status, and Escape dismissal and focus return for zoom. Start a zero-media activity without a transfer. Exercise full-body CORS GET, MIME, cache identity and expiry from the app origin. Cancel partial transfers, leave preparation, replace target/version, unmount and retry. Expect old completions to be ignored and owned URLs released after the last consumer.
5. Before staging integration or protected startup, obtain the evidence defined in the plan. Before rollout, the release owner records a known-good immutable digest and compatible code/catalog, approved publication compensation and permitted data compensation, responsible operator, and retained attempt/resource checks.
6. If running identity, database-backed health or E2E fails or cannot be verified, hold acceptance and invoke the approved recovery path independently of E2E PASS. Treat compatible image rollback, publication compensation and approved data compensation as separate actions. Recheck restored identity and retained attempts and media. Routine SQL down migrations are excluded.

## Spec 006 revision

For T006, run focused local fixtures and available disposable integration. External dataset verification is deferred.
