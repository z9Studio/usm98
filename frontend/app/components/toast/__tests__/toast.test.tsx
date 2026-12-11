import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Toaster } from "@/components/toast/Toaster";
import { toast, useToastStore } from "@/components/toast/toastStore";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const } }));

describe("toast", () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    useToastStore.setState({ toasts: [] });
  });
  afterEach(() => vi.useRealTimers());

  it("announces messages politely and errors assertively", () => {
    render(<Toaster />);

    act(() => {
      toast.success("Saved");
      toast.error("Disk full");
    });

    expect(screen.getByRole("status")).toHaveTextContent("Saved");
    expect(screen.getByRole("alert")).toHaveTextContent("Disk full");
  });

  it("dismisses itself after a few seconds", () => {
    render(<Toaster />);
    act(() => void toast.info("Hello"));

    act(() => vi.advanceTimersByTime(5000));

    expect(screen.queryByText("Hello")).not.toBeInTheDocument();
  });

  it("can be dismissed and can run an action", async () => {
    const undo = vi.fn();
    render(<Toaster />);
    act(() => void toast.info("Deleted", { action: { label: "Undo", onClick: undo } }));

    await userEvent.click(screen.getByRole("button", { name: "Undo" }));

    expect(undo).toHaveBeenCalled();
    expect(screen.queryByText("Deleted")).not.toBeInTheDocument();
  });

  it("keeps at most three toasts, newest first", () => {
    render(<Toaster />);
    act(() => ["1", "2", "3", "4"].forEach((m) => toast.info(m)));

    const texts = useToastStore.getState().toasts.map((t) => t.message);
    expect(texts).toEqual(["4", "3", "2"]);
  });
});
