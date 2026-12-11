import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRoutesStub, useNavigate, type NavigateFunction } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Theme } from "@bindings/settings";
import { wailsBridge } from "@/context/wailsBridge";
import { useI18nStore } from "@/context/I18nContext";
import { useSettingsStore } from "@/stores/settingsStore";
import { useSystemStore } from "@/stores/systemStore";

const layout = vi.hoisted(() => ({ n: 0 }));
const themeSection = vi.hoisted(() => ({ n: 0 }));
const langSection = vi.hoisted(() => ({ n: 0 }));

vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: { platform: () => "mac" as const,
    getSettings: vi.fn(),
    updateSettings: vi.fn(),
    getSystemInfo: vi.fn(),
    onNavigate: () => () => {},
    onSettingsChanged: () => () => {}, setBadge: vi.fn().mockResolvedValue(undefined), onUpdateAvailable: () => () => {},
  },
}));
vi.mock("@/layouts/AppLayout", async (orig) => {
  const mod = await orig<typeof import("@/layouts/AppLayout")>();
  const { countRenders } = await import("./renderCounter");
  return { ...mod, AppLayout: countRenders(mod.AppLayout, layout) };
});
vi.mock("@/routes/(main)+/settings+/_components/ThemeSection", async (orig) => {
  const mod = await orig<typeof import("@/routes/(main)+/settings+/_components/ThemeSection")>();
  const { countRenders } = await import("./renderCounter");
  return { ...mod, ThemeSection: countRenders(mod.ThemeSection, themeSection) };
});
vi.mock("@/routes/(main)+/settings+/_components/LanguageSection", async (orig) => {
  const mod = await orig<typeof import("@/routes/(main)+/settings+/_components/LanguageSection")>();
  const { countRenders } = await import("./renderCounter");
  return { ...mod, LanguageSection: countRenders(mod.LanguageSection, langSection) };
});

import App, { clientLoader as rootLoader } from "@/root";
import LayoutRoute from "@/routes/(main)+/_layout";
import IndexRoute, { clientLoader as indexLoader } from "@/routes/(main)+/_index";
import SettingsRoute from "@/routes/(main)+/settings+/_index";

// Flush pending effects and microtasks deterministically (no wall-clock sleeps).
const settle = () => act(async () => {});
let navigate: NavigateFunction;
function NavGrabber() {
  navigate = useNavigate();
  return null;
}

async function mountAt(path: string) {
  const Stub = createRoutesStub([
    {
      id: "root",
      Component: () => (
        <>
          <NavGrabber />
          <App />
        </>
      ),
      loader: rootLoader,
      children: [
        {
          Component: LayoutRoute,
          children: [
            { index: true, Component: IndexRoute, loader: indexLoader },
            { path: "settings", Component: SettingsRoute },
          ],
        },
      ],
    },
  ]);
  render(<Stub initialEntries={[path]} />); // no StrictMode: it doubles counts
  await screen.findByRole("heading");
  await settle();
  expect(layout.n).toBeGreaterThanOrEqual(1); // sanity: real tree mounted
  layout.n = themeSection.n = langSection.n = 0;
}

afterEach(cleanup);
beforeEach(() => {
  vi.resetAllMocks();
  vi.stubGlobal("matchMedia", () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
  useSettingsStore.setState(useSettingsStore.getInitialState(), true);
  useSystemStore.setState(useSystemStore.getInitialState(), true);
  useI18nStore.setState(useI18nStore.getInitialState(), true);
  vi.mocked(wailsBridge.getSettings).mockResolvedValue({ theme: Theme.ThemeDark, hideDockIcon: false });
  vi.mocked(wailsBridge.updateSettings).mockImplementation(async (s) => s);
  vi.mocked(wailsBridge.getSystemInfo).mockResolvedValue({ name: "App", version: "1", os: "darwin", arch: "arm64" });
});

describe("render budget", () => {
  it("changing theme re-renders only ThemeSection, once", async () => {
    await mountAt("/settings");
    await userEvent.click(screen.getByRole("radio", { name: "Light" }));
    await waitFor(() => expect(useSettingsStore.getState().saved.theme).toBe(Theme.ThemeLight));
    await settle();
    expect({ layout: layout.n, theme: themeSection.n, lang: langSection.n }).toEqual({ layout: 0, theme: 1, lang: 0 });
  });

  it("unrelated store updates render nothing", async () => {
    await mountAt("/settings");
    act(() => useSystemStore.setState({ info: { name: "X", version: "2", os: "linux", arch: "amd64" } }));
    expect({ layout: layout.n, theme: themeSection.n, lang: langSection.n }).toEqual({ layout: 0, theme: 0, lang: 0 });
  });

  it("changing language re-renders every translated component once (positive control)", async () => {
    await mountAt("/settings");
    act(() => useI18nStore.getState().setLocale("vi"));
    expect({ layout: layout.n, theme: themeSection.n, lang: langSection.n }).toEqual({ layout: 1, theme: 1, lang: 1 });
  });

  it("navigating between pages re-renders the layout at most once per navigation", async () => {
    await mountAt("/settings");
    await act(async () => navigate("/"));
    await screen.findByRole("heading", { name: "App" });
    await act(async () => navigate("/settings"));
    await screen.findByRole("heading", { name: "Settings" });
    await settle();
    expect(layout.n).toBeLessThanOrEqual(2);
  });
});
