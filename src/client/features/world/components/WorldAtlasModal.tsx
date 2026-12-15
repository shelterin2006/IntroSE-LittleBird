import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties } from "react";
import { ART_H, ART_W } from "../art/palette";
import { buildLayoutGeometry } from "../maps/layout-archetypes";
import { MAP_DEFINITIONS } from "../maps/registry";
import type { MapDefinition, SurfaceKind } from "../maps/types";
import type { WorldState } from "../world-api";

export interface WorldAtlasModalProps {
  open: boolean;
  world: WorldState;
  activeMapId: string;
  learnerLevel: number;
  levelName: string;
  totalExp: number;
  activeMapCompletedGigs: number;
  activeMapTotalGigs: number;
  onEnterMap: (mapId: string) => void;
  onLockedAttempt: (map: MapDefinition) => void;
  onClose: () => void;
}

const HAZARD_SURFACES = new Set<SurfaceKind>([
  "water",
  "rail",
  "track",
  "cloud-void",
  "pool",
  "star-void",
  "pit",
  "obstacle",
  "monolith",
  "rooftop",
]);

function signedOffset(idx: number, center: number, total: number): number {
  let d = (idx - center) % total;
  if (d > total / 2) d -= total;
  if (d < -total / 2) d += total;
  return d;
}

function cardTransformStyle(d: number): CSSProperties {
  const absD = Math.abs(d);
  if (d === 0) {
    return {
      transform: "translateX(0px) translateZ(36px) rotateY(0deg) scale(1)",
      opacity: 1,
      filter: "none",
      zIndex: 25,
      pointerEvents: "auto",
    };
  }
  if (absD === 1) {
    return {
      transform: `translateX(${d * 224}px) translateZ(-70px) rotateY(${-d * 28}deg) scale(0.82)`,
      opacity: 0.84,
      filter: "brightness(0.76)",
      zIndex: 15,
      pointerEvents: "auto",
    };
  }
  if (absD === 2) {
    return {
      transform: `translateX(${d * 174}px) translateZ(-175px) rotateY(${-d * 21}deg) scale(0.66)`,
      opacity: 0.52,
      filter: "brightness(0.55)",
      zIndex: 8,
      pointerEvents: "auto",
    };
  }
  const dir = d > 0 ? 1 : -1;
  return {
    transform: `translateX(${dir * 460}px) translateZ(-260px) rotateY(${-dir * 52}deg) scale(0.52)`,
    opacity: 0,
    filter: "brightness(0.4)",
    zIndex: 1,
    pointerEvents: "none",
  };
}

function DistrictSchematic({ mapDef }: { mapDef: MapDefinition }) {
  const geom = useMemo(() => buildLayoutGeometry(mapDef), [mapDef]);

  return (
    <svg
      viewBox={`0 0 ${ART_W} ${ART_H}`}
      width="100%"
      height="120"
      shapeRendering="crispEdges"
      aria-hidden="true"
    >
      <rect width={ART_W} height={ART_H} fill={mapDef.palette.bg} />
      {geom.surfaces.map((s, idx) => {
        const fill = s.walkable
          ? mapDef.palette.surface
          : HAZARD_SURFACES.has(s.kind)
            ? mapDef.palette.hazard
            : mapDef.palette.sky;
        return (
          <rect
            key={`${s.label ?? s.kind}-${idx}`}
            x={s.x}
            y={s.y}
            width={s.w}
            height={s.h}
            fill={fill}
            opacity={s.walkable ? 0.95 : 0.72}
          />
        );
      })}
      {geom.buildingSlots.map((slot) => {
        const h = slot.bot - slot.top;
        const label = slot.kind === "nexus" ? "NX" : slot.kind === "simroom" ? "SIM" : `P${slot.part ?? ""}`;
        return (
          <g key={slot.id}>
            <rect
              x={slot.x}
              y={slot.top}
              width={slot.w}
              height={h}
              fill={mapDef.palette.wall}
              stroke={slot.neon}
              strokeWidth={3}
            />
            <text
              x={slot.x + slot.w / 2}
              y={slot.top + h / 2 + 6}
              textAnchor="middle"
              fill={slot.neon}
              fontSize="18"
              fontFamily="VT323, monospace"
            >
              {label}
            </text>
          </g>
        );
      })}
      <rect
        x={mapDef.spawn[0] - 5}
        y={mapDef.spawn[1] - 5}
        width={10}
        height={10}
        fill="#fcee0a"
      />
    </svg>
  );
}

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

function releaseDragCapture(target: HTMLElement, pointerId: number) {
  if (
    typeof target.releasePointerCapture === "function" &&
    typeof target.hasPointerCapture === "function" &&
    target.hasPointerCapture(pointerId)
  ) {
    try {
      target.releasePointerCapture(pointerId);
    } catch {
      // Ignore synthetic events without an active browser pointer.
    }
  }
}

export function WorldAtlasModal({
  open,
  world,
  activeMapId,
  learnerLevel,
  levelName,
  totalExp,
  activeMapCompletedGigs,
  activeMapTotalGigs,
  onEnterMap,
  onLockedAttempt,
  onClose,
}: WorldAtlasModalProps) {
  const initialIndex = Math.max(
    0,
    MAP_DEFINITIONS.findIndex((m) => m.id === activeMapId),
  );
  const [focusedIndex, setFocusedIndex] = useState(initialIndex);
  const dialogRef = useRef<HTMLElement>(null);
  const closeButtonRef = useRef<HTMLButtonElement>(null);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const stageRef = useRef<HTMLDivElement>(null);
  const dragStartX = useRef<number | null>(null);
  const wheelLock = useRef(0);

  useEffect(() => {
    if (open) {
      const idx = MAP_DEFINITIONS.findIndex((m) => m.id === activeMapId);
      setFocusedIndex(idx >= 0 ? idx : 0);
    }
  }, [open, activeMapId]);

  useEffect(() => {
    if (!open) return;
    previousFocusRef.current =
      document.activeElement instanceof HTMLElement ? document.activeElement : null;
    closeButtonRef.current?.focus();
    return () => {
      dragStartX.current = null;
      const target = previousFocusRef.current;
      previousFocusRef.current = null;
      if (target && target.isConnected) {
        target.focus();
      }
    };
  }, [open]);

  const setActive = useCallback((nextIdx: number) => {
    const total = MAP_DEFINITIONS.length;
    setFocusedIndex(((nextIdx % total) + total) % total);
  }, []);

  useEffect(() => {
    if (!open) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        onClose();
      } else if (event.key === "Tab") {
        const dialog = dialogRef.current;
        if (!dialog) return;
        const focusables = Array.from(
          dialog.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR),
        ).filter((el) => !el.hasAttribute("disabled") && !el.closest("[hidden]"));
        if (focusables.length === 0) {
          event.preventDefault();
          dialog.focus();
          return;
        }
        const first = focusables[0]!;
        const last = focusables[focusables.length - 1]!;
        const active = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        if (!active || !dialog.contains(active)) {
          event.preventDefault();
          (event.shiftKey ? last : first).focus();
          return;
        }
        if (event.shiftKey && (active === first || active === dialog)) {
          event.preventDefault();
          last.focus();
        } else if (!event.shiftKey && active === last) {
          event.preventDefault();
          first.focus();
        }
      } else if (event.key === "ArrowLeft") {
        event.preventDefault();
        setActive(focusedIndex - 1);
      } else if (event.key === "ArrowRight") {
        event.preventDefault();
        setActive(focusedIndex + 1);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open, focusedIndex, onClose, setActive]);

  if (!open) return null;

  const unlockedMapIds = new Set(world.maps.filter((m) => m.unlocked).map((m) => m.id));
  const unlockedCount = unlockedMapIds.size;
  const focusedMap = MAP_DEFINITIONS[focusedIndex] ?? MAP_DEFINITIONS[0]!;

  return (
    <div
      className="world-atlas-backdrop"
      role="presentation"
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <section
        ref={dialogRef}
        tabIndex={-1}
        className="world-atlas-modal hud-glass"
        role="dialog"
        aria-modal="true"
        aria-label="World Atlas · 10 Districts"
      >
        <header className="world-atlas-head">
          <div className="world-atlas-head-left">
            <div>
              <div className="world-atlas-eyebrow">Operation 650 · District Transit Spinner</div>
              <h1 className="d d-lg world-atlas-title">WORLD ATLAS · 10 DISTRICTS</h1>
            </div>
            <span className="pill lime">{unlockedCount} / 10 UNLOCKED</span>
            <span className="pill gold">
              LV {learnerLevel} · {levelName.toUpperCase()} · {totalExp} XP
            </span>
          </div>
          <div className="world-atlas-head-right">
            <span className="world-atlas-readout">
              CARD {String(focusedMap.requiredLevel).padStart(2, "0")} / 10 ·{" "}
              {focusedMap.name.toUpperCase()}
            </span>
            <button ref={closeButtonRef} type="button" className="cb sm" onClick={onClose}>
              Close [ESC]
            </button>
          </div>
        </header>

        <div
          ref={stageRef}
          className="carousel-stage"
          tabIndex={0}
          aria-roledescription="carousel"
          aria-label="10 Night City Districts"
          onWheel={(event) => {
            const now = Date.now();
            if (now - wheelLock.current < 140) return;
            wheelLock.current = now;
            const delta = Math.abs(event.deltaX) > Math.abs(event.deltaY) ? event.deltaX : event.deltaY;
            if (delta > 0) setActive(focusedIndex + 1);
            else if (delta < 0) setActive(focusedIndex - 1);
          }}
          onPointerDown={(event) => {
            if (event.target instanceof Element && event.target.closest("button, a")) return;
            dragStartX.current = event.clientX;
            if (typeof event.currentTarget.setPointerCapture === "function") {
              try {
                event.currentTarget.setPointerCapture(event.pointerId);
              } catch {
                // Ignore synthetic events without an active browser pointer.
              }
            }
          }}
          onPointerUp={(event) => {
            releaseDragCapture(event.currentTarget, event.pointerId);
            if (dragStartX.current === null) return;
            const dx = event.clientX - dragStartX.current;
            dragStartX.current = null;
            if (Math.abs(dx) > 36) {
              setActive(dx < 0 ? focusedIndex + 1 : focusedIndex - 1);
            }
          }}
          onPointerCancel={(event) => {
            dragStartX.current = null;
            releaseDragCapture(event.currentTarget, event.pointerId);
          }}
          onPointerLeave={(event) => {
            if (
              typeof event.currentTarget.hasPointerCapture === "function" &&
              event.currentTarget.hasPointerCapture(event.pointerId)
            ) {
              return;
            }
            dragStartX.current = null;
          }}
        >
          <button
            type="button"
            className="spin-arrow prev"
            aria-label="Spin left"
            onClick={() => setActive(focusedIndex - 1)}
          >
            &#9668;
          </button>

          <div className="carousel-track">
            {MAP_DEFINITIONS.map((mapDef, idx) => {
              const d = signedOffset(idx, focusedIndex, MAP_DEFINITIONS.length);
              const isCenter = d === 0;
              const isUnlocked = unlockedMapIds.has(mapDef.id);
              const isCurrent = mapDef.id === activeMapId;
              const status = !isUnlocked ? "locked" : isCurrent ? "current" : "open";
              const xpNeeded = Math.max(0, mapDef.minExp - totalExp);
              const swatches = [
                mapDef.palette.bg,
                mapDef.palette.surface,
                mapDef.palette.accent1,
                mapDef.palette.accent2,
                mapDef.palette.accent3,
              ];
              const cardAccent = !isUnlocked
                ? "#ff3b5c"
                : isCurrent
                  ? "#fcee0a"
                  : mapDef.accentColor;

              return (
                <article
                  key={mapDef.id}
                  className={`atlas-spin-card${isCenter ? " is-center" : " is-side"}${!isUnlocked ? " is-locked" : ""}`}
                  style={{
                    ...cardTransformStyle(d),
                    ["--card-accent" as string]: cardAccent,
                  }}
                  onClick={(event) => {
                    if (!isCenter) {
                      event.preventDefault();
                      setActive(idx);
                    }
                  }}
                >
                  <div>
                    <div className="atlas-card-top">
                      <span
                        className={`pill ${status === "current" ? "gold" : status === "open" ? "listen" : "boss"}`}
                      >
                        LV {mapDef.requiredLevel} · {mapDef.minExp} XP
                      </span>
                      <span
                        className={`pill ${status === "current" ? "gold" : status === "open" ? "lime" : "boss"}`}
                      >
                        {status === "current" ? "CURRENT" : status === "open" ? "OPEN" : "LOCKED"}
                      </span>
                    </div>
                    <div className="atlas-card-heading">
                      <h2 className="d d-md atlas-card-title">{mapDef.name}</h2>
                      <span className="atlas-card-rank">{mapDef.rankName}</span>
                    </div>
                  </div>

                  <div className="atlas-schematic-box">
                    <DistrictSchematic mapDef={mapDef} />
                    {!isUnlocked && (
                      <div className="lock-ribbon">
                        <span>LOCKED · LV {mapDef.requiredLevel}</span>
                      </div>
                    )}
                  </div>

                  <div>
                    <div className="atlas-swatches" aria-hidden="true">
                      {swatches.map((hex, swatchIdx) => (
                        <div key={`${mapDef.id}-${swatchIdx}`} style={{ background: hex }} />
                      ))}
                    </div>
                    <div className="atlas-cue-box">
                      <div className="atlas-cue-arch">{mapDef.archetypeLabel}</div>
                      <div className="atlas-cue-summary">{mapDef.ambient.summary}</div>
                    </div>

                    <div className="atlas-card-xp">
                      {!isUnlocked ? (
                        <>
                          <span className="red">Need {xpNeeded} more XP</span>
                          <span>
                            {totalExp} / {mapDef.minExp} XP
                          </span>
                        </>
                      ) : (
                        <>
                          <span className="green">7/7 Training Zones</span>
                          <span className="gold">
                            {isCurrent
                              ? `${activeMapCompletedGigs}/${activeMapTotalGigs} Gigs`
                              : `Open · Lv ${mapDef.requiredLevel}`}
                          </span>
                        </>
                      )}
                    </div>

                    {isCenter ? (
                      isCurrent ? (
                        <button type="button" className="cb gold sm wide" onClick={onClose}>
                          CURRENT DISTRICT
                        </button>
                      ) : isUnlocked ? (
                        <button
                          type="button"
                          className="cb gold sm wide"
                          onClick={() => onEnterMap(mapDef.id)}
                        >
                          ENTER DISTRICT
                        </button>
                      ) : (
                        <button
                          type="button"
                          className="cb sm wide locked-btn"
                          aria-disabled="true"
                          onClick={() => onLockedAttempt(mapDef)}
                        >
                          NEXUS LOCK · LV {mapDef.requiredLevel} REQUIRED
                        </button>
                      )
                    ) : (
                      <span
                        aria-hidden="true"
                        className={`cb sm wide ${!isUnlocked ? "locked-btn" : "gold"}`}
                      >
                        {isCurrent
                          ? "CURRENT DISTRICT"
                          : isUnlocked
                            ? "ENTER DISTRICT"
                            : `NEXUS LOCK · LV ${mapDef.requiredLevel} REQUIRED`}
                      </span>
                    )}
                  </div>
                </article>
              );
            })}
          </div>

          <button
            type="button"
            className="spin-arrow next"
            aria-label="Spin right"
            onClick={() => setActive(focusedIndex + 1)}
          >
            &#9658;
          </button>
        </div>

        <footer className="world-atlas-footer">
          <div className="atlas-rail" role="group" aria-label="District quick selector">
            {MAP_DEFINITIONS.map((mapDef, idx) => {
              const isUnlocked = unlockedMapIds.has(mapDef.id);
              const isCurrent = mapDef.id === activeMapId;
              const dotColor = isCurrent ? "#fcee0a" : isUnlocked ? "#39ff9f" : "#ff3b5c";
              return (
                <button
                  key={mapDef.id}
                  type="button"
                  className={`rail-chip${idx === focusedIndex ? " is-active" : ""}`}
                  aria-label={`LV ${mapDef.requiredLevel} ${mapDef.name}`}
                  aria-current={idx === focusedIndex ? "true" : undefined}
                  onClick={() => setActive(idx)}
                >
                  <span className="rail-chip-top">
                    <span className="rail-dot" style={{ background: dotColor }} aria-hidden="true" />
                    <span>LV {mapDef.requiredLevel}</span>
                  </span>
                  <span className="rail-chip-name">{mapDef.name}</span>
                </button>
              );
            })}
          </div>
          <div className="world-atlas-controls-hint">
            <span>SPIN CONTROLS: CLICK SIDE CARDS · DRAG OR MOUSE WHEEL · &#9668; / &#9658; ARROWS</span>
            <span className="cyan">7 TOEIC ZONES (P1–P7) + NEXUS TERMINAL PER DISTRICT</span>
          </div>
        </footer>
      </section>
    </div>
  );
}
