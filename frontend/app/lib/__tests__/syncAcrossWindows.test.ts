import { beforeEach, describe, expect, it } from "vitest";
import { useI18nStore } from "@/context/I18nContext";
import { syncAcrossWindows } from "@/lib/syncAcrossWindows";

/** What another window's write looks like to this window. */
function writeFromOtherWindow(key: string, value: string) {
  localStorage.setItem(key, value);
  window.dispatchEvent(new StorageEvent("storage", { key, newValue: value }));
}

describe("syncAcrossWindows", () => {
  beforeEach(() => {
    localStorage.clear();
    useI18nStore.setState(useI18nStore.getInitialState(), true);
  });

  it("rehydrates a persisted store when another window writes its key", async () => {
    const stop = syncAcrossWindows(useI18nStore);

    writeFromOtherWindow("app.locale", JSON.stringify({ state: { locale: "vi" }, version: 0 }));

    await expect.poll(() => useI18nStore.getState().locale).toBe("vi");
    stop();
  });

  it("ignores other keys and stops listening after cleanup", async () => {
    const stop = syncAcrossWindows(useI18nStore);
    stop();

    writeFromOtherWindow("app.locale", JSON.stringify({ state: { locale: "vi" }, version: 0 }));
    writeFromOtherWindow("unrelated", "x");

    await new Promise((r) => setTimeout(r, 10));
    expect(useI18nStore.getState().locale).toBe("en");
  });
});
