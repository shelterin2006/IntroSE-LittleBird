# Implementation Plan · TASK-77 · Birdie trên staging và production

**Nhánh** `fix/TASK-77-birdie-deploy` · **Nền** staging 3663b8c · **Ngày** 13/12/2026 · [Jira](https://nguyendiepthan.atlassian.net/browse/TASK-77) · [Đặc tả](spec.md)

## Summary

Khôi phục ba thao tác Birdie trên từng domain bằng credential Gemini hiện hành. Ưu tiên đối chiếu cấu hình runtime với Giang, kiểm chứng bằng cùng một ca chat chữ, sau đó kiểm thử review và gợi ý. Chỉ sửa code tại tầng đã tái hiện lỗi. Kết quả khảo sát hiện tại nằm trong [research.md](research.md). Trạng thái triển khai và live test đều đang chờ.

## Technical Context

Ứng dụng web React/React DOM 19.3.1, Vite 8.3.6, TypeScript strict 6.0.3, Node 24.22.x, Phaser 4.2.1 theo requirements.txt. Widget React DOM theo quyết định frontend-tech-stack. Backend Go 1.27, toolchain go1.27.3, chi, pgx, PostgreSQL, Gemini qua HTTPS. GHCR → Coolify → Nginx → Go. Kiểm thử Go, client và trình duyệt trên hai môi trường. Deadline tổng 15 giây, chừa 1 giây trả kết quả và giới hạn 600 token đầu ra mỗi lượt. Primary tối đa 7 giây khi có thể fallback sang văn bản. Review cần ảnh được dùng phần thời gian còn lại dành cho provider.

## Constitution Check

Trước thiết kế và sau rà soát thiết kế, phương án phù hợp stack, phân quyền learner phía server, tối thiểu hóa dữ liệu gửi đi, truy vấn tham số hóa và ngân sách Free Tier. Kiểm chứng thực tế theo [quickstart](quickstart.md). Tránh tải đồng thời lên Gemini thật, dùng double cho regression tải. Không phát sinh UI mới, dependency, migration hoặc biến mới trong thiết kế. Nếu phát sinh biến khi sửa, cập nhật .env.example bằng placeholder cùng commit. Lưu AI-LOG và kết quả lint/test trong PR có review độc lập vào staging. Release qua PR staging → main.

## Project Structure

Tài liệu tại src/specs/009-task-77-birdie-deploy gồm [spec](spec.md), [nghiên cứu](research.md), [quota](data-model.md), [hợp đồng](contracts/birdie.md), [kiểm thử](quickstart.md) và kế hoạch này.

| Tầng | Tệp kiểm tra theo trình tự |
| --- | --- |
| Trình duyệt | src/client/features/birdie/BirdieWidget.tsx → birdie-api.ts → src/client/shared/api.ts |
| Triển khai | .github/workflows/deploy.yml, reusable-coolify.yml, docker/Dockerfile, docker/entrypoint.sh |
| Phiên và startup | src/server/cmd/api/main.go → src/server/modules/birdie/{config,runtime,http}.go |
| Ngữ cảnh | Trong module birdie, resolver.go, review.go, practice.go, egress.go |
| Sinh và kiểm tra | service.go, quota.go, quota_postgres.go, gemini.go, dispatch.go, validator.go |

## Trình tự thực hiện

### 1. Tái hiện cùng Giang trước khi thay đổi (AC4)

1. Giang xác nhận domain, SHA và digest đang chạy, giờ deploy, DB đích và trạng thái migration ở từng app. Ghi phiên bản cấu hình có thể phục hồi trong secret manager. Diệp Thân dùng learner kiểm thử, cùng phiên bản trình duyệt và câu mẫu trong [hợp đồng](contracts/birdie.md). Ưu tiên so local cùng SHA server để tách sai khác phiên bản.
2. Theo dõi Network từ đăng nhập qua /api/v1/auth/me, availability đến chat. Ghi method, path, status, error code, UTC, thời gian và quota trước/sau. Nếu widget ẩn, phân biệt màn làm bài với lỗi availability. Ghép thời điểm với access log Nginx, log khởi động và log Go. Dừng tại tầng lỗi đầu tiên.
3. So sánh từng biến theo hợp đồng ở process Go thực tế với cấu hình Coolify. Chỉ ghi boolean và kết quả parse cho secret. Kiểm tra đúng môi trường runtime, tránh nhầm biến build. Nếu local hiện cũng fail, khôi phục baseline từ cấu hình đã được xác nhận rồi chạy lại, ghi riêng hai kết quả.

### 2. Phân loại theo dấu hiệu quan sát được (AC1–AC3)

| Dấu hiệu | Xác minh và xử lý nhỏ nhất |
| --- | --- |
| /health xanh, /api/* 503 service_unavailable | Kiểm tra log static mode, DATABASE_URL, kết nối PostgreSQL, migrate và tiến trình Go. |
| HTML/404 trước handler | Kiểm tra reverse proxy ngoài và location /api/ giữ nguyên path. Client dùng /api/birdie, tránh rewrite thành /api/v1/birdie. |
| 401 hoặc 403 | Kiểm tra session mới và session cũ sau auth/me, path /api, domain, Secure, role. Với ORIGIN_DENIED so Host và Origin public xuyên proxy. Giữ kiểm tra cross-origin. |
| availability 503 AI_UNAVAILABLE | Tìm log “FG08 Birdie disabled”. Thiếu enabled có thể tắt âm thầm. Kiểm tra lần lượt key, cờ xác minh, limits, JSON windows, image cost và quyền khởi tạo quota. |
| 503 QUOTA_STORAGE_UNAVAILABLE hoặc POLICY_UNAVAILABLE | Đối chiếu 0022, quyền đọc/ghi, pool, truy vấn session và quyền đọc dữ liệu học. |
| 400/404/422 chỉ ở review | Kiểm tra ID, chủ sở hữu, trạng thái submitted, phiên bản pin, danh sách duyệt và R2. Dùng fixture hợp lệ, giữ kiểm tra quyền. |
| 429 RATE_LIMITED | Kiểm tra bootstrap, reset UTC, số lượt user/global, dự toán token từng cửa sổ theo [data-model](data-model.md). |
| 429 PROVIDER_RATE_LIMIT hoặc PROVIDER_COOLDOWN | Đối chiếu thời hạn cooldown và usage toàn tài khoản. Chờ hết cửa sổ, giảm tần suất. |
| 503 INVALID_CREDENTIALS | Giang xác nhận secret đúng app, quyền key và tài khoản bằng probe giới hạn. Nếu key bị thu hồi, ghi blocker cho chủ tài khoản. |
| availability đạt, chat 503 AI_UNAVAILABLE hoặc gateway timeout | Đối chiếu log “birdie upstream rejected request”, status/reason, DNS/TLS outbound generativelanguage.googleapis.com:443, thời gian proxy so với 15 giây, schema, validation và quyền lúc trả kết quả. Tách lỗi text với lỗi ảnh. |

### 3. Xác minh token và khắc phục staging (AC1–AC2)

1. Giang đối chiếu Free Tier, quyền hai model, giới hạn theo model và giới hạn chung, chi phí ảnh, chính sách dữ liệu. Lập bảng phân bổ theo [data-model](data-model.md) kể cả local và probe. Chạy probe opt-in trên máy backend được phép theo quickstart. Xác nhận từng model trả schema hợp lệ trước khi bật. Nếu chỉ thiếu ngân sách, đặt lịch chạy theo cửa sổ.
2. Khi xác nhận lỗi cấu hình, cập nhật đúng nhóm biến runtime staging, redeploy cùng digest, kiểm tra replica mới và log khởi tạo. Kiểm tra bootstrap trước smoke. Đối chứng request cũ. Ghi biến nào đã thay đổi bằng tên và nguyên nhân.
3. Nếu cấu hình hợp lệ mà vẫn lỗi, thêm test tái hiện nhỏ nhất trước khi sửa. Với startup khó phân biệt, tách reason cố định cho flag, key thiếu, windows, image cost, quota DB tại config.go/runtime.go và log một lần ở main.go. Test config_test.go và router bằng giá trị giả, assert log sạch. Với lỗi proxy, test image qua entrypoint bằng session thật. Với provider, tái hiện trong gemini_test.go bằng upstream giả rồi sửa mapping hoặc payload đúng lỗi. Với review, test review_test.go và resolver_test.go theo phiên bản pin. Chạy lại test thất bại và bộ liên quan. Giữ hợp đồng HTTP.
4. Kiểm tra fallback tối đa một lần khi deadline primary, model limit hoặc output sai, còn thời gian và review không bắt buộc ảnh. Xác minh quyền lại trước fallback và giao kết quả, đặt chỗ riêng. Dùng mock cho mất quyền, lỗi key, shared cooldown và 5xx. Chỉ chạy ép lỗi trong harness cô lập.

### 4. Phát hành và hoàn tác (AC1–AC4)

Workflow production ở cbca339 dừng trong bước cài rclone. Giữ phiên bản và SHA-256 đã pin. Đổi tên biến cài đặt để rclone không đọc giá trị phiên bản cho cờ boolean `--version`. Kiểm tra lại bước cài trước khi phát hành, và đối chiếu [bằng chứng triển khai](test-evidence.md).

Chạy đủ ma trận staging. Nếu có thay đổi code, kiểm tra PR, CI và digest sau merge. Sau khi staging đạt, Giang kiểm tra cấu hình riêng của production và bản phát hành được promote. Áp dụng thay đổi tối thiểu, thử một chat chữ trước, sau đó chạy đủ ma trận trên domain production. Ghi kết quả độc lập kể cả khi dùng cùng digest.

Dừng rollout khi mất auth, lỗi lộ dữ liệu, vượt ngân sách hoặc luồng chính fail. Phục hồi phiên bản cấu hình và digest trước đó trên môi trường bị ảnh hưởng. Nếu cần cô lập Birdie, đặt BIRDIE_ENABLED=false và redeploy, xác nhận đăng nhập và bài học hoạt động. Giữ lịch sử quota. Ghi trạng thái fail, điều kiện thử lại và người phụ trách.

## Complexity Tracking

Tận dụng dịch vụ FG08 và quy trình phát hành hiện có. Phần cần phối hợp liên môi trường là ngân sách tài khoản chung. Kiểm chứng nghiệm thu còn phụ thuộc dữ liệu runtime của Giang và kết quả chạy thật.
