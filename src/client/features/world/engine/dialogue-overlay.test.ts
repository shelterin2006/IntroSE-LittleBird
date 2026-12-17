import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createDialogueOverlay, renderFormattedText } from "./dialogue-overlay";

describe("renderFormattedText", () => {
  let host: HTMLDivElement;

  beforeEach(() => {
    host = document.createElement("div");
    document.body.append(host);
  });

  afterEach(() => {
    host.remove();
  });

  it("renders <b> and <span class=\"mute\"> as real DOM elements while preserving plain text", () => {
    renderFormattedText(
      host,
      'Prefix <b>bold note</b> middle <span class="mute">(Part 2 · quiet)</span> suffix.',
    );

    expect(host.querySelectorAll("b")).toHaveLength(1);
    expect(host.querySelector("b")?.textContent).toBe("bold note");
    const muted = host.querySelectorAll("span.mute");
    expect(muted).toHaveLength(1);
    expect(muted[0]?.textContent).toBe("(Part 2 · quiet)");
    expect(host.textContent).toBe("Prefix bold note middle (Part 2 · quiet) suffix.");
  });

  it("renders <img ...> and <script> payloads literally as plain text without creating elements", () => {
    const payload =
      'Say <img src=x onerror=alert(1)> and <script>window.__xss=true</script> and <b><img src=y></b>!';
    renderFormattedText(host, payload);

    expect(host.querySelector("img")).toBeNull();
    expect(host.querySelector("script")).toBeNull();
    expect(host.querySelector("b")).toBeNull();
    expect(host.textContent).toBe(payload);
  });

  it("escapes attributed variants of b/span and replaces prior DOM content cleanly", () => {
    renderFormattedText(host, "<b>first</b>");
    renderFormattedText(host, '<b onclick="alert(1)">nope</b> <span class="mute" onmouseover="x()">also nope</span>');

    expect(host.querySelector("b")).toBeNull();
    expect(host.querySelector("span")).toBeNull();
    expect(host.textContent).toBe('<b onclick="alert(1)">nope</b> <span class="mute" onmouseover="x()">also nope</span>');
  });
});

describe("createDialogueOverlay", () => {
  let container: HTMLDivElement;

  beforeEach(() => {
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
    container = document.createElement("div");
    document.body.append(container);
  });

  afterEach(() => {
    container.remove();
    vi.restoreAllMocks();
  });

  it("creates overlay DOM nodes and renders character or Birdie canvas portraits without data-art/data-person globals", async () => {
    const overlay = createDialogueOverlay(container);

    expect(container.classList.contains("game")).toBe(true);
    expect(container.querySelector(".game-prompt")).toBeTruthy();
    expect(container.querySelector(".panel.game-dialog")).toBeTruthy();
    expect(container.querySelector(".game-help")).toBeTruthy();

    const p1 = overlay.talk("Grace Lee", "grace", ["Line <b>one</b>"]);
    const dialog = container.querySelector(".panel.game-dialog") as HTMLElement;
    expect(dialog.hidden).toBe(false);
    expect(dialog.querySelector(".ribbon span")?.textContent).toBe("GRACE LEE");
    const portraitCanvas = dialog.querySelector(".game-portrait canvas") as HTMLCanvasElement | null;
    expect(portraitCanvas).toBeTruthy();
    expect(portraitCanvas?.hasAttribute("data-person")).toBe(false);
    expect(portraitCanvas?.hasAttribute("data-art")).toBe(false);
    expect(portraitCanvas?.width).toBe(16 * 6);

    dialog.click();
    await expect(p1).resolves.toBe(-1);
    expect(dialog.hidden).toBe(true);

    const p2 = overlay.talk("Birdie", null, ["Tip from Birdie"]);
    const birdCanvas = dialog.querySelector(".game-portrait canvas") as HTMLCanvasElement | null;
    expect(birdCanvas).toBeTruthy();
    expect(birdCanvas?.hasAttribute("data-art")).toBe(false);
    expect(birdCanvas?.width).toBe(12 * 6);

    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", code: "Escape", bubbles: true }));
    await expect(p2).resolves.toBe(-1);

    overlay.destroy();
  });

  it("resolves choice index on click after advancing to the last line", async () => {
    const overlay = createDialogueOverlay(container);
    const promise = overlay.talk(
      "Kira",
      "p2",
      ["First line", 'Second <span class="mute">line</span>'],
      ["Platform three", "Train all night", "Eleven forty-five"],
    );

    const dialog = container.querySelector(".panel.game-dialog") as HTMLElement;
    expect(dialog.querySelectorAll(".game-choices .opt")).toHaveLength(0);

    // Advance from line 1 to line 2
    dialog.click();
    const options = dialog.querySelectorAll(".game-choices .opt");
    expect(options).toHaveLength(3);
    expect(dialog.querySelector(".game-text .mute")?.textContent).toBe("line");

    (options[1] as HTMLElement).click();
    await expect(promise).resolves.toBe(1);
    expect(dialog.hidden).toBe(true);

    overlay.destroy();
  });

  it("resolves choice index on digit keys 1-4 (both key and Digit/Numpad code)", async () => {
    const overlay = createDialogueOverlay(container);

    const p1 = overlay.talk("Rook", "rook", ["Pick a gig"], ["One", "Two", "Three", "Four"]);
    // Out-of-range digit or unrelated key is ignored; valid digit 3 resolves index 2.
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "5", code: "Digit5", bubbles: true }));
    expect(overlay.isTalking()).toBe(true);
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "3", code: "Digit3", bubbles: true }));
    await expect(p1).resolves.toBe(2);

    const p2 = overlay.talk("Rook", "rook", ["Numpad test"], ["First", "Second"]);
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "2", code: "Numpad2", bubbles: true }));
    await expect(p2).resolves.toBe(1);

    // Key-only synthetic event (without code) also works
    const p3 = overlay.talk("Rook", "rook", ["Key-only test"], ["A", "B", "C", "D"]);
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "4", bubbles: true }));
    await expect(p3).resolves.toBe(3);

    overlay.destroy();
  });

  it("advances lines via Space and Enter keys and closes with -1 when there are no choices", async () => {
    const overlay = createDialogueOverlay(container);
    const promise = overlay.talk("Mei", "p4", ["First", "Second"]);

    window.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space", bubbles: true }));
    expect(overlay.isTalking()).toBe(true);
    expect(container.querySelector(".game-text")?.textContent).toBe("Second");

    window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", code: "Enter", bubbles: true }));
    await expect(promise).resolves.toBe(-1);
    expect(overlay.isTalking()).toBe(false);

    overlay.destroy();
  });

  it("keeps a scrollable line open when clicked and resets scroll on advance", async () => {
    const overlay = createDialogueOverlay(container);
    const firstLine = "A long dialogue line.";
    const promise = overlay.talk("Mei", "p4", [firstLine, "Next line"]);
    const dialog = container.querySelector<HTMLElement>(".game-dialog")!;
    const text = dialog.querySelector<HTMLElement>(".game-text")!;
    Object.defineProperties(text, {
      clientHeight: { value: 100 },
      scrollHeight: { value: 200 },
    });
    text.scrollTop = 60;

    text.click();
    expect(text.textContent).toBe(firstLine);
    expect(text.scrollTop).toBe(60);

    dialog.click();
    expect(text.textContent).toBe("Next line");
    expect(text.scrollTop).toBe(0);

    overlay.destroy();
    await expect(promise).resolves.toBe(-1);
  });

  it("ignores keys while an <input>, <textarea>, or <select> is focused", async () => {
    const overlay = createDialogueOverlay(container);
    const promise = overlay.talk("Kira", "p2", ["Question"], ["Option A", "Option B"]);

    const input = document.createElement("input");
    const textarea = document.createElement("textarea");
    const select = document.createElement("select");
    document.body.append(input, textarea, select);

    try {
      input.focus();
      input.dispatchEvent(new KeyboardEvent("keydown", { key: "1", code: "Digit1", bubbles: true }));
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "2", code: "Digit2", bubbles: true }));
      expect(overlay.isTalking()).toBe(true);

      textarea.focus();
      textarea.dispatchEvent(new KeyboardEvent("keydown", { key: " ", code: "Space", bubbles: true }));
      expect(overlay.isTalking()).toBe(true);

      select.focus();
      select.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", code: "Escape", bubbles: true }));
      expect(overlay.isTalking()).toBe(true);

      // Blur input and press 1 -> now resolves!
      select.blur();
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "1", code: "Digit1", bubbles: true }));
      await expect(promise).resolves.toBe(0);
    } finally {
      input.remove();
      textarea.remove();
      select.remove();
      overlay.destroy();
    }
  });

  it("updates prompt safely without innerHTML and removes all DOM nodes and listeners on destroy()", async () => {
    const addSpy = vi.spyOn(window, "addEventListener");
    const removeSpy = vi.spyOn(window, "removeEventListener");

    const overlay = createDialogueOverlay(container);
    overlay.setPrompt({ label: 'Talk to <img src=x onerror=alert(1)>', leftPx: 120, topPx: 80 });

    const prompt = container.querySelector(".game-prompt") as HTMLElement;
    expect(prompt.hidden).toBe(false);
    expect(prompt.querySelector("img")).toBeNull();
    expect(prompt.textContent).toBe("E · Talk to <img src=x onerror=alert(1)>");
    expect(prompt.style.left).toBe("120px");
    expect(prompt.style.top).toBe("80px");

    const pending = overlay.talk("Grace Lee", "grace", ["Stay?"], ["Yes", "No"]);
    overlay.destroy();

    await expect(pending).resolves.toBe(-1);
    expect(container.querySelector(".game-prompt")).toBeNull();
    expect(container.querySelector(".game-dialog")).toBeNull();
    expect(container.querySelector(".game-help")).toBeNull();
    expect(container.classList.contains("game")).toBe(false);

    const addedKeydown = addSpy.mock.calls.filter(([type]) => type === "keydown").map(([, fn]) => fn);
    const removedKeydown = removeSpy.mock.calls.filter(([type]) => type === "keydown").map(([, fn]) => fn);
    for (const fn of addedKeydown) {
      expect(removedKeydown).toContain(fn);
    }

    // Calling destroy twice is a safe no-op and subsequent key events do nothing.
    expect(() => overlay.destroy()).not.toThrow();
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "1", code: "Digit1", bubbles: true }));
  });
});

function extractCssBlocks(css: string, selector: string): string[] {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const pattern = new RegExp(`(^|\\}|\\s)${escaped}\\s*\\{([^}]*)\\}`, "gm");
  const matches: string[] = [];
  let match: RegExpExecArray | null;
  while ((match = pattern.exec(css)) !== null) {
    matches.push(match[2] ?? "");
  }
  return matches;
}

describe("world HUD and help bar CSS layout", () => {
  it("anchors .game-help at bottom-left below .game-dialog instead of behind .map-switcher-bar, and wraps .map-switcher-bar", () => {
    const themeCss = readFileSync(resolve(import.meta.dirname, "../../../styles/theme.css"), "utf8");
    const stylesCss = readFileSync(resolve(import.meta.dirname, "../../../styles.css"), "utf8");
    const combined = `${themeCss}\n${stylesCss}`;

    const helpBlocks = [
      ...extractCssBlocks(combined, ".game-help"),
      ...extractCssBlocks(combined, ".world-map .game-help"),
    ];
    expect(helpBlocks.length).toBeGreaterThanOrEqual(1);
    const mergedHelp = helpBlocks.join(";");

    expect(mergedHelp).not.toMatch(/top\s*:\s*12px/);
    expect(mergedHelp).toMatch(/bottom\s*:\s*12px/);
    expect(mergedHelp).toMatch(/left\s*:\s*16px/);
    expect(mergedHelp).toMatch(/top\s*:\s*auto/);

    const helpZMatch = [...mergedHelp.matchAll(/z-index\s*:\s*(\d+)/g)].pop();
    const dialogBlocks = [
      ...extractCssBlocks(combined, ".game-dialog"),
      ...extractCssBlocks(combined, ".world-map .game-dialog"),
    ].join(";");
    const dialogZMatch = [...dialogBlocks.matchAll(/z-index\s*:\s*(\d+)/g)].pop();
    expect(Number(helpZMatch?.[1])).toBeGreaterThanOrEqual(3);
    expect(Number(dialogZMatch?.[1])).toBeGreaterThan(Number(helpZMatch?.[1]));

    // Desktop .map-switcher-bar (outside @media blocks) must wrap so 961px-1100px never clips.
    const desktopStyles = stylesCss.replace(/@media[^{]+\{(?:[^{}]*\{[^}]*\})*[^}]*\}/g, "");
    const switcherBlocks = extractCssBlocks(desktopStyles, ".map-switcher-bar");
    expect(switcherBlocks.length).toBeGreaterThanOrEqual(1);
    expect(switcherBlocks.join(";")).toMatch(/flex-wrap\s*:\s*wrap/);
  });
});
