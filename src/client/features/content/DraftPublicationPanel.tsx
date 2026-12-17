import { useCallback, useEffect, useState, type FormEvent } from "react";
import { describeError } from "../../shared/api";
import { Field } from "../../shared/field";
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
  return (
    <section aria-labelledby="draft-publication-heading" className="panel form draft-publication">
      <div className="page-header">
        <h2 id="draft-publication-heading">Teaching, groups and placement</h2>
        <button className="btn btn-small" type="button" disabled={busy} onClick={() => void load()}>
          Refresh draft and locations
        </button>
      </div>
      {error && <StatusBanner kind="error">{error}</StatusBanner>}
      {status && <StatusBanner kind="success">{status}</StatusBanner>}
      {!draft && busy && <p role="status">Loading draft…</p>}
      {draft && (
        <fieldset className="draft-publication-sections" disabled={busy || disabled}>
          <legend className="muted">Draft composition: {draft.composition}</legend>
          <form className="draft-publication-card" aria-labelledby="draft-teaching-heading" onSubmit={(event) => {
            event.preventDefault();
            void save({ teachings: [teaching] });
          }}>
            <h3 id="draft-teaching-heading">Teaching</h3>
            {draft.teachings.length > 0 && (
              <ul className="draft-publication-list">
                {draft.teachings.map((item) => (
                  <li key={item.id}>
                    <div className="inline-actions">
                      <span>{item.title}</span>
                      <button className="btn btn-small" type="button" onClick={() => setTeaching({ ...item })}>
                        Edit teaching
                      </button>
                    </div>
                  </li>
                ))}
              </ul>
            )}
            <div className="grid-2">
              <Field id="draft-teaching-kind" label="Teaching kind">
                <select id="draft-teaching-kind" value={teaching.kind} onChange={(event) => setTeaching({ ...teaching, kind: event.target.value })}>
                  {kinds.map((kind) => <option key={kind} value={kind}>{kind.replaceAll("_", " ")}</option>)}
                </select>
              </Field>
              <Field id="draft-teaching-title" label="Teaching title">
                <input id="draft-teaching-title" required value={teaching.title} onChange={(event) => setTeaching({ ...teaching, title: event.target.value })} />
              </Field>
            </div>
            <Field id="draft-teaching-body" label="Teaching body">
              <textarea id="draft-teaching-body" rows={3} required value={teaching.body} onChange={(event) => setTeaching({ ...teaching, body: event.target.value })} />
            </Field>
            <div className="grid-2">
              <Field id="draft-teaching-position" label="Position">
                <input id="draft-teaching-position" type="number" min={1} required value={teaching.position} onChange={(event) => setTeaching({ ...teaching, position: Number(event.target.value) })} />
              </Field>
              <Field id="draft-teaching-phase" label="Display phase">
                <select id="draft-teaching-phase" value={teaching.displayPhase} onChange={(event) => setTeaching({ ...teaching, displayPhase: event.target.value as TeachingDraft["displayPhase"] })}>
                  <option value="before">Before</option>
                  <option value="after">After</option>
                  <option value="both">Both</option>
                </select>
              </Field>
            </div>
            <div className="actions actions-inline">
              <button className="btn btn-primary" type="submit">{teaching.id ? "Save teaching" : "Add teaching"}</button>
            </div>
          </form>
          <section className="draft-publication-card" aria-labelledby="draft-groups-heading">
            <h3 id="draft-groups-heading">Question groups</h3>
            <p className="field-hint">New media registration is unavailable. Existing resources can still be selected.</p>
            <GroupBuilder part={draft.toeicPart} questions={questions} groups={groups} assets={assets} onChange={setGroups} />
            <div className="actions">
              <button className="btn btn-primary" type="button" disabled={!unsavedGroups} onClick={() => void save({ groups })}>
                Save groups
              </button>
            </div>
          </section>
          <form className="draft-publication-card" aria-labelledby="draft-placement-heading" onSubmit={(event) => void publish(event)}>
            <h3 id="draft-placement-heading">Placement</h3>
            <div className="grid-2">
              <Field id="draft-placement-map" label="Map">
                <select id="draft-placement-map" value={mapId} onChange={(event) => { setMapId(event.target.value); setLocationId(""); }}>
                  <option value="">Choose map</option>
                  {maps.map((map) => <option key={map.id} value={map.id}>{map.title}</option>)}
                </select>
              </Field>
              <Field id="draft-placement-location" label="Training location">
                <select id="draft-placement-location" required value={locationId} onChange={(event) => setLocationId(event.target.value)}>
                  <option value="">Choose location</option>
                  {selectedMap?.locations.map((location) => <option key={location.id} value={location.id}>{location.title}</option>)}
                </select>
              </Field>
            </div>
            {maps.length === 0 && <p className="field-hint">There is no eligible training location. You can keep working on the draft.</p>}
            <div className="actions actions-inline">
              <button className="btn btn-primary" type="submit" disabled={!locationId || unsavedGroups}>Publish to location</button>
            </div>
          </form>
        </fieldset>
      )}
    </section>
  );
}
