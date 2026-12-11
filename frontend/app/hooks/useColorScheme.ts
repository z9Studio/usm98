import { useSyncExternalStore } from "react";
import { resolveTheme, type ColorScheme } from "@/lib/theme";
import { useSettingsStore } from "@/stores/settingsStore";

const DARK_QUERY = "(prefers-color-scheme: dark)";

function subscribe(onChange: () => void) {
  const media = window.matchMedia(DARK_QUERY);
  media.addEventListener("change", onChange);
  return () => media.removeEventListener("change", onChange);
}

const prefersDark = () => window.matchMedia(DARK_QUERY).matches;

/** The scheme actually on screen: the saved theme, with "system" resolved via the OS. */
export function useColorScheme(): ColorScheme {
  const theme = useSettingsStore((s) => s.settings.theme);
  const osDark = useSyncExternalStore(subscribe, prefersDark);
  return resolveTheme(theme, osDark);
}
