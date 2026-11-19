import { BrowserRouter, Link, Navigate, NavLink, Route, Routes } from "react-router";
import { LessonEditorRoute } from "./features/content/lesson-editor-page";
import { LessonListPage } from "./features/content/lesson-list-page";
import { NewLessonPage } from "./features/content/new-lesson-page";
import { AttemptStudy } from "./features/lessons/AttemptStudy";
import { LessonList } from "./features/lessons/LessonList";
import { LessonStudy } from "./features/lessons/LessonStudy";

function NotFoundPage() {
  return (
    <section>
      <h1>Page not found</h1>
      <p>
        <Link to="/admin/lessons">Go to lessons</Link>
      </p>
    </section>
  );
}

export function App() {
  return (
    <BrowserRouter>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="app-header">
        <span className="brand">Little Bird</span>
        <nav aria-label="Main">
          <NavLink to="/learn/lessons">Learn</NavLink>
          <NavLink to="/admin/lessons">Admin</NavLink>
          <a href="/prototype/story.html?play#landing">Design prototype</a>
        </nav>
      </header>
      <main id="main" className="app-main">
        <Routes>
          <Route path="/" element={<Navigate to="/learn/lessons" replace />} />
          <Route path="/learn/lessons" element={<LessonList />} />
          <Route path="/learn/lessons/:lessonId" element={<LessonStudy />} />
          <Route path="/learn/attempts/:attemptId" element={<AttemptStudy />} />
          <Route path="/admin/lessons" element={<LessonListPage />} />
          <Route path="/admin/lessons/new" element={<NewLessonPage />} />
          <Route path="/admin/lessons/:id" element={<LessonEditorRoute />} />
          <Route path="*" element={<NotFoundPage />} />
        </Routes>
      </main>
    </BrowserRouter>
  );
}
