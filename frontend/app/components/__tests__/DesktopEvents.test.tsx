import { act, render, screen } from "@testing-library/react";
import { createRoutesStub } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { DesktopEvents } from "@/components/DesktopEvents";
import { wailsBridge } from "@/context/wailsBridge";
import { useSettingsStore } from "@/stores/settingsStore";

const handlers = vi.hoisted(() => ({ navigate: undefined as ((p: string) => void) | undefined, settings: undefined as ((s: unknown) => void) | undefined }));
const off = vi.hoisted(() => vi.fn());
vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: { platform: () => "mac" as const,
    updateSettings: vi.fn(),
    onNavigate: (cb: (p: string) => void) => ((handlers.navigate = cb), off),
    onSettingsChanged: (cb: (s: unknown) => void) => ((handlers.settings = cb), off),
  },
}));

function renderApp() {
  const Stub = createRoutesStub([
    {
      path: "/",
      Component: () => (
        <>
          <DesktopEvents />
          <p>home page</p>
        </>
      ),
    },
    { path: "/settings", Component: () => <p>settings page</p> },
  ]);
  return render(<Stub />);
}

describe("DesktopEvents", () => {
  beforeEach(() => {
    off.mockClear();
    useSettingsStore.setState(useSettingsStore.getInitialState(), true);
  });

  it("routes when Go asks the main window to navigate (tray, spotlight)", async () => {
    renderApp();
    await screen.findByText("home page");

    await act(async () => {
      await handlers.navigate!("/settings");
    });

    expect(await screen.findByText("settings page")).toBeInTheDocument();
  });

  it("applies settings saved by another window", async () => {
    renderApp();
    await screen.findByText("home page");

    act(() => handlers.settings!({ theme: Theme.ThemeDark, hideDockIcon: false }));

    expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeDark);
    expect(wailsBridge.updateSettings).not.toHaveBeenCalled();
  });

  it("unsubscribes on unmount", async () => {
    const { unmount } = renderApp();
    await screen.findByText("home page");

    unmount();

    expect(off).toHaveBeenCalledTimes(2);
  });
});
