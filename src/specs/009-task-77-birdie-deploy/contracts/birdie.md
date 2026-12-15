# Hợp đồng triển khai và HTTP

## Biến runtime của Go

| Biến | Kiểm tra trong container đang chạy |
| --- | --- |
| DATABASE_URL, R2_PUBLIC_URL | DB đúng môi trường, truy cập được media phiên bản đã duyệt khi review cần ảnh |
| BIRDIE_ENABLED | true khi mở thử. Trống hoặc false làm runtime nil |
| BIRDIE_RAG_ENABLED | true khi bật **Ask with sources**. Mặc định false |
| BIRDIE_APPROVED_LESSONS | Danh sách `lesson_id@published_version` được duyệt để gửi phần teaching cho model |
| EXPLABS_API_KEY | Key Experiential Labs. Lưu ở Coolify với Runtime bật và Build time tắt |
| LLM_BASE_URL | Để trống hoặc dùng `https://api.experientiallabs.ai/v1` |
| LLM_MODEL | `deepseek-v4.1-flash-1214-uncensored:free` |
| LLM_MAX_TOKENS, LLM_REASONING_EFFORT | Tối đa 1.000 token đầu ra mỗi lượt. DeepSeek mặc định dùng `low`. Luna dùng mức reasoning mặc định của nhà cung cấp |
| BIRDIE_FREE_TIER_VERIFIED | true sau khi chủ tài khoản xác nhận gói miễn phí, quyền model và chính sách dữ liệu |
| BIRDIE_GLOBAL_DAILY_LIMIT | Mặc định 100 lượt gọi toàn ứng dụng mỗi ngày UTC. Quota token cá nhân do backend áp dụng |
| BIRDIE_PROVIDER_WINDOWS | Mảng JSON một dòng, đủ ba scope bên dưới, có thể lặp scope cho từng kỳ. Kiểm tra sau khi Coolify xử lý dấu nháy |
| BIRDIE_IMAGE_TOKEN_COST | Số nguyên dương được xác minh, bắt buộc kể cả khi chỉ chat chữ |
| BIRDIE_QUOTA_BOOTSTRAP | unknown mặc định, xem [quy tắc khởi tạo](../data-model.md) |
| BIRDIE_APPROVED_QUESTIONS, BIRDIE_APPROVED_RESOURCES, BIRDIE_APPROVED_TEXT_ALTERNATIVES | Danh sách id@version phân cách dấu phẩy theo dữ liệu đã duyệt tại từng môi trường. Đối chiếu câu, tài liệu Part 7 và bản thay thế tương ứng |

Mẫu cấu trúc dưới đây dùng ký hiệu S, R, T. Thay riêng từng giá trị bằng số nguyên theo bảng ngân sách và bổ sung mọi cửa sổ áp dụng trước khi serialize.

```text
[{"model":"","seconds":S0,"requests":R0,"tokens":T0},
 {"model":"deepseek-v4.1-flash-1214-uncensored:free","seconds":S1,"requests":R1,"tokens":T1},
 {"model":"gpt-6-luna:free","seconds":S2,"requests":R2,"tokens":T2}]
```

DeepSeek xử lý văn bản. Luna xử lý review có ảnh và làm fallback khi yêu cầu văn bản đủ điều kiện. Review bắt buộc có ảnh chỉ sử dụng Luna. Xác minh hạn mức miễn phí, ngân sách token ảnh và quyền gửi nội dung trước khi bật `BIRDIE_FREE_TIER_VERIFIED`. Mỗi request đặt `X-Explabs-Storage: none` cho gateway. Kiểm tra chính sách lưu trữ của tuyến phục vụ trước khi dùng dữ liệu thật. [Data controls của Experiential Labs](https://docs.experientiallabs.ai/docs/data-controls)

## Giao diện learner

Dùng session cùng origin, cookie có path /api, Cache-Control no-store. Nginx chuyển nguyên /api/birdie và Host. Đối chiếu src/client/shared/api.ts và features/birdie/birdie-api.ts.

- GET /api/birdie/availability → 200 data.available=true và quota gồm limitTokens, remainingTokens, resetsAt khi có. Kiểm tra runtime trước khi gọi model.
- POST /api/birdie/chat dùng JSON, ví dụ dưới đây. history tùy chọn gồm role user/assistant và content. EXPLAIN_MISTAKE cần QUESTION_REVIEW với id câu và attemptId đã nộp của chính learner. Khi RAG được bật, EXPLAIN_WITH_SOURCES dùng LESSON_TEACHING với id lesson hoặc QUESTION_REVIEW với id câu và attemptId của bài lesson đã nộp.
- 200 data gồm answer, examples, keyTakeaway, relatedConcepts, recommendedLessonIds, evidenceRefs, followUpQuestions. Kiểm tra kiểu theo client, nội dung theo action và ID trong allowlist từ server. UI hiển thị kết quả rồi đọc lại quota.

```json
{"action":"EXPLAIN_CONTENT","context":{"type":"FREE_CHAT"},"message":"Give one short example using since."}
```

Giữ mã lỗi theo http.go. Chỉ ghi mã và thời gian, không ghi body hay cookie. Xem [bảng chẩn đoán](../plan.md).
