import { create } from "zustand";
import type { Info } from "@bindings/system";
import { wailsBridge } from "@/context/wailsBridge";

interface SystemState {
  info: Info | null;
  load: () => Promise<void>;
}

export const useSystemStore = create<SystemState>()((set, get) => ({
  info: null,

  // App metadata never changes while running, so fetch it only once.
  // Never rejects: callers fire it from effects; a failure just leaves info empty.
  load: async () => {
    if (get().info) return;
    try {
      set({ info: await wailsBridge.getSystemInfo() });
    } catch (err) {
      console.warn("system info unavailable", err);
    }
  },
}));
