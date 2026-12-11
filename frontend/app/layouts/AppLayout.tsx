import { IconHome, IconSettings } from "@tabler/icons-react";
import { NavLink, Outlet, useLocation } from "react-router";
import { AppShortcuts } from "@/components/AppShortcuts";
import { SectionErrorBoundary } from "@/components/SectionErrorBoundary";
import { cn } from "@/lib/utils";
import { useI18n } from "@/context/I18nContext";
import { buttonVariants } from "@/components/ui/button";
import { SpotlightDialog } from "@/components/spotlight/SpotlightDialog";
import { APP_NAME } from "@/lib/brand";
import { isEnabled } from "@/lib/features";
import { usePlatform } from "@/lib/platform";
import { TitleBar } from "./TitleBar";

const NAV_ITEMS = [
  { to: "/", label: "Home", icon: IconHome },
  { to: "/settings", label: "Settings", icon: IconSettings },
];

export function AppLayout() {
  const { t } = useI18n();
  const platform = usePlatform();

  return (
    <div className="flex h-screen bg-background text-foreground">
      <aside className="flex w-56 shrink-0 flex-col border-r bg-sidebar text-sidebar-foreground">
        {/* macOS: room for the traffic lights. Windows/Linux: app name. Both drag the window. */}
        <div className="drag-region flex h-12 shrink-0 items-center px-5 text-sm font-semibold">
          {platform !== "mac" && APP_NAME}
        </div>
        <nav className="grid gap-1 px-3">
          {NAV_ITEMS.map(({ to, label, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              end
              className={({ isActive }) =>
                cn(buttonVariants({ variant: isActive ? "secondary" : "ghost" }), "justify-start gap-2")
              }
            >
              <Icon aria-hidden size={16} />
              {t(label)}
            </NavLink>
          ))}
        </nav>
      </aside>
      <main className="flex-1 overflow-auto">
        <TitleBar />
        <div className="p-8">
          <RouteOutlet />
        </div>
      </main>
      {isEnabled("spotlight") && <SpotlightDialog />}
      <AppShortcuts />
    </div>
  );
}

// Leaf component: only it re-renders on location changes, not the whole layout.
function RouteOutlet() {
  const { pathname } = useLocation();
  return (
    <SectionErrorBoundary resetKey={pathname}>
      <Outlet />
    </SectionErrorBoundary>
  );
}
