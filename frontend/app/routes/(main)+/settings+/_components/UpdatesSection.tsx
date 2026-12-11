import { useEffect, useState } from "react";
import type { Result } from "@bindings/updater";
import { Button } from "@/components/ui/button";
import { useI18n } from "@/context/I18nContext";
import { wailsBridge } from "@/context/wailsBridge";
import { useSystemStore } from "@/stores/systemStore";

type Status = { kind: "idle" } | { kind: "checking" } | { kind: "done"; result: Result } | { kind: "error"; message: string };

/** Current version + manual update check; downloads open in the browser. */
export function UpdatesSection() {
  const { t } = useI18n();
  const version = useSystemStore((s) => s.info?.version);
  const [status, setStatus] = useState<Status>({ kind: "idle" });

  useEffect(() => void useSystemStore.getState().load(), []);

  const check = async () => {
    setStatus({ kind: "checking" });
    try {
      setStatus({ kind: "done", result: await wailsBridge.checkForUpdates() });
    } catch (err) {
      setStatus({ kind: "error", message: err instanceof Error ? err.message : String(err) });
    }
  };

  return (
    <div className="grid gap-2">
      <div className="flex items-center justify-between gap-4">
        <div className="grid gap-0.5">
          <span className="text-sm font-medium">{t("Updates")}</span>
          {version && (
            <span className="text-xs text-muted-foreground">
              {t("Version")} {version}
            </span>
          )}
        </div>
        <Button variant="outline" size="sm" disabled={status.kind === "checking"} onClick={() => void check()}>
          {status.kind === "checking" ? t("Checking…") : t("Check for updates")}
        </Button>
      </div>
      {status.kind === "done" && !status.result.available && (
        <p className="text-sm text-muted-foreground">{t("You're up to date.")}</p>
      )}
      {status.kind === "done" && status.result.available && (
        <div className="flex items-center justify-between gap-3 rounded-lg border border-sky-500/30 bg-sky-500/10 p-3 text-sm">
          <span>
            {t("Version")} {status.result.latest} {t("is ready to download.")}
          </span>
          <Button size="sm" onClick={() => void wailsBridge.openExternal(status.result.url)}>
            {t("Download")} {status.result.latest}
          </Button>
        </div>
      )}
      {status.kind === "error" && (
        <p role="alert" className="text-sm text-destructive">
          {t("Could not check for updates")}: {status.message}
        </p>
      )}
    </div>
  );
}
