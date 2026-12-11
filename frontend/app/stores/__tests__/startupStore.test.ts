import { beforeEach, describe, expect, it, vi } from "vitest";
import { wailsBridge } from "@/context/wailsBridge";
import { useStartupStore } from "@/stores/startupStore";

vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: { platform: () => "mac" as const, getLaunchAtLogin: vi.fn(), setLaunchAtLogin: vi.fn() },
}));

describe("useStartupStore", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    useStartupStore.setState(useStartupStore.getInitialState(), true);
  });

  it("is unknown until loaded, then reflects the OS registration", async () => {
    expect(useStartupStore.getState().launchAtLogin).toBeNull();
    vi.mocked(wailsBridge.getLaunchAtLogin).mockResolvedValue(true);

    await useStartupStore.getState().load();

    expect(useStartupStore.getState().launchAtLogin).toBe(true);
  });

  it("applies optimistically and persists through Go", async () => {
    vi.mocked(wailsBridge.setLaunchAtLogin).mockResolvedValue(undefined);

    await useStartupStore.getState().setLaunchAtLogin(true);

    expect(wailsBridge.setLaunchAtLogin).toHaveBeenCalledWith(true);
    expect(useStartupStore.getState().launchAtLogin).toBe(true);
  });

  it("rolls back and reports when the OS refuses", async () => {
    useStartupStore.setState({ launchAtLogin: false });
    vi.mocked(wailsBridge.setLaunchAtLogin).mockRejectedValue(new Error("denied"));

    await useStartupStore.getState().setLaunchAtLogin(true);

    expect(useStartupStore.getState().launchAtLogin).toBe(false);
    expect(useStartupStore.getState().error).toBe("denied");
  });

  it("treats a failed load as unavailable instead of throwing", async () => {
    vi.mocked(wailsBridge.getLaunchAtLogin).mockRejectedValue(new Error("unavailable"));

    await expect(useStartupStore.getState().load()).resolves.toBeUndefined();
    expect(useStartupStore.getState().launchAtLogin).toBeNull();
  });
});
