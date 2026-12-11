import { describe, expect, it } from "vitest";
import { useI18nStore } from "@/context/I18nContext";
import { STORAGE_KEYS } from "@/lib/storageKeys";
import { THEME_BOOTSTRAP_SCRIPT } from "@/lib/themeBootstrap";
import { useNotificationStore } from "@/stores/notificationStore";
import { useSettingsStore } from "@/stores/settingsStore";

describe("STORAGE_KEYS", () => {
  it("is what every persisted store writes to", () => {
    expect(useSettingsStore.persist.getOptions().name).toBe(STORAGE_KEYS.settings);
    expect(useI18nStore.persist.getOptions().name).toBe(STORAGE_KEYS.locale);
    expect(useNotificationStore.persist.getOptions().name).toBe(STORAGE_KEYS.notifications);
  });

  it("matches the key the self-contained theme bootstrap reads", () => {
    expect(THEME_BOOTSTRAP_SCRIPT).toContain(JSON.stringify(STORAGE_KEYS.settings));
  });

  it("has no duplicate keys", () => {
    const values = Object.values(STORAGE_KEYS);
    expect(new Set(values).size).toBe(values.length);
  });
});
