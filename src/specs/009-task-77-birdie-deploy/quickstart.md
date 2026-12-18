# Kiểm thử TASK-77 khi triển khai

Các bước dưới đây dành cho đợt thực hiện. Dùng phiên bản trong requirements.txt, PostgreSQL thử nghiệm riêng, hai learner tổng hợp, một tài khoản sai role và bài đã nộp với nội dung được phép gửi. Xác nhận [cấu hình](contracts/birdie.md) và ngân sách với Giang. Chỉ nạp secret vào tiến trình backend bằng cơ chế bảo mật hiện hành. Go đọc biến process, cần kiểm tra cách nạp .env khi khởi động.

## 1. Regression cô lập

Từ src, đặt TEST_DATABASE_URL tới DB dùng một lần có quyền tạo schema. Tắt live khi chạy suite thường.

```powershell
$env:BIRDIE_LIVE_SMOKE='0'
go test -count=1 -v ./server/modules/birdie ./server/cmd/api -run 'Birdie|Quota|Experiential|Config'
go test -count=1 ./...
go vet ./...
go build ./...
```

Từ src/client chạy lần lượt npm ci, npm run typecheck, npm test và npm run build. Chạy lint theo .github/workflows/lint.yml và kiểm tra test bị skip. Dùng mock cho timeout, 429 theo model/chung, output lỗi, từ chối quyền, thiếu usage và restart. Với Playwright và DB thử nghiệm, chạy fixture page access theo [FG08](../007-fg08-birdie-ai/quickstart.md). Xác nhận mở được ở trang hỗ trợ khi tab khác đang làm bài.

## 2. Probe dùng token thật

Chỉ sau khi xác minh tài khoản, quyền và mức tiêu thụ, dùng shell backend riêng tại src với EXPLABS_API_KEY, BIRDIE_FREE_TIER_VERIFIED=true và TEST_DATABASE_URL thử nghiệm. Hai probe model đầu gọi trực tiếp ngoài quota DB của app. Probe HTTP dùng schema tạm và principal giả. Dự trù ít nhất ba lần gọi, cộng dự phòng fallback. Chạy từng lệnh, kiểm tra ngân sách giữa các lần, dừng khi có lỗi.

```powershell
$env:BIRDIE_LIVE_SMOKE='1'
go test -count=1 -v ./server/modules/birdie -run '^TestExperientialLiveSmoke$'
go test -count=1 -v ./server/modules/birdie -run '^TestBirdieLiveHTTP$'
$env:BIRDIE_LIVE_SMOKE='0'
```

Yêu cầu PASS từng subtest, ghi tổng token nếu có. Tắt live cả khi dừng sớm. Chỉ dùng probe này để xác minh credential, schema, HTTP và persistence. Kiểm tra tiếp qua phiên thật để xác minh runtime, egress và proxy. Với local, dùng DB đã migrate theo README, từ src chạy go run ./server/cmd/api, từ src/client chạy npm run dev ở terminal riêng. Giữ script tạo learner/seed của FG08 trong môi trường thử nghiệm cô lập.

## 3. Ma trận trên từng domain

Áp dụng migration 0023 trước khi khởi động bản mới. Thanh Birdie hiển thị phần trăm còn lại của ngân sách 10.000 token đầu ra cho mỗi người trong ngày UTC. Giới hạn dùng chung tiếp tục tính token đầu vào và đầu ra, kể cả các lượt đã ghi trước migration.

Lặp theo thứ tự local, staging, production. Dùng DevTools Network và log đã lọc của đúng app. Ghi giờ UTC trước mỗi ca, chờ quota khi cần. Với Agentic RAG dùng DeepSeek, mỗi request hợp lệ dùng 2–3 lượt gọi DeepSeek (lập kế hoạch, đánh giá/tinh chỉnh tùy chọn, tổng hợp) và dự phòng tối đa 1 lượt fallback Luna cho bước tổng hợp cuối trong deadline 25 giây.

| Ca | Thao tác | Kết quả cần thấy |
| --- | --- | --- |
| A · AC1 | Login, mở Map bằng B và nút, đóng bằng Escape, mở ở Lesson prepare | availability 200, quota và UI hoạt động, no-store |
| B · AC1–2 | Gửi câu mẫu FREE_CHAT | chat 200, trả lời đúng câu hỏi trên UI, thanh phần trăm giảm theo token đầu ra và vẫn đúng sau reload |
| C · AC1–3 | Mở review Lesson và Placement đã nộp, thử câu sai Part 5 và Part 7 có tài liệu | EXPLAIN_MISTAKE 200, giải thích khớp phiên bản câu và dẫn chứng, không lộ bài khác |
| D · AC1–2 | Mở câu đã duyệt cần ảnh Part 1 | Luna dùng ảnh đúng bản, 200, không fallback text khi ảnh bắt buộc |
| E · AC1 | Bật `BIRDIE_RAG_ENABLED=true`, dùng **Ask Birdie** (Agentic RAG với DeepSeek) ở Map, phần teaching hoặc bài lesson review đã duyệt (kể cả câu diễn đạt tiếng Việt cần viết lại query), rồi thử một câu ngoài nguồn và một prompt không hợp lệ | Câu có nguồn trả 200 và hiện 1–4 nguồn đã xác thực, quota giảm đúng theo tổng token các bước agent. Câu ngoài nguồn trả `422 INSUFFICIENT_CONTEXT` (0 lượt gọi model nếu phạm vi không có nguồn đã duyệt). Prompt không hợp lệ trả `400 INVALID_PROMPT` với 0 lượt gọi model |
| F · AC3 | Phiên hết hạn, sai role, review của learner thử nghiệm thứ hai, nội dung thiếu phê duyệt, màn làm bài | 401, 403, 404 hoặc lỗi context phù hợp từng ca. Các yêu cầu bị từ chối dùng 0 lượt gọi model. Widget ẩn trên màn làm bài |
| G · AC2 | Đọc quota sau redeploy theo lịch, đối chiếu với record hiện có trong cùng kỳ | Không reset lượt hoặc mất cooldown do restart, thời gian API trong deadline |

## 4. Bằng chứng AC4

Mỗi môi trường lưu một bản ghi cho từng ca trước và sau sửa. Ví dụ cấu trúc hàng báo cáo:

| UTC | Domain, SHA/digest | Ca, fixture | HTTP, mã lỗi | ms | Lượt trước/sau | Provider, token nếu có | Kết quả, link |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Chờ chạy | staging | B | — | — | — | — | Chờ |
| Chờ chạy | production | B | — | — | — | — | Chờ |

Ghi nguyên nhân đã xác minh, thay đổi tối thiểu và người kiểm tra. Lưu ảnh hoặc video liền mạch trên từng domain với trạng thái UI và Network đã che nội dung, kèm log chỉ gồm metadata. Loại key, cookie, ID cá nhân, prompt, câu trả lời và HAR thô. Gắn link evidence vào TASK-77 khi nghiệm thu. Ca thiếu fixture, key, quyền hoặc quota ghi BLOCKED. Chỉ đánh PASS khi có bằng chứng thực tế.
