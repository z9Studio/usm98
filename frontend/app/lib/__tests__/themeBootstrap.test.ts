import { afterEach, describe, expect, it, vi } from "vitest";
import { bootstrapTheme, THEME_BOOTSTRAP_SCRIPT } from "@/lib/themeBootstrap";

const root = document.documentElement;
const cache = (theme: string) =>
  localStorage.setItem("app.settings", JSON.stringify({ state: { settings: { theme } }, version: 0 }));
const prefersDark = (dark: boolean) =>
  vi.stubGlobal("matchMedia", () => ({ matches: dark }));

describe("bootstrapTheme (runs inline in <head> before first paint)", () => {
  afterEach(() => {
    localStorage.clear();
    vi.unstubAllGlobals();
    root.className = "";
    root.style.colorScheme = "";
  });

  it("applies a cached dark theme", () => {
    prefersDark(false);
    cache("dark");

    bootstrapTheme();

    expect(root).toHaveClass("dark");
    expect(root.style.colorScheme).toBe("dark");
  });

  it("follows the OS when nothing is cached (Go default is system)", () => {
    prefersDark(true);

    bootstrapTheme();

    expect(root).toHaveClass("dark");
  });

  it("ignores a corrupt cache instead of throwing", () => {
    prefersDark(false);
    localStorage.setItem("app.settings", "{oops");

    expect(() => bootstrapTheme()).not.toThrow();
    expect(root).not.toHaveClass("dark");
  });

  it("is exported as a self-contained inline script", () => {
    prefersDark(false);
    cache("dark");

    new Function(THEME_BOOTSTRAP_SCRIPT)();

    expect(root).toHaveClass("dark");
  });
});
