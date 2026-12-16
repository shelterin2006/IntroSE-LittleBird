import { useCallback, useEffect, useState, type FormEvent } from "react";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import {
  getDraftDefinition, patchDraftDefinition, publishLessonRevision, listDraftMedia, listTrainingMaps,
  type DraftDefinition, type DraftGroup, type MediaCandidate, type TeachingDraft, type TrainingMap,
} from "./content-api";
import { GroupBuilder } from "./group-builder";

const kinds = ["vocabulary", "grammar", "tips_tricks", "strategy", "examples"];
function newTeaching(position: number): TeachingDraft {
  return { kind: "grammar", title: "", body: "", position, displayPhase: "before" };
}

export function DraftPublicationPanel({ id, questions, onDraftSaved, onPublished, onPublishError, disabled }: {
  id: string; questions: { id: string; position: number }[]; onDraftSaved: () => Promise<void>; onPublished: () => Promise<void>; onPublishError: (failure: unknown) => void; disabled: boolean;
}) {
  const [draft, setDraft] = useState<DraftDefinition>();
  const [groups, setGroups] = useState<DraftGroup[]>([]);
  const [assets, setAssets] = useState<MediaCandidate[]>([]);
  const [maps, setMaps] = useState<TrainingMap[]>([]);
  const [mapId, setMapId] = useState("");
  const [locationId, setLocationId] = useState("");
  const [teaching, setTeaching] = useState<TeachingDraft>(newTeaching(1));
  const [error, setError] = useState("");
  const [status, setStatus] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setBusy(true);
    setError("");
    try {
      const { data } = await getDraftDefinition(id);
      const [media, locations] = await Promise.all([listDraftMedia(id), listTrainingMaps(data.toeicPart)]);
      setDraft(data);
      setGroups(data.groups);
      setAssets(media.data);
      setMaps(locations.data);
      setMapId(locations.data[0]?.id ?? "");
      setLocationId("");
      setTeaching(newTeaching(Math.max(0, ...data.teachings.map((item) => item.position)) + 1));
    } catch (failure) { setError(describeError(failure)); }
    finally { setBusy(false); }
  }, [id]);
  useEffect(() => { void load(); }, [load]);

  async function save(changes: { groups?: DraftGroup[]; teachings?: TeachingDraft[] }) {
    if (!draft || busy) return;
    setBusy(true);
    setError("");
    setStatus("");
    try {
      const { data } = await patchDraftDefinition(id, draft.revision, changes);
      setDraft(data);
      if (changes.groups) setGroups(data.groups);
      await onDraftSaved();
      if (changes.teachings) setTeaching(newTeaching(Math.max(0, ...data.teachings.map((item) => item.position)) + 1));
      setStatus("Draft saved.");
    } catch (failure) { setError(describeError(failure)); }
    finally { setBusy(false); }
  }

  async function publish(event: FormEvent) {
    event.preventDefault();
    if (!draft || !locationId || !mapId || busy) return;
    setBusy(true);
    setError("");
    try {
      await publishLessonRevision(id, draft.revision, mapId, locationId);
      await onPublished();
    } catch (failure) { setError(describeError(failure)); onPublishError(failure); }
    finally { setBusy(false); }
  }

  const selectedMap = maps.find(({ id }) => id === mapId);
  const unsavedGroups = draft !== undefined && JSON.stringify(groups) !== JSON.stringify(draft.groups);
  return <section aria-labelledby="draft-publication-heading" className="panel">
    <h2 id="draft-publication-heading">Teaching, groups and placement</h2>
    {error && <StatusBanner kind="error">{error}</StatusBanner>}
    {status && <p role="status">{status}</p>}
    <button type="button" disabled={busy} onClick={() => void load()}>Refresh draft and locations</button>
    {!draft && busy && <p role="status">Loading draft...</p>}
    {draft && <fieldset disabled={busy || disabled}>
      <legend>Draft composition: {draft.composition}</legend>
      <ul>{draft.teachings.map((item) => <li key={item.id}>
        <div className="status-inline">
          <span>{item.title}</span>
          <button type="button" onClick={() => setTeaching({ ...item })}>Edit teaching</button>
        </div>
      </li>)}</ul>
      <form className="status-inline" onSubmit={(event) => { event.preventDefault(); void save({ teachings: [teaching] }); }}>
        <label className="inline-actions">Teaching kind <select value={teaching.kind} onChange={(event) => setTeaching({ ...teaching, kind: event.target.value })}>
          {kinds.map((kind) => <option key={kind} value={kind}>{kind.replaceAll("_", " ")}</option>)}
        </select></label>
        <label className="inline-actions">Teaching title <input required value={teaching.title} onChange={(event) => setTeaching({ ...teaching, title: event.target.value })} /></label>
        <label className="inline-actions">Teaching body <textarea required value={teaching.body} onChange={(event) => setTeaching({ ...teaching, body: event.target.value })} /></label>
        <label className="inline-actions">Position <input type="number" min={1} required value={teaching.position} onChange={(event) => setTeaching({ ...teaching, position: Number(event.target.value) })} /></label>
        <label className="inline-actions">Display phase <select value={teaching.displayPhase} onChange={(event) => setTeaching({ ...teaching, displayPhase: event.target.value as TeachingDraft["displayPhase"] })}>
          <option value="before">Before</option><option value="after">After</option><option value="both">Both</option>
        </select></label>
        <button type="submit">{teaching.id ? "Save teaching" : "Add teaching"}</button>
      </form>
      <div className="vstack">
        <GroupBuilder part={draft.toeicPart} questions={questions} groups={groups} assets={assets} onChange={setGroups} />
        <div className="inline-actions"><button type="button" disabled={!unsavedGroups} onClick={() => void save({ groups })}>Save groups</button></div>
      </div>
      <p>New media registration is unavailable. Existing resources can still be selected.</p>
      <form className="status-inline" onSubmit={(event) => void publish(event)}>
        <label className="inline-actions">Map <select value={mapId} onChange={(event) => { setMapId(event.target.value); setLocationId(""); }}>
          <option value="">Choose map</option>
          {maps.map((map) => <option key={map.id} value={map.id}>{map.title}</option>)}
        </select></label>
        <label className="inline-actions">Training location <select required value={locationId} onChange={(event) => setLocationId(event.target.value)}>
          <option value="">Choose location</option>
          {selectedMap?.locations.map((location) => <option key={location.id} value={location.id}>{location.title}</option>)}
        </select></label>
        {maps.length === 0 && <p>There is no eligible training location. You can keep working on the draft.</p>}
        <button type="submit" disabled={!locationId || unsavedGroups}>Publish to location</button>
      </form>
    </fieldset>}
  </section>;
}
