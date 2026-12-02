import { useCallback, useEffect, useState } from "react";
import { ApiError, describeError, request } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import type { DraftGroup } from "../content/content-api";

interface FormRef { id: string; version: number }
interface Candidate extends DraftGroup { lessonTitle: string }
interface FormRevision extends FormRef {
  title: string;
  status: "draft" | "published" | "archived";
  draftRevision?: number;
  current: FormRef | null;
  expectedCurrent: FormRef | null;
  groups?: DraftGroup[];
}

const path = "/admin/assessments/nexus/forms";
const resource = (id: string) => `${path}/${encodeURIComponent(id)}`;
const sameRevision = (a: FormRef | null, b: FormRef | null) => a?.id === b?.id && a?.version === b?.version;

export function NexusFormsPage() {
  const [forms, setForms] = useState<FormRevision[]>([]);
  const [selected, setSelected] = useState<FormRevision>();
  const [title, setTitle] = useState("");
  const [groups, setGroups] = useState<DraftGroup[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [conflict, setConflict] = useState(false);
  const [reviewed, setReviewed] = useState<FormRevision | null>();
  const [dirty, setDirty] = useState(false);
  const [part, setPart] = useState(1);
  const [candidates, setCandidates] = useState<Candidate[]>([]);
  const [next, setNext] = useState("");

  const run = useCallback(async (operation: () => Promise<void>) => {
    setBusy(true);
    setError("");
    try {
      await operation();
    } catch (failure) {
      setError(describeError(failure));
      if (failure instanceof ApiError && failure.code === "STALE_VERSION") setConflict(true);
    } finally {
      setBusy(false);
    }
  }, []);

  const refreshList = useCallback(async () => {
    setForms((await request<FormRevision[]>("GET", path)).data);
  }, []);
  useEffect(() => { void run(refreshList); }, [refreshList, run]);

  function accept(form: FormRevision) {
    setSelected(form);
    setTitle(form.title);
    setGroups(form.groups ?? []);
    setConflict(false);
    setReviewed(undefined);
    setDirty(false);
  }

  function save(rebase: boolean) {
    if (!selected?.draftRevision) return;
    const expectedCurrent = reviewed ? { id: reviewed.id, version: reviewed.version } : null;
    void run(async () => accept((await request<FormRevision>("PUT", resource(selected.id), {
      title, groups, draftRevision: selected.draftRevision,
      ...(rebase ? { expectedCurrent } : {}),
    })).data));
  }

  function move(index: number, offset: number) {
    setGroups((items) => {
      const next = [...items];
      const [item] = next.splice(index, 1);
      if (item) next.splice(index + offset, 0, item);
      return next;
    });
    setDirty(true);
  }

  function loadCandidates(after = "") {
    void run(async () => {
      const query = new URLSearchParams({ part: String(part), after });
      const { data } = await request<{ groups: Candidate[]; next?: string }>("GET", `${path}/candidates?${query}`);
      setCandidates(data.groups);
      setNext(data.next ?? "");
    });
  }

  const stale = selected?.status === "draft" && (conflict || !sameRevision(selected.expectedCurrent, selected.current));

  return <section className="panel">
    <h1>NEXUS form revisions</h1>
    {error && <StatusBanner kind="error">{error}</StatusBanner>}
    {busy && <p role="status">Loading revision data…</p>}
    <button className="cb" type="button" disabled={busy} onClick={() => void run(refreshList)}>Refresh list</button>
    {forms.length === 0 && !busy && <p>No revisions are available.</p>}
    <ul>{forms.map((form) => <li key={form.id}>
      <button className="text-button" type="button" disabled={busy} onClick={() => void run(async () => {
        accept((await request<FormRevision>("GET", resource(form.id))).data);
      })}>{form.title} · v{form.version} · {form.status}</button>
    </li>)}</ul>
    {selected && <div className="vstack">
      <h2>Version {selected.version} · {selected.status}</h2>
      <label>Title <input value={title} disabled={busy || selected.status !== "draft"} onChange={(event) => {
        setTitle(event.target.value);
        setDirty(true);
      }} /></label>
      <ol>{groups.map((group, index) => <li key={group.id}>
        Part {group.toeicPart} · {group.format.replaceAll("_", " ")} · {group.questionIds.length} questions
        {selected.status === "draft" && <span className="actions">
          <button type="button" disabled={busy || index === 0} onClick={() => move(index, -1)} aria-label={`Move group ${index + 1} up`}>↑</button>
          <button type="button" disabled={busy || index === groups.length - 1} onClick={() => move(index, 1)} aria-label={`Move group ${index + 1} down`}>↓</button>
          <button type="button" disabled={busy} onClick={() => {
            setGroups((items) => items.filter((item) => item.id !== group.id));
            setDirty(true);
          }}>Remove group {index + 1}</button>
        </span>}
      </li>)}</ol>
      {selected.status === "published" && <button className="cb gold" type="button" disabled={busy} onClick={() => void run(async () => {
        accept((await request<FormRevision>("POST", path, {
          baseFormId: selected.id, expectedCurrent: selected.current, title, groups,
        })).data);
        await refreshList();
      })}>Create revision draft</button>}
      {selected.status === "draft" && <>
        <div className="actions">
          <label>Candidate Part <select value={part} disabled={busy} onChange={(event) => {
            setPart(Number(event.target.value));
            setCandidates([]);
            setNext("");
          }}>{[1, 2, 3, 4, 5, 6, 7].map((value) => <option key={value}>{value}</option>)}</select></label>
          <button className="cb" type="button" disabled={busy} onClick={() => loadCandidates()}>Find published groups</button>
          {next && <button className="cb" type="button" disabled={busy} onClick={() => loadCandidates(next)}>Next results</button>}
        </div>
        {candidates.length > 0 && <ul>{candidates.map(({ lessonTitle, ...group }, index) => <li key={`${group.id}@${group.version}:${index}`}>
          {lessonTitle} · {group.format.replaceAll("_", " ")} · {group.questionIds.length} questions
          <button type="button" disabled={busy || groups.some((item) => item.id === group.id)} onClick={() => {
            setGroups((items) => [...items, group]);
            setDirty(true);
          }}>Add group from {lessonTitle}</button>
        </li>)}</ul>}
        <div className="actions">
          <button className="cb" type="button" disabled={busy || !dirty} onClick={() => save(false)}>Save draft</button>
          <button className="cb gold" type="button" disabled={busy || dirty || stale} onClick={() => void run(async () => {
            accept((await request<FormRevision>("POST", `${resource(selected.id)}/publish`, {
              draftRevision: selected.draftRevision, expectedCurrent: selected.expectedCurrent,
            })).data);
            await refreshList();
          })}>Publish revision</button>
        </div>
        {stale && <>
          <StatusBanner kind="warning">The current revision changed. Review it before rebasing your draft.</StatusBanner>
          <button className="cb" type="button" disabled={busy} onClick={() => void run(async () => {
            const latest = (await request<FormRevision>("GET", resource(selected.id))).data;
            if (latest.draftRevision !== selected.draftRevision) {
              setError("This draft was edited elsewhere. Open it again from the revision list to review those changes.");
              setReviewed(undefined);
              return;
            }
            setSelected(latest);
            setReviewed(latest.current ? (await request<FormRevision>("GET", resource(latest.current.id))).data : null);
          })}>Review current revision</button>
          {reviewed !== undefined && <div>
            <p>{reviewed ? `Current version ${reviewed.version} · ${reviewed.title}` : "There is no current published revision."}</p>
            {reviewed?.groups && <ol>{reviewed.groups.map((group) => <li key={group.id}>Part {group.toeicPart} · {group.questionIds.length} questions</li>)}</ol>}
            <button className="cb" type="button" disabled={busy} onClick={() => save(true)}>Rebase draft</button>
          </div>}
        </>}
      </>}
    </div>}
  </section>;
}
