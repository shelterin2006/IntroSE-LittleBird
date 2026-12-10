import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { render } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, describe, expect, test, vi } from "vitest";
import { AuthLayout } from "../../auth/AuthLayout";
import { LandingPage } from "../../auth/LandingPage";
import { CharacterPortrait, MapBackdrop, PixelIcon } from "./PixelCanvas";

const THIS_DIR = dirname(fileURLToPath(import.meta.url));
const CLIENT_INDEX_HTML = resolve(THIS_DIR, "../../../index.html");

afterEach(() => {
  vi.restoreAllMocks();
});

describe("PixelCanvas components", () => {
  test("PixelIcon renders bird @ x3 as 36x33 without prototype window script", () => {
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
    const { container } = render(<PixelIcon name="bird" scale={3} aria-hidden="true" />);
    const canvas = container.querySelector("canvas");
    expect(canvas).not.toBeNull();
    expect(canvas?.width).toBe(36);
    expect(canvas?.height).toBe(33);
  });

  test("CharacterPortrait renders leo @ x6 as 96x96 without prototype window script", () => {
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
    const { container } = render(<CharacterPortrait who="leo" scale={6} aria-hidden="true" />);
    const canvas = container.querySelector("canvas");
    expect(canvas).not.toBeNull();
    expect(canvas?.width).toBe(96);
    expect(canvas?.height).toBe(96);
  });

  test("MapBackdrop defaults to 1296x816 dark backdrop and supports custom renderer", () => {
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
    const { container, rerender } = render(<MapBackdrop mapId="night-city" mode="map" />);
    const canvas = container.querySelector("canvas");
    expect(canvas).not.toBeNull();
    expect(canvas?.width).toBe(1296);
    expect(canvas?.height).toBe(816);

    const customRenderer = vi.fn();
    rerender(<MapBackdrop mapId="sector-1" mode="scene" renderer={customRenderer} />);
    expect(customRenderer).toHaveBeenCalledTimes(1);
    expect(customRenderer).toHaveBeenCalledWith(canvas, "sector-1", "scene");
  });

  test("PixelIcon and CharacterPortrait draw pixels when 2D context is available", () => {
    const fillRect = vi.fn();
    const clearRect = vi.fn();
    const mockCtx = {
      fillStyle: "",
      imageSmoothingEnabled: true,
      fillRect,
      clearRect,
    } as unknown as CanvasRenderingContext2D;

    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(mockCtx);

    render(
      <>
        <PixelIcon name="chip1" scale={3} />
        <CharacterPortrait who="examiner" scale={6} />
      </>,
    );

    expect(clearRect).toHaveBeenCalled();
    expect(fillRect).toHaveBeenCalled();
    expect(mockCtx.imageSmoothingEnabled).toBe(false);
  });

  test("MapBackdrop renders distinct district palettes via drawMapCanvas and falls back to night-city", () => {
    const createMockCtx = (colors: Set<string>) => {
      let currentFillStyle = "";
      return {
        globalAlpha: 1,
        globalCompositeOperation: "source-over",
        imageSmoothingEnabled: true,
        set fillStyle(val: string) {
          currentFillStyle = val;
          if (typeof val === "string") colors.add(val.toLowerCase());
        },
        get fillStyle() {
          return currentFillStyle;
        },
        fillRect: vi.fn(),
        clearRect: vi.fn(),
        save: vi.fn(),
        restore: vi.fn(),
        translate: vi.fn(),
        scale: vi.fn(),
        beginPath: vi.fn(),
        ellipse: vi.fn(),
        fill: vi.fn(),
        createRadialGradient: vi.fn(() => ({ addColorStop: vi.fn() })),
        createLinearGradient: vi.fn(() => ({ addColorStop: vi.fn() })),
      } as unknown as CanvasRenderingContext2D;
    };

    const docksColors = new Set<string>();
    const spy = vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(createMockCtx(docksColors));
    const { rerender } = render(<MapBackdrop mapId="neon-docks" mode="map" />);
    expect(docksColors.has("#00e5cc")).toBe(true);
    expect(docksColors.has("#132a42")).toBe(true);

    const fallbackColors = new Set<string>();
    spy.mockReturnValue(createMockCtx(fallbackColors));
    rerender(<MapBackdrop mapId="unknown-district" mode="scene" />);
    expect(fallbackColors.has("#17152c")).toBe(true);
    expect(fallbackColors.has("#00f0ff")).toBe(true);
  });

  test("client index.html contains neither /prototype/city.js nor /prototype/story.css", () => {
    const html = readFileSync(CLIENT_INDEX_HTML, "utf8");
    expect(html).not.toContain("/prototype/city.js");
    expect(html).not.toContain("/prototype/story.css");
  });

  test("LandingPage and AuthLayout render production canvases without prototype attributes or links", () => {
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
    const { container: landingContainer } = render(
      <MemoryRouter>
        <LandingPage />
      </MemoryRouter>,
    );
    const landingCanvases = [...landingContainer.querySelectorAll("canvas")];
    expect(landingCanvases).toHaveLength(2);
    for (const canvas of landingCanvases) {
      expect(canvas.hasAttribute("data-art")).toBe(false);
      expect(canvas.hasAttribute("data-world")).toBe(false);
    }
    expect(landingContainer.querySelector('a[href*="/prototype/"]')).toBeNull();

    const { container: authContainer } = render(
      <MemoryRouter>
        <AuthLayout>
          <div>Form</div>
        </AuthLayout>
      </MemoryRouter>,
    );
    const authCanvases = [...authContainer.querySelectorAll("canvas")];
    expect(authCanvases).toHaveLength(3);
    for (const canvas of authCanvases) {
      expect(canvas.hasAttribute("data-art")).toBe(false);
      expect(canvas.hasAttribute("data-person")).toBe(false);
      expect(canvas.hasAttribute("data-world")).toBe(false);
    }
  });
});
