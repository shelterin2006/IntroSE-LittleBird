/// <reference types="node" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

const API_TARGET = process.env.LITTLEBIRD_API_TARGET ?? "http://127.0.0.1:8080";

// The Go API listens on port 8080 (PORT). The dev server proxies /api (JSON) and /media
// (fixture audio) so the browser sends same-origin, credentialed requests.
export default defineConfig({
  plugins: [react()],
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
