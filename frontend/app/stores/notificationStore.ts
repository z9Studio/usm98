import { create } from "zustand";
import { persist } from "zustand/middleware";
import { STORAGE_KEYS } from "@/lib/storageKeys";

export type NotificationType = "system" | "info" | "success" | "warning" | "error";

export interface AppNotification {
  id: string;
  title: string;
  body: string;
  type: NotificationType;
  timestamp: number;
  read: boolean;
  /** In-app route to open when the notification is clicked. */
  link?: string;
}

export interface NewNotification {
  title: string;
  body: string;
  type?: NotificationType;
  link?: string;
}

interface NotificationState {
  notifications: AppNotification[];
  addNotification: (payload: NewNotification) => void;
  markAsRead: (id: string) => void;
  markAllAsRead: () => void;
  removeNotification: (id: string) => void;
  clearAll: () => void;
}

const MAX_NOTIFICATIONS = 50;

export const selectUnreadCount = (s: NotificationState) =>
  s.notifications.reduce((count, n) => count + (n.read ? 0 : 1), 0);

export const useNotificationStore = create<NotificationState>()(
  persist(
    (set) => ({
      notifications: [],

      addNotification: ({ type = "info", ...payload }) =>
        set((s) => ({
          notifications: [
            { ...payload, type, id: crypto.randomUUID(), timestamp: Date.now(), read: false },
            ...s.notifications,
          ].slice(0, MAX_NOTIFICATIONS),
        })),

      markAsRead: (id) =>
        set((s) => ({
          notifications: s.notifications.map((n) => (n.id === id && !n.read ? { ...n, read: true } : n)),
        })),

      markAllAsRead: () =>
        set((s) => ({
          notifications: s.notifications.map((n) => (n.read ? n : { ...n, read: true })),
        })),

      removeNotification: (id) => set((s) => ({ notifications: s.notifications.filter((n) => n.id !== id) })),

      clearAll: () => set({ notifications: [] }),
    }),
    { name: STORAGE_KEYS.notifications, partialize: (s) => ({ notifications: s.notifications }) },
  ),
);
