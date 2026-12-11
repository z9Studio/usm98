import { IconMoon, IconSun } from "@tabler/icons-react";
import { Theme } from "@bindings/settings";
import { SimpleTooltip } from "@/components/SimpleTooltip";
import { useI18n } from "@/context/I18nContext";
import { useColorScheme } from "@/hooks/useColorScheme";
import { cn } from "@/lib/utils";
import { useSettingsStore } from "@/stores/settingsStore";

export function ThemeToggle({ className }: { className?: string }) {
  const { t } = useI18n();
  const isDark = useColorScheme() === "dark";
  const setTheme = useSettingsStore((s) => s.setTheme);
  const label = isDark ? t("Switch to Light mode") : t("Switch to Dark mode");

  return (
    <SimpleTooltip content={label}>
      <button
        type="button"
        aria-label={label}
        onClick={() => void setTheme(isDark ? Theme.ThemeLight : Theme.ThemeDark)}
        className={cn(
          "flex size-7 items-center justify-center rounded-lg text-muted-foreground transition hover:bg-accent hover:text-foreground active:scale-95",
          className,
        )}
      >
        {isDark ? <IconSun size={16} stroke={1.75} /> : <IconMoon size={16} stroke={1.75} />}
      </button>
    </SimpleTooltip>
  );
}
