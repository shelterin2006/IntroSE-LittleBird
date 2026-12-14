# Chạy thử Birdie RAG với dữ liệu mẫu

Dùng Go và Node theo `requirements.txt`. Các lệnh PowerShell dưới đây chạy từ thư mục gốc của worktree RAG. PostgreSQL phải là database local dùng cho kiểm thử với tài khoản có quyền tạo schema.

## Chạy API với mock model

```powershell
docker run --rm -d --name littlebird-rag-db -e POSTGRES_PASSWORD=local-rag-demo -p 127.0.0.1:55478:5432 postgres:18-alpine
docker exec littlebird-rag-db pg_isready -U postgres
$env:TEST_DATABASE_URL = 'postgres://postgres:local-rag-demo@127.0.0.1:55478/postgres?sslmode=disable'
Push-Location src
go test -count=1 ./server/modules/birdie
go test -count=1 -v ./server/cmd/api -run '^TestBirdieRAGWithMockProvider$'
Pop-Location
```

Đợi `pg_isready` báo sẵn sàng trước khi chạy test. Test tạo learner và schema riêng, gọi router với session thật và chạy retriever, prompt, quota và kiểm tra trích dẫn. HTTP transport mô phỏng model bằng cách đọc đoạn đã lấy từ prompt và trả lại bằng schema thật. Fixture tạo cấu hình Birdie trong tiến trình test. Giữ database để chạy trình duyệt nếu cần.

## Chạy trên trình duyệt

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

Nếu dùng Chrome đã cài, có thể đặt `BIRDIE_CHROME_PATH` tới `chrome.exe` và bỏ qua bước cài Chromium.

Để tự thao tác, đặt `BIRDIE_E2E_MODE=manual` và chạy cùng test với `-timeout=35m`. Mở URL review đã nộp và dùng learner tạm do lệnh hiển thị. Chọn một câu hỏi, mở Birdie, nhập `When do I use since and for?` rồi bấm **Ask with sources**. Kết quả có nguồn **Since và for chỉ thời gian**. Kiểm tra nút tương tự trên một lesson có teaching hiển thị. Trên Map và phần chuẩn bị lesson chỉ có câu hỏi, Birdie chỉ hiện thao tác chat thường. Bấm Ctrl+C khi xong rồi dừng container thử nghiệm bằng `docker stop littlebird-rag-db`.

## Dùng backend bình thường

Đặt `BIRDIE_RAG_ENABLED=true` cùng [cấu hình Gemini cho Birdie](../009-task-77-birdie-deploy/contracts/birdie.md). Bộ dữ liệu nằm trong `src/server/modules/birdie/knowledge_demo.json` và được nhúng khi build. Mock chỉ được nạp bởi test. Mọi môi trường mặc định tắt RAG. Duyệt nội dung và kiểm tra quota tài khoản trước khi bật ở môi trường dùng chung.

## Kết quả kiểm thử local

- Go 1.27.3 với PostgreSQL thử nghiệm trên Linux chạy qua toàn bộ suite. Client build và 261 test qua với Node 24.22.0.
- Router trả nguồn `since-and-for` và giảm quota từ 10 xuống 9. RAG tắt, session thiếu và câu ngoài corpus đều không gọi mock model. Unit test từ chối trích dẫn rỗng, lặp và ID ngoài tập đã truy xuất.
- Kiểm thử Chrome trước khi giới hạn RAG đã xác nhận giao diện hiển thị tựa nguồn. Kịch bản hiện tại kiểm tra nguồn trong review lesson, chat thường trên Map và phần chuẩn bị lesson, cùng việc ẩn Birdie trên màn đang làm bài.
- Smoke test dùng Gemini thật cho câu mẫu về *since* và *for* đã qua xác thực schema và trả đúng nguồn `since-and-for`. Kiểm thử staging và duyệt tài liệu ngoài demo còn chờ.
