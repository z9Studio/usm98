/**
 * Runs inline in <head> before the first paint (see root.tsx), so a saved dark
 * theme never flashes light while JS loads. It must stay self-contained: it is
 * serialized with Function.prototype.toString, so no imports or outer variables.
 * Reads the zustand-persisted cache written by settingsStore ("app.settings").
 */
export function bootstrapTheme() {
  let theme = "system";
  try {
    const cached = JSON.parse(localStorage.getItem("app.settings") || "null");
    theme = (cached && cached.state && cached.state.settings && cached.state.settings.theme) || "system";
  } catch {
    // corrupt cache: fall back to the OS preference
  }
  const dark = theme === "dark" || (theme !== "light" && window.matchMedia("(prefers-color-scheme: dark)").matches);
  const root = document.documentElement;
  root.classList.toggle("dark", dark);
  root.style.colorScheme = dark ? "dark" : "light";
}

export const THEME_BOOTSTRAP_SCRIPT = `(${bootstrapTheme.toString()})()`;
