import { formatDistanceToNow } from "date-fns";
import { vi as viLocale } from "date-fns/locale";
import { IconX } from "@tabler/icons-react";
import { useNavigate } from "react-router";
import { useI18n } from "@/context/I18nContext";
import { cn } from "@/lib/utils";
import { useNotificationStore, type AppNotification } from "@/stores/notificationStore";

export function NotificationList({ onNavigate }: { onNavigate: () => void }) {
  const { t, locale } = useI18n();
  const navigate = useNavigate();
  const notifications = useNotificationStore((s) => s.notifications);
  const markAsRead = useNotificationStore((s) => s.markAsRead);
  const markAllAsRead = useNotificationStore((s) => s.markAllAsRead);
  const removeNotification = useNotificationStore((s) => s.removeNotification);
  const clearAll = useNotificationStore((s) => s.clearAll);

  const open = (n: AppNotification) => {
    markAsRead(n.id);
    if (n.link) {
      onNavigate();
      navigate(n.link);
    }
  };
  const timeAgo = (ts: number) =>
    formatDistanceToNow(ts, { addSuffix: true, locale: locale === "vi" ? viLocale : undefined });

  return (
    <div className="flex max-h-96 flex-col">
      <div className="flex items-center justify-between border-b px-3 py-2">
        <span className="text-sm font-semibold">{t("Notifications")}</span>
        {notifications.length > 0 && (
          <div className="flex gap-2 text-xs">
            <button type="button" onClick={markAllAsRead} className="text-muted-foreground hover:text-foreground">
              {t("Mark all as read")}
            </button>
            <button type="button" onClick={clearAll} className="text-muted-foreground hover:text-destructive">
              {t("Clear all")}
            </button>
          </div>
        )}
      </div>

      {notifications.length === 0 ? (
        <p className="px-3 py-8 text-center text-sm text-muted-foreground">{t("No notifications")}</p>
      ) : (
        <ul className="overflow-y-auto">
          {notifications.map((n) => (
            <li key={n.id} className="group relative border-b last:border-b-0">
              <button
                type="button"
                onClick={() => open(n)}
                className={cn("block w-full px-3 py-2.5 pr-8 text-left hover:bg-accent", !n.read && "bg-primary/5")}
              >
                <span className="flex items-center gap-1.5 text-sm font-medium">
                  {!n.read && <span aria-hidden className="size-1.5 shrink-0 rounded-full bg-primary" />}
                  {n.title}
                </span>
                <span className="mt-0.5 block text-xs text-muted-foreground">{n.body}</span>
                <span className="mt-1 block text-[11px] text-muted-foreground/70">{timeAgo(n.timestamp)}</span>
              </button>
              <button
                type="button"
                aria-label={t("Dismiss")}
                onClick={() => removeNotification(n.id)}
                className="absolute top-2 right-2 rounded p-0.5 text-muted-foreground opacity-0 transition group-hover:opacity-100 hover:text-foreground focus-visible:opacity-100"
              >
                <IconX size={14} />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
