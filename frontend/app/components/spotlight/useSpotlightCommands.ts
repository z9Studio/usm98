import { useMemo } from "react";
import { IconBellCheck, IconHome, IconLanguage, IconMoon, IconSettings } from "@tabler/icons-react";
import { Theme } from "@bindings/settings";
import { useI18n } from "@/context/I18nContext";
import { useColorScheme } from "@/hooks/useColorScheme";
import { LOCALE_OPTIONS } from "@/lib/locales";
import { formatShortcut, usePlatform } from "@/lib/platform";
import { selectUnreadCount, useNotificationStore } from "@/stores/notificationStore";
import { useSettingsStore } from "@/stores/settingsStore";
import type { SpotlightCommand, SpotlightHost } from "./spotlightTypes";

/** Commands shared by the in-app palette (⌘K) and the floating spotlight window. */
export function useSpotlightCommands(host: SpotlightHost): SpotlightCommand[] {
  const { t, locale, setLocale } = useI18n();
  const isDark = useColorScheme() === "dark";
  const setTheme = useSettingsStore((s) => s.setTheme);
  const unread = useNotificationStore(selectUnreadCount);
  const markAllAsRead = useNotificationStore((s) => s.markAllAsRead);
  const platform = usePlatform();

  return useMemo(() => {
    const go = t("Go to");
    const quick = t("Quick Settings");
    const toggleDark = (on: boolean) => setTheme(on ? Theme.ThemeDark : Theme.ThemeLight);

    const commands: SpotlightCommand[] = [
      {
        id: "nav:home",
        group: go,
        title: t("Home"),
        description: t("App overview: version and platform"),
        icon: IconHome,
        tone: "sky",
        keywords: ["home", "dashboard", "start", "overview"],
        run: () => host.navigate("/"),
      },
      {
        id: "nav:settings",
        group: go,
        title: t("Settings"),
        description: t("Theme, language and preferences"),
        icon: IconSettings,
        tone: "zinc",
        badge: formatShortcut("Mod+,", platform),
        keywords: ["settings", "preferences", "options", "config"],
        run: () => host.navigate("/settings"),
      },
      {
        id: "theme:dark",
        group: quick,
        title: t("Dark mode"),
        description: t("Toggle dark / light appearance"),
        icon: IconMoon,
        tone: "yellow",
        keywords: ["theme", "dark", "light", "appearance", "mode"],
        toggle: { checked: isDark, onToggle: toggleDark },
        run: () => toggleDark(!isDark),
      },
      ...LOCALE_OPTIONS.filter((o) => o.value !== locale).map(
        (o): SpotlightCommand => ({
          id: `locale:${o.value}`,
          group: quick,
          title: `${t("Language")}: ${o.label}`,
          description: t("Switch the interface language"),
          icon: IconLanguage,
          tone: "indigo",
          badge: o.badge,
          keywords: ["language", "locale", o.value, o.badge],
          run: () => setLocale(o.value),
        }),
      ),
    ];
    if (unread > 0) {
      commands.push({
        id: "notifications:read",
        group: t("Notifications"),
        title: t("Mark all as read"),
        description: `${unread} ${t("unread")}`,
        icon: IconBellCheck,
        tone: "emerald",
        keywords: ["notifications", "read", "clear"],
        run: markAllAsRead,
      });
    }
    return commands;
  }, [t, locale, setLocale, isDark, setTheme, unread, markAllAsRead, host, platform]);
}
