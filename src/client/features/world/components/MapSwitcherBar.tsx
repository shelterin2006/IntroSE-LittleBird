import { MAP_DEFINITIONS, getMapDefinition } from "../maps/registry";
import type { MapDefinition } from "../maps/types";
import type { WorldState } from "../world-api";

export interface MapSwitcherBarProps {
  world: WorldState;
  activeMap: MapDefinition;
  totalExp: number;
  onSelectMap: (mapId: string) => void;
  onOpenAtlas: () => void;
}

export function MapSwitcherBar({
  world,
  activeMap,
  totalExp,
  onSelectMap,
  onOpenAtlas,
}: MapSwitcherBarProps) {
  const unlockedIds = new Set(world.maps.filter((m) => m.unlocked).map((m) => m.id));
  const unlockedDefs = MAP_DEFINITIONS.filter((def) => unlockedIds.has(def.id));
  const activeIdx = unlockedDefs.findIndex((def) => def.id === activeMap.id);
  const prevMap = activeIdx > 0 ? unlockedDefs[activeIdx - 1] : undefined;
  const nextMap =
    activeIdx >= 0 && activeIdx < unlockedDefs.length - 1 ? unlockedDefs[activeIdx + 1] : undefined;

  const nextLockedServer = world.maps.find((m) => !m.unlocked);
  const nextLockedDef = nextLockedServer ? getMapDefinition(nextLockedServer.id) : undefined;
  const nextMinExp = nextLockedDef?.minExp;
  const progressPct =
    nextMinExp && nextMinExp > 0
      ? Math.min(100, Math.max(0, Math.round((totalExp / nextMinExp) * 100)))
      : 100;

  return (
    <div className="map-switcher-bar hud-glass" role="region" aria-label="District switcher">
      <div className="map-switcher-controls">
        <button
          type="button"
          className="cb sm"
          aria-label="Previous unlocked map"
          title={prevMap ? `Previous unlocked map: ${prevMap.name} (Lv ${prevMap.requiredLevel})` : "No previous unlocked map"}
          disabled={!prevMap}
          onClick={() => prevMap && onSelectMap(prevMap.id)}
        >
          &lsaquo;
        </button>
        <div className="map-switcher-badge">
          <span className="pill gold">LV {activeMap.requiredLevel}</span>
          <span className="map-switcher-title">
            {activeMap.name} · {activeMap.rankName}
          </span>
        </div>
        <button
          type="button"
          className="cb sm"
          aria-label="Next unlocked map"
          title={nextMap ? `Next unlocked map: ${nextMap.name} (Lv ${nextMap.requiredLevel})` : "No next unlocked map"}
          disabled={!nextMap}
          onClick={() => nextMap && onSelectMap(nextMap.id)}
        >
          &rsaquo;
        </button>
      </div>

      <div className="map-switcher-xp">
        <div className="map-switcher-xp-row">
          {nextLockedServer ? (
            <>
              <span className="map-switcher-xp-label">
                NEXT UNLOCK:{" "}
                <strong>{`LV ${nextLockedServer.requiredLevel} · ${nextLockedServer.name}`}</strong>
              </span>
              <span className="map-switcher-xp-count">
                {nextMinExp !== undefined ? `${totalExp} / ${nextMinExp} XP` : `${totalExp} XP`}
              </span>
            </>
          ) : (
            <>
              <span className="map-switcher-xp-label">
                <strong>ALL 10 DISTRICTS UNLOCKED</strong>
              </span>
              <span className="map-switcher-xp-count">{totalExp} XP</span>
            </>
          )}
        </div>
        <div className="meter green">
          <i style={{ width: `${progressPct}%` }} />
        </div>
      </div>

      <button type="button" className="cb gold sm" onClick={onOpenAtlas}>
        World Atlas (10 Maps)
      </button>
    </div>
  );
}
