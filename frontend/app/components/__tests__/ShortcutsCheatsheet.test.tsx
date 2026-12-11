import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createRoutesStub } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { AppShortcuts } from "@/components/AppShortcuts";
import { useCheatsheetStore } from "@/components/ShortcutsCheatsheet";

const platform = vi.hoisted(() => ({ current: "windows" as "mac" | "windows" }));
vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => platform.current } }));

function renderApp() {
  const Stub = createRoutesStub([
    {
      path: "/",
      Component: () => (
        <>
          <AppShortcuts />
          <p>home page</p>
        </>
      ),
    },
    { path: "/settings", Component: () => <p>settings page</p> },
  ]);
  render(<Stub />);
}

describe("app shortcuts", () => {
  beforeEach(() => {
    platform.current = "windows";
    useCheatsheetStore.setState({ open: false });
  });

  it("Ctrl+, opens settings (no app menu on Windows)", async () => {
    renderApp();
    await screen.findByText("home page");

    fireEvent.keyDown(window, { key: ",", ctrlKey: true });

    expect(await screen.findByText("settings page")).toBeInTheDocument();
  });

  it("Ctrl+/ lists the shortcuts with this OS's keys", async () => {
    renderApp();
    await screen.findByText("home page");

    fireEvent.keyDown(window, { key: "/", ctrlKey: true });

    const sheet = within(await screen.findByRole("dialog", { name: "Keyboard shortcuts" }));
    expect(sheet.getByText("Ctrl+K")).toBeInTheDocument();
    expect(sheet.getByText("Ctrl+Shift+Space")).toBeInTheDocument();
    expect(sheet.getByText("Ctrl+,")).toBeInTheDocument();
  });

  it("uses macOS glyphs on mac and closes with Escape", async () => {
    platform.current = "mac";
    renderApp();
    await screen.findByText("home page");
    fireEvent.keyDown(window, { key: "/", metaKey: true });

    const dialog = await screen.findByRole("dialog", { name: "Keyboard shortcuts" });
    expect(within(dialog).getByText("⌘K")).toBeInTheDocument();
    fireEvent.keyDown(dialog, { key: "Escape" });

    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });
});
