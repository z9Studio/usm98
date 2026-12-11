import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { wailsBridge } from "@/context/wailsBridge";
import { DockSection } from "@/routes/(main)+/settings+/_components/DockSection";
import { UpdatesSection } from "@/routes/(main)+/settings+/_components/UpdatesSection";
import { useSettingsStore } from "@/stores/settingsStore";
import { useSystemStore } from "@/stores/systemStore";

const platform = vi.hoisted(() => ({ current: "mac" as "mac" | "windows" }));
vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: {
    platform: () => platform.current,
    updateSettings: vi.fn(),
    getSystemInfo: vi.fn(),
    checkForUpdates: vi.fn(),
    openExternal: vi.fn(),
  },
}));

describe("Dock setting (macOS)", () => {
  beforeEach(() => {
    platform.current = "mac";
    vi.mocked(wailsBridge.updateSettings).mockImplementation(async (s) => s);
    const st = { theme: Theme.ThemeSystem, hideDockIcon: false };
    useSettingsStore.setState({ settings: st, saved: st });
  });

  it("hides the Dock icon when switched off", async () => {
    render(<DockSection />);

    const toggle = screen.getByRole("switch", { name: "Show in Dock" });
    expect(toggle).toBeChecked();
    await userEvent.click(toggle);

    expect(wailsBridge.updateSettings).toHaveBeenCalledWith({ theme: Theme.ThemeSystem, hideDockIcon: true });
  });

  it("is not offered where there is no Dock", () => {
    platform.current = "windows";
    render(<DockSection />);

    expect(screen.queryByRole("switch", { name: "Show in Dock" })).not.toBeInTheDocument();
  });
});

describe("Updates setting", () => {
  beforeEach(() => {
    vi.mocked(wailsBridge.getSystemInfo).mockResolvedValue({ name: "App", version: "0.2.0", os: "darwin", arch: "arm64" });
    useSystemStore.setState(useSystemStore.getInitialState(), true);
  });

  it("reports when the app is up to date", async () => {
    vi.mocked(wailsBridge.checkForUpdates).mockResolvedValue({ current: "0.2.0", latest: "0.2.0", available: false, notes: "", url: "" });
    render(<UpdatesSection />);

    expect(await screen.findByText(/0\.2\.0/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Check for updates" }));

    expect(await screen.findByText("You're up to date.")).toBeInTheDocument();
  });

  it("offers the download page in the browser when a release is available", async () => {
    vi.mocked(wailsBridge.checkForUpdates).mockResolvedValue({
      current: "0.2.0",
      latest: "0.3.0",
      available: true,
      notes: "- Faster",
      url: "https://github.com/luviaGroup/go-boilerplate/releases/tag/v0.3.0",
    });
    render(<UpdatesSection />);

    await userEvent.click(screen.getByRole("button", { name: "Check for updates" }));
    await userEvent.click(await screen.findByRole("button", { name: "Download 0.3.0" }));

    expect(wailsBridge.openExternal).toHaveBeenCalledWith("https://github.com/luviaGroup/go-boilerplate/releases/tag/v0.3.0");
  });

  it("explains when the check fails", async () => {
    vi.mocked(wailsBridge.checkForUpdates).mockRejectedValue(new Error("HTTP 403"));
    render(<UpdatesSection />);

    await userEvent.click(screen.getByRole("button", { name: "Check for updates" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("HTTP 403");
  });
});
