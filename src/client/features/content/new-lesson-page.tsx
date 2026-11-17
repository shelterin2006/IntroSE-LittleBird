import { Link, useNavigate } from "react-router";
import { LessonForm } from "./lesson-form";

export function NewLessonPage() {
  const navigate = useNavigate();
  return (
    <section>
      <p>
        <Link to="/admin/lessons">← All lessons</Link>
      </p>
      <LessonForm
        onSaved={(lesson) => navigate(`/admin/lessons/${lesson.id}`, { replace: true })}
        onCancel={() => navigate("/admin/lessons")}
      />
    </section>
  );
}
