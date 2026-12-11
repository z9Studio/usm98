import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import type { SpotlightCommand } from "@/components/spotlight/spotlightTypes";
import { useSpotlightCommands } from "@/components/spotlight/useSpotlightCommands";
import { wailsBridge } from "@/context/wailsBridge";
import { useI18nStore } from "@/context/I18nContext";
import { useNotificationStore } from "@/stores/notificationStore";
import { useSettingsStore } from "@/stores/settingsStore";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const, updateSettings: vi.fn() } }));

const host = { navigate: vi.fn(), close: vi.fn() };
const commands = () => renderHook(() => useSpotlightCommands(host)).result;
const byTitle = (list: SpotlightCommand[], title: string) => list.find((c) => c.title === title);

describe("useSpotlightCommands", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    vi.mocked(wailsBridge.updateSettings).mockImplementation(async (s) => s);
    useSettingsStore.setState(useSettingsStore.getInitialState(), true);
    useI18nStore.setState(useI18nStore.getInitialState(), true);
    useNotificationStore.setState({ notifications: [] });
  });

  it("navigates through the host", async () => {
    const result = commands();

    await byTitle(result.current, "Settings")!.run();
    await byTitle(result.current, "Home")!.run();

    expect(host.navigate.mock.calls).toEqual([["/settings"], ["/"]]);
  });

  it("exposes dark mode as a toggle reflecting what is on screen", async () => {
    useSettingsStore.setState({ settings: { theme: Theme.ThemeLight, hideDockIcon: false }, saved: { theme: Theme.ThemeLight, hideDockIcon: false } });
    const result = commands();
    const dark = byTitle(result.current, "Dark mode")!;
    expect(dark.toggle?.checked).toBe(false);

    await act(() => dark.toggle!.onToggle(true));

    expect(wailsBridge.updateSettings).toHaveBeenCalledWith({ theme: Theme.ThemeDark, hideDockIcon: false });
    expect(byTitle(result.current, "Dark mode")!.toggle?.checked).toBe(true);
  });

  it("offers every other language and switches to it", async () => {
    const result = commands();

    act(() => {
      void byTitle(result.current, "Language: Tiếng Việt")!.run();
    });

    expect(useI18nStore.getState().locale).toBe("vi");
    expect(byTitle(result.current, "Cài đặt")).toBeDefined(); // titles follow the locale
  });

  it("offers 'mark all as read' only when something is unread", async () => {
    let result = commands();
    expect(byTitle(result.current, "Mark all as read")).toBeUndefined();

    useNotificationStore.getState().addNotification({ title: "x", body: "y" });
    result = commands();
    await act(() => byTitle(result.current, "Mark all as read")!.run());

    expect(useNotificationStore.getState().notifications[0].read).toBe(true);
  });
});
