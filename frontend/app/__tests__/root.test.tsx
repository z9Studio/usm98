import { render, screen, waitFor } from "@testing-library/react";
import { createRoutesStub } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { wailsBridge } from "@/context/wailsBridge";
import App, { clientLoader } from "@/root";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const, getSettings: vi.fn(), onNavigate: () => () => {}, onSettingsChanged: () => () => {}, setBadge: vi.fn().mockResolvedValue(undefined), onUpdateAvailable: () => () => {} } }));

describe("root route", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    document.documentElement.className = "";
  });

  it("loads settings into the store and applies the saved theme", async () => {
    vi.stubGlobal("matchMedia", () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
    vi.mocked(wailsBridge.getSettings).mockResolvedValue({ theme: Theme.ThemeDark, hideDockIcon: false });
    const Stub = createRoutesStub([
      { id: "root", Component: App, loader: clientLoader, children: [{ index: true, Component: () => <p>child</p> }] },
    ]);

    render(<Stub />);

    expect(await screen.findByText("child")).toBeInTheDocument();
    // Applied in a passive effect after the loader commits: wait for it, don't race it.
    await waitFor(() => expect(document.documentElement).toHaveClass("dark"));
  });
});
