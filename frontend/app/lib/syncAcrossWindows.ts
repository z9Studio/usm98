interface PersistedStore {
  persist: {
    getOptions: () => { name?: string };
    rehydrate: () => Promise<void> | void;
  };
}

/**
 * Windows of the app share localStorage (same origin) but each has its own JS
 * heap. When another window writes a persisted zustand store, reload it here.
 * Returns a cleanup function.
 */
export function syncAcrossWindows(store: PersistedStore): () => void {
  const key = store.persist.getOptions().name;
  const onStorage = (e: StorageEvent) => {
    if (key && e.key === key) void store.persist.rehydrate();
  };
  window.addEventListener("storage", onStorage);
  return () => window.removeEventListener("storage", onStorage);
}
