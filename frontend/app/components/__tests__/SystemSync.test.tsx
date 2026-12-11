import { act, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { SystemSync } from "@/components/SystemSync";
import { wailsBridge } from "@/context/wailsBridge";
import { useNotificationStore } from "@/stores/notificationStore";

const update = vi.hoisted(() => ({ handler: undefined as ((r: unknown) => void) | undefined }));
vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: {
    platform: () => "mac" as const,
    setBadge: vi.fn().mockResolvedValue(undefined),
    notifyNative: vi.fn().mockResolvedValue(undefined),
    onUpdateAvailable: (cb: (r: unknown) => void) => ((update.handler = cb), () => {}),
  },
}));

const add = (title: string, link?: string) =>
  act(() => useNotificationStore.getState().addNotification({ title, body: `${title}!`, link }));

describe("SystemSync", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    useNotificationStore.setState({ notifications: [] });
  });
  afterEach(() => vi.restoreAllMocks());

  it("mirrors the unread count on the app icon badge", () => {
    render(<SystemSync />);
    expect(wailsBridge.setBadge).toHaveBeenLastCalledWith(0);

    add("a");
    add("b");
    expect(wailsBridge.setBadge).toHaveBeenLastCalledWith(2);

    act(() => useNotificationStore.getState().markAllAsRead());
    expect(wailsBridge.setBadge).toHaveBeenLastCalledWith(0);
  });

  it("shows a native notification only when the window is not focused", () => {
    const focused = vi.spyOn(document, "hasFocus").mockReturnValue(true);
    render(<SystemSync />);

    add("seen in app");
    expect(wailsBridge.notifyNative).not.toHaveBeenCalled();

    focused.mockReturnValue(false);
    add("Build finished", "/settings");
    expect(wailsBridge.notifyNative).toHaveBeenCalledWith("Build finished", "Build finished!", "/settings");
  });

  it("does not replay existing notifications on start", () => {
    vi.spyOn(document, "hasFocus").mockReturnValue(false);
    useNotificationStore.getState().addNotification({ title: "old", body: "x" });

    render(<SystemSync />);

    expect(wailsBridge.notifyNative).not.toHaveBeenCalled();
  });

  it("turns an update announcement into an in-app notification", () => {
    vi.spyOn(document, "hasFocus").mockReturnValue(true);
    render(<SystemSync />);

    act(() => update.handler!({ latest: "0.3.0", url: "https://github.com/x", available: true }));

    const [n] = useNotificationStore.getState().notifications;
    expect(n.title).toBe("Update available");
    expect(n.body).toContain("0.3.0");
    expect(n.link).toBe("/settings");
  });
});
