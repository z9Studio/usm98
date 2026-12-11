import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

afterEach(cleanup);

// jsdom has no matchMedia. Default: OS prefers light. Tests that need control
// override it with vi.stubGlobal("matchMedia", ...).
if (!window.matchMedia) {
  Object.defineProperty(window, "matchMedia", {
    configurable: true,
    value: (query: string) => ({
      matches: false,
      media: query,
      addEventListener() {},
      removeEventListener() {},
    }),
  });
}

// Tests run as the desktop app by default (lib/runtime.isDesktop). Browser-mode
// tests (headless server) delete window.chrome or mock "@/lib/runtime".
Object.defineProperty(window, "chrome", {
  configurable: true,
  writable: true,
  value: { webview: { postMessage() {} } },
});
