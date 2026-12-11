import type { ComponentType } from "react";

/** Colour of the icon tile (kora-os palette). */
export type SpotlightTone = "sky" | "cyan" | "indigo" | "purple" | "emerald" | "amber" | "yellow" | "zinc";

export interface SpotlightToggle {
  checked: boolean;
  onToggle: (checked: boolean) => void | Promise<void>;
}

export interface SpotlightCommand {
  id: string;
  title: string;
  description?: string;
  /** Section heading and category chip the command is listed under. */
  group: string;
  /** Extra search terms (English + localized synonyms). */
  keywords?: string[];
  icon?: ComponentType<{ size?: number; stroke?: number; className?: string }>;
  tone?: SpotlightTone;
  /** Small label on the right, e.g. a shortcut "⌘,". */
  badge?: string;
  /** Switch-style command: flips in place and keeps the palette open. */
  toggle?: SpotlightToggle;
  run: () => void | Promise<void>;
}

/**
 * Where the palette lives. The in-app dialog navigates with the router; the
 * floating spotlight window asks Go to open the main window instead.
 */
export interface SpotlightHost {
  navigate: (path: string) => void;
  close: () => void;
}
