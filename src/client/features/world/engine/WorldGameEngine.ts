import Phaser from "phaser";
import { ART_H, ART_W, BASE_PAL, SCALE } from "../art/palette";
import {
  createGlowCanvas,
  createIconCanvas,
  createPersonFrameCanvas,
  PEOPLE,
  type PersonKey,
} from "../art/sprites";
import { isBlocked } from "../maps/collision";
import { buildLayoutGeometry } from "../maps/layout-archetypes";
import { drawMapCanvas } from "../maps/map-renderer";
import type { MapDefinition, MapNpcDef } from "../maps/types";
import {
  createAmbientEffects,
  findTrafficOverpasses,
  OVERPASS_OCCLUDER_DEPTH,
  type AmbientEffectsController,
} from "./ambient-effects";
import {
  createDialogueOverlay,
  isTypingTarget,
  renderFormattedText,
  type DialogueOverlay,
  type Talk,
} from "./dialogue-overlay";

export {
  createDialogueOverlay,
  renderFormattedText,
  type DialogueOverlay,
  type Talk,
};

export interface WorldNpc {
  key: string;
  name: string;
  at: [number, number];
  act: () => Promise<void>;
}

export interface WorldEngineApi {
  tagLayer: HTMLElement;
  width: number;
  height: number;
  npcs?: (tools: { talk: Talk }) => WorldNpc[];
  /** Door id (zone slug or NEXUS landmark id) the player last left; they reappear outside it. */
  spawnAtDoor?: string;
  birdie?: (tools: { talk: Talk }) => Promise<void>;
  zoneAction: (zoneSlug: string) => void;
  nexusAction: () => void;
  /** The Sim Room door; maps without one never call it. */
  simRoomAction?: () => void;
  isZoneAvailable?: (zoneSlug: string) => boolean;
  toast: (text: string, kind?: string) => void;
  say: (lines: [string, number?][]) => void;
}

export interface WorldEngineInstance {
  pause(): void;
  resume(): void;
  destroy(): void;
}

interface InteractionTarget {
  label: string | (() => string);
  at: [number, number];
  walkTo?: [number, number];
  r: number;
  act: () => void;
}

interface WalkGoal {
  x: number;
  y: number;
  target: InteractionTarget | null;
}

interface SpawnedNpc extends WorldNpc {
  spriteKey: PersonKey;
  baseY: number;
  sprite: Phaser.GameObjects.Sprite;
  phase: number;
}

interface SpawnedWalker {
  name: string;
  spriteKey: PersonKey;
  path: readonly [readonly [number, number], readonly [number, number]];
  x: number;
  y: number;
  leg: 0 | 1;
  step: 0 | 1 | 2;
  stepTime: number;
  shadow: Phaser.GameObjects.Ellipse;
  sprite: Phaser.GameObjects.Sprite;
  target: InteractionTarget;
}

type RowOverlay = readonly [number, string];

const ZOOM = 2;
const SPEED = 75 * SCALE;
const WORLD_W = ART_W * SCALE;
const WORLD_H = ART_H * SCALE;

const STEP_OVERLAY: readonly RowOverlay[] = [
  [14, "....OPPO.OPPO..."],
  [15, "...OBBO...OBBO.."],
];
const TOGETHER_OVERLAY: readonly RowOverlay[] = [
  [14, ".....OPPPPO....."],
  [15, ".....OBBBBO....."],
];
const BACK_OVERLAY: readonly RowOverlay[] = [
  [5, "...OHHHHHHHHO..."],
  [6, "...OHHHHHHHHO..."],
  [7, "...OHHHHHHHHO..."],
  [8, "....OHHHHHHO...."],
];
const BLINK_OVERLAY: readonly RowOverlay[] = [[6, "...OSSSSSSSSO..."]];

function toPersonKey(key: string): PersonKey {
  return Object.prototype.hasOwnProperty.call(PEOPLE, key) ? (key as PersonKey) : "visitor";
}

function buildDefaultNpcAction(
  npc: MapNpcDef,
  map: MapDefinition,
  api: WorldEngineApi,
  talk: Talk,
  completedQuizIds: Set<string>,
): () => Promise<void> {
  return async () => {
    if (npc.miniQuiz) {
      const quiz = npc.miniQuiz;
      if (completedQuizIds.has(npc.id)) {
        await talk(npc.name, npc.key, [quiz.correctReply]);
        return;
      }
      if (quiz.speak && quiz.speak.length > 0) {
        api.say(quiz.speak.map(([line, rate]) => (rate === undefined ? [line] : [line, rate])));
      }
      const chosen = await talk(npc.name, npc.key, [...npc.lines], [...quiz.choices]);
      if (chosen < 0) return;
      completedQuizIds.add(npc.id);
      if (chosen === quiz.correctIndex) {
        api.toast(quiz.toastMessage);
        await talk(npc.name, npc.key, [quiz.correctReply]);
      } else {
        await talk("Birdie", null, [quiz.wrongReply]);
      }
      return;
    }

    if (npc.choices && npc.choices.length > 0) {
      const chosen = await talk(npc.name, npc.key, [...npc.lines], [...npc.choices]);
      if (chosen !== 0) return;
      if (npc.linkedPart) {
        const linkedZone = map.zones.find((z) => z.part === npc.linkedPart);
        if (linkedZone) {
          api.zoneAction(linkedZone.slug);
          return;
        }
      }
      if (npc.reply) {
        await talk(npc.name, npc.key, [npc.reply]);
      }
      return;
    }

    await talk(npc.name, npc.key, [...npc.lines]);
  };
}

function buildDefaultNpcs(
  map: MapDefinition,
  api: WorldEngineApi,
  talk: Talk,
  completedQuizIds: Set<string>,
): WorldNpc[] {
  return map.npcs.map((npc) => ({
    key: npc.key,
    name: npc.name,
    at: [npc.at[0], npc.at[1]],
    act: buildDefaultNpcAction(npc, map, api, talk, completedQuizIds),
  }));
}

function createOccluderCanvas(
  mapCanvas: HTMLCanvasElement,
  x: number,
  y: number,
  w: number,
  h: number,
): HTMLCanvasElement {
  const slice = document.createElement("canvas");
  slice.width = w * SCALE;
  slice.height = h * SCALE;
  const ctx = slice.getContext("2d");
  if (ctx) {
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(
      mapCanvas,
      x * SCALE,
      y * SCALE,
      slice.width,
      slice.height,
      0,
      0,
      slice.width,
      slice.height,
    );
  }
  return slice;
}

/** Syncs the HTML zone-tag layer transform and proximity interaction prompt to the camera. */
export function syncOverlays(
  scene: Phaser.Scene,
  layer: HTMLElement,
  near: InteractionTarget | null,
  overlay: DialogueOverlay,
): void {
  const view = scene.cameras.main.worldView;
  layer.style.transform = `scale(${ZOOM}) translate(${-view.x}px, ${-view.y}px)`;
  if (near && !overlay.isTalking()) {
    const label = typeof near.label === "function" ? near.label() : near.label;
    overlay.setPrompt({
      label,
      leftPx: (near.at[0] * SCALE - view.x) * ZOOM,
      topPx: (near.at[1] * SCALE - view.y) * ZOOM - 150,
    });
  } else {
    overlay.setPrompt(null);
  }
}

/** Reads lines aloud via the Web Speech API; skips silently when unavailable. */
export function speak(lines: [string, number?][]): void {
  if (
    typeof window === "undefined" ||
    !("speechSynthesis" in window) ||
    typeof SpeechSynthesisUtterance === "undefined"
  ) {
    return;
  }
  window.speechSynthesis.cancel();
  for (const [text, rate = 1] of lines) {
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.lang = "en-US";
    utterance.rate = rate;
    window.speechSynthesis.speak(utterance);
  }
}

/**
 * Starts the bundled Phaser 4 walkable world scene driven completely by `map` and `buildLayoutGeometry(map)`.
 */
export function startWorldGame(
  container: HTMLElement,
  map: MapDefinition,
  api: WorldEngineApi,
): WorldEngineInstance {
  const geometry = buildLayoutGeometry(map);
  const mapTextureKey = `world-map-${map.id}`;
  const texturePrefix = `${mapTextureKey}-tex`;
  const overlay = createDialogueOverlay(container);

  let active = true;
  let destroyed = false;
  let goal: WalkGoal | null = null;
  let activeScene: WorldScene | null = null;
  let ambientController: AmbientEffectsController | null = null;
  let game: Phaser.Game | null = null;

  const held = new Set<string>();
  const tapped = new Set<string>();
  const completedQuizIds = new Set<string>();
  const createdTextures = new Set<string>();

  const down = (...codes: string[]) => codes.some((c) => held.has(c));
  const pressed = (...codes: string[]) => codes.some((c) => tapped.has(c));

  const onKeyDown = (event: KeyboardEvent) => {
    if (
      destroyed ||
      !active ||
      isTypingTarget(event.target) ||
      overlay.hasConsumedEvent(event) ||
      overlay.isTalking() ||
      (event.repeat && !held.has(event.code))
    ) {
      return;
    }
    if (!held.has(event.code)) tapped.add(event.code);
    held.add(event.code);
    if (event.code.startsWith("Arrow") || event.code === "Space") {
      event.preventDefault();
    }
  };

  const onKeyUp = (event: KeyboardEvent) => {
    held.delete(event.code);
  };

  const onBlur = () => {
    held.clear();
  };

  const onPointerDown = (event: PointerEvent) => {
    container.focus({ preventScroll: true });
    if (
      destroyed ||
      !active ||
      overlay.isTalking() ||
      !activeScene ||
      (event.target instanceof Element &&
        event.target.closest(".zone-tag, .lock, .game-dialog, .game-help"))
    ) {
      return;
    }

    const rect = container.getBoundingClientRect();
    const baseWidth = container.offsetWidth || rect.width || 1;
    const cssScale = rect.width / baseWidth || 1;
    const view = activeScene.cameras.main.worldView;
    const wx = (view.x + (event.clientX - rect.left) / cssScale / ZOOM) / SCALE;
    const wy = (view.y + (event.clientY - rect.top) / cssScale / ZOOM) / SCALE;

    const hit = activeScene.targets
      .map((t) => ({ t, d: Math.hypot(t.at[0] - wx, t.at[1] - (wy + 6)) }))
      .filter((o) => o.d < 12)
      .sort((a, b) => a.d - b.d)[0];

    if (hit) {
      const dest = hit.t.walkTo ?? [hit.t.at[0], hit.t.at[1] + 4];
      goal = { x: dest[0], y: dest[1], target: hit.t };
    } else {
      goal = { x: wx, y: wy, target: null };
    }
  };

  const onResize = () => {
    if (destroyed || !active || !game) return;
    if (container.clientWidth > 0 && container.clientHeight > 0) {
      game.scale.resize(container.clientWidth, container.clientHeight);
    }
  };

  const cleanup = () => {
    if (destroyed) return;
    destroyed = true;
    active = false;

    window.removeEventListener("keydown", onKeyDown);
    window.removeEventListener("keyup", onKeyUp);
    window.removeEventListener("blur", onBlur);
    window.removeEventListener("resize", onResize);
    container.removeEventListener("pointerdown", onPointerDown);

    ambientController?.destroy();
    ambientController = null;

    if (activeScene?.textures) {
      for (const key of createdTextures) {
        if (activeScene.textures.exists(key)) {
          activeScene.textures.remove(key);
        }
      }
    }
    createdTextures.clear();

    overlay.destroy();
    api.tagLayer.style.transform = "";
    activeScene = null;
    game?.destroy(true);
    game = null;
  };

  let npcs: WorldNpc[] = [];

  // Standing people never block the street: several districts put NPCs on the only sidewalk next to
  // the spawn point, which stopped the player from walking at all.
  const isWalkBlocked = (x: number, y: number): boolean => isBlocked(geometry, x, y);

  const doors: InteractionTarget[] = geometry.doors.map((door) => {
    const label =
      door.kind === "nexus"
        ? door.name
        : door.kind === "simroom"
          ? "Enter the Sim Room (Words)"
          : () =>
            api.isZoneAvailable && !api.isZoneAvailable(door.id)
              ? `${door.name} is unavailable`
              : `Enter ${door.name}`;
    return {
      label,
      at: [door.at[0], door.at[1]],
      walkTo: [door.approachPoint[0], door.approachPoint[1]],
      r: door.radius,
      act: () =>
        door.kind === "nexus" ? api.nexusAction() : door.kind === "simroom" ? api.simRoomAction?.() : api.zoneAction(door.id),
    };
  });

  const handleBirdie = async (fx: number, fy: number) => {
    if (api.birdie) {
      await api.birdie({ talk: overlay.talk });
      return;
    }
    const leadZone = map.zones[0];
    const farZone = map.zones.find((z) => z.part === 6) ?? leadZone;
    const tip =
      Math.hypot(fx - map.nexusLandmark.x * 16, fy - map.nexusLandmark.y * 16) > 45
        ? `Explore <b>${map.name}</b>: visit <b>${farZone.title}</b> or walk up to <b>${map.nexusLandmark.name}</b>.`
        : `You are near <b>${map.nexusLandmark.name}</b> — press <b>E</b> to open the diagnostic scan.`;
    await overlay.talk("Birdie", null, [tip]);
  };

  class WorldScene extends Phaser.Scene {
    player!: Phaser.GameObjects.Sprite;
    playerShadow!: Phaser.GameObjects.Ellipse;
    drone!: Phaser.GameObjects.Image;
    droneShadow!: Phaser.GameObjects.Ellipse;
    droneGlow!: Phaser.GameObjects.Image;
    facing: "up" | "down" = "down";
    step: 0 | 1 | 2 = 0;
    stepTime = 0;
    near: InteractionTarget | null = null;
    targets: InteractionTarget[] = [];
    spawnedNpcs: SpawnedNpc[] = [];
    spawnedWalkers: SpawnedWalker[] = [];

    constructor() {
      super({ key: `world-${map.id}` });
    }

    private registerTexture(key: string, canvas: HTMLCanvasElement): string {
      if (!this.textures.exists(key)) {
        this.textures.addCanvas(key, canvas);
        createdTextures.add(key);
      }
      return key;
    }

    private personTexKey(key: PersonKey, frameName: string): string {
      return `${texturePrefix}-${key}-${frameName}`;
    }

    private addPeopleTextures(keys: readonly PersonKey[]): void {
      for (const personKey of new Set(keys)) {
        if (this.textures.exists(this.personTexKey(personKey, "down-0"))) continue;
        const blink = PEOPLE[personKey].face ? [] : BLINK_OVERLAY;
        const frames: readonly (readonly [string, readonly RowOverlay[]])[] = [
          ["down-0", []],
          ["down-1", STEP_OVERLAY],
          ["down-2", TOGETHER_OVERLAY],
          ["up-0", BACK_OVERLAY],
          ["up-1", [...BACK_OVERLAY, ...STEP_OVERLAY]],
          ["up-2", [...BACK_OVERLAY, ...TOGETHER_OVERLAY]],
          ["blink", blink],
        ];
        for (const [frameName, overlays] of frames) {
          this.registerTexture(
            this.personTexKey(personKey, frameName),
            createPersonFrameCanvas(personKey, overlays, SCALE),
          );
        }
      }
    }

    private animatePerson(
      sprite: Phaser.GameObjects.Sprite,
      speakerKey: PersonKey,
      speakerName: string,
      baseY: number,
      time: number,
      phase: number,
    ): void {
      const speaking =
        overlay.isTalking() && overlay.currentSpeakerName() === speakerName;
      const beat = speaking
        ? Math.floor(time / 140) % 2
        : Math.floor(time / 700 + phase) % 2;
      sprite.y = baseY - beat * SCALE;
      const blink = !speaking && (time / 1000 + phase * 3) % 4.2 < 0.14;
      sprite.setTexture(this.personTexKey(speakerKey, blink ? "blink" : "down-0"));
      if (!speaking && Math.sin(time / 2300 + phase * 5) > 0.97) {
        sprite.setFlipX(!sprite.flipX);
      }
    }

    create(): void {
      if (destroyed) return;
      activeScene = this;

      const mapCanvas = document.createElement("canvas");
      const live = drawMapCanvas(mapCanvas, map, "game");
      this.registerTexture(mapTextureKey, mapCanvas);
      this.add.image(0, 0, mapTextureKey).setOrigin(0, 0);

      const occludingSlots = geometry.buildingSlots.filter((s) => s.occludesBehind);
      for (const slot of occludingSlots) {
        const occluderKey = `${mapTextureKey}-occluder-${slot.id}`;
        this.registerTexture(
          occluderKey,
          createOccluderCanvas(mapCanvas, slot.x, slot.top, slot.w, slot.bot - slot.top),
        );
        this.add
          .image(slot.x * SCALE, slot.top * SCALE, occluderKey)
          .setOrigin(0, 0)
          .setDepth((slot.bot - 0.5) * SCALE);
      }

      // Layer vertical bridges/catwalks above sunken rail/monorail traffic and below characters walking on them.
      for (const [idx, bridge] of findTrafficOverpasses(geometry).entries()) {
        const overpassKey = `${mapTextureKey}-overpass-${bridge.label ?? idx}`;
        this.registerTexture(
          overpassKey,
          createOccluderCanvas(mapCanvas, bridge.x, bridge.y, bridge.w, bridge.h),
        );
        this.add
          .image(bridge.x * SCALE, bridge.y * SCALE, overpassKey)
          .setOrigin(0, 0)
          .setDepth(OVERPASS_OCCLUDER_DEPTH);
      }

      const npcSpriteKeys = npcs.map((n) => toPersonKey(n.key));
      const walkerSpriteKeys = map.walkers.map((w) => toPersonKey(w.key));
      this.addPeopleTextures(["dung", ...npcSpriteKeys, ...walkerSpriteKeys]);

      const birdieKey = this.registerTexture(`${texturePrefix}-birdie`, createIconCanvas("bird", SCALE));
      const droneGlowKey = this.registerTexture(
        `${texturePrefix}-drone-glow`,
        createGlowCanvas(BASE_PAL.cyan),
      );

      ambientController = createAmbientEffects({
        scene: this,
        map,
        geometry,
        live,
        texturePrefix,
      });

      this.spawnedNpcs = npcs.map((npc, idx) => {
        const spriteKey = toPersonKey(npc.key);
        const px = npc.at[0] * SCALE;
        const py = npc.at[1] * SCALE;
        const overlappingOccluder = occludingSlots.find(
          (slot) =>
            npc.at[0] + 8 > slot.x &&
            npc.at[0] - 8 < slot.x + slot.w &&
            npc.at[1] >= slot.top &&
            npc.at[1] <= slot.bot,
        );
        const npcDepth = overlappingOccluder ? Math.max(py, overlappingOccluder.bot * SCALE) : py;
        this.add.ellipse(px, py, 30, 9, 0x000000, 0.45).setDepth(npcDepth - 1);
        const sprite = this.add
          .sprite(px, py, this.personTexKey(spriteKey, "down-0"))
          .setOrigin(0.5, 1)
          .setDepth(npcDepth);
        return {
          ...npc,
          spriteKey,
          baseY: py,
          sprite,
          phase: idx * 1.7,
        };
      });

      this.spawnedWalkers = map.walkers.map((walkerDef) => {
        const spriteKey = toPersonKey(walkerDef.key);
        const [startX, startY] = walkerDef.path[0];
        const px = startX * SCALE;
        const py = startY * SCALE;
        const shadow = this.add.ellipse(px, py, 30, 9, 0x000000, 0.45);
        const sprite = this.add
          .sprite(px, py, this.personTexKey(spriteKey, "down-0"))
          .setOrigin(0.5, 1);
        const target: InteractionTarget = {
          label: `Talk to ${walkerDef.name}`,
          at: [startX, startY],
          r: 12,
          act: () => {
            void overlay.talk(walkerDef.name, walkerDef.key, [...walkerDef.lines]);
          },
        };
        return {
          name: walkerDef.name,
          spriteKey,
          path: walkerDef.path,
          x: startX,
          y: startY,
          leg: 1,
          step: 0,
          stepTime: 0,
          shadow,
          sprite,
          target,
        };
      });

      const exitDoor = api.spawnAtDoor ? geometry.doors.find((door) => door.id === api.spawnAtDoor) : undefined;
      const [spawnX, spawnY] = exitDoor && !isBlocked(geometry, exitDoor.approachPoint[0], exitDoor.approachPoint[1])
        ? exitDoor.approachPoint
        : map.spawn;
      const startX = spawnX * SCALE;
      const startY = spawnY * SCALE;
      this.playerShadow = this.add.ellipse(startX, startY, 30, 9, 0x000000, 0.45);
      this.player = this.add
        .sprite(startX, startY, this.personTexKey("dung", "down-0"))
        .setOrigin(0.5, 1);
      this.droneShadow = this.add.ellipse(startX, startY, 16, 5, 0x000000, 0.3);
      this.drone = this.add.image(startX + 30, startY - 70, birdieKey);
      this.droneGlow = this.add
        .image(startX, startY, droneGlowKey)
        .setBlendMode(Phaser.BlendModes.ADD)
        .setScale(0.9)
        .setAlpha(0.35);

      const cam = this.cameras.main;
      cam.setBounds(0, 0, WORLD_W, WORLD_H).setZoom(ZOOM);
      cam.startFollow(this.player, true, 0.12, 0.12);
      cam.setFollowOffset(-90, 40);

      this.targets = [
        ...this.spawnedNpcs.map((n) => ({
          label: `Talk to ${n.name}`,
          at: n.at,
          r: 12,
          act: () => {
            void n.act();
          },
        })),
        ...this.spawnedWalkers.map((w) => w.target),
        ...doors,
      ];
    }

    update(time: number, delta: number): void {
      if (destroyed) return;
      const dt = Math.min(delta, 250) / 1000;
      const player = this.player;

      if (active && !overlay.isTalking()) {
        let vx = (down("KeyD", "ArrowRight") ? 1 : 0) - (down("KeyA", "ArrowLeft") ? 1 : 0);
        let vy = (down("KeyS", "ArrowDown") ? 1 : 0) - (down("KeyW", "ArrowUp") ? 1 : 0);

        if (vx || vy) {
          goal = null;
        } else if (goal) {
          const fx = player.x / SCALE;
          const fy = player.y / SCALE;
          const gx = goal.x - fx;
          const gy = goal.y - fy;
          const distToGoal = Math.hypot(gx, gy);
          const target = goal.target;
          const arrived =
            distToGoal < 1.5 ||
            (target !== null &&
              (Math.hypot(target.at[0] - fx, target.at[1] - fy) < target.r - 2 ||
                (target.walkTo !== undefined &&
                  Math.hypot(target.walkTo[0] - fx, target.walkTo[1] - fy) < 2)));
          if (arrived) {
            goal = null;
            if (target) target.act();
          } else {
            vx = gx / distToGoal;
            vy = gy / distToGoal;
          }
        }

        if (vx && vy && !goal) {
          vx *= Math.SQRT1_2;
          vy *= Math.SQRT1_2;
        }

        const stepDist = SPEED * dt;
        const prevX = player.x;
        const prevY = player.y;
        const nextX = prevX + vx * stepDist;
        const nextY = prevY + vy * stepDist;

        if (!isWalkBlocked(nextX / SCALE, prevY / SCALE)) {
          player.x = nextX;
        }
        if (!isWalkBlocked(player.x / SCALE, nextY / SCALE)) {
          player.y = nextY;
        }
        if (goal && prevX === player.x && prevY === player.y) {
          goal = null;
        }

        if (vy < 0) this.facing = "up";
        else if (vy > 0 || vx) this.facing = "down";
        if (vx) player.setFlipX(vx < 0);

        if (vx || vy) {
          this.stepTime += delta;
          if (this.stepTime > 140) {
            this.stepTime = 0;
            this.step = this.step === 1 ? 2 : 1;
          }
        } else {
          this.step = 0;
        }

        const fx = player.x / SCALE;
        const fy = player.y / SCALE;
        const nearest = this.targets
          .map((t) => ({ t, d: Math.hypot(t.at[0] - fx, t.at[1] - fy) }))
          .filter((o) => o.d < o.t.r)
          .sort((a, b) => a.d - b.d)[0];
        this.near = nearest?.t ?? null;

        if (this.near && pressed("KeyE", "Space", "Enter", "NumpadEnter")) {
          this.near.act();
        } else if (pressed("KeyB")) {
          void handleBirdie(fx, fy);
        }
      } else {
        this.step = 0;
      }

      player.setTexture(this.personTexKey("dung", `${this.facing}-${this.step}`));
      player.setDepth(player.y);
      this.playerShadow.setPosition(player.x, player.y - 2).setDepth(player.y - 1);

      const bob = Math.sin(time / 260) * 6;
      const followRate = 1 - Math.pow(0.92, Math.min(delta, 50) / 16.6667);
      this.drone.x += (player.x + (player.flipX ? 34 : -34) - this.drone.x) * followRate;
      this.drone.y += (player.y - 78 + bob - this.drone.y) * followRate;
      this.drone.setFlipX(player.flipX).setDepth(player.y + 1);
      this.droneGlow.setPosition(this.drone.x, this.drone.y + 6).setDepth(player.y + 2);
      this.droneShadow.setPosition(this.drone.x, player.y - 4).setDepth(player.y - 2);

      for (const npc of this.spawnedNpcs) {
        this.animatePerson(npc.sprite, npc.spriteKey, npc.name, npc.baseY, time, npc.phase);
      }

      for (const walker of this.spawnedWalkers) {
        const stopped = overlay.isTalking() && overlay.currentSpeakerName() === walker.name;
        const [ptA, ptB] = walker.path;
        const [tx, ty] = walker.leg === 1 ? ptB : ptA;
        const dx = tx - walker.x;
        const dy = ty - walker.y;
        const dist = Math.hypot(dx, dy);

        if (!stopped) {
          if (dist < 1) {
            walker.leg = walker.leg === 1 ? 0 : 1;
          } else {
            const v = 22 * dt;
            walker.x += (dx / dist) * v;
            walker.y += (dy / dist) * v;
          }
          walker.stepTime += delta;
          if (walker.stepTime > 180) {
            walker.stepTime = 0;
            walker.step = walker.step === 1 ? 2 : 1;
          }
        }

        const dir = Math.abs(dy) > Math.abs(dx) ? (dy < 0 ? "up" : "down") : "down";
        walker.sprite.setTexture(
          this.personTexKey(
            walker.spriteKey,
            `${stopped ? "down" : dir}-${stopped ? 0 : walker.step}`,
          ),
        );
        if (Math.abs(dx) > 0.5 && !stopped) {
          walker.sprite.setFlipX(dx < 0);
        }
        walker.sprite.setPosition(walker.x * SCALE, walker.y * SCALE).setDepth(walker.y * SCALE);
        walker.shadow
          .setPosition(walker.x * SCALE, walker.y * SCALE - 2)
          .setDepth(walker.y * SCALE - 1);
        walker.target.at = [walker.x, walker.y];
      }

      ambientController?.update(time, delta);
      syncOverlays(this, api.tagLayer, this.near, overlay);
      tapped.clear();
    }
  }

  try {
    npcs = api.npcs
      ? api.npcs({ talk: overlay.talk })
      : buildDefaultNpcs(map, api, overlay.talk, completedQuizIds);

    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("keyup", onKeyUp);
    window.addEventListener("blur", onBlur);
    window.addEventListener("resize", onResize);
    container.addEventListener("pointerdown", onPointerDown);

    const worldScene = new WorldScene();
    game = new Phaser.Game({
      type: Phaser.AUTO,
      parent: container,
      width: api.width || 1280,
      height: api.height || 744,
      backgroundColor: map.palette.bg || "#07060f",
      pixelArt: true,
      roundPixels: true,
      input: { keyboard: false },
      scene: worldScene,
    });
  } catch (error) {
    cleanup();
    throw error;
  }

  return {
    pause() {
      if (destroyed) return;
      active = false;
      overlay.setActive(false);
      held.clear();
      tapped.clear();
      goal = null;
    },
    resume() {
      if (destroyed) return;
      active = true;
      overlay.setActive(true);
      container.focus({ preventScroll: true });
    },
    destroy() {
      cleanup();
    },
  };
}
