import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { ThemeToggle } from "@/components/ThemeToggle";
import { wailsBridge } from "@/context/wailsBridge";
import { useSettingsStore } from "@/stores/settingsStore";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const, updateSettings: vi.fn() } }));

const prefersDark = (dark: boolean) =>
  vi.stubGlobal("matchMedia", () => ({ matches: dark, addEventListener() {}, removeEventListener() {} }));
const setTheme = (theme: Theme) => useSettingsStore.setState({ settings: { theme, hideDockIcon: false }, saved: { theme, hideDockIcon: false } });

describe("ThemeToggle", () => {
  beforeEach(() => {
    vi.mocked(wailsBridge.updateSettings).mockImplementation(async (s) => s);
    useSettingsStore.setState(useSettingsStore.getInitialState(), true);
  });
  afterEach(() => vi.unstubAllGlobals());

  it("offers light mode when the OS makes the system theme dark", async () => {
    prefersDark(true);
    setTheme(Theme.ThemeSystem);
    render(<ThemeToggle />);

    await userEvent.click(screen.getByRole("button", { name: "Switch to Light mode" }));

    expect(wailsBridge.updateSettings).toHaveBeenCalledWith({ theme: Theme.ThemeLight, hideDockIcon: false });
  });

  it("offers dark mode when the light theme is active", async () => {
    prefersDark(true);
    setTheme(Theme.ThemeLight);
    render(<ThemeToggle />);

    await userEvent.click(screen.getByRole("button", { name: "Switch to Dark mode" }));

    expect(wailsBridge.updateSettings).toHaveBeenCalledWith({ theme: Theme.ThemeDark, hideDockIcon: false });
    expect(screen.getByRole("button", { name: "Switch to Light mode" })).toBeInTheDocument();
  });
});
