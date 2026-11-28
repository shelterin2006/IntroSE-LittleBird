# Xác minh sau khi triển khai

Từ root, cần Go theo `requirements.txt`, Docker và `FG04_DB_PASSWORD` cục bộ. Đặt `DATABASE_URL` và `TEST_DATABASE_URL` vào PostgreSQL **dùng riêng cho dev/test** theo `src/database/compose.yaml`; không dùng DB chia sẻ. Các lệnh dưới đây dành cho nhánh đã triển khai FG05.

```sh
docker compose -f src/database/compose.yaml up -d --wait
cd src
go run ./server/cmd/migrate
go test -race -count=1 ./server/modules/lessons/... ./database/...
go test -race -count=1 ./...
```

Kiểm tra log test: các case PostgreSQL không được skip vì thiếu `TEST_DATABASE_URL`. Với API đang chạy, session learner trong cookie jar cục bộ và một attempt thuộc learner đã lưu đáp án, chạy:

```sh
curl -sS -b "$COOKIE_JAR" "$BASE/api/v1/progress/me"
curl -sS -X POST -H "Origin: $ORIGIN" -b "$COOKIE_JAR" "$BASE/api/v1/attempts/$ATTEMPT/submit"
curl -sS -X POST -H "Origin: $ORIGIN" -b "$COOKIE_JAR" "$BASE/api/v1/attempts/$ATTEMPT/submit"
curl -sS -b "$COOKIE_JAR" "$BASE/api/v1/progress/me/history?limit=1"
```

| Fixture / test | Kết quả cần quan sát |
|---|---|
| Làm lesson v1 nhưng chưa nộp; submit hai lần cùng attempt; bắt đầu làm lại ở v2 | `submittedCount` lần lượt là 0, 1, 1 sau replay và vẫn là 1 khi v2 đang dở. History chỉ chứa lượt v1 đã nộp. |
| Nộp lượt v2 rồi archive lesson | `submittedCount = 2`; history có hai `attemptId` khác nhau với đúng `contentVersion` và điểm từng lượt. Mở từng attempt bằng session chủ sở hữu sau archive vẫn thấy snapshot tương ứng. |
| Learner mới, nộp lesson đầu rồi replay và khởi động lại API | 0 → 10 EXP; chỉ một dòng lịch sử, một kết quả; GET sau restart giữ nguyên. |
| Hai lượt khác nhau cùng lesson nộp đồng thời | Hai dòng history, tổng thưởng 10, chỉ một dòng nhận thưởng. Hai lesson khác nhau cùng được thưởng, không mất cập nhật. |
| Lỗi ghi award trước commit rồi retry | Không thấy result/history/award nửa chừng; retry cấp đúng một lần. |
| Fixture EXP sát mỗi ngưỡng, đúng ngưỡng và vượt 7.500 | So với catalog FG04; level không vượt 10. |
| Một Part đúng 1/1, Part khác cùng skill đúng 1/3; diagnostic và lesson cùng tạo evidence | Skill đúng 2/4 = 50%; Part không có evidence trả null. Diagnostic không tăng lesson EXP. |
| Hai owner, session hết hạn, role admin, client gửi EXP giả | Owner thứ hai không thấy dữ liệu người đầu; request sai bị từ chối, tổng EXP không đổi. |
| Hai lượt cùng timestamp, limit=1, chèn thêm lượt mới giữa hai trang | Cursor lấy đúng lượt cũ kế tiếp, không trùng; cursor hỏng trả 400. |
| DB trước migration có hai lượt cùng lesson, diagnostic, lượt đang làm | Backfill thưởng cho lượt lesson sớm nhất; giữ nguyên history; chạy migrate lần hai không đổi tổng. |

### Fixture bổ sung: đối chiếu completion, history và EXP

Each fixture is independent and starts with no submissions unless stated otherwise. Fixtures
that expect 10 EXP use a lesson with the default setting or a pre-FG05 completion.

Set `lessons.completion_exp` through a trusted database change for lessons that should award
20 or 30 EXP. Existing and newly created lessons default to 10. Configure tiers before learners
start affected attempts; changes never alter amounts already captured or awarded.

| Additional fixture | Expected result |
|---|---|
| Start an attempt on a 20 EXP lesson; change its setting to 30 and submit. Complete a different 30 EXP lesson. | First award remains 20, second award is 30, and `totalExp` is 50. |
| Submit a lesson attempt started before the migration with no captured reward, after configuring the lesson for 30 EXP. | First completion awards 10 EXP. A new learner starting after the change can earn 30 EXP. |

| Dữ liệu và thao tác | Kết quả cần quan sát |
|---|---|
| Chỉ nộp một diagnostic rồi đọc summary và history | `lessons: []`, `totalExp: 0`, `level: 1`; history trả `items: []`, `nextCursor: null`. Part được đánh giá vẫn có số liệu. |
| Cùng lesson 3 câu ở Part 5: lượt A đúng 0/3, lượt B đúng 2/3, lượt C đúng 1/3 | Hoàn thành ngay từ A. History mới nhất trước: C, B, A với `expAwarded` lần lượt 0, 0, 10. Summary có `submittedCount = 3`, lượt mới nhất là C, điểm tốt nhất là 2/3; Part 5 đúng 3/9, `accuracy = 33.33`. |
| Hai learner A và B mỗi người nộp cùng lesson lần đầu | Mỗi người có `submittedCount = 1`, 10 EXP và chỉ thấy `attemptId` của mình trong history. Kiểm tra này phát hiện lỗi đặt khóa thưởng theo lesson mà thiếu owner. |
| Hai request nộp **cùng `attemptId`** đồng thời bằng hai kết nối, khi chưa có kết quả | Cả hai trả 200 với cùng kết quả. Sau khi cả hai kết thúc: một `attempt_results`, một award, một dòng history và `submittedCount = 1`; số câu của Part chỉ tính một lần. |
| Test PostgreSQL giữ transaction submit đầu tiên ngay trước commit; từ kết nối thứ hai đọc summary và history khi submit đang dừng, rồi đọc lại sau commit | Trước commit: `submittedCount = 0`, history rỗng, EXP = 0. Sau commit: `submittedCount = 1`, history chứa đúng lượt vừa nộp, EXP = 10. |

### Fixture bổ sung: phân trang và dữ liệu cũ

| Dữ liệu và thao tác | Kết quả cần quan sát |
|---|---|
| Seed 21 lượt lesson đã nộp cho A, mỗi lượt cách nhau một giây. Gọi history không truyền `limit`, sau đó dùng `nextCursor` | Trang đầu trả 20 lượt mới nhất; trang sau trả đúng lượt cũ nhất và `nextCursor: null`. Ghép hai trang thu được đủ 21 `attemptId` khác nhau. |
| Với cùng 21 lượt, lần lượt truyền `limit=0`, `101`, `abc`, rồi `100` | Ba giá trị đầu trả 400 theo [hợp đồng API](contracts/progress.md); `limit=100` trả 200 với đủ 21 dòng và `nextCursor: null`. |
| Trước migration, seed hai lượt A và B của cùng owner/lesson, cùng `submitted_at`, UUID của A nhỏ hơn B. Sau migration đọc history với `limit=1` | Backfill chọn A theo thứ tự tăng: A nhận 10, B nhận 0. History hiển thị B rồi A theo thứ tự giảm; `lastSubmittedAttemptId` là B. Tổng EXP vẫn là 10. |
