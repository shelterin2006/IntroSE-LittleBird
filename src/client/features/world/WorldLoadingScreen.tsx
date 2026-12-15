import { useEffect, useRef } from "react";

interface PrototypeArtWindow extends Window {
  person?: (key: string) => { grid: string[]; pal: Record<string, string> };
  drawGrid?: (ctx: CanvasRenderingContext2D, grid: string[], pal: Record<string, string>, x: number, y: number, s: number) => void;
}

const SPRITE_SCALE = 5;
const STRIDE_FRAMES = [
  [[14, "....OPPO.OPPO..."], [15, "...OBBO...OBBO.."]],
  [[14, ".....OPPPPO....."], [15, ".....OBBBBO....."]],
] as const;

export function WorldLoadingScreen({ label }: { label: string }) {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    const art = window as PrototypeArtWindow;
    if (!canvas || !art.person || !art.drawGrid) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const { grid, pal } = art.person("dung");
    const size = 16 * SPRITE_SCALE;
    canvas.width = size;
    canvas.height = size;
    ctx.imageSmoothingEnabled = false;

    const drawFrame = (frameIndex: 0 | 1) => {
      const next = grid.slice();
      for (const [row, pixels] of STRIDE_FRAMES[frameIndex]) next[row] = pixels;
      ctx.clearRect(0, 0, size, size);
      art.drawGrid!(ctx, next, pal, 0, 0, SPRITE_SCALE);
    };

    let frame: 0 | 1 = 0;
    drawFrame(frame);
    const reduced = typeof window.matchMedia === "function" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced) return;

    const timer = window.setInterval(() => {
      frame = frame === 0 ? 1 : 0;
      drawFrame(frame);
    }, 140);
    return () => window.clearInterval(timer);
  }, []);

  return (
    <div className="world-loading-screen" role="status" aria-live="polite">
      <div className="world-loading-card">
        <div className="world-loading-stage" aria-hidden="true">
          <canvas ref={canvasRef} className="world-loading-runner" width={16 * SPRITE_SCALE} height={16 * SPRITE_SCALE} />
          <div className="world-loading-shadow" />
          <div className="world-loading-road" />
        </div>
        <p className="world-loading-label">{label}</p>
      </div>
    </div>
  );
}
