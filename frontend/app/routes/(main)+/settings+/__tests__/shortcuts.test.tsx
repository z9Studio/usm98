import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { wailsBridge } from "@/context/wailsBridge";
import { ShortcutsSection } from "@/routes/(main)+/settings+/_components/ShortcutsSection";
import { useShortcutsStore } from "@/stores/shortcutsStore";

vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: {
    platform: () => "mac" as const,
    listShortcuts: vi.fn(),
    setShortcut: vi.fn(),
    resetShortcut: vi.fn(),
  },
}));

const BINDINGS = [
  { id: "spotlight", accelerator: "CmdOrCtrl+Shift+Space", default: "CmdOrCtrl+Shift+Space" },
  { id: "showApp", accelerator: "Alt+K", default: "CmdOrCtrl+Shift+K" },
];

describe("Global shortcuts settings", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    useShortcutsStore.setState(useShortcutsStore.getInitialState(), true);
    vi.mocked(wailsBridge.listShortcuts).mockResolvedValue(structuredClone(BINDINGS));
    vi.mocked(wailsBridge.setShortcut).mockResolvedValue(undefined);
    vi.mocked(wailsBridge.resetShortcut).mockResolvedValue(undefined);
  });

  it("lists actions with their current shortcut", async () => {
    render(<ShortcutsSection />);

    expect(await screen.findByRole("button", { name: /Spotlight from anywhere: ⌘⇧Space/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Show the app from anywhere: ⌥K/ })).toBeInTheDocument();
  });

  it("records a new shortcut and saves it", async () => {
    render(<ShortcutsSection />);
    await userEvent.click(await screen.findByRole("button", { name: /Spotlight from anywhere/ }));
    expect(screen.getByText("Press the new shortcut…")).toBeInTheDocument();

    fireEvent.keyDown(window, { key: "j", code: "KeyJ", metaKey: true, altKey: true });

    expect(wailsBridge.setShortcut).toHaveBeenCalledWith("spotlight", "CmdOrCtrl+Alt+J");
    expect(await screen.findByRole("button", { name: /Spotlight from anywhere: ⌘⌥J/ })).toBeInTheDocument();
  });

  it("Escape cancels recording", async () => {
    render(<ShortcutsSection />);
    await userEvent.click(await screen.findByRole("button", { name: /Spotlight from anywhere/ }));

    fireEvent.keyDown(window, { key: "Escape", code: "Escape" });

    expect(screen.queryByText("Press the new shortcut…")).not.toBeInTheDocument();
    expect(wailsBridge.setShortcut).not.toHaveBeenCalled();
  });

  it("keeps the old shortcut and explains when Go refuses", async () => {
    vi.mocked(wailsBridge.setShortcut).mockRejectedValue(new Error("shortcut is taken by another application"));
    render(<ShortcutsSection />);
    await userEvent.click(await screen.findByRole("button", { name: /Spotlight from anywhere/ }));

    fireEvent.keyDown(window, { key: "j", code: "KeyJ", metaKey: true, altKey: true });

    expect(await screen.findByRole("alert")).toHaveTextContent("taken by another application");
    expect(screen.getByRole("button", { name: /Spotlight from anywhere: ⌘⇧Space/ })).toBeInTheDocument();
  });

  it("resets a changed shortcut to its default", async () => {
    render(<ShortcutsSection />);

    await userEvent.click(await screen.findByRole("button", { name: "Reset Show the app from anywhere" }));

    expect(wailsBridge.resetShortcut).toHaveBeenCalledWith("showApp");
    expect(await screen.findByRole("button", { name: /Show the app from anywhere: ⌘⇧K/ })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Reset Spotlight from anywhere" })).not.toBeInTheDocument();
  });
});
