# Hợp đồng triển khai và HTTP

## Biến runtime của Go

| Biến | Kiểm tra trong container đang chạy |
| --- | --- |
| DATABASE_URL, R2_PUBLIC_URL | DB đúng môi trường, truy cập được media phiên bản đã duyệt khi review cần ảnh |
| BIRDIE_ENABLED | true khi mở thử. Trống hoặc false làm runtime nil |
| BIRDIE_RAG_ENABLED | true khi bật **Ask Birdie** (Agentic RAG). Mặc định false |
| BIRDIE_APPROVED_LESSONS | Danh sách `lesson_id@published_version` được duyệt để tool truy xuất metadata và phần teaching gửi cho model |
| EXPLABS_API_KEY | Key Experiential Labs. Lưu ở Coolify với Runtime bật và Build time tắt |
| LLM_BASE_URL | Để trống hoặc dùng `https://api.experientiallabs.ai/v1` |
| LLM_MODEL | `deepseek-v4.1-flash-1214-uncensored:free` (điều phối Agentic RAG: lập kế hoạch query, đánh giá bằng chứng/tinh chỉnh và tổng hợp câu trả lời có nguồn) |
| LLM_MAX_TOKENS, LLM_REASONING_EFFORT | Bước lập kế hoạch/đánh giá trên DeepSeek tối đa 384 token đầu ra; bước tổng hợp tối đa 1.000 token đầu ra. DeepSeek mặc định dùng `low`. Luna dùng mức reasoning mặc định của nhà cung cấp |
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

DeepSeek (`deepseek-v4.1-flash-1214-uncensored:free`) điều phối vòng lặp Agentic RAG phía server (tối đa 2 vòng gọi tool PostgreSQL chỉ đọc đã allowlist theo ngữ cảnh, tối đa 3 lượt gọi DeepSeek mỗi request trong deadline 25 giây, trừ 1 giây cuối để xác thực và ghi phản hồi) bằng strict `response_format: json_schema`. Luna (`gpt-6-luna:free`) chỉ dùng làm fallback tối đa một lần ở bước tổng hợp câu trả lời cuối khi DeepSeek gặp lỗi đủ điều kiện (không dùng cho bước lập kế hoạch). Mỗi bước LLM trong vòng lặp đặt chỗ và đối soát quota độc lập theo ngân sách 10.000 token đầu ra/ngày UTC và `BIRDIE_PROVIDER_WINDOWS`. Xác minh hạn mức miễn phí, ngân sách token ảnh và quyền gửi nội dung trước khi bật `BIRDIE_FREE_TIER_VERIFIED`. Mỗi request đặt `X-Explabs-Storage: none` cho gateway. Kiểm tra chính sách lưu trữ của tuyến phục vụ trước khi dùng dữ liệu thật. [Data controls của Experiential Labs](https://docs.experientiallabs.ai/docs/data-controls) · [Hợp đồng Agentic RAG](../../010-birdie-rag/contracts/agentic-rag.md)

## Giao diện learner

Dùng session cùng origin, cookie có path /api, Cache-Control no-store. Nginx chuyển nguyên /api/birdie và Host. Đối chiếu src/client/shared/api.ts và features/birdie/birdie-api.ts.

- GET /api/birdie/availability → 200 data.available=true, knowledgeAvailable và quota gồm limitTokens, remainingTokens, resetsAt khi có. Kiểm tra runtime trước khi gọi model.
- POST /api/birdie/chat dùng JSON với một action duy nhất là `EXPLAIN_WITH_SOURCES` (các action cũ `EXPLAIN_CONTENT`, `EXPLAIN_MISTAKE`, `SUGGEST_PRACTICE` trả `400 INVALID_CONTEXT`). `history` tùy chọn gồm tối đa 6 mục role `user`/`assistant` và `content`. Hỗ trợ 3 ngữ cảnh: `WORLD_MAP`, `LESSON_TEACHING` (với `id` lesson), và `QUESTION_REVIEW` (với `id` câu và `attemptId` của bài lesson đã nộp).
- 200 data gồm `answer`, `examples`, `keyTakeaway`, `relatedConcepts`, `recommendedLessonIds` (luôn rỗng), `evidenceRefs` (1–4 ID đã xác thực), `sources` (danh sách `{id, title}` do server phân giải) và `followUpQuestions`. Không trả về trace trung gian hay lời gọi tool của agent. UI hiển thị kết quả và nguồn rồi đọc lại quota.

```json
{"action":"EXPLAIN_WITH_SOURCES","context":{"type":"WORLD_MAP"},"message":"Khi nào dùng since và for trong TOEIC?"}
```

Giữ mã lỗi theo http.go. Chỉ ghi mã và thời gian, không ghi body hay cookie. Xem [bảng chẩn đoán](../plan.md).
