import { wailsBridge } from "@/context/wailsBridge";

export type Platform = "mac" | "windows" | "linux";

/** Current OS (constant for the app's lifetime). */
export function usePlatform(): Platform {
  return wailsBridge.platform();
}

const MAC_GLYPHS: Record<string, string> = { Mod: "⌘", Shift: "⇧", Alt: "⌥", Ctrl: "⌃" };

/**
 * Renders an accelerator like "Mod+Shift+Space" for the user's OS:
 * "⌘⇧Space" on macOS, "Ctrl+Shift+Space" elsewhere.
 */
export function formatShortcut(accelerator: string, platform: Platform): string {
  const parts = accelerator.split("+");
  if (platform === "mac") return parts.map((p) => MAC_GLYPHS[p] ?? p).join("");
  return parts.map((p) => (p === "Mod" ? "Ctrl" : p)).join("+");
}
