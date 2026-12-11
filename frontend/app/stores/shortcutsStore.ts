import { create } from "zustand";
import type { Binding } from "@bindings/shortcuts";
import { wailsBridge } from "@/context/wailsBridge";

interface ShortcutsState {
  bindings: Binding[];
  error: string | null;
  load: () => Promise<void>;
  set: (id: string, accelerator: string) => Promise<void>;
  reset: (id: string) => Promise<void>;
}

const message = (err: unknown) => (err instanceof Error ? err.message : String(err));

/** Global shortcuts. Go registers them with the OS; the UI only reflects what is active. */
export const useShortcutsStore = create<ShortcutsState>()((set, get) => {
  const update = (id: string, accelerator: string) =>
    set({ bindings: get().bindings.map((b) => (b.id === id ? { ...b, accelerator } : b)), error: null });

  return {
    bindings: [],
    error: null,

    load: async () => {
      try {
        set({ bindings: await wailsBridge.listShortcuts(), error: null });
      } catch (err) {
        set({ error: message(err) });
      }
    },

    // Not optimistic: the OS may refuse a shortcut another app owns.
    set: async (id, accelerator) => {
      try {
        await wailsBridge.setShortcut(id, accelerator);
        update(id, accelerator);
      } catch (err) {
        set({ error: message(err) });
      }
    },

    reset: async (id) => {
      const binding = get().bindings.find((b) => b.id === id);
      try {
        await wailsBridge.resetShortcut(id);
        if (binding) update(id, binding.default);
      } catch (err) {
        set({ error: message(err) });
      }
    },
  };
});
