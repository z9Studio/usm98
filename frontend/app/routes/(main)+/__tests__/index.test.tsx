import { render, screen } from "@testing-library/react";
import { createRoutesStub } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { wailsBridge } from "@/context/wailsBridge";
import { useSystemStore } from "@/stores/systemStore";
import IndexRoute, { clientLoader } from "@/routes/(main)+/_index";

vi.mock("@/context/wailsBridge", () => ({ wailsBridge: { platform: () => "mac" as const, getSystemInfo: vi.fn() } }));

describe("Index route", () => {
  beforeEach(() => {
    useSystemStore.setState(useSystemStore.getInitialState(), true);
    vi.mocked(wailsBridge.getSystemInfo).mockResolvedValue({
      name: "Go Boilerplate",
      version: "1.2.3",
      os: "darwin",
      arch: "arm64",
    });
  });

  it("shows app info loaded from the Go backend", async () => {
    const Stub = createRoutesStub([{ path: "/", Component: IndexRoute, loader: clientLoader }]);

    render(<Stub />);

    expect(await screen.findByRole("heading", { name: "Go Boilerplate" })).toBeInTheDocument();
    expect(screen.getByText("v1.2.3")).toBeInTheDocument();
    expect(screen.getByText("darwin/arm64")).toBeInTheDocument();
  });
});
