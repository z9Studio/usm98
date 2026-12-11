import { act, render } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { ThemeWatcher } from "@/components/ThemeWatcher";
import { useSettingsStore } from "@/stores/settingsStore";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const,} }));

/** Minimal controllable stand-in for window.matchMedia (absent in jsdom). */
function stubPrefersDark(initial: boolean) {
  const listeners = new Set<() => void>();
  const query = {
    matches: initial,
    addEventListener: (_: string, fn: () => void) => listeners.add(fn),
    removeEventListener: (_: string, fn: () => void) => listeners.delete(fn),
  };
  vi.stubGlobal("matchMedia", () => query);
  return (dark: boolean) => {
    query.matches = dark;
    listeners.forEach((fn) => fn());
  };
}

const root = document.documentElement;
const setTheme = (theme: Theme) => useSettingsStore.setState({ settings: { theme, hideDockIcon: false } });

describe("ThemeWatcher", () => {
  beforeEach(() => useSettingsStore.setState(useSettingsStore.getInitialState(), true));
  afterEach(() => {
    vi.unstubAllGlobals();
    root.className = "";
  });

  it("applies the theme from the settings store", () => {
    stubPrefersDark(true);
    setTheme(Theme.ThemeLight);

    render(<ThemeWatcher />);
    expect(root).not.toHaveClass("dark");

    act(() => setTheme(Theme.ThemeDark));
    expect(root).toHaveClass("dark");
  });

  it("follows OS preference changes when theme is system", () => {
    const setPrefersDark = stubPrefersDark(false);

    render(<ThemeWatcher />);
    expect(root).not.toHaveClass("dark");

    act(() => setPrefersDark(true));
    expect(root).toHaveClass("dark");
  });
});
