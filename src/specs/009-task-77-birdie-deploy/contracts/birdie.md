# Hợp đồng triển khai và HTTP

## Biến runtime của Go

| Biến | Kiểm tra trong container đang chạy |
| --- | --- |
| DATABASE_URL, R2_PUBLIC_URL | DB đúng môi trường, truy cập được media phiên bản đã duyệt khi review cần ảnh |
| BIRDIE_ENABLED | true khi mở thử. Trống hoặc false làm runtime nil |
| BIRDIE_RAG_ENABLED | true khi bật **Ask with sources** sau khi duyệt corpus. Mặc định false |
| GEMINI_API_KEY | Key của project Gemini Developer API. Lưu ở Coolify với Runtime bật và Build time tắt. Chỉ báo có/thiếu trong chẩn đoán |
| BIRDIE_FREE_TIER_VERIFIED | true sau khi chủ tài khoản xác nhận gói miễn phí, quyền model và chính sách dữ liệu |
| BIRDIE_USER_DAILY_LIMIT, BIRDIE_GLOBAL_DAILY_LIMIT | Mặc định 10 và 100 lượt. 0 < user ≤ global, cân theo ngân sách thực |
| BIRDIE_PROVIDER_WINDOWS | Mảng JSON một dòng, đủ ba scope bên dưới, có thể lặp scope cho từng kỳ. Kiểm tra sau khi Coolify xử lý dấu nháy |
| BIRDIE_IMAGE_TOKEN_COST | Số nguyên dương được xác minh, bắt buộc kể cả khi chỉ chat chữ |
| BIRDIE_QUOTA_BOOTSTRAP | unknown mặc định, xem [quy tắc khởi tạo](../data-model.md) |
| BIRDIE_APPROVED_QUESTIONS, BIRDIE_APPROVED_RESOURCES, BIRDIE_APPROVED_TEXT_ALTERNATIVES | Danh sách id@version phân cách dấu phẩy theo dữ liệu đã duyệt tại từng môi trường. Đối chiếu câu, tài liệu Part 7 và bản thay thế tương ứng |

Mẫu cấu trúc dưới đây dùng ký hiệu S, R, T. Thay riêng từng giá trị bằng số nguyên theo bảng ngân sách và bổ sung mọi cửa sổ áp dụng trước khi serialize.

```text
[{"model":"","seconds":S0,"requests":R0,"tokens":T0},
 {"model":"gemini-3.1-flash-lite","seconds":S1,"requests":R1,"tokens":T1},
 {"model":"gemini-3.5-flash-lite","seconds":S2,"requests":R2,"tokens":T2}]
```

Khi chuyển từ Groq, xác minh lại hạn mức của project Gemini, chi phí token ảnh và quyền gửi nội dung theo [điều khoản Gemini](https://aistudio.google.com/docs/terms) trước khi bật `BIRDIE_FREE_TIER_VERIFIED`. Primary hỗ trợ ảnh. Fallback dùng văn bản trong các ca đủ điều kiện. Quota ứng dụng và lịch sử PostgreSQL vẫn được tính qua lần chuyển đổi.

## Giao diện learner

Dùng session cùng origin, cookie có path /api, Cache-Control no-store. Nginx chuyển nguyên /api/birdie và Host. Đối chiếu src/client/shared/api.ts và features/birdie/birdie-api.ts.

- GET /api/birdie/availability → 200 data.available=true và quota gồm limit, remaining, resetsAt khi có. Chưa gọi Gemini.
- POST /api/birdie/chat dùng JSON, ví dụ dưới đây. history tùy chọn gồm role user/assistant và content. EXPLAIN_MISTAKE cần QUESTION_REVIEW với id câu và attemptId đã nộp của chính learner. Khi RAG được bật, EXPLAIN_WITH_SOURCES dùng LESSON_TEACHING với id lesson hoặc QUESTION_REVIEW với id câu và attemptId của bài lesson đã nộp.
- 200 data gồm answer, examples, keyTakeaway, relatedConcepts, recommendedLessonIds, evidenceRefs, followUpQuestions. Kiểm tra kiểu theo client, nội dung theo action và ID trong allowlist từ server. UI hiển thị kết quả rồi đọc lại quota.

```json
{"action":"EXPLAIN_CONTENT","context":{"type":"FREE_CHAT"},"message":"Give one short example using since."}
```

Giữ mã lỗi theo http.go. Chỉ ghi mã và thời gian, không ghi body hay cookie. Xem [bảng chẩn đoán](../plan.md).
