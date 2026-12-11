import { beforeEach, describe, expect, it, vi } from "vitest";
import { Service as SettingsService } from "@bindings/settings";
import { onServerEvent, rpc } from "@/context/webTransport";
import { wailsBridge } from "@/context/wailsBridge";

vi.mock("@/lib/runtime", () => ({ isDesktop: () => false }));
vi.mock("@/context/webTransport", () => ({ rpc: vi.fn(), onServerEvent: vi.fn() }));
vi.mock("@bindings/settings", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@bindings/settings")>()),
  Service: { Get: vi.fn(), Update: vi.fn() },
}));

describe("wailsBridge in a browser (headless server)", () => {
  beforeEach(() => vi.clearAllMocks());

  it("reports that it is not the desktop app", () => {
    expect(wailsBridge.isDesktop()).toBe(false);
  });

  it("calls the server over RPC instead of Wails bindings", async () => {
    vi.mocked(rpc).mockResolvedValue({ theme: "dark", hideDockIcon: false });
    const next = { theme: "dark", hideDockIcon: false } as never;

    await wailsBridge.getSettings();
    await wailsBridge.updateSettings(next);
    await wailsBridge.getSystemInfo();
    await wailsBridge.checkForUpdates();

    expect(vi.mocked(rpc).mock.calls).toEqual([
      ["settings.Get"],
      ["settings.Update", next],
      ["system.Info"],
      ["updater.CheckForUpdates"],
    ]);
    expect(SettingsService.Get).not.toHaveBeenCalled();
  });

  it("receives server events over SSE", () => {
    const off = vi.fn();
    vi.mocked(onServerEvent).mockReturnValue(off);
    const cb = vi.fn();

    expect(wailsBridge.onSettingsChanged(cb)).toBe(off);
    wailsBridge.onUpdateAvailable(cb);

    expect(vi.mocked(onServerEvent).mock.calls.map((c) => c[0])).toEqual(["settings:changed", "update:available"]);
  });

  it("turns desktop-only features into harmless no-ops", async () => {
    await expect(wailsBridge.getLaunchAtLogin()).resolves.toBe(false);
    await expect(wailsBridge.listShortcuts()).resolves.toEqual([]);
    await expect(wailsBridge.windowIsMaximised()).resolves.toBe(false);
    await expect(wailsBridge.windowMinimise()).resolves.toBeUndefined();
    await expect(wailsBridge.setBadge(3)).resolves.toBeUndefined();
    await expect(wailsBridge.setLaunchAtLogin(true)).rejects.toThrow();
    await expect(wailsBridge.notifyNative("t", "b")).rejects.toThrow();
    expect(typeof wailsBridge.onNavigate(() => {})).toBe("function");
    expect(rpc).not.toHaveBeenCalled();
  });

  it("opens external links in a new, isolated tab", async () => {
    const open = vi.spyOn(window, "open").mockReturnValue(null);

    await wailsBridge.openExternal("https://example.com");

    expect(open).toHaveBeenCalledWith("https://example.com", "_blank", "noopener,noreferrer");
  });

  it("derives the platform from the browser", () => {
    vi.spyOn(navigator, "platform", "get").mockReturnValue("MacIntel");
    expect(wailsBridge.platform()).toBe("mac");
    vi.spyOn(navigator, "platform", "get").mockReturnValue("Win32");
    expect(wailsBridge.platform()).toBe("windows");
  });
});
