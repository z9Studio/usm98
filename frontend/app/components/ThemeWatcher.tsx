import { useEffect } from "react";
import { useColorScheme } from "@/hooks/useColorScheme";
import { applyTheme } from "@/lib/theme";

/** Keeps <html> in sync with the saved theme and, for "system", the OS setting. */
export function ThemeWatcher() {
  const scheme = useColorScheme();

  useEffect(() => applyTheme(document.documentElement, scheme), [scheme]);

  return null;
}
