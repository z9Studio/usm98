import { useState } from "react";
import { IconBell } from "@tabler/icons-react";
import { SimpleTooltip } from "@/components/SimpleTooltip";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { useI18n } from "@/context/I18nContext";
import { cn } from "@/lib/utils";
import { selectUnreadCount, useNotificationStore } from "@/stores/notificationStore";
import { NotificationList } from "./NotificationList";

export function NotificationBell({ className }: { className?: string }) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  // Only the count is subscribed here; the list renders (and subscribes) only while open.
  const unread = useNotificationStore(selectUnreadCount);
  const label = unread > 0 ? `${t("Notifications")} (${unread} ${t("unread")})` : t("Notifications");

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <SimpleTooltip content={t("Notifications")}>
        <PopoverTrigger
          aria-label={label}
          className={cn(
            "relative flex size-7 items-center justify-center rounded-lg text-muted-foreground transition hover:bg-accent hover:text-foreground active:scale-95",
            className,
          )}
        >
          <IconBell size={16} stroke={1.75} />
          {unread > 0 && (
            <span className="absolute -top-0.5 -right-0.5 flex h-3.5 min-w-3.5 items-center justify-center rounded-full bg-destructive px-1 text-[9px] font-bold leading-none text-white">
              {unread > 9 ? "9+" : unread}
            </span>
          )}
        </PopoverTrigger>
      </SimpleTooltip>
      <PopoverContent align="end" className="w-80 p-0">
        <NotificationList onNavigate={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  );
}
