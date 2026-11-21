import type { LessonStatus, Skill } from "./types";

const STATUS_TEXT: Record<LessonStatus, string> = { draft: "Draft", published: "Published", archived: "Archived" };

export function StatusBadge({ status }: { status: LessonStatus }) {
  return <span className={`badge badge-${status}`}>{STATUS_TEXT[status]}</span>;
}

export function SkillBadge({ skill }: { skill: Skill }) {
  return <span className={`badge badge-${skill}`}>{skill === "listening" ? "Listening" : "Reading"}</span>;
}
