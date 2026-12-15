import { useEffect, useRef, type CanvasHTMLAttributes } from "react";
import { drawMapCanvas } from "../maps/map-renderer";
import { getMapDefinition, MAP_DEFINITIONS } from "../maps/registry";
import { ART_H, ART_W, SCALE } from "./palette";
import { ART, ART_PAL, CHIP_PAL, drawGrid, drawPerson, type ArtKey, type PersonKey } from "./sprites";

export interface PixelIconProps extends Omit<CanvasHTMLAttributes<HTMLCanvasElement>, "children"> {
  name: ArtKey;
  scale?: number;
}

export function PixelIcon({ name, scale = SCALE, ...rest }: PixelIconProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const grid = ART[name];
  const width = Math.max(...grid.map((r) => r.length)) * scale;
  const height = grid.length * scale;

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    ctx.imageSmoothingEnabled = false;
    ctx.clearRect(0, 0, width, height);
    drawGrid(ctx, grid, CHIP_PAL[name] ?? ART_PAL, 0, 0, scale);
  }, [name, scale, grid, width, height]);

  return <canvas ref={canvasRef} width={width} height={height} {...rest} />;
}

export interface CharacterPortraitProps
  extends Omit<CanvasHTMLAttributes<HTMLCanvasElement>, "children"> {
  who: PersonKey;
  scale?: number;
}

export function CharacterPortrait({ who, scale = SCALE, ...rest }: CharacterPortraitProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const size = 16 * scale;

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    canvas.width = size;
    canvas.height = size;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    ctx.imageSmoothingEnabled = false;
    ctx.clearRect(0, 0, size, size);
    drawPerson(ctx, who, 0, 0, scale);
  }, [who, scale, size]);

  return <canvas ref={canvasRef} width={size} height={size} {...rest} />;
}

export type MapBackdropRenderer = (
  canvas: HTMLCanvasElement,
  mapId: string,
  mode: "map" | "scene",
) => void;

export interface MapBackdropProps extends Omit<CanvasHTMLAttributes<HTMLCanvasElement>, "children"> {
  mapId: string;
  mode: "map" | "scene";
  renderer?: MapBackdropRenderer;
}

function defaultMapRenderer(canvas: HTMLCanvasElement, mapId: string, mode: "map" | "scene") {
  const mapDef = getMapDefinition(mapId) ?? MAP_DEFINITIONS[0];
  if (mapDef) {
    drawMapCanvas(canvas, mapDef, mode);
  }
}

export function MapBackdrop({ mapId, mode, renderer, ...rest }: MapBackdropProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const width = ART_W * SCALE;
  const height = ART_H * SCALE;

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    (renderer ?? defaultMapRenderer)(canvas, mapId, mode);
  }, [mapId, mode, renderer]);

  return <canvas ref={canvasRef} width={width} height={height} {...rest} />;
}
