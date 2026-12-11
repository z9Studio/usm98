import { beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { wailsBridge } from "@/context/wailsBridge";
import { useSettingsStore } from "@/stores/settingsStore";

vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: { platform: () => "mac" as const, getSettings: vi.fn(), updateSettings: vi.fn() },
}));

describe("useSettingsStore", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.resetAllMocks();
    useSettingsStore.setState(useSettingsStore.getInitialState(), true);
  });

  it("starts with the system theme before anything is loaded", () => {
    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeSystem);
  });

  it("load() pulls saved settings from the Go backend", async () => {
    vi.mocked(wailsBridge.getSettings).mockResolvedValue({ theme: Theme.ThemeDark, hideDockIcon: false });

    await useSettingsStore.getState().load();

    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeDark);
  });

  it("setTheme() applies optimistically and persists through the bridge", async () => {
    vi.mocked(wailsBridge.updateSettings).mockImplementation(async (s) => s);

    const saving = useSettingsStore.getState().setTheme(Theme.ThemeLight);
    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeLight);
    await saving;

    expect(wailsBridge.updateSettings).toHaveBeenCalledWith({ theme: Theme.ThemeLight, hideDockIcon: false });
    expect(useSettingsStore.getState().error).toBeNull();
  });

  it("setTheme() rolls back and records the error when saving fails", async () => {
    vi.mocked(wailsBridge.updateSettings).mockRejectedValue(new Error("disk full"));

    await useSettingsStore.getState().setTheme(Theme.ThemeDark);

    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeSystem);
    expect(useSettingsStore.getState().error).toBe("disk full");
  });

  it("a slow failed save does not undo a later successful one", async () => {
    let failFirst!: (e: Error) => void;
    vi.mocked(wailsBridge.updateSettings)
      .mockImplementationOnce(() => new Promise((_, reject) => (failFirst = reject)))
      .mockImplementationOnce(async (s) => s);

    const first = useSettingsStore.getState().setTheme(Theme.ThemeLight);
    const second = useSettingsStore.getState().setTheme(Theme.ThemeDark);
    await vi.waitFor(() => expect(wailsBridge.updateSettings).toHaveBeenCalled());
    failFirst(new Error("timeout"));
    await Promise.all([first, second]);

    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeDark);
  });

  it("saves reach the backend in click order", async () => {
    const saved: Theme[] = [];
    let finishFirst!: () => void;
    vi.mocked(wailsBridge.updateSettings)
      .mockImplementationOnce(async (s) => {
        await new Promise<void>((r) => (finishFirst = r));
        saved.push(s.theme);
        return s;
      })
      .mockImplementationOnce(async (s) => {
        saved.push(s.theme);
        return s;
      });

    const first = useSettingsStore.getState().setTheme(Theme.ThemeLight);
    const second = useSettingsStore.getState().setTheme(Theme.ThemeDark);
    await vi.waitFor(() => expect(wailsBridge.updateSettings).toHaveBeenCalled());
    finishFirst();
    await Promise.all([first, second]);

    expect(saved).toEqual([Theme.ThemeLight, Theme.ThemeDark]);
    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeDark);
  });

  it("caches the confirmed theme for the pre-paint bootstrap script", async () => {
    vi.mocked(wailsBridge.getSettings).mockResolvedValue({ theme: Theme.ThemeDark, hideDockIcon: false });
    await useSettingsStore.getState().load();
    expect(JSON.parse(localStorage.getItem("app.settings")!).state.settings.theme).toBe(Theme.ThemeDark);

    vi.mocked(wailsBridge.updateSettings).mockRejectedValue(new Error("disk full"));
    await useSettingsStore.getState().setTheme(Theme.ThemeLight);
    expect(JSON.parse(localStorage.getItem("app.settings")!).state.settings.theme).toBe(Theme.ThemeDark);
  });

  it("load() keeps defaults and reports the error instead of throwing", async () => {
    vi.mocked(wailsBridge.getSettings).mockRejectedValue(new Error("backend unavailable"));

    await expect(useSettingsStore.getState().load()).resolves.toBeUndefined();

    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeSystem);
    expect(useSettingsStore.getState().error).toBe("backend unavailable");
  });

  it("receive() applies settings saved by another window without saving again", () => {
    useSettingsStore.getState().receive({ theme: Theme.ThemeDark, hideDockIcon: false });

    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeDark);
    expect(useSettingsStore.getState().saved.theme).toBe(Theme.ThemeDark);
    expect(wailsBridge.updateSettings).not.toHaveBeenCalled();
  });

  it("receive() does not clobber this window's pending save", async () => {
    let finish!: () => void;
    vi.mocked(wailsBridge.updateSettings).mockImplementation(
      (s) => new Promise((r) => (finish = () => r(s))),
    );

    const saving = useSettingsStore.getState().setTheme(Theme.ThemeLight);
    await vi.waitFor(() => expect(wailsBridge.updateSettings).toHaveBeenCalled());
    useSettingsStore.getState().receive({ theme: Theme.ThemeDark, hideDockIcon: false }); // older broadcast
    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeLight);

    finish();
    await saving;
    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeLight);
  });

  it("update() saves any field through the same queue, keeping the others", async () => {
    vi.mocked(wailsBridge.updateSettings).mockImplementation(async (s) => s);
    useSettingsStore.setState({ settings: { theme: Theme.ThemeDark, hideDockIcon: false }, saved: { theme: Theme.ThemeDark, hideDockIcon: false } });

    await useSettingsStore.getState().update({ hideDockIcon: true });

    expect(wailsBridge.updateSettings).toHaveBeenCalledWith({ theme: Theme.ThemeDark, hideDockIcon: true });
    expect(useSettingsStore.getState().settings.hideDockIcon).toBe(true);
  });
});

