# Kế hoạch triển khai Birdie RAG

## Technical Context

Go 1.27 và React/Vite theo `requirements.txt`. Dùng HTTP contract và quota PostgreSQL hiện có. Nạp bộ tài liệu JSON vào binary qua Go embed. Xếp hạng từ khóa song ngữ đã chuẩn hóa, ưu tiên cụm từ khớp đầy đủ, giới hạn hai đoạn và 500 ký tự mỗi đoạn. Không cần dịch vụ embedding, migration hoặc phụ thuộc mới.

## Constitution Check

- Phạm vi và kiểm thử ở [đặc tả](spec.md). TASK-92 do Nguyễn Diệp Thân phụ trách. PR vào staging cần review độc lập.
- Tài liệu Spec Kit ở `src/specs/`. React DOM hiển thị nguồn dưới dạng văn bản, không render HTML từ model.
- Backend vẫn kiểm tra session và role. Chỉ đoạn do dự án duyệt mới đi vào prompt, có kiểm tra dữ liệu nhạy cảm. Câu hỏi hiện tại dùng để tìm kiếm. Không lưu chat, không gửi toàn bộ corpus, không gọi Cloudflare Workers AI khi không có nguồn.
- Dùng quota, deadline và quy tắc fallback hiện hành. Nguồn được đối chiếu từ bản tài liệu bất biến trong cùng tiến trình. Việc mở RAG ở môi trường dùng chung, đo token thật và duyệt nội dung ngoài fixture cần review.
- Kiểm thử logic mới trong `knowledge_test.go`, router mock trong `birdie_rag_integration_test.go`, UI trong `BirdieWidget.test.tsx` và trình duyệt trong fixture Birdie hiện có.

## Data and Contract

Corpus gồm ID ổn định, tựa, văn bản và cụm từ tìm kiếm. Prompt dùng ID, tựa và văn bản của các đoạn đã chọn. **Ask with sources** gửi `EXPLAIN_WITH_SOURCES` với `LESSON_TEACHING` hoặc `QUESTION_REVIEW`. Backend xác minh lesson được phép mở và có teaching hiển thị, hoặc bài làm thuộc learner, đã nộp và có kết quả cho câu đang review. Availability thêm `knowledgeAvailable` khi RAG đã bật. Chat thành công có `sources` gồm ID và tựa do server chọn. Schema trả về của provider dùng `evidenceRefs`.
