import { useId } from "react";
import { Switch } from "@/components/ui/switch";
import { useI18n } from "@/context/I18nContext";
import { usePlatform } from "@/lib/platform";
import { useSettingsStore } from "@/stores/settingsStore";

/** macOS: run as a menu-bar/tray app without a Dock icon (kora-os). */
export function DockSection() {
  const { t } = useI18n();
  const id = useId();
  const platform = usePlatform();
  const hidden = useSettingsStore((s) => s.settings.hideDockIcon);
  const update = useSettingsStore((s) => s.update);

  if (platform !== "mac") return null;
  return (
    <div className="flex items-center justify-between gap-4">
      <label htmlFor={id} className="grid gap-0.5">
        <span className="text-sm font-medium">{t("Show in Dock")}</span>
        <span className="text-xs text-muted-foreground">{t("When off, the app lives in the menu bar only")}</span>
      </label>
      <Switch id={id} aria-label={t("Show in Dock")} checked={!hidden} onCheckedChange={(on) => void update({ hideDockIcon: !on })} />
    </div>
  );
}
