import { useEffect, useState, type FormEvent } from "react";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { CharacterPicker } from "./CharacterPicker";
import { listCharacters, readProfile, updateProfile, type CharacterAsset, type ProfileOverview } from "./profile-api";
import { formatAccuracy, validateEditableProfile } from "./profile-validation";
import { usePrototypeArt } from "../prototype/use-prototype-art";

export function ProfilePage() {
  usePrototypeArt();
  const [profile, setProfile] = useState<ProfileOverview | null>(null);
  const [characters, setCharacters] = useState<CharacterAsset[]>([]);
  const [displayName, setDisplayName] = useState("");
  const [occupation, setOccupation] = useState("");
  const [characterID, setCharacterID] = useState<string | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  async function load() {
    setLoading(true);
    setFailure(null);
    try {
      const [nextProfile, catalog] = await Promise.all([readProfile(), listCharacters()]);
      setProfile(nextProfile);
      setCharacters(catalog);
      setDisplayName(nextProfile.displayName);
      setOccupation(nextProfile.occupation);
      setCharacterID(nextProfile.character?.id ?? null);
    } catch (error) {
      setFailure(describeError(error));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { void load(); }, []);

  async function save(event: FormEvent) {
    event.preventDefault();
    const validation = validateEditableProfile({ displayName, occupation });
    setErrors(validation);
    if (Object.keys(validation).length || !profile) return;
    setSaving(true); setSaved(false); setFailure(null);
    try {
      const next = await updateProfile({
        displayName: displayName.trim(), occupation: occupation.trim(),
        characterAssetId: characterID, expectedVersion: profile.profileVersion,
      });
      setProfile(next); setSaved(true);
    } catch (error) {
      if (error instanceof ApiError && error.code === "PROFILE_VERSION_CONFLICT") {
        setFailure("Your profile changed in another session. Reload before saving again.");
      } else {
        setFailure(describeError(error));
      }
    } finally { setSaving(false); }
  }

  if (loading) return <StatusBanner kind="info">Loading profile…</StatusBanner>;
  if (!profile) return <StatusBanner kind="error"><p>{failure ?? "Profile is unavailable."}</p><button className="btn" onClick={() => void load()}>Retry</button></StatusBanner>;
  const diagnostic = profile.diagnostic;

  return (
    <section className="profile-page">
      <header className="hero-sheet-header"><div className="panel-ornate"><canvas data-person="dung" data-scale="7" /></div><div><p className="xs gold">Hero sheet · server profile</p><h1 className="d d-lg">{profile.displayName || "Your profile"}</h1><p>Your goals and diagnostic evidence come from their authoritative Little Bird records.</p></div></header>
      {failure && <StatusBanner kind="error">{failure}</StatusBanner>}
      {saved && <StatusBanner kind="success">Profile saved.</StatusBanner>}
      <div className="profile-layout">
        <form className="panel form" onSubmit={(event) => void save(event)}>
          <h2>Profile details</h2>
          <div className="field"><label htmlFor="display-name">Display name</label><input id="display-name" value={displayName} onChange={(e) => setDisplayName(e.target.value)} aria-invalid={Boolean(errors.displayName)} />{errors.displayName && <p className="field-error">{errors.displayName}</p>}</div>
          <div className="field"><label htmlFor="occupation">Occupation</label><input id="occupation" value={occupation} onChange={(e) => setOccupation(e.target.value)} aria-invalid={Boolean(errors.occupation)} />{errors.occupation && <p className="field-error">{errors.occupation}</p>}</div>
          <CharacterPicker assets={characters} selectedId={characterID} onSelect={setCharacterID} />
          <button className="btn btn-primary" type="submit" disabled={saving}>{saving ? "Saving…" : "Save profile"}</button>
        </form>
        <div>
          <section className="panel"><h2>Study goals</h2>{profile.goals ? <dl className="profile-stats"><div><dt>Target score</dt><dd>{profile.goals.targetScore}</dd></div><div><dt>Daily study</dt><dd>{profile.goals.dailyStudyMinutes} min</dd></div><div><dt>Motivation</dt><dd>{profile.goals.learningMotivation.replaceAll("_", " ")}</dd></div></dl> : <p className="muted">Onboarding goals have not been set.</p>}</section>
          <section className="panel"><h2>Diagnostic result</h2>{diagnostic.status === "submitted" ? <><dl className="profile-stats"><div><dt>Accuracy</dt><dd>{formatAccuracy(diagnostic.accuracy)}</dd></div><div><dt>Correct</dt><dd>{diagnostic.correctCount}/{diagnostic.totalCount}</dd></div><div><dt>Starting stage</dt><dd>{diagnostic.startingStage}</dd></div></dl><h3>By skill</h3><ul>{diagnostic.skillResults.map((skill) => <li key={skill.skill}><strong>{skill.skill}</strong>: {skill.correctCount}/{skill.totalCount} ({formatAccuracy(skill.accuracy)})</li>)}</ul><p className="mono muted">Scoring: {diagnostic.scoringVersion}</p></> : <p className="muted">No completed diagnostic test yet.</p>}</section>
        </div>
      </div>
    </section>
  );
}
