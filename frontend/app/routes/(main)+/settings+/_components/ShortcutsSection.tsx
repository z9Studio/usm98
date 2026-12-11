import { useEffect, useState } from "react";
import { IconRotate } from "@tabler/icons-react";
import { useI18n } from "@/context/I18nContext";
import { acceleratorFromEvent, displayAccelerator } from "@/lib/accelerator";
import { usePlatform } from "@/lib/platform";
import { cn } from "@/lib/utils";
import { useShortcutsStore } from "@/stores/shortcutsStore";

const LABELS: Record<string, string> = {
  spotlight: "Spotlight from anywhere",
  showApp: "Show the app from anywhere",
};

/** Rebind system-wide shortcuts: click, press the new keys (Esc cancels). */
export function ShortcutsSection() {
  const { t } = useI18n();
  const platform = usePlatform();
  const bindings = useShortcutsStore((s) => s.bindings);
  const error = useShortcutsStore((s) => s.error);
  const save = useShortcutsStore((s) => s.set);
  const reset = useShortcutsStore((s) => s.reset);
  const [recording, setRecording] = useState<string | null>(null);

  useEffect(() => void useShortcutsStore.getState().load(), []);

  useEffect(() => {
    if (!recording) return;
    const onKeyDown = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();
      if (e.code === "Escape") {
        setRecording(null);
        return;
      }
      const accelerator = acceleratorFromEvent(e, platform);
      if (!accelerator) return; // keep waiting for modifier + key
      setRecording(null);
      void save(recording, accelerator);
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [recording, platform, save]);

  if (bindings.length === 0) return null;
  return (
    <fieldset className="grid gap-3">
      <legend className="mb-3 text-sm font-medium">{t("Global shortcuts")}</legend>
      {bindings.map((b) => {
        const label = t(LABELS[b.id] ?? b.id);
        const isRecording = recording === b.id;
        const shown = b.accelerator ? displayAccelerator(b.accelerator, platform) : t("Not set");
        return (
          <div key={b.id} className="flex items-center justify-between gap-3 text-sm">
            <span>{label}</span>
            <div className="flex items-center gap-1">
              <button
                type="button"
                aria-label={`${label}: ${shown}`}
                onClick={() => setRecording(isRecording ? null : b.id)}
                className={cn(
                  "min-w-28 rounded-md border px-2 py-1 font-mono text-xs",
                  isRecording ? "border-sky-500 text-sky-600 dark:text-sky-400" : "bg-muted",
                )}
              >
                {isRecording ? t("Press the new shortcut…") : shown}
              </button>
              {b.accelerator !== b.default && (
                <button
                  type="button"
                  aria-label={`${t("Reset")} ${label}`}
                  title={t("Reset")}
                  onClick={() => void reset(b.id)}
                  className="rounded-md p-1 text-muted-foreground hover:text-foreground"
                >
                  <IconRotate size={14} />
                </button>
              )}
            </div>
          </div>
        );
      })}
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {t("Could not save")}: {error}
        </p>
      )}
    </fieldset>
  );
}
