/** Keyboard shortcuts shown in the cheatsheet. "Mod" = ⌘ on macOS, Ctrl elsewhere. */
export interface ShortcutInfo {
  accelerator: string;
  label: string;
  /** Works system-wide, even when the app is in the background. */
  global?: boolean;
}

export const APP_SHORTCUTS: ShortcutInfo[] = [
  { accelerator: "Mod+K", label: "Search commands" },
  { accelerator: "Mod+Shift+Space", label: "Spotlight from anywhere", global: true },
  { accelerator: "Mod+Shift+K", label: "Show the app from anywhere", global: true },
  { accelerator: "Mod+,", label: "Settings" },
  { accelerator: "Mod+/", label: "Keyboard shortcuts" },
];

/** True when the platform's command modifier (⌘ / Ctrl) is held, alone. */
export function isModOnly(e: KeyboardEvent, isMac: boolean): boolean {
  const mod = isMac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey;
  return mod && !e.altKey && !e.shiftKey;
}
