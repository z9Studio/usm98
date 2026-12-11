import react from "@vitejs/plugin-react";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";

// Separate from vite.config.ts: the React Router plugin is for app builds only.
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./app", import.meta.url)),
      "@features": fileURLToPath(new URL("../internal/features/features.json", import.meta.url)),
      "@bindings/events": fileURLToPath(new URL("./bindings/events", import.meta.url)),
      "@bindings": fileURLToPath(new URL("./bindings/github.com/luviaGroup/go-boilerplate/internal", import.meta.url)),
    },
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./tests/setup.ts"],
    include: ["app/**/*.test.{ts,tsx}", "tests/**/*.test.{ts,tsx}"],
  },
});
