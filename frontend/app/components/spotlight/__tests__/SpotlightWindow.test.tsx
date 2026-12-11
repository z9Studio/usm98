import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { SpotlightWindow } from "@/components/spotlight/SpotlightWindow";
import { wailsBridge } from "@/context/wailsBridge";
import { useSettingsStore } from "@/stores/settingsStore";

vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: { platform: () => "mac" as const,
    getSettings: vi.fn(),
    updateSettings: vi.fn(),
    openMain: vi.fn(),
    hideSpotlight: vi.fn(),
    onSettingsChanged: () => () => {},
  },
}));

describe("SpotlightWindow (floating ⌘⇧Space panel)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useSettingsStore.setState(useSettingsStore.getInitialState(), true);
    vi.mocked(wailsBridge.getSettings).mockResolvedValue({ theme: Theme.ThemeDark, hideDockIcon: false });
    vi.mocked(wailsBridge.openMain).mockResolvedValue(undefined);
    vi.mocked(wailsBridge.hideSpotlight).mockResolvedValue(undefined);
  });

  it("loads settings so the panel matches the app theme", async () => {
    render(<SpotlightWindow />);

    await vi.waitFor(() => expect(useSettingsStore.getState().settings.theme).toBe(Theme.ThemeDark));
  });

  it("opens the main window at the chosen route", async () => {
    render(<SpotlightWindow />);

    await userEvent.type(screen.getByRole("combobox"), "settings{Enter}");

    expect(wailsBridge.openMain).toHaveBeenCalledWith("/settings");
  });

  it("asks Go to hide the panel on Escape", async () => {
    render(<SpotlightWindow />);

    await userEvent.type(screen.getByRole("combobox"), "{Escape}");

    expect(wailsBridge.hideSpotlight).toHaveBeenCalled();
  });

  it("starts fresh every time the panel is shown again", async () => {
    render(<SpotlightWindow />);
    await userEvent.type(screen.getByRole("combobox"), "sett");

    act(() => {
      fireEvent(window, new Event("focus"));
    });

    expect(screen.getByRole("combobox")).toHaveValue("");
    expect(screen.getByRole("combobox")).toHaveFocus();
  });
});
