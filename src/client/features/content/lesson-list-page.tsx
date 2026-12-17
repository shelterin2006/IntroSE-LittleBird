import { useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router";
import { describeError, type PageMeta } from "../../shared/api";
import { useContentLanguage } from "../../shared/content-language";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { AdminLessonTutorialDialog } from "./AdminLessonTutorialDialog";
import { listLessons } from "./content-api";
import { SkillBadge, StatusBadge } from "./status-badge";
import { LESSON_STATUSES, type LessonStatus, type LessonSummary } from "./types";

const PAGE_SIZE = 20;

type ListState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; items: LessonSummary[]; meta: PageMeta };

function parseStatus(value: string | null): LessonStatus | undefined {
  return LESSON_STATUSES.find((s) => s === value);
}

export function LessonListPage() {
  const { lang } = useContentLanguage();
  const [params, setParams] = useSearchParams();
  const statusFilter = parseStatus(params.get("status"));
  const page = Math.max(1, Number.parseInt(params.get("page") ?? "1", 10) || 1);
  const [state, setState] = useState<ListState>({ status: "loading" });
  const [reloadKey, setReloadKey] = useState(0);
  const [tutorialOpen, setTutorialOpen] = useState(false);

  useEffect(() => {
    let cancelled = false;
    setState({ status: "loading" });
    listLessons({ page, pageSize: PAGE_SIZE, status: statusFilter })
      .then((result) => {
        if (!cancelled) {
          setState({ status: "ready", items: result.data, meta: result.meta ?? { page, pageSize: PAGE_SIZE, total: result.data.length } });
        }
      })
      .catch((err: unknown) => {
        if (!cancelled) setState({ status: "error", message: describeError(err) });
      });
    return () => {
      cancelled = true;
    };
  }, [page, statusFilter, reloadKey]);

  function updateParams(next: { status?: LessonStatus; page?: number }) {
    const query = new URLSearchParams();
    if (next.status) query.set("status", next.status);
    if (next.page && next.page > 1) query.set("page", String(next.page));
    setParams(query);
  }

  const totalPages = state.status === "ready" ? Math.max(1, Math.ceil(state.meta.total / state.meta.pageSize)) : 1;

  return (
    <section className="admin-page" aria-labelledby="lessons-heading">
      <div className="admin-hero">
        <div>
          <p className="admin-eyebrow">CONTENT OPERATIONS · GIG EDITOR</p>
          <h1 className="d d-lg" id="lessons-heading">Lessons</h1>
          <p className="admin-lead">Manage draft, published, and archived TOEIC lessons and question groups.</p>
        </div>
        <div className="actions">
          <button type="button" className="cb sm" onClick={() => setTutorialOpen(true)}>
            {lang === "vi" ? "Hướng dẫn tạo bài" : "Authoring guide"}
          </button>
          <Link className="cb gold" to="/admin/lessons/new">
            New lesson
          </Link>
        </div>
      </div>

      <div className="toolbar">
        <label htmlFor="status-filter">Status</label>
        <select
          id="status-filter"
          value={statusFilter ?? ""}
          onChange={(e) => updateParams({ status: parseStatus(e.target.value), page: 1 })}
        >
          <option value="">All</option>
          {LESSON_STATUSES.map((s) => (
            <option key={s} value={s}>
              {s[0]?.toUpperCase() + s.slice(1)}
            </option>
          ))}
        </select>
      </div>

      {state.status === "loading" && <WorldLoadingScreen label="Loading lessons…" />}
      {state.status === "error" && (
        <StatusBanner kind="error">
          <span>{state.message}</span>
          <button type="button" className="btn btn-small" onClick={() => setReloadKey((k) => k + 1)}>
            Try again
          </button>
        </StatusBanner>
      )}
      {state.status === "ready" && state.items.length === 0 && state.meta.total > 0 && (
        <div className="empty panel">
          <p className="status-inline">
            <span>This page is past the end of the list.</span>
            <button type="button" className="btn btn-small" onClick={() => updateParams({ status: statusFilter, page: 1 })}>
              Go to page 1
            </button>
          </p>
        </div>
      )}
      {state.status === "ready" && state.meta.total === 0 && (
        <div className="empty panel">
          <p>{statusFilter ? `No ${statusFilter} lessons.` : "No lessons yet. Create the first draft lesson to get started."}</p>
        </div>
      )}
      {state.status === "ready" && state.items.length > 0 && (
        <>
          <div className="admin-table-wrap">
            <table className="table">
            <thead>
              <tr>
                <th scope="col">Title</th>
                <th scope="col">Part</th>
                <th scope="col">Skill</th>
                <th scope="col">Status</th>
                <th scope="col">Questions</th>
                <th scope="col">Version</th>
                <th scope="col">Updated</th>
              </tr>
            </thead>
            <tbody>
              {state.items.map((lesson) => (
                <tr key={lesson.id}>
                  <td>
                    <Link to={`/admin/lessons/${lesson.id}`}>{lesson.title}</Link>
                    <div className="muted mono">{lesson.slug}</div>
                  </td>
                  <td>Part {lesson.toeicPart}</td>
                  <td>
                    <SkillBadge skill={lesson.skill} />
                  </td>
                  <td>
                    <StatusBadge status={lesson.status} />
                  </td>
                  <td>{lesson.questionCount}</td>
                  <td>v{lesson.version}</td>
                  <td>{new Date(lesson.updatedAt).toLocaleString()}</td>
                </tr>
              ))}
            </tbody>
            </table>
          </div>
          <nav className="pagination" aria-label="Lesson pages">
            <button type="button" className="btn btn-small" disabled={page <= 1} onClick={() => updateParams({ status: statusFilter, page: page - 1 })}>
              Previous
            </button>
            <span>
              Page {page} of {totalPages} · {state.meta.total} lessons
            </span>
            <button
              type="button"
              className="btn btn-small"
              disabled={page >= totalPages}
              onClick={() => updateParams({ status: statusFilter, page: page + 1 })}
            >
              Next
            </button>
          </nav>
        </>
      )}
      <AdminLessonTutorialDialog open={tutorialOpen} onClose={() => setTutorialOpen(false)} />
    </section>
  );
}
