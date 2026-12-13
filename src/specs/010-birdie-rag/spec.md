# Birdie có nguồn tham khảo

Nhánh `feat/birdie-rag` từ staging. Người phụ trách Nguyễn Diệp Thân. [Jira TASK-92](https://nguyendiepthan.atlassian.net/browse/TASK-92)

- Learner có thể chọn **Ask with sources** từ Birdie trên trang Map hoặc Lesson Prepare khi RAG được bật. Server tìm tối đa hai đoạn TOEIC liên quan, sinh câu trả lời tiếng Việt và hiển thị tựa các nguồn được trích dẫn.
- Chat thường và review tiếp tục dùng hợp đồng FG08. Birdie bỏ nút **Suggest practice** và trả `400 INVALID_CONTEXT` cho thao tác `SUGGEST_PRACTICE` cũ trước khi gọi model hoặc tính quota.
- Mở widget vẫn không tìm tài liệu hay gọi model. RAG không đọc đề đang làm, bài riêng của learner, database nội dung hay lịch sử của người khác.
- Khi không có đoạn phù hợp, báo thiếu nguồn và không gọi model. Model chỉ được dẫn các ID đã cung cấp. Server từ chối câu trả lời không có nguồn hoặc chứa ID lạ.
- Bộ tài liệu mẫu do dự án tự viết và đánh dấu demo. Có thể chạy toàn bộ luồng local bằng mock provider, dữ liệu mẫu và PostgreSQL thử nghiệm. RAG mặc định tắt ở các bản triển khai.
