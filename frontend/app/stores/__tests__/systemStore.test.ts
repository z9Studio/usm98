import { beforeEach, describe, expect, it, vi } from "vitest";
import { wailsBridge } from "@/context/wailsBridge";
import { useSystemStore } from "@/stores/systemStore";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const, getSystemInfo: vi.fn() } }));

const INFO = { name: "Go Boilerplate", version: "1.2.3", os: "darwin", arch: "arm64" };

describe("useSystemStore", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    useSystemStore.setState(useSystemStore.getInitialState(), true);
  });

  it("has no info until loaded", () => {
    expect(useSystemStore.getState().info).toBeNull();
  });

  it("load() fetches info once and reuses it afterwards", async () => {
    vi.mocked(wailsBridge.getSystemInfo).mockResolvedValue(INFO);

    await useSystemStore.getState().load();
    await useSystemStore.getState().load();

    expect(useSystemStore.getState().info).toEqual(INFO);
    expect(wailsBridge.getSystemInfo).toHaveBeenCalledTimes(1);
  });

  it("load() failing leaves info empty instead of rejecting", async () => {
    vi.mocked(wailsBridge.getSystemInfo).mockRejectedValue(new Error("backend unavailable"));

    await expect(useSystemStore.getState().load()).resolves.toBeUndefined();
    expect(useSystemStore.getState().info).toBeNull();
  });
});

