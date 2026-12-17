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
      title: "Tạo thông tin bài học (Lesson Info)",
      summary: "Bắt đầu bằng việc điền tiêu đề, slug duy nhất và chọn đúng TOEIC Part.",
      bullets: [
        "Part 1–4 tự động là Listening; Part 5–7 tự động là Reading.",
        "Slug chỉ gồm chữ thường, số và dấu gạch ngang (ví dụ: s5-part5-verb-tenses).",
        "Bấm Create draft để lưu bản nháp và chuyển sang các bước tiếp theo.",
      ],
      tip: "Nếu bạn sửa thông tin bài học ở bước này, nhớ bấm Save trước khi sang bước Xuất bản.",
    },
    {
      badge: "Bước 2 / 5",
      title: "Thêm câu hỏi trắc nghiệm (Questions)",
      summary: "Thêm từng câu hỏi cho bài luyện tập ngay trong tab Questions mà không cần cuộn dài.",
      bullets: [
        "Mỗi câu hỏi cần đề bài (Prompt), 4 đáp án A–D, chọn 1 đáp án đúng và phần giải thích (Explanation).",
        "Với Part 6–7, bạn có thể nhập đoạn văn (Passage) cho câu hỏi.",
        "Nếu tạo bài chỉ giảng dạy (Teaching-only), bạn có thể để trống bước này và sang thẳng Bước 3.",
      ],
      tip: "Giải thích rõ ràng giúp học viên hiểu ngay sau khi nộp bài và hỗ trợ Birdie RAG trả lời chính xác hơn.",
    },
    {
      badge: "Bước 3 / 5",
      title: "Thêm bài giảng & tải Media (Teaching & Media)",
      summary: "Bổ sung thẻ kiến thức/mẹo làm bài và tải file âm thanh/hình ảnh cho bài Nghe.",
      bullets: [
        "Chọn loại thẻ Teaching: Grammar, Vocabulary, Tips & Tricks, Strategy hoặc Examples.",
        "Chọn thời điểm hiển thị: Before (trước khi làm), After (sau khi nộp), hoặc Both.",
        "Với Part 1–4 (Listening): upload ảnh (PNG/JPEG/WebP) và audio (MP3/WAV/OGG/M4A, tối đa 24 MiB).",
      ],
      tip: "File trùng nội dung (SHA-256) sẽ tự động được tái sử dụng, không tốn dung lượng lưu trữ.",
    },
    {
      badge: "Bước 4 / 5",
      title: "Sắp xếp nhóm câu hỏi (Question Groups)",
      summary: "Gắn các câu hỏi vào đúng nhóm và liên kết media/đoạn văn đã chuẩn bị.",
      bullets: [
        "Mỗi câu hỏi trong bài phải thuộc đúng một nhóm câu hỏi.",
        "Chọn file ảnh/audio vừa upload trong danh sách Media để gắn vào nhóm Part 1–4.",
        "Luôn bấm Save groups sau khi thay đổi để lưu cấu trúc nhóm trước khi xuất bản.",
      ],
      tip: "Nếu nút Publish bị khóa, hãy kiểm tra xem bạn đã bấm Save groups chưa.",
    },
    {
      badge: "Bước 5 / 5",
      title: "Gắn bản đồ & Xuất bản (Placement & Publish)",
      summary: "Chọn Map và Training location (Sector) để học viên thấy bài học trong thế giới game.",
      bullets: [
        "Chọn Map (ví dụ: Night City, Neon Docks...) và chọn đúng Training location tương ứng với Part.",
        "Bấm Publish to location để kiểm tra hợp lệ và đưa bài lên cho học viên.",
        "Bài đã xuất bản ở chế độ chỉ đọc; nếu cần gỡ khỏi học viên và Birdie RAG, dùng nút Archive.",
      ],
      tip: "Mọi lỗi thiếu đáp án, thiếu media hoặc sai Part sẽ hiển thị rõ ngay phía trên để bạn bấm quay lại sửa.",
    },
  ],
  en: [
    {
      badge: "Step 1 / 5",
      title: "Set Up Lesson Info",
      summary: "Start by entering a clear title, unique slug, and the target TOEIC Part.",
      bullets: [
        "Parts 1–4 automatically map to Listening; Parts 5–7 map to Reading.",
        "Use lowercase letters, digits, and hyphens for the slug (e.g. s5-part5-verb-tenses).",
        "Click Create draft to save the lesson and unlock the remaining steps.",
      ],
      tip: "Whenever you edit lesson details later, save or undo changes before publishing.",
    },
    {
      badge: "Step 2 / 5",
      title: "Author Questions",
      summary: "Add and edit multiple-choice questions inside the dedicated Questions tab.",
      bullets: [
        "Each question needs a prompt, options A–D, one correct answer, and a clear explanation.",
        "For Parts 6–7, include the reading passage where applicable.",
        "Building a Teaching-only guide? You can skip Questions and move straight to Step 3.",
      ],
      tip: "Clear explanations help learners during review and improve grounded Birdie RAG answers.",
    },
    {
      badge: "Step 3 / 5",
      title: "Add Teaching Notes & Upload Media",
      summary: "Attach study guides/tips and upload audio or image assets for Listening Parts 1–4.",
      bullets: [
        "Pick a Teaching kind: Grammar, Vocabulary, Tips & Tricks, Strategy, or Examples.",
        "Choose display phase: Before (briefing), After (review), or Both.",
        "For Parts 1–4: upload PNG/JPEG/WebP photos/graphics and MP3/WAV/OGG/M4A audio (up to 24 MiB).",
      ],
      tip: "Identical uploads are deduplicated automatically by SHA-256.",
    },
    {
      badge: "Step 4 / 5",
      title: "Configure Question Groups",
      summary: "Assign every question to a group and attach the required media or passages.",
      bullets: [
        "Each authored question must be assigned to exactly one group.",
        "Attach uploaded photo/graphic/audio assets to Listening groups.",
        "Always click Save groups after editing so the latest structure is persisted.",
      ],
      tip: "Publish stays disabled while there are unsaved group changes.",
    },
    {
      badge: "Step 5 / 5",
      title: "Assign Placement & Publish",
      summary: "Place the lesson onto a Map and Training location so learners can access it.",
      bullets: [
        "Select a Map (e.g. Night City) and a matching Training location for the lesson's Part.",
        "Click Publish to location to validate and release the lesson to learners.",
        "Published lessons are immutable; use Archive to remove them from learners and Birdie RAG.",
      ],
      tip: "Any validation errors are listed at the top so you can jump straight back to the relevant step.",
    },
  ],
};

export function AdminLessonTutorialDialog({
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
        aria-labelledby="admin-tutorial-title"
      >
        <div className="admin-tutorial-header">
          <div>
            <span className="pill listen">{current.badge}</span>
            <h2 id="admin-tutorial-title" className="hud-h">
              {isVi ? "Hướng dẫn tạo bài học (Admin)" : "Lesson Authoring Guide"}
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
              {isVi ? "Đã hiểu, bắt đầu tạo bài" : "Got it, start authoring"}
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
