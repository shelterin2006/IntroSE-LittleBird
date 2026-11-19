import type { CharacterAsset } from "./profile-api";

export function CharacterPicker({ assets, selectedId, onSelect }: {
  assets: CharacterAsset[];
  selectedId: string | null;
  onSelect(id: string | null): void;
}) {
  if (assets.length === 0) return <p className="muted">No reviewed character images are available yet.</p>;
  return (
    <fieldset className="character-picker">
      <legend>Character image</legend>
      <label className={selectedId === null ? "character-card selected" : "character-card"}>
        <input type="radio" name="character" checked={selectedId === null} onChange={() => onSelect(null)} />
        <span className="character-placeholder" aria-hidden="true">—</span><strong>No character</strong>
      </label>
      {assets.map((asset) => (
        <label className={selectedId === asset.id ? "character-card selected" : "character-card"} key={asset.id}>
          <input type="radio" name="character" checked={selectedId === asset.id} onChange={() => onSelect(asset.id)} />
          <img src={asset.imageUrl} alt={asset.altText} width={asset.width} height={asset.height} />
          <strong>{asset.displayName}</strong>
        </label>
      ))}
    </fieldset>
  );
}
