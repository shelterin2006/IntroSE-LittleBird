# Phase 1 · Trạng thái và ngân sách

Giữ schema PostgreSQL của src/database/migrations/0022_birdie_quota.up.sql.

- birdie_quota_state có khóa scope và blocked_until UTC. bootstrap được tạo một lần bằng ON CONFLICT DO NOTHING. Mặc định chặn tới 00:00 UTC kế tiếp (07:00 Việt Nam). confirmed-clear chỉ hợp lệ khi đã chứng minh chưa có usage trước lần khởi tạo đầu. Đổi biến sau đó không thay đổi hàng cũ. provider và model:<id> giữ cooldown.
- birdie_quota_reservations gồm id, learner_id, model, reserved_at, tokens dương, settled. Một learner có nhiều lượt. quota_postgres.go dùng advisory lock trong transaction của cùng database để xét bootstrap, cooldown, số lượt ngày UTC và từng cửa sổ trượt. Mỗi lần gửi fallback đặt chỗ riêng.
- Theo gemini.go, dự toán R bằng byte JSON đã serialize + 600 + 128, cộng chi phí mỗi ảnh sau khi trừ số byte base64 tương ứng. Đo R bằng Prepare trên fixture, chỉ ghi số. Tính riêng cho từng model. Khi có usage thì đối soát theo reconcile, khi thiếu giữ dự toán bảo thủ. Kiểm tra trường hợp chưa gửi bằng test hiện có.
- Một cửa sổ gồm model, seconds (1..604800), requests và tokens nguyên dương. Với mỗi cửa sổ dùng chung và theo model, cần số lượt đã dùng + 1 ≤ requests và token đã dùng + R ≤ tokens. Nếu R vượt trần cả khi trống, chờ reset không giúp. Đánh giá giảm ngữ cảnh tùy chọn, giữ schema và bằng chứng bắt buộc.

## Khi dùng chung tài khoản

Giang lập bảng riêng theo tài khoản, model và độ dài cửa sổ. Với DB độc lập, tổng ngân sách requests của production, staging, local/probe và phần dự phòng phải ≤ giới hạn đã xác minh. Áp dụng độc lập cho tokens. Ưu tiên production, giới hạn giờ chạy probe, kiểm tra usage ngoài ứng dụng trước mỗi đợt. Hai key cùng tổ chức vẫn cần kiểm tra phạm vi giới hạn. DB dùng chung cần cùng chính sách trên mọi replica và chỉ tính ngân sách DB một lần. Nếu chưa đủ cho một lần gửi hợp lệ, dừng đợt smoke đó và ghi thiếu hụt.

Bằng chứng vận hành dùng bí danh fixture, môi trường, phiên bản, giờ UTC, loại thao tác, mã kết quả, độ trễ và số liệu quota tổng hợp. Không lưu lịch sử hội thoại hay thêm bảng mới.
