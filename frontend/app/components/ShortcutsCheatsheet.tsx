import { Dialog } from "@base-ui/react/dialog";
import { create } from "zustand";
import { useI18n } from "@/context/I18nContext";
import { formatShortcut, usePlatform } from "@/lib/platform";
import { APP_SHORTCUTS } from "@/lib/shortcuts";

export const useCheatsheetStore = create<{ open: boolean; setOpen: (open: boolean) => void }>()((set) => ({
  open: false,
  setOpen: (open) => set({ open }),
}));

/** ⌘/ — every keyboard shortcut, with this OS's keys. Mounted only while open. */
export function ShortcutsCheatsheet() {
  const open = useCheatsheetStore((s) => s.open);
  return open ? <Sheet /> : null;
}

function Sheet() {
  const { t } = useI18n();
  const platform = usePlatform();
  const setOpen = useCheatsheetStore((s) => s.setOpen);

  return (
    <Dialog.Root open onOpenChange={setOpen}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/40" />
        <Dialog.Popup className="fixed top-1/2 left-1/2 z-50 w-[min(440px,calc(100vw-2rem))] -translate-x-1/2 -translate-y-1/2 rounded-2xl border bg-popover p-5 text-popover-foreground shadow-2xl">
          <Dialog.Title className="mb-4 text-base font-semibold">{t("Keyboard shortcuts")}</Dialog.Title>
          <ul className="grid gap-2">
            {APP_SHORTCUTS.map((s) => (
              <li key={s.accelerator} className="flex items-center justify-between gap-4 text-sm">
                <span>
                  {t(s.label)}
                  {s.global && <span className="ml-2 text-xs text-muted-foreground">({t("system-wide")})</span>}
                </span>
                <kbd className="rounded-md border bg-muted px-2 py-0.5 font-mono text-xs">{formatShortcut(s.accelerator, platform)}</kbd>
              </li>
            ))}
          </ul>
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
