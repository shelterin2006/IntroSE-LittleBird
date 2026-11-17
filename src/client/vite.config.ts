import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The Go API runs on 127.0.0.1:8080 (API_ADDR). The dev server proxies /api (JSON) and /media
// (fixture audio) so the browser sends same-origin, credentialed requests.
export default defineConfig({
  plugins: [react()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": { target: "http://127.0.0.1:8080" },
      "/media": { target: "http://127.0.0.1:8080" },
    },
  },
});
