/**
 * Every localStorage key the app uses, in one place (kora-os pattern).
 * Shared by all windows of the app (same origin).
 */
export const STORAGE_KEYS = {
  /** Cache of Go-confirmed settings; also read by lib/themeBootstrap.ts (keep in sync). */
  settings: "app.settings",
  locale: "app.locale",
  notifications: "app.notifications",
} as const;
