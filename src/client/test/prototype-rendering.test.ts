import { readFileSync } from "node:fs";
import { expect, test } from "vitest";

const city = readFileSync("public/prototype/city.js", "utf8");

test("sector overlays render names as text and keep the level chips", () => {
  const render = new Function("document", "window", "layer", `${city}
    SECTORS[0].name = "Research <em>Lab</em>";
    renderSectorOverlays(layer);
  `);
  const layer = document.createElement("div");
  render(document, new EventTarget(), layer);

  const tag = layer.querySelector(".sector-tag");
  expect(tag?.firstChild?.textContent).toBe("Research <em>Lab</em>");
  expect(tag?.querySelector("em")).toBeNull();
  expect(tag?.querySelector(".chip.lv")?.textContent).toMatch(/^LV/);
  expect(layer.querySelector(".lock canvas")?.getAttribute("data-art")).toBe("padlock");
});

test("prototype dialogue keeps permitted emphasis and displays other markup literally", () => {
  const render = new Function("document", "window", "container", "copy", `${city}
    renderFormattedText(container, copy);
  `);
  const dialogue = document.createElement("div");
  const copy = '<b>Train</b> at <span class="mute">the station</span> <em>today</em>';
  render(document, new EventTarget(), dialogue, copy);

  expect(dialogue.querySelector("b")?.textContent).toBe("Train");
  expect(dialogue.querySelector(".mute")?.textContent).toBe("the station");
  expect(dialogue.querySelector("em")).toBeNull();
  expect(dialogue.textContent).toBe("Train at the station <em>today</em>");
});
