import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRoutesStub } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { wailsBridge } from "@/context/wailsBridge";
import { useI18nStore } from "@/context/I18nContext";
import { useSettingsStore } from "@/stores/settingsStore";
import { useStartupStore } from "@/stores/startupStore";
import SettingsRoute from "@/routes/(main)+/settings+/_index";

const runtime = vi.hoisted(() => ({ desktop: true }));
vi.mock("@/lib/runtime", () => ({ isDesktop: () => runtime.desktop }));

vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: { platform: () => "mac" as const,
    getSettings: vi.fn(),
    updateSettings: vi.fn(),
    getLaunchAtLogin: vi.fn(),
    setLaunchAtLogin: vi.fn(),
  },
}));

async function renderSettings() {
  await useSettingsStore.getState().load(); // what root's clientLoader does
  const Stub = createRoutesStub([{ path: "/settings", Component: SettingsRoute }]);
  render(<Stub initialEntries={["/settings"]} />);
}

describe("Settings route", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    useSettingsStore.setState(useSettingsStore.getInitialState(), true);
    useI18nStore.setState(useI18nStore.getInitialState(), true);
    useStartupStore.setState(useStartupStore.getInitialState(), true);
    runtime.desktop = true;
    vi.mocked(wailsBridge.getLaunchAtLogin).mockResolvedValue(false);
    vi.mocked(wailsBridge.setLaunchAtLogin).mockResolvedValue(undefined);
    vi.mocked(wailsBridge.getSettings).mockResolvedValue({ theme: Theme.ThemeDark, hideDockIcon: false });
    vi.mocked(wailsBridge.updateSettings).mockImplementation(async (s) => s);
  });

  it("marks the saved theme as selected", async () => {
    await renderSettings();

    expect(await screen.findByRole("radio", { name: "Dark" })).toBeChecked();
    expect(screen.getByRole("radio", { name: "Light" })).not.toBeChecked();
  });

  it("saves the theme the user picks", async () => {
    await renderSettings();

    await userEvent.click(await screen.findByRole("radio", { name: "Light" }));

    expect(wailsBridge.updateSettings).toHaveBeenCalledWith({ theme: Theme.ThemeLight, hideDockIcon: false });
    expect(screen.getByRole("radio", { name: "Light" })).toBeChecked();
  });

  it("tells the user when saving fails", async () => {
    vi.mocked(wailsBridge.updateSettings).mockRejectedValue(new Error("disk full"));
    await renderSettings();

    await userEvent.click(await screen.findByRole("radio", { name: "Light" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("disk full");
    expect(screen.getByRole("radio", { name: "Dark" })).toBeChecked();
  });

  it("switches the UI language", async () => {
    await renderSettings();

    await userEvent.click(await screen.findByRole("radio", { name: "Tiếng Việt" }));

    expect(screen.getByRole("heading", { name: "Cài đặt" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Tối" })).toBeChecked();
  });

  it("reads from the store instead of calling Go again (root already loaded it)", async () => {
    const mod = await import("@/routes/(main)+/settings+/_index");
    useSettingsStore.setState({ settings: { theme: Theme.ThemeLight, hideDockIcon: false }, saved: { theme: Theme.ThemeLight, hideDockIcon: false } });
    const Stub = createRoutesStub([
      { path: "/settings", Component: mod.default, loader: (mod as { clientLoader?: () => unknown }).clientLoader },
    ]);
    render(<Stub initialEntries={["/settings"]} />);

    expect(await screen.findByRole("radio", { name: "Light" })).toBeChecked();
    expect(wailsBridge.getSettings).not.toHaveBeenCalled();
  });

  it("turns launch at login on", async () => {
    await renderSettings();

    const toggle = await screen.findByRole("switch", { name: "Launch at login" });
    expect(toggle).not.toBeChecked();
    await userEvent.click(toggle);

    expect(wailsBridge.setLaunchAtLogin).toHaveBeenCalledWith(true);
    expect(toggle).toBeChecked();
  });

  it("hides launch at login where the OS does not support it", async () => {
    vi.mocked(wailsBridge.getLaunchAtLogin).mockRejectedValue(new Error("unsupported"));
    await renderSettings();

    await screen.findByRole("radio", { name: "Dark" });
    expect(screen.queryByRole("switch", { name: "Launch at login" })).not.toBeInTheDocument();
  });

  it("offers desktop-only settings in the desktop app", async () => {
    await renderSettings();

    expect(await screen.findByRole("switch", { name: "Launch at login" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Sign out" })).not.toBeInTheDocument();
  });

  it("hides desktop-only settings in a browser and offers sign out", async () => {
    runtime.desktop = false;
    await renderSettings();

    expect(await screen.findByRole("radio", { name: "Dark" })).toBeInTheDocument();
    expect(screen.queryByRole("switch", { name: "Launch at login" })).not.toBeInTheDocument();
    expect(screen.queryByRole("switch", { name: "Show in Dock" })).not.toBeInTheDocument();
    expect(screen.queryByText("Global shortcuts")).not.toBeInTheDocument();
    const signOut = screen.getByRole("button", { name: "Sign out" });
    expect(signOut.closest("form")).toHaveAttribute("action", "/api/auth/logout");
    expect(signOut.closest("form")).toHaveAttribute("method", "post");
  });
});
