/// <reference types="node" />
import { existsSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";

const require = createRequire(import.meta.url);
const PHASER_URL = "/prototype/vendor/phaser.min.js";
const API_TARGET = process.env.LITTLEBIRD_API_TARGET ?? "http://127.0.0.1:8080";

/** Finds the installed phaser package folder; its "exports" map hides the prebuilt minified file. */
function phaserMinFile(): string {
  let dir = dirname(require.resolve("phaser"));
  while (!existsSync(join(dir, "package.json")) || !dir.replace(/\\/g, "/").endsWith("/phaser")) {
    const parent = dirname(dir);
    if (parent === dir) throw new Error("phaser package folder not found");
    dir = parent;
  }
  return join(dir, "dist", "phaser.min.js");
}

// The learner prototype in public/prototype loads Phaser at runtime as a classic script. Serve and
// emit the pinned npm build (phaser@4.2.1) at a stable URL instead of loading it from a CDN or
// committing a copy of the library.
function prototypePhaser(): Plugin {
  const file = phaserMinFile;
  return {
    name: "prototype-phaser",
    configureServer(server) {
      server.middlewares.use(PHASER_URL, (_req, res) => {
        res.setHeader("Content-Type", "text/javascript; charset=utf-8");
        res.end(readFileSync(file()));
      });
    },
    generateBundle() {
      this.emitFile({ type: "asset", fileName: PHASER_URL.slice(1), source: readFileSync(file()) });
    },
  };
}

// The Go API listens on port 8080 (PORT). The dev server proxies /api (JSON) and /media
// (fixture audio) so the browser sends same-origin, credentialed requests.
export default defineConfig({
  plugins: [react(), prototypePhaser()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": { target: API_TARGET },
      "/media": { target: API_TARGET },
    },
  },
});
