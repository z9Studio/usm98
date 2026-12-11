import { render, screen } from "@testing-library/react";
import { createRoutesStub } from "react-router";
import { describe, expect, it } from "vitest";
import CatchAllRoute from "@/routes/(main)+/_404.$";

describe("catch-all route", () => {
  it("redirects unknown URLs to the home page", async () => {
    const Stub = createRoutesStub([
      { path: "/", Component: () => <p>home page</p> },
      { path: "*", Component: CatchAllRoute },
    ]);

    render(<Stub initialEntries={["/does-not-exist"]} />);

    expect(await screen.findByText("home page")).toBeInTheDocument();
  });
});
