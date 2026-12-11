import { useEffect, useId } from "react";
import { Switch } from "@/components/ui/switch";
import { useI18n } from "@/context/I18nContext";
import { useStartupStore } from "@/stores/startupStore";

/** "Launch at login" — hidden where the OS has no login items. */
export function StartupSection() {
  const { t } = useI18n();
  const id = useId();
  const launchAtLogin = useStartupStore((s) => s.launchAtLogin);
  const error = useStartupStore((s) => s.error);
  const setLaunchAtLogin = useStartupStore((s) => s.setLaunchAtLogin);

  useEffect(() => void useStartupStore.getState().load(), []);

  if (launchAtLogin === null) return null;
  return (
    <div className="grid gap-1">
      <div className="flex items-center justify-between gap-4">
        <label htmlFor={id} className="grid gap-0.5">
          <span className="text-sm font-medium">{t("Launch at login")}</span>
          <span className="text-xs text-muted-foreground">{t("Start in the tray when you sign in")}</span>
        </label>
        <Switch
          id={id}
          aria-label={t("Launch at login")}
          checked={launchAtLogin}
          onCheckedChange={(on) => void setLaunchAtLogin(on)}
        />
      </div>
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {t("Could not save")}: {error}
        </p>
      )}
    </div>
  );
}
