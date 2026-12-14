# TASK-77 · Bằng chứng triển khai

## Chuyển sang Gemini ngày 14/12/2026

- Smoke test từ nhánh PR #46 xác nhận cả Gemini 3.1 Flash-Lite và Gemini 3.5 Flash-Lite trả đúng schema cho câu hỏi mẫu. Ca ảnh tổng hợp trên model chính cũng đạt. Lần chạy đầu ghi nhận HTTP 503 tạm thời ở ca chữ trên model chính. Cả ba ca đạt khi chạy lại.
- Test package Birdie và API, `go vet ./...` và `go build ./...` đều đạt. `go test ./...` gặp ca Unix socket của FG07 trên Windows. Ca này cũng lỗi trên workspace gốc và mã FG07 giống `staging`.
- Kiểm thử trên staging vẫn cần image chứa bản chuyển đổi, key Gemini và hạn mức đã xác minh trong Coolify.

## Hiện trạng ngày 13/12/2026

- Staging `3663b8c` có trạng thái deploy success trên GitHub. Cả `/api/v1/health` và `/api/birdie/availability` trên staging trả 302 sang Cloudflare Access với request công khai. Vì chưa có phiên được cấp quyền, request chưa xác nhận tình trạng Go, PostgreSQL hay Groq.
- Production `cbca339` chứa Birdie trong mã nguồn và đã build image. Release gần nhất dừng khi rclone đọc biến `RCLONE_VERSION=v1.76.0` dành cho bước cài như giá trị boolean của cờ `--version`. SHA-256 của archive đã đạt, bước deploy và publish tag bị skip. Trạng thái container thực tế vẫn cần đối chiếu Coolify. [GitHub Actions](https://github.com/shelterin2006/IntroSE-LittleBird/actions/runs/48237149643/job/148077674467)
- Danh mục công khai xác nhận cả hai model hiện có hỗ trợ structured output, Qwen tính 2048 token mỗi ảnh. Vẫn cần xác minh quyền và hạn mức của tài khoản ứng dụng trước khi bật Birdie. [Structured Outputs](https://console.groq.com/docs/structured-outputs) · [Images and Vision](https://console.groq.com/docs/vision)

## Kiểm thử local

| Kiểm tra | Kết quả |
| --- | --- |
| Go 1.27.3, baseline module Birdie và API | Pass, trước khi nạp DB thử nghiệm. Probe Groq opt-in bị skip |
| TestLoadConfig và TestNewRuntimeIdentifiesInvalidSettings | Fail trước sửa do toàn bộ lý do chung, pass sau sửa. Test kiểm tra chuỗi định danh và loại bỏ dữ liệu giả nhạy cảm |
| `go test -count=1 ./server/modules/birdie ./server/cmd/api` | Pass với PostgreSQL local, gồm persistence qua restart và router có session |
| `TestBirdiePageAccessBrowser` | Pass với Chrome, PostgreSQL, model double. Map, Lesson Prepare và review đã nộp trả 200. Màn làm bài không gửi request Birdie |
| `go vet ./...` và `go build ./...` | Pass |
| Bước cài rclone từ workflow trên Linux | Tái hiện lỗi trong bước cũ. Bước mới xác minh SHA-256, in `rclone v1.76.0` và ghi `GITHUB_PATH` thành công. Không chạy copy R2 |
| Actionlint cho promote-r2.yml và Markdown lint cho đặc tả 009 | Pass |
| `npm test` và `npm run build` | Pass, 260 test trong 39 file. Node local 24.11.0, CI dùng baseline dự án |
| `go test -count=1 ./...` trên Windows | Tất cả package trừ `fg07devconfig` pass. Ca có Unix socket không nhận đường dẫn tuyệt đối kiểu Unix trên Windows |
| `go test -count=1 ./...` trên Linux | Toàn bộ package pass với Go 1.27.3 và PostgreSQL local, bao gồm `fg07devconfig` |

## Chờ kiểm thử môi trường

| Môi trường | Trạng thái | Điều kiện để chạy |
| --- | --- | --- |
| Staging | Đã tái hiện lỗi Groq với phiên learner được cấp quyền. Log Coolify ghi upstream 403 | Xác minh quyền của credential và hạn mức Groq. Chạy lại ma trận sau khi khắc phục |
| Production | Coolify xác nhận domain `https://littlebird.shel.id.vn`. Chưa có evidence Birdie live | Xác nhận bản đang chạy. Phát hành qua publish/deploy sau khi staging đạt và có fixture theo từng môi trường |

`GROQ_API_KEY` chưa có trong shell và `.env` của workspace. Các bài kiểm thử local không tiêu thụ quota Groq.

## Tái hiện trên staging ngày 13/12/2026

Source `src/luongcode.zip` mô tả hai tầng truy cập. Cloudflare Access cấp phiên ở trước ứng dụng. Coolify cấp cấu hình runtime riêng cho staging và production. Adminer phục vụ truy cập DB staging. Lần kiểm tra này đi qua trang ứng dụng staging với phiên được cấp quyền.

| Bước | Kết quả | Độ trễ quan sát |
| --- | --- | --- |
| Đăng nhập ứng dụng sau Cloudflare Access | HTTP 200 | 1.341 ms |
| Đọc availability trước chat | HTTP 200, `available=true`, còn 10 lượt, `no-store` | 256 ms |
| Gửi một yêu cầu `EXPLAIN_CONTENT / FREE_CHAT` với câu TOEIC mẫu | HTTP 503, `INVALID_CREDENTIALS`, `no-store` | 327 ms |
| Đọc lại availability | HTTP 200, `available=true`, còn 9 lượt | 245 ms |

`groq.go` ánh xạ HTTP 401 và 403 từ Groq vào `INVALID_CREDENTIALS`. Staging đã qua Cloudflare, session và khởi tạo Birdie. Runtime Logs của app staging ghi `birdie upstream rejected request` lúc `2026-12-13T08:55:24Z` với `status=403` và `reason=invalid_credentials`. Đây là mã upstream quan sát được. Log ghi loại lỗi chung nên chưa xác định được chính sách Groq nào từ chối yêu cầu. Coolify hiển thị app staging đang Running và có mục `GROQ_API_KEY` trong cấu hình. Lượt smoke dừng sau một request thất bại. Digest đang chạy và hạn mức tài khoản vẫn cần xác minh.
