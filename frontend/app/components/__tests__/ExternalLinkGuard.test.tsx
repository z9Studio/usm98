import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ExternalLinkGuard } from "@/components/ExternalLinkGuard";
import { wailsBridge } from "@/context/wailsBridge";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const, openExternal: vi.fn() } }));

function renderLinks() {
  render(
    <>
      <ExternalLinkGuard />
      <a href="https://example.com/docs">
        <span>external</span>
      </a>
      <a href="mailto:hi@example.com">mail</a>
      <a href="/settings">internal</a>
    </>,
  );
}

describe("ExternalLinkGuard", () => {
  beforeEach(() => vi.mocked(wailsBridge.openExternal).mockReset().mockResolvedValue(undefined));

  it("opens external links in the system browser instead of the app window", () => {
    renderLinks();

    const click = fireEvent.click(screen.getByText("external"));

    expect(click).toBe(false); // default navigation prevented
    expect(wailsBridge.openExternal).toHaveBeenCalledWith("https://example.com/docs");
  });

  it("hands mailto links to the OS", () => {
    renderLinks();

    fireEvent.click(screen.getByText("mail"));

    expect(wailsBridge.openExternal).toHaveBeenCalledWith("mailto:hi@example.com");
  });

  it("leaves in-app links alone", () => {
    renderLinks();

    fireEvent.click(screen.getByText("internal"));

    expect(wailsBridge.openExternal).not.toHaveBeenCalled();
  });
});
