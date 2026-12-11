import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createRoutesStub } from "react-router";
import { beforeEach, describe, expect, it } from "vitest";
import { NotificationBell } from "@/components/notifications/NotificationBell";
import { useI18nStore } from "@/context/I18nContext";
import { useNotificationStore } from "@/stores/notificationStore";

function renderBell() {
  const Stub = createRoutesStub([
    { path: "/", Component: NotificationBell },
    { path: "/settings", Component: () => <p>settings page</p> },
  ]);
  render(<Stub />);
}

const notify = (title: string, link?: string) =>
  useNotificationStore.getState().addNotification({ title, body: `${title} details`, link });

describe("NotificationBell", () => {
  beforeEach(() => {
    localStorage.clear();
    useI18nStore.setState(useI18nStore.getInitialState(), true);
    useNotificationStore.setState({ notifications: [] });
  });

  it("shows the unread count on the bell", async () => {
    notify("a");
    notify("b");
    renderBell();

    expect(await screen.findByRole("button", { name: "Notifications (2 unread)" })).toHaveTextContent("2");
  });

  it("shows an empty state", async () => {
    renderBell();

    await userEvent.click(await screen.findByRole("button", { name: "Notifications" }));

    expect(await screen.findByText("No notifications")).toBeInTheDocument();
  });

  it("marks everything as read", async () => {
    notify("a");
    notify("b");
    renderBell();

    await userEvent.click(await screen.findByRole("button", { name: /Notifications/ }));
    await userEvent.click(await screen.findByRole("button", { name: "Mark all as read" }));

    expect(screen.getByRole("button", { name: "Notifications" })).not.toHaveTextContent("2");
  });

  it("opens the linked page and marks the item read", async () => {
    notify("Update ready", "/settings");
    renderBell();

    await userEvent.click(await screen.findByRole("button", { name: /Notifications/ }));
    await userEvent.click(await screen.findByRole("button", { name: /Update ready/ }));

    expect(await screen.findByText("settings page")).toBeInTheDocument();
    expect(useNotificationStore.getState().notifications[0].read).toBe(true);
  });

  it("clears all notifications", async () => {
    notify("a");
    renderBell();

    await userEvent.click(await screen.findByRole("button", { name: /Notifications/ }));
    await userEvent.click(await screen.findByRole("button", { name: "Clear all" }));

    expect(await screen.findByText("No notifications")).toBeInTheDocument();
  });
});
