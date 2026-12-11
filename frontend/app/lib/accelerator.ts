import { formatShortcut, type Platform } from "./platform";

const NAMED_CODES: Record<string, string> = {
  Space: "Space",
  Enter: "Enter",
  Tab: "Tab",
  Backspace: "Backspace",
  Delete: "Delete",
  Escape: "Escape",
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
  Home: "Home",
  End: "End",
  PageUp: "PageUp",
  PageDown: "PageDown",
  Minus: "-",
  Equal: "=",
  Comma: ",",
  Period: ".",
  Slash: "/",
  Semicolon: ";",
  Quote: "'",
  BracketLeft: "[",
  BracketRight: "]",
  Backslash: "\\",
  Backquote: "`",
};

/** The physical key (KeyboardEvent.code), so ⌥/⇧ symbols like "∆" or "!" never leak in. */
function keyName(code: string): string | null {
  if (/^Key[A-Z]$/.test(code)) return code.slice(3);
  if (/^Digit\d$/.test(code)) return code.slice(5);
  if (/^F\d{1,2}$/.test(code)) return code;
  return NAMED_CODES[code] ?? null;
}

/**
 * Wails accelerator for a key press while recording a shortcut, e.g.
 * "CmdOrCtrl+Shift+Space". null until a modifier + a real key are held.
 */
export function acceleratorFromEvent(e: KeyboardEvent, platform: Platform): string | null {
  const key = keyName(e.code);
  if (!key) return null;
  const isMac = platform === "mac";
  const parts: string[] = [];
  if (isMac ? e.metaKey : e.ctrlKey) parts.push("CmdOrCtrl");
  if (isMac && e.ctrlKey) parts.push("Ctrl");
  if (e.altKey) parts.push("Alt");
  if (e.shiftKey) parts.push("Shift");
  if (parts.length === 0) return null;
  return [...parts, key].join("+");
}

/** Human form of a Wails accelerator for this OS ("⌘⇧Space" / "Ctrl+Shift+Space"). */
export function displayAccelerator(accelerator: string, platform: Platform): string {
  return formatShortcut(accelerator.replace(/CmdOrCtrl/g, "Mod"), platform);
}
