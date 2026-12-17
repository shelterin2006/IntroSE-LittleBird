# TASK-77 · Khôi phục Birdie trên hai môi trường

[Jira TASK-77](https://nguyendiepthan.atlassian.net/browse/TASK-77) · Sprint 5 · P0 · 13/12/2026 · Bản thiết kế

Diệp Thân Nguyễn phối hợp Giang tái hiện chênh lệch local và server, đối chiếu request, log và cấu hình. Mục tiêu là demo liên tục trên chính từng domain và lưu bằng chứng hồi quy. Phạm vi luồng dựa trên [FG08](../007-fg08-birdie-ai/spec.md).

- AC1. Trên staging và production, learner đăng nhập mở Birdie và nhận trả lời thật cho câu hỏi TOEIC và giải thích câu sai đã nộp. Khi bật RAG, kiểm tra trả lời có nguồn. Kiểm tra cả dữ liệu có ảnh khi bài cần ảnh.
- AC2. Dùng credential Gemini hiện hành đã xác minh, trong hạn mức miễn phí. Phản hồi đúng schema, quota phản ánh các lần gọi, tôn trọng cooldown sau restart.
- AC3. Chặn người sai quyền, bài của người khác và nội dung chưa duyệt trước khi gửi. Giữ quy tắc ẩn widget ở màn làm bài và bảo vệ dữ liệu cá nhân.
- AC4. Mỗi môi trường có kết quả trước/sau, bản phát hành, nguyên nhân xác nhận được, bằng chứng UI và API thật đã ẩn dữ liệu nhạy cảm. Ghi riêng ca bị chặn. Chỉ đóng Jira khi cả hai đạt.

US1 là chat TOEIC từ tài khoản learner trên từng domain (AC1–AC2). US2 là giải thích câu đã nộp và trả lời có nguồn từ corpus đã duyệt khi bật RAG (AC1–AC3). Cả hai có bằng chứng hồi quy tại từng môi trường (AC4).
