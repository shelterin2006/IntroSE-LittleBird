# Phase 0 · Căn cứ và quyết định

Khảo sát staging 3663b8c ngày 13/12/2026. Jira có mô tả lỗi theo môi trường, chưa có log hoặc bình luận. Các giả thuyết dưới đây cần đối chứng trên server.

| Quyết định | Căn cứ | Phương án đã cân nhắc |
| --- | --- | --- |
| Kiểm tra runtime từng app Coolify trước | docker/docker-compose.yml đọc ../.env local. docker/Dockerfile đóng gói ứng dụng. .github/workflows/deploy.yml gọi reusable-coolify.yml qua webhook. Token deploy chỉ xác thực Coolify. | Đưa key vào build khiến secret đi theo image được promote. |
| Xác thực key hiện hành với Giang | .env tại workspace có API_KEY, thiếu GROQ_API_KEY và BIRDIE_*. Shell khảo sát cũng thiếu biến Birdie/Groq. config.go chỉ đọc GROQ_API_KEY. | Alias API_KEY có thể gửi nhầm credential. Chỉ dùng secret được chủ tài khoản xác nhận. |
| Giữ hai model, đo lại với tài khoản thực | [Evidence FG08](../007-fg08-birdie-ai/test-evidence.md) từng ghi 478 và 591 token cho hai probe text local, từng gặp 429/503. Số đo cũ chỉ là một lần sinh. | Suy hạn mức từ số đo cũ hoặc đổi model sớm làm sai chẩn đoán. |
| Bám migration 0022 | live_http_test.go đọc 0022_birdie_quota.up.sql. Evidence cũ nhắc 0018. entrypoint.sh chạy migrate khi có DATABASE_URL. | Chạy lại migration cũ hoặc reset bảng có thể phá lịch sử quota. |
| Đo theo từng tầng | cmd/api/main.go đăng ký route cả khi runtime nil. http.go kiểm tra session và availability trước chat. docker/entrypoint.sh có chế độ static vẫn trả health xanh. | Health, webhook và mock đều thiếu bằng chứng provider thực. |

Chưa có log Coolify, trạng thái tài khoản, giới hạn thực, danh sách phiên bản được duyệt hay kết quả live hiện tại. Thu thập tại bước 1–3 của [plan](plan.md) trước khi bật. Nếu tài khoản hiện tại thiếu quyền hoặc hết hạn mức, ghi blocker cụ thể cùng Giang.
