import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { defineConfig, type Plugin } from "vite";
import { CONTENT_SECURITY_POLICY } from "./app/lib/csp.ts";
import { THEME_BOOTSTRAP_SCRIPT } from "./app/lib/themeBootstrap.ts";
import { tablerIconsPlugin } from "./vite.tabler.ts";

/** Same <head> guarantees as the main app: CSP (prod) + no theme flash. */
function headPlugin(): Plugin {
  return {
    name: "spotlight-head",
    transformIndexHtml(_html, ctx) {
      const tags = [{ tag: "script", children: THEME_BOOTSTRAP_SCRIPT, injectTo: "head-prepend" as const }];
      if (!ctx.server) {
        tags.unshift({
          tag: "meta",
          attrs: { "http-equiv": "Content-Security-Policy", content: CONTENT_SECURITY_POLICY },
          injectTo: "head-prepend",
        } as never);
      }
      return tags;
    },
  };
}

// Builds spotlight.html into dist/client next to the React Router SPA.
export default defineConfig({
  plugins: [headPlugin(), tablerIconsPlugin(), tailwindcss(), react()],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./app", import.meta.url)),
      "@features": fileURLToPath(new URL("../internal/features/features.json", import.meta.url)),
      "@bindings/events": fileURLToPath(new URL("./bindings/events", import.meta.url)),
      "@bindings": fileURLToPath(new URL("./bindings/github.com/luviaGroup/go-boilerplate/internal", import.meta.url)),
    },
  },
  build: {
    outDir: "dist/client",
    emptyOutDir: false, // keep the SPA build that ran first
    rollupOptions: { input: fileURLToPath(new URL("./spotlight.html", import.meta.url)) },
  },
});
