import { describe, expect, it } from "vitest";
import { Theme } from "@bindings/settings";
import { applyTheme, resolveTheme } from "@/lib/theme";

describe("resolveTheme", () => {
  it("returns explicit light/dark choices as-is", () => {
    expect(resolveTheme(Theme.ThemeLight, true)).toBe("light");
    expect(resolveTheme(Theme.ThemeDark, false)).toBe("dark");
  });

  it("follows the OS preference when theme is system", () => {
    expect(resolveTheme(Theme.ThemeSystem, true)).toBe("dark");
    expect(resolveTheme(Theme.ThemeSystem, false)).toBe("light");
  });
});

describe("applyTheme", () => {
  it("toggles the dark class used by Tailwind's dark variant", () => {
    const root = document.createElement("html");

    applyTheme(root, "dark");
    expect(root).toHaveClass("dark");
    expect(root.style.colorScheme).toBe("dark");

    applyTheme(root, "light");
    expect(root).not.toHaveClass("dark");
    expect(root.style.colorScheme).toBe("light");
  });
});
