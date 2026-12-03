# Hợp đồng HTTP FG05

Các đường dẫn dưới `/api/v1`; envelope JSON hiện tại `{ "data": ... }`. Chỉ learner có session hợp lệ. Owner lấy từ principal, không có tham số chọn learner.

| Endpoint | Hành vi |
| --- | --- |
| `POST /attempts/{attemptID}/submit` | Body, response kết quả và mã 200 giữ nguyên như FG04. Commit thành công bảo đảm các lần đọc sau thấy tiến độ. Replay không cấp thêm EXP. Không cho client truyền reward, điểm hay owner. |
| `GET /progress/me` | 200. Giữ nguyên `lessons`, `parts` (đủ Part 1–7 theo thứ tự). Thêm `totalExp` (integer ≥0), `level` (integer 1–10), `skills` (Listening rồi Reading, mỗi phần tử có `skill`: `listening` hoặc `reading`, `correctCount`, `totalCount`, `accuracy`: number 0–100 hoặc null). |
| `GET /progress/me/history?limit=20&cursor=...` | 200. `data.items` chứa `attemptId`, `lessonId`, `contentVersion`, `submittedAt` (RFC3339 UTC), `correctCount`, `totalCount`, `expAwarded`. Mỗi lượt lesson đã submit xuất hiện một lần, mới nhất trước. `data.nextCursor` là string hoặc null (hết trang); trang rỗng trả `items: []`. |

`limit` mặc định 20, từ 1 đến 100. Cursor opaque mã hóa cặp `(submitted_at,id)` cuối trang, giữ đủ độ chính xác của DB; trang kế dùng so sánh tuple `<` và cùng thứ tự DESC. Luôn lọc owner trước khi trả dữ liệu, kể cả khi cursor do người khác cung cấp. Cursor/limit sai trả 400; thiếu session 401, sai role 403; submit attempt không tồn tại hoặc của người khác 404. Không trả raw SQL, đáp án hoặc token trong history.

**Cách đọc trạng thái hoàn thành:** với `lessonId` chưa có trong `data.lessons`, hoặc có `submittedCount = 0`, learner chưa hoàn thành lesson. Khi `submittedCount > 0`, lesson đã hoàn thành kể cả khi `activeAttemptId` trỏ đến một lượt làm lại đang dở. Mỗi `attemptId` trong history mở được qua `GET /api/v1/attempts/{attemptID}` của FG04, theo quyền của chủ lượt và phiên bản nội dung đã lưu.

`expAwarded` is the stored completion award for that attempt (10, 20 or 30 EXP in v1),
or 0 when it earned no award. Backfilled awards are 10 EXP. `totalExp` sums the learner's
recorded awards; changing the configured reward does not recalculate it.
