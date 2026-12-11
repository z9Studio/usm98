import { Browser, Events, System, Window } from "@wailsio/runtime";
import { Service as DesktopService } from "@bindings/desktop";
import { AppNavigate, SettingsChanged, UpdateAvailable } from "@bindings/events";
import { UI as NotifyUI } from "@bindings/notify";
import { Service as SettingsService, type Settings } from "@bindings/settings";
import { UI as ShortcutsService, type Binding } from "@bindings/shortcuts";
import { Service as StartupService } from "@bindings/startup";
import { Service as SystemService, type Info } from "@bindings/system";
import { UI as UpdaterUI, type Result as UpdateResult } from "@bindings/updater";
import { isDesktop } from "@/lib/runtime";
import { onServerEvent, rpc } from "./webTransport";

type Platform = "mac" | "windows" | "linux";

/** Inside the Wails desktop app: generated Go bindings + Wails runtime. */
const desktop = {
  getSystemInfo: (): Promise<Info> => SystemService.Info(),
  getSettings: (): Promise<Settings> => SettingsService.Get(),
  updateSettings: (next: Settings): Promise<Settings> => SettingsService.Update(next),
  getLaunchAtLogin: (): Promise<boolean> => StartupService.LaunchAtLogin(),
  setLaunchAtLogin: (on: boolean): Promise<void> => StartupService.SetLaunchAtLogin(on),
  listShortcuts: async (): Promise<Binding[]> => (await ShortcutsService.List()) ?? [],
  setShortcut: (id: string, accelerator: string): Promise<void> => ShortcutsService.Set(id, accelerator),
  resetShortcut: (id: string): Promise<void> => ShortcutsService.Reset(id),
  openExternal: (url: string): Promise<void> => Browser.OpenURL(url),
  platform: (): Platform => (System.IsMac() ? "mac" : System.IsWindows() ? "windows" : "linux"),
  windowMinimise: (): Promise<void> => Window.Minimise(),
  windowToggleMaximise: (): Promise<void> => Window.ToggleMaximise(),
  windowIsMaximised: (): Promise<boolean> => Window.IsMaximised(),
  windowClose: (): Promise<void> => Window.Close(),
  openMain: (path: string): Promise<void> => DesktopService.OpenMain(path),
  hideSpotlight: (): Promise<void> => DesktopService.HideSpotlight(),
  setBadge: (count: number): Promise<void> => DesktopService.SetBadge(count),
  notifyNative: (title: string, body: string, link = ""): Promise<void> => NotifyUI.Notify(title, body, link),
  checkForUpdates: (): Promise<UpdateResult> => UpdaterUI.CheckForUpdates(),
  onNavigate: (cb: (path: string) => void): (() => void) => Events.On(AppNavigate, (e) => cb(e.data as string)),
  onUpdateAvailable: (cb: (result: UpdateResult) => void): (() => void) =>
    Events.On(UpdateAvailable, (e) => cb(e.data as UpdateResult)),
  onSettingsChanged: (cb: (settings: Settings) => void): (() => void) =>
    Events.On(SettingsChanged, (e) => cb(e.data as Settings)),
};

const unavailable = (what: string) => () => Promise.reject(new Error(`${what} is only available in the desktop app`));
const done = () => Promise.resolve();
const noop = () => {};

/** In a browser served by the headless server (cmd/server): RPC + SSE; desktop-only features are inert. */
const web: typeof desktop = {
  getSystemInfo: () => rpc<Info>("system.Info"),
  getSettings: () => rpc<Settings>("settings.Get"),
  updateSettings: (next) => rpc<Settings>("settings.Update", next),
  getLaunchAtLogin: () => Promise.resolve(false),
  setLaunchAtLogin: unavailable("Launch at login"),
  listShortcuts: () => Promise.resolve([]),
  setShortcut: unavailable("Global shortcuts"),
  resetShortcut: unavailable("Global shortcuts"),
  openExternal: async (url) => {
    window.open(url, "_blank", "noopener,noreferrer");
  },
  platform: () => {
    const p = navigator.platform.toLowerCase();
    return p.startsWith("mac") || /iphone|ipad/.test(p) ? "mac" : p.startsWith("win") ? "windows" : "linux";
  },
  windowMinimise: done,
  windowToggleMaximise: done,
  windowIsMaximised: () => Promise.resolve(false),
  windowClose: done,
  openMain: done,
  hideSpotlight: done,
  setBadge: done,
  notifyNative: unavailable("Native notifications"),
  checkForUpdates: () => rpc<UpdateResult>("updater.CheckForUpdates"),
  onNavigate: () => noop,
  onUpdateAvailable: (cb) => onServerEvent(UpdateAvailable, cb),
  onSettingsChanged: (cb) => onServerEvent(SettingsChanged, cb),
};

const impl = () => (isDesktop() ? desktop : web);

/**
 * Single entry point from the UI to the Go backend, in the desktop app
 * (Wails bindings) and in a browser (headless server over HTTP).
 * Stores call this instead of importing generated bindings directly,
 * so tests mock one module and binding regeneration touches one file.
 */
export const wailsBridge = {
  /** True inside the desktop app; false in a browser (headless server). */
  isDesktop,
  getSystemInfo: () => impl().getSystemInfo(),
  getSettings: () => impl().getSettings(),
  updateSettings: (next: Settings) => impl().updateSettings(next),
  /** Launch at login (OS login item). Desktop only. */
  getLaunchAtLogin: () => impl().getLaunchAtLogin(),
  setLaunchAtLogin: (on: boolean) => impl().setLaunchAtLogin(on),
  /** System-wide shortcuts (rebindable, persisted by Go). Desktop only. */
  listShortcuts: () => impl().listShortcuts(),
  setShortcut: (id: string, accelerator: string) => impl().setShortcut(id, accelerator),
  resetShortcut: (id: string) => impl().resetShortcut(id),
  /** Opens a URL in the user's default browser / mail client (a new tab on the web). */
  openExternal: (url: string) => impl().openExternal(url),

  /** Host OS (synchronous): from Wails on desktop, from the browser on the web. */
  platform: (): Platform => impl().platform(),

  /** Frameless window controls (Windows/Linux title bar). Close keeps the app in the tray. */
  windowMinimise: () => impl().windowMinimise(),
  windowToggleMaximise: () => impl().windowToggleMaximise(),
  windowIsMaximised: () => impl().windowIsMaximised(),
  windowClose: () => impl().windowClose(),

  /** Spotlight → main window: shows (or creates) the main window at an in-app path. */
  openMain: (path: string) => impl().openMain(path),
  hideSpotlight: () => impl().hideSpotlight(),
  /** Unread count on the app icon (macOS Dock); 0 clears it. */
  setBadge: (count: number) => impl().setBadge(count),
  /** Native OS notification; link (in-app path) opens on click. */
  notifyNative: (title: string, body: string, link = "") => impl().notifyNative(title, body, link),
  checkForUpdates: () => impl().checkForUpdates(),

  /** Main window: Go asks to route somewhere (tray, spotlight). Returns unsubscribe. */
  onNavigate: (cb: (path: string) => void) => impl().onNavigate(cb),
  /** A newer release was found by the background check. Returns unsubscribe. */
  onUpdateAvailable: (cb: (result: UpdateResult) => void) => impl().onUpdateAvailable(cb),
  /** Any window: settings were saved (possibly by another window). Returns unsubscribe. */
  onSettingsChanged: (cb: (settings: Settings) => void) => impl().onSettingsChanged(cb),
};
