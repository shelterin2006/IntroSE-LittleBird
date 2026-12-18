import { useEffect, useState } from "react";
import { useContentLanguage, type ContentLanguage } from "../../shared/content-language";

interface TutorialStep {
  badge: string;
  title: string;
  summary: string;
  bullets: string[];
  tip: string;
}

const STEPS: Record<ContentLanguage, TutorialStep[]> = {
  vi: [
    {
      badge: "Bước 1 / 5",
      title: "Đọc Briefing & Chuẩn bị tài nguyên",
      summary: "Mỗi bài học mở đầu bằng màn Briefing hiển thị thông tin Part, thẻ kiến thức và trạng thái tải media.",
      bullets: [
        "Đọc các thẻ bài giảng / mẹo làm bài (nếu có) ngay trên màn Briefing trước khi bắt đầu.",
        "Chờ thanh Preparing your gig tải xong ảnh và audio để nút Accept gig sáng lên.",
        "Nếu trước đó bạn thoát giữa chừng, bấm Resume active attempt để làm tiếp từ chỗ cũ.",
      ],
      tip: "Bạn có thể đổi ngôn ngữ EN / VI trên thanh điều hướng để chuyển ngôn ngữ giao diện và nội dung ngay lập tức.",
    },
    {
      badge: "Bước 2 / 5",
      title: "Nghe Audio, Xem ảnh & Chọn đáp án",
      summary: "Trong màn hình làm bài, câu hỏi và tài nguyên nghe/đọc được trình bày gọn cạnh thanh điều hướng bên trái.",
      bullets: [
        "Bấm chọn đáp án A–D: hệ thống tự động lưu đáp án của bạn ngay sau khi chọn.",
        "Với Part 1–4 (Listening): bấm nút phát trên trình phát Audio để nghe đoạn ghi âm.",
        "Với câu có hình ảnh hoặc đoạn văn ảnh: bấm trực tiếp vào ảnh để phóng to rõ nét.",
      ],
      tip: "Dùng lưới số câu (Questions) ở cột trái để nhảy nhanh đến bất kỳ câu nào hoặc kiểm tra câu chưa làm.",
    },
    {
      badge: "Bước 3 / 5",
      title: "Lưu từ vựng (Save Word)",
      summary: "Gặp từ mới trong bài đọc hoặc phần giải thích? Lưu thẳng vào Sổ từ vựng (Word Vault) để ôn flashcard.",
      bullets: [
        "Bấm nút Save Word trên thanh công cụ ở màn Briefing, màn làm bài hoặc màn kết quả.",
        "Bôi đen cụm từ trong đoạn văn/câu hỏi trước khi bấm Save Word để tự động điền ngữ cảnh.",
        "Tất cả từ đã lưu có thể ôn tập lại theo lịch lặp lại ngắt quãng ở mục Từ vựng.",
      ],
      tip: "Save Word chỉ mở trong bài luyện tập và xem lại kết quả, tự ẩn trong bài thi xếp lớp/thi thử chính thức.",
    },
    {
      badge: "Bước 4 / 5",
      title: "Hỏi trợ lý Birdie AI",
      summary: "Birdie hỗ trợ giải thích ngữ pháp, từ vựng và cách loại trừ đáp án bám sát nội dung bài học.",
      bullets: [
        "Mở khung chat Birdie ở màn Briefing để hỏi trước khi làm bài.",
        "Sau khi nộp bài, dùng Birdie ở màn kết quả để đào sâu giải thích cho những câu bạn làm sai.",
        "Trong lúc đang làm bài kiểm tra, Birdie sẽ tự khóa để giữ tính khách quan.",
      ],
      tip: "Hỏi cụ thể câu số mấy hoặc cụm từ nào để Birdie trả lời ngắn gọn và chính xác nhất.",
    },
    {
      badge: "Bước 5 / 5",
      title: "Nộp bài, Nhận EXP & Xem giải thích",
      summary: "Khi đã trả lời xong các câu hỏi, bấm Submit để hệ thống chấm điểm và mở phần giải thích chi tiết.",
      bullets: [
        "Kiểm tra thanh tiến độ Answers saved ở đầu trang để chắc chắn không bỏ sót câu nào.",
        "Bấm Submit ở câu cuối cùng để chấm điểm ngay lập tức và nhận EXP lên cấp mở khóa bản đồ mới.",
        "Xem lại từng câu đúng/sai kèm giải thích chi tiết, hoặc bấm Replay gig để luyện lại.",
      ],
      tip: "Đáp án đã lưu không bị mất nếu bạn bấm Leave — bạn luôn có thể quay lại làm tiếp sau.",
    },
  ],
  en: [
    {
      badge: "Step 1 / 5",
      title: "Review the Briefing & Media Prep",
      summary: "Every lesson starts with a Briefing screen showing the TOEIC Part, study notes, and media readiness.",
      bullets: [
        "Read any attached teaching cards or strategy tips before starting the attempt.",
        "Wait for Preparing your gig to finish preloading audio and images until Accept gig is enabled.",
        "If you left an earlier attempt in progress, click Resume active attempt to continue.",
      ],
      tip: "You can switch between EN and VI from the top navigation bar at any time without reloading.",
    },
    {
      badge: "Step 2 / 5",
      title: "Play Audio, Zoom Images & Answer",
      summary: "During the attempt, questions and media sit beside the question navigator in the left sidebar.",
      bullets: [
        "Click option A–D to answer — your selection saves automatically in the background.",
        "For Listening Parts 1–4, use the audio player controls to listen to each recording.",
        "Click any photo or passage image to open the full-size zoom view.",
      ],
      tip: "Use the Questions grid on the left to jump to any item or spot unanswered questions quickly.",
    },
    {
      badge: "Step 3 / 5",
      title: "Save Vocabulary (Save Word)",
      summary: "Found an unfamiliar word while studying? Save it directly to your Word Vault for flashcard review.",
      bullets: [
        "Click Save Word in the Briefing header, during practice, or on the result debrief.",
        "Highlight a word or phrase before clicking Save Word to prefill the surrounding context.",
        "Review all saved entries with spaced-repetition flashcards in Vocabulary.",
      ],
      tip: "Save Word is available in practice lessons and reviews, and hidden during official assessments.",
    },
    {
      badge: "Step 4 / 5",
      title: "Ask Birdie AI",
      summary: "Birdie answers grammar and vocabulary questions grounded in the current lesson.",
      bullets: [
        "Open the Birdie widget on the Briefing screen to clarify concepts before you begin.",
        "After submitting, ask Birdie on the feedback screen to walk through any missed questions.",
        "Birdie stays locked during graded exams to keep scores fair.",
      ],
      tip: "Mention the specific question or phrase for the sharpest explanation.",
    },
    {
      badge: "Step 5 / 5",
      title: "Submit, Earn EXP & Review Feedback",
      summary: "Once your answers are saved, submit the gig to get instant grading, EXP, and explanations.",
      bullets: [
        "Check the Answers saved meter in the top bar to confirm all items are recorded.",
        "Click Submit on the last question to grade the gig and earn EXP toward unlocking new maps.",
        "Review every question's explanation or click Replay gig to practice again.",
      ],
      tip: "Confirmed answers stay saved if you click Leave, so you can return later without losing progress.",
    },
  ],
};

export function LessonTutorialDialog({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) {
  const { lang } = useContentLanguage();
  const [stepIndex, setStepIndex] = useState(0);

  useEffect(() => {
    if (!open) return;
    setStepIndex(0);
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open, onClose]);

  if (!open) return null;

  const steps = STEPS[lang];
  const current = steps[stepIndex] ?? steps[0]!;
  const isFirst = stepIndex === 0;
  const isLast = stepIndex === steps.length - 1;
  const isVi = lang === "vi";

  return (
    <div
      className="admin-tutorial-backdrop"
      role="presentation"
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <div
        className="card admin-tutorial-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="lesson-tutorial-title"
      >
        <div className="admin-tutorial-header">
          <div>
            <span className="pill listen">{current.badge}</span>
            <h2 id="lesson-tutorial-title" className="hud-h">
              {isVi ? "Hướng dẫn thao tác bài học" : "Lesson Guide"}
            </h2>
          </div>
          <button
            type="button"
            className="btn btn-small"
            onClick={onClose}
            aria-label={isVi ? "Đóng hướng dẫn" : "Close guide"}
          >
            {isVi ? "Đóng" : "Close"}
          </button>
        </div>

        <div className="admin-tutorial-dots" role="tablist" aria-label={isVi ? "Các bước hướng dẫn" : "Guide steps"}>
          {steps.map((item, idx) => (
            <button
              key={item.badge}
              type="button"
              role="tab"
              aria-selected={idx === stepIndex}
              className={`admin-tutorial-dot${idx === stepIndex ? " is-active" : ""}`}
              onClick={() => setStepIndex(idx)}
            >
              {idx + 1}
            </button>
          ))}
        </div>

        <div className="admin-tutorial-body">
          <h3>{current.title}</h3>
          <p className="sm mute">{current.summary}</p>
          <ul className="admin-tutorial-list">
            {current.bullets.map((bullet) => (
              <li key={bullet}>{bullet}</li>
            ))}
          </ul>
          <p className="admin-tutorial-tip">
            <strong>{isVi ? "Mẹo:" : "Tip:"}</strong> {current.tip}
          </p>
        </div>

        <div className="admin-tutorial-footer">
          <button
            type="button"
            className="btn"
            disabled={isFirst}
            onClick={() => setStepIndex((i) => Math.max(0, i - 1))}
          >
            {isVi ? "← Bước trước" : "← Previous"}
          </button>
          <span className="spacer" />
          {isLast ? (
            <button type="button" className="btn btn-primary" onClick={onClose}>
              {isVi ? "Đã hiểu, bắt đầu học" : "Got it, start learning"}
            </button>
          ) : (
            <button
              type="button"
              className="btn btn-primary"
              onClick={() => setStepIndex((i) => Math.min(steps.length - 1, i + 1))}
            >
              {isVi ? "Bước tiếp theo →" : "Next step →"}
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
