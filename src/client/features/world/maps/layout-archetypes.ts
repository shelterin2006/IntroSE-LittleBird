import { ART_H, ART_W } from "../art/palette";
import type {
  ArchetypeId,
  BuildingSlot,
  DoorPoint,
  LayoutGeometry,
  MapDefinition,
  Rect,
  SurfaceSpec,
  TrafficLane,
} from "./types";

interface RowMetrics {
  top: number;
  bot: number;
  approachOffset: number;
}

type RowResolver = (yTile: number, kind: "zone" | "nexus") => RowMetrics;

function buildSlotsAndDoors(
  map: MapDefinition,
  resolveRow: RowResolver,
  overrides: Record<string, { approachPoint?: [number, number]; occludesBehind?: boolean }> = {},
): { buildingSlots: BuildingSlot[]; doors: DoorPoint[] } {
  const buildingSlots: BuildingSlot[] = [];
  const doors: DoorPoint[] = [];

  for (const zone of map.zones) {
    const metrics = resolveRow(zone.y, "zone");
    const x = zone.x * 16;
    const w = zone.w * 16;
    const doorX = x + w / 2;
    const doorY = metrics.bot + 2;
    const custom = overrides[zone.slug];
    const approachPoint: [number, number] = custom?.approachPoint ?? [
      doorX,
      metrics.bot + metrics.approachOffset,
    ];

    buildingSlots.push({
      id: zone.slug,
      kind: "zone",
      part: zone.part,
      name: zone.title,
      sign: zone.sign,
      neon: zone.neon,
      archStyle: zone.archStyle,
      x,
      top: metrics.top,
      bot: metrics.bot,
      w,
      doorX,
      doorY,
      approachPoint,
      occludesBehind: custom?.occludesBehind,
    });

    doors.push({
      id: zone.slug,
      kind: "zone",
      part: zone.part,
      name: zone.title,
      at: [doorX, doorY],
      approachPoint,
      radius: 12,
    });
  }

  const nx = map.nexusLandmark;
  const nxMetrics = resolveRow(nx.y, "nexus");
  const nxX = nx.x * 16;
  const nxW = nx.w * 16;
  const nxDoorX = nxX + nxW / 2;
  const nxDoorY = nxMetrics.bot + 2;
  const nxCustom = overrides[nx.id];
  const nxApproach: [number, number] = nxCustom?.approachPoint ?? [
    nxDoorX,
    nxMetrics.bot + nxMetrics.approachOffset,
  ];

  buildingSlots.push({
    id: nx.id,
    kind: "nexus",
    name: nx.name,
    sign: nx.sign,
    neon: nx.neon,
    archStyle: "nexus-terminal",
    x: nxX,
    top: nxMetrics.top,
    bot: nxMetrics.bot,
    w: nxW,
    doorX: nxDoorX,
    doorY: nxDoorY,
    approachPoint: nxApproach,
    occludesBehind: nxCustom?.occludesBehind,
  });

  doors.push({
    id: nx.id,
    kind: "nexus",
    name: nx.name,
    at: [nxDoorX, nxDoorY],
    approachPoint: nxApproach,
    radius: 12,
  });

  return { buildingSlots, doors };
}

function slotFootprint(slot: BuildingSlot): Rect {
  return { x: slot.x, y: slot.top, w: slot.w, h: slot.bot - slot.top };
}

function slotFootprints(slots: readonly BuildingSlot[], filter?: (slot: BuildingSlot) => boolean): Rect[] {
  return (filter ? slots.filter(filter) : slots).map(slotFootprint);
}

function buildAvenueGrid(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(
    map,
    (y, kind) => {
      if (kind === "nexus") return { top: 84, bot: 192, approachOffset: 4 };
      return y === 3 ? { top: 18, bot: 96, approachOffset: 4 } : { top: 140, bot: 192, approachOffset: 4 };
    },
    {
      // NEXUS Tower visually crosses Night Market's left edge; stand just east of the tower to enter.
      "night-market": { approachPoint: [65, 98] },
      [map.nexusLandmark.id]: { occludesBehind: true },
    },
  );

  const surfaces: SurfaceSpec[] = [
    { kind: "sidewalk", x: 0, y: 96, w: ART_W, h: 16, walkable: true, label: "north-sidewalk" },
    { kind: "road", x: 0, y: 112, w: ART_W, h: 22, walkable: true, direction: "h", label: "road-1" },
    { kind: "sidewalk", x: 0, y: 134, w: ART_W, h: 6, walkable: true, label: "mid-curb" },
    { kind: "sidewalk", x: 0, y: 192, w: ART_W, h: 14, walkable: true, label: "south-sidewalk" },
    { kind: "road", x: 0, y: 206, w: ART_W, h: 20, walkable: true, direction: "h", label: "road-2" },
    { kind: "sidewalk", x: 0, y: 226, w: ART_W, h: 8, walkable: true, label: "rooftop-curb" },
    { kind: "road", x: 162, y: 0, w: 28, h: ART_H, walkable: true, direction: "v", label: "central-avenue" },
    { kind: "rooftop", x: 0, y: 234, w: 160, h: 38, walkable: false, label: "south-rooftops-west" },
    { kind: "rooftop", x: 192, y: 234, w: 240, h: 38, walkable: false, label: "south-rooftops-east" },
  ];

  const walkableRects: Rect[] = [
    { x: 0, y: 96, w: ART_W, h: 44 },
    { x: 0, y: 192, w: ART_W, h: 42 },
    { x: 162, y: 16, w: 28, h: 244 },
  ];

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: 162, h: 96 },
    { x: 190, y: 0, w: 242, h: 96 },
    { x: 0, y: 140, w: 160, h: 52 },
    { x: 192, y: 140, w: 240, h: 52 },
    { x: 16, y: 84, w: 48, h: 108 },
    { x: 0, y: 234, w: 160, h: 38 },
    { x: 192, y: 234, w: 240, h: 38 },
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 124, xMin: -36, xMax: ART_W + 20, dir: 1, speed: 55, color: pal.accent2, kind: "hover-car" },
    { y: 124, xMin: -36, xMax: ART_W + 20, dir: 1, speed: 48, color: pal.accent3, kind: "hover-car" },
    { y: 113, xMin: -36, xMax: ART_W + 20, dir: -1, speed: 60, color: pal.accent1, kind: "hover-car" },
    { y: 113, xMin: -36, xMax: ART_W + 20, dir: -1, speed: 42, color: "#c04dff", kind: "hover-car" },
    { y: 216, xMin: -36, xMax: ART_W + 20, dir: 1, speed: 52, color: "#ff8a1f", kind: "hover-car" },
    { y: 207, xMin: -36, xMax: ART_W + 20, dir: -1, speed: 46, color: "#39ff9f", kind: "hover-car" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildWaterfrontPiers(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) =>
    y === 3 ? { top: 18, bot: 96, approachOffset: 6 } : { top: 144, bot: 192, approachOffset: 6 },
  );

  const surfaces: SurfaceSpec[] = [
    { kind: "water", x: 360, y: 0, w: 72, h: ART_H, walkable: false, label: "east-harbor-canal" },
    { kind: "water", x: 0, y: 136, w: ART_W, h: 136, walkable: false, label: "south-harbor-canal" },
    { kind: "sidewalk", x: 8, y: 96, w: 356, h: 42, walkable: true, label: "harbor-boardwalk" },
    { kind: "pier", x: 50, y: 136, w: 76, h: 86, walkable: true, label: "west-pier" },
    { kind: "pier", x: 162, y: 136, w: 76, h: 86, walkable: true, label: "center-pier" },
    { kind: "pier", x: 274, y: 136, w: 76, h: 86, walkable: true, label: "east-pier" },
    { kind: "bridge", x: 350, y: 110, w: 44, h: 28, walkable: true, direction: "h", label: "beacon-gangway" },
    { kind: "pier", x: 358, y: 136, w: 54, h: 86, walkable: true, label: "beacon-pier" },
  ];

  const walkableRects: Rect[] = [
    { x: 8, y: 96, w: 356, h: 42 },
    { x: 50, y: 134, w: 76, h: 88 },
    { x: 162, y: 134, w: 76, h: 88 },
    { x: 274, y: 134, w: 76, h: 88 },
    { x: 350, y: 110, w: 62, h: 28 },
    { x: 358, y: 134, w: 54, h: 88 },
  ];

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: 360, h: 96 },
    ...slotFootprints(buildingSlots, (s) => s.top >= 140),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 234, xMin: -40, xMax: ART_W + 24, dir: 1, speed: 18, color: pal.accent2, kind: "barge" },
    { y: 250, xMin: -40, xMax: ART_W + 24, dir: -1, speed: 14, color: pal.accent1, kind: "barge" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildIndustrialYard(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) =>
    y === 2 ? { top: 16, bot: 80, approachOffset: 8 } : { top: 160, bot: 210, approachOffset: 6 },
  );

  const surfaces: SurfaceSpec[] = [
    { kind: "sidewalk", x: 8, y: 80, w: 416, h: 42, walkable: true, label: "north-foundry-floor" },
    { kind: "rail", x: 0, y: 122, w: ART_W, h: 36, walkable: false, direction: "h", label: "cargo-rail-corridor" },
    { kind: "catwalk", x: 96, y: 118, w: 40, h: 44, walkable: true, direction: "v", label: "west-catwalk" },
    { kind: "catwalk", x: 264, y: 118, w: 40, h: 44, walkable: true, direction: "v", label: "east-catwalk" },
    { kind: "sidewalk", x: 8, y: 158, w: 416, h: 98, walkable: true, label: "south-foundry-yard" },
  ];

  const walkableRects: Rect[] = [
    { x: 8, y: 80, w: 416, h: 42 },
    { x: 96, y: 118, w: 40, h: 44 },
    { x: 264, y: 118, w: 40, h: 44 },
    { x: 8, y: 158, w: 416, h: 98 },
  ];

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: ART_W, h: 80 },
    { x: 16, y: 166, w: 24, h: 36 },
    { x: 120, y: 166, w: 36, h: 32 },
    ...slotFootprints(buildingSlots, (s) => s.top >= 150),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 129, xMin: -32, xMax: ART_W + 24, dir: 1, speed: 38, color: pal.accent1, kind: "rail-cart" },
    { y: 143, xMin: -32, xMax: ART_W + 24, dir: -1, speed: 34, color: pal.accent3, kind: "rail-cart" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildMetroConcourse(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) =>
    y === 2 ? { top: 16, bot: 78, approachOffset: 8 } : { top: 164, bot: 212, approachOffset: 6 },
  );

  const surfaces: SurfaceSpec[] = [
    { kind: "sidewalk", x: 8, y: 78, w: 416, h: 42, walkable: true, label: "north-platform" },
    { kind: "track", x: 0, y: 120, w: ART_W, h: 42, walkable: false, direction: "h", label: "sunken-metro-tracks" },
    { kind: "bridge", x: 132, y: 116, w: 36, h: 50, walkable: true, direction: "v", label: "west-overpass" },
    { kind: "bridge", x: 256, y: 116, w: 36, h: 50, walkable: true, direction: "v", label: "east-overpass" },
    { kind: "sidewalk", x: 8, y: 162, w: 416, h: 88, walkable: true, label: "south-platform" },
  ];

  const walkableRects: Rect[] = [
    { x: 8, y: 78, w: 416, h: 42 },
    { x: 132, y: 116, w: 36, h: 50 },
    { x: 256, y: 116, w: 36, h: 50 },
    { x: 8, y: 162, w: 416, h: 88 },
  ];

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: ART_W, h: 78 },
    { x: 0, y: 250, w: ART_W, h: 22 },
    ...slotFootprints(buildingSlots, (s) => s.top >= 150),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 126, xMin: -64, xMax: ART_W + 48, dir: 1, speed: 95, color: pal.accent1, kind: "metro-train" },
    { y: 145, xMin: -64, xMax: ART_W + 48, dir: -1, speed: 88, color: pal.accent2, kind: "metro-train" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildPlazaCourtyard(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) => {
    if (y === 2) return { top: 18, bot: 74, approachOffset: 8 };
    if (y === 7) return { top: 104, bot: 148, approachOffset: 8 };
    return { top: 176, bot: 224, approachOffset: 6 };
  });

  const surfaces: SurfaceSpec[] = [
    { kind: "sidewalk", x: 16, y: 74, w: 400, h: 28, walkable: true, label: "north-bazaar-alley" },
    { kind: "plaza", x: 100, y: 92, w: 208, h: 74, walkable: true, label: "octagonal-holo-square" },
    { kind: "plaza", x: 152, y: 74, w: 104, h: 28, walkable: true, label: "north-radial-alley" },
    { kind: "sidewalk", x: 16, y: 146, w: 100, h: 30, walkable: true, label: "west-radial-alley" },
    { kind: "sidewalk", x: 84, y: 74, w: 28, h: 102, walkable: true, label: "west-market-lane" },
    { kind: "sidewalk", x: 296, y: 146, w: 120, h: 30, walkable: true, label: "east-radial-alley" },
    { kind: "sidewalk", x: 292, y: 74, w: 28, h: 102, walkable: true, label: "east-market-lane" },
    { kind: "sidewalk", x: 132, y: 160, w: 40, h: 96, walkable: true, label: "south-west-radial-alley" },
    { kind: "sidewalk", x: 228, y: 160, w: 40, h: 96, walkable: true, label: "south-east-radial-alley" },
    { kind: "sidewalk", x: 372, y: 74, w: 44, h: 182, walkable: true, label: "outer-east-alley" },
    { kind: "sidewalk", x: 16, y: 224, w: 400, h: 32, walkable: true, label: "south-bazaar-promenade" },
  ];

  const walkableRects: Rect[] = surfaces.filter((s) => s.walkable).map(({ x, y, w, h }) => ({ x, y, w, h }));

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: ART_W, h: 74 },
    { x: 192, y: 122, w: 24, h: 18 }, // Central holo-fountain pedestal
    { x: 16, y: 176, w: 60, h: 48 },
    { x: 324, y: 176, w: 48, h: 48 },
    ...slotFootprints(buildingSlots, (s) => s.top >= 100),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 82, xMin: -24, xMax: ART_W + 24, dir: 1, speed: 44, color: pal.accent2, kind: "delivery-drone" },
    { y: 158, xMin: -24, xMax: ART_W + 24, dir: -1, speed: 38, color: pal.accent1, kind: "delivery-drone" },
    { y: 238, xMin: -24, xMax: ART_W + 24, dir: 1, speed: 48, color: pal.accent3, kind: "delivery-drone" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildServerCanyon(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) => {
    if (y === 2) return { top: 16, bot: 74, approachOffset: 8 };
    if (y === 7) return { top: 104, bot: 146, approachOffset: 8 };
    return { top: 176, bot: 224, approachOffset: 8 };
  });

  const surfaces: SurfaceSpec[] = [
    { kind: "conduit", x: 16, y: 74, w: 400, h: 30, walkable: true, direction: "h", label: "north-fiber-conduit" },
    { kind: "conduit", x: 16, y: 146, w: 400, h: 30, walkable: true, direction: "h", label: "mid-fiber-conduit" },
    { kind: "conduit", x: 16, y: 224, w: 400, h: 32, walkable: true, direction: "h", label: "south-fiber-conduit" },
    { kind: "conduit", x: 68, y: 98, w: 28, h: 56, walkable: true, direction: "v", label: "canyon-aisle-1" },
    { kind: "conduit", x: 144, y: 98, w: 32, h: 56, walkable: true, direction: "v", label: "canyon-aisle-2" },
    { kind: "conduit", x: 224, y: 98, w: 32, h: 56, walkable: true, direction: "v", label: "canyon-aisle-3" },
    { kind: "conduit", x: 304, y: 98, w: 32, h: 56, walkable: true, direction: "v", label: "canyon-aisle-4" },
    { kind: "conduit", x: 20, y: 170, w: 44, h: 60, walkable: true, direction: "v", label: "lower-aisle-1" },
    { kind: "conduit", x: 112, y: 170, w: 64, h: 60, walkable: true, direction: "v", label: "lower-aisle-2" },
    { kind: "conduit", x: 224, y: 170, w: 80, h: 60, walkable: true, direction: "v", label: "lower-aisle-3" },
    { kind: "conduit", x: 352, y: 170, w: 60, h: 60, walkable: true, direction: "v", label: "lower-aisle-4" },
  ];

  const walkableRects: Rect[] = surfaces.map(({ x, y, w, h }) => ({ x, y, w, h }));

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: ART_W, h: 74 },
    { x: 0, y: 104, w: 68, h: 42 },
    { x: 176, y: 104, w: 48, h: 42 }, // Central server-rack monolith
    { x: 336, y: 104, w: 96, h: 42 },
    ...slotFootprints(buildingSlots, (s) => s.top >= 100),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 86, xMin: -20, xMax: ART_W + 20, dir: 1, speed: 70, color: pal.accent1, kind: "data-pulse" },
    { y: 158, xMin: -20, xMax: ART_W + 20, dir: -1, speed: 78, color: pal.accent2, kind: "data-pulse" },
    { y: 238, xMin: -20, xMax: ART_W + 20, dir: 1, speed: 64, color: pal.accent1, kind: "data-pulse" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildElevatedSkyway(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) =>
    y === 3 ? { top: 18, bot: 96, approachOffset: 8 } : { top: 166, bot: 212, approachOffset: 8 },
  );

  const surfaces: SurfaceSpec[] = [
    { kind: "cloud-void", x: 0, y: 0, w: ART_W, h: ART_H, walkable: false, label: "cloud-abyss" },
    { kind: "glass-deck", x: 20, y: 96, w: 380, h: 28, walkable: true, label: "north-glass-skydeck" },
    { kind: "bridge", x: 100, y: 120, w: 38, h: 36, walkable: true, direction: "v", label: "west-skybridge" },
    { kind: "bridge", x: 294, y: 120, w: 38, h: 36, walkable: true, direction: "v", label: "east-skybridge" },
    { kind: "glass-deck", x: 28, y: 150, w: 348, h: 22, walkable: true, label: "upper-south-glass-deck" },
    { kind: "glass-deck", x: 28, y: 166, w: 20, h: 52, walkable: true, label: "south-west-glass-walk" },
    { kind: "glass-deck", x: 96, y: 166, w: 80, h: 52, walkable: true, label: "south-mid-west-deck" },
    { kind: "glass-deck", x: 224, y: 166, w: 80, h: 52, walkable: true, label: "south-mid-east-deck" },
    { kind: "glass-deck", x: 352, y: 166, w: 24, h: 52, walkable: true, label: "south-east-glass-walk" },
    { kind: "glass-deck", x: 28, y: 212, w: 348, h: 36, walkable: true, label: "lower-south-promenade" },
  ];

  const walkableRects: Rect[] = surfaces.filter((s) => s.walkable).map(({ x, y, w, h }) => ({ x, y, w, h }));

  const blockedRects: Rect[] = [
    { x: 20, y: 18, w: 380, h: 78 },
    { x: 126, y: 178, w: 20, h: 26 }, // West glass-floor skylight chasm
    { x: 254, y: 178, w: 20, h: 26 }, // East glass-floor skylight chasm
    ...slotFootprints(buildingSlots, (s) => s.top >= 150),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 132, xMin: -64, xMax: ART_W + 48, dir: 1, speed: 84, color: pal.accent1, kind: "monorail" },
    { y: 144, xMin: -64, xMax: ART_W + 48, dir: -1, speed: 72, color: pal.accent2, kind: "monorail" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildTerracedCourtyard(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) => {
    if (y === 2) return { top: 18, bot: 74, approachOffset: 8 };
    if (y === 7) return { top: 104, bot: 148, approachOffset: 8 };
    return { top: 176, bot: 224, approachOffset: 8 };
  });

  const surfaces: SurfaceSpec[] = [
    { kind: "terrace", x: 16, y: 74, w: 400, h: 36, walkable: true, label: "upper-executive-terrace" },
    { kind: "terrace", x: 84, y: 104, w: 44, h: 72, walkable: true, label: "west-ceremonial-steps" },
    { kind: "terrace", x: 272, y: 104, w: 44, h: 72, walkable: true, label: "east-ceremonial-steps" },
    { kind: "pool", x: 128, y: 110, w: 144, h: 46, walkable: false, label: "reflection-pool" },
    { kind: "terrace", x: 16, y: 148, w: 400, h: 30, walkable: true, label: "mid-terrace-apron" },
    { kind: "terrace", x: 16, y: 174, w: 48, h: 54, walkable: true, label: "lower-west-corridor" },
    { kind: "terrace", x: 112, y: 174, w: 64, h: 54, walkable: true, label: "lower-mid-west-corridor" },
    { kind: "terrace", x: 224, y: 174, w: 64, h: 54, walkable: true, label: "lower-mid-east-corridor" },
    { kind: "terrace", x: 336, y: 174, w: 80, h: 54, walkable: true, label: "lower-east-corridor" },
    { kind: "terrace", x: 16, y: 224, w: 400, h: 32, walkable: true, label: "lower-ceremonial-plaza" },
  ];

  const walkableRects: Rect[] = surfaces.filter((s) => s.walkable).map(({ x, y, w, h }) => ({ x, y, w, h }));

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: ART_W, h: 74 },
    { x: 128, y: 110, w: 144, h: 46 }, // Symmetrical reflection pool
    ...slotFootprints(buildingSlots, (s) => s.top >= 100),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 92, xMin: -20, xMax: ART_W + 20, dir: 1, speed: 46, color: pal.accent1, kind: "patrol-drone" },
    { y: 162, xMin: -20, xMax: ART_W + 20, dir: -1, speed: 40, color: pal.accent3, kind: "patrol-drone" },
    { y: 240, xMin: -20, xMax: ART_W + 20, dir: 1, speed: 50, color: pal.accent1, kind: "patrol-drone" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildLaunchDeck(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y) => {
    if (y === 2) return { top: 18, bot: 74, approachOffset: 8 };
    if (y === 7) return { top: 104, bot: 148, approachOffset: 8 };
    return { top: 176, bot: 224, approachOffset: 8 };
  });

  const surfaces: SurfaceSpec[] = [
    { kind: "star-void", x: 0, y: 0, w: ART_W, h: ART_H, walkable: false, label: "orbital-starfield-edge" },
    { kind: "launch-ring", x: 28, y: 74, w: 376, h: 30, walkable: true, label: "upper-launch-apron" },
    { kind: "launch-ring", x: 124, y: 98, w: 184, h: 76, walkable: true, label: "central-tether-ring" },
    { kind: "bridge", x: 28, y: 148, w: 108, h: 26, walkable: true, direction: "h", label: "west-radial-gangway" },
    { kind: "launch-ring", x: 80, y: 98, w: 50, h: 56, walkable: true, label: "west-bay-deck" },
    { kind: "bridge", x: 296, y: 148, w: 108, h: 26, walkable: true, direction: "h", label: "east-radial-gangway" },
    { kind: "launch-ring", x: 296, y: 98, w: 26, h: 56, walkable: true, label: "east-inner-bay" },
    { kind: "launch-ring", x: 368, y: 98, w: 36, h: 56, walkable: true, label: "east-outer-bay" },
    { kind: "launch-ring", x: 28, y: 170, w: 36, h: 58, walkable: true, label: "lower-bay-1" },
    { kind: "launch-ring", x: 112, y: 170, w: 64, h: 58, walkable: true, label: "lower-bay-2" },
    { kind: "launch-ring", x: 224, y: 170, w: 64, h: 58, walkable: true, label: "lower-bay-3" },
    { kind: "launch-ring", x: 336, y: 170, w: 68, h: 58, walkable: true, label: "lower-bay-4" },
    { kind: "launch-ring", x: 28, y: 224, w: 376, h: 26, walkable: true, label: "south-launch-apron" },
  ];

  const walkableRects: Rect[] = surfaces.filter((s) => s.walkable).map(({ x, y, w, h }) => ({ x, y, w, h }));

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: ART_W, h: 74 },
    { x: 184, y: 118, w: 64, h: 36 }, // Central orbital tether shaft pit
    ...slotFootprints(buildingSlots, (s) => s.top >= 100),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 10, xMin: -32, xMax: ART_W + 32, dir: 1, speed: 62, color: pal.accent2, kind: "shuttle-pod" },
    { y: 132, xMin: -32, xMax: ART_W + 32, dir: -1, speed: 54, color: pal.accent1, kind: "shuttle-pod" },
    { y: 256, xMin: -32, xMax: ART_W + 32, dir: 1, speed: 58, color: pal.accent3, kind: "shuttle-pod" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

function buildCitadelSanctum(map: MapDefinition): LayoutGeometry {
  const pal = map.palette;
  const { buildingSlots, doors } = buildSlotsAndDoors(map, (y, kind) => {
    if (kind === "nexus") return { top: 108, bot: 148, approachOffset: 8 };
    if (y === 2) return { top: 18, bot: 74, approachOffset: 8 };
    if (y === 7) return { top: 104, bot: 148, approachOffset: 8 };
    return { top: 176, bot: 224, approachOffset: 8 };
  });

  const surfaces: SurfaceSpec[] = [
    { kind: "sanctum", x: 176, y: 74, w: 80, h: 182, walkable: true, direction: "v", label: "grand-axial-causeway" },
    { kind: "plaza", x: 116, y: 88, w: 200, h: 86, walkable: true, label: "nexus-core-plaza" },
    { kind: "sanctum", x: 16, y: 74, w: 400, h: 28, walkable: true, direction: "h", label: "north-sanctum-gallery" },
    { kind: "sanctum", x: 16, y: 148, w: 400, h: 28, walkable: true, direction: "h", label: "mid-sanctum-wings" },
    { kind: "sanctum", x: 16, y: 224, w: 400, h: 32, walkable: true, direction: "h", label: "south-sanctum-promenade" },
    { kind: "sanctum", x: 84, y: 98, w: 36, h: 56, walkable: true, label: "west-sanctum-steps" },
    { kind: "sanctum", x: 294, y: 98, w: 26, h: 56, walkable: true, label: "east-sanctum-steps" },
    { kind: "sanctum", x: 20, y: 172, w: 44, h: 56, walkable: true, label: "south-west-steps" },
    { kind: "sanctum", x: 336, y: 172, w: 80, h: 56, walkable: true, label: "south-east-steps" },
  ];

  const walkableRects: Rect[] = surfaces.map(({ x, y, w, h }) => ({ x, y, w, h }));

  const blockedRects: Rect[] = [
    { x: 0, y: 0, w: ART_W, h: 74 },
    { x: 112, y: 176, w: 64, h: 48 }, // West obsidian void chasm
    { x: 256, y: 176, w: 32, h: 48 }, // East obsidian void chasm
    ...slotFootprints(buildingSlots, (s) => s.top >= 100),
  ];

  const trafficLanes: TrafficLane[] = [
    { y: 86, xMin: -20, xMax: ART_W + 20, dir: 1, speed: 42, color: pal.accent1, kind: "nexus-ring" },
    { y: 128, xMin: -20, xMax: ART_W + 20, dir: -1, speed: 36, color: pal.accent2, kind: "nexus-ring" },
    { y: 240, xMin: -20, xMax: ART_W + 20, dir: 1, speed: 44, color: pal.accent1, kind: "nexus-ring" },
  ];

  return {
    archetype: map.archetype,
    walkableRects,
    blockedRects,
    surfaces,
    buildingSlots,
    doors,
    trafficLanes,
  };
}

const ARCHETYPE_BUILDERS: Record<ArchetypeId, (map: MapDefinition) => LayoutGeometry> = {
  "avenue-grid": buildAvenueGrid,
  "waterfront-piers": buildWaterfrontPiers,
  "industrial-yard": buildIndustrialYard,
  "metro-concourse": buildMetroConcourse,
  "plaza-courtyard": buildPlazaCourtyard,
  "server-canyon": buildServerCanyon,
  "elevated-skyway": buildElevatedSkyway,
  "terraced-courtyard": buildTerracedCourtyard,
  "launch-deck": buildLaunchDeck,
  "citadel-sanctum": buildCitadelSanctum,
};

/**
 * Single source of truth for map surface rendering, building footprints, door interactions,
 * and walkable/blocked collision geometry across all 10 layout archetypes.
 */
export function buildLayoutGeometry(map: MapDefinition): LayoutGeometry {
  return ARCHETYPE_BUILDERS[map.archetype](map);
}
