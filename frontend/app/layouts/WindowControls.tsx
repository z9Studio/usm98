import { useCallback, useEffect, useState } from "react";
import { wailsBridge } from "@/context/wailsBridge";
import { useI18n } from "@/context/I18nContext";
import { cn } from "@/lib/utils";

const BUTTON =
  "no-drag flex h-full w-11 items-center justify-center text-muted-foreground transition-colors hover:bg-foreground/10 hover:text-foreground";

/** Minimise / maximise-restore / close for the frameless Windows & Linux window (kora-os). */
export function WindowControls() {
  const { t } = useI18n();
  const [maximised, setMaximised] = useState(false);

  const sync = useCallback(() => void wailsBridge.windowIsMaximised().then(setMaximised, () => {}), []);

  useEffect(() => {
    sync();
    let frame = 0;
    const onResize = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(sync);
    };
    window.addEventListener("resize", onResize);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("resize", onResize);
    };
  }, [sync]);

  const toggleMaximise = async () => {
    await wailsBridge.windowToggleMaximise();
    sync();
  };

  return (
    <div className="no-drag flex h-full shrink-0 items-stretch" onDoubleClick={(e) => e.stopPropagation()}>
      <button type="button" aria-label={t("Minimize")} title={t("Minimize")} className={BUTTON} onClick={() => void wailsBridge.windowMinimise()}>
        <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden>
          <path d="M1 5h8" stroke="currentColor" strokeWidth="1.1" strokeLinecap="round" />
        </svg>
      </button>
      <button
        type="button"
        aria-label={maximised ? t("Restore") : t("Maximize")}
        title={maximised ? t("Restore") : t("Maximize")}
        className={BUTTON}
        onClick={() => void toggleMaximise()}
      >
        {maximised ? (
          <svg width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden>
            <path d="M3 2.5V1.5h6v6H8" stroke="currentColor" strokeWidth="1.1" />
            <rect x="1" y="2.5" width="6" height="6" stroke="currentColor" strokeWidth="1.1" />
          </svg>
        ) : (
          <svg width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden>
            <rect x="1.5" y="1.5" width="7" height="7" stroke="currentColor" strokeWidth="1.1" />
          </svg>
        )}
      </button>
      <button
        type="button"
        aria-label={t("Close")}
        title={t("Close")}
        className={cn(BUTTON, "hover:bg-[#e81123] hover:text-white")}
        onClick={() => void wailsBridge.windowClose()}
      >
        <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden>
          <path d="M1.5 1.5l7 7M8.5 1.5l-7 7" stroke="currentColor" strokeWidth="1.1" strokeLinecap="round" />
        </svg>
      </button>
    </div>
  );
}
