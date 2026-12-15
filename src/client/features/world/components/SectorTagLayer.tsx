import type { CSSProperties } from "react";
import { Link } from "react-router";
import { PixelIcon } from "../art/PixelCanvas";
import type { MapDefinition } from "../maps/types";
import { TILE, findServerZone, sectorPath } from "../sectors";
import type { WorldZone } from "../world-api";

export interface SectorStatus {
  total: number;
  completed: number;
}

export interface SectorTagLayerProps {
  mapDef: MapDefinition;
  serverZones: WorldZone[];
  statuses: Map<number, SectorStatus> | null;
  currentPart: number | null;
  gigsUnknown: number[];
}

function tagStyle(x: number, y: number, w: number, neon: string): CSSProperties {
  return { left: (x + w / 2) * TILE, top: y * TILE + 4, ["--neon" as string]: neon };
}

export function SectorTagLayer({
  mapDef,
  serverZones,
  statuses,
  currentPart,
  gigsUnknown,
}: SectorTagLayerProps) {
  const publishedParts = new Set(serverZones.map((zone) => zone.toeicPart));
  const nx = mapDef.nexusLandmark;
  const sim = mapDef.simRoom;

  return (
    <>
      <Link
        className="zone-tag sector-link"
        to="/learn/diagnosis"
        aria-label={`${nx.name}, diagnostic scan`}
        style={tagStyle(nx.x, nx.y, nx.w, nx.neon)}
      >
        <span className="sector-tag">
          {nx.name}
          <span className="chip lv">SCAN</span>
        </span>
      </Link>
      {sim && (
        <Link
          className="zone-tag sector-link"
          to="/vocabulary"
          aria-label={`${sim.name}, Words practice`}
          style={tagStyle(sim.x, sim.y, sim.w, sim.neon)}
        >
          <span className="sector-tag">
            {sim.name}
            <span className="chip lv">WORDS</span>
          </span>
        </Link>
      )}
      {statuses &&
        mapDef.zones
          .filter((zone) => publishedParts.has(zone.part))
          .map((zone) => {
            const status = statuses.get(zone.part) ?? { total: 0, completed: 0 };
            const unknown = gigsUnknown.includes(zone.part);
            const done = status.total > 0 && status.completed === status.total;
            const current = currentPart === zone.part;
            const serverZone = findServerZone(serverZones, zone.slug, zone.part);
            const targetHref =
              mapDef.id === "night-city"
                ? sectorPath(zone.part)
                : sectorPath(zone.part, serverZone?.locationId, mapDef.id);
            const label = `${zone.title}, Part ${zone.part} ${zone.focus}: ${
              unknown
                ? "gig status unavailable"
                : status.total === 0
                  ? "no gigs yet"
                  : `${status.completed} of ${status.total} gigs completed`
            }`;

            return (
              <span key={zone.slug}>
                {current && (
                  <PixelIcon
                    className="marker"
                    name="marker"
                    aria-hidden="true"
                    style={{ left: (zone.x + zone.w / 2) * TILE, top: zone.y * TILE - 40 }}
                  />
                )}
                <Link
                  className={`zone-tag sector-link${status.total === 0 && !unknown ? " is-empty" : ""}`}
                  to={targetHref}
                  aria-label={label}
                  style={tagStyle(zone.x, zone.y, zone.w, zone.neon)}
                >
                  <span className="sector-tag">
                    {zone.title}
                    <span className="chip lv">P{zone.part}</span>
                    {done && <span className="chip done">DONE</span>}
                    {!done && status.total > 0 && (
                      <span className="chip count">
                        {status.completed}/{status.total}
                      </span>
                    )}
                    {unknown && <span className="chip off">GIGS ?</span>}
                    {!unknown && status.total === 0 && <span className="chip off">NO GIGS</span>}
                  </span>
                </Link>
              </span>
            );
          })}
    </>
  );
}
