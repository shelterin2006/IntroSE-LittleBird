# LittleBird DevOps and Deployment

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

This document describes LittleBird's deployment design and the running
infrastructure verified on 19 December 2026. The team's deployment diagram,
Docker files and GitHub Actions workflows describe the expected setup. Section
5 records the running image digests and links the Actions runs used to verify
the rollout. [Deployment diagram](../analysis-and-design/Software_Architecture.md#8-deployment-diagram) · [Deployment workflow](../../.github/workflows/deploy.yml)

## Access for PA5 evaluation

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

The team removed Cloudflare Access from the staging application for PA5
evaluation. The instructor can open [LittleBird staging](https://staging-littlebird.shel.id.vn/)
directly. Features that require an account still use LittleBird sign-in.
On 19 December 2026, unauthenticated requests opened both the staging home page
and the [staging Adminer sign-in page](https://db-littlebird.shel.id.vn/)
directly. Both returned HTTP `200` without a Cloudflare Access redirect.

## 1. Azure VPS and runtime architecture

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

Azure provides the Linux virtual machine that hosts Coolify, Docker and
Traefik. Staging and production share this host. Each environment has its own
application container, PostgreSQL 18 database container, runtime configuration
and R2 bucket. A failure of the shared VPS can affect both environments.

```mermaid
flowchart LR
    Browser["User browser"] -->|"Team policy when enabled"| Access["Cloudflare Access · email OTP"]
    Browser -->|"Direct staging and Adminer access on 19 Dec 2026"| Proxy
    Browser -->|"Public production HTTPS"| Proxy["Traefik"]
    Access -->|"Authorized HTTPS"| Proxy

    subgraph VPS["Azure VPS · Docker"]
        Coolify["Coolify"]
        Proxy -->|"HTTP 80"| Stage["Staging · Nginx and Go"]
        Proxy -->|"HTTP 80"| Prod["Production · Nginx and Go"]
        Proxy --> Adminer["Staging Adminer"]
        Coolify -.-> Stage
        Coolify -.-> Prod
        Stage --> StageDB[("Staging PostgreSQL")]
        Adminer --> StageDB
        Prod --> ProdDB[("Production PostgreSQL")]
    end

    Actions["GitHub Actions"] -->|"Push scanned image"| GHCR["GHCR"]
    Actions -->|"Deployment webhook"| Coolify
    Coolify -->|"Pull image"| GHCR
    Stage --> StageR2[("Staging R2")]
    Prod --> ProdR2[("Production R2")]
    Actions -->|"Copy staged assets"| ProdR2
```

The [Dockerfile](../../docker/Dockerfile) builds the React, Vite and Phaser
client and compiles the Go API and database migrator. The runtime image serves
the compiled SPA with Nginx on port 80. Nginx forwards `/api/` and `/media/`
to Go on loopback, using port 8080 by default. Go connects to the environment's
PostgreSQL instance over the private Docker network. The entrypoint applies
embedded migrations before starting Go, waits for API liveness and then starts
Nginx. [Container entrypoint](../../docker/entrypoint.sh) · [Local Compose file](../../docker/docker-compose.yml)

## 2. Coolify, Traefik and Cloudflare Access

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

Coolify manages the two application resources and pulls their prebuilt images
from GitHub Container Registry (GHCR). It supplies the application environment
variables and connects each app to its database. Traefik routes traffic by
hostname to port 80 of the matching container. Nginx then handles routing
inside that container.

| Setting | Staging | Production |
| --- | --- | --- |
| Branch | `staging` | `main` |
| Coolify image tag | `:staging` | `:latest` |
| App hostname | `staging-littlebird.shel.id.vn` | `littlebird.shel.id.vn` |
| Runtime | `APP_ENV=staging` and staging `DATABASE_URL` | `APP_ENV=production` and production `DATABASE_URL` |
| R2 bucket | `littlebird-staging` | `littlebird-prod` |
| Browser access | [PA5 evaluation access](#access-for-pa5-evaluation) | Public HTTPS entry, then LittleBird sign-in for account features |

### Cloudflare Access entry points

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

When Cloudflare Access is enabled for staging or Adminer, the team policy
allows only the five registered team email addresses. Cloudflare sends a
one-time PIN by email before forwarding an authorized request to Traefik.
See the [PA5 evaluation note](#access-for-pa5-evaluation) for the direct
access observed on 19 December 2026.

| Entry point | Application sign-in |
| --- | --- |
| [LittleBird staging](https://staging-littlebird.shel.id.vn/) | Traefik routes to the staging application. The user signs in to LittleBird when a feature requires a session. The application enforces learner and admin permissions, including access to protected lesson media. |
| [Staging Adminer](https://db-littlebird.shel.id.vn/) | Traefik routes directly to the Adminer sign-in form. Operators authenticate to staging PostgreSQL using a database account with their assigned privileges. |

When Access was active, an unauthenticated HEAD request to staging `/health`
returned HTTP `302` to Cloudflare Access. Check application health through
a browser session allowed to reach the app or from inside the app container. [Deployment diagram](../analysis-and-design/Software_Architecture.md#8-deployment-diagram) · [Staging validation report](../../src/specs/006-littlebird-toeic-repair/MVP_VALIDATION_REPORT.md)

### Deployment webhook

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

GitHub Actions sends an authenticated POST to the selected Coolify webhook.
The repository uses `COOLIFY_WEBHOOK_URL_STAGING` and
`COOLIFY_API_TOKEN_STAGING` for staging, and the corresponding `_PROD`
secrets for production. A 2xx response records `Deployment requested`.
Coolify's deployment status and the running digest establish whether the
container actually updated. Configure GHCR pull access in Coolify when the
package requires authentication. [Coolify workflow](../../.github/workflows/reusable-coolify.yml) · [Repository deployment guide](../../README.md#deployment-coolify-prebuilt-image)

## 3. GitHub Actions CI/CD and GHCR

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

| Event | Checks and release actions |
| --- | --- |
| Task branch PR into `staging` | Validate the branch and conventional PR title. Run lint, source and secret scans, Go checks with disposable PostgreSQL and frontend type checks, tests and build. Build and scan the PR image with Grype. `CI Gate` reports the combined result. |
| Merge into `staging` | Rerun the verification jobs on the merged commit. Build and scan the image, push it to GHCR under a candidate tag, point `:staging` at the scanned digest and call the staging webhook. |
| Release PR from `staging` into `main` | Check that the source is `staging` in the same repository, run the PR checks and report `CI Gate`. Review staging deployment and smoke-test evidence before approval. |
| Merge into `main` | Verify the merged commit, build and scan its candidate image, and push it to GHCR. Copy media from staging R2 to production R2. After the copy succeeds, point `:main` and `:latest` at the scanned digest, then call the production webhook. |

GHCR stores the application image. Its tags select a release and can move
when a new image is published. Record the source commit SHA, Actions run and
immutable image digest together to identify the deployment. A successful PR
run verifies its candidate without publishing it. If R2 promotion fails
during a `main` run, the candidate image can already exist in GHCR, while
production tag promotion and the Coolify webhook remain blocked. [PR policy](../../.github/workflows/pr-checks.yml) · [Go and client verification](../../.github/workflows/reusable-verify.yml) · [Image build and scan](../../.github/workflows/reusable-image.yml) · [Release job dependencies](../../.github/workflows/deploy.yml)

## 4. Cloudflare R2 media and release promotion

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

R2 stores media objects such as TOEIC listening audio and lesson images.
PostgreSQL stores application records and references to the versioned media.
The application fetches protected attempt media from R2 and delivers it
through authorized same-origin endpoints. Approved public assets can be served
from the media hostname. Staging startup validates its approved app origin,
media origin, audio origin allowlist and bucket. The configured staging media
origin is `https://media-staging.shel.id.vn`. [Staging media configuration](../../src/server/shared/media/config.go) · [Media validation quickstart](../../src/specs/008-staging-lesson-nexus-recovery/quickstart.md)

The production workflow installs a pinned rclone release with a SHA-256
integrity check. It uses S3-compatible R2 connections with separate credentials
for reading staging and writing production. The command uses
`rclone copy --immutable --checksum --s3-no-check-bucket`. The copy preserves
destination-only objects and rejects a detected content mismatch at an
existing key. Publish changed media under a new versioned key so existing
attempts can still resolve the media they reference. R2 promotion transfers
objects. Content records and learner progress live in PostgreSQL.
[R2 promotion workflow](../../.github/workflows/promote-r2.yml) · [rclone installer](../../scripts/install-rclone.sh)

| Configuration location | Values used |
| --- | --- |
| Coolify application runtime | `DATABASE_URL`, `APP_ENV`, `APP_BASE_URL`, `AUDIO_ALLOWED_ORIGINS`, `R2_PUBLIC_URL`, `R2_BUCKET` and R2 endpoint and credentials where the app writes objects. |
| GitHub Actions variables | `R2_STAGING_BUCKET` and `R2_PROD_BUCKET`. |
| GitHub Actions secrets | `R2_ENDPOINT`, staging and production R2 access keys and the matching Coolify webhook URLs and API tokens. |

Record secret names and their configured scope in handoff evidence. Keep
values and connection strings in GitHub Actions or Coolify.
[Runtime example](../../.env.example) · [Repository deployment guide](../../README.md#r2-configuration)

## 5. Deployment verification and recovery

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

### Observed deployment on 19 December 2026

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

Read-only SSH checks confirmed an Azure VPS running Ubuntu 24.04.5 LTS,
Docker 29.9.3, Coolify 4.7.12 and Traefik 3.7. Both LittleBird containers
were healthy, exposed container port 80 and returned a successful
`/api/v1/health` response through Nginx. The apps pointed to separate
`postgres:18-alpine` containers.

| Environment | Running image commit | Running GHCR digest | Configured R2 bucket | Actions run |
| --- | --- | --- | --- | --- |
| Staging | `7d546610` | `sha256:6909ce278506fb067a43ddf0984732fd023f36d6371d8b496619e4b5c965f6c4` | `littlebird-staging` | [Staging build and deployment](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50327358860) |
| Production | `1a62129e` | `sha256:f7ef28d67540b9d8c0a2decd14b8c8d8ac679d52987a7406b3dd66249c06bbc8` | `littlebird-prod` | [Production build, R2 promotion and deployment](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/50198957923) |

The staging run completed image publication and the Coolify webhook job. The
production run completed the copy from staging R2 to production, published
the production tags and then completed the production webhook job. The SSH
checks verified that both application revisions were running.

### Release checks and recovery

Performed by: Codex (documentation draft) | Reviewed by: Pending team review | Edited by: Codex

1. In GitHub Actions, record the branch, commit SHA, run link and scanned
   GHCR digest. For production, confirm `Prepare Production Assets` and
   `Publish Production Image Tags` succeeded before the webhook job.
2. In Coolify, open the corresponding environment's deployment and confirm it
   completed. Compare the running image digest with the digest in GitHub
   Actions. If startup fails, check image pull, environment settings,
   PostgreSQL connectivity and migration output.
3. Open `/health` or `/api/v1/health` after clearing Cloudflare Access where
   applicable. Confirm availability with an actual sign-in and a DB-backed
   learner flow. The static preview can return 200 from `/health` even when
   `DATABASE_URL` is missing.
4. Open a representative Listening lesson, load its image if present, play the
   audio and submit a test attempt. Record the environment, digest, time,
   test result and sanitized evidence. Use test accounts and permitted test
   content.
5. If a release fails after rollout, identify the last known-good digest and
   check that it can run against the current schema and media references before
   redeploying it. An image rollback switches code and static assets.
   Database changes and R2 objects require their own recovery decisions.
   Repeat the identity, health, sign-in and media checks after recovery.

| Symptom | First place to check |
| --- | --- |
| PR fails `CI Gate` | Open the failed dependency job and review its output for the same commit. |
| Production stops after publishing the candidate | Open `Prepare Production Assets` and inspect the rclone installation, access and immutable-copy output. |
| Actions says `Deployment requested`, old release still serves | Open the Coolify deployment and compare resolved and running digests. |
| Staging redirects to Cloudflare Access during evaluation | Check the Access setting for the staging app hostname against the evaluation note. |
| App opens but protected audio fails | Check the learner session and the trusted R2 object response for the exact referenced key, content type and environment. |

[Coolify verification guidance](../../README.md#coolify-configuration) · [Staging validation and rollback quickstart](../../src/specs/006-littlebird-toeic-repair/quickstart.md)
