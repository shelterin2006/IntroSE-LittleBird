import {
  createIconCanvas,
  createPersonFrameCanvas,
  PEOPLE,
  type PersonKey,
} from "../art/sprites";

export type Talk = (
  name: string,
  who: string | null,
  lines: string[],
  choices?: string[],
) => Promise<number>;

export interface PromptState {
  label: string;
  leftPx: number;
  topPx: number;
}

export interface DialogueOverlay {
  talk: Talk;
  isTalking(): boolean;
  currentSpeaker(): string | null;
  currentSpeakerName(): string | null;
  setPrompt(promptState: PromptState | null): void;
  setActive(active: boolean): void;
  hasConsumedEvent(event: Event): boolean;
  destroy(): void;
}

const PORTRAIT_SCALE = 6;
const MAX_CHOICES = 4;
const FORMATTED_TOKEN_RE = /<b>([^<>]*)<\/b>|<span class="mute">([^<>]*)<\/span>/g;
const DIGIT_CODES = [
  ["Digit1", "Numpad1"],
  ["Digit2", "Numpad2"],
  ["Digit3", "Numpad3"],
  ["Digit4", "Numpad4"],
] as const;

/** Returns true when keyboard focus or the event target is a form/editable control. */
export function isTypingTarget(target: EventTarget | null): boolean {
  const active = typeof document !== "undefined" ? document.activeElement : null;
  for (const candidate of [target, active]) {
    if (!candidate || typeof (candidate as Element).tagName !== "string") continue;
    const el = candidate as HTMLElement;
    if (/^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName) || el.isContentEditable) {
      return true;
    }
  }
  return false;
}

function uiNode<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className: string,
  ...children: (Node | string)[]
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) node.className = className;
  node.append(...children);
  return node;
}

function isPersonKey(value: string): value is PersonKey {
  return Object.prototype.hasOwnProperty.call(PEOPLE, value);
}

function createPortraitCanvas(who: string | null): HTMLCanvasElement {
  if (who && isPersonKey(who)) {
    return createPersonFrameCanvas(who, [], PORTRAIT_SCALE);
  }
  return createIconCanvas("bird", PORTRAIT_SCALE);
}

/**
 * Safely renders a copy line into a DOM element without innerHTML.
 * Only `<b>...</b>` and `<span class="mute">...</span>` become elements;
 * all other markup and HTML payloads render literally as text nodes.
 */
export function renderFormattedText(container: HTMLElement, line: string): void {
  const fragment = document.createDocumentFragment();
  let offset = 0;

  for (const match of line.matchAll(FORMATTED_TOKEN_RE)) {
    const token = match[0];
    const bold = match[1];
    const muted = match[2];
    const index = match.index ?? 0;

    if (index > offset) {
      fragment.append(document.createTextNode(line.slice(offset, index)));
    }
    if (bold !== undefined) {
      fragment.append(uiNode("b", "", document.createTextNode(bold)));
    } else if (muted !== undefined) {
      fragment.append(uiNode("span", "mute", document.createTextNode(muted)));
    }
    offset = index + token.length;
  }

  if (offset < line.length) {
    fragment.append(document.createTextNode(line.slice(offset)));
  }

  container.replaceChildren(fragment);
}

function resolveDigitIndex(e: KeyboardEvent): number {
  for (let i = 0; i < DIGIT_CODES.length; i += 1) {
    const [digit, numpad] = DIGIT_CODES[i]!;
    if (e.code === digit || e.code === numpad || e.key === String(i + 1)) {
      return i;
    }
  }
  return -1;
}

function isAdvanceKey(e: KeyboardEvent): boolean {
  return (
    e.code === "KeyE" ||
    e.code === "Space" ||
    e.code === "Enter" ||
    e.code === "NumpadEnter" ||
    e.key === " " ||
    e.key === "Enter" ||
    e.key === "e" ||
    e.key === "E"
  );
}

interface ActiveDialogue {
  speakerName: string;
  who: string | null;
  lines: string[];
  index: number;
  choices: string[];
  resolve: (choiceIndex: number) => void;
}

/**
 * Mounts the game interaction prompt, dialogue box, and control help bar onto `container`.
 * Uses `art/sprites.ts` canvas helpers and cleans up all DOM nodes and listeners on `destroy()`.
 */
export function createDialogueOverlay(container: HTMLElement): DialogueOverlay {
  container.classList.add("game");
  container.tabIndex = -1;

  const prompt = uiNode("div", "game-prompt");
  prompt.hidden = true;

  const portrait = uiNode("div", "panel-ornate game-portrait");
  const speakerLabel = document.createElement("span");
  const ribbon = uiNode("div", "abs", uiNode("div", "ribbon", speakerLabel));
  Object.assign(ribbon.style, { left: "132px", top: "-38px" });

  const textBox = uiNode("div", "game-text");
  textBox.tabIndex = 0;
  const choicesBox = uiNode("div", "game-choices");
  const nextTri = uiNode("span", "tri down");
  const arrowWrap = uiNode("div", "abs", nextTri);
  Object.assign(arrowWrap.style, { right: "14px", bottom: "10px" });

  const dialog = uiNode("div", "panel game-dialog", portrait, ribbon, textBox, choicesBox, arrowWrap);
  dialog.hidden = true;

  const help = uiNode("div", "game-help");
  renderFormattedText(
    help,
    "<b>WASD</b> / <b>↑↓←→</b> or <b>click</b> to walk · <b>E</b> talk / use · <b>B</b> Birdie · <b>1–4</b> choose",
  );

  container.append(prompt, dialog, help);

  let active = true;
  let destroyed = false;
  let talking: ActiveDialogue | null = null;
  const consumedEvents = new WeakSet<Event>();

  const close = (result: number) => {
    const current = talking;
    if (!current) return;
    talking = null;
    dialog.hidden = true;
    choicesBox.replaceChildren();
    current.resolve(result);
  };

  const choose = (choiceIndex: number) => {
    if (
      talking &&
      talking.index === talking.lines.length - 1 &&
      choiceIndex >= 0 &&
      choiceIndex < talking.choices.length
    ) {
      close(choiceIndex);
    }
  };

  const renderLine = () => {
    const current = talking;
    if (!current) return;

    const isLast = current.index === current.lines.length - 1;
    const lineText = current.lines[current.index] ?? "";
    renderFormattedText(textBox, lineText);
    textBox.scrollTop = 0;
    choicesBox.replaceChildren();
    choicesBox.scrollTop = 0;

    if (isLast) {
      current.choices.slice(0, MAX_CHOICES).forEach((choiceText, idx) => {
        const option = uiNode(
          "div",
          "opt",
          uiNode("span", "k", String(idx + 1)),
          uiNode("span", "", document.createTextNode(choiceText)),
        );
        option.setAttribute("role", "button");
        option.tabIndex = 0;
        option.dataset.k = String(idx);
        option.addEventListener("click", () => choose(idx));
        option.addEventListener("keydown", (event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            event.stopPropagation();
            choose(idx);
          }
        });
        choicesBox.append(option);
      });
    }

    nextTri.style.visibility = isLast && current.choices.length > 0 ? "hidden" : "visible";
  };

  const advance = () => {
    if (!talking) return;
    if (talking.index < talking.lines.length - 1) {
      talking.index += 1;
      renderLine();
      return;
    }
    if (talking.choices.length === 0) {
      close(-1);
    }
  };

  const onDialogClick = (event: MouseEvent) => {
    if (event.target instanceof Element && (event.target.closest(".game-choices") ||
      (textBox.contains(event.target) && textBox.scrollHeight > textBox.clientHeight))) return;
    advance();
  };

  const onKeyDown = (event: KeyboardEvent) => {
    if (destroyed || !active || !talking || isTypingTarget(event.target) || event.repeat) {
      return;
    }

    const digitIndex = resolveDigitIndex(event);
    if (digitIndex >= 0) {
      if (talking.index === talking.lines.length - 1 && digitIndex < talking.choices.length) {
        consumedEvents.add(event);
        event.preventDefault();
        choose(digitIndex);
      }
      return;
    }

    if (event.code === "Escape" || event.key === "Escape") {
      consumedEvents.add(event);
      event.preventDefault();
      close(-1);
      return;
    }

    if (isAdvanceKey(event)) {
      consumedEvents.add(event);
      event.preventDefault();
      advance();
    }
  };

  dialog.addEventListener("click", onDialogClick);
  window.addEventListener("keydown", onKeyDown);

  const talk: Talk = (name, who, lines, choices = []) => {
    if (destroyed) return Promise.resolve(-1);
    if (talking) close(-1);

    return new Promise((resolve) => {
      prompt.hidden = true;
      dialog.hidden = false;
      speakerLabel.textContent = name.toUpperCase();
      portrait.replaceChildren(createPortraitCanvas(who));

      talking = {
        speakerName: name,
        who,
        lines: lines.length > 0 ? [...lines] : [""],
        index: 0,
        choices: choices.slice(0, MAX_CHOICES),
        resolve,
      };
      renderLine();
    });
  };

  return {
    talk,
    isTalking: () => talking !== null,
    currentSpeaker: () => talking?.who ?? null,
    currentSpeakerName: () => talking?.speakerName ?? null,
    setPrompt(promptState) {
      if (destroyed || !promptState || talking) {
        prompt.hidden = true;
        return;
      }
      prompt.hidden = false;
      prompt.replaceChildren(
        uiNode("b", "", "E"),
        document.createTextNode(` · ${promptState.label}`),
      );
      prompt.style.left = `${promptState.leftPx}px`;
      prompt.style.top = `${promptState.topPx}px`;
    },
    setActive(nextActive) {
      active = nextActive && !destroyed;
    },
    hasConsumedEvent: (event) => consumedEvents.has(event),
    destroy() {
      if (destroyed) return;
      destroyed = true;
      active = false;
      if (talking) close(-1);
      dialog.removeEventListener("click", onDialogClick);
      window.removeEventListener("keydown", onKeyDown);
      prompt.remove();
      dialog.remove();
      help.remove();
      container.classList.remove("game");
    },
  };
}
