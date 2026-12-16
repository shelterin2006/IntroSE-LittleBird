#!/usr/bin/env python3
"""Generate and validate 10 TOEIC 650 teaching lesson packages across all 7 Parts (TASK-79).

Stdlib-only offline authoring tool producing JSON payloads compatible with
src/server/cmd/ingest (content.DraftImport):
  - Parts 1-4 (listening): 4 teaching-only lessons (strategy + tips_tricks)
  - Parts 5-7 (reading):   6 mixed lessons (2x Part 5 Grammar, 2x Part 6 Vocabulary, 2x Part 7 Reading)
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any

SLUG_RE = re.compile(r"^[a-z0-9]+(-[a-z0-9]+)*$")
BLANK_RE = re.compile(r"_{2,}")
ALLOWED_TEACHING_KINDS = {"vocabulary", "grammar", "tips_tricks", "strategy", "examples"}
ALLOWED_DISPLAY_PHASES = {"before", "after", "both"}
EXPECTED_OPTION_LABELS = ("A", "B", "C", "D")

PART6_OFFICE_PASSAGE = (
    "Subject: Quarterly Office Operations Update\n\n"
    "Dear Team,\n"
    "Next Monday, the operations manager will [1] the updated shift schedule to all supervisors "
    "before the regional audit. Please note that employees who submit original receipts will be "
    "[2] for approved business travel costs within ten working days.\n\n"
    "Attendance at Wednesday's cybersecurity briefing is [3] for all full-time staff. The session "
    "takes place in the new training room located [4] to the central bus terminal."
)

PART6_CUSTOMER_PASSAGE = (
    "CUSTOMER NOTICE — BRIGHTLINE APPLIANCES\n\n"
    "Thank you for choosing Brightline Appliances. Every kitchen mixer purchased from an authorized "
    "dealer is covered by a two-year [1] against manufacturing defects. If an item arrives damaged, "
    "please contact our support center [2] seven days of delivery.\n\n"
    "Our service representatives will [3] a free pickup and send a replacement unit promptly. "
    "To speed up verification, customers should attach a clear photo of the [4] order invoice."
)

PART7_MEMO_PASSAGE = (
    "INTERNAL MEMO — HARBORVIEW LOGISTICS\n"
    "To: All Operations and Customer Support Staff\n"
    "From: Linh Nguyen, Facilities Coordinator\n"
    "Date: October 14\n"
    "Subject: Temporary Relocation of Mailroom and Badge Renewal\n\n"
    "Starting Monday, October 20, the main mailroom on Floor 2 will close for five business days "
    "to install upgraded parcel-sorting shelves. During this renovation, all incoming deliveries "
    "and outgoing courier packages will be handled at Conference Room B on Floor 1 between "
    "8:30 A.M. and 4:30 P.M.\n\n"
    "In addition, employees whose security badges expire before November 1 must visit the "
    "Reception Desk no later than Thursday, October 23, to have a new photo taken. Please bring "
    "your current badge; replacement cards will be issued at no cost and activated the following "
    "morning. Staff who miss this deadline will need written approval from their department "
    "supervisor before entering the warehouse wing."
)

PART7_EVENT_PASSAGE = (
    "ANNOUNCEMENT — ANNUAL GREEN TECH SYMPOSIUM\n"
    "Date: November 12 | Venue: Riverside Convention Hall\n\n"
    "Registration opens at 8:00 A.M. in the East Lobby, where attendees will receive their printed "
    "program booklets and name lanyards. The keynote address on urban solar storage by Dr. Minh "
    "Pham begins promptly at 9:00 A.M. in Auditorium A.\n\n"
    "Afternoon breakout workshops run from 1:30 P.M. to 3:30 P.M. Seating for the Battery Safety "
    "Lab in Room 204 is limited to 40 participants and requires advance sign-up on the event "
    "portal by November 8. Complimentary shuttle buses will depart from Central Station every "
    "20 minutes starting at 7:30 A.M.; parking passes are sold separately at the West Gate booth."
)


PART6_LETTER_PASSAGE = (
    "MEMO — ANNUAL PERFORMANCE REVIEW PROCESS\n\n"
    "Dear Department Managers,\n"
    "Human Resources has updated the timeline for this year's staff evaluations. All self-assessment "
    "forms must be uploaded to the HR portal by December 5. [1] Once those forms are submitted, "
    "supervisors will schedule individual review meetings during the second week of December.\n\n"
    "Please remind your team members to highlight specific project [2] from the past twelve months. "
    "Managers who need assistance using the new evaluation template may [3] an optional workshop on "
    "Wednesday morning. [4] Thank you for helping keep the review cycle fair and transparent."
)

PART7_CROSSREF_PASSAGE = (
    "EMAIL 1 — FROM: Apex Printing Services (orders@apexprint.example)\n"
    "TO: Lan Vo, Marketing Lead, Sunridge Coffee\n"
    "DATE: May 3 | SUBJECT: Order #4821 — Promotional Flyers\n\n"
    "Dear Ms. Vo,\n"
    "Your order of 2,500 glossy flyers (Standard 5-Day Turnaround, $185) is scheduled for delivery "
    "on Friday, May 8. Please confirm the attached color proof by 3:00 P.M. today so printing can "
    "begin on time. Rush 48-hour delivery is available for an additional $45 fee.\n\n"
    "EMAIL 2 — FROM: Lan Vo (lan.vo@sunridge.example)\n"
    "TO: Apex Printing Services\n"
    "DATE: May 3, 1:40 P.M. | SUBJECT: Re: Order #4821 — Promotional Flyers\n\n"
    "Hello,\n"
    "The colors and logo look great, except the grand-opening discount on page 2 should read 20% "
    "instead of 15%. Once that single number is corrected, please proceed with printing. Because our "
    "store event was moved up to Thursday, May 7, we would like to upgrade to the rush delivery option."
)


# Compact data-driven curriculum for Tests 04-10 across all 7 TOEIC Parts (49 teaching-only modules).
# Combined with the 21 base lessons (Tests 01-03), this yields 70 lessons (10 per Part, Test 01 -> Test 10).
CURRICULUM_TEST_04_TO_10: list[tuple[int, int, str, str, str, str, str, str]] = [
    # (part, test_num, slug_suffix, title_suffix, kind, description, teaching_body, tips_body)
    # --- Part 1 (Tests 04-10) ---
    (1, 4, "office-meeting-scenes", "Office & Meeting Room Scenes", "vocabulary",
     "Từ vựng & mẫu câu mô tả khung cảnh văn phòng, phòng họp và thiết bị làm việc cho TOEIC Part 1 (Test 04).",
     "• Cụm hay gặp: reviewing a document (xem tài liệu), pointing at a monitor (chỉ vào màn hình), gathered around a conference table (quây quanh bàn họp), writing on a whiteboard (viết lên bảng trắng).\n• Chú ý thiết bị: projector, laptop, binder, folder, filing cabinet.",
     "• Mẹo 1: Phân biệt 'looking at a screen' với 'typing on a keyboard' — kiểm tra kỹ vị trí bàn tay.\n• Mẹo 2: Trong phòng họp trống, chú ý cách xếp ghế ('chairs are arranged around a table')."),
    (1, 5, "outdoor-street-construction", "Outdoor Streets, Parks & Construction", "vocabulary",
     "Từ vựng mô tả đường phố, công viên, công trường và hoạt động ngoài trời cho TOEIC Part 1 (Test 05).",
     "• Cụm hay gặp: crossing an intersection (băng qua ngã tư), paving a walkway (lát lối đi), trimming branches (tỉa cành cây), parked along the curb (đậu dọc lề đường), wearing a safety vest / hard hat (mặc áo phản quang / đội mũ bảo hộ).\n• Cảnh quan: pedestrian bridge, railing, lamppost, shaded area.",
     "• Mẹo 1: Nhìn kỹ xem công nhân đang vận hành máy hay chỉ đang đứng quan sát.\n• Mẹo 2: Phân biệt 'walking along a path' với 'standing by a railing'."),
    (1, 6, "dining-shopping-retail", "Dining, Shopping & Retail Scenes", "vocabulary",
     "Từ vựng nhà hàng, quầy thu ngân, cửa hàng và trưng bày hàng hóa cho TOEIC Part 1 (Test 06).",
     "• Cụm hay gặp: browsing merchandise (xem hàng), examining an item on a shelf (kiểm tra món hàng trên kệ), paying at the counter (thanh toán tại quầy), wiping down a table (lau bàn), displayed in a glass case (trưng bày trong tủ kính).\n• Vật dụng: shopping basket, price tag, awning, menu board.",
     "• Mẹo 1: Kiểm tra xem khách đang cầm hàng ('holding') hay chỉ đang nhìn ('looking at').\n• Mẹo 2: Tranh quán ăn vắng người hay dùng 'tables are set with glasses and plates'."),
    (1, 7, "transport-warehouse-scenes", "Transportation, Airports & Warehouses", "vocabulary",
     "Từ vựng sân bay, nhà ga, bến cảng và kho vận cho TOEIC Part 1 (Test 07).",
     "• Cụm hay gặp: loading boxes onto a truck (chất thùng lên xe tải), pushing a luggage cart (đẩy xe hành lý), waiting on a platform (đợi trên sân ga), docked at a pier (neo tại cầu cảng), stacked on pallets (xếp chồng trên pallet).",
     "• Mẹo 1: Phân biệt 'loading' (chất lên) với 'unloading' (dỡ xuống) dựa vào hướng di chuyển.\n• Mẹo 2: Cẩn thận bẫy phát âm 'dock / dark', 'cart / card', 'track / truck'."),
    (1, 8, "passive-completed-states", "Passive Voice & Completed States", "grammar",
     "Phân biệt hiện tại tiếp diễn bị động (is being + V3) và trạng thái hoàn tất (has been + V3 / is + V3) ở Part 1 (Test 08).",
     "• 'is/are being + V3/ed': BẮT BUỘC phải có người đang thực hiện hành động trong tranh (ví dụ: 'A box is being carried').\n• 'has/have been + V3/ed' hoặc 'is/are + V3/ed': mô tả trạng thái đã xong sẵn (ví dụ: 'Bikes have been parked in a row', 'The door is propped open').",
     "• Mẹo 1: Không thấy người trong tranh → gạch ngay mọi câu chứa 'being'.\n• Mẹo 2: Nghe kỹ trợ động từ 'is being' vs. 'has been' vì phát âm khá gần nhau."),
    (1, 9, "two-person-group-interactions", "Two-Person & Group Interactions", "strategy",
     "Chiến lược mô tả tranh nhiều người: hành động chung vs. hành động riêng lẻ cho TOEIC Part 1 (Test 09).",
     "• Hành động chung của cả nhóm: 'They are facing each other', 'Some people are seated in an auditorium', 'Several shoppers are waiting in line'.\n• Hành động 1 người trong nhóm: 'One of the women is handing a brochure to a colleague'.",
     "• Mẹo 1: Tránh bẫy 'all of them / everyone' nếu chỉ có 1–2 người đang làm hành động đó.\n• Mẹo 2: 'One of the men / A woman' thường an toàn hơn khi mô tả chi tiết nhỏ."),
    (1, 10, "speed-elimination-drill", "Full Part 1 Speed & Elimination Checklist", "strategy",
     "Quy trình tổng hợp 6 câu Part 1 đạt điểm tối đa 6/6 cho mục tiêu TOEIC 650+ (Test 10).",
     "• Trước khi nghe: quét 3 điểm (Ai? Đang làm gì? Vật/vị trí xung quanh?).\n• Trong khi nghe: dùng 4 ngón tay hoặc bút đánh dấu ✓ / ? / ✗ theo từng phương án A-B-C-D.\n• Sau khi nghe: chốt ngay trong 2 giây, không nhìn lại câu cũ.",
     "• Mẹo 1: Không bao giờ chọn câu có danh từ không tồn tại trong tranh.\n• Mẹo 2: Tận dụng thời gian đọc hướng dẫn đầu Part 1 để xem trước cả 6 bức tranh."),

    # --- Part 2 (Tests 04-10) ---
    (2, 4, "who-where-questions", "Who & Where Questions (People & Places)", "strategy",
     "Nhận diện nhanh đáp án chuẩn cho câu hỏi Who (người/phòng ban) và Where (địa điểm/kênh) ở Part 2 (Test 04).",
     "• Who → tên riêng (Ms. Linh), chức danh (the accounting manager), phòng ban (Human Resources), hoặc 'I'll handle it' / 'No one has been assigned yet'.\n• Where → giới từ chỉ nơi chốn (in the lobby, on the top shelf, across the street) hoặc kênh số ('on the shared drive', 'in your inbox').",
     "• Mẹo 1: Nghe thấy 'Who' mà đáp án có mốc giờ ('At 3 PM') → loại ngay.\n• Mẹo 2: Câu hỏi 'Where' đôi khi trả lời gián tiếp bằng người giữ đồ ('Ask the receptionist')."),
    (2, 5, "when-howlong-questions", "When & How Long Questions (Time & Duration)", "strategy",
     "Phân biệt câu hỏi When (mốc thời gian) và How long (khoảng thời gian) trong TOEIC Part 2 (Test 05).",
     "• When → mốc cụ thể (Next Tuesday, by 5:00 P.M., right after lunch, as soon as the parts arrive).\n• How long → khoảng thời gian (for two weeks, about thirty minutes, until Friday).\n• Chú ý thì động từ: 'When did...' (quá khứ: two days ago) ≠ 'When will...' (tương lai: next week).",
     "• Mẹo 1: Kiểm tra thì quá khứ vs. tương lai để loại nhanh bẫy sai thì.\n• Mẹo 2: 'How soon' hỏi độ gấp → đáp án hay dùng 'within an hour / right away'."),
    (2, 6, "why-how-questions", "Why & How Questions (Reasons, Methods & Costs)", "strategy",
     "Chiến lược trả lời Why (lý do) và nhóm câu hỏi How (How much/many/often/do) ở Part 2 (Test 06).",
     "• Why → 'Because...', 'To + V' (chỉ mục đích: 'To save shipping costs'), hoặc nêu thẳng lý do không cần 'because' ('The printer broke down').\n• How → phương tiện/cách thức ('By courier', 'Through the online portal').\n• How much → giá tiền; How many → số lượng; How often → tần suất ('Twice a month').",
     "• Mẹo 1: Câu hỏi 'Why don't we...?' là lời ĐỀ NGHỊ, KHÔNG phải hỏi lý do → đáp án đúng là 'That's a good idea'.\n• Mẹo 2: Nghe thật kỹ từ đứng ngay sau 'How'."),
    (2, 7, "indirect-evasive-answers", "Indirect & Evasive Workplace Answers", "strategy",
     "Chinh phục nhóm câu trả lời gián tiếp khó nhất ở câu 18–31 của TOEIC Part 2 (Test 07).",
     "• 4 nhóm câu trả lời gián tiếp xuất hiện nhiều nhất:\n  1. Không biết / chưa kiểm tra: 'I haven't heard back yet', 'Let me check the schedule'.\n  2. Chuyển sang người khác: 'You should ask the project lead'.\n  3. Điều kiện/phụ thuộc: 'It depends on the client's approval'.\n  4. Hỏi ngược lại để làm rõ: 'Which branch are you referring to?'",
     "• Mẹo 1: Ở 10 câu cuối Part 2, đáp án nghe 'thẳng quá' và lặp từ thường là bẫy.\n• Mẹo 2: Loại 2 câu sai hoàn toàn về ngữ cảnh trước, câu còn lại dù gián tiếp vẫn là đáp án đúng."),
    (2, 8, "statements-responses", "Statements & Natural Follow-Up Responses", "strategy",
     "Xử lý dạng câu trần thuật (không có từ để hỏi) trong TOEIC Part 2 (Test 08).",
     "• Khi câu mở đầu là nhận xét/thông báo (ví dụ: 'The projector in Room B isn't working' hoặc 'We ran out of envelopes'), đáp án đúng sẽ là:\n  • Giải pháp: 'I'll call IT right away.'\n  • Thông tin bổ sung: 'There's an extra box in the supply closet.'\n  • Sự đồng tình: 'Yes, it's been acting up all week.'",
     "• Mẹo 1: Nắm bắt cảm xúc/vấn đề (hỏng hóc, thiếu hàng, khen ngợi, trễ hẹn) để chọn câu tiếp nối hợp tình huống.\n• Mẹo 2: Đừng cố tìm từ để hỏi khi câu mở đầu bắt đầu bằng chủ ngữ ('The...', 'Our...', 'I...')."),
    (2, 9, "homophones-tense-traps", "Homophones, Word-Repeat & Tense Traps", "tips_tricks",
     "Tổng hợp 3 loại bẫy kinh điển khiến thí sinh mất điểm oan ở TOEIC Part 2 (Test 09).",
     "• Bẫy 1 — Từ lặp y nguyên: Câu hỏi 'When is the flight leaving?' → bẫy 'I left my bag on the seat'.\n• Bẫy 2 — Từ đồng âm / gần âm: 'write / right', 'meet / meat', 'hire / higher', 'copy / coffee', 'board / bored'.\n• Bẫy 3 — Lệch chủ ngữ/đại từ: Hỏi 'Did Sarah call?' → bẫy 'Yes, he called earlier.'",
     "• Mẹo 1: Ghi nhớ nguyên tắc 'nghe giống quá → nghi ngờ ngay'.\n• Mẹo 2: Chú ý giới tính đại từ (he/she/they) ở câu hỏi về 1 người cụ thể."),
    (2, 10, "stamina-25q-routine", "Full Part 2 25-Question Stamina Strategy", "strategy",
     "Chiến lược giữ tập trung trọn vẹn 25 câu Part 2 (Q7–Q31) không bị mất nhịp (Test 10).",
     "• 10 câu đầu (Q7–Q16): tập trung bắt 2 từ đầu câu hỏi, tốc độ chốt nhanh.\n• 15 câu sau (Q17–Q31): tăng cảnh giác với câu trần thuật và câu trả lời gián tiếp; luôn nghe đủ A-B-C trước khi tô phiếu.\n• Nhịp thở: tô đáp án trong 2 giây rồi thả lỏng mắt chuẩn bị nghe từ đầu của câu kế tiếp.",
     "• Mẹo 1: Nếu lỡ mất câu hỏi, đừng đoán mò theo từ lặp — hãy dựa vào sự liên kết logic giữa 3 phương án.\n• Mẹo 2: Giữ đầu bút ngay tại chữ cái A để phản xạ loại trừ tức thì."),

    # --- Part 3 (Tests 04-10) ---
    (3, 4, "office-scheduling-meetings", "Office Operations, Scheduling & Meetings", "vocabulary",
     "Chủ đề hội thoại văn phòng, sắp lịch họp, phân công dự án trong TOEIC Part 3 (Test 04).",
     "• Từ vựng & cụm hay gặp: reschedule a meeting (dời lịch họp), finalize the agenda (chốt chương trình họp), revise a budget proposal (sửa đề xuất ngân sách), reserve a conference room (đặt phòng họp), meet a tight deadline (kịp hạn gấp).",
     "• Mẹo 1: Khi 2 người bàn đổi giờ họp, giờ ĐƯỢC CHỐT luôn nằm ở lượt nói sau cùng.\n• Mẹo 2: Câu hỏi 'What does the man offer to do?' luôn nghe ở lượt nói của giọng nam."),
    (3, 5, "customer-service-orders", "Customer Service, Orders & Complaints", "vocabulary",
     "Chủ đề chăm sóc khách hàng, khiếu nại đơn hàng, đổi trả và bảo hành ở Part 3 (Test 05).",
     "• Từ vựng & cụm hay gặp: defective item (hàng lỗi), issue a full refund (hoàn tiền đầy đủ), waive the shipping fee (miễn phí giao hàng), check the order number (kiểm tra mã đơn), expedited delivery (giao hàng hỏa tốc).",
     "• Mẹo 1: Câu 1 thường hỏi 'Why is the woman calling?' → nghe ngay 2 câu đầu của người gọi.\n• Mẹo 2: Câu 3 thường hỏi nhân viên hỗ trợ đề xuất giải pháp gì (refund / replacement / discount)."),
    (3, 6, "travel-hotel-events", "Travel, Hotel & Event Planning", "vocabulary",
     "Chủ đề công tác, đặt phòng khách sạn, hội thảo và dịch vụ ăn uống ở Part 3 (Test 06).",
     "• Từ vựng & cụm hay gặp: complimentary breakfast (bữa sáng miễn phí), shuttle service (xe đưa đón), catering menu (thực đơn tiệc), keynote speaker (diễn giả chính), registration badge (thẻ đăng ký), upgrade a room (nâng hạng phòng).",
     "• Mẹo 1: Chú ý yêu cầu đặc biệt của khách (dietary restriction, late check-in, extra chairs).\n• Mẹo 2: Paraphrase quen thuộc: 'no extra charge' = 'complimentary' = 'free'."),
    (3, 7, "hr-hiring-training", "Human Resources, Hiring & Training", "vocabulary",
     "Chủ đề tuyển dụng, phỏng vấn, đào tạo nhân viên mới và phúc lợi công sở ở Part 3 (Test 07).",
     "• Từ vựng & cụm hay gặp: job applicant / candidate (ứng viên), orientation session (buổi định hướng), employee handbook (sổ tay nhân viên), performance evaluation (đánh giá năng lực), cover a shift (trực thay ca).",
     "• Mẹo 1: Xác định nhanh ai là người mới (new hire) và ai là quản lý/HR qua lời hướng dẫn.\n• Mẹo 2: Câu 3 hay hỏi tài liệu cần mang theo hoặc phòng cần đến tiếp theo."),
    (3, 8, "technical-repairs-facilities", "Technical Issues, Repairs & Facilities", "vocabulary",
     "Chủ đề sự cố kỹ thuật, bảo trì tòa nhà, thiết bị văn phòng và CNTT ở Part 3 (Test 08).",
     "• Từ vựng & cụm hay gặp: out of order / malfunctioning (bị hỏng), software update (cập nhật phần mềm), maintenance crew (đội bảo trì), power outage (mất điện), inspect the ventilation system (kiểm tra hệ thống thông gió).",
     "• Mẹo 1: Nghe rõ nguyên nhân sự cố (câu 2) và phương án tạm thời trong lúc chờ sửa (câu 3).\n• Mẹo 2: 'technician / repairperson / IT specialist' hay được paraphrase qua hành động sửa chữa."),
    (3, 9, "next-action-speaker-role", "Next-Action & Speaker-Role Inference", "strategy",
     "Kỹ thuật suy luận nghề nghiệp, địa điểm và hành động tiếp theo trong Part 3 (Test 09).",
     "• Suy luận địa điểm/nghề nghiệp: dựa vào cụm từ gợi ý (ví dụ: 'receipt, fitting room, size medium' → clothing store; 'boarding pass, gate 12' → airport).\n• Hành động tiếp theo ('What will the man probably do next?'): lắng nghe các mẫu 'I'll go ahead and...', 'Let me...', 'I'd better...'.",
     "• Mẹo 1: Đừng đợi băng nói thẳng tên nghề nghiệp — hãy ghép 2–3 danh từ đặc trưng.\n• Mẹo 2: Chú ý lời nhờ vả ở lượt nói cuối cùng ('Could you send me that file?')."),
    (3, 10, "part3-pacing-routine", "Full Part 3 Pacing & 3-Question Preview Routine", "strategy",
     "Chiến lược quản lý nhịp đọc trước cho đủ 13 đoạn hội thoại (39 câu) của Part 3 (Test 10).",
     "• Nhịp chuẩn cho mỗi đoạn 3 câu:\n  1. Tô đáp án đoạn cũ trong 4 giây.\n  2. Dùng 10–12 giây còn lại đọc nhanh 3 câu hỏi của đoạn mới (chỉ đọc câu hỏi, gạch từ khóa ai/cái gì).\n  3. Khi băng chạy, mắt bám theo 4 đáp án từng câu theo đúng thứ tự câu 1 → 2 → 3.",
     "• Mẹo 1: Luôn đọc trước tối thiểu 3 câu hỏi; nếu kịp mới liếc qua 4 đáp án ngắn.\n• Mẹo 2: Không bao giờ dừng lại tô chậm làm trễ nhịp đọc của đoạn tiếp theo."),

    # --- Part 4 (Tests 04-10) ---
    (4, 4, "business-meetings-excerpts", "Business Meetings & Excerpts", "vocabulary",
     "Chủ đề trích đoạn cuộc họp nội bộ, báo cáo doanh số và kế hoạch quý ở Part 4 (Test 04).",
     "• Từ vựng & cụm hay gặp: quarterly revenue (doanh thu quý), launch a campaign (khởi động chiến dịch), cut overhead costs (cắt giảm chi phí vận hành), assign tasks (phân công nhiệm vụ), circulate a handout (phát tài liệu).",
     "• Mẹo 1: Câu đầu cuộc họp thường nêu mục đích ('Thanks for coming to discuss...').\n• Mẹo 2: Câu cuối cuộc họp hay mời người tiếp theo phát biểu hoặc phát tài liệu cho người nghe."),
    (4, 5, "product-launches-ads", "Product Launches & Radio Advertisements", "vocabulary",
     "Chủ đề quảng cáo sản phẩm, khai trương cửa hàng và khuyến mãi trên radio ở Part 4 (Test 05).",
     "• Từ vựng & cụm hay gặp: grand opening (khai trương), limited-time offer (ưu đãi có hạn), money-back guarantee (cam kết hoàn tiền), energy-efficient (tiết kiệm năng lượng), grand prize (giải đặc biệt).",
     "• Mẹo 1: Câu 1 hỏi sản phẩm/dịch vụ được quảng cáo; câu 2 hỏi điểm nổi bật; câu 3 hỏi cách nhận ưu đãi (visit website / bring coupon).\n• Mẹo 2: Chú ý từ 'this weekend only / first 50 customers'."),
    (4, 6, "transit-public-notices", "Airport, Train & Public Transit Notices", "vocabulary",
     "Chủ đề thông báo sân bay, nhà ga, bảo trì giao thông và thời tiết ở Part 4 (Test 06).",
     "• Từ vựng & cụm hay gặp: boarding gate (cổng lên máy bay), delayed due to weather (hoãn do thời tiết), shuttle bus (xe trung chuyển), overhead bin (ngăn hành lý phía trên), final call (thông báo cuối).",
     "• Mẹo 1: Bắt ngay lý do trễ/đổi cổng và hành động yêu cầu hành khách làm (keep ticket ready, proceed to Gate B).\n• Mẹo 2: Cẩn thận con số cổng, giờ khởi hành và số hiệu chuyến."),
    (4, 7, "speaker-introductions-awards", "Speaker Introductions & Award Ceremonies", "vocabulary",
     "Chủ đề giới thiệu diễn giả, lễ trao giải và sự kiện doanh nghiệp ở Part 4 (Test 07).",
     "• Từ vựng & cụm hay gặp: distinguished guest (khách mời danh dự), best-selling author (tác giả sách bán chạy), lifetime achievement (thành tựu trọn đời), keynote presentation (bài thuyết trình chính), question-and-answer session (phần hỏi đáp).",
     "• Mẹo 1: Phần giữa đoạn liệt kê thành tích trước đây của diễn giả → câu 2 hay hỏi về kinh nghiệm/giải thưởng.\n• Mẹo 2: Câu cuối giới thiệu chủ đề bài nói sắp tới ('Please welcome Dr. ... who will speak about...')."),
    (4, 8, "weather-traffic-news", "Weather, Traffic & News Reports", "vocabulary",
     "Chủ đề bản tin giao thông, dự báo thời tiết và tin tức kinh doanh địa phương ở Part 4 (Test 08).",
     "• Từ vựng & cụm hay gặp: heavy congestion (tắc nghẽn nặng), alternate route (tuyến đường thay thế), lane closure (đóng làn đường), severe thunderstorm (mưa dông lớn), local economy (kinh tế địa phương).",
     "• Mẹo 1: Bắt tên tuyến đường/cầu đang sửa và hướng đi thay thế được khuyên dùng.\n• Mẹo 2: Câu cuối bản tin hay giới thiệu tiết mục tiếp theo ('Stay tuned for...')."),
    (4, 9, "implied-listener-action", "Implied Meaning & Listener Action Questions", "strategy",
     "Xử lý câu hỏi hàm ý và câu hỏi hành động của người nghe trong TOEIC Part 4 (Test 09).",
     "• Câu hỏi hàm ý ('What does the speaker imply when saying...?'): dựa vào câu trước/sau để hiểu người nói đang cảnh báo, xin lỗi, hay nhấn mạnh sự khẩn cấp.\n• Câu hỏi hành động ('What are listeners asked to do?'): nghe các động từ mệnh lệnh ('Please sign...', 'Make sure to...', 'Be sure to...').",
     "• Mẹo 1: Đáp án đúng cho câu hàm ý luôn dùng ngôn ngữ trung tính, khách quan.\n• Mẹo 2: Nếu có cụm 'before leaving today / by Friday', đó chính là trọng tâm câu số 3."),
    (4, 10, "part4-concentration-routine", "Full Part 4 Concentration & Time-Buffer Routine", "strategy",
     "Chiến lược hoàn thành trọn vẹn 10 bài nói (30 câu, Q71–Q100) ở cuối phần Listening (Test 10).",
     "• Phân bổ năng lượng: Part 4 nằm cuối 45 phút nghe nên dễ mệt — hãy đọc ngắn gọn chỉ 2–3 từ khóa mỗi câu hỏi.\n• Giữ kỷ luật: nghe xong bài nào chốt đáp án bài đó ngay trong 3 giây để có 10 giây đọc trước bài tiếp theo.",
     "• Mẹo 1: Với câu Graphic ở cuối Part 4, nhìn ngay cột dữ liệu khác biệt nhất trước khi băng chạy.\n• Mẹo 2: Sau câu 100, chuyển ngay sang Part 5 Reading để tận dụng tối đa 75 phút đọc hiểu."),

    # --- Part 5 (Tests 04-10, Teaching-only supplements alongside 3 Mixed sets) ---
    (5, 4, "pronouns-reflexive-possessive", "Pronouns, Possessives & Reflexive Forms", "grammar",
     "Bảng đại từ nhân xưng, tính từ sở hữu, đại từ sở hữu và đại từ phản thân trong TOEIC Part 5 (Test 04).",
     "• Tính từ sở hữu (my/our/their/its) + Danh từ.\n• Đại từ sở hữu (mine/ours/theirs) đứng độc lập thay thế 'tính từ sở hữu + danh từ'.\n• Đại từ phản thân (myself/themselves): dùng khi chủ ngữ và tân ngữ là cùng một đối tượng, hoặc trong cụm 'by oneself' (tự mình).",
     "• Mẹo 1: Thấy giới từ 'by ____' ở cuối câu → kiểm tra ngay đại từ phản thân khớp với chủ ngữ.\n• Mẹo 2: Phân biệt 'its' (của nó — sở hữu) với 'it's' (it is)."),
    (5, 5, "modals-infinitives-gerunds", "Modals, Infinitives (to V) & Gerunds (V-ing)", "grammar",
     "Phân biệt động từ theo sau bởi to-V và V-ing cùng động từ khuyết thiếu ở Part 5 (Test 05).",
     "• Sau giới từ (in, on, for, by, without, prior to, look forward to) → luôn dùng V-ing.\n• Động từ + to V: decide, plan, agree, expect, manage, fail, offer, request.\n• Động từ + V-ing: consider, avoid, recommend, suggest, postpone, finish, enjoy.",
     "• Mẹo 1: Nhớ cụm bẫy kinh điển 'look forward to + V-ing' và 'be dedicated to + V-ing' ('to' ở đây là giới từ!).\n• Mẹo 2: Sau động từ khuyết thiếu (will/should/must/may) luôn là V nguyên mẫu."),
    (5, 6, "relative-clauses-reduced", "Relative Clauses & Reduced Relative Clauses", "grammar",
     "Đại từ quan hệ (who/which/that/whose/where) và rút gọn mệnh đề quan hệ ở Part 5 (Test 06).",
     "• Chỉ người làm chủ ngữ: who / that; chỉ vật: which / that; sở hữu + N: whose; nơi chốn + S+V: where.\n• Rút gọn mệnh đề quan hệ: chủ động → V-ing ('employees working remotely'); bị động → V3/ed ('goods manufactured locally').",
     "• Mẹo 1: Không dùng 'that' sau dấu phẩy (mệnh đề quan hệ không xác định) hoặc sau giới từ ('in which').\n• Mẹo 2: Nếu câu ĐÃ có động từ chính chia thì, chỗ trống bổ nghĩa danh từ thường là phân từ rút gọn (V-ing/V3-ed)."),
    (5, 7, "business-verbs-collocations", "High-Frequency Business Verbs & Collocations", "vocabulary",
     "Bộ động từ công sở tần suất cao nhất trong TOEIC Part 5 (Test 07).",
     "• comply with (tuân thủ quy định), submit a proposal (nộp đề xuất), allocate funds (phân bổ ngân sách), expedite an order (đẩy nhanh đơn hàng), notify staff of (thông báo cho nhân viên về), exceed expectations (vượt kỳ vọng).",
     "• Mẹo 1: Học động từ kèm tân ngữ chuẩn (collocation) giúp dịch nhanh và tránh bẫy nghĩa gần nhau.\n• Mẹo 2: Chú ý giới từ đi kèm sau động từ ('comply WITH', 'participate IN', 'apply FOR')."),
    (5, 8, "confusing-adj-adv-pairs", "Confusing Adjective & Adverb Pairs", "vocabulary",
     "Phân biệt các cặp trạng từ dễ nhầm lẫn trong TOEIC Part 5 (Test 08).",
     "• late (trễ) ≠ lately (gần đây — hay đi với Hiện tại hoàn thành).\n• hard (chăm chỉ/khó) ≠ hardly (hầu như không).\n• high (cao — vị trí) ≠ highly (rất, cực kỳ — 'highly recommended').\n• close (gần) ≠ closely (chặt chẽ — 'work closely with').\n• near (gần vị trí) ≠ nearly (gần như — 'nearly 500 guests').",
     "• Mẹo 1: Thấy 'has/have + V3' và chỗ trống cuối câu → ưu tiên 'lately / recently'.\n• Mẹo 2: Trước con số (nearly 200, approximately 50%) luôn dùng 'nearly / almost', không dùng 'near'."),
    (5, 9, "prepositions-vs-conjunctions", "Prepositions vs. Conjunctions Speed Matrix", "grammar",
     "Bảng đối chiếu nhanh Giới từ (+ N/V-ing) vs. Liên từ (+ S+V) cho TOEIC Part 5 (Test 09).",
     "• Nguyên nhân: Because / Since / As (+ S+V) vs. Because of / Due to / Owing to (+ N).\n• Nhượng bộ: Although / Even though / While (+ S+V) vs. Despite / In spite of (+ N).\n• Thời gian: While (+ S+V) vs. During (+ N — 'during the seminar').\n• Điều kiện: Unless / Provided that (+ S+V) vs. Without (+ N).",
     "• Mẹo 1: Chỉ cần đếm xem cụm sau chỗ trống có động từ chia thì hay không là chốt được 80% câu dạng này trong 5 giây.\n• Mẹo 2: 'During' KHÔNG bao giờ đi với mệnh đề S+V."),
    (5, 10, "part5-10min-pacing", "Full Part 5 30-Question 10-Minute Pacing Plan", "strategy",
     "Chiến lược giải gọn 30 câu Part 5 trong 10 phút để giữ 55 phút cho Part 7 (Test 10).",
     "• Nhóm 1 — Câu ngữ pháp/từ loại (~15 câu): chỉ nhìn 3 từ trước & sau chỗ trống, giải trong 10–15 giây/câu.\n• Nhóm 2 — Câu từ vựng dịch nghĩa (~15 câu): đọc nhanh chủ ngữ–động từ–tân ngữ, giải trong 20–25 giây/câu.\n• Tổng mục tiêu: ≤ 10 phút cho 30 câu (Q101–Q130).",
     "• Mẹo 1: Nhìn 4 đáp án TRƯỚC khi đọc đề để biết ngay câu đó kiểm tra ngữ pháp hay từ vựng.\n• Mẹo 2: Câu nào phân vân quá 30 giây thì khoanh phương án hợp lý nhất và đi tiếp."),

    # --- Part 6 (Tests 04-10, Teaching-only supplements alongside 3 Mixed sets) ---
    (6, 4, "business-emails-memos", "Business Emails & Internal Memos", "strategy",
     "Đặc trưng cấu trúc email nội bộ và memo công sở trong TOEIC Part 6 (Test 04).",
     "• Mở email: nêu mục đích ('I am writing to inform you...', 'Thank you for your inquiry...').\n• Thân email: trình bày thay đổi, yêu cầu hành động hoặc xác nhận đơn hàng.\n• Kết email: lời cảm ơn, liên hệ hỗ trợ ('Please feel free to contact...', 'We look forward to...').",
     "• Mẹo 1: Luôn đọc dòng Subject trước — nó tóm gọn chủ đề cả đoạn chỉ trong 5 từ.\n• Mẹo 2: Chú ý ngôi xưng (I/we vs. you) để chọn đúng đại từ trong câu điền khuyết."),
    (6, 5, "press-releases-announcements", "Press Releases & Product Announcements", "vocabulary",
     "Từ vựng thông cáo báo chí, ra mắt sản phẩm và mở rộng kinh doanh ở Part 6 (Test 05).",
     "• Từ vựng hay gặp: unveil / launch (ra mắt), headquarters (trụ sở chính), expand operations (mở rộng hoạt động), flagship store (cửa hàng chủ lực), cutting-edge / innovative (tiên tiến), anticipated (được mong đợi).",
     "• Mẹo 1: Thông cáo báo chí hay dùng thì tương lai ('will open next month') kết hợp hiện tại hoàn thành ('has grown steadily').\n• Mẹo 2: Để ý câu trích dẫn của CEO/Giám đốc ở đoạn cuối."),
    (6, 6, "policy-updates-hr-notices", "Policy Updates & HR Notices", "vocabulary",
     "Ngôn ngữ thông báo chính sách công ty, quy định làm việc và phúc lợi nhân sự ở Part 6 (Test 06).",
     "• Cụm từ chuẩn: effective immediately / effective May 1 (có hiệu lực từ...), in accordance with (theo đúng quy định), reimbursement policy (chính sách hoàn phí), paid leave (nghỉ phép có lương), mandatory compliance (tuân thủ bắt buộc).",
     "• Mẹo 1: Thông báo chính sách dùng nhiều câu bị động ('Requests must be approved by...').\n• Mẹo 2: Kiểm tra mốc ngày có hiệu lực để chọn thì động từ phù hợp."),
    (6, 7, "transition-adverbs-cohesion", "Transition Adverbs (However, Therefore, Otherwise)", "grammar",
     "Cách chọn trạng từ liên kết đầu câu trong TOEIC Part 6 (Test 07).",
     "• Tương phản: However, Nevertheless, On the other hand (tuy nhiên).\n• Kết quả: Therefore, Consequently, As a result (do đó).\n• Bổ sung: Furthermore, Moreover, In addition (hơn nữa).\n• Điều kiện ngược: Otherwise (nếu không thì — ví dụ: 'Register by Friday. Otherwise, your seat will be released.').",
     "• Mẹo 1: Đọc kỹ câu LIỀN TRƯỚC trạng từ liên kết để xác định quan hệ logic (bổ sung, đối lập, hay nguyên nhân–kết quả).\n• Mẹo 2: 'Otherwise' cực hay xuất hiện sau câu nêu hạn chót/yêu cầu bắt buộc."),
    (6, 8, "paragraph-tense-consistency", "Verb Tense Consistency Across Paragraphs", "grammar",
     "Giữ nhất quán thì động từ xuyên suốt đoạn văn trong TOEIC Part 6 (Test 08).",
     "• Đoạn kể lại sự kiện đã hoàn tất (hội nghị tháng trước, báo cáo năm ngoái) → Quá khứ đơn.\n• Đoạn thông báo sự kiện sắp diễn ra → Tương lai đơn (will + V) hoặc Hiện tại tiếp diễn mang nghĩa tương lai.\n• Mốc 'since + quá khứ / over the past five years' → Hiện tại hoàn thành.",
     "• Mẹo 1: Khi câu chứa chỗ trống KHÔNG có trạng từ chỉ thời gian, hãy tìm mốc thời gian ở câu trước hoặc đầu đoạn.\n• Mẹo 2: Chú ý sự chuyển đổi từ quá khứ (vấn đề đã xảy ra) sang tương lai (giải pháp sắp áp dụng)."),
    (6, 9, "pronoun-lexical-cohesion", "Pronoun Reference & Lexical Cohesion", "strategy",
     "Kỹ thuật bám mạch đại từ và từ đồng nghĩa lặp ý trong TOEIC Part 6 (Test 09).",
     "• Kiểm tra danh từ số ít vs. số nhiều ở câu trước: 'the new policy' → 'it / this policy'; 'the updated guidelines' → 'they / these guidelines'.\n• Chú ý từ thay thế đồng nghĩa: 'customers' → 'shoppers / clients'; 'manual' → 'guidebook'.",
     "• Mẹo 1: Đại từ chỉ định 'this / these / such' trong câu điền cả câu là manh mối vàng để khớp với danh từ câu trước.\n• Mẹo 2: Loại ngay phương án có đại từ sai số ít/số nhiều so với chủ thể đoạn văn."),
    (6, 10, "part6-8min-strategy", "Full Part 6 16-Question 8-Minute Strategy", "strategy",
     "Chiến lược hoàn thành 4 đoạn Part 6 (16 câu, Q131–Q146) trong 8 phút (Test 10).",
     "• Đọc nhanh từ đầu đoạn đến câu chứa chỗ trống (không bỏ qua đoạn đầu vì hay chứa bối cảnh thì/chủ đề).\n• Giải 3 câu từ vựng/ngữ pháp trước (~20 giây/câu), dành ~45 giây cho câu điền cả câu.\n• Tổng mục tiêu: ≤ 2 phút/đoạn (≤ 8 phút cho cả Part 6).",
     "• Mẹo 1: Đọc lướt câu sau chỗ trống để chắc chắn không bỏ sót manh mối ngữ cảnh.\n• Mẹo 2: Hoàn tất Part 5 + Part 6 trong ≤ 18 phút để dành trọn 57 phút cho Part 7."),

    # --- Part 7 (Tests 04-10, Teaching-only supplements alongside 3 Mixed sets) ---
    (7, 4, "text-message-chains", "Text Message Chains & Instant Chat Threads", "strategy",
     "Chiến lược đọc chuỗi tin nhắn công việc và giải câu hỏi hàm ý trong Part 7 (Test 04).",
     "• Tin nhắn ngắn (3–6 lượt) luôn có mốc giờ và tên người gửi; mạch hội thoại đi thẳng vào 1 vấn đề cụ thể (giao hàng trễ, đổi phòng họp, thiếu tài liệu).\n• Câu hỏi quen thuộc: 'At 2:15 P.M., what does Mr. Tan most likely mean when he writes, \"No problem\"?'",
     "• Mẹo 1: Để giải câu hàm ý ở mốc giờ X, đọc tin nhắn NGAY TRƯỚC mốc giờ X.\n• Mẹo 2: Chú ý tin nhắn cuối cùng — thường chốt người phụ trách hoặc mốc thời gian mới."),
    (7, 5, "forms-invoices-receipts", "Forms, Invoices, Receipts & Order Summaries", "strategy",
     "Đọc hiểu bảng biểu, hóa đơn, phiếu đặt hàng và ghi chú chân trang ở Part 7 (Test 05).",
     "• Luôn quét 4 vùng của hóa đơn/biểu mẫu: (1) Tên khách hàng & ngày lập, (2) Bảng mặt hàng/số lượng/đơn giá, (3) Chiết khấu/phí vận chuyển/tổng tiền, (4) Dòng ghi chú nhỏ (*Note / Terms) ở cuối trang.",
     "• Mẹo 1: Đáp án câu hỏi suy luận hay ẩn trong dòng ghi chú nhỏ ở cuối bảng (ví dụ: 'Free shipping on orders over $100').\n• Mẹo 2: Kiểm tra kỹ cột Quantity × Unit Price khi đề hỏi mặt hàng nào đắt nhất hoặc mua nhiều nhất."),
    (7, 6, "job-postings-cover-letters", "Job Postings & Cover Letters", "vocabulary",
     "Từ vựng tuyển dụng, yêu cầu ứng viên và thư xin việc trong TOEIC Part 7 (Test 06).",
     "• Cụm từ cốt lõi: qualifications / requirements (yêu cầu), preferred / desired (ưu tiên, không bắt buộc), responsibilities / duties (trách nhiệm), competitive salary (lương cạnh tranh), bilingual proficiency (thành thạo song ngữ), attach a résumé / references (đính kèm CV / người tham chiếu).",
     "• Mẹo 1: Phân biệt cực kỹ 'Required' (bắt buộc) với 'Preferred / A plus' (ưu tiên) — đề hay bẫy ở điểm này.\n• Mẹo 2: Trong bài Double Passage (Tin tuyển dụng + Thư ứng tuyển), so sánh xem ứng viên đáp ứng hay thiếu tiêu chí nào."),
    (7, 7, "articles-reviews-feedback", "Articles, Reviews & Customer Feedback", "strategy",
     "Đọc hiểu bài báo kinh doanh, bài đánh giá sản phẩm/dịch vụ và thư góp ý ở Part 7 (Test 07).",
     "• Bài báo (Article): đoạn 1 nêu sự kiện chính (Ai/Cái gì/Ở đâu/Khi nào); các đoạn giữa nêu trích dẫn chuyên gia và số liệu; đoạn cuối nêu kế hoạch tương lai.\n• Đánh giá (Review): chú ý điểm khen vs. điểm chê ('Although the room was spacious, the Wi-Fi was unreliable').",
     "• Mẹo 1: Câu hỏi 'What does the reviewer suggest improving?' → tìm ngay các từ chuyển hướng 'However / Unfortunately / The only drawback'.\n• Mẹo 2: Không cần hiểu 100% từ chuyên ngành — bám vào chủ ngữ và động từ chính của câu."),
    (7, 8, "not-true-verification", "NOT / TRUE & Detail Verification Techniques", "strategy",
     "Kỹ thuật xử lý nhanh câu hỏi 'What is NOT mentioned / NOT true?' trong Part 7 (Test 08).",
     "• Quy trình 3 bước:\n  1. Đọc 4 phương án A-B-C-D trước, chọn từ khóa dễ quét nhất (tên riêng, con số, danh từ cụ thể).\n  2. Quét trong bài để gạch bỏ 3 phương án ĐƯỢC nhắc tới đúng sự thật.\n  3. Phương án còn lại (không có trong bài hoặc bị nói ngược sự thật) chính là đáp án.",
     "• Mẹo 1: Không đọc lại cả bài từ đầu — chỉ quét đúng đoạn chứa nhóm thông tin liệt kê.\n• Mẹo 2: Câu hỏi NOT thường gom 3 ý đúng nằm liền kề nhau trong cùng 1 đoạn hoặc danh sách gạch đầu dòng."),
    (7, 9, "vocab-in-context-insertion", "Vocabulary-in-Context & Sentence Insertion in Part 7", "strategy",
     "Giải 2 dạng câu hỏi nâng cao của Part 7: Từ đồng nghĩa theo ngữ cảnh & Chèn câu vào [1]–[4] (Test 09).",
     "• Từ đồng nghĩa theo ngữ cảnh ('The word \"run\" in paragraph 2 is closest in meaning to...'): thay từng đáp án A-B-C-D trực tiếp vào câu gốc để chọn từ giữ nguyên nghĩa ('operate / manage', KHÔNG chọn nghĩa thông dụng nhất một cách máy móc).\n• Chèn câu vào [1]–[4]: kiểm tra đại từ (this, they, it), từ nối (However, In addition) và thứ tự logic trước–sau.",
     "• Mẹo 1: Với câu từ vựng theo ngữ cảnh, nghĩa phổ biến nhất hàng ngày thường là bẫy.\n• Mẹo 2: Với câu chèn [1]–[4], đọc câu ngay trước và ngay sau từng vị trí để kiểm tra độ khớp mạch."),
    (7, 10, "triple-passage-time-plan", "Triple Passages & 55-Minute Reading Time Allocation", "strategy",
     "Chiến lược chinh phục 3 đoạn văn liên kết (Triple Passages) và phân bổ 55 phút cho Part 7 (Test 10).",
     "• Phân bổ thời gian chuẩn cho 54 câu Part 7 (Q147–Q200):\n  • Single Passages (29 câu, Q147–Q175): ~25 phút.\n  • Double & Triple Passages (25 câu, Q176–Q200): ~30 phút (~6 phút/bộ 5 câu).\n• Chiến lược Triple Passage: đọc câu 1–2 khớp Đoạn 1; câu 3–4 khớp Đoạn 2–3; câu 5 thường là câu tổng hợp chéo cả 2–3 đoạn.",
     "• Mẹo 1: Đọc tiêu đề cả 3 văn bản trước (ví dụ: Web Page + Email + Invoice) để biết mỗi văn bản chứa loại dữ kiện gì.\n• Mẹo 2: Dành 1 phút cuối kiểm tra không bỏ trống câu nào trên phiếu trả lời."),
]


def build_lesson_packages() -> dict[str, dict[str, Any]]:
    """Return 70 original TOEIC 650 teaching lesson packages (10 per Part across all 7 Parts)."""
    packages: dict[str, dict[str, Any]] = {
        # --- Listening Part 1 (3 Teaching-only Sets) ---
        "teaching-part1-photos.json": {
            "lesson": {
                "slug": "s5-teaching-part1-photos",
                "title": "TOEIC Part 1 Teaching: Photograph Description",
                "description": (
                    "Bài giảng chiến lược và mẹo tránh bẫy cho TOEIC Listening Part 1 (Mô tả tranh), "
                    "giúp phân biệt hành động đang diễn ra và trạng thái tĩnh của vật."
                ),
                "toeicPart": 1,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Chiến lược phân tích tranh TOEIC Part 1 (3 giây trước khi nghe)",
                    "body": (
                        "1. Tranh có người (1 người hoặc nhiều người):\n"
                        "   • Quan sát ngay động tác tay/chân, hướng nhìn, trang phục và vật đang cầm.\n"
                        "   • Ghi nhớ cấu trúc chủ động tiếp diễn: 'is/are + V-ing' (ví dụ: is handing a folder, are seated at a table).\n\n"
                        "2. Tranh chỉ có vật / phong cảnh (không có người):\n"
                        "   • Loại ngay câu có 'being + V3/ed' (vì không có người thực hiện hành động).\n"
                        "   • Tập trung vào vị trí (next to, stacked on, lined up along) và trạng thái tĩnh ('has/have been + V3/ed' hoặc 'is/are + V3/ed')."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo tránh bẫy kinh điển ở Part 1",
                    "body": (
                        "• Mẹo 1 — Bẫy từ phát âm gần giống: cẩn thận các cặp như 'work / walk', 'copy / coffee', "
                        "'wearing / carrying', 'cleaning / leaning'.\n"
                        "• Mẹo 2 — Bẫy đúng 1 nửa: câu đọc đúng danh từ trong tranh nhưng sai động từ hoặc sai vị trí → loại ngay.\n"
                        "• Mẹo 3 — Giữ bút trên 4 phương án A-B-C-D để loại trừ trực tiếp ngay khi nghe xong từng câu."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part1-positions-prepositions.json": {
            "lesson": {
                "slug": "s5-teaching-part1-positions-prepositions",
                "title": "TOEIC Part 1 Teaching: Spatial Prepositions & Objects",
                "description": (
                    "Cụm giới từ chỉ vị trí và trạng thái sắp xếp đồ vật trong TOEIC Part 1 "
                    "(stacked on, lined up along, hanging from, facing each other)."
                ),
                "toeicPart": 1,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "vocabulary",
                    "title": "Giới từ vị trí & động từ trạng thái hay gặp ở Part 1",
                    "body": (
                        "1. Cụm vị trí vật thể:\n"
                        "   • stacked / piled on top of each other — xếp chồng lên nhau\n"
                        "   • lined up along the walkway — xếp hàng dọc lối đi\n"
                        "   • hanging from the ceiling / mounted on the wall — treo trên trần / gắn trên tường\n"
                        "   • scattered across the desk — rải rác khắp mặt bàn\n\n"
                        "2. Động từ trạng thái vs. hành động:\n"
                        "   • 'is wearing a jacket' (đang mặc trên người) ≠ 'is putting on a jacket' (đang xỏ tay mặc vào).\n"
                        "   • 'is seated / sitting' (đang ngồi sẵn) ≠ 'is taking a seat' (đang ngồi xuống)."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo chốt nhanh câu tranh không có người",
                    "body": (
                        "• Mẹo 1 — Nghe thấy 'being' trong tranh không có người → loại ngay 99%.\n"
                        "• Mẹo 2 — Chú ý hậu cảnh (background): đèn treo, ghế trống, bảng hiệu, cây cối đôi khi mới là chủ thể của đáp án đúng.\n"
                        "• Mẹo 3 — Phân biệt 'next to / beside' (kế bên) với 'across from / opposite' (đối diện)."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part1-similar-sounds.json": {
            "lesson": {
                "slug": "s5-teaching-part1-similar-sounds",
                "title": "TOEIC Part 1 Teaching: Similar-Sounding Word Traps",
                "description": (
                    "Nhận diện các cặp từ phát âm gần giống và động từ hành động công sở phổ biến "
                    "để tránh bẫy nghe nhầm trong TOEIC Part 1."
                ),
                "toeicPart": 1,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "vocabulary",
                    "title": "Các cặp từ dễ nghe nhầm & động từ hành động Part 1",
                    "body": (
                        "1. Cặp từ phát âm gần giống (Sound-alike traps):\n"
                        "   • leaning against (tựa vào) vs. cleaning (lau dọn)\n"
                        "   • reaching for (với tay lấy) vs. reading (đọc)\n"
                        "   • boarding a bus (lên xe buýt) vs. bordering (giáp ranh)\n"
                        "   • pouring (rót) vs. pulling (kéo) vs. pushing (đẩy)\n\n"
                        "2. Động từ công sở tần suất cao:\n"
                        "   • adjusting equipment (điều chỉnh thiết bị), inspecting a document (kiểm tra tài liệu), "
                        "handing over a package (trao gói hàng), typing on a keyboard (gõ bàn phím)."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo nghe rõ động từ chính trong 4 phương án",
                    "body": (
                        "• Mẹo 1 — Đừng chỉ chờ danh từ quen mắt: hãy tập trung vào ĐỘNG TỪ ngay sau chủ ngữ.\n"
                        "• Mẹo 2 — Nếu hai người đang nhìn nhau nói chuyện, ưu tiên 'having a discussion / facing each other' hơn là hành động đơn lẻ.\n"
                        "• Mẹo 3 — Gặp từ lạ đừng hoảng: dùng phương pháp loại trừ 3 câu chắc chắn sai."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part2-qa.json": {
            "lesson": {
                "slug": "s5-teaching-part2-qa",
                "title": "TOEIC Part 2 Teaching: Question-Response",
                "description": (
                    "Bài giảng chiến lược nghe từ để hỏi (Wh-questions, Yes/No, câu hỏi lựa chọn) "
                    "và mẹo xử lý câu trả lời gián tiếp trong TOEIC Listening Part 2."
                ),
                "toeicPart": 2,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Bắt 3 từ đầu tiên để chốt dạng câu hỏi Part 2",
                    "body": (
                        "1. Câu hỏi Wh- (Who / When / Where / Why / How):\n"
                        "   • Loại ngay đáp án bắt đầu bằng 'Yes' hoặc 'No'.\n"
                        "   • Who → tên người/chức danh/phòng ban; When → mốc thời gian; Where → địa điểm/tầng/email.\n\n"
                        "2. Câu hỏi Yes/No & Câu hỏi đuôi (Tag questions):\n"
                        "   • Không nhất thiết phải có từ 'Yes/No'; nhiều đáp án đúng trả lời bằng lý do hoặc hành động thay thế.\n\n"
                        "3. Câu trả lời gián tiếp (Indirect Answers — hay xuất hiện ở nửa sau Part 2):\n"
                        "   • Các mẫu cực hay đúng: 'I haven't checked yet', 'Ask the manager', 'It depends on the budget'."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo loại bẫy Part 2 trong 2 giây",
                    "body": (
                        "• Mẹo 1 — Bẫy lặp từ: Nếu phương án lặp y nguyên một từ trong câu hỏi (nhưng đổi ngữ cảnh), "
                        "tỷ lệ rất cao đó là bẫy.\n"
                        "• Mẹo 2 — Bẫy đồng âm / đa nghĩa: Ví dụ câu hỏi có 'book a room' (đặt phòng), phương án bẫy nhắc 'reading a book'.\n"
                        "• Mẹo 3 — Khi phân vân giữa 2 câu, ưu tiên câu trả lời tự nhiên về mặt giao tiếp công sở (kể cả gián tiếp)."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part2-yesno-tags.json": {
            "lesson": {
                "slug": "s5-teaching-part2-yesno-tags",
                "title": "TOEIC Part 2 Teaching: Yes/No, Negative & Tag Questions",
                "description": (
                    "Cách xử lý câu hỏi Yes/No, câu hỏi phủ định (Didn't you...?) và câu hỏi đuôi "
                    "(..., isn't it?) trong TOEIC Listening Part 2."
                ),
                "toeicPart": 2,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Giải mã câu hỏi phủ định & câu hỏi đuôi ở Part 2",
                    "body": (
                        "1. Câu hỏi phủ định (Didn't you send the invoice? / Isn't the store open?):\n"
                        "   • Trả lời theo SỰ THẬT, bỏ qua chữ 'not' trong câu hỏi.\n"
                        "   • Đã gửi → 'Yes, I emailed it this morning.' | Chưa gửi → 'No, I'm finishing it now.'\n\n"
                        "2. Câu hỏi đuôi (The meeting starts at two, doesn't it?):\n"
                        "   • Mang ý xác nhận thông tin; đáp án đúng thường xác nhận ('Yes, in Room 4') hoặc đính chính ('Actually, it was moved to three')."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo tránh bẫy Yes/No ở Part 2",
                    "body": (
                        "• Mẹo 1 — Không loại đáp án chỉ vì không có chữ 'Yes/No': câu như 'I already checked' vẫn là đáp án đúng.\n"
                        "• Mẹo 2 — Nghe chữ 'Actually...' ở đầu câu trả lời: đây là tín hiệu đính chính cực hay đúng cho câu hỏi đuôi.\n"
                        "• Mẹo 3 — Chú ý đại từ (he/she/they): nếu câu hỏi hỏi về 'Ms. Park' mà đáp án trả lời 'He' → loại ngay."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part2-choices-requests.json": {
            "lesson": {
                "slug": "s5-teaching-part2-choices-requests",
                "title": "TOEIC Part 2 Teaching: Choice Questions, Requests & Offers",
                "description": (
                    "Chiến lược nghe câu hỏi lựa chọn (A or B), lời đề nghị (Would you like...) "
                    "và yêu cầu công việc (Could you...) trong TOEIC Part 2."
                ),
                "toeicPart": 2,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "3 mẫu phản hồi chuẩn cho câu hỏi A or B và lời yêu cầu",
                    "body": (
                        "1. Câu hỏi lựa chọn (Would you prefer tea or coffee? / Morning or afternoon?):\n"
                        "   • KHÔNG trả lời bằng Yes/No.\n"
                        "   • Đáp án đúng thuộc 3 nhóm: chọn 1 trong 2 ('Afternoon works better'), chọn cả 2/cái nào cũng được ('Either is fine'), hoặc nêu phương án thứ 3 ('Actually, water please').\n\n"
                        "2. Lời đề nghị & Yêu cầu (Could you review this? / Why don't we...?):\n"
                        "   • Đồng ý: 'Sure, I'd be happy to' / 'That sounds great'.\n"
                        "   • Từ chối lịch sự kèm lý do: 'I'm booked until four, sorry.'"
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo xử lý câu trần thuật (Statements) trong Part 2",
                    "body": (
                        "• Mẹo 1 — Khi không nghe thấy từ để hỏi (ví dụ: 'The printer is out of toner again.'), đó là câu trần thuật: chọn phản hồi tự nhiên tiếp nối ('I'll order a new cartridge').\n"
                        "• Mẹo 2 — Với câu 'Would you mind + V-ing?', trả lời đồng ý là 'Not at all' / 'Of course not' (không phiền).\n"
                        "• Mẹo 3 — Luôn nghe hết cả 3 phương án A-B-C trước khi chốt vì câu C hay chứa đáp án gián tiếp chuẩn nhất."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part3-conversations.json": {
            "lesson": {
                "slug": "s5-teaching-part3-conversations",
                "title": "TOEIC Part 3 Teaching: Short Conversations",
                "description": (
                    "Chiến lược đọc trước 3 câu hỏi, theo dõi vai trò 2 người nói và xử lý câu hỏi biểu đồ "
                    "cho TOEIC Listening Part 3."
                ),
                "toeicPart": 3,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Quy trình 3 bước làm chủ hội thoại Part 3",
                    "body": (
                        "Bước 1 — Đọc trước 3 câu hỏi trước khi băng chạy:\n"
                        "   • Xác định ngay câu hỏi hỏi ai (the man / the woman / both speakers) và hỏi thông tin gì.\n\n"
                        "Bước 2 — Nghe theo trình tự 3 phần của đoạn hội thoại:\n"
                        "   • Câu 1 thường nằm ở 2 lượt nói đầu (bối cảnh, địa điểm, mục đích).\n"
                        "   • Câu 2 nằm ở giữa (vấn đề phát sinh, yêu cầu chi tiết).\n"
                        "   • Câu 3 nằm ở 2 lượt cuối (hành động tiếp theo: 'What will the woman probably do next?').\n\n"
                        "Bước 3 — Với câu hỏi có bảng/biểu đồ (Graphic):\n"
                        "   • Nhìn tiêu đề cột trước; băng thường đọc 1 cột để bạn tự đối chiếu sang cột còn lại trong đáp án."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo nghe không bị trôi bài ở Part 3",
                    "body": (
                        "• Mẹo 1 — Nhận diện Paraphrase: Băng nói 'broken printer' → đáp án viết 'malfunctioning equipment'.\n"
                        "• Mẹo 2 — Chú ý từ chuyển hướng ('Actually', 'However', 'Wait a second'): thông tin đúng thường đứng SAU từ chuyển hướng.\n"
                        "• Mẹo 3 — Nếu lỡ 1 câu, chọn nhanh rồi chuyển mắt ngay sang 3 câu hỏi của đoạn tiếp theo để không mất chuỗi."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part3-three-speakers-graphics.json": {
            "lesson": {
                "slug": "s5-teaching-part3-three-speakers-graphics",
                "title": "TOEIC Part 3 Teaching: 3-Speaker & Graphic Conversations",
                "description": (
                    "Kỹ thuật xử lý hội thoại 3 người nói và câu hỏi kết hợp bảng biểu / sơ đồ "
                    "(Graphic) trong TOEIC Listening Part 3."
                ),
                "toeicPart": 3,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Cách đọc nhanh biểu đồ & theo dõi hội thoại 3 người",
                    "body": (
                        "1. Câu hỏi có hình/bảng (Look at the graphic...):\n"
                        "   • Trước khi băng phát, đọc tiêu đề bảng và tên các cột (ví dụ: Room / Floor / Fee).\n"
                        "   • Băng KHÔNG đọc trực tiếp chữ trong đáp án — băng sẽ đọc thông tin ở cột A (ví dụ '$40' hoặc 'next to the stairs') để bạn gióng sang cột B lấy đáp án.\n\n"
                        "2. Hội thoại 3 người nói (2 nam 1 nữ hoặc 2 nữ 1 nam):\n"
                        "   • Đừng cố phân biệt tên từng người nếu đề chỉ hỏi 'the speakers' hoặc 'the woman'.\n"
                        "   • Chú ý ai là người nêu vấn đề và ai là người nhận nhiệm vụ cuối cùng."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo ăn điểm tuyệt đối câu Graphic Part 3",
                    "body": (
                        "• Mẹo 1 — Đặt ngón tay lên 4 hàng/ô tương ứng với 4 đáp án A-B-C-D ngay khi nhìn bảng.\n"
                        "• Mẹo 2 — Loại bỏ các mục bị hủy/hết chỗ ('Room 2 is being painted', 'The 9 AM slot is full') ngay khi nghe thấy.\n"
                        "• Mẹo 3 — Đáp án đúng thường rơi vào mục được người nói chốt lại sau từ 'Let's go with...' hoặc 'How about...'."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part3-implied-meaning.json": {
            "lesson": {
                "slug": "s5-teaching-part3-implied-meaning",
                "title": "TOEIC Part 3 Teaching: Implied Meaning & Paraphrasing",
                "description": (
                    "Cách làm câu hỏi hàm ý ('What does the speaker mean when saying...?') "
                    "và kỹ năng bắt từ đồng nghĩa (paraphrase) cho mục tiêu TOEIC 650."
                ),
                "toeicPart": 3,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Giải mã câu hỏi hàm ý (Implied Meaning) trong Part 3",
                    "body": (
                        "1. Cấu trúc câu hỏi: 'Why does the woman say, \"I have a flight at five\"?'\n"
                        "   • Đáp án KHÔNG lặp nghĩa đen mà nêu MỤC ĐÍCH giao tiếp: từ chối lời mời, xin rời họp sớm, hoặc giải thích lý do gấp.\n\n"
                        "2. Cặp Paraphrase kinh điển trong Part 3:\n"
                        "   • 'out of stock / sold out' → unavailable\n"
                        "   • 'give someone a ride' → drive someone / offer transportation\n"
                        "   • 'tight budget / too expensive' → reduce costs / find a cheaper option"
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo không bị sập bẫy nghĩa đen ở câu trích dẫn",
                    "body": (
                        "• Mẹo 1 — Nghe câu NGAY TRƯỚC câu trích dẫn: câu trước đặt ra yêu cầu/đề nghị, còn câu trích dẫn là lời đồng ý hoặc từ chối.\n"
                        "• Mẹo 2 — Chú ý ngữ điệu (giọng ngập ngừng, nhấn mạnh 'actually', 'unfortunately') để nhận ra thái độ.\n"
                        "• Mẹo 3 — Học 20 động từ diễn đạt mục đích hay gặp trong đáp án: decline, confirm, express concern, request assistance, suggest an alternative."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part4-talks.json": {
            "lesson": {
                "slug": "s5-teaching-part4-talks",
                "title": "TOEIC Part 4 Teaching: Short Talks",
                "description": (
                    "Chiến lược nghe bài nói ngắn (thông báo, thư thoại, hướng dẫn tham quan, giới thiệu diễn giả) "
                    "và mẹo nhận diện cấu trúc bài nói trong TOEIC Listening Part 4."
                ),
                "toeicPart": 4,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Cấu trúc chuẩn của bài nói ngắn Part 4",
                    "body": (
                        "Hầu hết bài nói Part 4 (Voicemail, Announcement, Tour, Radio Ad) đi theo bố cục 3 phần rõ rệt:\n"
                        "1. Mở đầu (2 câu đầu): Giới thiệu người nói, đối tượng nghe, địa điểm hoặc lý do gọi.\n"
                        "2. Thân bài (giữa đoạn): Nêu thay đổi lịch trình, sự cố, chương trình ưu đãi hoặc chi tiết bảng biểu.\n"
                        "3. Kết bài (2 câu cuối): Kêu gọi hành động ('Please call back...', 'Visit our booth...', 'Sign up online').\n\n"
                        "• Luyện đọc câu hỏi kèm danh từ chính (event, speaker, listener, discount) trước khi băng phát."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo ăn điểm chắc ở TOEIC Part 4",
                    "body": (
                        "• Mẹo 1 — Với câu hỏi 'What does the speaker imply when saying ...?': Đừng dịch máy móc câu trích dẫn; "
                        "hãy nghe câu ngay trước và ngay sau để hiểu thái độ (từ chối lịch sự, nhắc nhở gấp, hài lòng).\n"
                        "• Mẹo 2 — Gạch nhanh 2–3 từ khóa mỗi câu hỏi trong lúc giọng đọc giới thiệu 'Questions 71 through 73'.\n"
                        "• Mẹo 3 — Chú ý các cụm chỉ hành động của người nghe ('You are asked to...', 'Don't forget to...') cho câu số 3."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part4-voicemails-announcements.json": {
            "lesson": {
                "slug": "s5-teaching-part4-voicemails-announcements",
                "title": "TOEIC Part 4 Teaching: Voicemails & Announcements",
                "description": (
                    "Chiến lược nghe thư thoại điện thoại (Voicemail) và thông báo công cộng "
                    "(sân bay, siêu thị, văn phòng) trong TOEIC Listening Part 4."
                ),
                "toeicPart": 4,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Bắt thông tin cốt lõi trong Voicemail & Announcement",
                    "body": (
                        "1. Thư thoại (Recorded Message / Voicemail):\n"
                        "   • Câu đầu: 'Hi, this is [Tên] from [Công ty] calling about [Lý do].' → trả lời ngay câu hỏi 1.\n"
                        "   • Giữa đoạn: Báo sự cố, giao hàng trễ, đổi lịch hẹn hoặc thiếu giấy tờ.\n"
                        "   • Câu cuối: 'Please call me back at...' / 'Visit our website to confirm...' → trả lời câu hỏi 3.\n\n"
                        "2. Thông báo (Announcement):\n"
                        "   • Chú ý đối tượng nghe ('Attention passengers', 'Welcome shoppers', 'All staff members') để xác định địa điểm."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo bắt từ khóa thay đổi lịch trình ở Part 4",
                    "body": (
                        "• Mẹo 1 — Nghe các từ báo thay đổi: 'rescheduled', 'relocated', 'delayed', 'temporarily closed'.\n"
                        "• Mẹo 2 — Với thông báo siêu thị/sự kiện, câu cuối hay nhắc ưu đãi miễn phí ('free sample', '20% off today only').\n"
                        "• Mẹo 3 — Đọc lướt 4 đáp án ngắn (tên phòng ban, nghề nghiệp, ngày tháng) trước khi băng bắt đầu."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        "teaching-part4-tours-broadcasts.json": {
            "lesson": {
                "slug": "s5-teaching-part4-tours-broadcasts",
                "title": "TOEIC Part 4 Teaching: Tours, Broadcasts & Graphic Talks",
                "description": (
                    "Chiến lược nghe hướng dẫn tham quan (Tour), bản tin radio / quảng cáo "
                    "và bài nói kết hợp bảng biểu trong TOEIC Listening Part 4."
                ),
                "toeicPart": 4,
                "skill": "listening",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Xử lý Tour Guide, Quảng cáo Radio & Bài nói có Graphic",
                    "body": (
                        "1. Hướng dẫn tham quan (Museum / Factory Tour):\n"
                        "   • Mở đầu: Chào mừng + giới thiệu quy định an toàn (no photography, wear helmets).\n"
                        "   • Kết thúc: Thông báo điểm dừng tiếp theo (gift shop, cafeteria, main gallery).\n\n"
                        "2. Bản tin / Quảng cáo Radio:\n"
                        "   • Nêu tên sản phẩm/dịch vụ, ưu điểm nổi bật (eco-friendly, durable, affordable) và chương trình khuyến mãi.\n\n"
                        "3. Bài nói có bảng/bản đồ:\n"
                        "   • Tương tự Part 3: người nói đọc đặc điểm (giờ/vị trí/giá), bạn đối chiếu bảng để chọn tên mục đúng."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo giữ nhịp nghe mượt suốt 30 câu Part 4",
                    "body": (
                        "• Mẹo 1 — Tranh thủ 8 giây đọc hướng dẫn đầu Part 4 để đọc trước 3 câu hỏi đầu tiên.\n"
                        "• Mẹo 2 — Không dừng lại suy nghĩ quá 3 giây cho 1 câu đã trôi qua; giữ nhịp đọc trước cho đoạn kế tiếp.\n"
                        "• Mẹo 3 — Với bài giới thiệu diễn giả (Introduction), câu 1 hỏi nghề nghiệp/thành tích, câu 3 hỏi diễn giả sắp nói chủ đề gì."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        },
        # --- Reading Part 5 (3 Mixed Grammar Sets) ---
        "grammar-part5-tenses-connectors.json": {
            "lesson": {
                "slug": "s5-grammar-part5-tenses-connectors",
                "title": "TOEIC Part 5 Grammar: Verb Tenses & Connectors",
                "description": (
                    "Ngữ pháp trọng tâm TOEIC 650 (Part 5): liên từ vs. giới từ, hòa hợp chủ-vị, "
                    "thì động từ và câu bị động, kèm bài giảng ngắn, mẹo giải nhanh và 5 câu thực hành."
                ),
                "toeicPart": 5,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "grammar",
                    "title": "4 điểm ngữ pháp hay gặp nhất ở TOEIC Part 5",
                    "body": (
                        "1. Liên từ vs. Giới từ chỉ sự nhượng bộ:\n"
                        "   • Although / Even though + Mệnh đề (S + V)\n"
                        "   • Despite / In spite of + Cụm danh từ / V-ing\n\n"
                        "2. Hòa hợp chủ ngữ – động từ (Subject-Verb Agreement):\n"
                        "   • Bỏ qua cụm giới từ (of / in / with / for ...) để xác định chủ ngữ chính.\n"
                        "   • Ví dụ: 'The list [of approved vendors] IS available online.'\n\n"
                        "3. Mệnh đề thời gian tương lai (Before / Once / As soon as):\n"
                        "   • Mệnh đề phụ chỉ thời gian dùng Hiện tại đơn; mệnh đề chính dùng Tương lai (will + V).\n\n"
                        "4. Câu bị động (Passive Voice):\n"
                        "   • Khi chủ ngữ là vật chịu tác động và không có tân ngữ theo sau động từ, dùng be + V3/ed."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo giải nhanh TOEIC Part 5 Ngữ pháp",
                    "body": (
                        "• Mẹo 1 — Gạch bỏ cụm giới từ trong đầu: Khi thấy chủ ngữ dài có 'of/for/in', "
                        "hãy che phần từ giới từ đến trước động từ để chọn đúng động từ số ít/số nhiều.\n"
                        "• Mẹo 2 — Đếm động từ chia thì: Nếu vế sau chỗ trống KHÔNG có động từ chính chia thì, "
                        "chọn giới từ (Despite, During, Because of) thay vì liên từ (Although, While, Because).\n"
                        "• Mẹo 3 — Kiểm tra dấu hiệu 'by + tác nhân' hoặc chủ ngữ chỉ vật để nhận ra câu bị động ngay lập tức."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "____ the unexpected delay in customs clearance, the shipment arrived ahead of the client's deadline.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Although"},
                        {"label": "B", "text": "Despite"},
                        {"label": "C", "text": "Because"},
                        {"label": "D", "text": "Unless"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Theo sau chỗ trống là cụm danh từ 'the unexpected delay in customs clearance' (không có động từ chia thì), "
                        "và hai vế mang nghĩa tương phản (chậm trễ nhưng vẫn đến sớm hơn hạn). "
                        "Do đó chọn giới từ 'Despite'. A, C, D đều là liên từ cần theo sau bởi mệnh đề S + V."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "The updated catalog of kitchen appliances ____ now available on the company's wholesale portal.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "is"},
                        {"label": "B", "text": "are"},
                        {"label": "C", "text": "were"},
                        {"label": "D", "text": "have been"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Chủ ngữ chính là 'The updated catalog' (số ít); 'of kitchen appliances' chỉ là cụm giới từ bổ nghĩa. "
                        "Trạng từ 'now' chỉ hiện tại nên dùng động từ số ít ở hiện tại đơn: 'is'."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "Once the finance director ____ the quarterly budget, department heads will receive their spending limits.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "will approve"},
                        {"label": "B", "text": "approved"},
                        {"label": "C", "text": "approving"},
                        {"label": "D", "text": "approves"},
                    ],
                    "correctOptionLabel": "D",
                    "explanation": (
                        "Trong mệnh đề thời gian bắt đầu bằng 'Once' đi với mệnh đề chính chia tương lai ('will receive'), "
                        "động từ trong mệnh đề phụ chia ở thì Hiện tại đơn. Chủ ngữ 'the finance director' số ít nên chọn 'approves'."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "All laboratory instruments must be ____ by a certified technician every six months.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "inspect"},
                        {"label": "B", "text": "inspecting"},
                        {"label": "C", "text": "inspected"},
                        {"label": "D", "text": "inspection"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Chủ ngữ 'All laboratory instruments' chịu tác động và có cụm 'by a certified technician', "
                        "nên cần cấu trúc bị động với động từ khuyết thiếu: 'must be + V3/ed' → 'inspected'."
                    ),
                },
                {
                    "position": 5,
                    "type": "single_choice",
                    "prompt": "Ms. Tran has worked closely with regional suppliers ____ she joined the procurement team in 2022.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "since"},
                        {"label": "B", "text": "during"},
                        {"label": "C", "text": "until"},
                        {"label": "D", "text": "between"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Mệnh đề chính dùng thì Hiện tại hoàn thành ('has worked') kết hợp mệnh đề quá khứ đơn "
                        "('she joined ... in 2022'), dấu hiệu chuẩn của liên từ 'since' (kể từ khi). "
                        "B và D là giới từ; C không khớp thì hiện tại hoàn thành trong ngữ cảnh này."
                    ),
                },
            ],
        },
        "grammar-part5-word-forms-prepositions.json": {
            "lesson": {
                "slug": "s5-grammar-part5-word-forms-prepositions",
                "title": "TOEIC Part 5 Grammar: Word Forms & Prepositions",
                "description": (
                    "Ngữ pháp từ loại (danh/động/tính/trạng từ), đại từ quan hệ và giới từ phổ biến "
                    "trong TOEIC Part 5, kèm mẹo nhận diện hậu tố nhanh."
                ),
                "toeicPart": 5,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "grammar",
                    "title": "Quy tắc vị trí từ loại (Word Forms) & Giới từ thiết yếu",
                    "body": (
                        "1. Vị trí Trạng từ (Adverb -ly):\n"
                        "   • Bổ nghĩa cho động từ (review carefully), tính từ (highly effective) hoặc cả câu.\n\n"
                        "2. Vị trí Danh từ (Noun):\n"
                        "   • Đứng sau mạo từ (a/an/the), tính từ sở hữu (our/their) hoặc giới từ (for/of/in).\n\n"
                        "3. Đại từ quan hệ (who / which / whose):\n"
                        "   • 'whose + danh từ' chỉ sự sở hữu (dùng được cho cả người và vật/công ty).\n\n"
                        "4. Giới từ công sở hay gặp:\n"
                        "   • prior to (trước khi), in charge of (phụ trách), eligible for (đủ điều kiện cho)."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo xử lý câu từ loại Part 5 dưới 10 giây",
                    "body": (
                        "• Mẹo 1 — Khi thấy 4 đáp án cùng gốc từ (ví dụ: careful / carefully / care / carefulness), "
                        "không cần dịch cả câu — chỉ cần xem cấu trúc quanh chỗ trống.\n"
                        "• Mẹo 2 — Giữa 'be' và 'V3/ed' hoặc trước tính từ gần như luôn là trạng từ (-ly).\n"
                        "• Mẹo 3 — Sau chỗ trống có một danh từ không mạo từ (ví dụ '____ proposals were selected'), "
                        "kiểm tra ngay 'whose'."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "The legal team reviewed the partnership agreement ____ before recommending it for signature.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "thorough"},
                        {"label": "B", "text": "thoroughness"},
                        {"label": "C", "text": "thoroughly"},
                        {"label": "D", "text": "most thorough"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Câu đã đầy đủ chủ ngữ ('The legal team'), động từ ('reviewed') và tân ngữ ('the partnership agreement'). "
                        "Cần trạng từ 'thoroughly' (một cách kỹ lưỡng) để bổ nghĩa cho động từ 'reviewed'."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "All guest speakers must register at the main desk ____ to entering the conference hall.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "prior"},
                        {"label": "B", "text": "before"},
                        {"label": "C", "text": "earlier"},
                        {"label": "D", "text": "ahead"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Cụm giới từ cố định 'prior to + V-ing/N' nghĩa là trước khi. "
                        "'before' không đi với 'to'; 'ahead' đi với 'of'."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "The startup ____ software won the innovation award has expanded into three Southeast Asian markets.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "who"},
                        {"label": "B", "text": "which"},
                        {"label": "C", "text": "whom"},
                        {"label": "D", "text": "whose"},
                    ],
                    "correctOptionLabel": "D",
                    "explanation": (
                        "Sau chỗ trống là danh từ 'software' thuộc sở hữu của 'The startup' → dùng đại từ quan hệ sở hữu 'whose'."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "Regular maintenance ensures the reliable ____ of our delivery fleet throughout the rainy season.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "operate"},
                        {"label": "B", "text": "operation"},
                        {"label": "C", "text": "operational"},
                        {"label": "D", "text": "operatively"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Sau cụm 'the + tính từ (reliable)' và trước giới từ 'of' cần một danh từ → 'operation' (sự vận hành)."
                    ),
                },
                {
                    "position": 5,
                    "type": "single_choice",
                    "prompt": "Full-time employees who complete one year of service are eligible ____ annual tuition assistance.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "with"},
                        {"label": "B", "text": "at"},
                        {"label": "C", "text": "for"},
                        {"label": "D", "text": "on"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Cấu trúc cố định 'be eligible for + danh từ' nghĩa là đủ điều kiện nhận quyền lợi nào đó."
                    ),
                },
            ],
        },
        "grammar-part5-conditionals-participles.json": {
            "lesson": {
                "slug": "s5-grammar-part5-conditionals-participles",
                "title": "TOEIC Part 5 Grammar: Conditionals, Participles & Comparisons",
                "description": (
                    "Ngữ pháp nâng điểm TOEIC 650+ (Part 5): câu điều kiện (kể cả đảo ngữ 'Should'), "
                    "phân từ V-ing/V3-ed bổ nghĩa danh từ và so sánh, kèm 5 câu thực hành có lời giải."
                ),
                "toeicPart": 5,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "grammar",
                    "title": "3 cấu trúc ngữ pháp giúp bứt tốc lên 650+ ở Part 5",
                    "body": (
                        "1. Đảo ngữ câu điều kiện loại 1 (Should + S + V nguyên mẫu):\n"
                        "   • 'Should you have any questions, please contact support.' (= If you have any questions...)\n\n"
                        "2. Phân từ làm tính từ (V-ing chủ động vs. V3/ed bị động):\n"
                        "   • 'the attached file' (tệp được đính kèm — bị động) vs. 'a growing market' (thị trường đang tăng trưởng — chủ động).\n\n"
                        "3. So sánh hơn & So sánh nhất:\n"
                        "   • 'much / far / significantly + so sánh hơn + than' (nhấn mạnh mức độ).\n"
                        "   • 'one of the + so sánh nhất + danh từ số nhiều'."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo nhận diện nhanh Đảo ngữ & Phân từ Part 5",
                    "body": (
                        "• Mẹo 1 — Chỗ trống đứng ĐẦU CÂU, theo sau là 'S + V nguyên mẫu' (ví dụ '____ you need assistance, call...'): chọn ngay 'Should'.\n"
                        "• Mẹo 2 — Thấy 'than' phía sau → chọn so sánh hơn; thấy 'the' + 'of all / in the region' → chọn so sánh nhất.\n"
                        "• Mẹo 3 — Với phân từ đứng trước danh từ chỉ vật (documents, equipment, schedule), kiểm tra nghĩa bị động (V3/ed) trước."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "____ you experience any trouble logging into the payroll portal, please email the IT help desk.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Should"},
                        {"label": "B", "text": "Unless"},
                        {"label": "C", "text": "Despite"},
                        {"label": "D", "text": "Whether"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Cấu trúc đảo ngữ câu điều kiện loại 1: 'Should + S + V nguyên mẫu' tương đương 'If + S + V'. "
                        "'Should you experience...' nghĩa là 'Nếu bạn gặp bất kỳ sự cố nào...'."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "Please review the ____ contract carefully before tomorrow's meeting with the vendor.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "revise"},
                        {"label": "B", "text": "revising"},
                        {"label": "C", "text": "revised"},
                        {"label": "D", "text": "revision"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Hợp đồng ('contract') là vật 'được chỉnh sửa' (nghĩa bị động), nên dùng quá khứ phân từ 'revised' làm tính từ bổ nghĩa."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "The new electric delivery vans are significantly ____ to maintain than our older diesel trucks.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "economical"},
                        {"label": "B", "text": "more economical"},
                        {"label": "C", "text": "most economical"},
                        {"label": "D", "text": "economically"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Có từ nhấn mạnh 'significantly' và từ so sánh 'than' → cần tính từ ở dạng so sánh hơn: 'more economical'."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "If the warehouse ____ the shipment before noon, the regional stores will receive it by Friday.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "dispatched"},
                        {"label": "B", "text": "will dispatch"},
                        {"label": "C", "text": "dispatching"},
                        {"label": "D", "text": "dispatches"},
                    ],
                    "correctOptionLabel": "D",
                    "explanation": (
                        "Câu điều kiện loại 1 có mệnh đề chính dùng 'will receive', nên mệnh đề 'If' chia thì Hiện tại đơn. "
                        "Chủ ngữ 'the warehouse' số ít → 'dispatches'."
                    ),
                },
                {
                    "position": 5,
                    "type": "single_choice",
                    "prompt": "Hanoi Tech Park is one of the ____ logistics hubs in northern Vietnam.",
                    "passage": None,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "busy"},
                        {"label": "B", "text": "busier"},
                        {"label": "C", "text": "busiest"},
                        {"label": "D", "text": "busily"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Cấu trúc cố định 'one of the + so sánh nhất + danh từ số nhiều' → 'busiest'."
                    ),
                },
            ],
        },
        # --- Reading Part 6 (3 Mixed Vocabulary & Text Completion Sets) ---
        "vocab-part6-office-communication.json": {
            "lesson": {
                "slug": "s5-vocab-part6-office-communication",
                "title": "TOEIC Part 6 Vocabulary: Office Communication",
                "description": (
                    "Từ vựng và cụm từ giao tiếp văn phòng trong ngữ cảnh đoạn email TOEIC Part 6 "
                    "(Text Completion), kèm bài giảng collocation, mẹo đọc ngữ cảnh và 5 câu luyện tập."
                ),
                "toeicPart": 6,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "vocabulary",
                    "title": "Từ vựng & Collocation văn phòng cốt lõi (Part 6)",
                    "body": (
                        "1. distribute (v) — phân phát, gửi tới nhiều người\n"
                        "   • Collocation: distribute the schedule / agenda / handouts\n\n"
                        "2. reimburse (v) — hoàn trả chi phí (cho nhân viên/khách hàng)\n"
                        "   • Cấu trúc: reimburse someone for + khoản chi phí\n\n"
                        "3. mandatory (adj) — bắt buộc (đồng nghĩa: required, compulsory)\n"
                        "   • Collocation: mandatory training / briefing / safety inspection\n\n"
                        "4. adjacent (adj) — kế bên, liền kề (luôn đi với giới từ 'to')\n"
                        "   • Ví dụ: The training room is adjacent to the bus terminal.\n\n"
                        "5. confirm (v) — xác nhận (lịch hẹn, đặt chỗ, số lượng)\n"
                        "   • Collocation: confirm attendance / a reservation / your seat"
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo làm nhanh TOEIC Part 6 (Điền từ vào đoạn văn)",
                    "body": (
                        "• Mẹo 1 — Đọc câu chứa chỗ trống VÀ câu liền trước: Part 6 kiểm tra từ vựng trong mạch văn bản "
                        "(ví dụ câu trước nhắc 'original receipts' → chỗ trống sau chắc chắn liên quan đến 'reimbursed').\n"
                        "• Mẹo 2 — Chốt từ loại và giới từ đi kèm ('will + V', 'be + V3/ed + for', 'adjacent + to').\n"
                        "• Mẹo 3 — Giữ tốc độ khoảng 30 giây/câu để dành thời gian cho Part 7."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [1] in the email.",
                    "passage": PART6_OFFICE_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "distribute"},
                        {"label": "B", "text": "distribution"},
                        {"label": "C", "text": "distributive"},
                        {"label": "D", "text": "distributor"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Tại chỗ trống [1], sau 'will' cần động từ nguyên mẫu. 'distribute' (v) nghĩa là phân phát "
                        "lịch trực cho các giám sát viên. B, D là danh từ; C là tính từ."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [2] in the email.",
                    "passage": PART6_OFFICE_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "appointed"},
                        {"label": "B", "text": "manufactured"},
                        {"label": "C", "text": "reimbursed"},
                        {"label": "D", "text": "postponed"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Tại [2], cấu trúc 'be reimbursed for + chi phí' khớp với ngữ cảnh nộp hóa đơn gốc ('original receipts') "
                        "để nhận lại công tác phí."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [3] in the email.",
                    "passage": PART6_OFFICE_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "hesitant"},
                        {"label": "B", "text": "mandatory"},
                        {"label": "C", "text": "fragile"},
                        {"label": "D", "text": "vacant"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Tại [3], 'Attendance ... is mandatory for all full-time staff' nghĩa là bắt buộc tham dự buổi phổ biến an ninh mạng."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [4] in the email.",
                    "passage": PART6_OFFICE_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "frequent"},
                        {"label": "B", "text": "eager"},
                        {"label": "C", "text": "eligible"},
                        {"label": "D", "text": "adjacent"},
                    ],
                    "correctOptionLabel": "D",
                    "explanation": (
                        "Tại [4], cụm cố định 'adjacent to' nghĩa là nằm kế bên bến xe buýt trung tâm."
                    ),
                },
            ],
        },
        "vocab-part6-customer-service.json": {
            "lesson": {
                "slug": "s5-vocab-part6-customer-service",
                "title": "TOEIC Part 6 Vocabulary: Customer Service & Orders",
                "description": (
                    "Từ vựng chủ đề bảo hành, đơn hàng và chăm sóc khách hàng trong TOEIC Part 6, "
                    "kèm bài giảng cụm từ chuyên dụng, mẹo nhận diện ngữ cảnh và 5 câu điền từ."
                ),
                "toeicPart": 6,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "vocabulary",
                    "title": "Từ vựng chủ đề Bảo hành & Chăm sóc khách hàng",
                    "body": (
                        "1. warranty (n) — giấy/chế độ bảo hành\n"
                        "   • Collocation: covered by a two-year warranty / under warranty\n\n"
                        "2. within (prep) — trong vòng (khoảng thời gian giới hạn)\n"
                        "   • Ví dụ: contact support within seven days of delivery\n\n"
                        "3. arrange (v) — sắp xếp, bố trí (lịch hẹn, nhận hàng)\n"
                        "   • Collocation: arrange a pickup / delivery / refund\n\n"
                        "4. original (adj) — bản gốc, ban đầu (original invoice / receipt)\n\n"
                        "5. patience (n) — sự kiên nhẫn (We appreciate your patience)"
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo chọn từ vựng thương mại chính xác ở Part 6",
                    "body": (
                        "• Mẹo 1 — Phân biệt 'warranty' (bảo hành sản phẩm) với 'receipt' (biên lai) và 'invoice' (hóa đơn).\n"
                        "• Mẹo 2 — Với cụm '____ + số ngày + of delivery', đáp án chuẩn TOEIC luôn là 'within'.\n"
                        "• Mẹo 3 — Câu kết thư khách hàng hay dùng các cụm cố định: 'appreciate your patience / cooperation / understanding'."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [1] in the customer notice.",
                    "passage": PART6_CUSTOMER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "warranty"},
                        {"label": "B", "text": "inventory"},
                        {"label": "C", "text": "itinerary"},
                        {"label": "D", "text": "directory"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Tại [1], cụm 'covered by a two-year warranty against manufacturing defects' nghĩa là được bảo hành 2 năm đối với lỗi sản xuất."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [2] in the customer notice.",
                    "passage": PART6_CUSTOMER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "among"},
                        {"label": "B", "text": "between"},
                        {"label": "C", "text": "within"},
                        {"label": "D", "text": "beside"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Tại [2], 'within seven days of delivery' chỉ khung thời gian cho phép (trong vòng 7 ngày kể từ khi giao hàng)."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [3] in the customer notice.",
                    "passage": PART6_CUSTOMER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "hesitate"},
                        {"label": "B", "text": "arrange"},
                        {"label": "C", "text": "depart"},
                        {"label": "D", "text": "resign"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Tại [3], 'arrange a free pickup' nghĩa là sắp xếp việc đến nhận lại hàng miễn phí."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [4] in the customer notice.",
                    "passage": PART6_CUSTOMER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "origin"},
                        {"label": "B", "text": "originally"},
                        {"label": "C", "text": "originate"},
                        {"label": "D", "text": "original"},
                    ],
                    "correctOptionLabel": "D",
                    "explanation": (
                        "Tại [4], đứng giữa mạo từ 'the' và cụm danh từ 'order invoice' cần tính từ → 'original' (hóa đơn đặt hàng gốc)."
                    ),
                },
            ],
        },
        "vocab-part6-sentence-insertion.json": {
            "lesson": {
                "slug": "s5-vocab-part6-sentence-insertion",
                "title": "TOEIC Part 6 Strategy: Sentence Insertion & Cohesion",
                "description": (
                    "Kỹ thuật xử lý câu điền cả câu (Sentence Insertion) và từ vựng liên kết đoạn "
                    "trong TOEIC Part 6, kèm bài giảng mạch liên kết và 4 câu thực hành."
                ),
                "toeicPart": 6,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Cách giải câu điền cả câu (Sentence Insertion) ở Part 6",
                    "body": (
                        "Mỗi đoạn Part 6 luôn có 1 câu yêu cầu chọn nguyên 1 câu hoàn chỉnh điền vào chỗ trống:\n"
                        "1. Bắt đại từ nối (this, these, those, they, such): ví dụ câu sau ghi 'Once those forms are submitted...' "
                        "→ câu cần điền phải nói về 'forms' hoặc hướng dẫn nộp mẫu.\n"
                        "2. Bắt mốc thời gian & trình tự hành động: kiểm tra xem câu trước và câu sau đang ở bước nào của quy trình.\n"
                        "3. Tránh chọn câu đổi chủ đề đột ngột (không liên quan đến câu liền trước và liền sau)."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo chốt nhanh câu liên kết đoạn Part 6",
                    "body": (
                        "• Mẹo 1 — Đọc 1 câu TRƯỚC và 1 câu SAU chỗ trống như một 'chiếc cầu': đáp án đúng phải khớp cả hai đầu.\n"
                        "• Mẹo 2 — Nếu chỗ trống nằm ở câu kết thư/thông báo, ưu tiên câu cung cấp kênh liên hệ hỗ trợ hoặc bước tiếp theo.\n"
                        "• Mẹo 3 — Loại ngay đáp án nhắc tới sự kiện ở thì quá khứ khi toàn bộ thông báo đang nói về kế hoạch sắp tới."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "Choose the best sentence to complete blank [1] in the memo.",
                    "passage": PART6_LETTER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Late submissions cannot be accepted without prior HR approval."},
                        {"label": "B", "text": "The company cafeteria will reopen next Monday morning."},
                        {"label": "C", "text": "Last year's holiday bonus was distributed in January."},
                        {"label": "D", "text": "New parking permits are available at the front gate."},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Câu trước nêu hạn nộp biểu mẫu tự đánh giá ('must be uploaded ... by December 5'), nên câu A về quy định nộp trễ "
                        "nối mạch trực tiếp và hợp lý nhất. B, C, D lệch hoàn toàn chủ đề đánh giá nhân sự."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [2] in the memo.",
                    "passage": PART6_LETTER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "achieve"},
                        {"label": "B", "text": "achievements"},
                        {"label": "C", "text": "achievable"},
                        {"label": "D", "text": "achieving"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Sau tính từ 'specific' và danh từ bổ nghĩa 'project' cần danh từ số nhiều 'achievements' (thành tích dự án)."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "Choose the best word to complete blank [3] in the memo.",
                    "passage": PART6_LETTER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "attend"},
                        {"label": "B", "text": "attendance"},
                        {"label": "C", "text": "attendant"},
                        {"label": "D", "text": "attended"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Sau động từ khuyết thiếu 'may' cần động từ nguyên mẫu: 'may attend an optional workshop' (có thể tham dự buổi hướng dẫn)."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "Choose the best sentence to complete blank [4] in the memo.",
                    "passage": PART6_LETTER_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "The workshop was canceled due to low enrollment last month."},
                        {"label": "B", "text": "All delivery trucks must park behind the loading dock."},
                        {"label": "C", "text": "Registration links for the session have been emailed to each manager."},
                        {"label": "D", "text": "Employees should bring their own lunch to the cafeteria."},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Câu trước nhắc tới 'an optional workshop on Wednesday morning'; câu C nối trực tiếp bằng cụm 'for the session' "
                        "cung cấp thông tin link đăng ký cho các quản lý."
                    ),
                },
            ],
        },
        # --- Reading Part 7 (3 Mixed Reading Comprehension Sets) ---
        "reading-part7-workplace-notices.json": {
            "lesson": {
                "slug": "s5-reading-part7-workplace-notices",
                "title": "TOEIC Part 7 Reading: Workplace Notices & Memos",
                "description": (
                    "Kỹ năng đọc hiểu thông báo nội bộ (TOEIC Part 7) cho mục tiêu 650: "
                    "chiến lược skimming/scanning, mẹo nhận diện paraphrase và 5 câu đọc hiểu kèm lời giải chi tiết."
                ),
                "toeicPart": 7,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Chiến lược 3 bước đọc Memo / Thông báo Part 7",
                    "body": (
                        "Bước 1 — Quét phần đầu (Header) trong 5 giây:\n"
                        "   • Đọc nhanh To / From / Date / Subject để biết ngay mục đích chính và đối tượng nhận thông báo.\n\n"
                        "Bước 2 — Đọc câu hỏi trước khi đọc chi tiết:\n"
                        "   • Khoanh vùng từ khóa (tên phòng, ngày giờ, điều kiện, chi phí) để tìm đúng đoạn chứa thông tin.\n\n"
                        "Bước 3 — Đối chiếu ý đồng nghĩa (Paraphrase):\n"
                        "   • Đáp án đúng trong TOEIC Part 7 thường diễn đạt lại ý trong bài bằng từ khác:\n"
                        "     ví dụ 'at no cost' = 'free of charge'; 'five business days' = 'one workweek'."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo tránh bẫy TOEIC Part 7",
                    "body": (
                        "• Mẹo 1 — Cảnh giác đáp án lặp y nguyên từ trong bài: Nhiều phương án sai ghép đúng "
                        "từ khóa (ví dụ 'Floor 2') nhưng sai ngữ cảnh (Floor 2 đang đóng cửa, không phải nơi nhận hàng tạm).\n"
                        "• Mẹo 2 — Chú ý câu điều kiện & ngoại lệ ở cuối đoạn: Các câu 'Staff who miss this deadline...' "
                        "rất hay được hỏi thành câu chi tiết hoặc câu suy luận.\n"
                        "• Mẹo 3 — Thứ tự câu hỏi thường đi theo thứ tự đoạn văn từ trên xuống dưới."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "What is the main purpose of the memo?",
                    "passage": PART7_MEMO_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "To announce a permanent closure of the warehouse wing"},
                        {"label": "B", "text": "To inform staff about temporary mailroom changes and badge renewals"},
                        {"label": "C", "text": "To introduce a new courier company for outgoing packages"},
                        {"label": "D", "text": "To invite employees to a training session in Conference Room B"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Dòng Subject nêu rõ: 'Temporary Relocation of Mailroom and Badge Renewal'. "
                        "Đoạn 1 thông báo dời tạm phòng thư tín và đoạn 2 hướng dẫn gia hạn thẻ nhân viên."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "Where should employees pick up incoming deliveries during the renovation?",
                    "passage": PART7_MEMO_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "In the main mailroom on Floor 2"},
                        {"label": "B", "text": "At the Reception Desk"},
                        {"label": "C", "text": "In Conference Room B on Floor 1"},
                        {"label": "D", "text": "At the warehouse wing entrance"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Đoạn 1 ghi rõ: 'During this renovation, all incoming deliveries and outgoing courier packages "
                        "will be handled at Conference Room B on Floor 1'. Floor 2 là nơi đang đóng cửa sửa chữa."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "Why is the main mailroom closing on October 20?",
                    "passage": PART7_MEMO_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "To relocate the Reception Desk to Floor 2"},
                        {"label": "B", "text": "To install upgraded parcel-sorting shelves"},
                        {"label": "C", "text": "To conduct a security audit of employee badges"},
                        {"label": "D", "text": "To prepare for a quarterly operations meeting"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Câu đầu tiên của đoạn 1 nêu trực tiếp lý do: 'the main mailroom on Floor 2 will close "
                        "for five business days to install upgraded parcel-sorting shelves'."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "What is indicated about the replacement security badges?",
                    "passage": PART7_MEMO_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "They are provided free of charge."},
                        {"label": "B", "text": "They are activated immediately after the photo is taken."},
                        {"label": "C", "text": "They are only required for new hires."},
                        {"label": "D", "text": "They must be picked up in Conference Room B."},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Đoạn 2 viết: 'replacement cards will be issued at no cost' — 'at no cost' đồng nghĩa với "
                        "'free of charge' (miễn phí). B sai vì thẻ được kích hoạt vào sáng hôm sau ('the following morning')."
                    ),
                },
                {
                    "position": 5,
                    "type": "single_choice",
                    "prompt": "What must employees do if they miss the October 23 badge renewal deadline?",
                    "passage": PART7_MEMO_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Pay a replacement fee at the Reception Desk"},
                        {"label": "B", "text": "Work remotely until November 1"},
                        {"label": "C", "text": "Obtain written approval from their department supervisor"},
                        {"label": "D", "text": "Submit a request to Facilities Coordinator Linh Nguyen"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Câu cuối đoạn 2 nêu rõ: 'Staff who miss this deadline will need written approval from "
                        "their department supervisor before entering the warehouse wing.'"
                    ),
                },
            ],
        },
        "reading-part7-multi-passage-inference.json": {
            "lesson": {
                "slug": "s5-reading-part7-multi-passage-inference",
                "title": "TOEIC Part 7 Reading: Multi-Passage Cross-Referencing & Inference",
                "description": (
                    "Kỹ thuật đối chiếu thông tin giữa 2 email/đoạn văn (Double Passage), "
                    "tính tổng chi phí và trả lời câu hỏi suy luận trong TOEIC Part 7."
                ),
                "toeicPart": 7,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Chiến lược đối chiếu 2 đoạn văn (Cross-Reference) ở Part 7",
                    "body": (
                        "Trong bài đọc 2–3 đoạn (Double/Triple Passage), luôn có 1–2 câu buộc bạn ghép dữ kiện từ CẢ HAI đoạn:\n"
                        "1. Đọc đoạn 1 để nắm bảng giá, điều kiện, lịch gốc (ví dụ: Standard $185 + Rush fee $45).\n"
                        "2. Đọc đoạn 2 để tìm yêu cầu thay đổi/nâng cấp của khách hàng (ví dụ: nâng cấp sang Rush delivery).\n"
                        "3. Ghép 2 dữ kiện → tổng chi phí mới = $185 + $45 = $230."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo tránh bẫy tính toán & mốc thời gian ở Double Passage",
                    "body": (
                        "• Mẹo 1 — Khi câu hỏi có 'How much will ... pay in total?', kiểm tra xem đoạn 2 có thêm phí phụ thu hoặc mã giảm giá không.\n"
                        "• Mẹo 2 — Với câu hỏi 'What is NOT mentioned / NOT changed?', đối chiếu từng phương án A-B-C-D bằng kỹ thuật loại trừ.\n"
                        "• Mẹo 3 — Kiểm tra ngày/giờ gửi ở đầu Email 2 để xác định người gửi có kịp hạn chót nêu ở Email 1 hay không."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "What did Ms. Vo order from Apex Printing Services?",
                    "passage": PART7_CROSSREF_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Coffee mugs with a new logo"},
                        {"label": "B", "text": "2,500 glossy promotional flyers"},
                        {"label": "C", "text": "Event banners for a trade show"},
                        {"label": "D", "text": "Printed menus for a grand opening"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Email 1 nêu trực tiếp: 'Your order of 2,500 glossy flyers (Standard 5-Day Turnaround, $185)'."
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "What correction does Ms. Vo request in Email 2?",
                    "passage": PART7_CROSSREF_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Changing the company logo on page 1"},
                        {"label": "B", "text": "Increasing the order quantity to 3,000 flyers"},
                        {"label": "C", "text": "Updating the discount percentage on page 2 from 15% to 20%"},
                        {"label": "D", "text": "Switching from glossy paper to matte paper"},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Email 2 viết: 'except the grand-opening discount on page 2 should read 20% instead of 15%'."
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "How much will Sunridge Coffee most likely pay in total after upgrading delivery?",
                    "passage": PART7_CROSSREF_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "$140"},
                        {"label": "B", "text": "$185"},
                        {"label": "C", "text": "$215"},
                        {"label": "D", "text": "$230"},
                    ],
                    "correctOptionLabel": "D",
                    "explanation": (
                        "Ghép 2 email: Email 1 ghi giá gốc $185 và phí giao nhanh (Rush) thêm $45; Email 2 chọn nâng cấp giao nhanh → $185 + $45 = $230."
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "Why does Ms. Vo request rush delivery?",
                    "passage": PART7_CROSSREF_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Her store event was moved to an earlier date."},
                        {"label": "B", "text": "Apex Printing delayed the standard delivery date."},
                        {"label": "C", "text": "She missed the 3:00 P.M. proof confirmation deadline."},
                        {"label": "D", "text": "Rush delivery is included free for orders over 2,000 flyers."},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Email 2 nêu rõ lý do: 'Because our store event was moved up to Thursday, May 7, we would like to upgrade to the rush delivery option.'"
                    ),
                },
                {
                    "position": 5,
                    "type": "single_choice",
                    "prompt": "What can be inferred about Ms. Vo's reply on May 3?",
                    "passage": PART7_CROSSREF_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "It was sent after the confirmation deadline."},
                        {"label": "B", "text": "It was sent before the 3:00 P.M. confirmation deadline."},
                        {"label": "C", "text": "It canceled Order #4821 completely."},
                        {"label": "D", "text": "It requested a different color scheme for the logo."},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Email 1 yêu cầu xác nhận trước 3:00 P.M. ngày May 3; Email 2 được gửi lúc 1:40 P.M. ngày May 3 → gửi trước hạn chót."
                    ),
                },
            ],
        },
        "reading-part7-schedule-announcements.json": {
            "lesson": {
                "slug": "s5-reading-part7-schedule-announcements",
                "title": "TOEIC Part 7 Reading: Event Schedules & Announcements",
                "description": (
                    "Đọc hiểu thông báo sự kiện, lịch trình hội thảo và điều kiện đăng ký (TOEIC Part 7), "
                    "kèm chiến lược quét mốc thời gian, mẹo câu hỏi NOT/TRUE và 5 câu thực hành."
                ),
                "toeicPart": 7,
                "skill": "reading",
            },
            "teachings": [
                {
                    "kind": "strategy",
                    "title": "Kỹ thuật quét thông tin sự kiện (Thời gian – Địa điểm – Điều kiện)",
                    "body": (
                        "Với bài đọc thông báo hội thảo/sự kiện Part 7, thông tin luôn xoay quanh 4 trục:\n"
                        "1. Thời gian (7:30 A.M., 8:00 A.M., 9:00 A.M., hạn đăng ký November 8).\n"
                        "2. Địa điểm cụ thể từng hoạt động (East Lobby, Auditorium A, Room 204, West Gate).\n"
                        "3. Giới hạn & yêu cầu trước (limited to 40 participants, requires advance sign-up).\n"
                        "4. Miễn phí vs. có thu phí ('complimentary' = miễn phí; 'sold separately' = mua riêng)."
                    ),
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": "Mẹo xử lý câu hỏi chi tiết & miễn phí/thu phí ở Part 7",
                    "body": (
                        "• Mẹo 1 — Nhớ cặp từ đồng nghĩa kinh điển: 'complimentary' = 'free' (miễn phí), "
                        "'advance sign-up' = 'register ahead of time'.\n"
                        "• Mẹo 2 — Khi đề có nhiều mốc giờ gần nhau (7:30 / 8:00 / 9:00), đối chiếu chính xác tên hoạt động đi kèm giờ đó.\n"
                        "• Mẹo 3 — Với câu hỏi 'What is NOT included for free?', quét nhanh từ khóa 'separately', 'fee', 'additional cost'."
                    ),
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [
                {
                    "position": 1,
                    "type": "single_choice",
                    "prompt": "Where can attendees pick up their program booklets?",
                    "passage": PART7_EVENT_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "In Auditorium A"},
                        {"label": "B", "text": "In the East Lobby"},
                        {"label": "C", "text": "In Room 204"},
                        {"label": "D", "text": "At the West Gate booth"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Đoạn 1 ghi: 'Registration opens at 8:00 A.M. in the East Lobby, where attendees will receive "
                        "their printed program booklets and name lanyards.'"
                    ),
                },
                {
                    "position": 2,
                    "type": "single_choice",
                    "prompt": "What time does Dr. Minh Pham's keynote address start?",
                    "passage": PART7_EVENT_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "At 7:30 A.M."},
                        {"label": "B", "text": "At 8:00 A.M."},
                        {"label": "C", "text": "At 9:00 A.M."},
                        {"label": "D", "text": "At 1:30 P.M."},
                    ],
                    "correctOptionLabel": "C",
                    "explanation": (
                        "Đoạn 1 nêu rõ: 'The keynote address on urban solar storage by Dr. Minh Pham begins promptly at 9:00 A.M.'"
                    ),
                },
                {
                    "position": 3,
                    "type": "single_choice",
                    "prompt": "What is required to attend the Battery Safety Lab?",
                    "passage": PART7_EVENT_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Registering online before the November 8 deadline"},
                        {"label": "B", "text": "Arriving at Central Station at 7:30 A.M."},
                        {"label": "C", "text": "Buying a separate pass at the West Gate booth"},
                        {"label": "D", "text": "Submitting a written request to Dr. Minh Pham"},
                    ],
                    "correctOptionLabel": "A",
                    "explanation": (
                        "Đoạn 2 viết: 'Seating for the Battery Safety Lab in Room 204 ... requires advance sign-up "
                        "on the event portal by November 8.'"
                    ),
                },
                {
                    "position": 4,
                    "type": "single_choice",
                    "prompt": "What is offered free of charge to symposium attendees?",
                    "passage": PART7_EVENT_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Parking passes at the West Gate"},
                        {"label": "B", "text": "Private seats in Room 204 without registration"},
                        {"label": "C", "text": "Hotel accommodations near Riverside Hall"},
                        {"label": "D", "text": "Shuttle bus transportation from Central Station"},
                    ],
                    "correctOptionLabel": "D",
                    "explanation": (
                        "Đoạn 2 nêu: 'Complimentary shuttle buses will depart from Central Station every 20 minutes'. "
                        "'Complimentary' đồng nghĩa với 'free of charge'."
                    ),
                },
                {
                    "position": 5,
                    "type": "single_choice",
                    "prompt": "According to the announcement, how often do shuttle buses leave Central Station?",
                    "passage": PART7_EVENT_PASSAGE,
                    "audioUrl": None,
                    "options": [
                        {"label": "A", "text": "Every 10 minutes"},
                        {"label": "B", "text": "Every 20 minutes"},
                        {"label": "C", "text": "Every 40 minutes"},
                        {"label": "D", "text": "Once every hour"},
                    ],
                    "correctOptionLabel": "B",
                    "explanation": (
                        "Câu cuối nêu trực tiếp: 'Complimentary shuttle buses will depart from Central Station every 20 minutes'."
                    ),
                },
            ],
        },
    }

    for part, test_num, slug_suffix, title_suffix, kind, desc, body, tips in CURRICULUM_TEST_04_TO_10:
        skill = "listening" if part <= 4 else "reading"
        filename = f"teaching-part{part}-t{test_num:02d}-{slug_suffix}.json"
        packages[filename] = {
            "lesson": {
                "slug": f"s5-p{part}-t{test_num:02d}-{slug_suffix}",
                "title": f"TOEIC Part {part} (Test {test_num:02d}): {title_suffix}",
                "description": desc,
                "toeicPart": part,
                "skill": skill,
            },
            "teachings": [
                {
                    "kind": kind,
                    "title": f"Kiến thức & Chiến lược trọng tâm — {title_suffix}",
                    "body": body,
                    "displayPhase": "before",
                    "position": 1,
                },
                {
                    "kind": "tips_tricks",
                    "title": f"Mẹo làm bài nhanh Part {part} (Test {test_num:02d})",
                    "body": tips,
                    "displayPhase": "both",
                    "position": 2,
                },
            ],
            "questions": [],
        }
    return packages


def _check_text(value: Any, field: str, max_len: int, errors: list[str], *, required: bool = True) -> None:
    if not isinstance(value, str):
        errors.append(f"{field}: must be a string")
        return
    trimmed = value.strip()
    if required and not trimmed:
        errors.append(f"{field}: must be non-empty")
    if len(value) > max_len:
        errors.append(f"{field}: length {len(value)} exceeds max {max_len}")


def validate_package(pkg: dict[str, Any], source: str = "<package>") -> list[str]:
    """Validate one DraftImport teaching lesson package across TOEIC Parts 1-7."""
    errors: list[str] = []
    if not isinstance(pkg, dict):
        return [f"{source}: root payload must be a JSON object"]

    unknown_top = set(pkg.keys()) - {"lesson", "teachings", "questions"}
    if unknown_top:
        errors.append(f"{source}: unknown top-level keys {sorted(unknown_top)}")

    lesson = pkg.get("lesson")
    part: int | None = None
    if not isinstance(lesson, dict):
        errors.append(f"{source} :: lesson: must be an object")
    else:
        slug = lesson.get("slug")
        if not isinstance(slug, str) or not SLUG_RE.match(slug) or len(slug) > 100:
            errors.append(f"{source} :: lesson.slug: must match ^[a-z0-9]+(-[a-z0-9]+)*$ and max 100 chars")
        _check_text(lesson.get("title"), f"{source} :: lesson.title", 200, errors)
        _check_text(lesson.get("description", ""), f"{source} :: lesson.description", 4000, errors, required=False)
        raw_part = lesson.get("toeicPart")
        if not isinstance(raw_part, int) or isinstance(raw_part, bool) or raw_part not in range(1, 8):
            errors.append(f"{source} :: lesson.toeicPart: must be 1..7")
        else:
            part = raw_part
            expected_skill = "listening" if part <= 4 else "reading"
            if lesson.get("skill") != expected_skill:
                errors.append(f"{source} :: lesson.skill: must be '{expected_skill}' for Part {part}")

    teachings = pkg.get("teachings")
    if not isinstance(teachings, list) or len(teachings) < 2:
        errors.append(f"{source} :: teachings: must contain at least 2 entries (core teaching + tips_tricks)")
    else:
        kinds: set[str] = set()
        for idx, item in enumerate(teachings, start=1):
            prefix = f"{source} :: teachings[{idx}]"
            if not isinstance(item, dict):
                errors.append(f"{prefix}: must be an object")
                continue
            kind = item.get("kind")
            if kind not in ALLOWED_TEACHING_KINDS:
                errors.append(f"{prefix}.kind: must be one of {sorted(ALLOWED_TEACHING_KINDS)}")
            else:
                kinds.add(kind)
            _check_text(item.get("title"), f"{prefix}.title", 200, errors)
            _check_text(item.get("body"), f"{prefix}.body", 20000, errors)
            if item.get("displayPhase") not in ALLOWED_DISPLAY_PHASES:
                errors.append(f"{prefix}.displayPhase: must be one of {sorted(ALLOWED_DISPLAY_PHASES)}")
            pos = item.get("position")
            if not isinstance(pos, int) or isinstance(pos, bool) or pos != idx:
                errors.append(f"{prefix}.position: must be sequential integer {idx}")
        if "tips_tricks" not in kinds:
            errors.append(f"{source} :: teachings: must include at least one 'tips_tricks' entry")

    questions = pkg.get("questions")
    if not isinstance(questions, list):
        errors.append(f"{source} :: questions: must be a list")
    elif part is not None and part <= 4:
        if len(questions) != 0:
            errors.append(f"{source} :: questions: Listening Parts 1-4 teaching-only packages must have 0 questions")
    elif part is not None and part >= 5:
        for idx, q in enumerate(questions, start=1):
            prefix = f"{source} :: questions[{idx}]"
            if not isinstance(q, dict):
                errors.append(f"{prefix}: must be an object")
                continue
            pos = q.get("position")
            if not isinstance(pos, int) or isinstance(pos, bool) or pos != idx:
                errors.append(f"{prefix}.position: must be sequential integer {idx}")
            if q.get("type") != "single_choice":
                errors.append(f"{prefix}.type: must be 'single_choice'")
            _check_text(q.get("prompt"), f"{prefix}.prompt", 20000, errors)
            if part == 5 and isinstance(q.get("prompt"), str) and not BLANK_RE.search(q["prompt"]):
                errors.append(f"{prefix}.prompt: Part 5 prompt must include a blank (at least '__')")
            if q.get("audioUrl") is not None:
                errors.append(f"{prefix}.audioUrl: must be null for Reading Parts 5-7")
            passage = q.get("passage")
            if part == 5 and passage is not None:
                errors.append(f"{prefix}.passage: must be null for Part 5")
            elif part in (6, 7):
                _check_text(passage, f"{prefix}.passage", 20000, errors)

            options = q.get("options")
            if not isinstance(options, list) or len(options) != 4:
                errors.append(f"{prefix}.options: Reading Parts 5-7 questions must have exactly 4 options A-D")
            else:
                labels: list[str] = []
                seen_texts: set[str] = set()
                for opt_idx, opt in enumerate(options, start=1):
                    oprefix = f"{prefix}.options[{opt_idx}]"
                    if not isinstance(opt, dict):
                        errors.append(f"{oprefix}: must be an object")
                        continue
                    label = opt.get("label")
                    if label not in EXPECTED_OPTION_LABELS:
                        errors.append(f"{oprefix}.label: must be one of A, B, C, D")
                    else:
                        labels.append(label)
                    _check_text(opt.get("text"), f"{oprefix}.text", 2000, errors)
                    if isinstance(opt.get("text"), str):
                        norm = opt["text"].strip().lower()
                        if norm in seen_texts:
                            errors.append(f"{oprefix}.text: duplicate option text '{opt['text']}'")
                        seen_texts.add(norm)
                if tuple(labels) != EXPECTED_OPTION_LABELS:
                    errors.append(f"{prefix}.options: labels must be uniquely ordered A, B, C, D")

            if q.get("correctOptionLabel") not in EXPECTED_OPTION_LABELS:
                errors.append(f"{prefix}.correctOptionLabel: must be one of A, B, C, D")
            _check_text(q.get("explanation"), f"{prefix}.explanation", 10000, errors)

    return errors


def generate_packages(output_dir: Path) -> list[dict[str, Any]]:
    """Validate and write all 10 generated teaching lesson packages to output_dir."""
    packages = build_lesson_packages()
    all_errors: list[str] = []
    seen_slugs: set[str] = set()
    for filename, pkg in packages.items():
        all_errors.extend(validate_package(pkg, filename))
        slug = pkg.get("lesson", {}).get("slug")
        if slug in seen_slugs:
            all_errors.append(f"{filename} :: lesson.slug: duplicate slug '{slug}'")
        seen_slugs.add(slug)
    if all_errors:
        raise ValueError("\n".join(all_errors))

    output_dir.mkdir(parents=True, exist_ok=True)
    summary: list[dict[str, Any]] = []
    for filename, pkg in packages.items():
        target = output_dir / filename
        target.write_text(json.dumps(pkg, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        summary.append(
            {
                "file": str(target),
                "slug": pkg["lesson"]["slug"],
                "toeicPart": pkg["lesson"]["toeicPart"],
                "skill": pkg["lesson"]["skill"],
                "teachingCount": len(pkg["teachings"]),
                "questionCount": len(pkg["questions"]),
            }
        )
    return summary


def validate_directory(target_dir: Path) -> tuple[list[dict[str, Any]], list[str]]:
    """Validate all *.json lesson package files in target_dir."""
    if not target_dir.is_dir():
        return [], [f"{target_dir}: directory does not exist"]
    files = sorted(target_dir.glob("*.json"))
    if not files:
        return [], [f"{target_dir}: no JSON lesson packages found"]

    errors: list[str] = []
    summary: list[dict[str, Any]] = []
    seen_slugs: set[str] = set()
    for path in files:
        try:
            pkg = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError) as exc:
            errors.append(f"{path.name}: failed to parse JSON ({exc})")
            continue
        pkg_errors = validate_package(pkg, path.name)
        errors.extend(pkg_errors)
        slug = pkg.get("lesson", {}).get("slug") if isinstance(pkg, dict) else None
        if isinstance(slug, str):
            if slug in seen_slugs:
                errors.append(f"{path.name} :: lesson.slug: duplicate slug '{slug}'")
            seen_slugs.add(slug)
        if not pkg_errors:
            summary.append(
                {
                    "file": str(path),
                    "slug": slug,
                    "toeicPart": pkg["lesson"]["toeicPart"],
                    "skill": pkg["lesson"]["skill"],
                    "teachingCount": len(pkg["teachings"]),
                    "questionCount": len(pkg["questions"]),
                }
            )
    return summary, errors


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Generate and validate TASK-79 TOEIC teaching lesson packages.")
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument("--output-dir", type=Path, help="Generate and write validated JSON packages into this directory.")
    group.add_argument("--validate", type=Path, help="Validate existing JSON packages in this directory.")
    args = parser.parse_args(argv)

    if args.output_dir is not None:
        try:
            summary = generate_packages(args.output_dir)
        except ValueError as exc:
            print(exc, file=sys.stderr)
            return 1
        print(json.dumps({"generated": summary}, ensure_ascii=False, indent=2))
        return 0

    summary, errors = validate_directory(args.validate)
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(json.dumps({"validated": summary}, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
