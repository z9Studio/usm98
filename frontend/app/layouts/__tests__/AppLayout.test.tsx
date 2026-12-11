import { render, screen, within } from "@testing-library/react";
import { createRoutesStub } from "react-router";
import { describe, expect, it } from "vitest";
import { AppLayout } from "@/layouts/AppLayout";

function renderAt(path: string) {
  const Stub = createRoutesStub([
    {
      Component: AppLayout,
      children: [
        { path: "/", Component: () => <p>home page</p> },
        { path: "/settings", Component: () => <p>settings page</p> },
      ],
    },
  ]);
  render(<Stub initialEntries={[path]} />);
}

describe("AppLayout", () => {
  it("renders the matched child route", async () => {
    renderAt("/settings");

    expect(await screen.findByText("settings page")).toBeInTheDocument();
  });

  it("marks the current page in the navigation", async () => {
    renderAt("/settings");

    const nav = within(await screen.findByRole("navigation"));
    expect(nav.getByRole("link", { name: "Settings" })).toHaveAttribute("aria-current", "page");
    expect(nav.getByRole("link", { name: "Home" })).not.toHaveAttribute("aria-current");
  });
});
