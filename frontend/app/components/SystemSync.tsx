import { useEffect } from "react";
import { wailsBridge } from "@/context/wailsBridge";
import { useI18nStore } from "@/context/I18nContext";
import { selectUnreadCount, useNotificationStore } from "@/stores/notificationStore";

/**
 * Main window ↔ OS integration (kora-os):
 * - unread count → app icon badge (macOS Dock)
 * - notifications added while the window is in the background → native OS notification
 * - background update check → in-app notification
 */
export function SystemSync() {
  useEffect(() => {
    void wailsBridge.setBadge(selectUnreadCount(useNotificationStore.getState()));
    const seen = new Set(useNotificationStore.getState().notifications.map((n) => n.id));

    const unsubscribe = useNotificationStore.subscribe((state, prev) => {
      const unread = selectUnreadCount(state);
      if (unread !== selectUnreadCount(prev)) void wailsBridge.setBadge(unread);

      for (const n of state.notifications) {
        if (seen.has(n.id)) continue;
        seen.add(n.id);
        if (!document.hasFocus()) {
          wailsBridge.notifyNative(n.title, n.body, n.link ?? "").catch(() => {
            // unsupported (e.g. unbundled macOS dev build): the bell still has it
          });
        }
      }
    });

    const offUpdate = wailsBridge.onUpdateAvailable((r) => {
      const t = useI18nStore.getState().t;
      useNotificationStore.getState().addNotification({
        title: t("Update available"),
        body: `${t("Version")} ${r.latest} ${t("is ready to download.")}`,
        type: "info",
        link: "/settings",
      });
    });

    return () => {
      unsubscribe();
      offUpdate();
    };
  }, []);

  return null;
}
