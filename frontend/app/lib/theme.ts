import { Theme } from "@bindings/settings";

export type ColorScheme = "light" | "dark";

/** Resolves a saved theme preference to the scheme that should be shown. */
export function resolveTheme(theme: Theme, prefersDark: boolean): ColorScheme {
  if (theme === Theme.ThemeLight) return "light";
  if (theme === Theme.ThemeDark) return "dark";
  return prefersDark ? "dark" : "light";
}

/** Applies a color scheme to the document root (Tailwind `dark` variant + native controls). */
export function applyTheme(root: HTMLElement, scheme: ColorScheme): void {
  root.classList.toggle("dark", scheme === "dark");
  root.style.colorScheme = scheme;
}
