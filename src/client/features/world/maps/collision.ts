import { ART_H, ART_W } from "../art/palette";
import type { LayoutGeometry, Rect } from "./types";

const BOUNDS_MIN_X = 8;
const BOUNDS_MAX_X = ART_W - 8;
const BOUNDS_MIN_Y = 16;
const BOUNDS_MAX_Y = ART_H - 12;

const BFS_STEP = 2;
const CARDINAL_DIRS: readonly (readonly [number, number])[] = [
  [1, 0],
  [-1, 0],
  [0, 1],
  [0, -1],
];

function inWalkableRect(x: number, y: number, rect: Rect): boolean {
  return x >= rect.x && x <= rect.x + rect.w && y >= rect.y && y <= rect.y + rect.h;
}

function inBlockedRect(x: number, y: number, rect: Rect): boolean {
  return x >= rect.x && x < rect.x + rect.w && y >= rect.y && y < rect.y + rect.h;
}

/**
 * Single-source collision predicate derived directly from LayoutGeometry.
 * A point is walkable only inside the outer map margin, inside at least one walkableRect,
 * and outside all blockedRects.
 */
export function isBlocked(geometry: LayoutGeometry, artX: number, artY: number): boolean {
  if (
    artX < BOUNDS_MIN_X ||
    artX > BOUNDS_MAX_X ||
    artY < BOUNDS_MIN_Y ||
    artY > BOUNDS_MAX_Y
  ) {
    return true;
  }

  let insideWalkable = false;
  for (const rect of geometry.walkableRects) {
    if (inWalkableRect(artX, artY, rect)) {
      insideWalkable = true;
      break;
    }
  }
  if (!insideWalkable) return true;

  for (const rect of geometry.blockedRects) {
    if (inBlockedRect(artX, artY, rect)) {
      return true;
    }
  }
  return false;
}

/**
 * Grid-BFS reachability test over the LayoutGeometry walkable surface.
 * Uses 4-directional cardinal stepping at 2 art-px resolution so walls cannot be cut diagonally.
 */
export function isReachable(
  geometry: LayoutGeometry,
  from: readonly [number, number],
  to: readonly [number, number],
  tolerance = 10,
): boolean {
  if (isBlocked(geometry, from[0], from[1])) {
    return false;
  }

  const goalTolerance = Math.max(0, tolerance);
  if (Math.hypot(from[0] - to[0], from[1] - to[1]) <= goalTolerance) {
    return true;
  }

  const cols = Math.floor(ART_W / BFS_STEP) + 1;
  const rows = Math.floor(ART_H / BFS_STEP) + 1;
  const visited = new Uint8Array(cols * rows);
  const queueX = new Int16Array(cols * rows);
  const queueY = new Int16Array(cols * rows);
  let head = 0;
  let tail = 0;

  const enqueue = (gx: number, gy: number): boolean => {
    if (gx < 0 || gx >= cols || gy < 0 || gy >= rows) return false;
    const idx = gy * cols + gx;
    if (visited[idx]) return false;

    const wx = gx * BFS_STEP;
    const wy = gy * BFS_STEP;
    if (isBlocked(geometry, wx, wy)) return false;

    visited[idx] = 1;
    const dist = Math.hypot(wx - to[0], wy - to[1]);
    if (dist <= goalTolerance) return true;
    if (goalTolerance === 0 && dist <= BFS_STEP && !isBlocked(geometry, to[0], to[1])) {
      return true;
    }

    queueX[tail] = gx;
    queueY[tail] = gy;
    tail += 1;
    return false;
  };

  const gxMin = Math.floor(from[0] / BFS_STEP);
  const gxMax = Math.ceil(from[0] / BFS_STEP);
  const gyMin = Math.floor(from[1] / BFS_STEP);
  const gyMax = Math.ceil(from[1] / BFS_STEP);

  for (let gx = gxMin; gx <= gxMax; gx += 1) {
    for (let gy = gyMin; gy <= gyMax; gy += 1) {
      if (Math.hypot(gx * BFS_STEP - from[0], gy * BFS_STEP - from[1]) <= BFS_STEP) {
        if (enqueue(gx, gy)) return true;
      }
    }
  }

  while (head < tail) {
    const cx = queueX[head]!;
    const cy = queueY[head]!;
    head += 1;

    for (const [dx, dy] of CARDINAL_DIRS) {
      if (enqueue(cx + dx, cy + dy)) {
        return true;
      }
    }
  }

  return false;
}
