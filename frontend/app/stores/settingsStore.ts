import { create } from "zustand";
import { persist } from "zustand/middleware";
import { STORAGE_KEYS } from "@/lib/storageKeys";
import { Theme, type Settings } from "@bindings/settings";
import { wailsBridge } from "@/context/wailsBridge";

interface SettingsState {
  /** What the UI shows (may be an optimistic, not-yet-saved value). */
  settings: Settings;
  /** Last value the backend confirmed; the rollback target on failure. */
  saved: Settings;
  error: string | null;
  load: () => Promise<void>;
  /** Saves some fields (others keep their current value). */
  update: (patch: Partial<Settings>) => Promise<void>;
  setTheme: (theme: Theme) => Promise<void>;
  /** Settings saved elsewhere (another window): apply without saving again. */
  receive: (settings: Settings) => void;
}

const DEFAULTS: Settings = { theme: Theme.ThemeSystem, hideDockIcon: false };

// Saves run one at a time so the backend receives them in click order,
// and only the newest request may change what the UI shows.
let queue: Promise<unknown> = Promise.resolve();
let latest = 0;
let pending = 0; // saves not yet settled; while > 0 the UI shows this window's choice

export const useSettingsStore = create<SettingsState>()(
  persist(
    (set, get) => ({
      settings: DEFAULTS,
      saved: DEFAULTS,
      error: null,

      // Never throws: root's clientLoader awaits this, and a failure there would
      // replace the whole app with the error screen. Keep defaults and report.
      load: async () => {
        try {
          const settings = await wailsBridge.getSettings();
          set({ settings, saved: settings, error: null });
        } catch (err) {
          set({ error: err instanceof Error ? err.message : String(err) });
        }
      },

      setTheme: (theme) => get().update({ theme }),

      update: (patch) => {
        const id = ++latest;
        const next = { ...get().settings, ...patch };
        set({ settings: next, error: null });
        pending++;

        const run = queue.then(async () => {
          try {
            const saved = await wailsBridge.updateSettings(next);
            set(id === latest ? { saved, settings: saved } : { saved });
          } catch (err) {
            if (id !== latest) return; // a newer save decides the final state
            set({ settings: get().saved, error: err instanceof Error ? err.message : String(err) });
          } finally {
            pending--;
          }
        });
        queue = run;
        return run;
      },

      receive: (settings) => {
        set(pending > 0 ? { saved: settings } : { saved: settings, settings });
      },
    }),
    {
      // Go is the source of truth; this cache only lets lib/themeBootstrap.ts
      // paint the right theme before JS loads. Only confirmed values are cached.
      name: STORAGE_KEYS.settings,
      partialize: (s) => ({ settings: s.saved, saved: s.saved }),
    },
  ),
);
