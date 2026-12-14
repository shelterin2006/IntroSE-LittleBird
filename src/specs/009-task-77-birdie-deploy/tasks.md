# Tasks · TASK-77 · Birdie trên staging và production

Nguồn là [đặc tả](spec.md), [kế hoạch](plan.md), [quota](data-model.md), [hợp đồng](contracts/birdie.md) và [kiểm thử](quickstart.md).

## Phase 1 · Chuẩn bị

- [X] T001 Xác nhận nhánh từ staging, ignore secret/build và chạy kiểm tra Spec Kit cho src/specs/009-task-77-birdie-deploy/.
- [X] T002 [P] Chạy baseline Go trong src/server/modules/birdie/ và src/server/cmd/api/, phân biệt test pass và skip.

## Phase 2 · Xác minh môi trường và chẩn đoán

- [X] T003 [P] Kiểm tra HTTP công khai và đối chiếu proxy trong docker/entrypoint.sh. Ghi giới hạn quan sát vào src/specs/009-task-77-birdie-deploy/test-evidence.md.
- [X] T004 Viết regression cho phân loại lỗi cấu hình thiếu key, cấu hình window và quota mà giữ lỗi tương thích trong src/server/modules/birdie/config_test.go và src/server/modules/birdie/runtime_test.go.
- [X] T005 Làm rõ log startup bằng lý do cố định, giữ fail-closed và tránh log secret trong src/server/modules/birdie/config.go, src/server/modules/birdie/runtime.go và src/server/cmd/api/main.go.
- [ ] T006 [P] Cùng Giang xác nhận SHA, log, DB 0022, trạng thái bootstrap, credential Gemini và phạm vi hạn mức của hai app theo src/specs/009-task-77-birdie-deploy/contracts/birdie.md.
- [ ] T007 Căn hạn mức đã xác minh cho từng môi trường và chạy hai probe opt-in trong src/server/modules/birdie/live_test.go và src/server/modules/birdie/live_http_test.go theo quickstart.

## Phase 3 · US1 · Learner chat thật trên server (AC1–AC2)

Kiểm thử độc lập bằng ca A–B. Domain đích trả lời trực tiếp và quota giảm đúng.

- [X] T008 [US1] Tái hiện lỗi bằng learner trên staging và khoanh tầng lỗi theo bảng trong src/specs/009-task-77-birdie-deploy/plan.md.
- [ ] T009 [US1] Sửa nguyên nhân đã xác nhận và chạy ca A–B trên staging theo src/specs/009-task-77-birdie-deploy/quickstart.md. Áp dụng cấu hình tối thiểu hoặc regression tầng lỗi tương ứng.

## Phase 4 · US2 · Review và trả lời có nguồn (AC1–AC3)

Kiểm thử review đã nộp và câu hỏi có nguồn khi bật RAG. Đối chiếu phiên bản nội dung, nguồn trả về và quyền learner.

- [ ] T010 [US2] Xác minh fixture đã duyệt ở từng môi trường và chạy ca C–E theo src/specs/009-task-77-birdie-deploy/quickstart.md.
- [ ] T011 [US2] Chạy ca F–G và kiểm tra mock cho fallback, cooldown và quyền theo src/specs/009-task-77-birdie-deploy/quickstart.md.

## Phase 5 · Phát hành và bằng chứng (AC4)

- [X] T012 Chạy kiểm tra trước PR theo src/specs/009-task-77-birdie-deploy/quickstart.md và ghi lệnh, kết quả, giới hạn vào test-evidence.md.
- [X] T013 Sửa xung đột giữa biến dành cho trình cài và cờ boolean của rclone trong .github/workflows/promote-r2.yml, chạy bước cài đã sửa trong Linux.
- [ ] T014 Sau khi staging đạt và bản phát hành được duyệt, xác minh cùng ma trận trên production theo src/specs/009-task-77-birdie-deploy/quickstart.md.
- [ ] T015 Tổng hợp evidence hai môi trường và trạng thái từng ca vào src/specs/009-task-77-birdie-deploy/test-evidence.md.

## Thứ tự và điểm kiểm tra

T001 mở luồng. T002, T003 và việc lấy dữ liệu T006 có thể chuẩn bị độc lập. T004 trước T005. T006 trước T007. T008 có thể tái hiện trước khi có probe, T009 cần kết quả T007–T008. Sau khi xác minh chat chữ, dùng fixture riêng để kiểm tra review và câu hỏi có nguồn. Phối hợp lịch để tránh tranh quota. Production theo sau staging và quy trình review/phát hành. MVP là chat staging có bằng chứng HTTP và quota, tài liệu ghi riêng các ca chưa xác minh.
