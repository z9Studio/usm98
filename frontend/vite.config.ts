import { reactRouter } from "@react-router/dev/vite";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import { tablerIconsPlugin } from "./vite.tabler.ts";

export default defineConfig({
  plugins: [tablerIconsPlugin(), tailwindcss(), reactRouter(), wails("./bindings")],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./app", import.meta.url)),
      "@features": fileURLToPath(new URL("../internal/features/features.json", import.meta.url)),
      "@bindings/events": fileURLToPath(new URL("./bindings/events", import.meta.url)),
      "@bindings": fileURLToPath(new URL("./bindings/github.com/luviaGroup/go-boilerplate/internal", import.meta.url)),
    },
  },
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    // Browser mode against a local headless server (`make serve`): open
    // http://127.0.0.1:9245/login. Unused by the desktop app.
    proxy: {
      "/api": { target: "http://127.0.0.1:8088" },
      "/login": { target: "http://127.0.0.1:8088" },
    },
  },
});
