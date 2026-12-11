import { useEffect, useMemo } from "react";
import { Dialog } from "@base-ui/react/dialog";
import { useNavigate } from "react-router";
import { APP_NAME } from "@/lib/brand";
import { formatShortcut, usePlatform } from "@/lib/platform";
import { SpotlightPalette } from "./SpotlightPalette";
import { useSpotlightStore } from "./spotlightStore";
import type { SpotlightHost } from "./spotlightTypes";
import { useSpotlightCommands } from "./useSpotlightCommands";

/** In-app command palette: ⌘K / Ctrl+K anywhere in the main window. */
export function SpotlightDialog() {
  const isOpen = useSpotlightStore((s) => s.isOpen);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "k") {
        e.preventDefault();
        useSpotlightStore.getState().toggle();
      }
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, []);

  // Mounted only while open: no hidden palette, commands or subscriptions kept alive.
  return isOpen ? <OpenDialog /> : null;
}

function OpenDialog() {
  const navigate = useNavigate();
  const close = useSpotlightStore((s) => s.close);
  const host = useMemo<SpotlightHost>(() => ({ navigate: (path) => navigate(path), close }), [navigate, close]);
  const commands = useSpotlightCommands(host);
  const platform = usePlatform();

  return (
    <Dialog.Root open onOpenChange={(open) => !open && close()}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/50 transition-opacity" />
        <Dialog.Popup
          aria-label="Spotlight"
          className="fixed top-[18%] left-1/2 z-50 flex max-h-[70vh] w-full max-w-[640px] -translate-x-1/2 flex-col overflow-hidden rounded-2xl border border-zinc-200 bg-spotlight-bg shadow-spotlight focus:outline-none dark:border-white/10"
        >
          <SpotlightPalette
            host={host}
            commands={commands}
            title={`${APP_NAME} Spotlight`}
            shortcutHint={formatShortcut("Mod+K", platform)}
            className="max-h-[70vh] [&_[role=listbox]]:max-h-[380px]"
          />
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
