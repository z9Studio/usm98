import { describe, expect, it, vi } from "vitest";
import { Browser, Events } from "@wailsio/runtime";
import { Service as DesktopService } from "@bindings/desktop";
import { Service as SettingsService, Theme } from "@bindings/settings";
import { Service as SystemService } from "@bindings/system";
import { wailsBridge } from "@/context/wailsBridge";

vi.mock("@/lib/runtime", () => ({ isDesktop: () => true }));

vi.mock("@bindings/settings", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@bindings/settings")>()),
  Service: { Get: vi.fn(), Update: vi.fn() },
}));
vi.mock("@bindings/system", () => ({ Service: { Info: vi.fn() } }));
vi.mock("@wailsio/runtime", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@wailsio/runtime")>()), // generated models need Create
  Browser: { OpenURL: vi.fn() },
  Events: { On: vi.fn() },
}));
vi.mock("@bindings/desktop", () => ({ Service: { OpenMain: vi.fn(), HideSpotlight: vi.fn() } }));
vi.mock("@bindings/events", () => ({ AppNavigate: "app:navigate", SettingsChanged: "settings:changed" }));

describe("wailsBridge", () => {
  it("delegates to the generated Go bindings", async () => {
    vi.mocked(SystemService.Info).mockResolvedValue({ name: "X" } as never);
    vi.mocked(SettingsService.Get).mockResolvedValue({ theme: Theme.ThemeDark, hideDockIcon: false } as never);
    vi.mocked(SettingsService.Update).mockImplementation((s) => Promise.resolve(s) as never);

    expect(await wailsBridge.getSystemInfo()).toEqual({ name: "X" });
    expect(await wailsBridge.getSettings()).toEqual({ theme: Theme.ThemeDark, hideDockIcon: false });
    expect(await wailsBridge.updateSettings({ theme: Theme.ThemeLight, hideDockIcon: false })).toEqual({ theme: Theme.ThemeLight, hideDockIcon: false });
  });

  it("opens external URLs through the Wails browser API", async () => {
    vi.mocked(Browser.OpenURL).mockResolvedValue(undefined);

    await wailsBridge.openExternal("https://example.com");

    expect(Browser.OpenURL).toHaveBeenCalledWith("https://example.com");
  });

  it("hands off from spotlight to the main window", async () => {
    vi.mocked(DesktopService.OpenMain).mockResolvedValue(undefined as never);
    vi.mocked(DesktopService.HideSpotlight).mockResolvedValue(undefined as never);

    await wailsBridge.openMain("/settings");
    await wailsBridge.hideSpotlight();

    expect(DesktopService.OpenMain).toHaveBeenCalledWith("/settings");
    expect(DesktopService.HideSpotlight).toHaveBeenCalled();
  });

  it("subscribes to navigation and settings events and returns an unsubscribe", () => {
    const off = vi.fn();
    let handler: ((e: { data: unknown }) => void) | undefined;
    vi.mocked(Events.On).mockImplementation(((_name: string, cb: (e: { data: unknown }) => void) => {
      handler = cb;
      return off;
    }) as never);
    const onNavigate = vi.fn();

    const unsubscribe = wailsBridge.onNavigate(onNavigate);
    handler!({ data: "/settings" });
    unsubscribe();

    expect(Events.On).toHaveBeenCalledWith("app:navigate", expect.any(Function));
    expect(onNavigate).toHaveBeenCalledWith("/settings");
    expect(off).toHaveBeenCalled();

    const onSettings = vi.fn();
    wailsBridge.onSettingsChanged(onSettings);
    handler!({ data: { theme: "dark" } });
    expect(Events.On).toHaveBeenCalledWith("settings:changed", expect.any(Function));
    expect(onSettings).toHaveBeenCalledWith({ theme: "dark" });
  });
});

