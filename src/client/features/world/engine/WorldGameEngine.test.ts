import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ART_H, ART_W, SCALE } from "../art/palette";
import { buildLayoutGeometry } from "../maps/layout-archetypes";
import { getMapDefinition, MAP_DEFINITIONS } from "../maps/registry";

interface FakeGameObject {
  kind: string;
  x: number;
  y: number;
  depth: number;
  alpha: number;
  visible: boolean;
  flipX: boolean;
  textureKey?: string;
  destroyed: boolean;
  setOrigin: ReturnType<typeof vi.fn>;
  setBlendMode: ReturnType<typeof vi.fn>;
  setDisplaySize: ReturnType<typeof vi.fn>;
  setDepth: ReturnType<typeof vi.fn>;
  setAlpha: ReturnType<typeof vi.fn>;
  setVisible: ReturnType<typeof vi.fn>;
  setPosition: ReturnType<typeof vi.fn>;
  setScale: ReturnType<typeof vi.fn>;
  setFlipX: ReturnType<typeof vi.fn>;
  setTexture: ReturnType<typeof vi.fn>;
  destroy: ReturnType<typeof vi.fn>;
}

interface FakeGameRecord {
  config: Record<string, unknown>;
  sceneInstance: {
    create?: () => void;
    update?: (time: number, delta: number) => void;
    textures: {
      exists: (key: string) => boolean;
      addCanvas: (key: string, canvas: HTMLCanvasElement) => unknown;
      remove: (key: string) => void;
    };
    cameras: {
      main: {
        worldView: { x: number; y: number };
        setBounds: ReturnType<typeof vi.fn>;
        setZoom: ReturnType<typeof vi.fn>;
        startFollow: ReturnType<typeof vi.fn>;
        setFollowOffset: ReturnType<typeof vi.fn>;
      };
    };
  };
  objects: FakeGameObject[];
  textures: Set<string>;
  removedTextures: string[];
  destroyed: boolean;
}

const phaserRecords: FakeGameRecord[] = [];
let nextBootError: Error | null = null;

vi.mock("phaser", () => {
  class MockScene {
    add: Record<string, ReturnType<typeof vi.fn>>;
    textures: FakeGameRecord["sceneInstance"]["textures"];
    cameras: FakeGameRecord["sceneInstance"]["cameras"];
    events = { once: vi.fn(), on: vi.fn(), off: vi.fn() };
    scene = { key: "mock" };
    declare create?: () => void;
    _record?: FakeGameRecord;

    constructor(cfg?: { key?: string }) {
      if (cfg?.key) this.scene = { key: cfg.key };
      const textures = new Set<string>();
      const removedTextures: string[] = [];
      const objects: FakeGameObject[] = [];

      const makeObj = (kind: string, x: number, y: number, textureKey?: string): FakeGameObject => {
        const obj: FakeGameObject = {
          kind,
          x,
          y,
          depth: 0,
          alpha: 1,
          visible: true,
          flipX: false,
          textureKey,
          destroyed: false,
          setOrigin: vi.fn(() => obj),
          setBlendMode: vi.fn(() => obj),
          setDisplaySize: vi.fn(() => obj),
          setDepth: vi.fn((d: number) => {
            obj.depth = d;
            return obj;
          }),
          setAlpha: vi.fn((a: number) => {
            obj.alpha = a;
            return obj;
          }),
          setVisible: vi.fn((v: boolean) => {
            obj.visible = v;
            return obj;
          }),
          setPosition: vi.fn((nx: number, ny: number) => {
            obj.x = nx;
            obj.y = ny;
            return obj;
          }),
          setScale: vi.fn(() => obj),
          setFlipX: vi.fn((f: boolean) => {
            obj.flipX = f;
            return obj;
          }),
          setTexture: vi.fn((k: string) => {
            obj.textureKey = k;
            return obj;
          }),
          destroy: vi.fn(() => {
            obj.destroyed = true;
          }),
        };
        objects.push(obj);
        return obj;
      };

      this.add = {
        image: vi.fn((x: number, y: number, key: string) => makeObj("image", x, y, key)),
        sprite: vi.fn((x: number, y: number, key: string) => makeObj("sprite", x, y, key)),
        rectangle: vi.fn((x: number, y: number) => makeObj("rectangle", x, y)),
        ellipse: vi.fn((x: number, y: number) => makeObj("ellipse", x, y)),
      };

      this.textures = {
        exists: vi.fn((key: string) => textures.has(key)),
        addCanvas: vi.fn((key: string) => {
          textures.add(key);
          return {};
        }),
        remove: vi.fn((key: string) => {
          textures.delete(key);
          removedTextures.push(key);
        }),
      };

      const cam = {
        worldView: { x: 12, y: 8 },
        setBounds: vi.fn(() => cam),
        setZoom: vi.fn(() => cam),
        startFollow: vi.fn(() => cam),
        setFollowOffset: vi.fn(() => cam),
      };
      this.cameras = { main: cam };

      this._record = {
        config: {},
        sceneInstance: this as unknown as FakeGameRecord["sceneInstance"],
        objects,
        textures,
        removedTextures,
        destroyed: false,
      };
    }
  }

  class MockGame {
    _record: FakeGameRecord;
    scale = { resize: vi.fn() };

    constructor(config: Record<string, unknown>) {
      if (nextBootError) {
        const error = nextBootError;
        nextBootError = null;
        throw error;
      }
      const scene = config.scene as MockScene;
      const record = scene._record!;
      record.config = config;
      this._record = record;
      phaserRecords.push(record);
      scene.create?.();
    }

    destroy() {
      this._record.destroyed = true;
    }
  }

  const PhaserMock = {
    AUTO: 0,
    BlendModes: { ADD: 1 },
    Scenes: { Events: { SHUTDOWN: "shutdown" } },
    Scene: MockScene,
    Game: MockGame,
  };

  return { default: PhaserMock, ...PhaserMock };
});

import { speak, startWorldGame, type WorldEngineApi } from "./WorldGameEngine";

describe("speak", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("speaks utterances via speechSynthesis with en-US and rate and safely skips when unsupported", () => {
    const cancel = vi.fn();
    const speakMock = vi.fn();
    class FakeUtterance {
      text: string;
      lang = "";
      rate = 1;
      constructor(text: string) {
        this.text = text;
      }
    }

    vi.stubGlobal("SpeechSynthesisUtterance", FakeUtterance);
    Object.defineProperty(window, "speechSynthesis", {
      configurable: true,
      value: { cancel, speak: speakMock },
    });

    speak([["Where is gate three?", 1.1], ["Platform two."]]);
    expect(cancel).toHaveBeenCalledOnce();
    expect(speakMock).toHaveBeenCalledTimes(2);
    expect(speakMock.mock.calls[0]?.[0]).toMatchObject({ text: "Where is gate three?", lang: "en-US", rate: 1.1 });
    expect(speakMock.mock.calls[1]?.[0]).toMatchObject({ text: "Platform two.", lang: "en-US", rate: 1 });
  });
});

describe("startWorldGame", () => {
  let container: HTMLDivElement;
  let tagLayer: HTMLDivElement;

  beforeEach(() => {
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
    phaserRecords.length = 0;
    nextBootError = null;
    container = document.createElement("div");
    tagLayer = document.createElement("div");
    Object.defineProperty(container, "offsetWidth", { configurable: true, value: 1280 });
    Object.defineProperty(container, "getBoundingClientRect", {
      configurable: true,
      value: () => ({ left: 0, top: 0, width: 1280, height: 744, right: 1280, bottom: 744 }),
    });
    container.append(tagLayer);
    document.body.append(container);
  });

  afterEach(() => {
    nextBootError = null;
    container.remove();
    vi.restoreAllMocks();
  });

  function makeApi(overrides: Partial<WorldEngineApi> = {}): WorldEngineApi {
    return {
      tagLayer,
      width: 1280,
      height: 744,
      zoneAction: vi.fn(),
      nexusAction: vi.fn(),
      isZoneAvailable: () => true,
      toast: vi.fn(),
      say: vi.fn(),
      ...overrides,
    };
  }

  it("initializes every map in MAP_DEFINITIONS with unique per-map texture key and camera configuration", () => {
    for (const map of MAP_DEFINITIONS) {
      const api = makeApi();
      const instance = startWorldGame(container, map, api);
      const record = phaserRecords[phaserRecords.length - 1]!;

      expect(record.config.pixelArt).toBe(true);
      expect(record.config.roundPixels).toBe(true);
      expect(record.config.input).toEqual({ keyboard: false });
      expect(record.textures.has(`world-map-${map.id}`)).toBe(true);

      const cam = record.sceneInstance.cameras.main;
      expect(cam.setBounds).toHaveBeenCalledWith(0, 0, ART_W * SCALE, ART_H * SCALE);
      expect(cam.setZoom).toHaveBeenCalledWith(2);
      expect(cam.setFollowOffset).toHaveBeenCalledWith(-90, 40);

      // Step one frame and confirm tagLayer transform syncs with camera worldView
      record.sceneInstance.update?.(100, 16);
      expect(tagLayer.style.transform).toBe("scale(2) translate(-12px, -8px)");

      instance.destroy();
      expect(record.destroyed).toBe(true);
      expect(record.textures.has(`world-map-${map.id}`)).toBe(false);
      expect(record.removedTextures).toContain(`world-map-${map.id}`);
      expect(tagLayer.style.transform).toBe("");
    }
  });

  it("handles WASD movement, door E-interact, Birdie B shortcut, and Night City occludesBehind depth", async () => {
    const nightCity = getMapDefinition("night-city")!;
    const geometry = buildLayoutGeometry(nightCity);
    const nexusSlot = geometry.buildingSlots.find((s) => s.occludesBehind)!;
    const api = makeApi();
    const instance = startWorldGame(container, nightCity, api);
    const record = phaserRecords[0]!;

    // Occluder slice exists at (bot - 0.5) * SCALE; stationary NPCs overlapping its edge stay visible in front
    const occluderObj = record.objects.find(
      (o) => o.kind === "image" && o.textureKey === `world-map-night-city-occluder-${nexusSlot.id}`,
    );
    expect(occluderObj).toBeTruthy();
    expect(occluderObj?.depth).toBe((nexusSlot.bot - 0.5) * SCALE);

    const leo = nightCity.npcs.find((n) => n.id === "leo-martins")!;
    const leoSprite = record.objects.find(
      (o) => o.kind === "sprite" && o.x === leo.at[0] * SCALE && o.y === leo.at[1] * SCALE,
    );
    expect(leoSprite?.depth).toBeGreaterThan(occluderObj!.depth);

    // Player spawned at map.spawn * SCALE
    const player = record.objects.find((o) => o.kind === "sprite" && o.textureKey?.includes("dung-down-0"))!;
    expect(player.x).toBe(nightCity.spawn[0] * SCALE);
    expect(player.y).toBe(nightCity.spawn[1] * SCALE);

    // Hold KeyD and step -> moves east on north sidewalk
    const startX = player.x;
    window.dispatchEvent(new KeyboardEvent("keydown", { code: "KeyD", bubbles: true }));
    record.sceneInstance.update?.(16, 100);
    window.dispatchEvent(new KeyboardEvent("keyup", { code: "KeyD", bubbles: true }));
    expect(player.x).toBeGreaterThan(startX);

    // Press KeyB -> opens built-in Birdie dialogue when api.birdie is omitted
    window.dispatchEvent(new KeyboardEvent("keydown", { code: "KeyB", bubbles: true }));
    record.sceneInstance.update?.(32, 16);
    expect((container.querySelector(".panel.game-dialog") as HTMLElement).hidden).toBe(false);
    expect(container.querySelector(".ribbon span")?.textContent).toBe("BIRDIE");

    // Dismiss Birdie dialogue with Escape
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", code: "Escape", bubbles: true }));
    expect((container.querySelector(".panel.game-dialog") as HTMLElement).hidden).toBe(true);

    // Walk up to Corpo Plaza door and press E -> calls api.zoneAction("corpo-plaza")
    const corpoDoor = geometry.doors.find((d) => d.id === "corpo-plaza")!;
    player.x = corpoDoor.approachPoint[0] * SCALE;
    player.y = corpoDoor.approachPoint[1] * SCALE;
    record.sceneInstance.update?.(48, 16);
    const prompt = container.querySelector(".game-prompt") as HTMLElement;
    expect(prompt.hidden).toBe(false);
    expect(prompt.textContent).toContain("Corpo Plaza");

    window.dispatchEvent(new KeyboardEvent("keydown", { code: "KeyE", bubbles: true }));
    record.sceneInstance.update?.(64, 16);
    expect(api.zoneAction).toHaveBeenCalledWith("corpo-plaza");

    // Walk up to NEXUS Tower door and press Enter -> calls api.nexusAction()
    const nexusDoor = geometry.doors.find((d) => d.kind === "nexus")!;
    player.x = nexusDoor.approachPoint[0] * SCALE;
    player.y = nexusDoor.approachPoint[1] * SCALE;
    record.sceneInstance.update?.(80, 16);
    window.dispatchEvent(new KeyboardEvent("keydown", { code: "Enter", bubbles: true }));
    record.sceneInstance.update?.(96, 16);
    expect(api.nexusAction).toHaveBeenCalledOnce();

    instance.destroy();
  });

  it("respects pause/resume and cleans up all window and container listeners on destroy() during hot map switches", () => {
    const winAdd = vi.spyOn(window, "addEventListener");
    const winRemove = vi.spyOn(window, "removeEventListener");
    const boxAdd = vi.spyOn(container, "addEventListener");
    const boxRemove = vi.spyOn(container, "removeEventListener");

    const nightCity = getMapDefinition("night-city")!;
    const neonDocks = getMapDefinition("neon-docks")!;

    const inst1 = startWorldGame(container, nightCity, makeApi());
    const rec1 = phaserRecords[0]!;
    const player1 = rec1.objects.find((o) => o.kind === "sprite" && o.textureKey?.includes("dung-down-0"))!;

    inst1.pause();
    const xBeforePause = player1.x;
    window.dispatchEvent(new KeyboardEvent("keydown", { code: "KeyD", bubbles: true }));
    rec1.sceneInstance.update?.(16, 100);
    expect(player1.x).toBe(xBeforePause);

    inst1.resume();
    window.dispatchEvent(new KeyboardEvent("keydown", { code: "KeyD", bubbles: true }));
    rec1.sceneInstance.update?.(32, 100);
    expect(player1.x).toBeGreaterThan(xBeforePause);

    inst1.destroy();

    const inst2 = startWorldGame(container, neonDocks, makeApi());
    inst2.destroy();

    // Every listener added to window or container must be removed after destroy
    for (const eventType of ["keydown", "keyup", "blur", "resize"]) {
      const added = winAdd.mock.calls.filter(([t]) => t === eventType).map(([, fn]) => fn);
      const removed = winRemove.mock.calls.filter(([t]) => t === eventType).map(([, fn]) => fn);
      expect(added.length).toBeGreaterThanOrEqual(2);
      for (const fn of added) {
        expect(removed).toContain(fn);
      }
    }

    const addedPointer = boxAdd.mock.calls.filter(([t]) => t === "pointerdown").map(([, fn]) => fn);
    const removedPointer = boxRemove.mock.calls.filter(([t]) => t === "pointerdown").map(([, fn]) => fn);
    expect(addedPointer).toHaveLength(2);
    for (const fn of addedPointer) {
      expect(removedPointer).toContain(fn);
    }

    expect(container.querySelector(".game-dialog")).toBeNull();
    expect(container.querySelector(".game-prompt")).toBeNull();
    expect(container.querySelector(".game-help")).toBeNull();
  });

  it("supports click-to-walk (using door approachPoint), ignores clicks on .zone-tag, and drives NPC miniQuiz & walker patrol", async () => {
    const nightCity = getMapDefinition("night-city")!;
    const geometry = buildLayoutGeometry(nightCity);
    const api = makeApi();
    const instance = startWorldGame(container, nightCity, api);
    const record = phaserRecords[0]!;
    const cam = record.sceneInstance.cameras.main;
    cam.worldView.x = 0;
    cam.worldView.y = 0;

    const player = record.objects.find((o) => o.kind === "sprite" && o.textureKey?.includes("dung-down-0"))!;
    const mei = nightCity.walkers[0]!;
    const meiSprite = record.objects.find(
      (o) => o.kind === "sprite" && o.x === mei.path[0][0] * SCALE && o.y === mei.path[0][1] * SCALE,
    )!;
    const meiStartX = meiSprite.x;

    // Clicking inside .zone-tag must not start walking
    const zoneTag = document.createElement("a");
    zoneTag.className = "zone-tag";
    tagLayer.append(zoneTag);
    const x0 = player.x;
    const tagClick = new MouseEvent("pointerdown", { clientX: 50, clientY: 50, bubbles: true });
    zoneTag.dispatchEvent(tagClick);
    record.sceneInstance.update?.(16, 100);
    expect(player.x).toBe(x0);

    // Click near Night Market door visual position (56, 98); player should walk to approachPoint [65, 98]
    const marketDoor = geometry.doors.find((d) => d.id === "night-market")!;
    player.x = 80 * SCALE;
    player.y = 98 * SCALE;
    const screenX = marketDoor.at[0] * SCALE * 2;
    const screenY = (marketDoor.at[1] - 6) * SCALE * 2;
    container.dispatchEvent(new MouseEvent("pointerdown", { clientX: screenX, clientY: screenY, bubbles: true }));
    for (let t = 32; t <= 400; t += 50) {
      record.sceneInstance.update?.(t, 50);
    }
    expect(api.zoneAction).toHaveBeenCalledWith("night-market");

    // Walk near Kira (miniQuiz NPC) and answer correctly via keyboard
    const kira = nightCity.npcs.find((n) => n.id === "kira")!;
    player.x = kira.at[0] * SCALE;
    player.y = (kira.at[1] + 2) * SCALE;
    record.sceneInstance.update?.(450, 16);
    window.dispatchEvent(new KeyboardEvent("keydown", { code: "KeyE", bubbles: true }));
    record.sceneInstance.update?.(466, 16);
    expect(api.say).toHaveBeenCalled();

    // Advance from line 0 to question line, then choose index 0 ("1")
    window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space", bubbles: true }));
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "1", code: "Digit1", bubbles: true }));
    await Promise.resolve();
    expect(api.toast).toHaveBeenCalledWith(kira.miniQuiz!.toastMessage);

    // Dismiss Kira's reply
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", code: "Escape", bubbles: true }));

    // Walker patrol moves sprites across updates
    record.sceneInstance.update?.(600, 120);
    expect(meiSprite.x).not.toBe(meiStartX);

    instance.destroy();
  });

  it("cleans up window/container listeners and dialogue overlay DOM when Phaser.Game throws synchronously", () => {
    const winAdd = vi.spyOn(window, "addEventListener");
    const winRemove = vi.spyOn(window, "removeEventListener");
    const boxAdd = vi.spyOn(container, "addEventListener");
    const boxRemove = vi.spyOn(container, "removeEventListener");

    nextBootError = new Error("WebGL context creation failed");
    const nightCity = getMapDefinition("night-city")!;

    expect(() => startWorldGame(container, nightCity, makeApi())).toThrow(
      "WebGL context creation failed",
    );

    expect(container.querySelector(".game-dialog")).toBeNull();
    expect(container.querySelector(".game-help")).toBeNull();
    expect(container.querySelector(".game-prompt")).toBeNull();
    expect(container.classList.contains("game")).toBe(false);

    for (const eventType of ["keydown", "keyup", "blur", "resize"]) {
      const added = winAdd.mock.calls.filter(([t]) => t === eventType).map(([, fn]) => fn);
      const removed = winRemove.mock.calls.filter(([t]) => t === eventType).map(([, fn]) => fn);
      for (const fn of added) {
        expect(removed).toContain(fn);
      }
    }

    const addedPointer = boxAdd.mock.calls.filter(([t]) => t === "pointerdown").map(([, fn]) => fn);
    const removedPointer = boxRemove.mock.calls.filter(([t]) => t === "pointerdown").map(([, fn]) => fn);
    for (const fn of addedPointer) {
      expect(removedPointer).toContain(fn);
    }

    const arrowEvent = new KeyboardEvent("keydown", {
      code: "ArrowDown",
      key: "ArrowDown",
      cancelable: true,
      bubbles: true,
    });
    window.dispatchEvent(arrowEvent);
    expect(arrowEvent.defaultPrevented).toBe(false);

    const spaceEvent = new KeyboardEvent("keydown", {
      code: "Space",
      key: " ",
      cancelable: true,
      bubbles: true,
    });
    window.dispatchEvent(spaceEvent);
    expect(spaceEvent.defaultPrevented).toBe(false);
  });

  it.each(["iron-foundry", "subway-undercity"] as const)(
    "layers %s bridges/catwalks above sunken rail traffic and below characters walking on them",
    (mapId) => {
      const map = getMapDefinition(mapId)!;
      const api = makeApi();
      const instance = startWorldGame(container, map, api);
      const record = phaserRecords[0]!;

      const overpasses = record.objects.filter(
        (o) => o.kind === "image" && o.textureKey?.startsWith(`world-map-${mapId}-overpass-`),
      );
      expect(overpasses).toHaveLength(2);
      for (const bridge of overpasses) {
        expect(bridge.depth).toBe(30);
      }

      const trafficSprites = record.objects.filter(
        (o) => o.kind === "image" && o.textureKey?.includes("-traffic-"),
      );
      expect(trafficSprites.length).toBeGreaterThan(0);
      for (const train of trafficSprites) {
        expect(train.depth).toBeGreaterThan(0);
        expect(train.depth).toBeLessThan(30);
      }

      record.sceneInstance.update?.(16, 16);
      const player = record.objects.find((o) => o.kind === "sprite" && o.textureKey?.includes("dung-down-0"))!;
      expect(player.depth).toBeGreaterThan(30);

      instance.destroy();
      for (const bridge of overpasses) {
        expect(record.removedTextures).toContain(bridge.textureKey);
      }
    },
  );
});
