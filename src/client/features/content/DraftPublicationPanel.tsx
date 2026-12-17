import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { describeError } from "../../shared/api";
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

export function DraftPublicationPanel({ id, questions, onDraftSaved, onPublished, onPublishError, disabled }: {
  id: string; questions: { id: string; position: number }[]; onDraftSaved: (message?: string) => Promise<void>; onPublished: () => Promise<void>; onPublishError: (failure: unknown) => void; disabled: boolean;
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
  return <section aria-labelledby="draft-publication-heading" className="panel">
    <h2 id="draft-publication-heading">Teaching, groups and placement</h2>
    {error && <StatusBanner kind="error">{error}</StatusBanner>}
    <button type="button" disabled={busy || uploading} onClick={() => void load()}>Refresh draft and locations</button>
    {!draft && busy && <p role="status">Loading draft...</p>}
    {draft && <fieldset disabled={busy || uploading || disabled}>
      <legend>Draft composition: {draft.composition}</legend>
      <ul>{draft.teachings.map((item) => <li key={item.id}>
        <div className="status-inline">
          <span>{item.title}</span>
          <button type="button" onClick={() => setTeaching({ ...item })}>Edit teaching</button>
          {item.id && <button type="button" onClick={() => void removeTeaching(item)}>Delete teaching</button>}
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
      {uploadRoles.length > 0 && (
        <form onSubmit={(event) => void handleUploadMedia(event)}>
          <fieldset className="status-inline">
            <legend>Upload new media</legend>
            {uploadError && <StatusBanner kind="error">{uploadError}</StatusBanner>}
            {uploadStatus && <p role="status">{uploadStatus}</p>}
            <label className="inline-actions">
              Media role{" "}
              <select
                value={uploadRole}
                onChange={(event) => {
                  setUploadRole(event.target.value as MediaUploadRole);
                  setUploadError("");
                  setUploadStatus("");
                }}
              >
                {uploadRoles.map((role) => (
                  <option key={role} value={role}>{ROLE_LABELS[role]}</option>
                ))}
              </select>
            </label>
            <label className="inline-actions">
              Media file{" "}
              <input
                ref={fileInputRef}
                type="file"
                accept={acceptForRole(uploadRole)}
                onChange={(event) => {
                  setUploadFile(event.target.files?.[0] ?? null);
                  setUploadError("");
                  setUploadStatus("");
                }}
              />
            </label>
            <label className="inline-actions">
              Media description{" "}
              <input
                value={uploadDescription}
                onChange={(event) => setUploadDescription(event.target.value)}
                placeholder="Optional label"
              />
            </label>
            <button type="submit" disabled={!uploadFile || uploading}>
              {uploading ? "Uploading…" : "Upload media"}
            </button>
          </fieldset>
        </form>
      )}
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
