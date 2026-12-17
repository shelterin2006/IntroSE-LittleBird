import { useEffect, useState, type FormEvent } from "react";
import { Link } from "react-router";
import { ApiError, describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import { CharacterPicker } from "./CharacterPicker";
import { StudyRecommendations } from "./StudyRecommendations";
import { listCharacters, readProfile, updateProfile, type CharacterAsset, type ProfileOverview } from "./profile-api";
import { formatAccuracy, validateEditableProfile } from "./profile-validation";
import { CharacterPortrait, PixelIcon } from "../world/art/PixelCanvas";
import { readProgress, type LearnerProgress, type PartProgress } from "../world/progress-api";
import { SECTORS, sectorPath } from "../world/sectors";
import { districtProgress, readWorldState, type WorldMapState, type WorldState } from "../world/world-api";

function mapPath(map: WorldMapState): string {
  return `/learn/map/${encodeURIComponent(map.id)}`;
}

/** Each chip links to its Part's building in the learner's current district. */
function ChipRow({ part, district }: { part: PartProgress; district: WorldMapState | undefined }) {
  const sector = SECTORS.find((item) => item.part === part.toeicPart)!;
  const installed = part.chipInstalled ?? (part.accuracy !== null);
  const zone = district?.zones?.find((item) => item.toeicPart === part.toeicPart);
  const link = zone && district && district.id !== "night-city"
    ? sectorPath(part.toeicPart, zone.locationId, district.id)
    : sectorPath(part.toeicPart);
  return (
    <li className="chip-row">
      <span className={installed ? "" : "locked-badge"}><PixelIcon name={sector.chipArt} aria-hidden="true" /></span>
      <div className="chip-row-body">
        <div className="hstack sm">
          <b>{sector.chip}</b><span className="mute">P{part.toeicPart}</span>
          <span className="spacer" />
          <span className={installed ? "" : "mute"}>{part.accuracy !== null ? `${part.accuracy}% · ${part.correctCount}/${part.totalCount}` : "no data yet"}</span>
        </div>
        <div className={`meter ${part.skill === "listening" ? "cyan" : "purple"} mt-1`} role="meter" aria-label={`Part ${part.toeicPart} accuracy`}
          aria-valuemin={0} aria-valuemax={100} aria-valuenow={part.accuracy ?? 0}><i style={{ width: `${part.accuracy ?? 0}%` }} /></div>
        <Link className="chip-row-link" to={link}>{zone?.name ?? sector.name} · {sector.focus}</Link>
      </div>
    </li>
  );
}

/** Where the learner's level has taken them on the world map, and what the next level opens. */
function DistrictCard({ world }: { world: WorldState }) {
  const { current, next, unlocked } = districtProgress(world);
  return (
    <section className="card" aria-labelledby="district-heading">
      <h2 className="hud-h" id="district-heading"><PixelIcon name="tower" aria-hidden="true" />World map</h2>
      <dl className="hero-stats">
        <div><dt>Current district</dt><dd>{current ? `${current.name} · Lv${current.requiredLevel}` : "None open"}</dd></div>
        <div><dt>Districts open</dt><dd>{unlocked} / {world.maps.length}</dd></div>
        <div><dt>Next unlock</dt><dd>{next ? `${next.name} · Lv${next.requiredLevel}` : "Every district is open"}</dd></div>
      </dl>
      {current && <Link className="cb sm" to={mapPath(current)}>Enter {current.name}</Link>}
    </section>
  );
}

export function ProfilePage() {
  const [profile, setProfile] = useState<ProfileOverview | null>(null);
  const [progress, setProgress] = useState<LearnerProgress | null>(null);
  const [world, setWorld] = useState<WorldState | null>(null);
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
      // The map summary is optional: the hero sheet still loads if the world catalogue is down.
      const [nextProfile, catalog, nextProgress, nextWorld] = await Promise.all([
        readProfile(), listCharacters(), readProgress(), readWorldState().catch(() => null),
      ]);
      setProfile(nextProfile);
      setCharacters(catalog);
      setProgress(nextProgress);
      setWorld(nextWorld);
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

  if (loading) return <WorldLoadingScreen label="Loading profile…" />;
  if (!profile || !progress) return <StatusBanner kind="error"><p>{failure ?? "Profile is unavailable."}</p><button className="btn" onClick={() => void load()}>Retry</button></StatusBanner>;
  const diagnostic = profile.nexusDiagnostic;
  const { parts, totalExp, level, levelName, levelMinExp, nextLevelExp, skills } = progress;
  const levelProgress = totalExp - levelMinExp;
  const levelSpan = nextLevelExp === null ? null : nextLevelExp - levelMinExp;
  const graded = parts.reduce((sum, part) => sum + part.totalCount, 0);
  const correct = parts.reduce((sum, part) => sum + part.correctCount, 0);
  const installed = parts.filter((part) => part.chipInstalled ?? (part.accuracy !== null)).length;
  const district = world ? districtProgress(world).current : undefined;

  return (
    <section className="hero-sheet" aria-labelledby="hero-heading">
      {failure && <StatusBanner kind="error">{failure}</StatusBanner>}
      {saved && <StatusBanner kind="success">Dossier synced.</StatusBanner>}
      <div className="hero-grid">
        <article className="card hero-identity">
          <div className="hero-portrait"><CharacterPortrait who="dung" scale={7} aria-hidden="true" /></div>
          <h1 className="d-lg center" id="hero-heading">{profile.displayName || "New Arrival"}</h1>
          <p className="center gold"><strong>Lv{level} · {levelName}</strong></p>
          <p className="center">{totalExp} EXP</p>
          {levelSpan === null ? <p className="sm mute center">Maximum level reached</p> : <>
            <div className="meter green" role="progressbar" aria-label="EXP toward next level"
              aria-valuemin={0} aria-valuemax={levelSpan} aria-valuenow={levelProgress}>
              <i style={{ width: `${(levelProgress / levelSpan) * 100}%` }} />
            </div>
            <p className="sm mute center">{levelProgress} / {levelSpan} EXP toward Lv{level + 1}</p>
          </>}
          <p className="center"><span className="pill gold">{profile.goals ? `Target ${profile.goals.targetScore}` : "Pact not signed"}</span></p>
          <dl className="hero-stats">
            <div><dt>Graded answers</dt><dd>{graded}</dd></div>
            <div><dt>Overall accuracy</dt><dd>{graded ? `${Math.round((correct / graded) * 10000) / 100}%` : "—"}</dd></div>
            <div><dt>Chips installed</dt><dd>{installed} / 7</dd></div>
            {profile.goals && <div><dt>Daily study</dt><dd>{profile.goals.dailyStudyMinutes} min</dd></div>}
          </dl>
          {!profile.goals && <Link className="cb gold wide mt-2" to="/learn/onboarding">Sign the pact</Link>}
        </article>
        <article className="card hero-chips" aria-labelledby="chips-heading">
          <h2 className="hud-h" id="chips-heading">Cyberware chips · TOEIC parts</h2>
          <p className="sm mute">Each chip tracks every graded answer for its part across your gigs and scans.</p>
          <dl className="profile-stats" aria-label="Cumulative skill accuracy">
            {skills.map(({ skill, accuracy, correctCount, totalCount }) => (
              <div key={skill}><dt>{skill === "listening" ? "Listening" : "Reading"}</dt>
                <dd>{accuracy === null ? "Not assessed" : `${accuracy}% · ${correctCount}/${totalCount}`}</dd>
              </div>
            ))}
          </dl>
          <ul className="chip-list">{parts.map((part) => <ChipRow key={part.toeicPart} part={part} district={district} />)}</ul>
        </article>
        <div className="vstack hero-side">
          {world && <DistrictCard world={world} />}
          <StudyRecommendations goalsUpdatedAt={profile.goals?.updatedAt ?? null} />
          <section className="card" aria-labelledby="diagnostic-heading">
            <h2 className="hud-h" id="diagnostic-heading"><PixelIcon name="tower" aria-hidden="true" />NEXUS rating</h2>
            {diagnostic?.status === "submitted"
              ? <><dl className="profile-stats"><div><dt>Accuracy</dt><dd>{formatAccuracy(diagnostic.accuracy)}</dd></div><div><dt>Correct</dt><dd>{diagnostic.correctCount}/{diagnostic.totalCount}</dd></div><div><dt>Starting stage</dt><dd>{diagnostic.startingStage}</dd></div></dl><ul>{diagnostic.skillResults.map((skill) => <li key={skill.skill}><strong>{skill.skill}</strong>: {skill.correctCount}/{skill.totalCount} ({formatAccuracy(skill.accuracy)})</li>)}</ul><p className="mono muted">Scoring: {diagnostic.scoringVersion}</p></>
              : <><p className="muted">No completed diagnostic test yet.</p><Link className="cb sm" to="/learn/diagnosis">Open NEXUS Scan</Link></>}
          </section>
          <form className="card form" onSubmit={(event) => void save(event)} aria-labelledby="profile-form-heading">
            <h2 className="hud-h" id="profile-form-heading">Hero Dossier</h2>
            <div className="field"><label htmlFor="display-name">Display name</label><input id="display-name" value={displayName} onChange={(e) => setDisplayName(e.target.value)} aria-invalid={Boolean(errors.displayName)} />{errors.displayName && <p className="field-error">{errors.displayName}</p>}</div>
            <div className="field"><label htmlFor="occupation">Occupation</label><input id="occupation" value={occupation} onChange={(e) => setOccupation(e.target.value)} aria-invalid={Boolean(errors.occupation)} />{errors.occupation && <p className="field-error">{errors.occupation}</p>}</div>
            <CharacterPicker assets={characters} selectedId={characterID} onSelect={setCharacterID} />
            <button className="cb gold" type="submit" disabled={saving}>{saving ? "Syncing…" : "Sync Dossier"}</button>
          </form>
        </div>
      </div>
    </section>
  );
}
