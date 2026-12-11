import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { wailsBridge } from "@/context/wailsBridge";
import { WindowControls } from "@/layouts/WindowControls";

vi.mock("@/context/wailsBridge", () => ({
  wailsBridge: { platform: () => "mac" as const,
    windowMinimise: vi.fn(),
    windowToggleMaximise: vi.fn(),
    windowIsMaximised: vi.fn(),
    windowClose: vi.fn(),
  },
}));

describe("WindowControls (Windows/Linux frameless window)", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(wailsBridge.windowIsMaximised).mockResolvedValue(false);
  });

  it("minimises and closes the window", async () => {
    render(<WindowControls />);

    await userEvent.click(screen.getByRole("button", { name: "Minimize" }));
    await userEvent.click(screen.getByRole("button", { name: "Close" }));

    expect(wailsBridge.windowMinimise).toHaveBeenCalled();
    expect(wailsBridge.windowClose).toHaveBeenCalled();
  });

  it("toggles maximise and switches to a restore button", async () => {
    render(<WindowControls />);
    vi.mocked(wailsBridge.windowIsMaximised).mockResolvedValue(true);

    await userEvent.click(screen.getByRole("button", { name: "Maximize" }));

    expect(wailsBridge.windowToggleMaximise).toHaveBeenCalled();
    await waitFor(() => expect(screen.getByRole("button", { name: "Restore" })).toBeInTheDocument());
  });
});
