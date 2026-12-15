# Verify Birdie with PostgreSQL lesson sources

Use the Go and Node versions in [requirements.txt](../../../requirements.txt). Run the commands from the root of the RAG worktree. Set `TEST_DATABASE_URL` to a disposable PostgreSQL database whose user can create schemas.

## Mock provider tests

```powershell
Push-Location src
go test -count=1 ./server/modules/birdie
go test -count=1 -v ./server/cmd/api -run '^TestBirdieRAGWithMockProvider$'
Pop-Location
```

The router test seeds published lesson content and an owned attempt in PostgreSQL, then republishes the lesson. The mock provider reads only the excerpts delivered in the prompt. Review must cite and explain the pinned question. The test also checks the token budget after two successful requests and zero reservations for rejected requests.

## Browser fixture

```powershell
Push-Location src/client
npm ci
npm run build
Pop-Location
$browserDeps = Join-Path ([IO.Path]::GetTempPath()) 'littlebird-rag-browser'
npm install --prefix $browserDeps --no-save playwright
$env:NODE_PATH = Join-Path $browserDeps 'node_modules'
& (Join-Path $browserDeps 'node_modules/.bin/playwright.cmd') install chromium
$env:BIRDIE_E2E_MODE = 'browser'
Push-Location src
go test -count=1 -v ./server/cmd/api -run '^TestBirdiePageAccessBrowser$'
Pop-Location
```

With an installed Chrome, set `BIRDIE_CHROME_PATH` to its executable and skip the Chromium download. The browser fixture verifies sources on teaching and submitted lesson review, free chat on Map and question-only prep, and the absence of Birdie on the active answering screen.

## Runtime settings

Configure the Cloudflare Workers AI provider and database using the repository's [environment example](../../../.env.example). Enable `BIRDIE_RAG_ENABLED=true` after approving the content that may be sent to the model.

- Set `BIRDIE_APPROVED_LESSONS` to a comma-separated list of approved `lesson_id@published_version` values. Obtain the version from the published lesson manifest. Approve each new edition separately.
- Set `BIRDIE_APPROVED_QUESTIONS` to the approved `question_id@version` values pinned in lesson attempts. Approve question-linked reading passages separately in `BIRDIE_APPROVED_RESOURCES`.
- Open an approved teaching lesson and use **Ask with sources** with a term from its teaching. Then open a submitted lesson review with an approved question and ask about its explanation. Both should display a source from their context. An unrelated query should return `INSUFFICIENT_CONTEXT` without consuming quota.
