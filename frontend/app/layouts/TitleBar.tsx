import type { MouseEvent } from "react";
import { IconSearch, IconSettings } from "@tabler/icons-react";
import { NavLink } from "react-router";
import { LanguageToggle } from "@/components/LanguageToggle";
import { NotificationBell } from "@/components/notifications/NotificationBell";
import { SimpleTooltip } from "@/components/SimpleTooltip";
import { ThemeToggle } from "@/components/ThemeToggle";
import { useSpotlightStore } from "@/components/spotlight/spotlightStore";
import { useI18n } from "@/context/I18nContext";
import { wailsBridge } from "@/context/wailsBridge";
import { isEnabled } from "@/lib/features";
import { formatShortcut, usePlatform } from "@/lib/platform";
import { isDesktop } from "@/lib/runtime";
import { cn } from "@/lib/utils";
import { WindowControls } from "./WindowControls";

const ICON_BUTTON =
  "flex size-7 items-center justify-center rounded-lg text-muted-foreground transition hover:bg-accent hover:text-foreground active:scale-95";

/**
 * Top bar: window drag area + global controls. On Windows/Linux the window is
 * frameless, so this bar also draws the caption buttons and maximises on
 * double-click (macOS keeps its native traffic lights and behaviour).
 */
export function TitleBar() {
  const { t } = useI18n();
  const platform = usePlatform();
  const openSpotlight = useSpotlightStore((s) => s.open);
  const searchShortcut = formatShortcut("Mod+K", platform);
  // Desktop Windows/Linux windows are frameless; a browser tab has its own chrome.
  const frameless = isDesktop() && platform !== "mac";

  const onDoubleClick = (e: MouseEvent<HTMLElement>) => {
    if (!frameless || (e.target as Element).closest("button, a, input")) return;
    void wailsBridge.windowToggleMaximise();
  };

  return (
    <header
      role="banner"
      onDoubleClick={onDoubleClick}
      className={cn("drag-region flex h-12 shrink-0 items-center justify-end border-b", frameless ? "pl-3" : "px-3")}
    >
      <div className="no-drag flex h-full items-center gap-1">
        <LanguageToggle />
        <ThemeToggle />
        {isEnabled("spotlight") && (
          <SimpleTooltip content={`${t("Search")} (${searchShortcut})`}>
            <button type="button" aria-label={t("Search")} data-shortcut={searchShortcut} onClick={openSpotlight} className={ICON_BUTTON}>
              <IconSearch size={16} stroke={1.75} />
            </button>
          </SimpleTooltip>
        )}
        <SimpleTooltip content={t("Settings")}>
          <NavLink
            to="/settings"
            aria-label={t("Settings")}
            className={({ isActive }) => cn(ICON_BUTTON, isActive && "bg-accent text-foreground")}
          >
            <IconSettings size={16} stroke={1.75} />
          </NavLink>
        </SimpleTooltip>
        {isEnabled("notifications") && <NotificationBell />}
        {frameless && (
          <>
            <div className="mx-1 h-4 w-px bg-border" aria-hidden />
            <WindowControls />
          </>
        )}
      </div>
    </header>
  );
}
