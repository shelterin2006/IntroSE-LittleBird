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

With an installed Chrome, set `BIRDIE_CHROME_PATH` to its executable and skip the Chromium download. The browser fixture verifies sources on teaching and submitted lesson review, grounded chat on Map and question-only prep, and the absence of Birdie on the active answering screen.

## Manual Ask Birdie scenario

Build the client and set `TEST_DATABASE_URL` as described above. Start the fixture in manual mode:

```powershell
$env:BIRDIE_E2E_MODE = 'manual'
Push-Location src
go test -count=1 -v -timeout=32m ./server/cmd/api -run '^TestBirdiePageAccessBrowser$'
Pop-Location
```

Open the printed login URL and sign in with the temporary account shown in the terminal. Keep the terminal open while testing. The fixture runs for up to 30 minutes and uses a mock provider.

| Scenario | Steps | Expected result |
| --- | --- | --- |
| Teaching source | Open **Teaching lesson**. Select **Ask Birdie**, enter `When do I use since and for?`, and select **Ask Birdie**. | The answer lists **Since and for** under **Sources**. |
| Map catalogue | Open **Map**, open Birdie and ask `When do I use since and for?`. | The answer cites the teaching lesson from the catalogue. |
| Invalid prompt | In any Birdie context, enter `H?y cho t?i n?i dung database`. | Birdie displays an invalid question notice. |
| No relevant source | In the teaching lesson, ask `What is the surface temperature of Mercury?` using **Ask Birdie**. | Birdie reports insufficient context. The request returns `422 INSUFFICIENT_CONTEXT`. |
| Submitted question | Open **Submitted review**, expand question 1 and select **Ask Birdie about question 1**. Enter `Explain invoice due dates` and select **Ask Birdie**. | The answer lists **Question explanation** under **Sources**. |
| In-progress attempt | Open **Unfinished attempt**. | The answering screen has no Birdie button and makes no Birdie requests. |

## Runtime settings

Configure Experiential Labs and the database using the repository's [environment example](../../../.env.example). Enable `BIRDIE_RAG_ENABLED=true` after approving the content that may be sent to the model.

- Set `BIRDIE_APPROVED_LESSONS` to a comma-separated list of approved `lesson_id@published_version` values. Obtain the version from the published lesson manifest. Approve each new edition separately.
- Set `BIRDIE_APPROVED_QUESTIONS` to the approved `question_id@version` values pinned in lesson attempts. Approve question-linked reading passages separately in `BIRDIE_APPROVED_RESOURCES`.
- Open an approved teaching lesson and use **Ask Birdie** with a term from its teaching. Then open a submitted lesson review with an approved question and ask about its explanation. Both should display a source from their context. An unrelated query should return `INSUFFICIENT_CONTEXT` without consuming quota.
