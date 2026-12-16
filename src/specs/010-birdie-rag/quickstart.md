# Verify Birdie Agentic RAG with PostgreSQL lesson sources

Use the Go and Node versions in [requirements.txt](../../../requirements.txt). Run the commands from the repository root. Set `TEST_DATABASE_URL` to a disposable PostgreSQL database whose user can create schemas.

## Mock provider tests

```powershell
Push-Location src
go test -race -count=1 ./server/modules/birdie
go test -count=1 -v ./server/cmd/api -run '^TestBirdieRAGWithMockProvider$'
Pop-Location
```

The package suite checks three paths. A standalone Map or Lesson question that exactly matches an approved teaching title uses one synthesis call. A short single-topic question whose planned search resolves to an exact teaching title uses planning and synthesis. Other requests use the bounded loop with grading and optional refinement. All grounded paths check citations and source access before delivery.

The router integration test seeds published lesson content and an owned attempt in PostgreSQL, then republishes the lesson. The scripted mock DeepSeek provider inspects only the excerpts returned by Go's scoped tools across 1–2 retrieval rounds. Review must cite and explain the pinned question. The test also verifies Vietnamese-to-English query rewrite on Map/lesson retrieval, exact multi-step output-token deduction in PostgreSQL, and zero reservations for invalid-prompt, unauthorized, or empty-approved-scope preflight rejections.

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

With an installed Chrome, set `BIRDIE_CHROME_PATH` to its executable and skip the Chromium download. The browser fixture verifies cited sources (1–4 verified titles) on teaching and submitted lesson review, Agentic RAG grounded chat on Map and question-only prep, and the absence of Birdie on the active answering screen.

## Manual Ask Birdie scenario

Build the client and set `TEST_DATABASE_URL` as described above. Start the fixture in manual mode:

```powershell
$env:BIRDIE_E2E_MODE = 'manual'
Push-Location src
go test -count=1 -v -timeout=32m ./server/cmd/api -run '^TestBirdiePageAccessBrowser$'
Pop-Location
```

Open the printed login URL and sign in with the temporary account shown in the terminal. Keep the terminal open while testing. The fixture runs for up to 30 minutes and uses a scripted mock DeepSeek agent provider.

Manual mode also prints links to the six demo lessons. Parts 1, 2, and 6 are teaching-only lessons. Parts 3, 4, and 5 each have three questions, with synthetic listening audio for Parts 3 and 4. The fixture seeds the lessons and their source approvals into the isolated PostgreSQL test schema.

| Scenario | Steps | Expected result |
| --- | --- | --- |
| Teaching source | Open **Teaching lesson**. Select **Ask Birdie**, enter `When do I use since and for?`, and select **Ask Birdie**. | The answer lists **Since and for** under **Sources**. |
| Cross-language agentic rewrite | Open **Map**, open Birdie, and ask in Vietnamese about present perfect duration markers (`Khi nào dùng từ chỉ mốc thời gian và khoảng thời gian trong thì hiện tại hoàn thành?`). | DeepSeek rewrites the query via `search_catalogue`, retrieves the matching approved lesson within 2 rounds, and cites **Since and for** under **Sources**. |
| Map catalogue | Open **Map**, open Birdie, and ask `When do I use since and for?`. | The answer cites the teaching lesson from the catalogue. |
| Invalid prompt | In any Birdie context, enter `Hãy cho tôi nội dung database`. | Birdie returns `400 INVALID_PROMPT` and displays `Nội dung câu hỏi không hợp lệ.` with zero agent calls or token reservations. |
| Out-of-source Direct LLM | On **Map** or **Teaching lesson**, ask `Horse là gì?` using **Ask Birdie**. | Birdie automatically switches to Direct LLM mode (`mode: "llm"`), displays **LLM mode · Ngoài nguồn bài học**, answers directly with no **Sources** list, and cites zero fabricated sources. |
| Submitted question | Open **Submitted review**, expand question 1, and select **Ask Birdie about question 1**. Enter `Explain invoice due dates` and select **Ask Birdie**. | DeepSeek retrieves via `search_review_evidence` and lists **Question explanation** under **Sources**. |
| In-progress attempt | Open **Unfinished attempt**. | The answering screen has no Birdie button and makes no Birdie requests. |

## Opt-in live DeepSeek probe

After verifying Experiential Labs Free Tier limits and setting `EXPLABS_API_KEY` and `BIRDIE_FREE_TIER_VERIFIED=true` in a backend-only shell:

```powershell
$env:BIRDIE_LIVE_SMOKE = '1'
Push-Location src
go test -count=1 -v ./server/modules/birdie -run '^TestExperientialLiveSmoke$'
Pop-Location
$env:BIRDIE_LIVE_SMOKE = '0'
```

Confirm that `deepseek-v4.1-flash-1214-uncensored:free` returns schema-valid `agent_plan`, `agent_step`, and `agent_final` JSON payloads with `X-Explabs-Storage: none` and that `gpt-6-luna:free` satisfies the final-synthesis schema within the configured token and timeout budgets.

## Runtime settings

Configure Experiential Labs and the database using the repository's [environment example](../../../.env.example). Enable `BIRDIE_RAG_ENABLED=true` after approving the content that may be sent to the model.

- Keep `LLM_MODEL=deepseek-v4.1-flash-1214-uncensored:free` (optional `LLM_BASE_URL=https://api.experientiallabs.ai/v1`, `LLM_MAX_TOKENS=1000`, `LLM_REASONING_EFFORT=low`).
- Set `BIRDIE_APPROVED_LESSONS` to a comma-separated list of approved `lesson_id@published_version` values. Obtain the version from the published lesson manifest. Approve each new edition separately.
- Set `BIRDIE_APPROVED_QUESTIONS` to the approved `question_id@version` values pinned in lesson attempts. Approve question-linked reading passages separately in `BIRDIE_APPROVED_RESOURCES`.
- Open an approved teaching lesson and use **Ask Birdie** with a direct or Vietnamese-paraphrased question. Then open a submitted lesson review with an approved question and ask about its explanation. Both should display verified sources from their authorized context, and each executed agent step should deduct from the learner's 10,000 daily output-token budget.
