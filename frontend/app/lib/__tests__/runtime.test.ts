import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { isDesktop } from "@/lib/runtime";

const w = window as unknown as Record<string, unknown>;

describe("isDesktop", () => {
  const desktopStub = w.chrome; // tests/setup.ts pretends to be the desktop app
  beforeEach(() => {
    delete w.chrome;
    delete w.webkit;
  });
  afterEach(() => {
    w.chrome = desktopStub;
    delete w.webkit;
  });

  it("is false in a plain browser (headless server)", () => {
    expect(isDesktop()).toBe(false);
  });

  it("detects the Windows WebView2 host", () => {
    w.chrome = { webview: { postMessage: () => {} } };
    expect(isDesktop()).toBe(true);
  });

  it("detects the macOS / Linux WebKit host", () => {
    w.webkit = { messageHandlers: { external: { postMessage: () => {} } } };
    expect(isDesktop()).toBe(true);
  });
});
