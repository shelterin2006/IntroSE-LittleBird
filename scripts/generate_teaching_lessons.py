#!/usr/bin/env python3
"""Generate and validate the mixed TOEIC 650 Reading lesson packages (TASK-79).

Stdlib-only offline authoring tool producing JSON payloads compatible with
src/server/cmd/ingest (content.DraftImport): nine Parts 5-7 lessons (3x Part 5 Grammar,
3x Part 6 Vocabulary/Strategy, 3x Part 7 Reading), each with teaching sections and practice
questions. Per-gig tutorials are rendered by generate_lesson_tutorials.py, which reuses
validate_package from this module.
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


def build_lesson_packages() -> dict[str, dict[str, Any]]:
    """Return the nine mixed Reading lesson packages for Parts 5-7."""
    packages: dict[str, dict[str, Any]] = {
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

    unknown_top = set(pkg.keys()) - {"lesson", "teachings", "questions", "tutorialFor"}
    if unknown_top:
        errors.append(f"{source}: unknown top-level keys {sorted(unknown_top)}")
    if "tutorialFor" in pkg and (not isinstance(pkg["tutorialFor"], str) or not SLUG_RE.match(pkg["tutorialFor"])):
        errors.append(f"{source} :: tutorialFor: must be the slug of the lesson the tutorial belongs to")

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
    """Validate and write the generated lesson packages to output_dir."""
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
