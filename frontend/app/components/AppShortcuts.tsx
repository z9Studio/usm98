import { useEffect } from "react";
import { useNavigate } from "react-router";
import { usePlatform } from "@/lib/platform";
import { isModOnly } from "@/lib/shortcuts";
import { ShortcutsCheatsheet, useCheatsheetStore } from "./ShortcutsCheatsheet";

/**
 * In-window shortcuts: ⌘, / Ctrl+, opens Settings (Windows/Linux have no app
 * menu to provide it) and ⌘/ / Ctrl+/ toggles the shortcuts cheatsheet.
 */
export function AppShortcuts() {
  const navigate = useNavigate();
  const isMac = usePlatform() === "mac";

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (!isModOnly(e, isMac)) return;
      if (e.key === ",") {
        e.preventDefault();
        void navigate("/settings");
      } else if (e.key === "/") {
        e.preventDefault();
        const { open, setOpen } = useCheatsheetStore.getState();
        setOpen(!open);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [navigate, isMac]);

  return <ShortcutsCheatsheet />;
}
