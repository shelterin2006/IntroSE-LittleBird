import { useCallback, useEffect, useState } from "react";
import { ApiError, describeError, request } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import type { DraftGroup } from "../content/content-api";

interface FormRef { id: string; version: number }
interface Candidate extends DraftGroup { lessonTitle: string; level: number; questionPosition: number }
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
const slots = [
  { part: 1, level: 2 }, { part: 1, level: 2 }, { part: 2, level: 3 }, { part: 2, level: 3 },
  { part: 3, level: 6 }, { part: 4, level: 6 }, { part: 5, level: 4 }, { part: 5, level: 4 },
  { part: 6, level: 4 }, { part: 7, level: 5 },
];
const editableGroups = (groups: DraftGroup[] = []) => slots.map((slot, index) =>
  groups[index]?.toeicPart === slot.part && groups[index].questionVersion ? groups[index] : null);
const currentRef = (form: FormRef | undefined) => form ? { id: form.id, version: form.version } : null;

export function NexusFormsPage() {
  const [forms, setForms] = useState<FormRevision[]>([]);
  const [selected, setSelected] = useState<FormRevision>();
  const [title, setTitle] = useState("");
  const [groups, setGroups] = useState<(DraftGroup | null)[]>(() => editableGroups());
  const [creating, setCreating] = useState(false);
  const [createAgainst, setCreateAgainst] = useState<FormRef | null>(null);
  const [baseFormId, setBaseFormId] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [conflict, setConflict] = useState(false);
  const [reviewed, setReviewed] = useState<FormRevision | null>();
  const [dirty, setDirty] = useState(false);
  const [activeSlot, setActiveSlot] = useState<number>();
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
    setGroups(editableGroups(form.groups));
    setCreating(false);
    setActiveSlot(undefined);
    setConflict(false);
    setReviewed(undefined);
    setDirty(false);
  }

  function beginDraft(base?: FormRevision) {
    setSelected(undefined);
    setCreating(true);
    setBaseFormId(base?.id);
    setCreateAgainst(base ? base.current : currentRef(forms.find((form) => form.status === "published")));
    setTitle(base?.title ?? "");
    setGroups(editableGroups(base?.groups));
    setActiveSlot(undefined);
    setError("");
    setConflict(false);
  }

  function save(rebase: boolean) {
    if (!groups.every((group) => group !== null) || !title.trim()) return;
    if (creating) {
      void run(async () => {
        const result = await request<FormRevision>("POST", path, {
          title, groups, expectedCurrent: createAgainst, ...(baseFormId ? { baseFormId } : {}),
        });
        accept(result.data);
        await refreshList();
      });
      return;
    }
    if (!selected?.draftRevision) return;
    void run(async () => {
      const result = await request<FormRevision>("PUT", resource(selected.id), {
        title, groups, draftRevision: selected.draftRevision,
        ...(rebase ? { expectedCurrent: currentRef(reviewed ?? undefined) } : {}),
      });
      accept(result.data);
      await refreshList();
    });
  }

  function choose(slot: number, group: DraftGroup | null) {
    setGroups((items) => items.map((item, index) => index === slot ? group : item));
    setActiveSlot(undefined);
    setDirty(true);
  }

  function loadCandidates(index: number, after = "") {
    const slot = slots[index];
    if (!slot) return;
    setActiveSlot(index);
    setCandidates([]);
    setNext("");
    void run(async () => {
      const { part, level } = slot;
      const query = new URLSearchParams({ part: String(part), after });
      const { data } = await request<{ groups: Candidate[]; next?: string }>("GET", `${path}/candidates?${query}`);
      setCandidates(data.groups.filter((candidate) => candidate.level === level));
      setNext(data.next ?? "");
    });
  }

  const stale = selected?.status === "draft" && (conflict || !sameRevision(selected.expectedCurrent, selected.current));
  const editing = creating || selected?.status === "draft";
  const complete = groups.every((group) => group !== null) && Boolean(title.trim());

  return <section className="admin-page">
    <header className="admin-hero">
      <div>
        <p className="admin-eyebrow">ASSESSMENT OPS · NEXUS FORMS</p>
        <h1 className="d d-lg">NEXUS form revisions</h1>
        <p className="admin-lead">Assemble 10-slot diagnostic revisions from published question groups and publish safely.</p>
      </div>
      <div className="inline-actions">
        <button className="cb sm" type="button" disabled={busy} onClick={() => void run(refreshList)}>Refresh list</button>
        <button className="cb gold sm" type="button" disabled={busy || creating} onClick={() => beginDraft()}>New NEXUS draft</button>
      </div>
    </header>
    {error && <StatusBanner kind="error">{error}</StatusBanner>}
    {busy && <p role="status">Loading revision data…</p>}
    <div className="panel">
      {forms.length === 0 && !busy && <p className="muted">No revisions are available.</p>}
      <ul className="admin-revision-list">{forms.map((form) => <li key={form.id}>
        <button className="text-button" type="button" disabled={busy} onClick={() => void run(async () => {
          accept((await request<FormRevision>("GET", resource(form.id))).data);
        })}>{form.title} · v{form.version} · {form.status}</button>
      </li>)}</ul>
    </div>
    {(selected || creating) && <div className="panel vstack">
      <h2>{selected ? `Version ${selected.version} · ${selected.status}` : "New NEXUS draft"}</h2>
      <label>Title <input value={title} disabled={busy || !editing} onChange={(event) => {
        setTitle(event.target.value);
        setDirty(true);
      }} /></label>
      {!editing && <ol>{selected?.groups?.map((group) => <li key={group.questionIds.join(",")}>
        Part {group.toeicPart} · {group.format.replaceAll("_", " ")}
      </li>)}</ol>}
      {selected?.status === "published" && <button className="cb gold" type="button" disabled={busy}
        onClick={() => beginDraft(selected)}>Create revision draft</button>}
      {editing && <>
        <ol className="admin-slot-list">{slots.map(({ part, level }, index) => <li key={index}>
          <div className="status-inline">
            <span>Part {part} · Level {level} {groups[index] && `· ${groups[index].format.replaceAll("_", " ")} · ${groups[index].questionIds[0]}`}</span>
            <button type="button" className="btn btn-small" disabled={busy} onClick={() => loadCandidates(index)}>Choose question for slot {index + 1}</button>
            {groups[index] && <button type="button" className="btn btn-small btn-danger" disabled={busy} onClick={() => choose(index, null)}>Clear slot {index + 1}</button>}
          </div>
        </li>)}</ol>
        {activeSlot !== undefined && <div className="panel">
          <h3>Questions for slot {activeSlot + 1}</h3>
          {!busy && candidates.length === 0 && <p className="muted">No matching questions on this page.</p>}
          <ul className="admin-candidate-list">{candidates.map(({ lessonTitle, level, questionPosition, ...group }) => <li key={group.questionIds[0]}>
            <button type="button" className="btn btn-small" disabled={busy || groups.some((item, index) => index !== activeSlot && item?.id === group.id)}
              onClick={() => choose(activeSlot, group)}>{lessonTitle} · Question {questionPosition} · Level {level}</button>
          </li>)}</ul>
          {next && <button type="button" className="btn btn-small" disabled={busy} onClick={() => loadCandidates(activeSlot, next)}>Next results</button>}
        </div>}
        <div className="actions">
          <button className="cb" type="button" disabled={busy || !complete || (!creating && !dirty)} onClick={() => save(false)}>Save draft</button>
          {selected && <button className="cb gold" type="button" disabled={busy || dirty || stale || !complete} onClick={() => void run(async () => {
            accept((await request<FormRevision>("POST", `${resource(selected.id)}/publish`, {
              draftRevision: selected.draftRevision, expectedCurrent: selected.expectedCurrent,
            })).data);
            await refreshList();
          })}>Publish revision</button>}
        </div>
        {creating && conflict && <button type="button" disabled={busy} onClick={() => void run(async () => {
          const { data } = await request<FormRevision[]>("GET", path);
          const current = data.find((form) => form.status === "published");
          setForms(data);
          setCreateAgainst(currentRef(current));
          setConflict(false);
        })}>Refresh current publication</button>}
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
            <button className="cb" type="button" disabled={busy || !complete} onClick={() => save(true)}>Rebase draft</button>
          </div>}
        </>}
      </>}
    </div>}
  </section>;
}
