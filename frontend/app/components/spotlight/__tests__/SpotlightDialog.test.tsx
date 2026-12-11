import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRoutesStub } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { SpotlightDialog } from "@/components/spotlight/SpotlightDialog";
import { useSpotlightStore } from "@/components/spotlight/spotlightStore";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const, updateSettings: vi.fn() } }));

function renderApp() {
  const Stub = createRoutesStub([
    {
      path: "/",
      Component: () => (
        <>
          <SpotlightDialog />
          <p>home page</p>
        </>
      ),
    },
    { path: "/settings", Component: () => <p>settings page</p> },
  ]);
  render(<Stub />);
}

describe("SpotlightDialog (in-app ⌘K)", () => {
  beforeEach(() => useSpotlightStore.setState({ isOpen: false }));

  it("is not mounted until opened", async () => {
    renderApp();

    await screen.findByText("home page");
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
  });

  it("opens with Cmd+K and Ctrl+K", async () => {
    renderApp();
    await screen.findByText("home page");

    fireEvent.keyDown(window, { key: "k", metaKey: true });
    expect(await screen.findByRole("combobox")).toHaveFocus();

    useSpotlightStore.getState().close();
    await waitFor(() => expect(screen.queryByRole("combobox")).not.toBeInTheDocument());
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    expect(await screen.findByRole("combobox")).toBeInTheDocument();
  });

  it("navigates in-app and closes", async () => {
    renderApp();
    await screen.findByText("home page");
    fireEvent.keyDown(window, { key: "k", metaKey: true });

    await userEvent.type(await screen.findByRole("combobox"), "settings{Enter}");

    expect(await screen.findByText("settings page")).toBeInTheDocument();
    expect(useSpotlightStore.getState().isOpen).toBe(false);
  });

  it("closes on Escape", async () => {
    renderApp();
    await screen.findByText("home page");
    fireEvent.keyDown(window, { key: "k", metaKey: true });

    await userEvent.type(await screen.findByRole("combobox"), "{Escape}");

    await waitFor(() => expect(screen.queryByRole("combobox")).not.toBeInTheDocument());
  });
});
