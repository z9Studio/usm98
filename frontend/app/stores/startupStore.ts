import { create } from "zustand";
import { wailsBridge } from "@/context/wailsBridge";

interface StartupState {
  /** null = unknown / unavailable (e.g. not loaded, or unsupported OS). */
  launchAtLogin: boolean | null;
  error: string | null;
  load: () => Promise<void>;
  setLaunchAtLogin: (on: boolean) => Promise<void>;
}

const message = (err: unknown) => (err instanceof Error ? err.message : String(err));

/** "Launch at login" — the OS login item is the source of truth, not localStorage. */
export const useStartupStore = create<StartupState>()((set, get) => ({
  launchAtLogin: null,
  error: null,

  load: async () => {
    try {
      set({ launchAtLogin: await wailsBridge.getLaunchAtLogin(), error: null });
    } catch {
      set({ launchAtLogin: null });
    }
  },

  setLaunchAtLogin: async (on) => {
    const previous = get().launchAtLogin;
    set({ launchAtLogin: on, error: null });
    try {
      await wailsBridge.setLaunchAtLogin(on);
    } catch (err) {
      set({ launchAtLogin: previous, error: message(err) });
    }
  },
}));
