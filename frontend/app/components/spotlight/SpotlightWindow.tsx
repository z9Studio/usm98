import { useEffect, useState } from "react";
import { CrossWindowSync } from "@/components/CrossWindowSync";
import { ThemeWatcher } from "@/components/ThemeWatcher";
import { wailsBridge } from "@/context/wailsBridge";
import { APP_NAME } from "@/lib/brand";
import { formatShortcut, usePlatform } from "@/lib/platform";
import { useSettingsStore } from "@/stores/settingsStore";
import { SpotlightPalette } from "./SpotlightPalette";
import type { SpotlightHost } from "./spotlightTypes";
import { useSpotlightCommands } from "./useSpotlightCommands";

// The floating window has no router: navigation is handed to the main window.
const HOST: SpotlightHost = {
  navigate: (path) => void wailsBridge.openMain(path),
  close: () => void wailsBridge.hideSpotlight(),
};

/** Root of spotlight.html: the ⌘⇧Space panel (kept minimal to stay light on RAM). */
export function SpotlightWindow() {
  // Go reuses the hidden window: every show (focus) starts a fresh palette.
  const [session, setSession] = useState(0);

  useEffect(() => {
    void useSettingsStore.getState().load();
    const offSettings = wailsBridge.onSettingsChanged((s) => useSettingsStore.getState().receive(s));
    const onFocus = () => setSession((n) => n + 1);
    window.addEventListener("focus", onFocus);
    return () => {
      offSettings();
      window.removeEventListener("focus", onFocus);
    };
  }, []);

  return (
    <>
      <ThemeWatcher />
      <CrossWindowSync />
      <SpotlightCard key={session} />
    </>
  );
}

function SpotlightCard() {
  const commands = useSpotlightCommands(HOST);
  const platform = usePlatform();
  return (
    // Padding leaves room for the card shadow inside the transparent window.
    <div className="flex h-screen items-start justify-center p-5">
      <div className="flex max-h-full w-full flex-col overflow-hidden rounded-2xl border border-zinc-200 bg-spotlight-bg shadow-spotlight dark:border-white/10">
        <SpotlightPalette host={HOST} commands={commands} title={`${APP_NAME} Spotlight`} shortcutHint={formatShortcut("Mod+Shift+Space", platform)} />
      </div>
    </div>
  );
}
