import { render, screen } from "@testing-library/react";
import { createRoutesStub } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { TitleBar } from "@/layouts/TitleBar";
import { wailsBridge } from "@/context/wailsBridge";
import { beforeEach } from "vitest";
import { fireEvent } from "@testing-library/react";
import { useSpotlightStore } from "@/components/spotlight/spotlightStore";
import userEvent from "@testing-library/user-event";

const flags = vi.hoisted(() => ({ spotlight: true, notifications: true }));
vi.mock("@/lib/features", () => ({ isEnabled: (name: keyof typeof flags) => flags[name] ?? true }));
const platform = vi.hoisted(() => ({ current: "mac" as "mac" | "windows" | "linux" }));
vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: {
    updateSettings: vi.fn(),
    platform: () => platform.current,
    windowMinimise: vi.fn(),
    windowToggleMaximise: vi.fn(),
    windowIsMaximised: vi.fn().mockResolvedValue(false),
    windowClose: vi.fn(),
  },
}));
vi.stubGlobal("matchMedia", () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

describe("TitleBar", () => {
  beforeEach(() => {
    flags.spotlight = true;
    flags.notifications = true;
    platform.current = "mac";
    vi.mocked(wailsBridge.windowToggleMaximise).mockClear();
  });

  it("has language, theme, settings and notification controls", async () => {
    const Stub = createRoutesStub([{ path: "/", Component: TitleBar }]);
    render(<Stub />);

    expect(await screen.findByRole("button", { name: "Select language" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Switch to Dark mode" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Settings" })).toHaveAttribute("href", "/settings");
    expect(screen.getByRole("button", { name: /Notifications/ })).toBeInTheDocument();
  });

  it("opens spotlight from the search button", async () => {
    const Stub = createRoutesStub([{ path: "/", Component: TitleBar }]);
    render(<Stub />);

    await userEvent.click(await screen.findByRole("button", { name: "Search" }));

    expect(useSpotlightStore.getState().isOpen).toBe(true);
  });

  it("draws window controls and maximises on double-click on Windows", async () => {
    platform.current = "windows";
    const Stub = createRoutesStub([{ path: "/", Component: TitleBar }]);
    render(<Stub />);

    expect(await screen.findByRole("button", { name: "Minimize" })).toBeInTheDocument();
    fireEvent.doubleClick(screen.getByRole("banner"));

    expect(wailsBridge.windowToggleMaximise).toHaveBeenCalled();
  });

  it("leaves window chrome to macOS", async () => {
    const Stub = createRoutesStub([{ path: "/", Component: TitleBar }]);
    render(<Stub />);

    await screen.findByRole("button", { name: "Search" });
    expect(screen.queryByRole("button", { name: "Minimize" })).not.toBeInTheDocument();
    fireEvent.doubleClick(screen.getByRole("banner"));
    expect(wailsBridge.windowToggleMaximise).not.toHaveBeenCalled();
  });

  it("shows the platform's shortcut in the search tooltip label", async () => {
    platform.current = "windows";
    const Stub = createRoutesStub([{ path: "/", Component: TitleBar }]);
    render(<Stub />);

    expect(await screen.findByRole("button", { name: "Search" })).toHaveAttribute("data-shortcut", "Ctrl+K");
  });

  it("hides controls for features turned off in features.json", async () => {
    flags.spotlight = false;
    flags.notifications = false;
    const Stub = createRoutesStub([{ path: "/", Component: TitleBar }]);
    render(<Stub />);

    await screen.findByRole("link", { name: "Settings" });
    expect(screen.queryByRole("button", { name: "Search" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Notifications/ })).not.toBeInTheDocument();
  });

  it("has no window controls in a browser (headless server), even on Windows", async () => {
    platform.current = "windows";
    const w = window as unknown as { chrome?: unknown };
    const desktop = w.chrome;
    delete w.chrome;
    try {
      const Stub = createRoutesStub([{ path: "/", Component: TitleBar }]);
      render(<Stub />);

      expect(await screen.findByRole("link", { name: "Settings" })).toBeInTheDocument();
      expect(screen.queryByRole("button", { name: "Minimize" })).not.toBeInTheDocument();
    } finally {
      w.chrome = desktop;
    }
  });
});
