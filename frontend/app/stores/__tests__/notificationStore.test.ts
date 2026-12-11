import { beforeEach, describe, expect, it } from "vitest";
import { useNotificationStore } from "@/stores/notificationStore";

const store = () => useNotificationStore.getState();
const add = (title: string) => store().addNotification({ title, body: `${title} body` });

describe("useNotificationStore", () => {
  beforeEach(() => {
    localStorage.clear();
    useNotificationStore.setState({ notifications: [] });
  });

  it("adds notifications newest first and unread", () => {
    add("first");
    add("second");

    expect(store().notifications.map((n) => n.title)).toEqual(["second", "first"]);
    expect(store().notifications.every((n) => !n.read)).toBe(true);
    expect(new Set(store().notifications.map((n) => n.id)).size).toBe(2);
  });

  it("marks one or all as read", () => {
    add("a");
    add("b");
    const [b] = store().notifications;

    store().markAsRead(b.id);
    expect(store().notifications.map((n) => n.read)).toEqual([true, false]);

    store().markAllAsRead();
    expect(store().notifications.every((n) => n.read)).toBe(true);
  });

  it("removes one or clears all", () => {
    add("a");
    add("b");

    store().removeNotification(store().notifications[0].id);
    expect(store().notifications.map((n) => n.title)).toEqual(["a"]);

    store().clearAll();
    expect(store().notifications).toEqual([]);
  });

  it("keeps at most 50 notifications", () => {
    for (let i = 0; i < 55; i++) add(`n${i}`);

    expect(store().notifications).toHaveLength(50);
    expect(store().notifications[0].title).toBe("n54");
  });

  it("persists notifications across restarts", () => {
    add("kept");

    expect(localStorage.getItem("app.notifications")).toContain("kept");
  });

  it("selectUnreadCount counts unread items", async () => {
    const { selectUnreadCount } = await import("@/stores/notificationStore");
    add("a");
    add("b");
    store().markAsRead(store().notifications[0].id);

    expect(selectUnreadCount(store())).toBe(1);
  });
});
