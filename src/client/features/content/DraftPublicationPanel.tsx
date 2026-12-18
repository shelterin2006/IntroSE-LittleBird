import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { describeError } from "../../shared/api";
import { Field } from "../../shared/field";
import { StatusBanner } from "../../shared/status-banner";
import {
  deleteTeaching, getDraftDefinition, patchDraftDefinition, publishLessonRevision, listDraftMedia, listTrainingMaps, uploadDraftMedia,
  type DraftDefinition, type DraftGroup, type MediaCandidate, type TeachingDraft, type TrainingMap,
} from "./content-api";
import { GroupBuilder } from "./group-builder";
import type { MediaUploadRole } from "./types";

const kinds = ["vocabulary", "grammar", "tips_tricks", "strategy", "examples"];
const ROLE_LABELS: Record<MediaUploadRole, string> = {
  photo: "Photo (PNG, JPEG, WebP)",
  audio: "Audio (MP3, WAV, OGG, M4A)",
  graphic: "Graphic (PNG, JPEG, WebP)",
};

function allowedUploadRoles(toeicPart: number): MediaUploadRole[] {
  switch (toeicPart) {
    case 1:
      return ["photo", "audio"];
    case 2:
      return ["audio"];
    case 3:
    case 4:
      return ["audio", "graphic"];
    default:
      return [];
  }
}

function acceptForRole(role: MediaUploadRole): string {
  return role === "audio"
    ? "audio/mpeg,audio/wav,audio/ogg,audio/mp4,.mp3,.wav,.ogg,.m4a"
    : "image/png,image/jpeg,image/webp,.png,.jpg,.jpeg,.webp";
}

function newTeaching(position: number): TeachingDraft {
  return { kind: "grammar", title: "", body: "", position, displayPhase: "before" };
}

export function DraftPublicationPanel({ id, questions, onDraftSaved, onPublished, onPublishError, disabled, activeSection = "all" }: {
  id: string;
  questions: { id: string; position: number }[];
  onDraftSaved: (message?: string) => Promise<void>;
  onPublished: () => Promise<void>;
  onPublishError: (failure: unknown) => void;
  disabled: boolean;
  activeSection?: "all" | "teaching-media" | "groups-publish";
}) {
  const [draft, setDraft] = useState<DraftDefinition>();
  const [groups, setGroups] = useState<DraftGroup[]>([]);
  const [assets, setAssets] = useState<MediaCandidate[]>([]);
  const [maps, setMaps] = useState<TrainingMap[]>([]);
  const [mapId, setMapId] = useState("");
  const [locationId, setLocationId] = useState("");
  const [teaching, setTeaching] = useState<TeachingDraft>(newTeaching(1));
  const [uploadRole, setUploadRole] = useState<MediaUploadRole>("photo");
  const [uploadFile, setUploadFile] = useState<File | null>(null);
  const [uploadDescription, setUploadDescription] = useState("");
  const [uploadError, setUploadError] = useState("");
  const [uploadStatus, setUploadStatus] = useState("");
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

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
      const roles = allowedUploadRoles(data.toeicPart);
      if (roles.length > 0) {
        setUploadRole((current) => (roles.includes(current) ? current : roles[0]!));
      }
    } catch (failure) { setError(describeError(failure)); }
    finally { setBusy(false); }
  }, [id]);
  useEffect(() => { void load(); }, [load]);

  async function save(changes: { groups?: DraftGroup[]; teachings?: TeachingDraft[] }) {
    if (!draft || busy) return;
    setBusy(true);
    setError("");
    try {
      const { data } = await patchDraftDefinition(id, draft.revision, changes);
      setDraft(data);
      if (changes.groups) setGroups(data.groups);
      if (changes.teachings) setTeaching(newTeaching(Math.max(0, ...data.teachings.map((item) => item.position)) + 1));
      await onDraftSaved("Draft saved.");
    } catch (failure) { setError(describeError(failure)); }
    finally { setBusy(false); }
  }

  async function removeTeaching(item: TeachingDraft) {
    if (!draft || !item.id || busy) return;
    if (!window.confirm(`Delete teaching "${item.title}"?`)) return;
    setBusy(true);
    setError("");
    try {
      await deleteTeaching(id, item.id, draft.revision);
      if (teaching.id === item.id) {
        const remaining = draft.teachings.filter((entry) => entry.id !== item.id);
        setTeaching(newTeaching(Math.max(0, ...remaining.map((entry) => entry.position)) + 1));
      }
      await onDraftSaved("Teaching deleted.");
    } catch (failure) { setError(describeError(failure)); }
    finally { setBusy(false); }
  }

  async function handleUploadMedia(event: FormEvent) {
    event.preventDefault();
    if (!draft || !uploadFile || uploading || busy) return;
    setUploading(true);
    setUploadError("");
    setUploadStatus("");
    try {
      const { data: uploaded } = await uploadDraftMedia(id, uploadFile, uploadRole, uploadDescription);
      setAssets((current) => {
        const exists = current.some((item) => item.id === uploaded.id && item.version === uploaded.version);
        return exists ? current : [...current, uploaded];
      });
      setUploadFile(null);
      setUploadDescription("");
      if (fileInputRef.current) fileInputRef.current.value = "";
      setUploadStatus("Media uploaded. Select it under Existing resource.");
    } catch (failure) {
      setUploadError(describeError(failure));
    } finally {
      setUploading(false);
    }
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
  const uploadRoles = draft ? allowedUploadRoles(draft.toeicPart) : [];
  const showTeachingMedia = activeSection === "all" || activeSection === "teaching-media";
  const showGroupsPublish = activeSection === "all" || activeSection === "groups-publish";
  return (
    <section aria-labelledby="draft-publication-heading" className="panel form draft-publication">
      <div className="page-header">
        <h2 id="draft-publication-heading">
          {activeSection === "teaching-media"
            ? "Teaching & media"
            : activeSection === "groups-publish"
              ? "Question groups & placement"
              : "Teaching, groups and placement"}
        </h2>
        <button className="btn btn-small" type="button" disabled={busy || uploading} onClick={() => void load()}>
          Refresh draft and locations
        </button>
      </div>
      {error && <StatusBanner kind="error">{error}</StatusBanner>}
      {!draft && busy && <p role="status">Loading draft…</p>}
      {draft && (
        <fieldset className="draft-publication-sections" disabled={busy || uploading || disabled}>
          <legend className="muted">Draft composition: {draft.composition}</legend>
          <form className={`draft-publication-card${showTeachingMedia ? "" : " authoring-step-hidden"}`} aria-labelledby="draft-teaching-heading" onSubmit={(event) => {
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
                      {item.id && (
                        <button className="btn btn-small btn-danger" type="button" onClick={() => void removeTeaching(item)}>
                          Delete teaching
                        </button>
                      )}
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
          {uploadRoles.length > 0 && (
            <form className={`draft-publication-card${showTeachingMedia ? "" : " authoring-step-hidden"}`} aria-labelledby="draft-upload-heading" onSubmit={(event) => void handleUploadMedia(event)}>
              <h3 id="draft-upload-heading">Upload new media</h3>
              {uploadError && <StatusBanner kind="error">{uploadError}</StatusBanner>}
              {uploadStatus && <StatusBanner kind="success">{uploadStatus}</StatusBanner>}
              <div className="grid-2">
                <Field id="draft-media-role" label="Media role">
                  <select id="draft-media-role" value={uploadRole} onChange={(event) => {
                    setUploadRole(event.target.value as MediaUploadRole);
                    setUploadError("");
                    setUploadStatus("");
                  }}>
                    {uploadRoles.map((role) => <option key={role} value={role}>{ROLE_LABELS[role]}</option>)}
                  </select>
                </Field>
                <Field id="draft-media-file" label="Media file">
                  <input id="draft-media-file" ref={fileInputRef} type="file" accept={acceptForRole(uploadRole)} onChange={(event) => {
                    setUploadFile(event.target.files?.[0] ?? null);
                    setUploadError("");
                    setUploadStatus("");
                  }} />
                </Field>
              </div>
              <Field id="draft-media-description" label="Media description">
                <input id="draft-media-description" value={uploadDescription} onChange={(event) => setUploadDescription(event.target.value)} placeholder="Optional label" />
              </Field>
              <div className="actions actions-inline">
                <button className="btn btn-primary" type="submit" disabled={!uploadFile || uploading}>
                  {uploading ? "Uploading…" : "Upload media"}
                </button>
              </div>
            </form>
          )}
          <section className={`draft-publication-card${showGroupsPublish ? "" : " authoring-step-hidden"}`} aria-labelledby="draft-groups-heading">
            <h3 id="draft-groups-heading">Question groups</h3>
            <GroupBuilder part={draft.toeicPart} questions={questions} groups={groups} assets={assets} onChange={setGroups} />
            <div className="actions">
              <button className="btn btn-primary" type="button" disabled={!unsavedGroups} onClick={() => void save({ groups })}>
                Save groups
              </button>
            </div>
          </section>
          <form className={`draft-publication-card${showGroupsPublish ? "" : " authoring-step-hidden"}`} aria-labelledby="draft-placement-heading" onSubmit={(event) => void publish(event)}>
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
