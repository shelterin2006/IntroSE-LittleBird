import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { useContentLanguage } from "../../shared/content-language";
import { AdminLessonTutorialDialog } from "./AdminLessonTutorialDialog";
import { LessonForm } from "./lesson-form";

export function NewLessonPage() {
  const { lang } = useContentLanguage();
  const navigate = useNavigate();
  const [tutorialOpen, setTutorialOpen] = useState(false);
  const isVi = lang === "vi";

  const previewSteps = [
    { num: 1, label: isVi ? "Thông tin bài học" : "Lesson info", active: true },
    { num: 2, label: isVi ? "Câu hỏi" : "Questions", active: false },
    { num: 3, label: isVi ? "Bài giảng & Media" : "Teaching & media", active: false },
    { num: 4, label: isVi ? "Nhóm & Xuất bản" : "Groups & publish", active: false },
  ];

  return (
    <section>
      <div className="page-header">
        <p style={{ margin: 0 }}>
          <Link to="/admin/lessons">← All lessons</Link>
        </p>
        <button type="button" className="btn" onClick={() => setTutorialOpen(true)}>
          {isVi ? "Hướng dẫn tạo bài" : "Authoring guide"}
        </button>
      </div>
      <div className="authoring-steps" aria-label={isVi ? "Các bước tạo bài học" : "Lesson authoring steps"}>
        {previewSteps.map((step) => (
          <div
            key={step.num}
            className={`authoring-step-tab${step.active ? " is-active" : " is-locked"}`}
            aria-current={step.active ? "step" : undefined}
          >
            <span className="authoring-step-num">{step.num}</span>
            <span>{step.label}</span>
          </div>
        ))}
      </div>
      <LessonForm
        onSaved={(lesson) => navigate(`/admin/lessons/${lesson.id}`, { replace: true })}
        onCancel={() => navigate("/admin/lessons")}
      />
      <AdminLessonTutorialDialog open={tutorialOpen} onClose={() => setTutorialOpen(false)} />
    </section>
  );
}
